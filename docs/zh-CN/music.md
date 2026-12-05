# 音乐

[English](../music.md)

根据描述生成一首歌或一段纯音乐。

## 生成音乐

```sh
img-cli music -m elevenlabs:music_v2_5 "lofi piano, rainy night, slow" --duration 30 --instrumental -o lofi.mp3
```

提示词描述风格、情绪和乐器。`--duration` 是时长，单位为整秒；不传时由模型决定。

## 歌词

歌词可以直接传文本，或者用 `@文件` 从文件读取：

```sh
img-cli music -m elevenlabs:music_v2_5 "upbeat synth pop, female vocals" --lyrics @lyrics.txt --duration 60 -o song.mp3
```

`--instrumental` 表示不要人声。

## 格式

```sh
img-cli music -m elevenlabs:music_v2_5 "ambient drone" --format opus_48000_128 -o drone.ogg
```

模型支持哪些格式，用 `img-cli models show <provider:model>` 查看。

## 参数

| 参数 | 格式 |
| - | - |
| `--duration` | 整秒 |
| `--lyrics` | 文本，或 `@文件` |
| `--instrumental` | 不要人声 |
| `--seed` | 整数 |
| `--format` | 取决于模型 |

以数据形式返回的结果总是会被保存：保存到 `-o` 指定的位置，或当前目录。完整参数见[命令参考](commands/music.md)。
