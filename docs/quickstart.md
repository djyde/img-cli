# Quickstart

[中文](zh-CN/quickstart.md)

Go from a fresh install to your first generated image in about a minute. You need `vibetoken` [installed](../README.md#install) and a VibeToken account.

## 1. Log in

Create an API key at <https://vibetoken.cn/api-key>, then save it:

```sh
vibetoken auth login
```

Paste the key when asked. It is stored in your system keychain, so you only do this once. See [Authentication](authentication.md) for CI and other options.

## 2. Pick a model

```console
$ vibetoken models list --modality image
ID                                 MODALITY  PROVIDER   PRICE (CNY)
bytedance/seedream-4.0             image     ByteDance  0.2000 / generation
bytedance/seedream-5.0-flash       image     ByteDance  0.1200 / generation
…
```

The `ID` column is what you pass to `-m`.

## 3. Generate

```console
$ vibetoken image create -m bytedance/seedream-5.0-flash "a red apple on a white table" --dir ./out
  success 9s
saved out/88f86396-34fa-4641-9b25-3905f452ec1a-0.jpg
id:      88f86396-34fa-4641-9b25-3905f452ec1a
status:  success
model:   bytedance/seedream-5.0-flash
cost:    0.084
https://vibetoken-media.oss-cn-beijing.aliyuncs.com/…/0.jpg  -> out/88f86396-…-0.jpg
```

The command submits the task, waits for it to finish, and downloads the result into `./out`.

## Next steps

- [Models and parameters](models.md): set size, aspect ratio, duration, and any other option a model accepts.
- [Generating](generating.md): video, 3D, speech, and tasks that take minutes.
- [AI agents and scripts](ai-agents.md): JSON output, exit codes, and safe retries.
