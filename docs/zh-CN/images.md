# 图像

[English](../images.md)

根据 prompt 生成图像，用参考图编辑图像，并保存结果。所有 provider 的参数都一样。

## 根据 prompt 生成

```sh
img-cli image -m vibetoken:bytedance/seedream-5.0-flash "a red apple on a white table" --aspect 1:1 -o out/
```

指定形状和尺寸：

```sh
img-cli image -m grsai:nano-banana-2.1 "a mountain lake at dawn" --aspect 16:9 --size 2K -o out/
```

`--aspect` 接受 `W:H`（例如 `16:9`）或 `auto`。`--size` 接受分辨率档位或 `WIDTHxHEIGHT`，具体取决于模型。

[Nano Banana 3](https://aistudio.google.com/docs/models/gemini-nano-banana-3) 需要使用付费版 Gemini API，最高支持 `8K` 输出，最多可传入 14 张参考图：

```sh
img-cli image -m google:gemini-nano-banana-3 "日出时的阿尔卑斯山全景" --aspect 21:9 --size 8K -o out/
```

## 各家 provider 的 Nano Banana 3 支持情况

升级 img-cli 后，运行 `img-cli provider update` 更新已安装的 provider。RouterBase 还需要安装 `vibetoken`。使用动态模型目录时，运行 `img-cli models refresh routerbase` 或 `img-cli models refresh aihubmix` 刷新目录。

| 模型 | 最高分辨率 | 透明背景 | SVG | 蒙版 | 拆层 | 放大 |
| - | - | - | - | - | - | - |
| `google:gemini-nano-banana-3` | 8K | 支持 | 支持 | 支持 | 支持 | 1 到 14 张 |
| `fal:google/nano-banana-3` | 8K | 支持 | 支持 | 最高 2K | 支持 | 1 到 14 张 |
| `runway:nano_banana_3` | 8K | 支持 | 1K 或 2K | 单张参考图，1K | 支持 | 单张 |
| `laozhang:gemini-nano-banana-3` | 8K | 支持 | 支持 | 不支持 | 支持 | 单张 |
| `grsai:nano-banana-3` | 4K | 通过提示词 | 不支持 | 不支持 | 通过提示词 | 不支持 |
| `replicate:google/nano-banana-3` | 8K | 支持 | 不支持 | 不支持 | 不支持 | 不支持 |
| `openrouter:google/gemini-nano-banana-3` | 8K | 支持 | 不支持 | 不支持 | 不支持 | 不支持 |
| `routerbase:google/gemini-nano-banana-3-t2i` | 8K | 支持 | 支持 | 不支持 | 不支持 | 不支持 |
| `routerbase:google/gemini-nano-banana-3-edit` | 8K | 支持 | 支持 | 不支持 | 不支持 | 单张 |
| `aihubmix:gemini-nano-banana-3` | 8K | 不支持 | 不支持 | 不支持 | 不支持 | 不支持 |

RouterBase 纯文生图用 `-t2i`，有参考图时用 `-edit`。在 Grsai 上，img-cli 会把透明背景和拆层要求写进提示词，实际效果取决于模型是否遵循指令。

## 透明 PNG 和分层 SVG

使用 Google 时，`--background transparent` 会要求模型生成带 Alpha 通道的 PNG。传 `opaque` 可强制使用不透明背景，默认值 `auto` 让模型自行决定。

```sh
img-cli image -m google:gemini-nano-banana-3 "一张小熊猫贴纸" --background transparent -o panda.png
img-cli image -m google:gemini-nano-banana-3 "爵士乐海报，标题 BLUE NIGHT 可编辑" --format svg -o out/
```

`--format svg` 会请求带有可编辑文字和内嵌图片的分层 SVG。要转换已有图片，可用 `--ref` 传入 PNG、JPEG 或 WebP 文件。即使预览图的分辨率更高，SVG 内嵌的位图最高仍为 `2K`。

用 `-o out/` 同时保存 SVG 和 PNG 预览图，用 `-o poster.svg` 只保存 SVG。如果 API 只返回预览图，命令会报告生成失败。

## 把图片拆成多个图层

用 `--ref` 传入一张原图，用 `--layers` 指定总层数（含背景，共 3 到 6 层）。也可以通过提示词指定要分开的元素：

```sh
img-cli image -m google:gemini-nano-banana-3 --ref poster.jpg --layers 4 -o layers/
img-cli image -m fal:google/nano-banana-3 --ref desk.jpg --layers 3 "把杯子和绿植各拆成一层" -o layers/
```

`--layers` 输出多张独立位图。按文件编号从下往上叠放，第一张是补全后的背景（可能是 JPEG），上面是透明前景。需要单个可编辑的设计文件时，改用 `--format svg`。

拆层时省略 `-n`、`--mask`、`--format` 和 `--background`。Runway 还需省略 `--size` 和 `--aspect`。部分 provider 按图层计费。如果返回的层数不符，img-cli 会把已有结果保存到 `-o` 指定的目录，报错退出，不会自动重新提交。

## 用参考图编辑

用 `--ref` 传入一张或多张图片，可以是 URL 或本地文件，再描述你想要的改动：

```sh
img-cli image -m grsai:nano-banana-2.1 "make it watercolor" --ref photo.jpg -o out/
img-cli image -m vibetoken:bytedance/seedream-5.0-flash-edit \
  "put the sofa from image 2 against the wall in image 1" --ref room.jpg --ref sofa.jpg -o out/
```

有些 API 只接受公开的 URL；对这些模型传入本地文件会被拒绝，并给出相应的提示。

## 用蒙版局部编辑

使用 Google 时，第一张 `--ref` 是底图。用不透明的黑白 PNG 做蒙版，尺寸要和底图按正确方向显示时一致。白色标记要改的区域，黑色标记要保留的区域。后续 `--ref` 可以提供风格或物体参考。

```sh
img-cli image -m google:gemini-nano-banana-3 "把杯子换成玻璃花瓶" --ref desk.jpg --mask mug.png -o out/
```

底图必须不透明，总像素约为 26 万到 420 万。输出保持原图尺寸，无需设置 `--aspect` 或 `--size`。蒙版编辑不支持分层 SVG。

## 无需 prompt 放大图片

```sh
img-cli upscale -m google:gemini-nano-banana-3 photo.jpg --size 4K -o out/
img-cli upscale -m google:gemini-nano-banana-3 a.png b.jpg -o out/
```

Google 每次接受 1 到 14 张图片，按输入顺序返回结果。`2K`（默认）、`4K` 和 `8K` 是目标档位，实际尺寸取决于原图。要把 1K 原图放大到 8K，先放大到 2K，再对结果执行 `upscale --size 8K`。两次请求分别计费。

## 一次生成多张

```sh
img-cli image -m vibetoken:bytedance/seedream-5.0-flash "a logo for a coffee shop" -n 4 -o logos/
```

文件会保存为 `<task>-1.<ext>`、`<task>-2.<ext>`，依此类推。

## 较长的 prompt

用 `-` 从文件或其他命令读取 prompt：

```sh
cat prompt.txt | img-cli image -m vibetoken:bytedance/seedream-5.0-flash - -o out/
```

## 参数

| 参数 | 格式 |
| - | - |
| `--aspect` | `W:H`（例如 `16:9`）或 `auto` |
| `--size` | `1K`、`2K`、`4K`、`8K` 或 `WIDTHxHEIGHT` |
| `--background` | `auto`、`transparent` 或 `opaque` |
| `--format` | 输出格式，例如 `svg` |
| `--layers` | 将一张参考图拆成 3 到 6 层 |
| `-n`, `--n` | 图片数量 |
| `--ref` | 参考图，URL 或文件；可重复传入多张 |
| `--mask` | 第一张 `--ref` 的 PNG 蒙版，URL 或文件 |
| `--seed` | 整数 |
| `--negative` | 不希望出现的内容 |

每个模型只支持其中一部分；`img-cli models show <provider:model>` 会列出是哪些。`image` 的完整参数见[命令参考](commands/image.md)。

## 小贴士

- 先加 `--dry-run` 运行一次，不花钱就能看到请求内容。
- Gemini 模型返回的是图片数据而不是链接；img-cli 总会保存这些文件，保存到 `-o` 指定的位置或当前目录。
