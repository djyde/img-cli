---
title: "How to Use Nano Banana and GPT Image in Claude Code (with OpenRouter)"
description: "Connect Claude Code or any terminal-capable Claude workflow to Nano Banana, GPT Image, FLUX, and Seedream through one OpenRouter API key and img-cli—with pre-flight flag validation, local reference editing, and OS keychain auth."
date: "2026-12-05"
author: "Randy Lu"
tags: ["Claude Code", "OpenRouter", "Nano Banana", "GPT Image", "Guide"]
keywords:
  - Claude Code image generation
  - Nano Banana Claude Code
  - GPT Image Claude Code
  - OpenRouter image generation CLI
  - nanobanana OpenRouter
  - img-cli
  - CLAUDE.md image generation
---

Claude Code is great at writing code, refactoring components, and running terminal tools—but Claude does not generate PNG or JPEG files natively. When you are building a landing page that needs a hero image, mocking up a product shot, or editing reference photos inside a repository, you usually have to leave the terminal, open a separate web UI, and drag files back into your project.

If you already have an **OpenRouter** account, you do not need custom glue scripts or a sprawling set of MCP servers. With [img-cli](https://img-cli.dev/) installed locally and a short snippet in `CLAUDE.md`, Claude can call **Nano Banana** (`google/gemini-nano-banana-2.1`), **GPT Image** (`openai/gpt-image-2.6-flare` and `openai/gpt-5.4-image-2`), **Seedream**, and **FLUX** through one unified CLI and save outputs straight into your workspace.

## Why use img-cli + OpenRouter instead of raw curl or MCP servers?

Asking Claude to improvise `curl` calls against OpenRouter—or installing separate MCP servers per vendor—breaks down fast for three practical reasons:

1. **OpenRouter splits image models across two different APIs.** In the [OpenRouter provider definition](https://github.com/djyde/img-cli/blob/main/providers/openrouter.toml), Nano Banana and `openai/gpt-5.4-image-2` use `/v1/chat/completions` (with `modalities: ["image", "text"]`, returning base64 data URIs inside `choices[].message.images[].image_url.url`), while `openai/gpt-image-2.6-flare`, `openai/gpt-image-2`, Seedream, and FLUX use `/v1/images` (returning `data[].b64_json`). Expecting an agent to remember both schemas and decode images reliably wastes tokens and retries.
2. **Model flags vary—and bad flags cost money.** Some models accept `--size 2K`, others take `--aspect` and `-n` batch counts, and reference image caps range from 1 to 16. Without client-side validation, a wrong flag triggers a failed or wasted API call.
3. **Key safety and context bloat.** Pasting API docs into every prompt bloats context, and pasting keys into chat leaks secrets into conversation logs.

`img-cli` turns each vendor into a declarative TOML plugin while giving Claude one consistent interface:

- **One set of flags across every model:** Switching from Nano Banana to GPT Image only changes the `-m` argument.
- **Checked before sending:** Every model declares its allowed `aspect`, `size`, `n`, and `ref` limits. Invalid flags fail locally with exit code `2` before any request leaves your machine.
- **Keychain-backed authentication:** `img-cli provider login openrouter` stores your key in macOS Keychain, Windows Credential Manager, or Linux Secret Service—never inside `CLAUDE.md` or chat history.
- **Structured JSON output:** Passing `--json -q` gives Claude exact local file paths (`outputs[].file`) and cost metadata so it can immediately wire assets into code or inspect the result.

## Step 1: Install img-cli and add OpenRouter

### 1. Install the binary

On macOS or Linux:

```sh
curl -fsSL https://img-cli.dev/install.sh | bash
```

On Windows (PowerShell):

```powershell
irm https://img-cli.dev/install.ps1 | iex
```

Or install from source with Go:

```sh
go install github.com/djyde/img-cli/cmd/img-cli@latest
```

### 2. Add OpenRouter and save your API key

Install the official `openrouter` provider plugin and save your API key from [OpenRouter Keys](https://openrouter.ai/settings/keys):

```sh
img-cli provider add openrouter
img-cli provider login openrouter
```

Paste your key at the hidden prompt. For headless environments or CI, set `OPENROUTER_API_KEY` or `IMG_CLI_OPENROUTER_KEY` instead.

> You can also select a regional OpenRouter endpoint (`img-cli provider host openrouter us` or `eu`), or make OpenRouter your default (`img-cli provider default openrouter`) so you can omit the `openrouter:` prefix in `-m`.

### 3. List available OpenRouter image models

```sh
img-cli models list --provider openrouter --kind image
```

Here are the flagship image models ready out of the box behind your single OpenRouter key:

| Model ID | Best for | Supported flags |
| - | - | - |
| `openrouter:google/gemini-nano-banana-2.1` | General-purpose generation, text fidelity, multi-image reference composition | `--aspect`, `--size` (`1K`/`2K`/`4K`), up to 14 `--ref` |
| `openrouter:google/gemini-3-pro-image` | High-detail editorial & studio scenes | `--aspect`, `--size` (`1K`/`2K`/`4K`), up to 14 `--ref` |
| `openrouter:openai/gpt-5.4-image-2` | Prompt adherence and instruction-heavy edits via chat API | `--aspect`, up to 16 `--ref` |
| `openrouter:openai/gpt-image-2.6-flare` | Fast GPT Image generation, UI visuals, batch variations | `--aspect`, `-n` (`1..10`), up to 16 `--ref` |
| `openrouter:openai/gpt-image-2.6-sunburst` | Higher-detail GPT Image 2.6 generation | `--aspect`, `-n` (`1..10`), up to 16 `--ref` |
| `openrouter:bytedance-seed/seedream-5-5` | Stylized artwork, portraits, and seeded reproducibility | `--aspect`, `--size`, `--seed`, up to 10 `--ref` |
| `openrouter:black-forest-labs/flux-3-1-image` | FLUX 3.1 photorealistic generation up to 4K | `--aspect`, `--size` (up to `4K`), up to 10 `--ref` |

Inspect any model's exact allowed values at any time:

```sh
img-cli models show openrouter:google/gemini-nano-banana-2.1
```

## Step 2: Test Nano Banana and GPT Image in your terminal

Before wiring Claude in, run a quick sanity check in your terminal.

### Generate a 16:9 image with Nano Banana 2.1

```sh
img-cli image -m openrouter:google/gemini-nano-banana-2.1 \
  "a minimal ceramic teapot on an oak desk, morning window light, editorial photography" \
  --aspect 16:9 --size 2K -o out/
```

### Generate multiple variations with GPT Image 2.6 Flare

```sh
img-cli image -m openrouter:openai/gpt-image-2.6-flare \
  "isometric technical illustration of a mechanical keyboard, dark slate background, clean lines" \
  --aspect 16:9 -n 2 -o out/
```

Images are saved automatically as `<task>-1.<ext>`, `<task>-2.<ext>` inside `out/`.

### Edit or combine local reference images (`--ref`)

Pass `--ref` multiple times with either local file paths or public URLs:

```sh
img-cli image -m openrouter:google/gemini-nano-banana-2.1 \
  "put the sofa from image 2 against the empty wall in image 1, matching light and perspective" \
  --ref room.jpg --ref sofa.jpg -o out/
```

### Preview the payload with `--dry-run`

Check the exact request JSON without sending anything or spending credits:

```sh
img-cli image -m openrouter:openai/gpt-image-2.6-flare "a red apple" --aspect 16:9 --dry-run
```

## Step 3: Give img-cli to Claude via `CLAUDE.md`

Once `img-cli` and OpenRouter are authenticated locally, Claude Code can invoke `img-cli` from its Bash tool. Add this section to your project's `CLAUDE.md` (or `~/.claude/CLAUDE.md` globally) so Claude uses `--json`, validates flags first, and handles errors safely:

```markdown
## Generating media with img-cli

Use the `img-cli` CLI to generate images, video, speech, and music.

- Always pass `--json -q`. Results are JSON on stdout; errors are JSON on stderr.
- Models are `provider:model`. List them with `img-cli models list --kind <image|video|speech|music> --json`,
  and read the flags a model accepts with `img-cli models show <provider:model> --json`.
- For OpenRouter image generation, prefer:
  - `openrouter:google/gemini-nano-banana-2.1` (Nano Banana, supports `--aspect`, `--size`, `--ref`)
  - `openrouter:openai/gpt-image-2.6-flare` or `openrouter:openai/gpt-5.4-image-2` (GPT Image, supports `--aspect`, `--ref`)
- Use only the flags in the model's `supports`. Common ones: `--aspect 16:9`, `--size 2K`,
  `--ref <url-or-file>` (repeatable), `-n <count>`.
- Preview a request with `--dry-run`; it sends nothing and costs nothing.
- Add `-o <dir>` to save results; the JSON then lists local paths in `outputs[].file`.
- Exit code 2 means a flag or value was wrong and nothing was sent: fix it from `models show`.
- Exit code 3 means the provider is missing a key: ask the user to run `img-cli provider login <name>` themselves.
  Never ask them to paste an API key into the chat.
- Exit code 9 after submitting means the request may have reached the provider. Do not
  resubmit automatically; tell the user, since a second submit may be charged.
```

> See the full [AI agents guide](/docs/ai-agents/) (including asynchronous video generation) or point any agent at [`/llms.txt`](/llms.txt).

### Real-world prompts inside Claude Code

With `CLAUDE.md` in place, you can ask Claude in plain English:

1. **Generate and embed a hero visual in one pass:**
   > "Generate a 16:9 dark-mode hero illustration for our CLI landing page using Nano Banana on OpenRouter, save it to `public/images/`, and wire it into `HeroSection.tsx`."

   Claude inspects `models show openrouter:google/gemini-nano-banana-2.1 --json`, runs `img-cli image ... --json -q -o public/images/`, reads `outputs[0].file`, and updates your component.

2. **Compare Nano Banana vs. GPT Image without changing code:**
   > "Generate two more takes of that same prompt using `openrouter:openai/gpt-image-2.6-flare` and `openrouter:bytedance-seed/seedream-5-5` into `out/compare/` so I can pick one."

3. **Composite local product photos with `--ref`:**
   > "Take `assets/product.png` and `assets/desk.jpg` and use Nano Banana to place the product naturally on the bottom-left corner of the desk under warm lamp lighting. Save it to `assets/mockup.png`."

## Step 4: Guardrails that keep agent runs reliable

### Deterministic exit codes prevent double charges

`img-cli` uses consistent exit codes across every vendor (see [Output and exit codes](/docs/output/)):

- **Exit code `2` (invalid flag or value):** Caught locally before anything is sent. Claude can inspect `models show` and fix the command without wasting money.
- **Exit code `3` (missing or rejected API key):** Prompts you to run `img-cli provider login openrouter` yourself instead of asking for your secret in chat.
- **Exit code `9` (network error after submit):** Signals that the request may have reached OpenRouter, stopping Claude from blindly retrying and creating duplicate charges.

### Beyond OpenRouter

Your same OpenRouter key in `img-cli` also unlocks **Veo 3.1 / Seedance 2.0** video (`img-cli video`) and **ElevenLabs / Gemini TTS** speech (`img-cli speech`). And whenever you want to call Google, OpenAI, Replicate, fal, BFL, or Ideogram directly with your own vendor accounts, install any of the [official providers](/providers/)—your `CLAUDE.md` instructions stay identical.

## FAQ

### Does Claude Code support generating images natively?

No. Claude can read and analyze images you attach, but it does not output downloadable image files on its own. Giving Claude a local CLI tool like `img-cli` lets it generate images directly in your repository just like running `git` or `npm`.

### Can I access both Nano Banana and GPT Image through a single OpenRouter key?

Yes. OpenRouter hosts Google's `google/gemini-nano-banana-2.1` and `google/gemini-3-pro-image` alongside OpenAI's `openai/gpt-5.4-image-2`, `openai/gpt-image-2.6-flare`, and `openai/gpt-image-2`. `img-cli` handles both OpenRouter's chat-based and image-based endpoints under the same `img-cli image` command.

### Why use img-cli instead of an image generation MCP server?

MCP servers inject tool schemas into every turn of your context window and often lock you into a single vendor. `img-cli` is a single static binary with zero context overhead until Claude runs it, and one set of flags works across 24+ image, video, speech, and music providers.

### Are my API keys safe when Claude runs img-cli?

Yes. Keys live in your OS keychain or local environment variables—never in `CLAUDE.md` or prompts—and each provider plugin restricts which hostnames are allowed to receive your key.
