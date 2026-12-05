# 认证

[English](../authentication.md)

每个 provider 有自己的 API key，从对应厂商的控制台获取。img-cli 把它存在自己的配置文件中，并且只发送给这个 provider。

## 保存 key

先安装 provider，再登录：

```sh
img-cli provider add vibetoken
img-cli provider login vibetoken
```

在隐藏输入的提示符中粘贴 key。在脚本中，可以用管道传入：

```sh
echo "$KEY" | img-cli provider login vibetoken
```

key 会存进配置文件，即[使用 provider](providers.md#文件位置) 中列出的目录下的 `config.json`，只有你自己可读（权限 0600）。在桌面、服务器和容器中行为一致。`img-cli provider logout <name>` 会删除它。

v0.2.3 及更早的版本把 key 存在系统钥匙串里，img-cli 现在不再读取；请重新运行 `provider login`，把它存进配置文件。

## key 从哪里来

每次请求时，img-cli 按以下顺序查找 provider 的 key：

1. `IMG_CLI_<NAME>_KEY`，例如 `IMG_CLI_GRSAI_KEY`；`my-vendor` 则是 `IMG_CLI_MY_VENDOR_KEY`。
2. 插件在 `auth.env` 中指定的变量（如果有）。LaoZhang 读取 `LAOZHANG_API_KEY`。
3. 配置文件。

`img-cli provider list` 会显示每个 provider 的 key 来自哪里：

```text
NAME         TITLE         BASE URL                 KEY
grsai        Grsai         https://grsaiapi.com     file
laozhang     LaoZhang API  https://api.laozhang.ai  env
vibetoken *  VibeToken     https://vibetoken.cn     file
```

## 在 CI 中

不用登录，从 CI 的 secrets 设置环境变量即可：

```sh
export IMG_CLI_VIBETOKEN_KEY="$VIBETOKEN_API_KEY"
img-cli image -m vibetoken:bytedance/seedream-5.0-flash "a fox" -o out/
```

见[脚本与 CI](ci.md)。

## 配合 AI 助手使用

请在你自己的终端里亲自登录。不要把 API key 粘贴到和助手的对话里；首页上的安装提示词会让助手请你自己运行 `provider login`。

## 删除 key

```sh
img-cli provider logout vibetoken
```

`img-cli provider remove <name>` 也会删除 key，连同插件一起。

## 错误

缺少 key 或 key 被拒绝时，退出码为 3：

```text
error: no API key for vibetoken: run `img-cli provider login vibetoken` or set $IMG_CLI_VIBETOKEN_KEY
```
