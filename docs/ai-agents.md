# AI agents and scripts

[中文](zh-CN/ai-agents.md)

imgplug is designed to be driven by programs. Because the commands, output, and exit codes are the same for every provider, an agent that learns them once can use any vendor you install. This page is the contract.

## Give your agent the CLI

Paste this into your agent's instructions, such as `AGENTS.md` or `CLAUDE.md`:

```markdown
## Generating media with imgplug

Use the `imgplug` CLI to generate images, video, and speech.

- Always pass `--json -q`. Results are JSON on stdout; errors are JSON on stderr.
- Models are `provider:model`. List them with `imgplug models list --kind <image|video|speech> --json`,
  and read the flags a model accepts with `imgplug models show <provider:model> --json`.
- Use only the flags in the model's `supports`. Common ones: `--aspect 16:9`, `--size 2K`,
  `--resolution 720p`, `--duration 5`, `--ref <url-or-file>` (repeatable), `--first-frame`.
- Preview a request with `--dry-run`; it sends nothing and costs nothing.
- Add `-o <dir>` to save results; the JSON then lists local paths in `outputs[].file`.
- For video, pass `--no-wait`, then run `imgplug task wait <task> --json -q -o <dir>`.
  Exit code 8 means the task is still running: run `task wait` again.
- Exit code 2 means a flag or value was wrong and nothing was sent: fix it from `models show`.
- Exit code 9 after submitting means the request may have reached the provider. Do not
  resubmit; tell the user, since a second submit may be charged.
- If a provider is missing (`provider ... is not installed`) or has no key (exit code 3), ask
  the user to run `imgplug provider add <name>` and `imgplug provider login <name>` themselves.
  Never ask them to paste an API key into the chat.
```

The full English docs are also available as one file at <https://vt-cli.lutaonan.com/llms.txt>.

## Output

| Stream | Without `--json` | With `--json` |
| - | - | - |
| stdout | Results as text | Results as one JSON value |
| stderr | Progress and errors | Progress and `{"error": {...}}` |

Add `-q` to silence progress.

A finished task, with `-o`:

```json
{
  "id": "272c496cf2cc",
  "provider": "vibetoken",
  "model": "bytedance/seedream-5.0-flash",
  "kind": "image",
  "api": "generations",
  "remote_id": "5d3d823c-bc4e-4fb6-a3e0-5c754a2cc071",
  "status": "succeeded",
  "outputs": [{ "url": "https://…/0.jpg", "file": "out/272c496cf2cc.jpg" }],
  "cost": { "amount": 0.084, "currency": "CNY" },
  "created": "2026-12-04T14:20:56Z",
  "updated": "2026-12-04T14:21:22Z"
}
```

The shape is the same for every provider. `status` is `running`, `succeeded`, or `failed`. `outputs[].file` appears when the file was saved, `cost` when the provider reports one, and `error` when the task failed.

An error:

```json
{"error": {"exit_code": 2, "message": "laozhang:MiniMax-H3: --resolution 1080p is not supported; use one of: 768p, 2k"}}
```

When the provider returned the error, `status` holds the HTTP status. A failed task includes the whole task as `task`.

## Exit codes

| Code | Meaning | What to do |
| - | - | - |
| 0 | Success | |
| 1 | Other error | Read the message |
| 2 | Invalid command, flag, or value; nothing was sent | Fix it; check `models show` |
| 3 | Missing or rejected API key | `imgplug provider login <name>` |
| 4 | Not found | Check the model or task |
| 5 | Rate limited, after imgplug's own retries | Wait, then rerun; the request was refused, not charged |
| 6 | Insufficient balance | Top up; retrying won't help |
| 7 | Generation failed | Change the prompt or options |
| 8 | Timed out waiting | The task is still running; run `task wait <task>` |
| 9 | Network error | Before submit: rerun. After submit: check before resubmitting |
| 130 | Interrupted | The task is still running; run `task wait <task>` |

## Retries and double charges

imgplug retries on its own where it is safe: every poll and catalog read, every rate-limited request, and submits to APIs that deduplicate them (the plugin declares `idempotency`; VibeToken and RouterBase do). `--max-retries` sets how many times.

For other APIs, a submit that dies on the network may still have started a task at the provider, and resubmitting would start, and bill, a second one. imgplug never retries those, and neither should your script without checking the provider first.

## Discover what is available

```sh
imgplug provider list --json                   # installed providers and where their keys come from
imgplug models list --json                     # every model
imgplug models show <provider:model> --json    # the flags one model accepts
imgplug <command> --help                       # one command, as text
```
