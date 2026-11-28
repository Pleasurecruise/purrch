# Tech Stack

What we use, what we rejected, and what we do if a choice fails. Checked on 2026-11-27.
When something changes, rewrite this file; do not append.

## Summary

| Part | Choice |
|---|---|
| App | [MyGo](https://github.com/egoist/mygo), Go |
| Cat and settings window | MyGo native UI. No WebView |
| Cat drawing | Layered SVG art, moved with `Painter` transforms every frame |
| Global keys and mouse | `inputhook`, a pure Go package: `purego`, `x/sys/windows`, `xgb`, `go-evdev` |
| AI agent state | Local HTTP server for hooks, plus session log watching |
| Plugins | Separate processes using plugin protocol v1 |
| Lint, format, dev tools | `golangci-lint` v2 (lint + gofumpt/goimports), Go `tool` directive, pinned with `mise` |
| Platforms | macOS 12+, Windows 10/11, Linux (X11 and Wayland); x64 and ARM64 |

Everything is Go. There is no JavaScript, TypeScript or Rust code: the app follows MyGo's
native template, with its config in `app/mygo.json` and the MyGo CLI as a Go tool
([ADR-0004](adr/0004-native-scaffold.md)). TypeScript only comes in if we fall back to a
web frontend (see [Fallback](#fallback)).

Behaviour follows [BEHAVIORS.md](BEHAVIORS.md) and plugins follow
[PLUGINS.md](PLUGINS.md). See [PLAN.md](PLAN.md#rules).

## Platforms

All three from the first release. MyGo builds and packages for each, and its docs use a
desktop pet as the example for click-through windows on all three.

| | macOS | Windows | Linux X11 | Linux Wayland |
|---|---|---|---|---|
| Transparent, on top, no taskbar entry | Yes | Yes | Yes | Only with layer shell (KDE Plasma, Sway, Hyprland, COSMIC) and `libgtk-layer-shell`. Not on GNOME |
| Over full-screen apps | Yes (accessory app + all workspaces) | Topmost window; not over exclusive full-screen games | Yes | With layer shell, yes |
| Click-through outside the cat | Yes | Yes (MyGo polls every 15.6 ms internally) | Yes (SHAPE extension) | Yes (input region) |
| Global keys and mouse buttons | `CGEventTap` via `purego`, needs Input Monitoring | Low-level hooks, no permission | XRecord via `xgb` | evdev via `go-evdev`, user must be in the `input` group |
| Other windows' edges (for walking) | `CGWindowListCopyWindowInfo`, bounds need no permission | `EnumWindows` + DWM bounds | `_NET_CLIENT_LIST` via `xgb` | Not available; screen edges and Dock/taskbar only |
| Cursor position for gaze | Yes | Yes | Yes | No global position. Gaze only follows while the cursor is over the cat |

Linux uses the same values, minus what the table says is missing.

## Approaches Compared

Three ways desktop pets are built:

| | SVG layers | Live2D | Sprite sheet |
|---|---|---|---|
| Built with | Electron | Rust: GPUI for settings, NSPanel + Metal for the cat | Part of a host app |
| How the cat moves | Code moves and bends SVG layers | Live2D model parameters | Sprite sheet, 8 × 11 cells, 73 frames |
| Gaze | Four layers, smooth | Model parameters, smooth | 16 fixed directions |
| New motion needs | Code | Cubism Editor modelling | New sprite sheet |
| Size | 274 MB installed (Electron 220 MB, ffmpeg 43 MB) | 10.9 MB DMG | — |

We want the motion of SVG layers without Electron's size, and process-isolated plugins
without Live2D. So: code-driven motion on layered SVG art, drawn natively.

## App: MyGo

### Why

A desktop pet needs odd window behaviour. MyGo has all of it (`docs-zh/windows.md`,
`docs-zh/native.md`, `docs-zh/app.md`):

| Need | MyGo API |
|---|---|
| Transparent, no frame, no shadow | `Transparent`, `Frameless`, `DisableShadow` |
| Always on top | `AlwaysOnTop` |
| Click the cat, click through elsewhere | `HitTest` on the cat; `SetInputRegion`, `IgnoreMouseEvents` on the window |
| Show over full-screen apps | `SetVisibleOnAllWorkspaces` + `ActivationPolicyAccessory` |
| No Dock icon | `ActivationPolicyAccessory` |
| Cursor position anywhere | `mygo.Screen.CursorScreenPoint()` |
| Ask for permissions | `permissionflow` plugin (Accessibility, Screen Recording, Input Monitoring) |
| Tray, shortcuts, updates, packaging, signing | Built in |

Also:

- Small: MyGo draws the UI itself, no browser engine.
- Pure Go, no cgo. One language from logic to drawing.
- `HitTest` gives the click region directly. Electron needs
  `setIgnoreMouseEvents(true, { forward: true })` plus polling; Tauri needs click-through
  toggled as the cursor moves.

### Risks

- Young: created 2026-09-26, v0.10.0 on 2026-11-17, about 180 open issues, APIs change.
- We found no public overlay app built on MyGo native UI.

### Fallback

If MyGo native UI stops being enough:

1. MyGo with a web frontend in the system WebView, written in TypeScript (Solid 2 +
   Vite). Host, state machine and `inputhook` stay; only drawing is rewritten.
2. Tauri 2 with the same frontend. Tauri can run a transparent, always-on-top,
   click-through pet. Input would move to Rust (`rdev`).

### Rejected

- Electron: 220 MB of a 274 MB install. Too big for something open all day.
- GPUI: made for editor-like apps; a pet would use it for settings only and draw the
  cat in a separate NSPanel + Metal window.
- Swift / AppKit: most control, but macOS only.
- A Swift native module for input: macOS only.
- A Rust native module (`rdev`): works, but adds a second language, cargo, and MyGo's
  native modules, which are marked experimental. Pure Go does the same job.

## UI: MyGo Native UI

### Why not a web frontend

The first plan was Solid 2 + Vercel Labs UI SDK in the WebView. Native UI is simpler:

- One language. No Vite, no npm, no generated TypeScript bindings, no Go ↔ page bridge.
- Fewer unstable parts. The web plan needed `vite-plugin-solid` 3.x (prerelease) and
  `@ui-sdk/solid` (beta) on top of a young host.
- The drawing API covers the cat (below), and native controls cover settings.

We lose the web's animation and SVG tools and its component libraries. Layered gaze,
springs and shake detection are plain maths and carry over.

### Drawing features we use

From `docs-zh/ui/drawing.md`, `docs-zh/ui/image.md`, `docs-zh/ui/motion.md`:

| Need | MyGo |
|---|---|
| Shapes from art | `ui.ParsePath` reads SVG path data; `ui.ParseSVG` draws paths, groups, `use`, transforms, gradients, opacity, clip paths, masks |
| Move and rotate layers | `Painter.Transform` with `ui.Translation`, `ui.Scaling`, `ui.Rotation`, joined with `Then` |
| Bend shapes | Build or edit a `ui.Path` each frame and `FillPath` it |
| Per-frame motion | Read `p.Now()` in `Draw`, call `p.AnimationFrame()` while moving |
| Springs and easing | Springs (stiffness, damping, mass), easing curves, keyframes, timelines |
| Click only on the cat | `HitTest`, `Path.Contains` |
| Reduce Motion | `c.Preferences().ReduceMotion` |

MyGo does not draw SVG text, embedded images, patterns, markers or filters. The art must
not use them ([DESIGN.md](DESIGN.md#pose-files)).

## Cat Drawing: Layered SVG Art

### Why not Live2D

- Every new motion needs Cubism Editor work. Too much for one person.
- It needs Cubism Core FFI and its own GPU path, outside any WebView.

### Why not a sprite sheet

- Gaze becomes steps; sprite sheets have 16.
- Every new motion needs new art.
- Fine for generated art, bad for motion with tunable numbers.

Sprite sheets are still a second kind of style, for characters drawn as whole frames
([DESIGN.md](DESIGN.md#sprite-styles)). Each frame is drawn as one layer, so the whole-cat
motion works on it. Sheets are decoded with `golang.org/x/image/webp`.

### How

- The cat is pixel art in SVG, split into named layers ([DESIGN.md](DESIGN.md#character)).
- Each frame, layers are drawn in order, each with its own transform; the outline is a
  grown copy drawn under the whole cat first, since MyGo has no SVG filters.
- Gaze: each layer follows the cursor with its own offset and speed.

## Global Input: Pure Go Package

MyGo has `GlobalShortcut`, which registers fixed key combos, but no listener for every key
and mouse button. So we write one: `app/internal/inputhook`, a pure Go package.

| OS | How | Library |
|---|---|---|
| macOS | `CGEventTapCreate` listen-only tap on its own locked OS thread with a `CFRunLoop` | [`purego`](https://github.com/ebitengine/purego) (Apache-2.0), already a MyGo dependency |
| Windows | `SetWindowsHookEx` `WH_KEYBOARD_LL` and `WH_MOUSE_LL`, message loop on a locked thread, `syscall.NewCallback` | `golang.org/x/sys/windows` (BSD-3) |
| Linux X11 | RECORD extension, key and button events only | [`jezek/xgb`](https://github.com/jezek/xgb) (BSD-3) |
| Linux Wayland | Read `/dev/input/event*` keyboards and mice | [`holoplot/go-evdev`](https://github.com/holoplot/go-evdev) (MIT) |

- Pure Go, no cgo, like MyGo. Cross-compiles from any machine.
- The OS callback maps the event to an anonymous edge right away and drops the key
  code. Nothing with key identity leaves the callback
  ([ARCHITECTURE.md](ARCHITECTURE.md#input-privacy-boundary)).
- Callbacks return immediately (the event is pushed into a buffered channel). A slow
  callback would make the OS disable the tap (macOS) or the hook (Windows). The module
  re-enables the macOS tap when it gets `kCGEventTapDisabledByTimeout`.
- macOS: the user grants Input Monitoring; `permissionflow` walks them through it.
  Windows and X11 need nothing. Wayland: the user must be in the `input` group; settings
  explains how.
- Cost: we own a few hundred lines per OS. They are small, isolated in one module, and
  tested on their own.
- Rejected: libuiohook (`uiohook-napi` for Node) needs cgo and is
  LGPL-3.0. `rdev` needs Rust.

## AI Agent State

See [ARCHITECTURE.md](ARCHITECTURE.md#ai-agent-integration). Deleting an app must not
leave its hooks in `~/.claude/settings.json`, so settings has "remove all hooks" and the
README has uninstall steps.

## Plugins: Protocol Version 1

- Separate processes, length-prefixed JSON over stdin and stdout, declared capabilities,
  a fixed view model, a Minisign-signed catalog. Dynamic libraries have no stable ABI and
  a crash takes down the host; WebAssembly adds a second runtime too early. The same holds for Go
  `plugin` or cgo.
- Plugins written for protocol version 1 run in Purrch.
- MyGo also has "plugins" such as `permissionflow`. Those are Go packages built into the
  app and have nothing to do with Purrch plugins.

## Toolchain

`mise.toml` at the repo root pins everything:

| Tool | Why |
|---|---|
| Go (current stable, exact version in `mise.toml`) | Builds all modules; `go.work`; `tool` directive (needs 1.24+) |
| golangci-lint v2.15 | Lint and format, one binary, same version everywhere |

Go dev tools that are Go packages (`govulncheck`) are declared with
`go get -tool` in `tools/go.mod` and run with `go tool <name>`. golangci-lint is a pinned
binary from mise rather than a `go tool` dependency, so its own dependencies don't mix
into `tools/go.mod`.

The MyGo CLI is a `tool` of `app/go.mod`, pinned with MyGo itself: `go tool mygo dev`,
`go tool mygo build`, and `go tool mygo generate` for the i18n accessors.

Libraries beyond MyGo and the standard library, each for one job:

| Library | For |
|---|---|
| `ebitengine/purego` | CGEventTap and CGWindowList on macOS, without cgo |
| `golang.org/x/sys/windows` | Low-level hooks and EnumWindows on Windows |
| `jezek/xgb` | X11 RECORD and window geometry |
| `holoplot/go-evdev` | `/dev/input` under Wayland |
| `aead.dev/minisign` | Verifying (and, in tools, signing) the plugin catalog |
| `go-json-experiment/json` | Plugin protocol JSON in `sdk`. Same API as `encoding/json/v2`; switch the import once that no longer needs `GOEXPERIMENT=jsonv2` |

Sounds are synthesized at start-up and played with MyGo's `audio` package, so no
recording ships. Messages are a MyGo i18n catalog, English only.

mise tasks (same commands locally and in CI):

| Task | Runs |
|---|---|
| `mise run dev` | `go tool mygo dev` in `app`: runs the app, rebuilding on changes |
| `mise run build` | `go tool mygo build` in `app`: the production app in `app/build` |
| `mise run icon` | Redraws the app icon |
| `mise run fmt` | `golangci-lint fmt` in every module (gofumpt + goimports with the repo prefix) |
| `mise run fmt:check` | Fails if `fmt` would change anything |
| `mise run lint` | `golangci-lint run` in every module |
| `mise run tidy` | `go mod tidy -diff` in every module |
| `mise run vuln` | `go tool govulncheck ./...` in every module |
| `mise run test` | Every Go test, then the race detector on `app` and `sdk` |
| `mise run check` | `fmt:check`, `lint`, `tidy`, `vuln`, `test`: what CI runs |
| `mise run fuzz` | 30 s of fuzzing on the plugin frame reader |
| `mise run e2e` | The end-to-end tests of the built app |

`.golangci.yml` (v2 format), shared by all modules:

- Formatters: `gofumpt`, `goimports` (local prefix `github.com/Pleasurecruise/purrch`).
- Linters: the standard set (`govet`, `staticcheck`, `errcheck`, `ineffassign`,
  `unused`) plus `revive`, `gocritic`, `errorlint`, `bodyclose`, `noctx`, `misspell`,
  `gosec`.
- `depguard` enforces the package boundaries: `sdk`, `inputhook` and `desktop` can't import
  the rest of the app or MyGo; `behavior` can't import `view`.
- `forbidigo` blocks `time.Now` in `behavior` and `view` (use the injected clock) and
  `fmt.Print*` outside `tools`.

Dependency updates: Dependabot for each `go.mod` and GitHub Actions,
grouped weekly. `go mod tidy -diff` in CI catches untidy modules.

Release builds run in CI, started by hand ([release.yml](../.github/workflows/release.yml)): macOS on a
macOS runner, signed with Developer ID and notarised; Windows and Linux on Ubuntu, the
Windows installer signed with `osslsigncode`; update archives signed with the key from
`mygo keygen`. Plugins are released by [plugins.yml](../.github/workflows/plugins.yml).
Tests: [TESTING.md](TESTING.md).
