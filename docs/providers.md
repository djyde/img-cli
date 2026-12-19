# Using providers

[中文](zh-CN/providers.md)

A provider is a plugin that connects img-cli to one vendor. This page covers installing providers, saving their keys, and choosing between them. To write your own, see [Writing a provider](writing-providers.md).

## Official providers

| Name | Vendor | Notes |
| - | - | - |
| `vibetoken` | [VibeToken](https://vibetoken.cn/ref/1a64d03b-c1cd-40e4-ac6d-267f48426b76) | Image, video, and speech. Models and their parameters come from the API. Prices in CNY. |
| `routerbase` | [RouterBase](https://routerbase.com) | VibeToken's international service with its own catalog and accounts. Prices in USD. Needs `vibetoken` installed too. |
| `grsai` | [Grsai](https://grsai.ai) | Nano Banana and GPT Image models; Wan, MiniMax H3 and Agnes video. Has a mainland China host. |
| `laozhang` | [LaoZhang API](https://docs.laozhang.ai) | Nano Banana, GPT Image, FLUX 3, Seedream, and Grok Imagine images; Muse and MiniMax H3 video. |
| `aihubmix` | [AIHubMix](https://aihubmix.com) | Image and video models from many labs. Models and their parameters come from the API. Prices in USD. Turn on async tasks in the console first. |
| `elevenlabs` | [ElevenLabs](https://elevenlabs.io) | Text to speech and music. `img-cli voices elevenlabs` lists the voices of your account; without `--voice` the voice is George. `--format` takes ElevenLabs formats such as `mp3_44100_128` or `wav_44100`. |
| `openai` | [OpenAI](https://developers.openai.com/api/docs) | GPT Image 2.6/2.5 generation and editing (up to 16 reference images) and text to speech. OpenAI shut down its Sora video API in September 2026. |
| `google` | [Google Gemini API](https://aistudio.google.com/docs) | Google's own API: Nano Banana images, Gemini Omni Flash video, Gemini 3.8 TTS. Key from `GEMINI_API_KEY`. |
| `xai` | [xAI](https://x.ai/api/imagine) | Grok Imagine images (up to 5 refs) and video up to 1080p and 15 s, with first and last frames and reference images. |
| `recraft` | [Recraft](https://www.recraft.ai/docs/api-reference/introduction) | Recraft V4.1, V4, V3, and V2: raster up to 2K and SVG output. `--ref` images become a style reference. |
| `together` | [Together AI](https://www.together.ai) | FLUX.2, Kontext, Nano Banana, Seedream, and Qwen images; Veo 3.1, Seedance, and Wan 2.7 video; Kokoro, Orpheus, Qwen3 TTS, and Cartesia speech. Image inputs must be public URLs. Prices in USD. |
| `deepinfra` | [DeepInfra](https://deepinfra.com) | FLUX.2, FLUX.1, Nano Banana, Seedream 5.5, Qwen Image, and SD 3.5 images; Kokoro, Qwen3 TTS, Orpheus, and Chatterbox speech. Prices in USD. |
| `replicate` | [Replicate](https://replicate.com/collections/official) | Official models from many labs: FLUX, Nano Banana, Seedream, Ideogram, Recraft; Veo, Kling, Seedance, Wan, Hailuo; MiniMax, ElevenLabs, and Gemini speech; Lyria, MiniMax, and Stable Audio music. Key from `REPLICATE_API_TOKEN`. |
| `luma` | [Luma AI](https://lumalabs.ai/api) | Ray 2 video (text, first and last frame) and Photon images. Input files must be public URLs. |
| `openrouter` | [OpenRouter](https://openrouter.ai) | Gemini, GPT Image, Seedream, FLUX and more images; Veo, Seedance, Wan video; ElevenLabs, Gemini and other speech. Prices in USD. |
| `fal` | [fal.ai](https://fal.ai) | 54 curated models on fal's queue: Nano Banana, FLUX, Seedream, Qwen Image, Ideogram, Recraft; Veo 3.1, Kling, Seedance, Wan, MiniMax H3, PixVerse; ElevenLabs, MiniMax, and Gemini speech; MiniMax, Lyria, Stable Audio, and ElevenLabs music. `fal:google/nano-banana-3` selects the endpoint for generation, edits, SVG, layers or upscaling automatically. |
| `bfl` | [Black Forest Labs](https://bfl.ai) | FLUX 3.1, FLUX 3, FLUX.2, Kontext, FLUX1.1 pro/ultra, and Fill images; FLUX 3 video with audio. Regional hosts `eu` and `us`. Costs in credits. |
| `runway` | [Runway](https://docs.dev.runwayml.com) | Gen-4.5 and Gen-4 video and images, plus Veo, Kling, Seedance, GPT Image, Gemini and more hosted by Runway; ElevenLabs speech, sound effects (as `music`), and music. Use `--aspect 16:9 --size 2K` for Nano Banana 3. Other models use pixel sizes such as `--aspect 1280:720`. Costs in credits. |
| `cartesia` | [Cartesia](https://cartesia.ai) | Sonic text to speech in 44 languages. `--voice` takes any voice id from the Voice Library. |
| `azure` | [Azure OpenAI](https://learn.microsoft.com/azure/foundry/openai/) | GPT Image, text to speech, and Sora 2 on your own resource. Set its endpoint with `img-cli provider host azure https://<resource>.openai.azure.com/openai`. Model ids are deployment names. |
| `stability` | [Stability AI](https://docs.stability.ai) | Stable Image Ultra and Core, Stable Diffusion 3.5 with image to image, and Stable Audio 3.0 and 2.5. `--ref` takes local files only. |
| `ideogram` | [Ideogram](https://developer.ideogram.ai) | Ideogram 4.6, 4.5, 4.0, 3.0, and auto. Quality and speed levels are separate models. Style, character, and edit references; `--ref` takes local files only. |
| `minimax` | [MiniMax](https://platform.minimax.io) | MiniMax H3 and Hailuo video, H3-Image and image-01 images (up to 16 reference images), speech-2.8 text to speech, and Music 3.0. Mainland China accounts use `img-cli provider host minimax cn`. `img-cli voices minimax` lists system voices and your cloned and designed ones; without `--voice` the voice is English_Graceful_Lady. Key from `MINIMAX_API_KEY`. |
| `volcengine` | [Volcengine Ark](https://www.volcengine.com/product/ark) | Doubao Seedream 5.5, 5.0, 4.5, and 4.0 images (up to 14 reference images), Seedance 2.5 and 2.0 video up to 4K and 30 s, and Seed-Audio 1.5 speech. `--size` is a tier such as `2K` or `WIDTHxHEIGHT`; there is no `--aspect` for images. `--voice` takes a Doubao speaker id. Key from `ARK_API_KEY`. Prices in CNY. |
| `bailian` | [Alibaba Cloud Bailian](https://bailian.console.aliyun.com) | Qwen-Image 3.0, 2.1, and 2.0 and Wan 2.7 images with editing (up to 10 reference images), Wan 3.0 video up to 30 s, HappyHorse 1.1 and Wan 2.7 video, and Qwen-Audio and Qwen3 text to speech. `--size` is `WIDTH*HEIGHT`, such as `2048*2048`; there is no `--aspect` for images. Beijing by default; Singapore, US, and Hong Kong accounts use `img-cli provider host bailian intl` (or `us`, `hk`), and a workspace host such as `https://<WorkspaceId>.cn-beijing.maas.aliyuncs.com` also works. Key from `DASHSCOPE_API_KEY`. Prices in CNY. |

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
grsai        Grsai         https://grsaiapi.com     file
laozhang     LaoZhang API  https://api.laozhang.ai  env
vibetoken *  VibeToken     https://vibetoken.cn     file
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
