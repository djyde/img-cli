# 参考

[English](../reference.md)

适用于所有命令的选项和配置。单个命令自己的选项，运行 `vibetoken <command> --help`。

## 命令

| 命令 | 作用 |
| - | - |
| `image`、`video`、`3d` | 生成任务的 `create`、`get`、`wait`、`find` |
| `audio speech` | 把文本转成音频文件 |
| `generation <id>` | 查看一次生成的花费 |
| `models` | `list`、`get`、`schema`、`pricing`、`popular` |
| `billing` | `balance`、`transactions` |
| `auth` | `login`、`logout`、`status` |
| `config` | `list`、`get`、`set`、`unset`、`path` |
| `api <path>` | 向任意接口发送原始请求 |
| `commands` | 列出所有命令和选项 |
| `completion <shell>` | 输出 shell 补全脚本 |
| `version` | 输出版本号 |

## 全局选项

| 选项 | 作用 |
| - | - |
| `--json` | 输出 JSON，等同于 `-o json` |
| `-q`, `--quiet` | 隐藏 stderr 上的进度 |
| `--dry-run` | 输出请求内容，不发送 |
| `--api-key` | 使用这个 API key |
| `-v`, `--verbose` | 把 HTTP 请求记录到 stderr |
| `--max-retries` | 遇到限流和临时错误时的重试次数（默认 3） |
| `--http-timeout` | 单个 HTTP 请求的超时（默认 10m） |
| `--base-url` | API 地址（默认 `https://vibetoken.cn`） |

## 配置

每项配置都可以来自命令行选项、环境变量或配置文件，优先级依次降低。

| 配置 | 选项 | 环境变量 | 配置文件中的 key |
| - | - | - | - |
| API key | `--api-key` | `VIBETOKEN_API_KEY` | （用 `auth login`） |
| 输出格式 | `-o`、`--json` | `VIBETOKEN_OUTPUT` | `output` |
| API 地址 | `--base-url` | `VIBETOKEN_BASE_URL` | `base_url` |

```sh
vibetoken config set output json   # 默认输出 JSON
vibetoken config list              # 所有配置及其来源
vibetoken config path              # 配置文件的位置
```

`VIBETOKEN_CONFIG_DIR` 可以更改配置目录。

## Shell 补全

```sh
vibetoken completion zsh > "${fpath[1]}/_vibetoken"   # zsh
vibetoken completion bash > /etc/bash_completion.d/vibetoken
vibetoken completion fish > ~/.config/fish/completions/vibetoken.fish
```

## 退出码

见 [AI agent 与脚本](ai-agents.md#退出码)。
