# voices

[中文](../zh-CN/commands/voices.md)

List the voice ids to pass to `--voice`.

## Quick start

```sh
img-cli voices elevenlabs
img-cli voices vibetoken:minimax/speech-2.8-hd
```

## Usage

```sh
img-cli voices <provider|provider:model>
```

A provider whose plugin declares `[voices]` lists every voice of your account, including the ones you cloned or designed; this needs the API key. Other providers list the voices one model declares, so give a model. With `--json`, the result is an array of `{"id", "name"}`.

```text
VOICE                 NAME
CwhRBWXzGAHq8TQ4Fs17  Roger - Laid-Back, Casual, Resonant
EXAVITQu4vr4xnSDxMaL  Sarah - Mature, Reassuring, Confident
```

## See also

- [Speech guide](../speech.md)
