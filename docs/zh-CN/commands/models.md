# models

[English](../../commands/models.md)

列出已安装 provider 的模型，以及每个模型接受的参数。

## 快速上手

```sh
img-cli models list --kind video
img-cli models show vibetoken:bytedance/seedance-2-t2v
```

## 子命令

- [list](#models-list)：列出模型
- [show](#models-show)：显示模型接受的参数
- [refresh](#models-refresh)：清除缓存的模型列表

## models list

```sh
img-cli models list [--provider <name>] [--kind image|video|speech|music]
```

| 参数 | 含义 |
| - | - |
| `--provider` | 只列出这个 provider |
| `--kind` | 只列出这种类型：`image`、`video`、`speech` 或 `music` |

## models show

```sh
img-cli models show <provider:model>
```

打印模型的类型、使用的 API，以及它支持的每个参数和允许的取值。见[模型与参数](../models.md#模型接受哪些参数)。

## models refresh

```sh
img-cli models refresh [provider]
```

从厂商 API 读取的模型列表和参数会缓存一天。这条命令清除某一个 provider 或全部 provider 的缓存。
