# 安装

[English](../installation.md)

img-cli 是一个独立的二进制文件，不需要安装任何运行时。它支持 macOS、Linux 和 Windows，x64 和 ARM 均可。

## macOS 和 Linux

```sh
curl -fsSL https://img-cli.dev/install.sh | bash
```

脚本会选择适合你系统的版本，校验 SHA-256，然后把 `img-cli` 安装到 `~/.local/bin`。

| 变量 | 作用 |
| - | - |
| `IMG_CLI_VERSION` | 安装指定版本，例如 `v0.2.0` |
| `IMG_CLI_INSTALL_DIR` | 安装到其他目录 |
| `IMG_CLI_DOWNLOAD_URL` | 从镜像下载 |

```sh
IMG_CLI_INSTALL_DIR="$HOME/bin" curl -fsSL https://img-cli.dev/install.sh | bash
```

## Windows

在 PowerShell 中运行：

```powershell
irm https://img-cli.dev/install.ps1 | iex
```

它会选择适合你 CPU 的版本，校验 SHA-256，安装到 `%LOCALAPPDATA%\Programs\img-cli`，并把这个目录加入 `PATH`。同样可以用这些 `IMG_CLI_*` 变量指定版本、目录或镜像。

## 手动下载

从 [Releases](https://github.com/djyde/img-cli/releases) 下载适合你系统的压缩包，把 `img-cli`（或 `img-cli.exe`）放到 `PATH` 中的任意目录。

## 从源码安装

装好 Go 之后：

```sh
go install github.com/djyde/img-cli/cmd/img-cli@latest
```

## 验证安装

```sh
img-cli version
```

如果 shell 找不到 `img-cli`，说明安装目录不在 `PATH` 中；安装脚本会打印出需要加到 shell 配置文件里的那一行。

## 升级

```sh
img-cli upgrade --check   # 只检查版本，不下载压缩包
img-cli upgrade           # 升级到最新稳定版
```

`upgrade` 从 GitHub Releases 查询最新稳定版，下载当前平台的压缩包，校验 SHA-256 后原地替换你运行的可执行文件。如果当前版本相同或更新，就不会下载。升级需要安装目录的写入权限。

升级不会改动密钥、设置、任务记录或已安装的 provider。要更新 provider 文件，另行运行 `img-cli provider update`。

如果旧版还没有 `upgrade` 命令，请重新运行安装脚本。开发构建可以用 `--check` 查看最新稳定版，`upgrade` 不会覆盖开发构建。

## 卸载

删除二进制文件即可。如果还想删除 provider、已保存的 key 和 task 记录，再删除[使用 provider](providers.md#文件位置) 中列出的配置目录。

## 下一步

- [保存 provider 的 key](authentication.md)
- [完成第一次生成](quickstart.md)
