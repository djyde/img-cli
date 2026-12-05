# 语音

[English](../speech.md)

用你选择的音色把文字转成语音。

## 生成语音

```sh
img-cli speech -m vibetoken:minimax/speech-2.8-hd "Welcome back." --voice English_Graceful_Lady -o hello.mp3
```

语音结果总是会被保存：保存到 `-o` 指定的位置，或当前目录。

## 选择音色

`voices` 会列出音色 id。有的 provider 能列出你账号里的全部音色，包括克隆的音色；其他的则列出某个模型的音色：

```sh
img-cli voices elevenlabs
img-cli voices vibetoken:minimax/speech-2.8-hd
```

用 `--voice` 传入音色 id。带空格的 id 需要加引号：

```sh
img-cli speech -m vibetoken:minimax/speech-2.8-hd "你好" --voice "Chinese (Mandarin)_News_Anchor" -o hello.mp3
```

## 语速和格式

```sh
img-cli speech -m vibetoken:minimax/speech-2.8-hd "Take a deep breath." --speed 0.9 --format wav -o calm.wav
```

## 较长的文本

用 `-` 从文件读取文本：

```sh
cat script.txt | img-cli speech -m vibetoken:minimax/speech-2.8-hd - --voice English_Graceful_Lady -o narration.mp3
```

## 参数

| 参数 | 格式 |
| - | - |
| `--voice` | 音色 id |
| `--speed` | 数字，例如 `1.2` |
| `--format` | `mp3`、`wav`…… |

完整参数见[命令参考](commands/speech.md)。
