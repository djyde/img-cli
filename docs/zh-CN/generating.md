# 生成

[English](../generating.md)

图像、视频和 3D 的用法完全一样：`create` 提交任务、等它完成，然后输出结果。语音则直接返回音频文件。

## 图像、视频和 3D

```sh
vibetoken image create -m bytedance/seedream-5.0-flash "a red apple on a white table" --dir ./out
vibetoken video create -m bytedance/seedance-2-t2v "a cat playing piano" --duration 5 --dir ./out
vibetoken 3d create -m tripo/h3.1-text-to-3d "a ceramic teapot" --dir ./models
```

| 选项 | 作用 |
| - | - |
| `-m`, `--model` | 模型 id（必填），见[模型与参数](models.md) |
| `-p`, `--prompt` | 提示词；也可以像上面那样直接写在命令末尾 |
| `-i`, `--image` | 输入图片：URL 或本地文件，可重复 |
| `-d`, `--dir` | 把所有结果文件下载到这个目录，文件名为 `<id>-<name>` |
| `--no-wait` | 提交后立即返回任务 id |
| `--timeout` | 最多等多久（默认 `20m`） |
| `--poll-interval` | 查询状态的间隔（图像默认 `3s`，视频和 3D 默认 `5s`） |
| `--client-request-id` | 幂等 key，见[重试不会重复扣费](ai-agents.md#重试不会重复扣费) |
| `--callback-url` | 任务完成时接收结果的 HTTPS 地址 |

尺寸、比例、时长等模型参数见[模型与参数](models.md#传参数)。

不加 `--dir` 时只输出结果 URL。URL 7 天后失效，需要保留的请下载。

## 耗时较长的任务

图像几秒就好，视频和 3D 可能要几分钟。`create` 等待期间可以随时停止等待，任务不会丢。

| 命令 | 作用 | 选项 |
| - | - | - |
| `video create … --no-wait` | 提交，输出任务 id 后返回 | |
| `video get <id>` | 查一次状态 | `--dir`：已完成时下载 |
| `video wait <id>` | 等到任务完成 | `--dir`、`--timeout`、`--poll-interval` |
| `video find <key>` | 用 `--client-request-id` 找回任务 | |

Ctrl-C 只会停止等待，任务继续运行，成功后照常扣费。CLI 会输出继续等待的 `wait` 命令。`--timeout`（默认 20 分钟）到时也是一样。

图像和 3D 任务把 `video` 换成 `image` 或 `3d` 即可。

## 语音

```sh
vibetoken audio speech -m minimax/speech-2.8-turbo --voice "Chinese (Mandarin)_News_Anchor" "你好，世界！"
```

音频保存为 `speech.mp3`。

| 选项 | 作用 |
| - | - |
| `-m`, `--model` | 语音模型 id（必填），比如 `minimax/speech-2.8-turbo` |
| `--voice` | 音色 id，见 [MiniMax 系统音色](https://platform.minimaxi.com/docs/faq/system-voice-id) |
| `-O`, `--out` | 输出文件（默认 `speech.<format>`）；`-` 表示写到 stdout |
| `-f`, `--format` | `mp3`（默认）、`wav`、`flac`、`pcm` 或 `opus` |
| `--speed` | 语速，`0.5` 到 `2`（默认 `1`） |
| `-P field=value` | 其他字段，比如 `-P provider.options.minimax.emotion=happy` |

不在命令里写文本时，从 stdin 读取：

```sh
cat script.txt | vibetoken audio speech -m minimax/speech-2.8-hd --voice "Chinese (Mandarin)_News_Anchor" -O narration.mp3
```
