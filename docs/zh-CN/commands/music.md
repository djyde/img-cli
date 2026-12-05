# music

[English](../../commands/music.md)

生成音乐。

## 快速上手

```sh
img-cli music -m elevenlabs:music_v2_5 "lofi piano, rainy night" --duration 30 --instrumental -o lofi.mp3
```

## 用法

```sh
img-cli music [prompt...] -m <provider:model> [flags]
```

提示词可以作为参数传入，也可以用 `--prompt` 传入，或者传 `-` 从 stdin 读取。

## 参数

| 参数 | 含义 |
| - | - |
| `-m`, `--model` | `provider:model`，或默认 provider 的某个模型（必填） |
| `-p`, `--prompt` | 提示词，或 `-` 表示从 stdin 读取 |
| `--duration` | 时长，单位为整秒 |
| `--lyrics` | 要唱的歌词，或用 `@文件` 从文件读取 |
| `--instrumental` | 不要人声 |
| `--seed` | 随机种子 |
| `--format` | 音频格式，例如 `mp3` 或 `wav` |
| `-o`, `--out` | 把结果保存到这个文件或目录 |
| `--no-wait` | 提交后立即返回，用于以 task 方式生成音乐的 provider |
| `--timeout` | 等待结果的时长（默认 20m） |
| `--poll-interval` | 查询状态的间隔（默认取 provider 的设置，否则为 5s） |

此外还有[全局参数](overview.md#全局参数)。`img-cli models show <provider:model>` 会列出模型支持的参数。

## 另见

- [音乐指南](../music.md)
