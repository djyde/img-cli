# image

[English](../../commands/image.md)

根据 prompt 生成图像，可以附带参考图。

## 快速上手

```sh
img-cli image -m vibetoken:bytedance/seedream-5.0-flash "a red apple" --aspect 16:9 -o out/
img-cli image -m grsai:nano-banana-2.1 "make it watercolor" --ref photo.jpg --size 2K
```

## 用法

```sh
img-cli image [prompt...] -m <provider:model> [flags]
```

prompt 可以作为参数传入，也可以用 `--prompt` 传入，或者传 `-` 从 stdin 读取。

## 参数

| 参数 | 含义 |
| - | - |
| `-m`, `--model` | `provider:model`，或默认 provider 的某个模型（必填） |
| `-p`, `--prompt` | prompt，或 `-` 表示从 stdin 读取 |
| `--aspect` | 宽高比 `W:H`（例如 `16:9`）或 `auto` |
| `--size` | `1K`、`2K`、`4K`、`8K` 或 `WIDTHxHEIGHT` |
| `--background` | `auto`、`transparent` 或 `opaque` |
| `--format` | 图像输出格式，例如 `svg` |
| `--layers` | 将一张 `--ref` 拆成 3 到 6 层位图，第一层是背景。prompt 可省略。 |
| `-n`, `--n` | 图片数量 |
| `--ref` | 参考图：URL 或文件；可重复 |
| `--mask` | 一张与第一张 `--ref` 尺寸相同的黑白 PNG，白色标记要编辑的区域 |
| `--seed` | 随机种子 |
| `--negative` | 不希望出现的内容 |
| `-o`, `--out` | 把结果保存到这个目录；只有一个结果时，也可以是文件 |
| `--no-wait` | 提交后立即返回 |
| `--timeout` | 等待结果的时长（默认 20m） |
| `--poll-interval` | 查询状态的间隔（默认取 provider 的设置，或 3s） |

此外还有[全局参数](overview.md#全局参数)。每个模型只接受其中一部分；`img-cli models show <provider:model>` 会列出是哪些。

## upscale

放大已有图片，不需要 prompt。模型会保留每张图的宽高比。

```sh
img-cli upscale -m google:gemini-nano-banana-3 photo.jpg cover.png --size 4K -o out/
```

直接传入文件或 URL，也可以改用多个 `--ref`。`--size` 指定目标档位：`2K`（默认）、`4K` 或 `8K`。上面的输出和等待参数同样适用。`models show` 会在 `upscale --size` 一行列出模型支持的放大档位。

## 另见

- [图像指南](../images.md)
- [task 与结果](../tasks.md)
