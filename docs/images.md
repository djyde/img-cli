# Images

[中文](zh-CN/images.md)

Generate images from a prompt, edit them with reference images, and save the results. The flags are the same for every provider.

## Generate from a prompt

```sh
img-cli image -m vibetoken:bytedance/seedream-5.0-flash "a red apple on a white table" --aspect 1:1 -o out/
```

Choose the shape and size:

```sh
img-cli image -m grsai:nano-banana-2.1 "a mountain lake at dawn" --aspect 16:9 --size 2K -o out/
```

`--aspect` takes `W:H`, such as `16:9`, or `auto`. `--size` takes a resolution tier or `WIDTHxHEIGHT`, depending on the model.

[Nano Banana 3](https://aistudio.google.com/docs/models/gemini-nano-banana-3) supports up to `8K` and 14 reference images on the paid Gemini API tier:

```sh
img-cli image -m google:gemini-nano-banana-3 "a panoramic view of the Alps at sunrise" --aspect 21:9 --size 8K -o out/
```

## Nano Banana 3 by provider

After upgrading img-cli, run `img-cli provider update` to update installed providers. RouterBase also needs `vibetoken`. For dynamic catalogs, run `img-cli models refresh routerbase` or `img-cli models refresh aihubmix`.

| Model | Max size | Transparent | SVG | Mask | Layers | Upscale |
| - | - | - | - | - | - | - |
| `google:gemini-nano-banana-3` | 8K | Yes | Yes | Yes | Yes | 1–14 images |
| `fal:google/nano-banana-3` | 8K | Yes | Yes | Up to 2K | Yes | 1–14 images |
| `runway:nano_banana_3` | 8K | Yes | 1K or 2K | One reference, 1K | Yes | One image |
| `laozhang:gemini-nano-banana-3` | 8K | Yes | Yes | No | Yes | One image |
| `grsai:nano-banana-3` | 4K | Via prompt | No | No | Via prompt | No |
| `replicate:google/nano-banana-3` | 8K | Yes | No | No | No | No |
| `openrouter:google/gemini-nano-banana-3` | 8K | Yes | No | No | No | No |
| `routerbase:google/gemini-nano-banana-3-t2i` | 8K | Yes | Yes | No | No | No |
| `routerbase:google/gemini-nano-banana-3-edit` | 8K | Yes | Yes | No | No | One image |
| `aihubmix:gemini-nano-banana-3` | 8K | No | No | No | No | No |

On RouterBase, use `-t2i` for text alone and `-edit` with references. On Grsai, img-cli adds the request to the prompt, so transparency and layer separation depend on how the model follows it.

## Transparent PNGs and layered SVGs

On Google, `--background transparent` requests a PNG with an alpha channel. Use `opaque` to force a solid background or `auto` (the default) to let the model decide.

```sh
img-cli image -m google:gemini-nano-banana-3 "a red panda sticker" --background transparent -o panda.png
img-cli image -m google:gemini-nano-banana-3 "a jazz poster with editable text 'BLUE NIGHT'" --format svg -o out/
```

`--format svg` requests a layered SVG with editable text and embedded images. To convert an existing graphic, pass a PNG, JPEG, or WebP file with `--ref`. Embedded images are limited to `2K` even at higher preview resolutions.

Use `-o out/` to keep both the SVG and its PNG preview, or `-o poster.svg` to save only the SVG. If the API returns only a preview, the command reports a generation failure.

## Split an image into layers

Pass one `--ref` and the total number of layers (3 to 6, including the background). Optionally describe which elements to separate:

```sh
img-cli image -m google:gemini-nano-banana-3 --ref poster.jpg --layers 4 -o layers/
img-cli image -m fal:google/nano-banana-3 --ref desk.jpg --layers 3 "Separate the mug and the plant" -o layers/
```

`--layers` requests separate raster files. Stack them in order, with the restored background at the bottom (it may be a JPEG) and the transparent foregrounds above it. Use `--format svg` instead for a single editable design.

Omit `-n`, `--mask`, `--format` and `--background`. On Runway, also omit `--size` and `--aspect`. Providers may charge per layer. If the count differs, img-cli keeps the available files in `-o`, reports the mismatch and exits without resubmitting.

## Edit with reference images

Pass one or more images with `--ref`, as a URL or a local file, and describe the change:

```sh
img-cli image -m grsai:nano-banana-2.1 "make it watercolor" --ref photo.jpg -o out/
img-cli image -m vibetoken:bytedance/seedream-5.0-flash-edit \
  "put the sofa from image 2 against the wall in image 1" --ref room.jpg --ref sofa.jpg -o out/
```

Some APIs accept only public URLs; for those models a local file is rejected with a message saying so.

## Edit a masked region

On Google, pass the original image as the first `--ref`. Use an opaque black-and-white PNG mask with the same dimensions as the displayed original: white marks what to change, black marks what to keep. Additional `--ref` images guide the edit.

```sh
img-cli image -m google:gemini-nano-banana-3 "replace the mug with a glass vase" --ref desk.jpg --mask mug.png -o out/
```

Use an opaque original between about 0.26 and 4.2 megapixels. The result keeps its dimensions. Omit `--aspect` and `--size`; masked edits cannot produce layered SVGs.

## Upscale without a prompt

```sh
img-cli upscale -m google:gemini-nano-banana-3 photo.jpg --size 4K -o out/
img-cli upscale -m google:gemini-nano-banana-3 a.png b.jpg -o out/
```

Google accepts 1 to 14 images and returns them in order. Choose `2K` (default), `4K`, or `8K`. These are target tiers, not fixed pixel dimensions. For a 1K original, upscale to 2K first, then pass that result to `upscale --size 8K`. Each request is billed separately.

## Several images

```sh
img-cli image -m vibetoken:bytedance/seedream-5.0-flash "a logo for a coffee shop" -n 4 -o logos/
```

The files are saved as `<task>-1.<ext>`, `<task>-2.<ext>`, and so on.

## Long prompts

Read the prompt from a file or another command with `-`:

```sh
cat prompt.txt | img-cli image -m vibetoken:bytedance/seedream-5.0-flash - -o out/
```

## Flags

| Flag | Format |
| - | - |
| `--aspect` | `W:H`, such as `16:9`, or `auto` |
| `--size` | `1K`, `2K`, `4K`, `8K`, or `WIDTHxHEIGHT` |
| `--background` | `auto`, `transparent`, or `opaque` |
| `--format` | Output format, such as `svg` |
| `--layers` | Split one reference into 3 to 6 layers |
| `-n`, `--n` | Number of images |
| `--ref` | Reference image, URL or file; repeat for more |
| `--mask` | PNG mask for the first `--ref`, URL or file |
| `--seed` | Integer |
| `--negative` | What to leave out |

Each model supports some of these; `img-cli models show <provider:model>` lists which. The full list of `image` flags is in the [command reference](commands/image.md).

## Tips

- Run with `--dry-run` first to see the request without paying for it.
- Gemini models return image data rather than a link; img-cli always saves those files, into `-o` or the current directory.
