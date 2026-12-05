---
title: "一个 CLI 让所有 AI Agent 和 Bot 拥有生图与视频能力"
description: "用 img-cli 给 Claude Code、Cursor、Codex、Grok Bot、Telegram/Discord Bot 统一接入 Nano Banana、GPT Image、Grok Imagine、FLUX、Seedream 与 Veo/Seedance/Kling 视频生成：一套命令、本地校验防误扣费、不占上下文。"
date: "2026-12-05"
author: "Randy Lu"
pinned: true
tags: ["AI Agent", "Claude Code", "Cursor", "Codex", "Grok Bot"]
keywords:
  - AI Agent 生图 CLI
  - Claude Code Cursor Codex 生图
  - AI Bot 生成图片视频
  - Grok Bot 生图
  - Nano Banana GPT Image Veo Seedance CLI
  - img-cli
  - AI Agent 视频生成
---

几乎所有编程助手（Claude Code、Cursor、Codex）和聊天 Bot（Grok Bot、Telegram Bot、Discord Bot）都能跑终端命令或子进程，但原生都不具备生成图片和视频的能力。用开源 CLI [img-cli](https://img-cli.dev/zh/)，只需一套固定命令，就能让你手头任何 Agent 或 Bot 用你自己的 API Key 调用 **24+ 家厂商**的图片、视频、语音和音乐模型：

```sh
# 1. 安装并登录任意 Provider（google / openai / xai / openrouter / fal / grsai 等）
curl -fsSL https://img-cli.dev/install.sh | bash
img-cli provider add openrouter
img-cli provider login openrouter
```

```sh
# 2. 让 Agent / Bot 自己读 --help，调用时统一带 --json -q
img-cli image -m openrouter:google/gemini-nano-banana-2.1 "product shot" -o out/ --json -q
img-cli video -m xai:grok-imagine-video-1.5 "camera orbit" --no-wait --json -q
```

> **3. 同一套底层能力，同时喂给本地 Agent 和线上 Bot：**
>
> - **Claude Code / Cursor / Codex：** 读 `img-cli --help` 后自动查 `models show`，直接出图保存到 `public/` 并嵌入代码。
> - **Grok Bot / Telegram / Discord Bot：** 子进程调用 `img-cli --json -q`，按用户指令路由到不同 `-m` 模型，通过 `--no-wait` + `task wait` 异步回传媒体文件。

## 为什么是统一 CLI，而不是为每个平台装一套 MCP 或写一堆胶水脚本？

不管是个人开发者用的本地编程 Agent，还是跑在服务器上的聊天 Bot，对接多媒体生成模型都会遇到同样的结构性问题：

| 对比维度 | 手写 HTTP / 每家一套 MCP | 统一使用 `img-cli` |
| - | - | - |
| **多厂商切换** | 每家请求体、轮询字段、Base64/URL 返回结构都不同，改一家重写一遍 | 所有模型共享 `image` / `video` / `speech` / `music` 四条命令，只改 `-m` |
| **上下文与冷启动** | MCP Server 向每轮对话注入大量 Tool Schema，换模型还要重启配置 | 单文件二进制零上下文常驻开销，Agent 只需运行一次 `img-cli --help` |
| **参数校验与防扣费** | Agent 猜错比例或分辨率后直接发付费请求，报错才扣完费 | 模型声明 `supports`，错误参数在本地以退出码 `2` 拦截，**0 网络请求** |
| **网络失败重发风险** | 提交超时后盲目重试容易造成双倍扣费 | 区分重试策略，提交后异常返回退出码 `9`，明确禁止自动重发 |
| **密钥安全** | 明文 Key 容易混入配置文件或对话日志 | `provider login` 存进权限 0600 的配置文件，或走 `IMG_CLI_<NAME>_KEY` 环境变量，并校验域名白名单 |

## 按场景选择接法：从本地编程 Agent 到线上 Bot

不同宿主环境拿到命令之后，真正的区别在于**鉴权方式、输出路径与异步等待策略**。

### 1. Claude Code

Claude Code 适合在仓库内直接生成 UI 配图、产品图和参考图合成。你不需要在 `CLAUDE.md` 里贴几十行说明，只需要告诉它使用 `img-cli` 并先看 `img-cli --help`：

- 推荐做法：用 `img-cli provider login` 保存 Key，让 Claude 自动加 `--json -q -o <目录>`，拿到 `outputs[].file` 后直接写进组件或 Markdown。
- 完整实战教程（含 Nano Banana / GPT Image 对比、参考图 `--ref` 与多种 Provider 切换）：👉 **[如何在 Claude 中使用 Nano Banana / GPT Image 等生图模型](/zh/blog/claude-nanobanana-gpt-image/)**

### 2. Cursor 与 Codex

Cursor Agent 和 OpenAI Codex CLI 的运行机制与 Claude Code 基本一致，同样读取项目根目录的 `AGENTS.md`（或 Cursor Rules）：

- 在 `AGENTS.md` 里放两行通用指引（见 [AI Agent 指南](/zh/docs/ai-agents/)），说明“生成图片/视频/语音使用 `img-cli`，先跑 `img-cli --help` 和 `img-cli models show <provider:model> --json`，始终传 `--json -q`”。
- 当你在多个编辑器间切换（例如早上用 Claude Code 写原型，下午用 Codex / Cursor 修页面），所有工具共享本机同一份已登录的 Provider 与 Key 配置，无需重复配置环境变量或 MCP。

### 3. Grok Bot、Telegram Bot 与 Discord Bot（服务端异步场景）

把生图或视频生成能力接进 **Grok Bot、Telegram Bot、Discord Bot 或企业微信/飞书机器人** 时，运行环境通常在容器或无头服务器上，重点需要处理好四件事：

1. **容器内鉴权**：在容器里直接注入环境变量即可（例如 `IMG_CLI_OPENROUTER_KEY`、`IMG_CLI_XAI_KEY`、`IMG_CLI_GOOGLE_KEY` 或插件声明的 `OPENAI_API_KEY`、`XAI_API_KEY`），无需交互式登录。
2. **异步非阻塞执行**：特别是视频生成往往需要几十秒到数分钟，不要让 Bot 消息处理器死等同步返回。提交时传 `--no-wait --json -q` 立刻拿到 `id`（task id），再通过后台队列运行 `img-cli task wait <task> --json -q -o /tmp/bot-out/`；遇到退出码 `8`（仍在运行）时延后再次 `task wait`。
3. **防止重复扣费**：捕获到退出码 `9`（提交后网络异常）时不要自动重跑原始 `image` / `video` 命令，避免用户一条消息被扣两次钱。
4. **命令路由多模型**：Bot 服务端只需要把用户斜杠指令映射到不同的 `-m`：
   - `/banana` → `-m google:gemini-nano-banana-2.1`（或 `openrouter:google/gemini-nano-banana-2.1`）
   - `/gpt` → `-m openai:gpt-image-2.6-flare`
   - `/grok` → `-m xai:grok-imagine-image-2.0`
   - `/video` → `img-cli video -m xai:grok-imagine-video-1.5 ... --no-wait`

### 4. 脚本与 CI/CD 流水线

在 GitHub Actions 或定时构建脚本里批量生成封面图、OG 图或语音播报时，配合 `--dry-run` 预检请求体、通过环境变量传入 Key，并用退出码控制重试策略。详见 [脚本与 CI 文档](/zh/docs/ci/)。

## 一份 CLI 覆盖的主流模型与 Provider 矩阵

无论你的 Agent 或 Bot 运行在什么平台，下面这些能力全部使用同一套命令模板（完整列表见 [全部 Provider](/zh/providers/)）：

| 媒体类型 | 核心命令 | 代表模型 | 可选 Provider 示例 |
| - | - | - | - |
| **图像生成与编辑** | `img-cli image` | Nano Banana 2.1、GPT Image 2.6、Grok Imagine 2.0、Seedream 5.5、FLUX 3.1、Ideogram 4.6、Recraft V4 | `google`、`openai`、`xai`、`bfl`、`ideogram`、`recraft`、`openrouter`、`fal`、`replicate`、`vibetoken`、`grsai`、`laozhang`、`volcengine` |
| **视频生成** | `img-cli video` | Veo 3.1、Seedance 2.5 / 2.0、Kling V4、Hailuo 3 / H3、Grok Imagine Video 1.5、Runway Gen-4.5 | `google`、`xai`、`runway`、`minimax`、`volcengine`、`openrouter`、`fal`、`replicate`、`vibetoken` |
| **语音合成** | `img-cli speech` | ElevenLabs v4、MiniMax Speech 2.8、Gemini TTS、OpenAI TTS、Cartesia Sonic、Seed-Audio | `elevenlabs`、`minimax`、`google`、`openai`、`cartesia`、`volcengine`、`openrouter`、`vibetoken` |
| **音乐生成** | `img-cli music` | ElevenLabs Music、MiniMax Music 3.0、Stable Audio、Lyria | `elevenlabs`、`minimax`、`stability`、`replicate`、`fal`、`runway` |

常用只读探索命令（Agent 和 Bot 启动时可随时调用，0 费用）：

```sh
img-cli provider list --json                   # 查看已安装的 Provider 及 Key 来源
img-cli models list --kind image --json        # 列出全部可用生图模型
img-cli models show xai:grok-imagine-image-2.0 # 查看单个模型允许的参数与取值范围
```

## 常见问题（FAQ）

### 为什么不直接把 OpenAI / Google SDK 写进 Agent 工具里？

每接一家厂商都要维护一个 SDK、鉴权方式、异步轮询和错误解析；一旦你想让用户或自己多选一个模型（比如从 GPT Image 切到 Nano Banana 或 Seedance 视频），工具代码就得重写。用 `img-cli` 之后，新增一家厂商只是一个 `.toml` 文件（`img-cli provider add <name>`），Agent 和 Bot 的调用代码一行都不用改。

### Agent 或 Bot 需要写很长的系统提示词才能用好 img-cli 吗？

不需要。`img-cli --help`、`img-cli <command> --help` 和 `img-cli models show` 已经把参数规则、JSON 输出和退出码写得很清楚。你只需在 `CLAUDE.md`、`AGENTS.md` 或 Bot 系统提示词里放两行引导它看 `--help` 并传 `--json -q` 即可。

### 怎么在 Linux 服务器或 Docker 里运行？

和桌面一样运行 `img-cli provider login <name>` 即可，key 会存进只有你自己可读的配置文件。在容器里也可以直接在环境变量中设置 `IMG_CLI_<PROVIDER>_KEY`（例如 `IMG_CLI_OPENROUTER_KEY`、`IMG_CLI_XAI_KEY`），或厂商标准环境变量（如 `OPENAI_API_KEY`、`OPENROUTER_API_KEY`、`XAI_API_KEY`）。`img-cli` 会优先读取环境变量，详见 [认证文档](/zh/docs/authentication/)。
