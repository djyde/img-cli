# Authentication

[中文](zh-CN/authentication.md)

Every command except `models` needs a VibeToken API key. Create one at <https://vibetoken.cn/api-key>; keys start with `sk-rb-`.

## Save your key

```sh
vibetoken auth login
```

Paste the key and press Enter. `vibetoken` checks it, then stores it in the system keychain: macOS Keychain, Windows Credential Manager, or Secret Service on Linux. On systems without a keychain, it is saved to a config file that only you can read.

If `VIBETOKEN_API_KEY` is already set, press Enter without typing to save that key.

| Option | Effect |
| - | - |
| `--storage` | `auto` (default: keychain, else file), `keyring`, or `file` |
| `--no-verify` | Save the key without checking it |

The key can also come from stdin, for example `pbpaste | vibetoken auth login`.

## Use a key without saving it

In CI, containers, and agent sandboxes, set an environment variable instead:

```sh
export VIBETOKEN_API_KEY=sk-rb-...
```

`vibetoken` uses the first key it finds, in this order:

1. `--api-key` flag
2. `VIBETOKEN_API_KEY` environment variable
3. System keychain
4. Config file

## Check or remove the key

| Command | Does |
| - | - |
| `vibetoken auth status` | Show which key is in use, where it came from, and its spending and limit |
| `vibetoken auth logout` | Remove the saved key from the keychain and config file |

`auth status` exits with code 3 when no key is configured, so scripts can check for one before doing any work.
