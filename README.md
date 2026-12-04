# vibetoken

The command-line client for [VibeToken](https://vibetoken.cn): generate images, video, 3D models, and speech; browse models, parameters, and pricing; check costs and your balance.

> Chat completion models are not supported yet.

[中文](README.zh-CN.md) · [Website](https://vt-cli.lutaonan.com)

## Install

### macOS and Linux

```sh
curl -fsSL https://vt-cli.lutaonan.com/install.sh | bash
```

This installs `vibetoken` into `~/.local/bin`. Run it again to upgrade. Optional environment variables:

| Variable | Effect |
| - | - |
| `VIBETOKEN_VERSION` | Install a specific version, such as `v0.1.0` |
| `VIBETOKEN_INSTALL_DIR` | Install into another directory |
| `VIBETOKEN_DOWNLOAD_URL` | Download from a mirror |

### Windows

In PowerShell:

```powershell
$dir = "$env:LOCALAPPDATA\Programs\vibetoken"
New-Item -ItemType Directory -Force $dir | Out-Null
Invoke-WebRequest https://github.com/djyde/vibetoken-cli/releases/latest/download/vibetoken_windows_amd64.zip -OutFile "$env:TEMP\vibetoken.zip"
Expand-Archive "$env:TEMP\vibetoken.zip" $dir -Force
[Environment]::SetEnvironmentVariable("Path", [Environment]::GetEnvironmentVariable("Path", "User") + ";$dir", "User")
```

Open a new terminal afterwards. On ARM devices, use `vibetoken_windows_arm64.zip`. You can also download the zip from [Releases](https://github.com/djyde/vibetoken-cli/releases) and put `vibetoken.exe` anywhere on your `PATH`.

### From source

```sh
go install github.com/djyde/vibetoken-cli/cmd/vibetoken@latest
```

## Quick start

```sh
vibetoken auth login                                  # save your API key
vibetoken models list --modality image                # pick a model
vibetoken image create -m bytedance/seedream-5.0-flash "a red apple" --dir ./out
```

Walk through it in the [Quickstart](docs/quickstart.md).

## Documentation

| Page | Covers |
| - | - |
| [Quickstart](docs/quickstart.md) | From install to your first image |
| [Authentication](docs/authentication.md) | Saving your key, CI, and environment variables |
| [Models and parameters](docs/models.md) | Finding a model and passing its options |
| [Generating](docs/generating.md) | Images, video, 3D, speech, and long-running tasks |
| [Costs and balance](docs/billing.md) | Prices, what a task cost, and your balance |
| [AI agents and scripts](docs/ai-agents.md) | JSON output, exit codes, and safe retries |
| [Reference](docs/reference.md) | Commands, global options, and settings |

Using an AI agent? Paste the snippet from [AI agents and scripts](docs/ai-agents.md#give-your-agent-the-cli) into its instructions.

To work on the CLI itself, see [CONTRIBUTING.md](CONTRIBUTING.md).
