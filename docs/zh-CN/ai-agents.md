# AI agent 与脚本

[English](../ai-agents.md)

imgplug 从设计上就是给程序驱动的。由于命令、输出和退出码对每个 provider 都一样，agent 只要学一次，就能使用你安装的任何厂商。本页就是这份约定。

## 把 CLI 交给你的 agent

把下面的内容粘贴到 agent 的说明文件中，例如 `AGENTS.md` 或 `CLAUDE.md`：

```markdown
## Generating media with imgplug

Use the `imgplug` CLI to generate images, video, and speech.

- Always pass `--json -q`. Results are JSON on stdout; errors are JSON on stderr.
- Models are `provider:model`. List them with `imgplug models list --kind <image|video|speech> --json`,
  and read the flags a model accepts with `imgplug models show <provider:model> --json`.
- Use only the flags in the model's `supports`. Common ones: `--aspect 16:9`, `--size 2K`,
  `--resolution 720p`, `--duration 5`, `--ref <url-or-file>` (repeatable), `--first-frame`.
- Preview a request with `--dry-run`; it sends nothing and costs nothing.
- Add `-o <dir>` to save results; the JSON then lists local paths in `outputs[].file`.
- For video, pass `--no-wait`, then run `imgplug task wait <task> --json -q -o <dir>`.
  Exit code 8 means the task is still running: run `task wait` again.
- Exit code 2 means a flag or value was wrong and nothing was sent: fix it from `models show`.
- Exit code 9 after submitting means the request may have reached the provider. Do not
  resubmit; tell the user, since a second submit may be charged.
- If a provider is missing (`provider ... is not installed`) or has no key (exit code 3), ask
  the user to run `imgplug provider add <name>` and `imgplug provider login <name>` themselves.
  Never ask them to paste an API key into the chat.
```

完整的英文文档也提供了单文件版本：<https://vt-cli.lutaonan.com/llms.txt>。

## 输出

| 输出流 | 不加 `--json` | 加 `--json` |
| - | - | - |
| stdout | 文本形式的结果 | 一个 JSON 值形式的结果 |
| stderr | 进度和错误 | 进度和 `{"error": {...}}` |

加 `-q` 可以关闭进度输出。

一个已完成的 task（带 `-o`）：

```json
{
  "id": "272c496cf2cc",
  "provider": "vibetoken",
  "model": "bytedance/seedream-5.0-flash",
  "kind": "image",
  "api": "generations",
  "remote_id": "5d3d823c-bc4e-4fb6-a3e0-5c754a2cc071",
  "status": "succeeded",
  "outputs": [{ "url": "https://…/0.jpg", "file": "out/272c496cf2cc.jpg" }],
  "cost": { "amount": 0.084, "currency": "CNY" },
  "created": "2026-12-04T14:20:56Z",
  "updated": "2026-12-04T14:21:22Z"
}
```

这个结构对每个 provider 都一样。`status` 为 `running`、`succeeded` 或 `failed`。文件已保存时才有 `outputs[].file`，provider 返回费用时才有 `cost`，task 失败时才有 `error`。

一个错误：

```json
{"error": {"exit_code": 2, "message": "laozhang:MiniMax-H3: --resolution 1080p is not supported; use one of: 768p, 2k"}}
```

如果错误是 provider 返回的，`status` 中是 HTTP 状态码。task 失败时，整个 task 会放在 `task` 中一并返回。

## 退出码

| 退出码 | 含义 | 怎么处理 |
| - | - | - |
| 0 | 成功 | |
| 1 | 其他错误 | 阅读错误信息 |
| 2 | 命令、参数或取值无效；没有发送任何请求 | 修正它；查看 `models show` |
| 3 | 缺少 API key 或 key 被拒绝 | `imgplug provider login <name>` |
| 4 | 未找到 | 检查模型或 task |
| 5 | 被限流，imgplug 自身的重试也已用完 | 稍等后重新运行；请求被拒绝了，不会扣费 |
| 6 | 余额不足 | 充值；重试没有用 |
| 7 | 生成失败 | 修改 prompt 或选项 |
| 8 | 等待超时 | task 仍在运行；运行 `task wait <task>` |
| 9 | 网络错误 | 提交前：重新运行。提交后：先检查再决定是否重新提交 |
| 130 | 被中断 | task 仍在运行；运行 `task wait <task>` |

## 重试与重复扣费

在安全的情况下，imgplug 会自动重试：每次轮询和模型目录读取、每个被限流的请求，以及向会对提交去重的 API 发起的提交（插件声明了 `idempotency`；VibeToken 和 RouterBase 都声明了）。`--max-retries` 设置重试次数。

对于其他 API，在网络上中断的一次提交可能已经在 provider 那边启动了 task，重新提交会启动第二个 task 并再次计费。imgplug 从不重试这类提交；你的脚本在没有先向 provider 确认之前，也不应该重试。

## 查看可用的内容

```sh
imgplug provider list --json                   # installed providers and where their keys come from
imgplug models list --json                     # every model
imgplug models show <provider:model> --json    # the flags one model accepts
imgplug <command> --help                       # one command, as text
```
