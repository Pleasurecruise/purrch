# Plan

Purrch is a cat on your desktop. It taps when you type, pounces when you shake the
cursor, sleeps when you leave it alone, and reacts when your AI coding agent is thinking,
working or waiting for you.

| Document | Contents |
|---|---|
| [BEHAVIORS.md](BEHAVIORS.md) | Poses, interactions, timings |
| [PLUGINS.md](PLUGINS.md) | Plugin processes and protocol |
| [ARCHITECTURE.md](ARCHITECTURE.md) | Modules, boundaries, message types |
| [TECH-STACK.md](TECH-STACK.md) | Technology choices and why |
| [DESIGN.md](DESIGN.md) | Art, layers, motion rules |
| [TESTING.md](TESTING.md) | Test setup and what each test proves |
| [STYLEGUIDE.md](STYLEGUIDE.md) | Code style |

Chinese versions are in [zh/](zh/PLAN.md). English is the source.

## Rules

- Behaviour follows [BEHAVIORS.md](BEHAVIORS.md). Any difference from the baseline is
  listed in its Divergences section.
- New interactions go in its Extensions section. They don't change baseline values or
  take baseline triggers, and they use the same easing and timing style.
- Plugins follow [PLUGINS.md](PLUGINS.md): protocol version 1, manifest, capabilities,
  view model, signed catalog.
- The built-in art is for private use only ([DESIGN.md](DESIGN.md#character)). Code and
  sounds are ours.

## Goals

- Motion is computed each frame, not played from fixed clips.
- Interactions that feel alive, with room for more.
- Changeable looks: built-in styles, layered or sprite, and styles users make.
- Reacts to AI coding agents such as Claude Code and Codex.
- Runs on macOS, Windows and Linux, as far as each platform allows
  ([TECH-STACK.md](TECH-STACK.md#platforms)).
- Small download and low memory, so it can stay open all day.
- Private: no key contents, no conversation contents.

## Non-Goals

- Live2D. Every new motion would need Cubism Editor work
  ([TECH-STACK.md](TECH-STACK.md#cat-drawing-layered-svg-art)).
- Accounts, payment, cloud sync, analytics. Everything stays on the machine.
- Screen recording. It would need tens of MB of ffmpeg.

## What Ships

- Overlay window: transparent, on top, clicks pass through everywhere but the cat.
  Global keys and mouse through the pure Go `inputhook`. Tray.
- Every baseline interaction in [BEHAVIORS.md](BEHAVIORS.md), surfaces (falling, walking
  window tops, jumping between windows) and the extensions.
- Four looks: the layered pixel cat and the sprite characters 月薪猫, Clawd and Capoo.
  Every look plays every act ([DESIGN.md](DESIGN.md#cat-styles)). Users can add styles
  from a folder.
- AI agents: hooks for Claude Code and Codex, switched in settings or the context menu
  and removed without a trace ([ARCHITECTURE.md](ARCHITECTURE.md#hook-install-and-cleanup)).
- Speech bubbles, reminders, pomodoro.
- Plugins: host, Go SDK and signed catalog. Enabled plugins start with the app; the
  settings window has no plugin page.
- Settings window: style, open at login, sound, agents, permissions.
- Releases from CI: signed, notarised on macOS, self-updating.

macOS is checked by hand. Windows, X11 and Wayland build and pass their unit tests in CI.
What CI can't prove is on the [manual checklist](TESTING.md#manual-checklist).

## Decision Records

Big technical decisions go in `docs/adr/` as numbered ADRs: context, decision,
consequences. Docs describe the current state: when behaviour changes, rewrite the
section instead of appending notes.

## Settled Questions

- Layers: a style keeps one SVG per pose; each `<g id>` group becomes a layer at load
  time, and the art between groups becomes small SVGs, so gradients, masks and colour
  slots survive. Pick up moves the hanging body layer by layer
  ([ADR-0001](adr/0001-layered-svg.md)).
- The catalog lists only Purrch's own plugins. Any protocol v1 plugin runs, and
  `tools/plugincheck` checks it, but listing one means repackaging and re-signing it
  ([ADR-0003](adr/0003-plugin-catalog.md)).
