# provider

[English](../../commands/provider.md)

安装 provider 插件，保存它们的 API key，并在它们之间选择。

## 快速上手

```sh
img-cli provider add vibetoken
img-cli provider login vibetoken
img-cli provider list
```

## 子命令

- [add](#provider-add)：安装 provider
- [update](#provider-update)：重新拉取已安装的 provider
- [list](#provider-list)：列出已安装的 provider
- [login](#provider-login)：保存 provider 的 API key
- [logout](#provider-logout)：删除 provider 已保存的 key
- [default](#provider-default)：设置 `-m` 只写模型时使用的 provider
- [host](#provider-host)：查看或选择区域 host
- [remove](#provider-remove)：卸载 provider

## provider add

```sh
img-cli provider add <name|owner/repo|file|url> [--yes]
```

| 参数 | 安装的内容 |
| - | - |
| `vibetoken` | 官方 provider：`vibetoken`、`routerbase`、`grsai` 或 `laozhang`。 |
| `owner/repo` | 该 GitHub 仓库默认分支上的 `img-cli.toml`。 |
| `owner/repo/path/acme.toml@v1.2.0` | 仓库里的其他文件，可指定 tag、分支或 commit。 |
| `./acme.toml` | 本地文件。 |
| `https://example.com/acme.toml` | URL 上的文件。 |

从 GitHub 或 URL 安装前，`add` 会显示文件的标题、描述、作者，以及你的 API key 会被发送到的所有 host，然后询问是否继续。在脚本里传 `--yes` 跳过询问；没有终端时，不传 `--yes` 会直接拒绝。img-cli 只会把 key 发给这些 host，即使模板拼出了指向别处的 URL 也一样。

从 GitHub 下载的文件会固定在下载时的 commit。`add` 会记录每个文件的来源，所以 [`provider update`](#provider-update) 可以重新拉取。

添加一个 `name` 已经安装过的文件会替换旧文件。继承另一个 provider 的 provider，还需要安装它的父 provider。

```sh
img-cli provider add someone/img-cli-acme
img-cli provider add ./my-provider.toml --yes
```

## provider update

```sh
img-cli provider update [name...] [--yes]
```

从每个已安装 provider 的来源重新拉取：本版本内置的官方文件、GitHub 仓库的 tag 或默认分支、URL，或本地文件。不写名字时更新全部。如果新文件会把 key 发往不同的 host，`update` 会列出它们并再次询问；`--yes` 表示接受。

```sh
img-cli provider update
img-cli provider update acme
```

## provider list

```sh
img-cli provider list
```

显示每个已安装的 provider、它的 base URL，以及它的 key 来自哪里（`env`、`keyring`、`file` 或 `none`）。`*` 标记默认 provider。

## provider login

```sh
img-cli provider login <name> [--file]
```

从隐藏输入的提示符读取 key（通过管道传入时从 stdin 读取），并保存到系统钥匙串。`--file` 改为保存到配置文件。见[认证](../authentication.md)。

## provider logout

```sh
img-cli provider logout <name>
```

从钥匙串和配置文件中删除已保存的 key。

## provider default

```sh
img-cli provider default <name>
```

设置之后，`-m` 指定这个 provider 的模型时可以省略 `provider:` 前缀。你添加的第一个 provider 会成为默认 provider。

## provider host

```sh
img-cli provider host <name>            # list hosts; * marks the current one
img-cli provider host <name> <host>     # pick one
img-cli provider host <name> default    # go back
```

用于在插件的 `[hosts]` 中列出了区域接入地址的厂商。把 host 名换成 `https://` URL 可以设置你自己的接入地址，适用于每个账号有单独地址的厂商：

```sh
img-cli provider host azure https://my-resource.openai.azure.com/openai
```

## provider remove

```sh
img-cli provider remove <name>
```

删除插件文件、它已保存的 key 和缓存的模型列表。task 记录会保留。
