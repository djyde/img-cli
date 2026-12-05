# Command reference

[中文](zh-CN/reference.md)

Every command and flag. `imgplug <command> --help` shows the same with examples.

## Generate

| Command | Does |
| - | - |
| `image [prompt]` | Generate images |
| `video [prompt]` | Generate a video |
| `speech [text]` | Turn text into speech |

| Flag | Commands | Meaning |
| - | - | - |
| `-m`, `--model` | all | `provider:model`, or a model of the default provider (required) |
| `-p`, `--prompt` | all | Prompt, or `-` for stdin; or pass it as arguments |
| `--aspect` | image, video | `W:H` or `auto` |
| `--size` | image | `1K`, `2K`, `4K`, or `WIDTHxHEIGHT` |
| `-n`, `--n` | image | Number of images |
| `--resolution` | video | `480p`, `720p`, `1080p`, `2k`, `4k` |
| `--duration` | video | Whole seconds |
| `--audio` | video | Generate a soundtrack; `--audio=false` to turn it off |
| `--seed` | image, video | Random seed |
| `--negative` | image, video | What to leave out |
| `--ref` | image, video | Reference image, URL or file; repeatable |
| `--first-frame`, `--last-frame` | video | Image, URL or file |
| `--voice`, `--speed`, `--format` | speech | Voice id, speed, audio format |
| `-o`, `--out` | all | Save results into a directory, or to a file when there is one result |
| `--no-wait` | image, video | Return right after submitting |
| `--timeout` | all | How long to wait (default 20m) |
| `--poll-interval` | all | Time between checks (default from the provider) |

## Models

| Command | Does |
| - | - |
| `models list [--provider p] [--kind k]` | List models of installed providers |
| `models show <provider:model>` | Show the flags and values a model accepts |
| `models refresh [provider]` | Forget cached model lists and parameters |

## Tasks

| Command | Does |
| - | - |
| `task get <task> [-o out]` | Show a task, checking the provider when it is unfinished |
| `task wait <task> [-o out]` | Wait for a task; takes `--timeout` and `--poll-interval` |
| `task list [--limit n]` | Recent tasks, newest first (default 20; 0 for all) |

## Providers

| Command | Does |
| - | - |
| `provider add <name\|file\|url>` | Install or update a provider |
| `provider list` | Installed providers, their base URL, and key source |
| `provider remove <name>` | Uninstall; also deletes its key and cache |
| `provider login <name> [--file]` | Save its API key |
| `provider logout <name>` | Delete its saved key |
| `provider default <name>` | Use it when `-m` names only a model |
| `provider host <name> [host]` | Show or pick a regional host |

## Other

| Command | Does |
| - | - |
| `balance [--provider p]` | Account balances |
| `version` | Print the version |

## Global flags

| Flag | Meaning |
| - | - |
| `--json` | Print results as JSON, errors as JSON on stderr |
| `-q`, `--quiet` | Hide progress messages |
| `-v`, `--verbose` | Log each HTTP request to stderr |
| `--dry-run` | Print the request instead of sending it |
| `--provider-file <file>` | Use this provider file instead of the installed one with the same name; repeatable |
| `--http-timeout` | Timeout for one HTTP request (default 10m) |
| `--max-retries` | Retries for rate limits and for requests that are safe to repeat (default 2) |

## Environment variables

| Variable | Meaning |
| - | - |
| `IMGPLUG_<NAME>_KEY` | API key for provider `<name>`; dashes become underscores |
| `IMGPLUG_CONFIG_DIR` | Keep config, providers, tasks, and cache in this directory |
| `IMGPLUG_VERSION`, `IMGPLUG_INSTALL_DIR`, `IMGPLUG_DOWNLOAD_URL` | Installer options; see [Installation](../README.md#install) |

## Exit codes

0 ok, 1 error, 2 usage, 3 auth, 4 not found, 5 rate limited, 6 insufficient credits, 7 generation failed, 8 wait timed out, 9 network, 130 interrupted. See [AI agents and scripts](ai-agents.md#exit-codes).
