# Purrch

A desktop pet for macOS, Windows and Linux, made with [MyGo!!!!!!](https://github.com/egoist/mygo).
It types along with you, purrs when you pet it, and keeps an eye on your AI coding agent.
中文文档见 [docs/zh/](docs/zh/PLAN.md)。

<p align="center"><img src="docs/media/purrch-demo.gif" width="240" alt="Purrch reacting to typing, petting and an AI agent"></p>

[Watch the full demo](docs/media/purrch-promo.mp4) ·
[Download](https://github.com/Pleasurecruise/purrch/releases/latest)

- **Keys**: taps along as you type and gets fired up when you type fast. Enter, Space,
  Delete and Tab each get their own reaction.
- **Cursor**: pet its head and it purrs and kneads. It nuzzles a resting cursor, tilts
  its head at one nearby, chases one circling it, and pounces on a shaking one.
- **Hands on**: drag it by the scruff, shake it dizzy, throw it, or drop it over a screen
  edge to peek. Double-click or hold it for its extra forms.
- **AI agents**: thinking dots while Claude Code or Codex works, a bubble when it needs
  you, a jump when it's done.
- **Looks**: a layered pixel cat, 月薪猫, Clawd and Capoo, each with its own take on
  every act.

## Run

```sh
mise install
mise run dev       # run the app, rebuilding on changes
mise run build     # production build into app/build
```

## Install

Download from [Releases](https://github.com/Pleasurecruise/purrch/releases). Builds aren't
code signed:

- **macOS**: if it says the app is damaged, run
  `xattr -dr com.apple.quarantine /Applications/Purrch.app`. Or install with
  `curl -fsSL https://github.com/Pleasurecruise/purrch/releases/latest/download/install.sh | sh`.
- **Windows**: in the SmartScreen prompt, choose More info → Run anyway.

## Permissions

Purrch only sees that a key or button went down or up, never which letter, and never
what you say to an AI agent.

- **macOS**: allow Purrch in System Settings → Privacy & Security → Input Monitoring.
- **Linux on Wayland**: add yourself to the `input` group (`sudo usermod -aG input $USER`).
- **Windows**, **Linux on X11**: nothing to allow.

## Use

- Right-click the cat for everything else; settings holds the look, sound and agents.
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
