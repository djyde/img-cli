---
title: "如何在 Claude 中使用 Nano Banana / GPT Image 等生图模型（以 OpenRouter 为例）"
description: "用 img-cli 让 Claude Code、终端或本地 Agent 直接调用 Nano Banana、GPT Image、FLUX、Seedream 等生图模型：支持 Google、OpenAI、OpenRouter、fal、Replicate、VibeToken、Grsai 等 24+ 家 Provider，统一参数、本地校验防误扣费、钥匙串安全存 Key。"
date: "2026-12-05"
author: "Randy Lu"
tags: ["Claude Code", "Nano Banana", "GPT Image", "AI Agent", "OpenRouter"]
keywords:
  - 如何在 Claude 中使用 Nano Banana
  - Claude Code 生图
  - Claude 使用 GPT Image
  - Claude Code 生图模型
  - Claude 调用 Nano Banana
  - OpenRouter 生图
  - img-cli
  - CLAUDE.md 生图
---

Claude Code 很擅长写代码、改页面和执行终端命令，但 Claude 本身不能直接生成 PNG 或 JPG 图片。用开源命令行工具 [img-cli](https://img-cli.dev/zh/)，你只需三步就能让 Claude 直接调用 Nano Banana、GPT Image、Seedream、FLUX 等生图模型，把图片写进项目目录（支持 Google、OpenAI、OpenRouter、fal、Replicate、VibeToken、Grsai 等 24+ 家 Provider）：

```sh
# 1. 安装并登录任意 Provider（以 OpenRouter 为例，google / openai / grsai 同理）
curl -fsSL https://img-cli.dev/install.sh | bash
img-cli provider add openrouter
img-cli provider login openrouter
```

```markdown
# 2. 在 CLAUDE.md 里告诉 Claude 调用 img-cli（仅需一次）
用 `img-cli image -m <provider:model> "<prompt>" --json -q -o <dir>` 生图；
先用 `img-cli models list --kind image --json` 和 `models show` 确认参数。
```

> **3. 在 Claude Code 中直接用自然语言出图并写进代码：**
>
> **你：** “帮我用 Nano Banana 生成一张 16:9 暗黑极客风 Hero 配图保存到 `public/hero.png`，并写进首页。”
>
> **Claude：** 查 `models show` 确认参数 → 执行 `img-cli image` 保存到 `public/hero.png` → 读取 JSON 中的 `outputs[0].file` → 更新组件。

下面展开每一步的完整细节，以及为什么用 OpenRouter 演示同时适用于你手头任何一家的 API Key。

## 为什么让 Claude 用统一的 CLI，而不是手写请求或堆 MCP？

无论你选择官方直连还是聚合通道，把生图能力直接交给 Agent 都会遇到三个共性问题：

1. **各家生图接口长得完全不一样。** Google Gemini 返回内联 Base64，OpenAI 的编辑接口走 Multipart 上传，fal 和 Replicate 需要异步轮询任务状态，即便是 OpenRouter 同一账号下，Nano Banana 走的是 `/v1/chat/completions`，而 GPT Image 2.6 和 FLUX 走的是 `/v1/images`。让 Claude 每次临时拼 `curl` 或写脚本解码，既费 token 又容易出错。
2. **参数各自为政，猜错会直接花钱。** 有的模型支持 `--size 2K` 或 `4K`，有的只支持 `--aspect` 和 `-n`；参考图上限从 1 张到 16 张不等。没有客户端前置校验时，Agent 传错参数往往要等到付费请求发出去才报错。
3. **API Key 安全和上下文成本。** 把一堆接口文档或 MCP 工具 Schema 塞进会话会稀释模型注意力，而把 Key 贴进聊天记录更不可取。

`img-cli` 把这些差异全部收进本地二进制和插件里：

- **同一套命令切换所有模型与通道**：从 Nano Banana 换到 GPT Image，或者从 OpenRouter 切到 Google / OpenAI / Grsai，只改 `-m provider:model` 一处。
- **发请求前先做本地校验**：每个模型声明了自己支持的 `aspect`、`size`、`n` 和 `ref` 上限，传错直接以退出码 `2` 在本地拦截，**不发网络请求、不扣费**。
- **Key 存在系统钥匙串**：通过 `img-cli provider login <name>` 存入 macOS 钥匙串、Windows 凭据管理器或 Linux Secret Service，不进 `CLAUDE.md` 和对话历史。
- **Agent 友好的 JSON 输出与退出码**：加 `--json -q` 后直接返回 `outputs[].file` 本地路径和 `cost`，方便 Claude 接着写入代码或视觉回看。

## 第一步：安装 img-cli 并选择你的 Provider

### 1. 安装 img-cli

macOS 或 Linux：

```sh
curl -fsSL https://img-cli.dev/install.sh | bash
```

Windows（PowerShell）：

```powershell
irm https://img-cli.dev/install.ps1 | iex
```

或使用 Go 安装：

```sh
go install github.com/djyde/img-cli/cmd/img-cli@latest
```

### 2. 按你手头的账号选择 Provider（共 24+ 家官方插件）

`img-cli` 不绑定任何特定平台，用你自己的 API Key 直接调用对应服务商。常见选择有：

| 使用偏好 | 推荐 Provider | 说明 |
| - | - | - |
| **一个账号体验多种模型** | `openrouter`、`fal`、`replicate` | 一份余额同时用 Nano Banana、GPT Image、FLUX、Seedream 等 |
| **官方直连账号** | `google`、`openai`、`xai`、`bfl`、`recraft` | 直接使用你在 Google AI Studio / OpenAI / xAI 等官方平台的 Key |
| **国内网络直连 / 人民币计费** | `vibetoken`、`grsai`、`laozhang`、`aihubmix`、`volcengine` | 无需海外支付或代理，直接调用 Nano Banana、Seedream、GPT Image |

查看全部官方插件列表：[/zh/providers/](/zh/providers/)。

### 3. 以 OpenRouter 为例完成安装和登录

下面用 `openrouter` 演示如何添加插件并保存 Key（如果你用的是 Google、OpenAI、Grsai 或 VibeToken，把命令里的 `openrouter` 换成对应名称即可）：

```sh
img-cli provider add openrouter
img-cli provider login openrouter
```

在提示符里粘贴 API Key，回车后会直接加密写入系统钥匙串。如果在容器或无钥匙串的 CI 环境运行，也可以设置对应环境变量（如 `OPENROUTER_API_KEY` 或 `IMG_CLI_OPENROUTER_KEY`；其他 provider 对应 `IMG_CLI_<NAME>_KEY`）。

如果你平时主要固定用某一家，可以把它设为默认 Provider，之后 `-m` 可以省略前缀：

```sh
img-cli provider default openrouter
```

## 第二步：先在终端跑通 Nano Banana 和 GPT Image

装好 provider 后，用 `models list` 查看当前已安装通道下可用的生图模型：

```sh
img-cli models list --kind image
```

如果你需要确认某一个模型到底支持哪些比例、清晰度或参考图数量，用 `models show` 查询：

```sh
img-cli models show openrouter:google/gemini-nano-banana-2.1
```

### 1. 用 Nano Banana 生成并编辑图片

文生图并指定 16:9 与 2K 分辨率：

```sh
img-cli image -m openrouter:google/gemini-nano-banana-2.1 \
  "a minimal ceramic teapot on an oak desk, morning window light, editorial photography" \
  --aspect 16:9 --size 2K -o out/
```

传入多张本地参考图（`--ref` 可重复传本地路径或 URL）做场景融合或改图：

```sh
img-cli image -m openrouter:google/gemini-nano-banana-2.1 \
  "put the sofa from image 2 against the empty wall in image 1, matching light and perspective" \
  --ref room.jpg --ref sofa.jpg -o out/
```

### 2. 用 GPT Image 批量出图

```sh
img-cli image -m openrouter:openai/gpt-image-2.6-flare \
  "isometric technical illustration of a mechanical keyboard, dark slate background, clean lines" \
  --aspect 16:9 -n 2 -o out/
```

或者使用对话式图像模型 `openrouter:openai/gpt-5.4-image-2`。生成的图片会直接以 `<task>-1.<ext>`、`<task>-2.<ext>` 保存在 `out/` 目录下。

### 3. 零改动切换其他 Provider

OpenRouter 只是其中一个入口。当你有 Google、OpenAI、fal 或国内通道的 Key 时，只需在首次安装时 `provider add <name>` 并 `provider login <name>`，命令参数一行不用改：

```sh
# 直连 Google Gemini 官方接口使用 Nano Banana
img-cli image -m google:gemini-nano-banana-2.1 "a red apple" --aspect 16:9 --size 2K -o out/

# 直连 OpenAI 官方接口使用 GPT Image
img-cli image -m openai:gpt-image-2.6-flare "a red apple" --aspect 16:9 -n 2 -o out/

# 通过 fal、Replicate 或 Grsai 调用 Nano Banana
img-cli image -m fal:google/nano-banana-2.1 "a red apple" --aspect 16:9 -o out/
img-cli image -m grsai:nano-banana-2.1 "a red apple" --aspect 16:9 --size 2K -o out/
```

不确定参数对不对时，随时加上 `--dry-run` 预览完整请求而不实际发送扣费：

```sh
img-cli image -m openrouter:openai/gpt-image-2.6-flare "a red apple" --aspect 16:9 --dry-run
```

## 第三步：在 Claude 中接入这套生图能力

把 `img-cli` 交给 Claude Code 或其他支持终端工具的 Claude 环境，最稳妥的方式是在项目根目录的 `CLAUDE.md`（或全局 `~/.claude/CLAUDE.md`）写入一份与具体 Provider 解耦的调用规范：

```markdown
## Generating media with img-cli

Use the `img-cli` CLI to generate images, video, speech, and music.

- Always pass `--json -q`. Results are JSON on stdout; errors are JSON on stderr.
- Check what is configured with `img-cli provider list --json`.
- Models are `provider:model`. List them with `img-cli models list --kind <image|video|speech|music> --json`,
  and read the flags a model accepts with `img-cli models show <provider:model> --json`.
- Use only the flags in the model's `supports`. Common ones: `--aspect 16:9`, `--size 2K`,
  `--resolution 720p`, `--duration 5`, `--ref <url-or-file>` (repeatable), `--first-frame`.
- Preview a request with `--dry-run`; it sends nothing and costs nothing.
- Add `-o <dir>` to save results; the JSON then lists local paths in `outputs[].file`.
- For video, pass `--no-wait`, then run `img-cli task wait <task> --json -q -o <dir>`.
  Exit code 8 means the task is still running: run `task wait` again.
- Exit code 2 means a flag or value was wrong and nothing was sent: fix it from `models show`.
- Exit code 9 after submitting means the request may have reached the provider. Do not
  resubmit; tell the user, since a second submit may be charged.
- If a provider is missing (`provider ... is not installed`) or has no key (exit code 3), ask
  the user to run `img-cli provider add <name>` and `img-cli provider login <name>` themselves.
  Never ask them to paste an API key into the chat.
```

> 这份规范与 [AI Agent 官方文档](/zh/docs/ai-agents/) 完全一致，没有写死任何单一厂商。Claude 会先通过 `provider list --json` 和 `models list --json` 发现你本地已安装的渠道，再用 `models show` 读取允许的参数。

### 在 Claude Code 中的日常用法

配置好后，你可以直接用自然语言和 Claude 协作：

1. **生成页面配图并自动嵌入代码：**
   > “用 Nano Banana 生成一张 16:9 的暗黑极客风 Hero 插画保存到 `public/images/`，然后写进首页 Hero 组件。”

   Claude 会自己查看你本地可用的 `nano-banana` 模型（无论来自 `openrouter:`、`google:`、`fal:` 还是 `grsai:`），先查 `models show`，生成后把 `outputs[0].file` 路径接入组件。

2. **一句话换模型对比效果：**
   > “保持刚才的 prompt 不变，改用 GPT Image（`gpt-image-2.6-flare`）和 Seedream 各再出一张放到 `out/compare/`，我挑一张最好的。”

3. **结合本地截图 / 产品图改图：**
   > “把 `assets/product.png` 自然放进 `assets/desk.jpg` 的桌面左下角，保持暖色台灯质感，输出到 `assets/mockup.png`。”

   Claude 会自动通过 `--ref` 传入两张本地图片，完成后还能直接读取输出图检查是否符合预期。

## 第四步：稳定性与防误扣费设计

让 AI Agent 调付费 API，最怕参数出错死循环或网络抖动重复扣费。`img-cli` 在所有 Provider 上使用同一套退出码（详见[输出与退出码](/zh/docs/output/)）：

- **退出码 `2`（参数或模型错误）**：在发送任何 HTTP 请求之前就被本地拦截，**0 费用**。Claude 根据 `models show` 修正参数后可以安全重试。
- **退出码 `3`（未配置或无效的 API Key）**：提示你在自己的终端运行 `img-cli provider login <name>`，绝不在对话里索要明文密钥。
- **退出码 `9`（提交后网络错误）**：意味着请求可能已经到达服务商并开始计费，规范禁止 Agent 自动重新提交，避免重复扣费。

此外，因为命令结构对所有媒体类型一致，当你已经按上述步骤配好 Claude 后，不仅能生成图片，还能用同样的方式让 Claude 调 Veo、Seedance、Kling、Hailuo 生视频（`img-cli video`），或调 ElevenLabs、MiniMax、Gemini TTS 配音（`img-cli speech`）与生成背景音乐（`img-cli music`）。

## 常见问题（FAQ）

### Claude 本身能直接生成图片文件吗？

不能。Claude 可以看懂你发送的图片，但模型本身不会输出可供下载的 PNG/JPG 文件。通过给 Claude 配备 `img-cli` 这类本地 CLI 工具，它就能像执行 `git` 或 `npm` 一样在你的项目目录里直接出图。

### 一定要用 OpenRouter 才能在 Claude 里用 Nano Banana 或 GPT Image 吗？

不一定。OpenRouter 只是其中一个方便的聚合渠道，优势在于一个账号就能试用多家模型。如果你已经有 Google、OpenAI、xAI、BFL、fal、Replicate，或国内的 VibeToken、Grsai、LaoZhang、火山引擎账号，安装对应的官方 Provider 即可使用完全相同的命令。

### 用 img-cli 和装一个生图 MCP Server 有什么区别？

MCP Server 会把大量工具 Schema 注入每轮对话上下文，而且换一家模型服务商通常要另配一个 MCP。`img-cli` 是一个零运行时依赖的本地二进制，只在调用时消耗极少的终端指令上下文，同时一套命令覆盖 24+ 家厂商的图片、视频、语音和音乐模型。

### 把生图命令交给 Claude，API Key 会泄露吗？

不会。密钥保存在你的系统钥匙串或本地环境变量中，既不会写进 `CLAUDE.md`，也不会出现在对话内容里；每个 Provider 插件都声明了允许接收 Key 的目标域名白名单，密钥只会发送到对应服务商的官方域名。
