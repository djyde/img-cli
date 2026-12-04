# 参与开发

[English](CONTRIBUTING.md)

## 结构

```
cmd/vibetoken/       入口
internal/api/        HTTP 客户端：认证、重试、幂等键、错误解析、异步任务轮询
internal/cli/        cobra 命令树和退出码
internal/config/     配置文件、环境变量、系统钥匙串
internal/output/     文本 / JSON 输出
install.sh           curl | bash 安装脚本
install.ps1          Windows 的 irm | iex 安装脚本
site/                vt-cli.lutaonan.com（Vite、Tailwind CSS、Cloudflare Workers）
```

## 构建与测试

```sh
make build   # ./bin/vibetoken
make test    # go vet + go test
```

测试使用模拟的 API 服务和内存钥匙串，不访问真实 API。

## 发布

```sh
git tag v0.1.0 && git push origin v0.1.0
```

GitHub Actions 会跑测试，再用 GoReleaser 编译 linux、darwin、windows × amd64、arm64，发布到 GitHub Release。推送到 main 和 PR 只跑测试和快照构建。

Release 的包名不带版本号（`vibetoken_<os>_<arch>.tar.gz`），`install.sh` 和 `install.ps1` 依赖这个规则，改动时要一起改。

`curl | bash` 安装要求仓库是公开的。

## 网站

```sh
cd site
npm install
npm run dev       # Vite 开发服务器
npm run preview   # 构建后在本地运行 Worker（包括安装脚本）
npm run deploy    # 构建并部署到 Cloudflare，需要 CLOUDFLARE_API_TOKEN
```

文档页面（`/docs/…` 和 `/zh/docs/…`）由 `site/lib/docs.ts` 在构建时从 `docs/*.md`、`docs/zh-CN/*.md` 和 README 的安装部分生成，请修改 Markdown，不要改生成的 HTML。`https://vt-cli.lutaonan.com/install.sh` 和 `install.ps1` 由 Worker 直接提供仓库里的脚本。修改这些文件后需要重新部署网站。
