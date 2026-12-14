# weblist [![build](https://github.com/umputun/weblist/actions/workflows/ci.yml/badge.svg)](https://github.com/umputun/weblist/actions/workflows/ci.yml) &nbsp;[![Coverage Status](https://coveralls.io/repos/github/umputun/weblist/badge.svg?branch=master)](https://coveralls.io/github/umputun/weblist?branch=master)

A modern, elegant file browser for the web. Weblist provides a clean and intuitive interface for browsing and downloading files from any directory on your server, replacing the ugly default directory listings of Nginx and Apache with a beautiful, functional alternative.

<div align="center">
  <img class="logo" src="https://github.com/umputun/weblist/raw/master/site/docs/logo.png" width="400px" alt="Weblist"/>
</div>

## Why weblist?

- **Clean, Modern Interface**: Simple design that improves readability and usability
- **Security First**: Locked to the root directory - users can't access files outside the specified folder
- **Intuitive Navigation**: Simple breadcrumb navigation makes it easy to move between directories
- **Smart Sorting**: Sort files by name, size, or date with a single click
- **Mobile Friendly**: Works great on phones and tablets, not just desktops
- **Fast & Lightweight**: Loads quickly even on slow connections
- **No Setup Required**: Single binary that just works - no configuration needed
- **Dark Mode**: Easy on the eyes with both light and dark themes
- **Optional Authentication**: Password-protect your file listings when needed
- **Multi-file Selection**: Select and download multiple files as a ZIP archive (optional)
- **File Upload**: Upload files and folders through pickers or drag-and-drop, and paste files from the clipboard (optional)
- **SFTP Support**: Access the same files via SFTP for more advanced operations
- **Syntax Highlighting**: Beautiful code highlighting for various programming languages (optional)
- **Markdown Rendering**: Markdown files (.md, .markdown) are rendered as formatted HTML with headings, tables, code blocks, and more
- **JSON API**: Programmatic access to file listings via a simple JSON API

<details markdown>
  <summary>Screenshots</summary>

![dark-theme](https://github.com/umputun/weblist/raw/master/site/docs/screen-dark.png)

![dark-theme](https://github.com/umputun/weblist/raw/master/site/docs/screen-light.png)

![dark-theme](https://github.com/umputun/weblist/raw/master/site/docs/screen-preview.png)

![dark-theme](https://github.com/umputun/weblist/raw/master/site/docs/screen-login.png)

</details>


## Quick Start

```bash
# Serve the current directory
weblist

# Serve a specific directory
weblist --root /path/to/files

# Use dark theme
weblist --theme dark

# Specify a different port
weblist --listen :9000

# Exclude specific files and directories
weblist --exclude .git --exclude .env

# Enable password protection
weblist --auth your_password

# Enable syntax highlighting for code files
weblist --syntax-highlight

# Enable multi-file selection and download
weblist --multi

# Enable file upload
weblist --upload.enabled

# Set a custom title for your file server
weblist --title "My Files"
```

## Installation

### Download Binary

Download the latest release from the [releases page](https://github.com/umputun/weblist/releases).

### Using Go

```bash
go install github.com/umputun/weblist@latest
```

**Install from homebrew (macOS)**

```bash
brew tap umputun/apps
brew install umputun/apps/weblist
```

## Usage

```
weblist [options]
```

### Options

- `-l, --listen`: Address to listen on (default: `:8080`) - env: `LISTEN`
- `-t, --theme`: Theme to use, "light" or "dark" (default: `light`) - env: `THEME`
- `-r, --root`: Root directory to serve (default: current directory) - env: `ROOT_DIR`
- `-e, --exclude`: Files and directories to exclude (can be repeated) - env: `EXCLUDE`
- `-f, --hide-footer`: Hide footer - env: `HIDE_FOOTER`
- `-a, --auth`: Enable authentication with the specified password - env: `AUTH`
- `--auth-user`: Username for HTTP Basic Auth (default: `weblist`) - env: `AUTH_USER`
- `--auth.public-read`: Keep browsing and downloads public, require authentication for uploads only - env: `AUTH_PUBLIC_READ`
- `--session-secret`: Secret key for session tokens (auto-generated if not set) - env: `SESSION_SECRET`
- `--session-ttl`: Session timeout duration (default: `24h`) - env: `SESSION_TTL`
- `--insecure-cookies`: Allow cookies without secure flag - env: `INSECURE_COOKIES`
- `--trusted-proxy`: Proxy IP or CIDR whose `X-Real-IP` and `X-Forwarded-For` headers name the client, can be repeated (default: loopback and private networks) - env: `TRUSTED_PROXY` (comma-separated)
- `-v, --version`: Show version and exit - env: `VERSION`
- `--dbg`: Debug mode - env: `DEBUG`
- `--syntax-highlight`: Enable syntax highlighting for code files - env: `SYNTAX_HIGHLIGHT`
- `--custom-footer`: Custom footer text (can contain HTML) - env: `CUSTOM_FOOTER`
- `--multi`: Enable multi-file selection and download - env: `MULTI_SELECT`
- `--recursive-mtime`: Calculate directory mtime from newest nested file - env: `RECURSIVE_MTIME`
- `--title`: Custom title for the site (used in browser title and home) - env: `TITLE`

Upload Options (with `--upload` prefix):
- `--upload.enabled`: Enable file upload - env: `UPLOAD_ENABLED`
- `--upload.max-size`: Max upload size in MB (default: `64`) - env: `UPLOAD_MAX_SIZE`
- `--upload.overwrite`: Allow overwriting existing files - env: `UPLOAD_OVERWRITE`

SFTP Options (with `--sftp` prefix):
- `--sftp.enabled`: Enable SFTP server - env: `SFTP_ENABLED`
- `--sftp.user`: Username for SFTP access - env: `SFTP_USER`
- `--sftp.address`: Address for SFTP server (default: `:2022`) - env: `SFTP_ADDRESS`
- `--sftp.key`: SSH private key file, must be outside `--root` (default: `weblist_rsa`) - env: `SFTP_KEY`
- `--sftp.authorized`: Path to OpenSSH authorized_keys file for public key authentication - env: `SFTP_AUTHORIZED`

Branding Options (with `--brand` prefix):
- `--brand.name`: Company or organization name to display in navbar - env: `BRAND_NAME`
- `--brand.color`: Color for navbar (e.g. `3498db` or `#3498db`) - env: `BRAND_COLOR`

### Exclusions

`--exclude` takes a path made of one or more components, matched against whole path components
relative to the root directory. A pattern matches wherever its components appear as a consecutive
run in a path, and everything below a match is excluded as well:

```bash
# hide every .git directory anywhere in the tree, along with its content
weblist --exclude .git

# hide the docs/private directory and everything beneath it, leaving docs/private2 visible
weblist --exclude docs/private
```

Excluded paths are hidden from listings and rejected for download, preview, archive selection and
SFTP access. Matching is on whole components, so `--exclude vendor` does not affect `vendors`.

## Authentication

Weblist provides optional password protection for your file listings:

```bash
# Enable authentication with a password
weblist --auth your_password

# Customize the HTTP Basic Auth username (default is "weblist")
weblist --auth your_password --auth-user admin

# Set a specific session secret key
weblist --auth your_password --session-secret "your-secret-key"

# Change session timeout (default is 24 hours)
weblist --auth your_password --session-ttl 12h

# Enable on non-HTTPS servers or development (not recommended for production)
weblist --auth your_password --insecure-cookies
```

When authentication is enabled:
- Browser login uses a password-only form
- The HTTP Basic Auth username is customizable via `--auth-user` (defaults to "weblist")
- The password is whatever you specify with the `--auth` parameter
- Sessions are secured with HMAC-SHA256 signed tokens
- Session secrets are automatically generated if not explicitly provided
- Sessions expire after the specified timeout (default: 24 hours); changing the password ends existing sessions
- A logout button appears in the top right corner when logged in
- After 5 wrong passwords from one address, through the login form, HTTP Basic Auth or SFTP together, that address is locked out for 10 minutes; requests with the right credentials are never counted, and neither are Basic Auth credentials for another username, such as a proxy's own

### Client addresses behind a proxy

Rate limits and the login lockout apply per client address. weblist takes that address from the connection,
or, when the connection comes from a trusted proxy, from its `X-Real-IP` header, falling back to
`X-Forwarded-For` (rightmost address that is not a trusted proxy) when `X-Real-IP` is missing or is
itself a trusted address, as behind two proxies. By default loopback and private networks
are trusted, which covers a reverse proxy on the same host or a Docker network. A proxy elsewhere needs
`--trusted-proxy`; an untrusted proxy makes every client share one address, and so one rate limit and one
lockout.

The proxy must set `X-Real-IP` itself, since a value the client sent and the proxy passed on is believed:
`proxy_set_header X-Real-IP $remote_addr;` in nginx, `header_up X-Real-IP {remote_host}` in Caddy.

When weblist is reachable without a proxy through an address it sees as private, for example Docker Desktop
port publishing, where every visitor appears as the Docker gateway, restrict trust to loopback so visitors
cannot set their own address:

```bash
weblist --auth your_password --trusted-proxy 127.0.0.1/32
```

Authentication is completely optional and only activated when the `--auth` parameter is provided.

### Public downloads with authenticated uploads

By default `--auth` protects everything: listings, downloads and uploads. With `--auth.public-read` the
password applies to uploads only, so the server works as a public download site that only you can write to.

```
weblist --auth your_password --upload.enabled --auth.public-read
```

Anonymous visitors get the full listing, downloads, file previews and the JSON API, and see a Login link
instead of the upload buttons. After logging in the upload buttons appear and the link becomes Logout.
The pages go by the login session alone, so a client sending HTTP Basic Auth sees them as anonymous;
`POST /upload` still accepts Basic Auth, for example `curl -u weblist:your_password -F file=@report.pdf https://files.example.com/upload`.

The flag refuses to start without `--auth`, since without a password there is nothing to require and
uploads would accept anonymous writes. It only affects HTTP: SFTP still requires the password or an
authorized_keys file.

## SFTP Access

Weblist can also provide SFTP access to the same files:

```bash
# Enable SFTP with password authentication
weblist --auth your_password --sftp.enabled --sftp.user sftp_user --sftp.key /path/outside/root/ssh_key

# Use a custom SFTP port
weblist --auth your_password --sftp.enabled --sftp.user sftp_user --sftp.key /path/outside/root/ssh_key --sftp.address :2222

# Use the default key file name in the current directory, serving another directory
weblist --auth your_password --sftp.enabled --sftp.user sftp_user --root /path/to/files

# Enable SFTP with public key authentication (no password needed)
weblist --sftp.enabled --sftp.user sftp_user --sftp.key /path/outside/root/ssh_key --sftp.authorized /path/to/authorized_keys
```

When SFTP is enabled:
- The same directory is served via SFTP and HTTP
- File exclusions apply to both HTTP and SFTP
- Authentication can use either:
  - Password authentication: Uses the same password as HTTP authentication (requires `--auth` parameter)
  - Public key authentication: Uses OpenSSH-format authorized_keys file (requires `--sftp.authorized` parameter). DSA keys (`ssh-dss`) are not supported and are skipped, so replace them before upgrading from v0.23.4 or older
- The username for SFTP is specified with the `--sftp.user` parameter
- SFTP access is read-only for security reasons
- Options in authorized_keys entries, such as `from=`, are not enforced; such keys still work, and weblist logs a warning naming the ignored options
- Wrong passwords count toward the same lockout as HTTP logins (5 per address, then 10 minutes)
- At most 100 connections are served at once, 10 from one address (IPv6 addresses grouped by /64); a client has 30 seconds to log in, and a session with no traffic for 10 minutes is closed
- SSH host keys are stored to prevent client warnings about changing keys
  - By default, the key is stored as `weblist_rsa` in the current directory, which works only when `--root` points to another directory
  - You can specify a custom key file with `--sftp.key`
  - weblist generates a key when the file is missing, empty or blank, and saves it with mode 0600. If it cannot be saved, weblist logs a warning and the key changes on every start. A key file that cannot be read or does not parse, such as a DSA key, stops startup with an error and is left untouched
  - The key must be outside the served root, otherwise weblist refuses to start, since HTTP and SFTP would serve the private key as an ordinary file. It also refuses a key path containing `..` or passing through a symlink to a missing target. To keep the existing host identity, move the old key file out of the root (do not copy it, the copy left behind stays downloadable) and point `--sftp.key` at the new location

SFTP support is optional and only enabled when both `--sftp.enabled` and `--sftp.user` parameters are provided. Either the `--auth` or `--sftp.authorized` parameter is required when enabling SFTP.

## Multi-file Selection

Weblist can optionally allow users to select and download multiple files at once:

```bash
# Enable multi-file selection and download
weblist --multi
```

When multi-file selection is enabled:

- Checkboxes appear next to each file and directory in the listing
- A "Select All" checkbox appears in the header for batch selection
- Selected files and directories are counted and displayed in the header
- A "Download Selected" button appears when at least one item is selected
- Clicking the button downloads all selected items as a single ZIP archive
- Entire directories with their contents can be selected and downloaded
- The feature works in both light and dark themes

On a server running `--auth.public-read`, a selection is limited to 1000 archive entries once directories
are expanded, counting files and nested directories, and a larger one is rejected rather than partly
archived. Every other server has no such limit.

Multi-file selection is disabled by default for a cleaner interface and can be enabled with the `--multi` flag.

## File Upload

Weblist can optionally allow users to upload files to the currently viewed directory:

```bash
# Enable file upload
weblist --upload.enabled

# Set max upload size (default: 64MB)
weblist --upload.enabled --upload.max-size 128

# Allow overwriting existing files (default: reject duplicates)
weblist --upload.enabled --upload.overwrite
```

When file upload is enabled:
- "Upload files" and "Upload folder" buttons appear in the toolbar for picking files or a whole directory
- Files and folders can be dragged and dropped onto the file listing area; a dropped folder is recreated with its subdirectories under the current directory
- Files can be pasted from the clipboard (e.g., screenshots)
- Multiple files can be uploaded at once; each file is sent as its own request, so one failure does not stop the rest, and a summary reports what was uploaded, what failed and why
- A selection is limited to 1000 files; empty directories inside a dropped folder are not recreated
- Enabling upload also permits creating directories under the root: a target subdirectory that does not exist yet is created, after every file in the request has passed validation
- Exclude patterns (`--exclude`) apply to uploaded directories and file names, so an excluded name such as `.env` cannot be written
- File size is validated per file, client-side and server-side; a request carrying several files is additionally bounded at the max size plus a small overhead
- Duplicate filenames are rejected by default (configurable with `--upload.overwrite`)
- Path traversal attacks are blocked — upload paths are checked against the root after resolving existing directory symlinks
- Upload is protected by authentication when auth is enabled, including under `--auth.public-read`, where it is the only thing that is

The upload endpoint accepts `POST /upload` with `multipart/form-data` containing a `path` field (target directory, which may name a subdirectory that does not exist yet and will be created) and one or more `file` fields.

File upload is disabled by default and can be enabled with the `--upload.enabled` flag.

## Recursive Directory Modification Time

By default, when sorting by date, directories show their own modification time - which only updates when files are added, removed, or renamed directly within that directory. Modifying a file inside a subdirectory does not change the parent directory's timestamp.

With `--recursive-mtime` enabled, weblist calculates directory modification time by scanning all nested files and using the newest file's timestamp. This is useful when you want directories sorted by when their content was last updated, regardless of nesting depth.

```bash
# Enable recursive modification time calculation
weblist --recursive-mtime
```

**Tradeoff:** This feature walks the entire directory tree to find the newest file, which can be slow on large directory structures with many nested files. Use with caution on directories containing thousands of files.

## Custom Branding

Weblist allows you to customize the appearance with your organization's branding:

```bash
# Set a custom organization name in the navigation bar
weblist --brand.name "My Company"

# Set a custom color for the navigation bar (with or without # prefix)
weblist --brand.color "#3498db"
# or
weblist --brand.color "3498db"

# Use a custom footer text (can contain HTML)
weblist --custom-footer "Powered by <a href='https://example.com'>Example</a> | © 2025"

# Combine branding options
weblist --brand.name "My Company" --brand.color "#3498db" --custom-footer "© 2025 My Company"
```

When branding is enabled:
- Your organization name appears in a block at the left end of the navigation bar
- The specified color fills that block; a color given without a name shows as a thin accent line along the top of the bar
- The color also tints the accents: links, folder icons, checkboxes, selected and hovered rows, focus rings and the login button, in a shade adjusted for the light or dark theme
- Custom footer text replaces the default footer links (allows HTML links)
- The branding is consistently displayed across all pages
- These settings can be combined with all other Weblist options

Custom branding is optional and only activated when the related parameters are provided.

## JSON API

Weblist provides a JSON API for programmatic access to file listings:

```
GET /api/list?path=path/to/directory&sort=+name
```

### API Parameters

- `path`: The directory path to list (default: root directory)
- `sort`: The sort criteria with direction prefix (optional, default: `+name`):
  - `+name` or `-name`: Sort by name (ascending or descending)
  - `+size` or `-size`: Sort by file size (ascending or descending)
  - `+mtime` or `-mtime`: Sort by modification time (ascending or descending)

### Example Request

```
GET /api/list?path=docs&sort=-size
```

### Example Response

```json
{
  "path": "docs",
  "files": [
    {
      "name": "..",
      "path": ".",
      "is_dir": true,
      "size": 0,
      "size_human": "-",
      "last_modified": "2023-01-01T12:00:00Z",
      "time_str": "01-Jan-2023 12:00:00",
      "is_viewable": false
    },
    {
      "name": "images",
      "path": "docs/images",
      "is_dir": true,
      "size": 0,
      "size_human": "-",
      "last_modified": "2023-01-01T12:00:00Z",
      "time_str": "01-Jan-2023 12:00:00",
      "is_viewable": false
    },
    {
      "name": "document.pdf",
      "path": "docs/document.pdf",
      "is_dir": false,
      "size": 1048576,
      "size_human": "1.0M",
      "last_modified": "2023-01-01T12:00:00Z",
      "time_str": "01-Jan-2023 12:00:00",
      "is_viewable": true
    }
  ],
  "sort": "size",
  "dir": "desc"
}
```

The JSON API provides all the same functionality as the web interface, including respecting exclusion rules, authentications, and sorting preferences.

### Accessing Files

To download or access individual files, you can use a simple GET request to the file path:

```
GET /{path/to/file}
```

For example:
```
GET /docs/document.pdf
```

This will:
- Return the file with the appropriate Content-Type header
- Set Content-Disposition to "attachment" for binary files
- Allow direct viewing in the browser for compatible file types (text, HTML, images, PDFs)

The path format matches exactly what's returned in the `path` field of the JSON API response.

For viewing text files or code in the browser with syntax highlighting (when enabled):
```
GET /view/{path/to/file}
```

Markdown files (`.md`, `.markdown`) are automatically rendered as formatted HTML with support for GFM (GitHub Flavored Markdown) — headings, tables, task lists, fenced code blocks with syntax highlighting, and more. This happens automatically without any configuration.

Previews never run scripts from the served files: `/view` responses carry a Content-Security-Policy that blocks script and form submission, so an HTML file shows its markup, styles and images but not its JavaScript; download the file to use it fully. Text files over 10 MB are not previewed, and syntax highlighting is skipped above 1 MB. A Markdown file whose tables would hold more than 50,000 cells is shown as plain text.

All file access respects the same authentication and exclusion rules as the web interface.

## Docker

Perfect for NAS devices or home servers:

```bash
docker run -p 8080:8080 -v /path/to/files:/data umputun/weblist
```

### Docker Compose

```yaml
version: '3'
services:
  weblist:
    image: ghcr.io/umputun/weblist:latest
    container_name: weblist
    restart: always
    ports:
      - "8080:8080"
      - "2022:2022"  # SFTP port
    volumes:
      - /path/to/files:/data:ro  # use /path/to/files:/data (without :ro) if upload is enabled
      - /path/to/keys:/keys  # Optional: SFTP host key storage, must be outside /data
    environment:
      - LISTEN=:8080
      - THEME=light
      - ROOT_DIR=/data
      - EXCLUDE=.git,.env
      - AUTH=your_password  # Optional: Enable password authentication
      - AUTH_USER=admin  # Optional: HTTP Basic Auth username (default: weblist)
      - AUTH_PUBLIC_READ=true  # Optional: public browsing and downloads, auth for uploads only
      - SESSION_SECRET=your_secure_key  # Optional: Secret for signing session tokens
      - SESSION_TTL=24h  # Optional: Session timeout duration
      - BRAND_NAME=My Company  # Optional: Display company name in navbar
      - BRAND_COLOR=#3498db  # Optional: Custom color for navbar
      - CUSTOM_FOOTER="<a href='https://example.com'>Example</a> | © 2025"  # Optional: Custom footer text
      - SFTP_ENABLED=true   # Optional: Enable SFTP server
      - SFTP_USER=sftp_user # Optional: Username for SFTP access
      - SFTP_ADDRESS=:2022  # Optional: SFTP port
      - SFTP_KEY=/keys/ssh_key  # Optional: Path to SSH host key, must be outside ROOT_DIR
      - SFTP_AUTHORIZED=/data/authorized_keys  # Optional: Path to authorized_keys file for public key auth
      - SYNTAX_HIGHLIGHT=true  # Optional: Enable syntax highlighting for code files
      - MULTI_SELECT=true  # Optional: Enable multi-file selection and download
      - UPLOAD_ENABLED=true  # Optional: Enable file upload
      - UPLOAD_MAX_SIZE=64  # Optional: Max upload size in MB (default: 64)
      - UPLOAD_OVERWRITE=false  # Optional: Allow overwriting existing files
      - RECURSIVE_MTIME=true  # Optional: Calculate directory mtime from newest nested file
      - TITLE=My File Server  # Optional: Custom title for the site
```
