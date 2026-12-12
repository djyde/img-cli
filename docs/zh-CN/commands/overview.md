# 命令

[English](../../commands/overview.md)

img-cli 的全部命令，按用途分组。`img-cli <command> --help` 会显示同样的内容，并附带示例。

## 命令结构

```sh
img-cli <command> [subcommand] [arguments] [flags]
```

全局参数可以放在命令之前，也可以放在之后：

```sh
img-cli --json image -m grsai:nano-banana-2.1 "a fox"
img-cli image -m grsai:nano-banana-2.1 "a fox" --json
```

## 命令分组

### 生成

- [image](image.md)：生成图像
- [upscale](image.md#upscale)：放大已有图片，无需 prompt
- [video](video.md)：生成视频
- [speech](speech.md)：把文字转成语音
- [music](music.md)：生成音乐

### 管理

- [provider](provider.md)：安装 provider 并保存它们的 API key
- [models](models.md)：列出模型及其支持的参数
- [voices](voices.md)：列出可传给 `--voice` 的音色
- [task](task.md)：查看、等待和列出 task
- [balance](balance.md)：显示账户余额
- [upgrade](../installation.md#升级)：升级 img-cli，传 `--check` 可只检查版本

### 其他

- `version`：打印版本号
- `completion <shell>`：打印 bash、zsh、fish 或 PowerShell 的自动补全脚本

## 全局参数

| 参数 | 含义 |
| - | - |
| `--json` | 以 JSON 输出结果，错误以 JSON 输出到 stderr |
| `-q`, `--quiet` | 隐藏进度信息 |
| `-v`, `--verbose` | 把每个 HTTP 请求记录到 stderr |
| `--dry-run` | 打印请求而不发送 |
| `--provider-file <file>` | 用这个 provider 文件替代已安装的同名 provider；可重复 |
| `--http-timeout <duration>` | 单个 HTTP 请求的超时时间（默认 10m） |
| `--max-retries <n>` | 遇到限流以及可安全重复的请求时的重试次数（默认 2） |

## 环境变量

| 变量 | 含义 |
| - | - |
| `IMG_CLI_<NAME>_KEY` | provider `<name>` 的 API key；短横线换成下划线 |
| `IMG_CLI_CONFIG_DIR` | 把配置、provider、task 和缓存都放在这个目录中 |
| `IMG_CLI_VERSION`, `IMG_CLI_INSTALL_DIR`, `IMG_CLI_DOWNLOAD_URL` | 安装脚本的选项；见[安装](../installation.md) |

## 退出码

0 成功，1 错误，2 用法错误，3 认证失败，4 未找到，5 被限流，6 余额不足，7 生成失败，8 等待超时，9 网络错误，130 被中断。见[输出与退出码](../output.md#退出码)。
