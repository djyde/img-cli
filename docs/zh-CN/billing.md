# 费用与余额

[English](../billing.md)

所有金额的单位都是人民币。失败的生成不扣费。

## 生成之前

```sh
vibetoken models list --modality video     # 每个模型旁边显示单次价格
vibetoken models pricing <model>           # 某个模型的完整价格
```

想检查请求又不花钱，加 `--dry-run`：只输出请求内容，不发送。

## 生成之后

`create`、`get` 和 `wait` 会输出已完成任务的花费。之后再查，包括语音：

```sh
vibetoken generation <id>
```

## 余额

| 命令 | 显示 |
| - | - |
| `vibetoken billing balance` | 可用余额，以及为运行中任务冻结的金额 |
| `vibetoken billing transactions` | 充值和扣费记录 |
| `vibetoken auth status` | 当前 key 的已用金额和额度 |

`billing transactions` 支持这些选项：

| 选项 | 作用 |
| - | - |
| `--source` | `all`（默认）、`topup`、`usage` 或 `other` |
| `--page` | 页码（默认 `1`） |
| `--per-page` | 每页条数（默认 `20`） |

余额不足时以退出码 6 结束。在 <https://vibetoken.cn> 充值。
