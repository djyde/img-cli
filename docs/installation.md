# Installation

[中文](zh-CN/installation.md)

img-cli is a single binary with no runtime to install. It runs on macOS, Linux, and Windows, on x64 and ARM.

## macOS and Linux

```sh
curl -fsSL https://img-cli.dev/install.sh | bash
```

The script picks the build for your system, checks its SHA-256, and installs `img-cli` into `~/.local/bin`.

| Variable | Effect |
| - | - |
| `IMG_CLI_VERSION` | Install a specific version, such as `v0.2.0` |
| `IMG_CLI_INSTALL_DIR` | Install into another directory |
| `IMG_CLI_DOWNLOAD_URL` | Download from a mirror |

```sh
IMG_CLI_INSTALL_DIR="$HOME/bin" curl -fsSL https://img-cli.dev/install.sh | bash
```

## Windows

In PowerShell:

```powershell
irm https://img-cli.dev/install.ps1 | iex
```

It picks the build for your CPU, checks its SHA-256, installs it to `%LOCALAPPDATA%\Programs\img-cli`, and adds that folder to your `PATH`. The same `IMG_CLI_*` variables choose the version, folder, or mirror.

## Manual download

Download the archive for your system from [Releases](https://github.com/djyde/img-cli/releases) and put `img-cli` (or `img-cli.exe`) anywhere on your `PATH`.

## From source

With Go installed:

```sh
go install github.com/djyde/img-cli/cmd/img-cli@latest
```

## Verify the installation

```sh
img-cli version
```

If the shell cannot find `img-cli`, the install directory is not on your `PATH`; the installer prints the line to add to your shell profile.

## Upgrade

```sh
img-cli upgrade --check   # check without downloading the archive
img-cli upgrade           # install the latest stable release
```

`upgrade` checks GitHub Releases, downloads the build for your platform, and verifies its SHA-256 before replacing the executable you ran. It skips the download if your version is current or newer. You need write access to the installation directory.

Your keys, settings, task history, and installed providers stay unchanged. Run `img-cli provider update` separately to refresh provider files.

If your version predates `upgrade`, run the installer again. For development builds, `--check` shows the latest stable version, but `upgrade` won't overwrite your build.

## Uninstall

Delete the binary, then, to remove providers, saved keys, and task records, the config directory listed in [Using providers](providers.md#where-files-live).

## Next

- [Save a provider's key](authentication.md)
- [Run your first generation](quickstart.md)
