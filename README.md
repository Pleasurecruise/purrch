# Purrch

A desktop pet for macOS, Windows and Linux: a cat that taps along when you type, sleeps
when you leave it alone, and reacts to your AI coding agent. 中文文档见 [docs/zh/](docs/zh/PLAN.md)。

## Run

```sh
mise install
mise run dev       # run the app, rebuilding on changes
mise run build     # production build into app/build
```

## Install

Download from [Releases](https://github.com/Pleasurecruise/purrch/releases). Builds aren't
code signed:

- **macOS**: run `xattr -dr com.apple.quarantine /Applications/Purrch.app` once, or
  right-click the app and choose Open.
- **Windows**: in the SmartScreen prompt, choose More info → Run anyway.

## Permissions

Purrch only sees that a key or button went down or up, never which letter, and never
what you say to an AI agent.

- **macOS**: allow Purrch in System Settings → Privacy & Security → Input Monitoring.
- **Linux on Wayland**: add yourself to the `input` group (`sudo usermod -aG input $USER`).
- **Windows**, **Linux on X11**: nothing to allow.

## Use

- Type, scroll, pet its head, shake the cursor, drag it by the scruff, drop it over a
  screen edge.
- Double-click it or hold the button on it for its extra forms.
- Right-click it for everything else; settings holds the look, sound and agents.
- Four looks: a layered pixel cat, 月薪猫, Clawd and Capoo.
- AI agents: turn on Claude Code or Codex in settings or the right-click menu. Purrch adds
  a `curl` hook to the agent's config and removes it when you turn it off.

## Uninstall

1. Remove the agent hooks: `purrch hooks remove` (macOS:
   `/Applications/Purrch.app/Contents/MacOS/Purrch hooks remove`). The Windows
   uninstaller does it for you. Hooks left behind are harmless.
2. Delete the app, and its folder in `~/Library/Application Support`, `%AppData%` or
   `~/.config` to drop your settings.

## Develop

```sh
mise run check     # format check, lint, tidy, govulncheck, tests
mise run e2e       # drive the built app
mise run icon      # redraw the app icon
```

Start with [AGENTS.md](AGENTS.md) and [docs/PLAN.md](docs/PLAN.md).
