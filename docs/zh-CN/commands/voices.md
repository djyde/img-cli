# voices

[English](../../commands/voices.md)

列出可以传给 `--voice` 的音色 id。

## 快速上手

```sh
img-cli voices elevenlabs
img-cli voices vibetoken:minimax/speech-2.8-hd
```

## 用法

```sh
img-cli voices <provider|provider:model>
```

如果 provider 插件声明了 `[voices]`，会列出你账号里的全部音色，包括你克隆或设计的音色；这需要 API key。其他 provider 列出的是某个模型声明的音色，所以要指定模型。加 `--json` 时结果是 `{"id", "name"}` 的数组。

```text
VOICE                 NAME
CwhRBWXzGAHq8TQ4Fs17  Roger - Laid-Back, Casual, Resonant
EXAVITQu4vr4xnSDxMaL  Sarah - Mature, Reassuring, Confident
```

## 另见

- [语音指南](../speech.md)
