// keep listeners on plain TCP: Go enables Multipath TCP on Linux listen sockets by default since 1.24,
// and the demonstrated CVE-2026-98432 exploit goes through MPTCP; GODEBUG=multipathtcp=2 at run time restores it.
// the directive sits here, not in go.mod, so it also applies to go install of a tagged version

//go:debug multipathtcp=0

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/go-pkgz/lgr"
	"github.com/jessevdk/go-flags"

	"github.com/umputun/weblist/server"
)

type options struct {
	Listen        string   `short:"l" long:"listen" env:"LISTEN" default:":8080" description:"address to listen on"`
	Theme         string   `short:"t" long:"theme" env:"THEME" default:"light" description:"theme to use (light or dark)"`
	RootDir       string   `short:"r" long:"root" env:"ROOT_DIR" default:"." description:"root directory to serve"`
	Exclude       []string `short:"e" long:"exclude" env:"EXCLUDE" description:"files and directories to exclude (can be repeated)"`
	Auth          string   `short:"a" long:"auth" env:"AUTH" description:"password for basic auth"`
	AuthUser      string   `long:"auth-user" env:"AUTH_USER" default:"weblist" description:"username for basic auth"`
	SessionSecret string   `long:"session-secret" env:"SESSION_SECRET" description:"secret key for session tokens (auto-generated if not set)"`
	Title         string   `long:"title" env:"TITLE" description:"custom title for the site (used in browser title and home)"`

	HideFooter               bool   `short:"f" long:"hide-footer" env:"HIDE_FOOTER"  description:"hide footer"`
	CustomFooter             string `long:"custom-footer" env:"CUSTOM_FOOTER" description:"custom footer text (can contain HTML)"`
	EnableSyntaxHighlighting bool   `long:"syntax-highlight" env:"SYNTAX_HIGHLIGHT" description:"enable syntax highlighting"`
	EnableMultiSelect        bool   `long:"multi" env:"MULTI_SELECT" description:"enable multi-file selection and download"`
	RecursiveMtime           bool   `long:"recursive-mtime" env:"RECURSIVE_MTIME" description:"directory mtime from newest file"`

	InsecureCookies bool          `long:"insecure-cookies" env:"INSECURE_COOKIES" description:"allow cookies without secure flag"`
	SessionTTL      time.Duration `long:"session-ttl" env:"SESSION_TTL" default:"24h" description:"session timeout"`
	TrustedProxies  []string      `long:"trusted-proxy" env:"TRUSTED_PROXY" env-delim:"," description:"trusted proxy IP or CIDR"`

	AuthOpts struct {
		PublicRead bool `long:"public-read" env:"PUBLIC_READ" description:"keep browsing and downloads public, require auth for uploads"`
	} `group:"Auth options" namespace:"auth" env-namespace:"AUTH"`

	SFTP struct {
		Enabled    bool   `long:"enabled" env:"ENABLED" description:"enable SFTP server"`
		User       string `long:"user" env:"USER" default:"weblist" description:"username for SFTP access"`
		Address    string `long:"address" env:"ADDRESS" default:":2022" description:"address to listen for SFTP connections"`
		KeyFile    string `long:"key" env:"KEY" default:"weblist_rsa" description:"SSH private key file path"`
		Authorized string `long:"authorized" env:"AUTHORIZED" description:"public key authentication file path"`
	} `group:"SFTP options" namespace:"sftp" env-namespace:"SFTP"`

	Upload struct {
		Enabled   bool  `long:"enabled" env:"ENABLED" description:"enable file upload"`
		MaxSize   int64 `long:"max-size" env:"MAX_SIZE" default:"64" description:"max upload size in MB"`
		Overwrite bool  `long:"overwrite" env:"OVERWRITE" description:"allow overwriting existing files"`
	} `group:"Upload options" namespace:"upload" env-namespace:"UPLOAD"`

	Branding struct {
		Name  string `long:"name" env:"NAME" description:"company or organization name to display in navbar"`
		Color string `long:"color" env:"COLOR" description:"color for navbar (e.g. #3498db or 3498db)"`
	} `group:"Branding options" namespace:"brand" env-namespace:"BRAND"`

	Version bool `short:"v" long:"version" env:"VERSION" description:"show version and exit"`
	Dbg     bool `long:"dbg" env:"DEBUG" description:"debug mode"`
}

var opts options
var revision = "unknown" // set via ldflags -X main.revision=...

func main() {
	if os.Getenv("GO_FLAGS_COMPLETION") == "" {
		fmt.Printf("weblist %s\n", versionInfo())
	}
	p := flags.NewParser(&opts, flags.PrintErrors|flags.PassDoubleDash|flags.HelpFlag)
	if _, err := p.Parse(); err != nil {
		if !errors.Is(err.(*flags.Error).Type, flags.ErrHelp) {
			fmt.Printf("%v", err)
		}
		os.Exit(1)
	}
	setupLog(opts.Dbg)

	if opts.Version {
		fmt.Printf("version: %s\n", versionInfo())
		os.Exit(0)
	}

	// validate theme
	if opts.Theme != "light" && opts.Theme != "dark" {
		log.Printf("WARN: invalid theme '%s'. Using 'light' instead.", opts.Theme)
		opts.Theme = "light"
	}

	// os.Exit skips deferred calls, so everything with cleanup runs inside here and main holds none
	failed := func() bool {
		defer func() {
			if x := recover(); x != nil {
				log.Printf("[WARN] run time panic:\n%v", x)
				panic(x)
			}
		}()

		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
		defer cancel()
		if err := runServer(ctx, &opts); err != nil {
			log.Printf("[FATAL] run server error: %v", err)
			return true
		}
		return false
	}()
	if failed {
		os.Exit(1)
	}
}

// checkPublicRead rejects a public-read setup that protects nothing and reports the resulting HTTP policy,
// which is otherwise invisible in the logs.
func (o *options) checkPublicRead() error {
	if !o.AuthOpts.PublicRead {
		return nil
	}

	// without a password the flag promises a distinction that cannot exist, and uploads would accept anonymous writes
	if o.Auth == "" {
		return fmt.Errorf("--auth.public-read requires a password set with -a/--auth")
	}

	if o.Upload.Enabled {
		log.Printf("[INFO] auth.public-read enabled, HTTP browsing and downloads are public, uploads require login")
		return nil
	}

	// with uploads off the password protects no HTTP route at all, and SFTP only when that listener runs
	if o.SFTP.Enabled && o.SFTP.User != "" {
		log.Printf("[WARN] auth.public-read without --upload.enabled, every HTTP route is public and the password guards SFTP only")
		return nil
	}
	log.Printf("[WARN] auth.public-read without --upload.enabled or --sftp.enabled, every HTTP route is public " +
		"and the password protects nothing")
	return nil
}

// prepare validates the options and resolves the root directory to an absolute path.
func (o *options) prepare() error {
	if err := o.checkPublicRead(); err != nil {
		return err
	}

	absRootDir, err := filepath.Abs(o.RootDir)
	if err != nil {
		return fmt.Errorf("failed to get absolute path for root directory: %w", err)
	}
	o.RootDir = absRootDir

	return o.checkSFTPKey()
}

// serverConfig builds the configuration shared by the HTTP and SFTP servers.
func (o *options) serverConfig() (server.Config, error) {
	trustedProxies, err := o.trustedProxies()
	if err != nil {
		return server.Config{}, err
	}
	return server.Config{
		ListenAddr:               o.Listen,
		Theme:                    o.Theme,
		HideFooter:               o.HideFooter,
		RootDir:                  o.RootDir,
		EnableSyntaxHighlighting: o.EnableSyntaxHighlighting,
		Version:                  versionInfo(),
		Exclude:                  o.Exclude,
		Auth:                     o.Auth,
		AuthUser:                 o.AuthUser,
		SessionSecret:            o.SessionSecret,
		Title:                    o.Title,
		CustomFooter:             o.CustomFooter,
		SFTPUser:                 o.SFTP.User,
		SFTPAddress:              o.SFTP.Address,
		SFTPKeyFile:              o.SFTP.KeyFile,
		SFTPAuthorized:           o.SFTP.Authorized,
		BrandName:                o.Branding.Name,
		BrandColor:               o.Branding.Color,
		InsecureCookies:          o.InsecureCookies,
		SessionTTL:               o.SessionTTL,
		EnableMultiSelect:        o.EnableMultiSelect,
		RecursiveMtime:           o.RecursiveMtime,
		EnableUpload:             o.Upload.Enabled,
		UploadMaxSize:            o.Upload.MaxSize * 1024 * 1024, // convert MB to bytes
		UploadOverwrite:          o.Upload.Overwrite,
		PublicRead:               o.AuthOpts.PublicRead,
		TrustedProxies:           trustedProxies,
	}, nil
}

// defaultTrustedProxies applies when --trusted-proxy is not set, so a proxy on the same host or a private
// network keeps reporting client addresses without extra configuration
var defaultTrustedProxies = []string{"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"}

// trustedProxies parses --trusted-proxy values, each an IP or a CIDR, falling back to
// defaultTrustedProxies. IPv4-mapped IPv6 addresses are unmapped so they match the IPv4 form a
// dual-stack listener reports.
func (o *options) trustedProxies() ([]netip.Prefix, error) {
	values := o.TrustedProxies
	if len(values) == 0 {
		values = defaultTrustedProxies
	}
	res := make([]netip.Prefix, 0, len(values))
	for _, v := range values {
		v = strings.TrimSpace(v)
		if strings.Contains(v, "/") {
			p, err := netip.ParsePrefix(v)
			if err != nil {
				return nil, fmt.Errorf("invalid --trusted-proxy %q: %w", v, err)
			}
			// clientIP unmaps every address, so a mapped prefix would never match
			if p.Addr().Is4In6() && p.Bits() >= 96 {
				p = netip.PrefixFrom(p.Addr().Unmap(), p.Bits()-96)
			}
			res = append(res, p.Masked())
			continue
		}
		addr, err := netip.ParseAddr(v)
		if err != nil {
			return nil, fmt.Errorf("invalid --trusted-proxy %q: %w", v, err)
		}
		addr = addr.Unmap()
		res = append(res, netip.PrefixFrom(addr, addr.BitLen()))
	}
	return res, nil
}

// checkSFTPKey rejects an SFTP host key path inside the served root, where HTTP and SFTP would serve
// the private key as a file, a path through a dangling symlink, which key generation would follow,
// and a path containing "..".
func (o *options) checkSFTPKey() error {
	if !o.SFTP.Enabled || o.SFTP.User == "" {
		return nil
	}

	// filepath.Abs collapses ".." before symlinks resolve while the OS does the reverse,
	// so link/../key would be checked at one place and written at another
	if slices.Contains(strings.Split(filepath.ToSlash(o.SFTP.KeyFile), "/"), "..") {
		return fmt.Errorf("SFTP host key path %s contains \"..\", set --sftp.key to a path without it", o.SFTP.KeyFile)
	}

	rootInfo, err := os.Stat(o.RootDir)
	if err != nil {
		return fmt.Errorf("failed to stat root directory: %w", err)
	}
	key, err := filepath.Abs(o.SFTP.KeyFile)
	if err != nil {
		return fmt.Errorf("failed to get absolute path for SFTP key: %w", err)
	}

	existing := key
	for {
		resolved, err := filepath.EvalSymlinks(existing)
		if err == nil {
			existing = resolved
			break
		}
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("failed to resolve SFTP key path: %w", err)
		}
		if _, err := os.Lstat(existing); err == nil {
			return fmt.Errorf("SFTP host key path %s is a symlink to a missing target, "+
				"set --sftp.key to a real path outside the root", existing)
		}
		existing = filepath.Dir(existing)
	}

	// identity, not path spelling: on a case-insensitive volume /data and /DATA are the same directory
	for dir := existing; ; dir = filepath.Dir(dir) {
		if info, err := os.Stat(dir); err == nil && os.SameFile(info, rootInfo) {
			return fmt.Errorf("SFTP host key %s is inside the served root %s and would be downloadable, "+
				"move it outside the root and set --sftp.key to the new path", key, o.RootDir)
		}
		if filepath.Dir(dir) == dir {
			return nil
		}
	}
}

func runServer(ctx context.Context, opts *options) error {
	if err := opts.prepare(); err != nil {
		return err
	}

	// ensure temp directory exists for multipart uploads in minimal containers (e.g., scratch).
	// tries the system temp dir first, then .tmp under root dir.
	if opts.Upload.Enabled {
		ensureTempDir(opts.RootDir, &opts.Exclude)
	}

	// create OS filesystem locked to the root directory
	fs, err := newRootFS(opts.RootDir)
	if err != nil {
		return fmt.Errorf("failed to create root filesystem: %w", err)
	}

	config, err := opts.serverConfig()
	if err != nil {
		return err
	}

	// one lockout for both servers, so failed passwords over HTTP and SFTP count together
	lockout := &server.AuthLockout{}

	// create HTTP server
	srv := &server.Web{
		Config:  config,
		FS:      fs,
		Lockout: lockout,
	}

	// create error channel for goroutines
	errCh := make(chan error, 2)

	// start HTTP server in a goroutine
	go func() {
		if err := srv.Run(ctx); err != nil {
			errCh <- fmt.Errorf("HTTP server failed: %w", err)
		}
	}()

	// if SFTP is enabled, start SFTP server
	if opts.SFTP.Enabled && opts.SFTP.User != "" {
		// for SFTP, either a password or an authorized_keys file must be provided
		if opts.Auth == "" && opts.SFTP.Authorized == "" {
			return fmt.Errorf("either password (-a/--auth) or authorized keys file (--sftp-authorized) is required for SFTP server")
		}

		sftpSrv := &server.SFTP{
			Config:  config,
			FS:      fs,
			Lockout: lockout,
		}

		go func() {
			if opts.SFTP.Authorized != "" {
				log.Printf("[INFO] starting SFTP server on %s with username %s (public key authentication enabled)", opts.SFTP.Address, opts.SFTP.User)
			} else {
				log.Printf("[INFO] starting SFTP server on %s with username %s (password authentication enabled)", opts.SFTP.Address, opts.SFTP.User)
			}
			if err := sftpSrv.Run(ctx); err != nil {
				errCh <- fmt.Errorf("SFTP server failed: %w", err)
			}
		}()
	}

	// wait for any error or context cancellation
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		return nil
	}
}

// ensureTempDir makes sure a writable temp directory exists for multipart uploads.
// in minimal containers (scratch/distroless), /tmp may not exist and the filesystem root
// may be read-only. this function tries the system temp dir and then .tmp under rootDir.
// when a fallback under rootDir is used, it is added to the exclude list to hide it from listings.
func ensureTempDir(rootDir string, exclude *[]string) {
	defaultTmp := os.TempDir()
	rootTmp := filepath.Join(rootDir, ".tmp")
	candidates := []string{defaultTmp, rootTmp}
	for _, dir := range candidates {
		if dir == "" {
			continue
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			continue
		}
		// verify the directory is actually writable; MkdirAll returns nil for existing read-only dirs.
		// use CreateTemp to avoid predictable filenames and symlink attacks in shared dirs
		probe, err := os.CreateTemp(dir, ".weblist-probe-*")
		if err != nil {
			continue
		}
		probe.Close()           //nolint:gosec // closing probe file before removal
		os.Remove(probe.Name()) //nolint:gosec // best-effort cleanup of zero-byte probe file

		if dir != defaultTmp {
			if err := os.Setenv("TMPDIR", dir); err != nil {
				log.Printf("[WARN] failed to set TMPDIR to %s: %v", dir, err)
				continue
			}
			log.Printf("[DEBUG] using %s as temp directory", dir)
		}
		// if we're using a fallback temp dir under rootDir (not the system default),
		// exclude it from directory listings to hide upload temp files
		if dir == rootTmp {
			*exclude = append(*exclude, ".tmp")
		}
		return
	}
	log.Printf("[WARN] failed to create temp directory, large uploads may fail")
}

// versionInfo returns the version string. it uses the revision set via ldflags
// at build time and falls back to Go's build info for local builds.
func versionInfo() string {
	if revision != "unknown" {
		return revision
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		version := info.Main.Version
		if version == "" {
			version = "dev"
		}
		return version
	}
	return "unknown"
}

func setupLog(dbg bool, secrets ...string) {
	logOpts := []lgr.Option{lgr.Msec, lgr.LevelBraces, lgr.StackTraceOnError}
	if dbg {
		logOpts = []lgr.Option{lgr.Debug, lgr.CallerFile, lgr.CallerFunc, lgr.Msec, lgr.LevelBraces, lgr.StackTraceOnError}
	}

	colorizer := lgr.Mapper{
		ErrorFunc:  func(s string) string { return color.New(color.FgHiRed).Sprint(s) },
		WarnFunc:   func(s string) string { return color.New(color.FgRed).Sprint(s) },
		InfoFunc:   func(s string) string { return color.New(color.FgYellow).Sprint(s) },
		DebugFunc:  func(s string) string { return color.New(color.FgWhite).Sprint(s) },
		CallerFunc: func(s string) string { return color.New(color.FgBlue).Sprint(s) },
		TimeFunc:   func(s string) string { return color.New(color.FgCyan).Sprint(s) },
	}
	logOpts = append(logOpts, lgr.Map(colorizer))

	if len(secrets) > 0 {
		logOpts = append(logOpts, lgr.Secret(secrets...))
	}
	lgr.SetupStdLogger(logOpts...)
	lgr.Setup(logOpts...)
}
