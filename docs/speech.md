# Speech

[中文](zh-CN/speech.md)

Turn text into speech with a voice of your choice.

## Generate speech

```sh
img-cli speech -m vibetoken:minimax/speech-2.8-hd "Welcome back." --voice English_Graceful_Lady -o hello.mp3
```

Speech results are always saved: to `-o`, or the current directory.

## Pick a voice

`voices` lists the voice ids. Some providers list every voice of your account, including cloned ones; others list the voices of one model:

```sh
img-cli voices elevenlabs
img-cli voices vibetoken:minimax/speech-2.8-hd
```

Pass the voice id with `--voice`. Ids with spaces need quotes:

```sh
img-cli speech -m vibetoken:minimax/speech-2.8-hd "你好" --voice "Chinese (Mandarin)_News_Anchor" -o hello.mp3
```

## Speed and format

```sh
img-cli speech -m vibetoken:minimax/speech-2.8-hd "Take a deep breath." --speed 0.9 --format wav -o calm.wav
```

## Long text

Read the text from a file with `-`:

```sh
cat script.txt | img-cli speech -m vibetoken:minimax/speech-2.8-hd - --voice English_Graceful_Lady -o narration.mp3
```

## Flags

| Flag | Format |
| - | - |
| `--voice` | Voice id |
| `--speed` | Number, such as `1.2` |
| `--format` | `mp3`, `wav`, … |

The full list is in the [command reference](commands/speech.md).
