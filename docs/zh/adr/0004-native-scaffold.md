# ADR-0004：MyGo 原生模板，不用 Node

## 背景

MyGo 可以用 Node CLI 加 `mygo.config.ts` 驱动，也可以用 `mygo init -template native` 搭建，后者只需要 Go。

## 决定

app 按原生模板组织：配置在 `app/mygo.json`，CLI 是 `app/go.mod` 里的 Go 工具（`go tool mygo dev|build|generate`）。文案是 `app/locales` 里的 MyGo i18n 目录。

## 后果

- 仓库里没有 Node、npm 或 TypeScript；`mise.toml` 只固定 Go 和 golangci-lint。
- 发布 workflow 在 runner 上往 `mygo.json` 加签名设置，因为 JSON 不支持环境变量。
