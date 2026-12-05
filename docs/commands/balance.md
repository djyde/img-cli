# balance

[中文](../zh-CN/commands/balance.md)

Show the account balance at each provider.

## Quick start

```sh
img-cli balance
img-cli balance --provider vibetoken
```

## Usage

```sh
img-cli balance [--provider <name>]
```

| Flag | Meaning |
| - | - |
| `--provider` | Only this provider |

Lists every installed provider whose plugin declares a `[balance]` endpoint, in that provider's currency. Providers without one are skipped.
