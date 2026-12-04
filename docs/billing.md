# Costs and balance

[中文](zh-CN/billing.md)

All amounts are in CNY. Failed generations are not charged.

## Before you generate

```sh
vibetoken models list --modality video     # price per generation, next to each model
vibetoken models pricing <model>           # the full price of one model
```

To check a request without paying for it, add `--dry-run`. It prints the request instead of sending it.

## After you generate

`create`, `get`, and `wait` print the cost of a finished task. To look one up later, including speech:

```sh
vibetoken generation <id>
```

## Your balance

| Command | Shows |
| - | - |
| `vibetoken billing balance` | Available credits, and any amount held for running tasks |
| `vibetoken billing transactions` | Top-ups and charges |
| `vibetoken auth status` | This key's spending and limit |

`billing transactions` takes these options:

| Option | Effect |
| - | - |
| `--source` | `all` (default), `topup`, `usage`, or `other` |
| `--page` | Page number (default `1`) |
| `--per-page` | Results per page (default `20`) |

Insufficient balance fails with exit code 6. Top up at <https://vibetoken.cn>.
