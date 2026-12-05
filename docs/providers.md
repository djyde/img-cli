# Using providers

[中文](zh-CN/providers.md)

A provider is a plugin that connects img-cli to one vendor. This page covers installing providers, saving their keys, and choosing between them. To write your own, see [Writing a provider](writing-providers.md).

## Official providers

| Name | Vendor | Notes |
| - | - | - |
| `vibetoken` | [VibeToken](https://vibetoken.cn) | Image, video, and speech. Models and their parameters come from the API. Prices in CNY. |
| `routerbase` | [RouterBase](https://routerbase.com) | VibeToken's international service. Same models, separate accounts, prices in USD. Needs `vibetoken` installed too. |
| `grsai` | [Grsai](https://grsai.ai) | Nano Banana image models. Has a mainland China host. |
| `laozhang` | [LaoZhang API](https://docs.laozhang.ai) | Gemini, GPT Image, Muse video, and MiniMax H3. |
| `aihubmix` | [AIHubMix](https://aihubmix.com) | Image and video models from many labs. Models and their parameters come from the API. Prices in USD. Turn on async tasks in the console first. |
| `elevenlabs` | [ElevenLabs](https://elevenlabs.io) | Text to speech and music. `img-cli voices elevenlabs` lists the voices of your account; without `--voice` the voice is George. `--format` takes ElevenLabs formats such as `mp3_44100_128` or `wav_44100`. |

They ship inside the binary but are not active until you add them.

## Install

```sh
img-cli provider add vibetoken                          # an official provider
img-cli provider add someone/img-cli-acme               # img-cli.toml in a GitHub repository
img-cli provider add ./acme.toml                        # a file on disk
img-cli provider add https://example.com/acme.toml      # a URL
```

`add` checks the file and copies it into the providers directory. For a file from GitHub or a URL, it first shows where your API key will be sent and asks to continue. `img-cli provider update` fetches installed providers again from where they came from.

A provider can extend another, as `routerbase` extends `vibetoken`. Install the parent too; `add` reminds you.

The first provider you add becomes the default.

## Save a key

```sh
img-cli provider login grsai
```

Each provider has its own key. Where keys are stored, and the order img-cli looks for them in, is in [Authentication](authentication.md).

## See what is installed

```sh
$ img-cli provider list
NAME         TITLE         BASE URL                 KEY
grsai        Grsai         https://grsaiapi.com     keyring
laozhang     LaoZhang API  https://api.laozhang.ai  env
vibetoken *  VibeToken     https://vibetoken.cn     keyring
```

`*` marks the default provider. `KEY` says where the key comes from, or `none`.

## Choose a provider

Every model reference names its provider: `-m grsai:nano-banana-2.1`. Set a default to leave it out:

```sh
img-cli provider default vibetoken
img-cli image -m bytedance/seedream-5.0-flash "a fox"
```

## Regional hosts

Some vendors run more than one endpoint. A plugin lists them under `[hosts]`; pick one per provider:

```sh
$ img-cli provider host grsai
* default  https://grsaiapi.com
  cn       https://grsai.dakka.com.cn
$ img-cli provider host grsai cn
```

`img-cli provider host grsai default` goes back. Tasks remember the host they were sent to.

## Model lists

Some plugins list their models in the file; others read them from the vendor's API and cache them for a day. `img-cli models refresh` picks up new models sooner; see [Models and parameters](models.md#where-model-lists-come-from).

## Try a provider without installing it

`--provider-file` loads a file for one command, in place of any installed provider with the same name. Combined with `--dry-run`, it shows exactly what a plugin would send:

```sh
img-cli --provider-file ./acme.toml image -m acme:pic-1 "a fox" --dry-run
```

## Remove

```sh
img-cli provider remove grsai
```

This deletes the plugin file, its saved key, and its cached model list. Task records stay.

## Where files live

| What | Where |
| - | - |
| Installed providers | `<config>/img-cli/providers/<name>.toml` |
| Config (default provider, hosts, file keys) | `<config>/img-cli/config.json` |
| Task records | `<config>/img-cli/tasks/` |
| Model list cache | `<cache>/img-cli/<name>/` |

`<config>` is `~/Library/Application Support` on macOS, `~/.config` on Linux, and `%AppData%` on Windows; `<cache>` is the matching cache directory. `IMG_CLI_CONFIG_DIR` moves everything into one directory.
