# 视频

[English](../video.md)

根据 prompt、首尾帧或参考图生成视频。视频需要几分钟，所以本页也介绍如何先提交、稍后再取结果。

## 根据 prompt 生成

```sh
img-cli video -m vibetoken:bytedance/seedance-2-t2v "a cat playing piano" --duration 5 --aspect 16:9 -o out/
```

`--duration` 是整数秒；`--resolution` 为 `480p`、`720p`、`1080p`、`2k` 或 `4k`。对能生成音轨的模型，加 `--audio` 生成音轨，`--audio=false` 关闭。

## 从图片开始

让首帧动起来，或者同时指定首尾两帧：

```sh
img-cli video -m laozhang:MiniMax-H3 "camera zooms out" --first-frame start.png --resolution 768p --duration 6 -o out/
img-cli video -m vibetoken:kuaishou/kling-v4-i2v "the flower blooms" --first-frame bud.png --last-frame flower.png -o out/
```

用参考图指定风格或角色的模型使用 `--ref`，可重复传入多张。有些模型还能参考视频的动作或音频的声音：

```sh
img-cli video -m grsai:wan-3.0 "舞者跟着节奏跳舞" --ref dancer.png --ref-video moves.mp4 --ref-audio beat.mp3 -o out/
```

## 先提交，稍后取结果

```sh
img-cli video -m vibetoken:bytedance/seedance-2-t2v "a cat playing piano" --no-wait
img-cli task wait 8a1c2e44b0f1 -o out/
```

关闭终端或按 Ctrl-C 不会停止 task；`task wait` 可以接着等。见 [task 与结果](tasks.md)。

## 参数

| 参数 | 格式 |
| - | - |
| `--aspect` | `W:H` |
| `--resolution` | `480p`、`720p`、`1080p`、`2k`、`4k` |
| `--duration` | 整数秒 |
| `--audio` | 生成音轨；`--audio=false` 关闭 |
| `--first-frame`, `--last-frame` | 图片，URL 或文件 |
| `--ref` | 参考图；可重复传入多张 |
| `--ref-video`, `--ref-audio` | 参考视频或音频，URL 或文件；可重复传入多个 |
| `--seed`, `--negative` | 与图像相同 |

每个模型只支持其中一部分，取值往往也有自己的列表；用 `img-cli models show <provider:model>` 查看。完整参数见[命令参考](commands/video.md)。
