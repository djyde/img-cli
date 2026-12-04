# vibetoken

[VibeToken](https://vibetoken.cn) 的命令行客户端：生成图像、视频、3D 模型和语音，查看模型、参数和定价，查询费用和余额。

> 暂不支持对话补全（chat completion）类模型。

[English](README.md) · [网站](https://vt-cli.lutaonan.com)

## 安装

### macOS 和 Linux

```sh
curl -fsSL https://vt-cli.lutaonan.com/install.sh | bash
```

`vibetoken` 会安装到 `~/.local/bin`，重新运行即可升级。可选环境变量：

| 变量 | 作用 |
| - | - |
| `VIBETOKEN_VERSION` | 安装指定版本，如 `v0.1.0` |
| `VIBETOKEN_INSTALL_DIR` | 安装到其他目录 |
| `VIBETOKEN_DOWNLOAD_URL` | 从镜像下载 |

### Windows

在 PowerShell 中运行：

```powershell
$dir = "$env:LOCALAPPDATA\Programs\vibetoken"
New-Item -ItemType Directory -Force $dir | Out-Null
Invoke-WebRequest https://github.com/djyde/vibetoken-cli/releases/latest/download/vibetoken_windows_amd64.zip -OutFile "$env:TEMP\vibetoken.zip"
Expand-Archive "$env:TEMP\vibetoken.zip" $dir -Force
[Environment]::SetEnvironmentVariable("Path", [Environment]::GetEnvironmentVariable("Path", "User") + ";$dir", "User")
```

完成后打开一个新的终端。ARM 设备请改用 `vibetoken_windows_arm64.zip`。也可以从 [Releases](https://github.com/djyde/vibetoken-cli/releases) 手动下载 zip，把 `vibetoken.exe` 放到 `PATH` 中的任意目录。

### 从源码安装

```sh
go install github.com/djyde/vibetoken-cli/cmd/vibetoken@latest
```

## 快速开始

```sh
vibetoken auth login                                  # 保存 API key
vibetoken models list --modality image                # 选一个模型
vibetoken image create -m bytedance/seedream-5.0-flash "a red apple" --dir ./out
```

完整步骤见[快速上手](docs/zh-CN/quickstart.md)。

## 文档

| 页面 | 内容 |
| - | - |
| [快速上手](docs/zh-CN/quickstart.md) | 从安装到生成第一张图 |
| [认证](docs/zh-CN/authentication.md) | 保存 key、CI 和环境变量 |
| [模型与参数](docs/zh-CN/models.md) | 找模型，传模型参数 |
| [生成](docs/zh-CN/generating.md) | 图像、视频、3D、语音，以及耗时较长的任务 |
| [费用与余额](docs/zh-CN/billing.md) | 价格、单次任务花费和余额 |
| [AI agent 与脚本](docs/zh-CN/ai-agents.md) | JSON 输出、退出码和安全重试 |
| [参考](docs/zh-CN/reference.md) | 命令、全局选项和配置 |

在用 AI agent？把 [AI agent 与脚本](docs/zh-CN/ai-agents.md#让-agent-学会用这个-cli) 里的那段说明粘贴到它的指令里。

参与开发见 [CONTRIBUTING.zh-CN.md](CONTRIBUTING.zh-CN.md)。
