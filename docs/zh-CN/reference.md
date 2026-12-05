# 命令参考

[English](../reference.md)

所有命令和参数。`imgplug <command> --help` 显示同样的内容，并附带示例。

## 生成

| 命令 | 作用 |
| - | - |
| `image [prompt]` | 生成图像 |
| `video [prompt]` | 生成视频 |
| `speech [text]` | 把文字转成语音 |

| 参数 | 适用命令 | 含义 |
| - | - | - |
| `-m`, `--model` | 全部 | `provider:model`，或默认 provider 的某个模型（必填） |
| `-p`, `--prompt` | 全部 | prompt，`-` 表示从 stdin 读取；也可以作为命令参数传入 |
| `--aspect` | image, video | `W:H` 或 `auto` |
| `--size` | image | `1K`、`2K`、`4K` 或 `WIDTHxHEIGHT` |
| `-n`, `--n` | image | 图片数量 |
| `--resolution` | video | `480p`、`720p`、`1080p`、`2k`、`4k` |
| `--duration` | video | 整数秒 |
| `--audio` | video | 生成声音；`--audio=false` 关闭 |
| `--seed` | image, video | 随机种子 |
| `--negative` | image, video | 不希望出现的内容 |
| `--ref` | image, video | 参考图，URL 或文件；可重复 |
| `--first-frame`, `--last-frame` | video | 图片，URL 或文件 |
| `--voice`, `--speed`, `--format` | speech | 音色 id、语速、音频格式 |
| `-o`, `--out` | 全部 | 把结果保存到目录；只有一个结果时可以保存到文件 |
| `--no-wait` | image, video | 提交后立即返回 |
| `--timeout` | 全部 | 等待多久（默认 20m） |
| `--poll-interval` | 全部 | 两次检查之间的间隔（默认由 provider 决定） |

## 模型

| 命令 | 作用 |
| - | - |
| `models list [--provider p] [--kind k]` | 列出已安装 provider 的模型 |
| `models show <provider:model>` | 显示模型接受的参数和取值 |
| `models refresh [provider]` | 清除缓存的模型列表和参数 |

## Task

| 命令 | 作用 |
| - | - |
| `task get <task> [-o out]` | 显示一个 task；未完成时会向 provider 查询 |
| `task wait <task> [-o out]` | 等待 task 完成；接受 `--timeout` 和 `--poll-interval` |
| `task list [--limit n]` | 最近的 task，最新的在前（默认 20 个；0 表示全部） |

## Provider

| 命令 | 作用 |
| - | - |
| `provider add <name\|file\|url>` | 安装或更新 provider |
| `provider list` | 已安装的 provider、它们的 base URL 和 key 来源 |
| `provider remove <name>` | 卸载；同时删除它的 key 和缓存 |
| `provider login <name> [--file]` | 保存它的 API key |
| `provider logout <name>` | 删除它已保存的 key |
| `provider default <name>` | 当 `-m` 只写模型名时使用它 |
| `provider host <name> [host]` | 查看或选择区域 host |

## 其他

| 命令 | 作用 |
| - | - |
| `balance [--provider p]` | 账户余额 |
| `version` | 打印版本号 |

## 全局参数

| 参数 | 含义 |
| - | - |
| `--json` | 以 JSON 输出结果，错误以 JSON 输出到 stderr |
| `-q`, `--quiet` | 隐藏进度信息 |
| `-v`, `--verbose` | 把每个 HTTP 请求记录到 stderr |
| `--dry-run` | 打印请求而不发送 |
| `--provider-file <file>` | 使用这个 provider 文件，替代已安装的同名 provider；可重复 |
| `--http-timeout` | 单个 HTTP 请求的超时时间（默认 10m） |
| `--max-retries` | 遇到限流以及可以安全重复的请求时的重试次数（默认 2） |

## 环境变量

| 变量 | 含义 |
| - | - |
| `IMGPLUG_<NAME>_KEY` | provider `<name>` 的 API key；短横线换成下划线 |
| `IMGPLUG_CONFIG_DIR` | 把配置、provider、task 和缓存都放在这个目录 |
| `IMGPLUG_VERSION`, `IMGPLUG_INSTALL_DIR`, `IMGPLUG_DOWNLOAD_URL` | 安装脚本选项；见[安装](../../README.zh-CN.md#安装) |

## 退出码

0 成功，1 错误，2 用法错误，3 认证失败，4 未找到，5 被限流，6 余额不足，7 生成失败，8 等待超时，9 网络错误，130 被中断。见 [AI agent 与脚本](ai-agents.md#退出码)。
