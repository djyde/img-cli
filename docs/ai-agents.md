# AI agents

[中文](zh-CN/ai-agents.md)

Claude Code, Codex, Cursor, and other assistants that can run commands use img-cli well, because its commands, output, and exit codes are the same for every provider. An agent that learns them once can use any provider you install.

## Give your agent the CLI

You don't need a long prompt block—`img-cli --help`, `img-cli <command> --help`, and `img-cli models show` already document every command, flag, JSON output, and exit code. Paste these two lines into `AGENTS.md` or `CLAUDE.md` (or just mention `img-cli` in chat):

```markdown
## Generating media with img-cli

Use `img-cli` to generate images, video, speech, and music.
Run `img-cli --help` and `img-cli models show <provider:model> --json` first,
pass `--json -q`, never resubmit on exit code 9, and never ask for API keys in chat.
```

The full English docs are also available as one file at <https://img-cli.dev/llms.txt>.

## Discover what is available

```sh
img-cli provider list --json                   # installed providers and where their keys come from
img-cli models list --json                     # every model
img-cli models show <provider:model> --json    # the flags one model accepts
img-cli <command> --help                       # one command, as text
```

## Output and errors

The JSON shapes and exit codes the instructions above refer to are in [Output and exit codes](output.md).
