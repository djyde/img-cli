# 认证

[English](../authentication.md)

除了 `models`，所有命令都需要 VibeToken API key。在 <https://vibetoken.cn/api-key> 创建，key 以 `sk-rb-` 开头。

## 保存 key

```sh
vibetoken auth login
```

粘贴 key 后回车。`vibetoken` 会先校验，再存进系统钥匙串：macOS 钥匙串、Windows 凭据管理器，或 Linux 的 Secret Service。没有钥匙串的系统会存到只有你能读的配置文件里。

如果已经设置了 `VIBETOKEN_API_KEY`，直接回车就会保存它。

| 选项 | 作用 |
| - | - |
| `--storage` | `auto`（默认：钥匙串，没有则用文件）、`keyring` 或 `file` |
| `--no-verify` | 不校验，直接保存 |

key 也可以从 stdin 传入，比如 `pbpaste | vibetoken auth login`。

## 不保存，直接用

在 CI、容器和 agent 沙箱里，改用环境变量：

```sh
export VIBETOKEN_API_KEY=sk-rb-...
```

`vibetoken` 按下面的顺序取第一个找到的 key：

1. `--api-key` 参数
2. `VIBETOKEN_API_KEY` 环境变量
3. 系统钥匙串
4. 配置文件

## 查看或删除 key

| 命令 | 作用 |
| - | - |
| `vibetoken auth status` | 显示正在用的 key、它的来源、已用金额和额度 |
| `vibetoken auth logout` | 从钥匙串和配置文件中删除保存的 key |

没有配置 key 时，`auth status` 以退出码 3 结束，脚本可以先用它检查。
