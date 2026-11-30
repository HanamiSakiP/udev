# udev

**English** | [简体中文](README.zh-CN.md)

All-in-one development toolchain manager.

Configuration, backups, and uninstall backups all live under `~/.udev` (override with `UDEV_HOME`).

## Installation

```bash
go install github.com/hanamisakip/udev@latest
```

Or build directly in this directory:

```bash
go build -o udev .
```

Make sure `$(go env GOPATH)/bin` or `$(go env GOBIN)` is in your `PATH`.

## No Go required: the pure Bash version

`udev.sh` is a pure Bash implementation of the same command set. It only needs `bash`, `tar`, and `git`; downloads require `curl` or `wget`. It is handy on a fresh machine that does not have Go yet. It shares the same `~/.udev/config.yaml` and backup directory, so you can alternate between the Go and Bash versions.

```bash
chmod +x udev.sh
./udev.sh status                            # Run directly
install -m 755 udev.sh ~/.local/bin/udev    # Or install into PATH and run `udev`
```

It supports the same commands and flags as the Go version (including Tab completion):

```bash
udev install --cn pyenv g nvm
udev backup all
udev tools node go
udev repos
udev release
udev uninstall -y -k
```

Run it without downloading or installing:

```bash
# Show status
bash <(curl -fsSL https://raw.githubusercontent.com/HanamiSakiP/udev/main/udev.sh) status

# Install the full toolchain (flags are identical to running locally)
bash <(curl -fsSL https://raw.githubusercontent.com/HanamiSakiP/udev/main/udev.sh) install --cn all

# Use wget when curl is not available
bash <(wget -qO- https://raw.githubusercontent.com/HanamiSakiP/udev/main/udev.sh) status
```

One-command install into `PATH`:

```bash
mkdir -p ~/.local/bin && curl -fsSL https://raw.githubusercontent.com/HanamiSakiP/udev/main/udev.sh -o ~/.local/bin/udev && chmod +x ~/.local/bin/udev
```

> Use `bash <(curl ...)` (process substitution) instead of `curl ... | bash`, so commands that need confirmation, such as `uninstall`, can still read from the terminal.

Differences:

- Requires bash 4.3+ (macOS ships 3.2; install a newer one with `brew install bash` and run `bash udev.sh`), plus GNU tar
- `config show` prints the raw config file; the Go version prints the result merged with defaults
- Automatically falls back to `wget` when `curl` is not installed
- The interactive UI (`udev tui`) is only available in the Go version
- Backup files, directory layout, and shell config rules match the Go version; the two versions can restore each other's backups

## Tab completion

Generate a completion script:

```bash
udev completion bash
udev completion zsh
udev completion fish
```

Install it into the current shell config automatically:

```bash
udev completion install          # Detects the shell from $SHELL
udev completion install zsh      # Or specify it explicitly
```

Or enable it manually:

```bash
# bash
echo 'source <(udev completion bash)' >> ~/.bashrc

# zsh (compinit must already be loaded)
echo 'source <(udev completion zsh)' >> ~/.zshrc

# fish
udev completion fish > ~/.config/fish/completions/udev.fish
```

Once enabled, press Tab after `udev` to complete commands, tool names, tool groups, and flags, for example:

```bash
udev ins<Tab>              # install
udev install py<Tab>       # pyenv
udev install --c<Tab>      # --cn
udev tools p<Tab>          # python
udev config i<Tab>         # init
```

## First run

Any command automatically creates `~/.udev/config.yaml`:

```bash
udev status
udev config path     # Print the config file location
udev config show     # Show the effective configuration
udev config edit     # Edit with $EDITOR
udev config init -f  # Reset to the default configuration
```

## Common commands

```bash
# Interactive dashboard
udev tui

# Version managers: pyenv / g / nvm / rust / fvm
udev status
udev install                 # Install everything (defaults to all)
udev install --cn pyenv g nvm
udev install --force rust
udev backup all
udev restore --force nvm
udev list

# Batch-install development tools
udev tools                   # Defaults to node go python
udev tools node go
udev tools all

# Clone/update repositories in bulk (prefers jj, then git, then gh)
udev repos
udev repos --list            # Only show what would be processed
udev repos --check           # Check which repositories have remote updates
udev repos --tool git        # Force git
udev repos vaultwarden u-ani # Only process matching repositories

# Download GitHub Release files in bulk (prefers gh when logged in)
udev release
udev release --list          # Only list the files that would be downloaded
udev release --dir ~/Downloads iina
udev release someone/repo#*.zip

# Uninstall
udev uninstall -y -k         # Skip confirmation, keep GOPATH
udev uninstall -y pyenv nvm

# Update udev itself (fetch the latest code from GitHub and sync the local source)
udev update
udev update --check          # Only check
udev update --source-only    # Only update ~/.udev/source

# One-command setup for gh login, cloud storage, and a local restic repository
udev setup
udev setup gh                # gh login only
udev setup cloud onedrive    # Create the rclone remote only
udev setup restic            # Initialize the local restic repository only
udev setup status            # Show setup status
```

`udev install` first checks whether a tool is already installed and skips it if so. It then tries to restore from the latest backup first and only installs online when no backup exists. `--force` cleans up and reinstalls.

## Interactive UI (TUI)

```bash
udev          # Opens directly in an interactive terminal
udev tui
```

Opens a dashboard directly in the terminal for viewing and managing toolchains, development tools, repositories, releases, and configuration in one place. The UI uses the alternate screen, and the terminal contents are restored after you press `q` to quit.

The UI supports the mouse: click the top tabs to switch pages, click a list row to select it, double-click a row to run it, click a menu item or confirmation button to run it, and use the wheel to scroll.

| Key | Action |
| --- | --- |
| `1`-`6` / `Tab` | Switch pages (Overview / Tools / Dev Tools / Repos / Releases / Config) |
| `↑` `↓` / `j` `k` | Move the selection or scroll |
| `Enter` | Run the selected item or open the tool action menu |
| `r` | Reload configuration and status |
| `?` | Show/hide the keyboard shortcut help |
| `q` / `Ctrl-C` | Quit |

Page-specific shortcuts:

```text
Tools page     i install (reinstall when installed)  b backup  s restore  u uninstall  a install all missing tools
Dev tools page Enter run selected group  a defaults (node/go/python)  A all (including cargo)
Repos page     Enter update selected  a update all  c check for updates only
Releases page  Enter download selected  a download all  f toggle overwriting existing files
Config page    ↑↓ scroll the merged config; to edit, quit and run udev config edit
Log page       Esc back  ↑↓ scroll  End jump to latest  x cancel the running operation
```

All install, backup, restore, uninstall, clone, and download operations run in the background, and logs appear in the action panel. While an operation is running, press `Esc` to return to the list, or `x` to cancel operations that support cancellation; the status refreshes automatically when it finishes.

> The TUI relies on a Unix terminal and `stty`; it currently supports Linux and macOS. On Windows or in non-interactive environments, continue using the CLI subcommands.

## Self-update and local source

`udev update` fetches the latest version through the GitHub API:

- Prefers a GitHub Release asset, if a binary matching the current system exists
- Otherwise downloads the source, builds it with the local Go toolchain, and replaces the current executable
- `--check` only checks and modifies no files
- `--source-only` only syncs the source and does not replace the binary
- `--force` forces a full re-sync

When built from the default source, udev syncs the current version's source to `~/.udev/source` on every startup; the content is the snapshot compiled into the binary. Running `udev update` replaces that directory wholesale with the latest source from GitHub. You can inspect or modify the source directory directly; the version marker is written to `~/.udev/source/.udev-source-version`.

The update source can be changed in the config file (handy for forks):

```yaml
update:
  repo: HanamiSakiP/udev
  branch: main
```

After modifying the source, run `go generate ./...` once before releasing to regenerate the embedded source archive (`internal/selfupdate/embedded/source.tar.gz`).

## One-command setup for gh / cloud storage / restic

`udev setup` runs three steps in order by default; you can also run a single step:

```bash
udev setup                    # gh + cloud + restic
udev setup gh                 # gh auth login
udev setup cloud pcloud       # Create an rclone remote (pcloud/onedrive/dropbox)
udev setup restic             # Initialize a local restic repository
udev setup status
```

Common options:

```bash
udev setup --name udev                       # Default storage name
udev setup cloud dropbox --name mybackup     # Remote name mybackup-dropbox
udev setup restic --repo /data/restic/udev   # Custom local repository
udev setup gh --token-file ~/.udev/secrets/gh-token
udev setup --secrets-dir ~/.udev/secrets
```

All defaults are stored in the local directory, and password/token files are `0600`:

```text
~/.udev/
├── secrets/
│   ├── gh-token                    # Optional: gh token (saved with --token)
│   └── restic-udev.pass            # restic password
├── rclone/
│   └── rclone.conf                 # rclone config (cloud storage tokens live here)
├── restic/
│   ├── udev/                       # Local restic repository
│   └── udev.env                    # source this to use restic directly
└── source/                         # Tool source code
```

Remote storage and restic repository default names both come from the config:

```yaml
storage:
  default_name: udev                # Default name
  provider: pcloud                  # pcloud | onedrive | dropbox
  remote_name: ""                   # Empty means <name>-<provider>
  restic_repo: ""                   # Empty means ~/.udev/restic/<name>
  secrets_dir: ~/.udev/secrets
  rclone_config: ~/.udev/rclone/rclone.conf
  source_dir: ~/.udev/source
```

Notes:

- pCloud/OneDrive/Dropbox authorization requires a browser or device code the first time; rclone will prompt you
- pCloud optionally accepts `--user` and `--pcloud-password`; the password is saved to a local password file
- restic repositories are created locally by default; run `source ~/.udev/restic/udev.env` before use
- The pure Bash `udev.sh` version does not yet include `update`, `setup`, or source syncing

## Batch clone/update repositories

`udev repos` processes the configured list one by one: it clones a repository when the directory does not exist and updates it when it does, cloning to `~/.udev/git` by default. It automatically detects whether `jj`, `git`, and `gh` are available and prefers `jj` by default; updates use `jj git fetch` or `git pull --ff-only` depending on the repository type.

Default list:

```text
dani-garcia/vaultwarden
h4ckf0r0day/obscura
localsend/localsend
HanamiSakiP/u-ani
HanamiSakiP/u-comic
HanamiSakiP/u-game
HanamiSakiP/udev
```

Change the directory, tool, and list in `~/.udev/config.yaml` by adding repositories under `list`. If an existing config file lacks a `repos` section, running any `udev` command appends the default repository list automatically:

```yaml
repos:
  dir: ~/.udev/git        # Clone root, defaults to ~/.udev/git
  tool: auto              # auto | jj | git | gh; auto prefers jj
  protocol: https         # https | ssh
  list:
    - dani-garcia/vaultwarden
    - h4ckf0r0day/obscura
    - localsend/localsend
    - HanamiSakiP/u-ani
    - HanamiSakiP/u-comic
    - HanamiSakiP/u-game
    - HanamiSakiP/udev
    # Add a new repository with one line
    - owner/new-repo
    # Full URLs and explicit hosts are also supported
    - https://gitlab.com/owner/repo.git
    - gitlab.com/owner/repo
```

Common usage:

```bash
udev repos                     # Clone/update everything in one command
udev repos --list              # Only list, do not run
udev repos --check             # Check which repositories have remote updates
udev repos --jj                # Force cloning with jj
udev repos --tool git          # Force git
udev repos --dir ~/code        # Temporarily use another directory
udev repos vaultwarden u-ani   # Only process matching repositories
udev repos someone/newrepo     # Temporarily clone a repository outside the list
```

Notes:

- `--list` only reads local directory state; `--check` contacts the remote to check for updates
- `--check`: git repositories use `git fetch --dry-run`, which changes no refs; jj repositories use `jj git fetch`, which updates remote bookmarks but does not modify the working copy
- Repositories that are not cloned are only reported as "not cloned" by `--check`; they are not cloned automatically
- `--jj`, `--git`, and `--gh` are shortcuts for `--tool`
- Updating a `jj` repository only runs `jj git fetch`; it does not modify the working copy automatically
- `git` repositories use `git pull --ff-only`; a local divergence reports an error instead of merging
- The `UDEV_REPOS_DIR` and `UDEV_REPOS_TOOL` environment variables override the config

## Download GitHub Release files in bulk

`udev release` downloads files from GitHub Releases as configured. Default list:

```text
iina/iina                       IINA.v*.dmg
gauthierpiarrette/highball      Highball.dmg
shinchiro/mpv-winbuild-cmake    *mpv-x86_64-v3-*.7z
```

Tool selection rules:

- When `gh` is installed and logged in, it prefers `gh release download --repo <repo> --pattern <pattern> --dir <dir>`
- Otherwise it finds the release assets through the GitHub API and downloads them directly (curl/wget are only needed for the Bash version; the Go version uses its built-in HTTP client)
- Use `--tool gh` to force gh or `--tool api` to force the API
- Only files matching the pattern are downloaded; existing files with the same name are skipped, and `--force` overwrites them

Common usage:

```bash
udev release                       # Download the default list to ~/.udev/git/release
udev release --list                # Only list the files that would be downloaded
udev release --dir ~/Downloads     # Specify the download directory
udev release iina highball         # Only download matching repositories
udev release someone/repo#*.zip    # Temporarily download a repository outside the list
udev release --gh                  # Force gh
udev release --api                 # Force the GitHub API
udev release --force               # Overwrite existing files
```

The default directory is `~/.udev/git/release`, and it can be changed in `~/.udev/config.yaml`; if an existing config file lacks a `releases` section, running any `udev` command appends the default list automatically:

```yaml
releases:
  dir: ~/.udev/git/release   # Download directory, defaults to ~/.udev/git/release
  tool: auto             # auto | gh | api; auto prefers gh when logged in
  list:
    - repo: iina/iina
      pattern: IINA.v*.dmg
      # tag: 1.4.0       # Optional, defaults to the latest release
    - repo: gauthierpiarrette/highball
      pattern: Highball.dmg
    - repo: shinchiro/mpv-winbuild-cmake
      pattern: "*mpv-x86_64-v3-*.7z"
```

`UDEV_RELEASES_DIR` and `UDEV_RELEASES_TOOL` override the config; when mirrors are enabled (`USE_CN_MIRROR=1`), API downloads try `mirror.github_proxy` from the config.

## Custom tool list

All download/install entries live under `dev_tools` in `~/.udev/config.yaml`. Edit them directly; no recompilation is needed:

```yaml
dev_tools:
  node:
    nvm_version: lts
    npm:
      - nrm
      - yarn
      - "@playwright/cli@latest"
    commands:                    # Extra commands; failures do not abort
      - dsh plugin --profile web add dsh-pet
    cleanup:
      - nvm cache clear
      - npm cache verify

  go:
    g_version: latest            # Leave empty to skip g install
    packages:
      - github.com/junegunn/fzf@latest
      # When the binary name cannot be inferred from the path, use an object:
      - path: github.com/cli/cli/v2/cmd/gh@latest
        bin: gh
    cleanup:
      - g clean
      - go clean -cache -testcache -modcache

  python:
    pyenv_version: "3.12.3"
    pip_upgrade: true             # Whether to run python -m pip install --upgrade pip
    packages:
      - uv
    cleanup:
      - pip cache purge

  cargo:
    packages:
      - starship
      - name: yazi-build
        args: ["--force", "--git", "https://github.com/sxyazi/yazi.git"]
    cleanup:
      - rm -rf ~/.cargo/git ~/.cargo/registry
```

Skip rules:

- npm: skip when `npm list -g --depth=0 <package>` already contains it
- go: skip when the corresponding binary already exists in `$GOBIN` or `$GOPATH/bin`
- python: skip installing a version when `pyenv versions --bare` already contains it
- cargo: skip when `cargo install --list` already contains the package
- `commands` and `cleanup` are best-effort steps; failures only print a warning and do not abort the main flow

## Configuration file structure

```yaml
mirror:        # Mirror toggles and addresses
paths:         # Backup directory, per-tool install paths, GOPATH
shell:         # Shell files to write environment variables into
managers:      # Install script URLs for each version manager
dev_tools:     # Development tool list
uninstall:     # Uninstall behavior (whether to delete GOPATH by default)
storage:       # Cloud storage, credentials, restic repository, and source directory
update:        # Self-update source (GitHub repo / branch)
repos:         # Directory, tool, and list for batch clone/update
releases:      # Directory, tool, and file list for bulk Release downloads
```

Common environment variables (override the config file):

- `UDEV_HOME`: config/storage directory, defaults to `~/.udev`
- `UDEV_BACKUP_DIR`: backup directory
- `PYENV_ROOT`, `NVM_DIR`, `GOPATH`, `RUSTUP_HOME`, `CARGO_HOME`
- `FVM_CACHE_PATH`, `FVM_INSTALL_DIR`
- `UDEV_REPOS_DIR`, `UDEV_REPOS_TOOL`
- `UDEV_RELEASES_DIR`, `UDEV_RELEASES_TOOL`
- `USE_CN_MIRROR=1` or `UDEV_USE_CN=1`
- `CN_GITHUB_PROXY`, `CN_NODE_MIRROR`, `CN_GO_MIRROR`, `CN_PYTHON_MIRROR`

## Backup layout

```text
~/.udev/
├── config.yaml
├── backups/
│   ├── pyenv/pyenv_backup_20260101120000.tar.gz
│   ├── g/g_backup_20260101120000.tar.gz
│   ├── nvm/nvm_backup_20260101120000.tar.gz
│   ├── rust/rust_backup_20260101120000.tar.gz
│   ├── fvm/fvm_backup_20260101120000.tar.gz
│   └── uninstall/20260101-120000/.bashrc.bak
├── source/                 # Current version's tool source (synced at startup)
├── secrets/                # Password/token files (0600)
├── rclone/rclone.conf      # Cloud storage config
└── restic/<name>/          # Local restic repositories
```

## License

This project is licensed under the [GNU General Public License v3.0](LICENSE).

Copyright (C) 2026 HanamiSakiP

You may redistribute and/or modify it under the terms of the GPL-3.0. The software is provided without any warranty, to the extent permitted by law. See the [LICENSE](LICENSE) file for the full text.
