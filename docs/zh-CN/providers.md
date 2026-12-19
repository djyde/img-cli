# 使用 provider

[English](../providers.md)

provider 是把 img-cli 连接到某一家厂商的插件。本页介绍如何安装 provider、保存 API key，以及在多个 provider 之间选择。想自己写一个，见[编写 provider](writing-providers.md)。

## 官方 provider

| 名称 | 厂商 | 说明 |
| - | - | - |
| `vibetoken` | [VibeToken](https://vibetoken.cn/ref/1a64d03b-c1cd-40e4-ac6d-267f48426b76) | 图像、视频和语音。模型及其参数从 API 获取。以 CNY 计价。 |
| `routerbase` | [RouterBase](https://routerbase.com) | VibeToken 的国际版服务。模型目录和账号独立，以 USD 计价。需要同时安装 `vibetoken`。 |
| `grsai` | [Grsai](https://grsai.ai) | Nano Banana、GPT Image 图像模型；Wan、MiniMax H3、Agnes 视频模型。有中国大陆 host。 |
| `laozhang` | [LaoZhang API](https://docs.laozhang.ai) | Nano Banana、GPT Image、FLUX 3、Seedream 和 Grok Imagine 图像；Muse 和 MiniMax H3 视频。 |
| `aihubmix` | [AIHubMix](https://aihubmix.com) | 聚合多家图像和视频模型，模型及其参数来自 API，美元计费。需先在控制台开启异步任务。 |
| `elevenlabs` | [ElevenLabs](https://elevenlabs.io) | 语音合成和音乐。`img-cli voices elevenlabs` 列出账号里的音色，不传 `--voice` 时为 George。`--format` 用 ElevenLabs 的格式，如 `mp3_44100_128` 或 `wav_44100`。 |
| `openai` | [OpenAI](https://developers.openai.com/api/docs) | GPT Image 2.6/2.5 图像生成与编辑（最多 16 张参考图）及语音合成。OpenAI 的 Sora 视频 API 已于 2026 年 9 月停用。 |
| `google` | [Google Gemini API](https://aistudio.google.com/docs) | Google 官方 API：Nano Banana 图像、Gemini Omni Flash 视频、Gemini 3.8 TTS 语音。密钥读取 `GEMINI_API_KEY`。 |
| `xai` | [xAI](https://x.ai/api/imagine) | Grok Imagine 图片（最多 5 张参考图）和视频（最高 1080p、15 秒，支持首尾帧与参考图）。 |
| `recraft` | [Recraft](https://www.recraft.ai/docs/api-reference/introduction) | Recraft V4.1、V4、V3、V2：最高 2K 位图与 SVG 矢量图。`--ref` 图片作为风格参考。 |
| `together` | [Together AI](https://www.together.ai) | FLUX.2、Kontext、Nano Banana、Seedream、Qwen 图片；Veo 3.1、Seedance、Wan 2.7 视频；Kokoro、Orpheus、Qwen3 TTS、Cartesia 语音。图片输入须为公开 URL。按美元计费。 |
| `deepinfra` | [DeepInfra](https://deepinfra.com) | FLUX.2、FLUX.1、Nano Banana、Seedream 5.5、Qwen Image、SD 3.5 图片；Kokoro、Qwen3 TTS、Orpheus、Chatterbox 语音。按美元计费。 |
| `replicate` | [Replicate](https://replicate.com/collections/official) | 多家厂商的官方模型：FLUX、Nano Banana、Seedream、Ideogram、Recraft；Veo、Kling、Seedance、Wan、海螺；MiniMax、ElevenLabs、Gemini 语音；Lyria、MiniMax、Stable Audio 音乐。密钥读取 `REPLICATE_API_TOKEN`。 |
| `luma` | [Luma AI](https://lumalabs.ai/api) | Ray 2 视频（文生视频、首尾帧）和 Photon 图片。输入文件须为公开 URL。 |
| `openrouter` | [OpenRouter](https://openrouter.ai) | Gemini、GPT Image、Seedream、FLUX 等图片；Veo、Seedance、Wan 视频；ElevenLabs、Gemini 等语音。按美元计费。 |
| `fal` | [fal.ai](https://fal.ai) | fal 队列上精选的 54 个模型：Nano Banana、FLUX、Seedream、Qwen Image、Ideogram、Recraft；Veo 3.1、Kling、Seedance、Wan、MiniMax H3、PixVerse；ElevenLabs、MiniMax、Gemini 语音；MiniMax、Lyria、Stable Audio、ElevenLabs 音乐。`fal:google/nano-banana-3` 会自动选择生成、编辑、SVG、拆层或放大端点。 |
| `bfl` | [Black Forest Labs](https://bfl.ai) | FLUX 3.1、FLUX 3、FLUX.2、Kontext、FLUX1.1 pro/ultra 和 Fill 图像；带音频的 FLUX 3 视频。区域 host `eu` 和 `us`。费用以积分计。 |
| `runway` | [Runway](https://docs.dev.runwayml.com) | Gen-4.5、Gen-4 视频与图像，以及 Runway 托管的 Veo、Kling、Seedance、GPT Image、Gemini 等；ElevenLabs 语音、音效（归入 `music`）和音乐。Nano Banana 3 用 `--aspect 16:9 --size 2K`，其他模型用像素值，如 `--aspect 1280:720`。费用以积分计。 |
| `cartesia` | [Cartesia](https://cartesia.ai) | Sonic 语音合成，支持 44 种语言。`--voice` 可用语音库中的任意语音 ID。 |
| `azure` | [Azure OpenAI](https://learn.microsoft.com/azure/foundry/openai/) | 在你自己的资源上使用 GPT Image、语音合成和 Sora 2。用 `img-cli provider host azure https://<resource>.openai.azure.com/openai` 设置接入地址。模型 ID 即部署名称。 |
| `stability` | [Stability AI](https://docs.stability.ai) | Stable Image Ultra 与 Core、支持图生图的 Stable Diffusion 3.5、Stable Audio 3.0 与 2.5。`--ref` 仅支持本地文件。 |
| `ideogram` | [Ideogram](https://developer.ideogram.ai) | Ideogram 4.6、4.5、4.0、3.0 及自动选择。画质与速度档位是独立模型。支持风格、角色与编辑参考图；`--ref` 仅支持本地文件。 |
| `minimax` | [MiniMax](https://platform.minimax.io) | MiniMax H3 与海螺视频，H3-Image 与 image-01 图像（最多 16 张参考图），speech-2.8 语音合成，Music 3.0 音乐。中国大陆账号使用 `img-cli provider host minimax cn`。`img-cli voices minimax` 列出系统音色及你克隆、设计的音色；不填 `--voice` 时为 English_Graceful_Lady。密钥读取 `MINIMAX_API_KEY`。 |
| `volcengine` | [火山方舟](https://www.volcengine.com/product/ark) | 豆包 Seedream 5.5、5.0、4.5、4.0 图像（最多 14 张参考图），Seedance 2.5、2.0 视频（最高 4K、30 秒），Seed-Audio 1.5 语音。`--size` 填档位（如 `2K`）或 `宽x高`；图像不支持 `--aspect`。`--voice` 填豆包音色 id。密钥读取 `ARK_API_KEY`。价格以人民币计。 |
| `bailian` | [阿里云百炼](https://bailian.console.aliyun.com) | 千问 Qwen-Image 3.0、2.1、2.0 与万相 2.7 图像，支持编辑（最多 10 张参考图），万相 3.0 视频（最长 30 秒），HappyHorse 1.1 与万相 2.7 视频，Qwen-Audio 与 Qwen3 语音合成。`--size` 填 `宽*高`，如 `2048*2048`；图像不支持 `--aspect`。默认北京地域；新加坡、美国、香港账号使用 `img-cli provider host bailian intl`（或 `us`、`hk`），也可填业务空间专属域名，如 `https://<WorkspaceId>.cn-beijing.maas.aliyuncs.com`。密钥读取 `DASHSCOPE_API_KEY`。价格以人民币计。 |

它们随程序一起分发，但在你添加之前不会启用。

## 安装

```sh
img-cli provider add vibetoken                          # 官方 provider
img-cli provider add someone/img-cli-acme               # GitHub 仓库里的 img-cli.toml
img-cli provider add ./acme.toml                        # 本地文件
img-cli provider add https://example.com/acme.toml      # URL
```

`add` 会检查文件，并把它复制到 providers 目录。从 GitHub 或 URL 安装时，它会先显示你的 API key 会被发送到哪里，并询问是否继续。`img-cli provider update` 会从来源重新拉取已安装的 provider。

一个 provider 可以继承另一个，比如 `routerbase` 继承 `vibetoken`。父 provider 也需要安装；`add` 会提醒你。

你添加的第一个 provider 会成为默认 provider。

## 保存 API key

```sh
img-cli provider login grsai
```

每个 provider 有自己的 API key。key 存在哪里、img-cli 按什么顺序查找，见[认证](authentication.md)。

## 查看已安装的 provider

```sh
$ img-cli provider list
NAME         TITLE         BASE URL                 KEY
grsai        Grsai         https://grsaiapi.com     file
laozhang     LaoZhang API  https://api.laozhang.ai  env
vibetoken *  VibeToken     https://vibetoken.cn     file
```

`*` 标记默认 provider。`KEY` 表示 key 的来源，没有则显示 `none`。

## 选择 provider

每个模型引用都要写明 provider：`-m grsai:nano-banana-2.1`。设置默认 provider 后就可以省略：

```sh
img-cli provider default vibetoken
img-cli image -m bytedance/seedream-5.0-flash "a fox"
```

## 区域 host

有些厂商提供不止一个接入地址。插件在 `[hosts]` 下列出它们；每个 provider 可以选一个：

```sh
$ img-cli provider host grsai
* default  https://grsaiapi.com
  cn       https://grsai.dakka.com.cn
$ img-cli provider host grsai cn
```

`img-cli provider host grsai default` 切换回默认地址。task 会记住它被发送到的 host。

## 模型列表

有些插件在文件中列出模型；另一些从厂商的 API 读取，并缓存一天。`img-cli models refresh` 可以更早看到新模型，见[模型与参数](models.md#模型列表从哪里来)。

## 不安装就试用 provider

`--provider-file` 为单条命令加载一个文件，替代已安装的同名 provider。配合 `--dry-run`，可以准确看到插件会发送什么：

```sh
img-cli --provider-file ./acme.toml image -m acme:pic-1 "a fox" --dry-run
```

## 移除

```sh
img-cli provider remove grsai
```

这会删除插件文件、它已保存的 key 和缓存的模型列表。task 记录会保留。

## 文件位置

| 内容 | 位置 |
| - | - |
| 已安装的 provider | `<config>/img-cli/providers/<name>.toml` |
| 配置（默认 provider、host、存在文件中的 key） | `<config>/img-cli/config.json` |
| task 记录 | `<config>/img-cli/tasks/` |
| 模型列表缓存 | `<cache>/img-cli/<name>/` |

`<config>` 在 macOS 上是 `~/Library/Application Support`，在 Linux 上是 `~/.config`，在 Windows 上是 `%AppData%`；`<cache>` 是对应的缓存目录。设置 `IMG_CLI_CONFIG_DIR` 可以把所有内容放到同一个目录中。
