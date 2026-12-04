# Contributing

[中文](CONTRIBUTING.zh-CN.md)

## Layout

```
cmd/vibetoken/       entry point
internal/api/        HTTP client: auth, retries, idempotency keys, errors, polling
internal/cli/        cobra command tree and exit codes
internal/config/     config file, environment variables, system keychain
internal/output/     text and JSON output
install.sh           the curl | bash installer
install.ps1          the irm | iex installer for Windows
site/                vt-cli.lutaonan.com (Vite, Tailwind CSS, Cloudflare Workers)
```

## Build and test

```sh
make build   # ./bin/vibetoken
make test    # go vet + go test
```

Tests use a fake API server and an in-memory keychain; they never call the real API.

## Release

```sh
git tag v0.1.0 && git push origin v0.1.0
```

GitHub Actions runs the tests, builds linux, darwin, and windows for amd64 and arm64 with GoReleaser, and publishes a GitHub Release. Pushes to main and pull requests only run the tests and a snapshot build.

Release archives have no version in their name (`vibetoken_<os>_<arch>.tar.gz`) and `install.sh` and `install.ps1` rely on that, so change them together.

The `curl | bash` installer needs the repository to be public.

## Website

```sh
cd site
npm install
npm run dev       # Vite dev server
npm run preview   # build, then run the Worker locally (serves the installers too)
npm run deploy    # build and deploy to Cloudflare; needs CLOUDFLARE_API_TOKEN
```

The doc pages (`/docs/…` and `/zh/docs/…`) are rendered at build time from `docs/*.md`, `docs/zh-CN/*.md`, and the README's install section by `site/lib/docs.ts`; edit the Markdown, not the generated HTML. The Worker serves `/install.sh` and `/install.ps1` from the repository's scripts. Redeploy the site after changing any of these.
