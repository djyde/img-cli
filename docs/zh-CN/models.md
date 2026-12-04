# 模型与参数

[English](../models.md)

每个模型支持的参数都不一样。这一页讲怎么找模型、查它支持什么参数，以及怎么传参数。

> 暂不支持对话补全（chat completion）类模型。

## 找模型

```sh
vibetoken models list --modality image
```

`ID` 那一列就是传给 `-m` 的值。

| 选项 | 作用 |
| - | - |
| `--modality` | 只看 `image`、`video`、`audio` 或 `3d` 模型 |
| `--provider` | 只看某个提供方，比如 `ByteDance` 或 `Kuaishou` |
| `--search` | 只看 id、名称或别名包含所有关键词的模型 |

`vibetoken models popular` 列出推荐模型。

## 查模型支持的参数

```console
$ vibetoken models schema bytedance/seedream-4.0
FIELD         TYPE    REQUIRED  DEFAULT  ALLOWED
prompt        text    required           max length 2000
aspect_ratio  enum    optional  "auto"   auto|1:1|4:3|3:4|16:9|9:16|3:2|2:3|21:9
n             number  optional  1        1..15; integer
size          enum    optional  "2K"     1K|2K|4K
```

`models get <model>` 显示模型的目录信息，`models pricing <model>` 显示完整价格。

## 传参数

常用参数在 `create` 上有专门的选项，其余的用 `-P` 或 `--body` 传。

| 选项 | 设置的字段 | 示例 |
| - | - | - |
| `--aspect-ratio` | `aspect_ratio` | `--aspect-ratio 16:9` |
| `--resolution` | `resolution`（图像、视频） | `--resolution 1080p` |
| `--duration` | `duration`，单位秒（视频） | `--duration 5` |
| `-n` | `n`，图片数量 | `-n 4` |
| `--negative-prompt` | `negative_prompt` | `--negative-prompt "text, watermark"` |
| `-P field=value` | 任意字段，可重复 | `-P size=4K -P seed=42` |
| `--body` | 整个 JSON 请求体：直接写、`@file` 或 `-`（stdin） | `--body @request.json` |

同一个字段设置了多次时，专门的选项优先于 `-P`，`-P` 优先于 `--body`。

`-P` 的值能解析成 JSON 时按 JSON 处理，所以 `n=2` 是数字，`watermark=false` 是布尔值。带点的字段名会生成嵌套对象：`-P provider.options.minimax.emotion=happy`。

## 使用输入图片

图生图、图生视频、图生 3D 模型用 `--image` 传入图片，可以是 URL 或本地文件。需要多张图时重复使用：

```sh
vibetoken image create -m bytedance/seedream-4.0-edit "make it watercolor" --image ./photo.jpg
```
