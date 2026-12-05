---
title: "如何在 Claude 中使用 Nano Banana / GPT Image 等生图模型（以 OpenRouter 为例）"
description: "通过 OpenRouter 和 img-cli，在 Claude Code、终端或本地 Agent 工作流里直接调用 Nano Banana（Gemini Image）、GPT Image、FLUX 和 Seedream 等生图模型：统一参数、本地校验防扣费误调用、系统钥匙串保存 API Key。"
date: "2026-12-05"
author: "Randy Lu"
tags: ["Claude Code", "OpenRouter", "Nano Banana", "GPT Image", "AI Agent"]
keywords:
  - 如何在 Claude 中使用 Nano Banana
  - Claude Code 生图
  - Claude 使用 GPT Image
  - OpenRouter 生图模型
  - Claude Code OpenRouter
  - nanobanana OpenRouter
  - img-cli
  - CLAUDE.md 生图
---

Claude Code 很擅长写代码、改页面和跑终端命令，但 Claude 本身不能直接生成 PNG 或 JPG 图片。做前端页面缺一张 Hero 配图、写文档需要产品示意图、或者想把两张参考图合成为新图时，通常只能自己切去网页端生图，再把文件拖回项目目录。

如果你已经有 **OpenRouter** 账号，其实不需要单独写脚本，也不用配置复杂的 MCP Server。只要在本地装一个开源命令行工具 [img-cli](https://img-cli.dev/zh/)，并在 `CLAUDE.md` 里加上几行规则，Claude 就能直接用你的 OpenRouter Key 调用 **Nano Banana**（`google/gemini-nano-banana-2.1`）、**GPT Image**（`openai/gpt-image-2.6-flare` / `openai/gpt-5.4-image-2`）、**Seedream** 和 **FLUX**，把图片直接保存到项目文件夹里。

## 为什么不让 Claude 自己写 curl 或只靠 MCP？

直接让 Claude 拼 OpenRouter 的 HTTP 请求，或者为每家生图服务装一堆 MCP，实际用起来往往会遇到三个坑：

1. **同一家 OpenRouter，不同生图模型的接口格式也不一样。** 看一眼 [OpenRouter 的 provider 定义](https://github.com/djyde/img-cli/blob/main/providers/openrouter.toml) 就知道：Nano Banana 和 `openai/gpt-5.4-image-2` 走 `/v1/chat/completions`（带 `modalities: ["image", "text"]`，图片藏在 `choices[].message.images[].image_url.url` 的 Base64 Data URI 里）；而 `openai/gpt-image-2.6-flare`、`openai/gpt-image-2`、Seedream、FLUX 走 `/v1/images`（返回 `data[].b64_json`）。让 Claude 现写 curl、现解码、现猜字段，很容易出错。
2. **参数不一致，猜错就白花钱。** 有的模型支持 `--size 2K`，有的只支持 `--aspect` 和 `-n`；有的支持最多 14 张参考图，有的支持 16 张。没有本地校验时，Agent 传错一个值就会发出付费请求甚至报错。
3. **API Key 安全和上下文体积。** 把完整的生图接口文档塞进提示词会占用大量上下文；把 Key 写进对话或项目文件又有泄露风险。

`img-cli` 把每家供应商的差异封装成一个纯声明式的 TOML 插件，只给 Claude 暴露一套固定命令：

- **同一套参数切换所有模型**：从 Nano Banana 切换到 GPT Image，只需改 `-m` 后面的模型名，其余参数完全不变。
- **发送前先做本地校验**：每个模型都声明了它支持的 `aspect`、`size`、`n` 和 `ref` 上限，传错直接以退出码 `2` 报错退出，**不发请求、不扣费**。
- **Key 只存在系统钥匙串**：通过 `img-cli provider login openrouter` 录入的密钥保存在 macOS 钥匙串 / Windows 凭据管理器 / Linux Secret Service 中，不会出现在聊天记录或仓库里。
- **结构化 JSON 输出**：加上 `--json -q` 后，Claude 直接拿到 `outputs[].file` 本地路径和 `cost` 费用信息，拿到图片就能继续写进 HTML/Markdown 或用视觉能力检查。

## 第一步：安装 img-cli 并接入 OpenRouter

### 1. 安装 img-cli

在 macOS 或 Linux 终端中运行：

```sh
curl -fsSL https://img-cli.dev/install.sh | bash
```

Windows 用户在 PowerShell 中运行：

```powershell
irm https://img-cli.dev/install.ps1 | iex
```

如果你本机装了 Go，也可以直接从源码安装：

```sh
go install github.com/djyde/img-cli/cmd/img-cli@latest
```

### 2. 添加 OpenRouter provider 并保存 API Key

安装官方内置的 `openrouter` 插件，并登录保存你的 OpenRouter Key（可在 [OpenRouter Keys](https://openrouter.ai/settings/keys) 页面创建）：

```sh
img-cli provider add openrouter
img-cli provider login openrouter
```

输入时会隐藏回显，Key 会安全存入系统钥匙串。如果你习惯用环境变量，也可以直接设置 `OPENROUTER_API_KEY` 或 `IMG_CLI_OPENROUTER_KEY`（适合无钥匙串的容器或 CI 环境）。

> 需要指定 OpenRouter 区域节点时，可以运行 `img-cli provider host openrouter us` 或 `eu`。如果你日常主要用 OpenRouter，还可以运行 `img-cli provider default openrouter` 把它设为默认 provider，之后 `-m` 可以省略 `openrouter:` 前缀。

### 3. 查看 OpenRouter 上可用的生图模型

```sh
img-cli models list --provider openrouter --kind image
```

在接入 Claude 前，你可以先记下几个最常用的模型 ID：

| 模型 ID | 适用场景 | 关键支持参数 |
| - | - | - |
| `openrouter:google/gemini-nano-banana-2.1` | 综合表现强、中文与指令理解好、多图参考融合 | `--aspect`、`--size`（`1K`/`2K`/`4K`）、最多 14 张 `--ref` |
| `openrouter:google/gemini-3-pro-image` | 高质感写实或复杂排版出图 | `--aspect`、`--size`（`1K`/`2K`/`4K`）、最多 14 张 `--ref` |
| `openrouter:openai/gpt-5.4-image-2` | 对话式精准控制画面与文字渲染 | `--aspect`、最多 16 张 `--ref` |
| `openrouter:openai/gpt-image-2.6-flare` | GPT Image 2.6 高速版，适合批量出图与 UI 配图 | `--aspect`、`-n`（`1..10`）、最多 16 张 `--ref` |
| `openrouter:openai/gpt-image-2.6-sunburst` | GPT Image 2.6 高细节版 | `--aspect`、`-n`（`1..10`）、最多 16 张 `--ref` |
| `openrouter:bytedance-seed/seedream-5-5` | 风格化、审美与人像表现出色 | `--aspect`、`--size`、`--seed`、最多 10 张 `--ref` |
| `openrouter:black-forest-labs/flux-3-1-image` | FLUX 3.1 图像生成与局部参考编辑 | `--aspect`、`--size`（最高 `4K`）、最多 10 张 `--ref` |

想确认某一个模型到底支持哪些比例和尺寸，随时跑一条 `models show`：

```sh
img-cli models show openrouter:google/gemini-nano-banana-2.1
```

## 第二步：先用终端命令跑通 Nano Banana 和 GPT Image

在交给 Claude 之前，可以先用下面几条命令验证环境是否通畅：

### 用 Nano Banana 生成一张 16:9 高清图

```sh
img-cli image -m openrouter:google/gemini-nano-banana-2.1 \
  "a minimal ceramic teapot on an oak desk, morning window light, editorial photography" \
  --aspect 16:9 --size 2K -o out/
```

### 用 GPT Image 一次生成多张候选图

```sh
img-cli image -m openrouter:openai/gpt-image-2.6-flare \
  "isometric technical illustration of a mechanical keyboard, dark slate background, clean lines" \
  --aspect 16:9 -n 2 -o out/
```

文件会自动按 `<task>-1.<ext>`、`<task>-2.<ext>` 保存到 `out/` 目录。

### 传入本地参考图改图（`--ref`）

`--ref` 支持重复传多张图片，无论是本地路径还是公网 URL 都可以：

```sh
img-cli image -m openrouter:google/gemini-nano-banana-2.1 \
  "put the sofa from image 2 against the empty wall in image 1, matching light and perspective" \
  --ref room.jpg --ref sofa.jpg -o out/
```

### 用 `--dry-run` 零成本预检请求

不确定参数拼得对不对时，加 `--dry-run` 只打印即将发出的 HTTP 请求，不花一分钱：

```sh
img-cli image -m openrouter:openai/gpt-image-2.6-flare "a red apple" --aspect 16:9 --dry-run
```

## 第三步：在 Claude 中启用生图工作流

完成上面的安装和登录之后，Claude 已经能通过 Bash 工具运行 `img-cli` 了。为了让它每次都按最稳妥、不乱猜参数的方式调用，把下面这段规范放进项目根目录的 `CLAUDE.md`（或者放到 `~/.claude/CLAUDE.md` 对所有项目生效）：

```markdown
## Generating media with img-cli

Use the `img-cli` CLI to generate images, video, speech, and music.

- Always pass `--json -q`. Results are JSON on stdout; errors are JSON on stderr.
- Models are `provider:model`. List them with `img-cli models list --kind <image|video|speech|music> --json`,
  and read the flags a model accepts with `img-cli models show <provider:model> --json`.
- For OpenRouter image generation, prefer:
  - `openrouter:google/gemini-nano-banana-2.1` (Nano Banana, supports `--aspect`, `--size`, `--ref`)
  - `openrouter:openai/gpt-image-2.6-flare` or `openrouter:openai/gpt-5.4-image-2` (GPT Image, supports `--aspect`, `--ref`)
- Use only the flags in the model's `supports`. Common ones: `--aspect 16:9`, `--size 2K`,
  `--ref <url-or-file>` (repeatable), `-n <count>`.
- Preview a request with `--dry-run`; it sends nothing and costs nothing.
- Add `-o <dir>` to save results; the JSON then lists local paths in `outputs[].file`.
- Exit code 2 means a flag or value was wrong and nothing was sent: fix it from `models show`.
- Exit code 3 means the provider is missing a key: ask the user to run `img-cli provider login <name>` themselves.
  Never ask them to paste an API key into the chat.
- Exit code 9 after submitting means the request may have reached the provider. Do not
  resubmit automatically; tell the user, since a second submit may be charged.
```

> 完整的 Agent 说明模板（包括视频异步轮询和全部命令）也可以随时查看 [AI Agent 指南](/zh/docs/ai-agents/) 或单文件文档 [`/llms.txt`](/llms.txt)。

### 在 Claude Code 中的实际用法示例

配置好 `CLAUDE.md` 后，你只需要用自然语言下指令：

1. **做网页配图并直接写进代码：**
   > “用 OpenRouter 的 Nano Banana 生成一张暗黑极客风的 CLI 工具 Hero 配图，16:9，保存到 `public/images/`，然后嵌入到首页 Hero 区域里。”

   Claude Code 会自动先执行 `img-cli models show openrouter:google/gemini-nano-banana-2.1 --json` 确认允许的 `--aspect` 和 `--size`，再运行带 `--json -q -o public/images/` 的 `img-cli image` 命令，最后读取 JSON 返回的 `outputs[0].file` 并更新前端组件。

2. **一句话对比不同生图模型效果：**
   > “刚才那张不够写实，保持 prompt 不变，用 GPT Image（`openrouter:openai/gpt-image-2.6-flare`）和 Seedream 5.5 各再出一张放到 `out/compare/`。”

   因为所有模型共享完全相同的 `img-cli image` 语法，Claude 不需要重写任何脚本就能并行或连续对比多家模型。

3. **结合本地截图或商品图做参考图编辑：**
   > “参考 `assets/product.png` 和 `assets/desk.jpg`，用 Nano Banana 把产品自然摆到桌面左下角，保持暖色台灯光照，保存成 `assets/mockup.png`。”

   Claude 会自动用 `--ref assets/product.png --ref assets/desk.jpg` 调用模型，并在本地生成完成后用内置读图能力检查构图是否合适。

## 第四步：让 Agent 调用更稳的几个细节

### 1. 靠退出码防止重复扣费

`img-cli` 为自动化场景定义了明确的退出码（详见[输出与退出码](/zh/docs/output/)）：

- **退出码 `2`（参数或模型错误）**：在发送请求前就被本地拦截，绝不会产生费用，Claude 可以放心地查 `models show` 后自动修正参数重试。
- **退出码 `3`（缺少或无效的 Key）**：说明还没登录或环境变量未生效，Claude 会提示你在自己的终端里执行 `img-cli provider login openrouter`，绝不会让你把明文 API Key 发进对话窗口。
- **退出码 `9`（提交后网络异常）**：请求可能已经到达 OpenRouter 并开始计费，我们的 `CLAUDE.md` 规范明确禁止自动重发，避免双倍扣费。

### 2. 不止 OpenRouter：随时换用官方直连或其他通道

同一个 OpenRouter 账号下，除了生图模型，`openrouter` 插件还支持 **Veo 3.1 / Seedance 2.0** 视频生成和 **ElevenLabs / Gemini TTS** 语音合成。

如果你有某一家模型的官方账号，或者国内需要低延迟节点，也可以直接安装对应的官方 provider（例如 `google`、`openai`、`grsai`、`vibetoken`、`laozhang`、`fal`、`replicate`），查看 [全部官方 Provider](/zh/providers/)：

```sh
img-cli provider add google
img-cli provider login google
img-cli image -m google:gemini-nano-banana-2.1 "a red apple" --aspect 1:1 -o out/
```

命令行参数和 `CLAUDE.md` 指令一行都不用改。

## 常见问题（FAQ）

### Claude Code / Claude Desktop 原生支持直接生图吗？

目前 Claude 模型本身是文本与视觉理解模型，可以“看图”，但不会直接输出可下载的 PNG/JPG 文件。通过给 Claude 提供 `img-cli` 这类本地 CLI 工具，它就能像运行 `git` 或 `npm` 一样在你的工作目录里生成并保存图片。

### OpenRouter 上同时支持 Nano Banana 和 GPT Image 吗？

支持。OpenRouter 已经聚合了 Google 的 `google/gemini-nano-banana-2.1`、`google/gemini-3-pro-image` 和 OpenAI 的 `openai/gpt-5.4-image-2`、`openai/gpt-image-2.6-flare`、`openai/gpt-image-2` 等模型。你只需充值一次 OpenRouter 额度，就可以在 `img-cli` 中用 `-m openrouter:<model>` 自由切换。

### 用 img-cli 和装一个生图 MCP Server 有什么区别？

MCP Server 通常会向对话注入大量工具 JSON Schema，占用上下文窗口，而且换一家生图厂商往往要换一个 MCP Server。`img-cli` 是一个零运行时依赖的单文件二进制程序，只在需要时由 Claude 通过终端调用，上下文开销极低，同时覆盖 24+ 家生图、视频与音频 provider。

### 把 img-cli 交给 Claude 安全吗？

安全。API Key 存储在你的系统钥匙串或本地环境变量中，不会放进 `CLAUDE.md` 或聊天上下文；OpenRouter 插件也声明了允许接收 Key 的目标域名白名单，密钥只会发往 OpenRouter 官方主机。
