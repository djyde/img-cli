# Using providers

[中文](zh-CN/providers.md)

A provider is a plugin that connects imgplug to one vendor. This page covers installing providers, saving their keys, and choosing between them. To write your own, see [Writing a provider](writing-providers.md).

## Official providers

| Name | Vendor | Notes |
| - | - | - |
| `vibetoken` | [VibeToken](https://vibetoken.cn) | Image, video, and speech. Models and their parameters come from the API. Prices in CNY. |
| `routerbase` | [RouterBase](https://routerbase.com) | VibeToken's international service. Same models, separate accounts, prices in USD. Needs `vibetoken` installed too. |
| `grsai` | [Grsai](https://grsai.ai) | Nano Banana image models. Has a mainland China host. |
| `laozhang` | [LaoZhang API](https://docs.laozhang.ai) | Gemini, GPT Image, Muse video, and MiniMax H3. |

They ship inside the binary but are not active until you add them.

## Install

```sh
imgplug provider add vibetoken                          # an official provider
imgplug provider add ./acme.toml                        # a file on disk
imgplug provider add https://example.com/acme.toml      # a URL
```

`add` checks the file and copies it into the providers directory. Adding a file with the same `name` replaces the old one, which is also how you update a provider.

A provider can extend another, as `routerbase` extends `vibetoken`. Install the parent too; `add` reminds you.

The first provider you add becomes the default.

## Save a key

```sh
imgplug provider login grsai             # hidden prompt
echo "$KEY" | imgplug provider login grsai
imgplug provider login grsai --file      # config file instead of the keychain
```

Each provider has its own key. imgplug looks for it in this order:

1. `$IMGPLUG_<NAME>_KEY`, such as `IMGPLUG_GRSAI_KEY` or `IMGPLUG_MY_VENDOR_KEY` for `my-vendor`;
2. the variable the plugin names in `auth.env`, if any; LaoZhang reads `LAOZHANG_API_KEY`;
3. the system keychain (macOS Keychain, Windows Credential Manager, Secret Service on Linux);
4. the config file, readable only by you.

`imgplug provider logout <name>` deletes a saved key.

## See what is installed

```sh
$ imgplug provider list
NAME         TITLE         BASE URL                 KEY
grsai        Grsai         https://grsaiapi.com     keyring
laozhang     LaoZhang API  https://api.laozhang.ai  env
vibetoken *  VibeToken     https://vibetoken.cn     keyring
```

`*` marks the default provider. `KEY` says where the key comes from, or `none`.

## Choose a provider

Every model reference names its provider: `-m grsai:nano-banana-2.1`. Set a default to leave it out:

```sh
imgplug provider default vibetoken
imgplug image -m bytedance/seedream-5.0-flash "a fox"
```

## Regional hosts

Some vendors run more than one endpoint. A plugin lists them under `[hosts]`; pick one per provider:

```sh
$ imgplug provider host grsai
* default  https://grsaiapi.com
  cn       https://grsai.dakka.com.cn
$ imgplug provider host grsai cn
```

`imgplug provider host grsai default` goes back. Tasks remember the host they were sent to.

## Model lists

Some plugins list their models in the file; others read them from the vendor's API. Lists and model parameters read from an API are cached for a day. To pick up new models sooner:

```sh
imgplug models refresh            # every provider
imgplug models refresh vibetoken
```

## Try a provider without installing it

`--provider-file` loads a file for one command, in place of any installed provider with the same name. Combined with `--dry-run`, it shows exactly what a plugin would send:

```sh
imgplug --provider-file ./acme.toml image -m acme:pic-1 "a fox" --dry-run
```

## Remove

```sh
imgplug provider remove grsai
```

This deletes the plugin file, its saved key, and its cached model list. Task records stay.

## Where files live

| What | Where |
| - | - |
| Installed providers | `<config>/imgplug/providers/<name>.toml` |
| Config (default provider, hosts, file keys) | `<config>/imgplug/config.json` |
| Task records | `<config>/imgplug/tasks/` |
| Model list cache | `<cache>/imgplug/<name>/` |

`<config>` is `~/Library/Application Support` on macOS, `~/.config` on Linux, and `%AppData%` on Windows; `<cache>` is the matching cache directory. `IMGPLUG_CONFIG_DIR` moves everything into one directory.
