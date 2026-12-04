# Models and parameters

[中文](zh-CN/models.md)

Each model accepts its own set of options. This page shows how to find a model, look up what it accepts, and pass those options.

> Chat completion models are not supported yet.

## Find a model

```sh
vibetoken models list --modality image
```

The `ID` column is what you pass to `-m`.

| Option | Effect |
| - | - |
| `--modality` | Only `image`, `video`, `audio`, or `3d` models |
| `--provider` | Only one provider, such as `ByteDance` or `Kuaishou` |
| `--search` | Only models whose id, name, or alias contains every word |

`vibetoken models popular` lists recommended models.

## See what a model accepts

```console
$ vibetoken models schema bytedance/seedream-4.0
FIELD         TYPE    REQUIRED  DEFAULT  ALLOWED
prompt        text    required           max length 2000
aspect_ratio  enum    optional  "auto"   auto|1:1|4:3|3:4|16:9|9:16|3:2|2:3|21:9
n             number  optional  1        1..15; integer
size          enum    optional  "2K"     1K|2K|4K
```

`models get <model>` shows the model's catalog entry, and `models pricing <model>` shows its full price.

## Pass options

Common options have their own flags on `create`. Everything else goes through `-P` or `--body`.

| Option | Sets | Example |
| - | - | - |
| `--aspect-ratio` | `aspect_ratio` | `--aspect-ratio 16:9` |
| `--resolution` | `resolution` (image, video) | `--resolution 1080p` |
| `--duration` | `duration` in seconds (video) | `--duration 5` |
| `-n` | `n`, the number of images | `-n 4` |
| `--negative-prompt` | `negative_prompt` | `--negative-prompt "text, watermark"` |
| `-P field=value` | Any field; repeatable | `-P size=4K -P seed=42` |
| `--body` | A whole JSON body: inline, `@file`, or `-` for stdin | `--body @request.json` |

When the same field is set more than once, the dedicated flag wins over `-P`, and `-P` wins over `--body`.

`-P` values are read as JSON when they parse, so `n=2` is a number and `watermark=false` is a boolean. Dotted names build nested objects: `-P provider.options.minimax.emotion=happy`.

## Use an input image

Image-to-image, image-to-video, and image-to-3D models take `--image`, with a URL or a local file. Repeat it for models that take several images:

```sh
vibetoken image create -m bytedance/seedream-4.0-edit "make it watercolor" --image ./photo.jpg
```
