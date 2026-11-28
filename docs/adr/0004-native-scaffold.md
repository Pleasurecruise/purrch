# ADR-0004: MyGo's Native Scaffold, No Node

## Context

MyGo can be driven by a Node CLI with `mygo.config.ts`, or set up with
`mygo init -template native`, which needs only Go.

## Decision

The app follows the native template: `app/mygo.json` holds the configuration, and the CLI
is a Go tool of `app/go.mod` (`go tool mygo dev|build|generate`). Messages are MyGo i18n
catalogs in `app/locales`.

## Consequences

- No Node, npm or TypeScript in the repository; `mise.toml` pins Go and golangci-lint
  only.
- The release workflow adds signing settings to `mygo.json` on the runner, since JSON
  has no environment variables.
