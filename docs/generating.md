# Generating

[中文](zh-CN/generating.md)

Three commands generate media: `image`, `video`, and `speech`. They take the same flags whatever the provider, and each model rejects the flags it does not support before anything is sent.

## Pick a model

```sh
imgplug models list                         # every installed provider
imgplug models list --provider grsai --kind image
imgplug models show vibetoken:bytedance/seedance-2-t2v
```

`models show` prints the flags a model accepts:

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

A model is always `provider:model`. After `imgplug provider default <name>`, `-m` can name just the model.

## Images

```sh
imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a red apple" --aspect 16:9 --size 2K -o out/
imgplug image -m grsai:nano-banana-2.1 "make it watercolor" --ref photo.jpg
```

| Flag | Format |
| - | - |
| `--aspect` | `W:H`, such as `16:9`, or `auto` |
| `--size` | `1K`, `2K`, `4K`, or `WIDTHxHEIGHT` |
| `-n`, `--n` | number of images |
| `--seed` | integer |
| `--negative` | what to leave out |
| `--ref` | reference image, URL or local file; repeat for more |

## Video

```sh
imgplug video -m vibetoken:bytedance/seedance-2-t2v "a cat playing piano" --duration 5 --aspect 16:9 --audio
imgplug video -m laozhang:MiniMax-H3 "camera zooms out" --first-frame https://example.com/a.png --resolution 768p --duration 6
```

| Flag | Format |
| - | - |
| `--aspect` | `W:H` |
| `--resolution` | `480p`, `720p`, `1080p`, `2k`, `4k` |
| `--duration` | whole seconds |
| `--audio` | generate a soundtrack; `--audio=false` turns it off |
| `--first-frame`, `--last-frame` | image, URL or local file |
| `--ref` | reference image; repeat for more |
| `--seed`, `--negative` | as for images |

Write values in imgplug's format. When a model spells a listed value differently, such as `720P`, imgplug sends the model's spelling.

## Speech

```sh
imgplug speech -m vibetoken:minimax/speech-2.8-hd "你好" --voice "Chinese (Mandarin)_News_Anchor" -o hello.mp3
```

| Flag | Format |
| - | - |
| `--voice` | voice id; `models show` lists them when the provider declares them |
| `--speed` | number, such as `1.2` |
| `--format` | `mp3`, `wav`, … |

## Prompts and input files

Pass the prompt as arguments, with `--prompt`, or as `-` to read it from stdin:

```sh
cat prompt.txt | imgplug image -m vibetoken:bytedance/seedream-5.0-flash -
```

`--ref`, `--first-frame`, and `--last-frame` take an `https://` URL, a local file, or a `data:` URI. Some APIs accept only public URLs; for those models a local file is rejected with a message saying so.

## Results

By default imgplug waits for the task and prints its result URLs. Add `-o`:

- `-o out/` saves every result into `out/` as `<task>.<ext>`, or `<task>-1.<ext>`, `<task>-2.<ext>` for several.
- `-o cat.png` saves the single result to that file.

Results that come back as data instead of a URL, such as Gemini images and speech, are always saved: into `-o`, or the current directory.

Result links usually expire after a few days, so save what you want to keep.

## Tasks

Every generation is recorded locally with a short task id, so you can come back to it:

```sh
imgplug video -m vibetoken:bytedance/seedance-2-t2v "a cat" --no-wait   # submit and return
imgplug task wait 8a1c2e44b0f1 -o out/                                   # wait and download
imgplug task get 8a1c2e44b0f1                                            # check once
imgplug task list                                                        # recent tasks
```

Ctrl-C stops waiting, not the task; it keeps running at the provider. `--timeout` (default 20 minutes) limits how long to wait, and `--poll-interval` overrides how often to check.

## Costs and balance

When the provider reports a cost, it is part of the result, in the provider's currency:

```text
cost:       0.084 CNY
```

`imgplug balance` shows the balance of every provider whose plugin declares a balance endpoint.

## Preview a request

`--dry-run` prints the request imgplug would send, after checking the flags, and sends nothing. It is the quickest way to see what a plugin does with your flags:

```sh
imgplug image -m grsai:nano-banana-2.1 "a fox" --aspect 16:9 --dry-run
```
