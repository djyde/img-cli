# img-cli 文档

[English](../index.md)

img-cli 用一个命令行对接所有图像、视频、语音和音乐 API。每家厂商都是一个 provider 插件，所以无论用哪家，命令、参数和输出都不变。

## 快速上手

安装 CLI：

```sh
curl -fsSL https://img-cli.dev/install.sh | bash
```

添加 provider 并保存它的 API key：

```sh
img-cli provider add vibetoken
img-cli provider login vibetoken
```

生成：

```sh
img-cli image -m vibetoken:bytedance/seedream-5.0-flash "a red apple" --aspect 1:1 -o out/
```

Windows 和其他安装方式见[安装](installation.md)。完整的上手步骤见[快速上手](quickstart.md)。
