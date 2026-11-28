# Architecture

How Purrch is meant to be structured. Written before the code. If code and this file
disagree, fix one of them in the same change.

## Repository Layout

A Go monorepo: several Go modules in one repository, tied together by `go.work`.

```
purrch/
├── go.work                     uses ./app ./sdk ./plugins/counter ./tools
├── mise.toml                   pinned Go and golangci-lint; dev, build, icon and the checks
├── .golangci.yml               lint and format rules for every module
├── .github/                    CI on three platforms, release, plugin release, Dependabot
├── app/                        module github.com/Pleasurecruise/purrch/app
│   ├── go.mod                  MyGo's CLI is a Go tool here: go tool mygo dev|build|generate
│   ├── mygo.json               MyGo app config (native template)
│   ├── main.go                 runs shell, or `purrch hooks remove`
│   ├── cmd/icon/               writes assets/icon.png
│   ├── e2e/                    end-to-end tests through MyGo's automation plugin (tag e2e)
│   ├── locales/                MyGo i18n catalog (en) and its generated Go
│   ├── internal/
│   │   ├── shell/              wiring: windows, context menu, tray, input, agents, plugins;
│   │   │                       PURRCH_DEBUG=1 logs gestures and state changes
│   │   ├── brain/              the goroutine that owns the behaviour machine and scheduler
│   │   ├── platform/           per-OS window settings, permission checks (build tags)
│   │   ├── inputhook/          global key and mouse edges: CGEventTap (purego), low-level
│   │   │                       hooks (x/sys/windows), RECORD (xgb, [ADR-0002](adr/0002-x11-record.md)),
│   │   │                       /dev/input (go-evdev); no cgo, no MyGo
│   │   ├── desktop/            rectangles of other windows: CGWindowList, EnumWindows + DWM,
│   │   │                       _NET_CLIENT_LIST_STACKING; no cgo, no MyGo
│   │   ├── input/              anonymous input frames, cursor samples
│   │   ├── agent/              hook server, session log watching, hook install and removal
│   │   ├── act/                the registry of interactions, by category
│   │   ├── behavior/           state machine, Tuning values, Snapshot with the current act
│   │   ├── ease/               timing curves
│   │   ├── routine/            reminders, the break stretch timer, the pomodoro
│   │   ├── world/              surfaces from displays and windows; gravity, walking, jumping
│   │   ├── style/              load cat styles (layered SVG or sprite sheet), check them
│   │   ├── sound/              the purr, meows, roar and chime, synthesized
│   │   ├── update/             checks for releases on start and every 6 h, installs, asks to restart
│   │   ├── store/              settings and saved state
│   │   ├── plugin/             plugin host: processes, signed catalog, install
│   │   └── view/
│   │       ├── pet/            the cat: layers, motion, drawing, pointer input
│   │       └── settings/       settings window, prompts, reminder list
│   └── assets/                 built-in files: styles/<name>/ (style.json with ten pose SVGs or a sprite sheet,
│                               embedded), extensions/ (extension art grafted into every
│                               style), icon.png, windows.nsh (installer hook); draws the
│                               tray and app icons
├── sdk/                        module github.com/Pleasurecruise/purrch/sdk
│   ├── go.mod
│   ├── protocol/               wire types, framing, limits, manifest, catalog, semver
│   └── plugin/                 Go plugin SDK: handshake, run loop, pushed output
├── plugins/                    example plugins, one module each
│   └── counter/                go.mod, plugin.json, main.go
├── tools/                      module for dev commands (go run ./tools/...)
│   ├── plugincheck/            runs any plugin binary or ZIP against the protocol
│   └── plugincatalog/          signing key, plugin ZIPs, the signed catalog
└── docs/                       these documents; adr/ holds the decision records
```

Why this split:

- `sdk` is a separate module because plugin authors import it. It gets its own version
  tags (`sdk/v0.1.0`) and must not pull in MyGo or the app.
- `sdk/protocol` is the single definition of the wire format. The host in
  `app/internal/plugin` imports it, so host and SDK can't drift apart.
- Each example plugin is its own module, like a third-party plugin would be. This proves
  the SDK works from outside the app.
- `inputhook` and `desktop` are packages, not modules: only the app uses them. depguard
  keeps them free of the rest of the app and of MyGo.
- `tools` holds Go dev tools through the `tool` directive in its `go.mod`, so they stay out
  of the app's `go.mod`.
- Everything the app doesn't export lives under `app/internal/`.
- `go.work` is committed. CI runs with it, so a change to `sdk` is tested against `app`
  in the same commit.

The app follows `mygo init -template native`: `mygo.json`, and the CLI as a Go tool, with
no Node ([ADR-0004](adr/0004-native-scaffold.md)).
## Overview

One Go process plus plugin processes. The same code runs on macOS, Windows and Linux;
only `platform/` and `inputhook` have per-OS files.

```
  platform/                  input                    agent
  ├ transparent window       ├ key edges              ├ local HTTP for hooks
  ├ window flags             ├ special keys           ├ session log watching
  └ (uses inputhook) ──────▶ └ cursor samples ──┐     └ AgentEvent
                                     │          │            │
                                     ▼          │            │
                                 behavior ◀─────┼────────────┘
                                 └ Snapshot     │
                                     │          │
                                     ▼          ▼
                             view/pet (MyGo native UI)
                             ├ picks the pose for the Snapshot
                             └ draws layers every frame from cursor samples

  store: settings, saved state            view/settings: settings window

  plugin ◀── InputActivity / InputEvents from input
     │  stdin/stdout frames ⇄ plugin processes
     └─▶ PluginView to view/pet and view/settings
```

## Modules

| Module | Does | Does not |
|---|---|---|
| `platform/` | Per-OS window options, input region, permissions | Make product decisions |
| `inputhook` | Global key and mouse button edges on each OS; drops key identity | Know anything about the cat |
| `input` | Turn raw events into anonymous `InputFrame`s and cursor samples | Decide what the cat does |
| `agent` | Receive hooks, watch session logs, turn them into `AgentEvent`s | Read or store conversation content |
| `plugin` | Run plugin processes using `sdk/protocol`, handle the signed catalog, install, update ([PLUGINS.md](PLUGINS.md)) | Give plugins anything outside the protocol |
| `act` | List every interaction once, by category; styles and the view refer to it | Decide or draw anything |
| `behavior` | State machine: transitions, priorities, rules. Holds `Tuning`. Emits `Snapshot` with the current act | Draw, or know about art |
| `ease` | Timing curves | |
| `desktop` | Rectangles of other visible windows on each OS | Read titles, app names or contents |
| `world` | Build surfaces from displays, Dock/taskbar and window rects; run falls, walks and jumps between surfaces | Draw, or decide when to wander |
| `style` | Load built-in and user styles, layered or sprite; reject ones that break the contract; build poses and sprite clips | Decide behaviour |
| `update` | Check, install and offer releases; one check at a time; a declined version is offered again only from the menu | Know about MyGo or dialogs |
| `store` | Read and write settings and saved state | |
| `routine` | Keep time for reminders, the break stretch timer and the pomodoro | Decide how the cat shows them |
| `sound` | Synthesize and play the purr, meows, roar and chime | Decide when |
| `view/pet` | Draw the snapshot's act: a pose and layer transforms for a layered style, a clip with whole-body motion and props for a sprite style. Steps `world` and reports the body (`Body`) to behavior | Decide what the cat does |
| `view/settings` | Settings window from MyGo native controls | |

## Boundary Rules

1. `behavior` decides, `view` draws. The view never decides the cat should sleep; it
   draws a sleeping cat. So the state machine can be tested without a window, and the
   view can be swapped (for the [fallback](TECH-STACK.md#fallback)) without touching it.
2. Per-frame values skip the state machine. Cursor samples go straight to the view,
   which eases them in `Draw` and asks for the next frame with `AnimationFrame`. The
   state machine only handles slow transitions.
3. Snapshots are read-only. User actions (drag, click, settings) go back to `behavior` and
   `store` as events.
4. Drawing is on the main thread. Input, agent and behaviour work run in their own
   goroutines and hand results over with `Window.Update`.

## Message Types

Plain Go types. Names may change once code exists.

| Type | From → to | Contains |
|---|---|---|
| `InputFrame` | `inputhook` → `input` → `behavior` | Key and mouse button edges and wheel turns, special key or button, whether a key repeats, time |
| `CursorSample` | `input` → `view/pet` | Cursor position relative to the cat, time |
| `AgentEvent` | `agent` → `behavior` | Agent id, session id, event name, state (`idle`, `thinking`, `working`, `notification`, `complete`, `error`) as in [BEHAVIORS.md](BEHAVIORS.md#ai-agent-states) |
| `InputActivity`, `InputEvents` | `input` → `plugin` | Anonymous counts and edges from [PLUGINS.md](PLUGINS.md#input-privacy) |
| `PluginView` | `plugin` → `view/pet`, `view/settings` | Nodes a plugin shows next to the cat or in settings |
| `Snapshot` | `behavior` → `view/pet` | The current act, behaviour state and its start times, typing heat |
| `Body` | `view/pet` → `behavior` | Walking and facing, airborne, rising, crouching |

## Desktop Geometry

`desktop` returns the rectangles of other visible, normal windows, in front-to-back order.
Nothing else: no titles, no app names, no window contents. On macOS window bounds don't
need Screen Recording permission (titles would, and we don't ask for them). On Wayland it
returns an "unsupported" error and `world` uses screen edges and the Dock/taskbar only.
It is polled at most 4 times a second, and only while the cat is on, or falling toward,
a window surface or wandering.

## Input Privacy Boundary

`inputhook` throws away key identity at the lowest level, inside the OS callback. It only reports:

- a key or mouse button went down or up, or the wheel turned;
- whether the key is `Space`, `Return`, `Delete`, `Tab`, left `Shift`, right `Shift`,
  left `Control` or `Escape`;
- whether the button is left or right.

The first seven keys and the two buttons are exactly what the plugin protocol exposes
([PLUGINS.md](PLUGINS.md#input-privacy)). `Escape` cancels a covering motion. Letters, symbols and typed text are never read, so nothing
later, plugins included, can see them.

Cursor positions are used for gaze and behaviour only. They are never logged or saved.

## AI Agent Integration

- `agent` listens on `127.0.0.1` only, on port 47821, or the first free one up to 47830;
  the hooks are rewritten with the port in use on start.
- It uses hooks plus session log watching of `~/.claude/projects/*.jsonl`
  and `~/.codex/sessions`, reading only message type, whether a tool was called, and
  `stop_reason`.
- The hook payload arrives on stdin and is sent as is. The server decodes it into a
  struct with only `session_id`, `hook_event_name`, `cwd` and the notification type;
  everything else (including prompt text) is dropped by the decoder and never logged or
  stored. Bodies over 64 KiB are refused.

## Hook Install And Cleanup

Hooks must not stay in `~/.claude/settings.json` after the app is gone. Rules:

Installing:

- Only when the user turns an agent on. Never on first launch.
- Claude Code's hooks are in `~/.claude/settings.json`, Codex's in `~/.codex/hooks.json`
  (the same shape). Each hook is one `curl` call to
  `http://127.0.0.1:<port>/purrch/v1/hook?agent=<agent>&v=<marker version>`, with
  `--max-time 1`, silent, and `|| true` at the end. If Purrch isn't running, the agent
  sees a fast, silent success: it never blocks, slows or errors.
- The URL path `/purrch/v1/hook` is the marker. It is how we find our entries later. We
  never match on anything else, and never touch entries without it.
- The config file is read, changed and written back atomically (write to a temp file,
  then rename). The original is copied to `<file>.purrch-backup` first. If the file can't
  be parsed, we stop and tell the user instead of overwriting it.
- What we installed is recorded in the store (agent, file, events, marker version).

Removing:

- Turning an agent off in settings removes its entries.
- "Remove all hooks" removes every entry with the marker, in every known config file,
  even ones the store doesn't know about.
- The app binary also accepts `purrch hooks remove` on the command line, so the README
  uninstall steps work even if the UI won't start.
- Removal deletes only our entries. If an event's list becomes empty, the empty list is
  removed too, leaving the file as it was before we touched it.

Keeping it clean:

- On each start, reconcile: remove duplicates, rewrite entries from older marker versions,
  re-add entries for agents that are on, remove entries for agents that are off.
- Uninstall: deleting the app can't run code. The README puts "remove hooks" as the first
  uninstall step. Where the platform's uninstaller can run a step (the Windows
  uninstaller MyGo builds), it runs `purrch hooks remove` for the current user
  (`app/assets/windows.nsh`).
- Left-over hooks after a plain delete are harmless (fast silent `curl`), and any later
  install of Purrch cleans them up on start.

## Saved Data

Everything stays on the machine, in MyGo's user data directory:

- the few settings in [DESIGN.md](DESIGN.md#settings-window);
- window position;
- installed hooks (agent, file, events, marker version), so they can be removed;
- the user's own styles, in `styles/`, and installed plugins, in `plugins/`; development
  builds also read plugin ZIPs from `plugins-dev/`.

No network requests except update checks (and the plugin catalog). No analytics.
