# 生成

[English](../generating.md)

生成媒体的命令有三个：`image`、`video` 和 `speech`。无论用哪个 provider，它们都接受相同的参数；每个模型会在发送任何内容之前拒绝它不支持的参数。

## 选择模型

```sh
imgplug models list                         # every installed provider
imgplug models list --provider grsai --kind image
imgplug models show vibetoken:bytedance/seedance-2-t2v
```

`models show` 会列出模型接受的参数：

```text
model:  vibetoken:bytedance/seedance-2-t2v
kind:   video
api:    generations

FLAG          VALUES
--aspect      adaptive, 21:9, 16:9, 4:3, 1:1, 3:4, 9:16
--audio       any
--duration    4 to 15
--resolution  480p, 720p, 1080p
```

模型总是写成 `provider:model`。运行 `imgplug provider default <name>` 之后，`-m` 可以只写模型名。

## 图像

```sh
imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a red apple" --aspect 16:9 --size 2K -o out/
imgplug image -m grsai:nano-banana-2.1 "make it watercolor" --ref photo.jpg
```

| 参数 | 格式 |
| - | - |
| `--aspect` | `W:H`，例如 `16:9`，或 `auto` |
| `--size` | `1K`、`2K`、`4K` 或 `WIDTHxHEIGHT` |
| `-n`, `--n` | 图片数量 |
| `--seed` | 整数 |
| `--negative` | 不希望出现的内容 |
| `--ref` | 参考图，URL 或本地文件；可重复传入多张 |

## 视频

```sh
imgplug video -m vibetoken:bytedance/seedance-2-t2v "a cat playing piano" --duration 5 --aspect 16:9 --audio
imgplug video -m laozhang:MiniMax-H3 "camera zooms out" --first-frame https://example.com/a.png --resolution 768p --duration 6
```

| 参数 | 格式 |
| - | - |
| `--aspect` | `W:H` |
| `--resolution` | `480p`、`720p`、`1080p`、`2k`、`4k` |
| `--duration` | 整数秒 |
| `--audio` | 生成声音；`--audio=false` 关闭 |
| `--first-frame`, `--last-frame` | 图片，URL 或本地文件 |
| `--ref` | 参考图；可重复传入多张 |
| `--seed`, `--negative` | 与图像相同 |

取值请按 imgplug 的格式写。如果某个模型列出的取值写法不同，例如 `720P`，imgplug 会按模型的写法发送。

## 语音

```sh
imgplug speech -m vibetoken:minimax/speech-2.8-hd "你好" --voice "Chinese (Mandarin)_News_Anchor" -o hello.mp3
```

| 参数 | 格式 |
| - | - |
| `--voice` | 音色 id；provider 声明了音色时，`models show` 会列出 |
| `--speed` | 数字，例如 `1.2` |
| `--format` | `mp3`、`wav`、… |

## Prompt 和输入文件

prompt 可以作为命令参数传入，也可以用 `--prompt` 传入，或者写 `-` 从 stdin 读取：

```sh
cat prompt.txt | imgplug image -m vibetoken:bytedance/seedream-5.0-flash -
```

`--ref`、`--first-frame` 和 `--last-frame` 接受 `https://` URL、本地文件或 `data:` URI。有些 API 只接受公开 URL；对这些模型，本地文件会被拒绝，并给出说明原因的提示。

## 结果

默认情况下，imgplug 会等待 task 完成并打印结果 URL。加上 `-o`：

- `-o out/` 把每个结果保存到 `out/`，文件名为 `<task>.<ext>`；有多个结果时为 `<task>-1.<ext>`、`<task>-2.<ext>`。
- `-o cat.png` 把唯一的结果保存到这个文件。

以数据而不是 URL 形式返回的结果，例如 Gemini 图像和语音，总是会被保存：保存到 `-o` 指定的位置，或者当前目录。

结果链接通常几天后就会失效，想保留的内容请及时保存。

## Task

每次生成都会在本地记录一个简短的 task id，方便之后回来查看：

```sh
imgplug video -m vibetoken:bytedance/seedance-2-t2v "a cat" --no-wait   # submit and return
imgplug task wait 8a1c2e44b0f1 -o out/                                   # wait and download
imgplug task get 8a1c2e44b0f1                                            # check once
imgplug task list                                                        # recent tasks
```

Ctrl-C 只停止等待，不会停止 task；它会继续在 provider 那边运行。`--timeout`（默认 20 分钟）限制等待多久，`--poll-interval` 可以覆盖检查的间隔。

## 费用和余额

当 provider 返回费用时，费用会作为结果的一部分显示，币种为 provider 的币种：

```text
cost:       0.084 CNY
```

`imgplug balance` 会显示每个在插件中声明了余额接口的 provider 的余额。

## 预览请求

`--dry-run` 会在检查完参数之后，打印 imgplug 将要发送的请求，但什么都不发送。想知道插件如何处理你的参数，这是最快的办法：

```sh
imgplug image -m grsai:nano-banana-2.1 "a fox" --aspect 16:9 --dry-run
```
