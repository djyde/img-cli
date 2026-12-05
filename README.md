# imgplug

One command line for every image, video, and speech API. The commands and flags are the same for every vendor; each vendor is a provider plugin, a single TOML file that adapts them to its API.

```sh
imgplug provider add vibetoken           # install a provider plugin
imgplug provider login vibetoken         # save its API key
imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a red apple" --aspect 1:1 -o out/

# same flags, another vendor
imgplug image -m grsai:nano-banana-2.1 "a red apple" --aspect 1:1 -o out/
```

[中文](README.zh-CN.md) · [Website](https://vt-cli.lutaonan.com)

## Install

### macOS and Linux

```sh
curl -fsSL https://vt-cli.lutaonan.com/install.sh | bash
```

This installs `imgplug` into `~/.local/bin`. Run it again to upgrade. Optional environment variables:

| Variable | Effect |
| - | - |
| `IMGPLUG_VERSION` | Install a specific version, such as `v0.2.0` |
| `IMGPLUG_INSTALL_DIR` | Install into another directory |
| `IMGPLUG_DOWNLOAD_URL` | Download from a mirror |

### Windows

In PowerShell:

```powershell
irm https://vt-cli.lutaonan.com/install.ps1 | iex
```

It picks the build for your CPU (x64 or ARM), checks its SHA-256, installs it to `%LOCALAPPDATA%\Programs\imgplug`, and adds that folder to your `PATH`. The same `IMGPLUG_*` variables as above choose the version, folder, or mirror. You can also download the zip from [Releases](https://github.com/djyde/vibetoken-cli/releases) and put `imgplug.exe` anywhere on your `PATH`.

### From source

```sh
go install github.com/djyde/vibetoken-cli/cmd/imgplug@latest
```

## Why imgplug

- **One CLI for every vendor.** `image`, `video`, and `speech` take the same flags everywhere. Switching vendors means changing `-m`.
- **Providers are plugins.** A provider is one TOML file: a request template and where the answer is. No code, no build. Install one from a name, a file, or a URL.
- **Checked before it's sent.** Each model declares the flags and values it accepts, so a wrong value fails at once, not after a paid request.
- **Built for scripts and agents.** JSON output, stable exit codes, dry runs, local task records, and no double charges from retries.

Official providers: `vibetoken`, `routerbase`, `grsai`, `laozhang`. Built-in protocols: OpenAI Images, OpenAI Videos, OpenAI Speech, and Gemini.

## Documentation

| Page | Covers |
| - | - |
| [Quickstart](docs/quickstart.md) | From install to your first image |
| [How it works](docs/how-it-works.md) | The fixed CLI, provider plugins, and built-in protocols |
| [Generating](docs/generating.md) | Images, video, speech, results, and tasks |
| [Using providers](docs/providers.md) | Installing providers, keys, defaults, and hosts |
| [Writing a provider](docs/writing-providers.md) | Connect a new vendor, step by step |
| [Provider file reference](docs/provider-reference.md) | Every key in a provider file |
| [AI agents and scripts](docs/ai-agents.md) | JSON output, exit codes, and safe retries |
| [Command reference](docs/reference.md) | Commands, flags, and environment variables |

To work on imgplug itself, see [CONTRIBUTING.md](CONTRIBUTING.md).
