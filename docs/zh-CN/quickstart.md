# 快速上手

[English](../quickstart.md)

从安装好到生成第一张图，大约一分钟。你需要先[安装](../../README.zh-CN.md#安装) `vibetoken`，并有一个 VibeToken 账号。

## 1. 登录

在 <https://vibetoken.cn/api-key> 创建 API key，然后保存：

```sh
vibetoken auth login
```

按提示粘贴 key。它会存进系统钥匙串，只需要做一次。CI 等其他方式见[认证](authentication.md)。

## 2. 选一个模型

```console
$ vibetoken models list --modality image
ID                                 MODALITY  PROVIDER   PRICE (CNY)
bytedance/seedream-4.0             image     ByteDance  0.2000 / generation
bytedance/seedream-5.0-flash       image     ByteDance  0.1200 / generation
…
```

`ID` 那一列就是传给 `-m` 的值。

## 3. 生成

```console
$ vibetoken image create -m bytedance/seedream-5.0-flash "a red apple on a white table" --dir ./out
  success 9s
saved out/88f86396-34fa-4641-9b25-3905f452ec1a-0.jpg
id:      88f86396-34fa-4641-9b25-3905f452ec1a
status:  success
model:   bytedance/seedream-5.0-flash
cost:    0.084
https://vibetoken-media.oss-cn-beijing.aliyuncs.com/…/0.jpg  -> out/88f86396-…-0.jpg
```

这条命令会提交任务、等它完成，再把结果下载到 `./out`。

## 下一步

- [模型与参数](models.md)：设置尺寸、比例、时长，以及模型支持的任何参数。
- [生成](generating.md)：视频、3D、语音，以及要跑几分钟的任务。
- [AI agent 与脚本](ai-agents.md)：JSON 输出、退出码和安全重试。
