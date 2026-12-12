# img-cli

Let your agent generate images, video, speech, and music with your own API keys. The commands and flags are the same for every vendor, and each vendor is a provider plugin, a single TOML file that adapts them to its API.

```sh
img-cli provider add vibetoken           # install a provider plugin
img-cli provider login vibetoken         # save its API key
img-cli image -m vibetoken:bytedance/seedream-5.0-flash "a red apple" --aspect 1:1 -o out/

# same flags, another vendor
img-cli image -m grsai:nano-banana-2.1 "a red apple" --aspect 1:1 -o out/
```

[中文](README.zh-CN.md) · [Website](https://img-cli.dev)

## Install

### macOS and Linux

```sh
curl -fsSL https://img-cli.dev/install.sh | bash
```

This installs `img-cli` into `~/.local/bin`. Optional environment variables:

| Variable | Effect |
| - | - |
| `IMG_CLI_VERSION` | Install a specific version, such as `v0.2.0` |
| `IMG_CLI_INSTALL_DIR` | Install into another directory |
| `IMG_CLI_DOWNLOAD_URL` | Download from a mirror |

### Windows

In PowerShell:

```powershell
irm https://img-cli.dev/install.ps1 | iex
```

It picks the build for your CPU (x64 or ARM), checks its SHA-256, installs it to `%LOCALAPPDATA%\Programs\img-cli`, and adds that folder to your `PATH`. The same `IMG_CLI_*` variables as above choose the version, folder, or mirror. You can also download the zip from [Releases](https://github.com/djyde/img-cli/releases) and put `img-cli.exe` anywhere on your `PATH`.

### From source

```sh
go install github.com/djyde/img-cli/cmd/img-cli@latest
```

### Upgrade

Run `img-cli upgrade` to install the latest stable release, or `img-cli upgrade --check` to check without installing. Update installed providers separately with `img-cli provider update`.

## Why img-cli

- **Your own API keys.** img-cli calls each vendor's API with the key from your account there, and you pay the vendor directly. Keys are stored where img-cli runs, in a config file only you can read.
- **One CLI for every vendor.** `image`, `video`, `speech`, and `music` take the same flags everywhere. Switching vendors means changing `-m`.
- **Providers are plugins.** A provider is one TOML file: a request template and where the answer is. No code, no build. Install one from a name, a file, or a URL.
- **Checked before it's sent.** Each model declares the flags and values it accepts, so a wrong value fails at once, not after a paid request.
- **Built for scripts and agents.** JSON output, stable exit codes, dry runs, local task records, and no double charges from retries.

Official providers: `vibetoken`, `routerbase`, `grsai`, `laozhang`, `aihubmix`, `elevenlabs`, `openai`, `google`, `xai`, `recraft`, `together`, `deepinfra`, `replicate`, `luma`, `openrouter`, `fal`, `bfl`, `runway`, `cartesia`, `azure`, `stability`, `ideogram`, `minimax`, `volcengine`, `bailian`. Built-in protocols: OpenAI Images, OpenAI Videos, OpenAI Speech, and Gemini.

## Documentation

The full documentation is at <https://img-cli.dev/docs/>, and in [`docs/`](docs/index.md):

- **Getting started:** [Introduction](docs/introduction.md), [Installation](docs/installation.md), [Authentication](docs/authentication.md), [Quickstart](docs/quickstart.md)
- **Concepts:** [How it works](docs/how-it-works.md), [Models and parameters](docs/models.md), [Tasks and results](docs/tasks.md), [Output and exit codes](docs/output.md)
- **Guides:** [Images](docs/images.md), [Video](docs/video.md), [Speech](docs/speech.md), [Music](docs/music.md), [AI agents](docs/ai-agents.md), [Scripts and CI](docs/ci.md)
- **Plugins:** [Using providers](docs/providers.md), [Writing a provider](docs/writing-providers.md), [Provider file reference](docs/provider-reference.md)
- **Commands:** [Overview](docs/commands/overview.md), [image](docs/commands/image.md), [upscale](docs/commands/image.md#upscale), [video](docs/commands/video.md), [speech](docs/commands/speech.md), [music](docs/commands/music.md), [provider](docs/commands/provider.md), [models](docs/commands/models.md), [voices](docs/commands/voices.md), [task](docs/commands/task.md), [balance](docs/commands/balance.md)
- **Resources:** [FAQ](docs/faq.md), [Troubleshooting](docs/troubleshooting.md)

To work on img-cli itself, see [CONTRIBUTING.md](CONTRIBUTING.md).
