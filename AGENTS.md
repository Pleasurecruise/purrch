# AGENTS

Entry point for agents and maintainers working in this repository.

## Project

Purrch is a desktop pet for macOS, Windows and Linux: a cat that reacts to typing, the
cursor, and AI coding agents such as Claude Code and Codex. It is a Go app on
[MyGo](https://github.com/egoist/mygo)'s native template (`app/mygo.json`, CLI as
`go tool mygo`), with MyGo's native UI and no WebView. Looks are layered SVG poses
animated in code, or sprite sheets. Global input comes from the pure Go package
`app/internal/inputhook`.

## Docs

- What ships and the rules: [docs/PLAN.md](docs/PLAN.md)
- Poses, interactions, timings: [docs/BEHAVIORS.md](docs/BEHAVIORS.md)
- Plugins: [docs/PLUGINS.md](docs/PLUGINS.md)
- Architecture: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
- Technology choices: [docs/TECH-STACK.md](docs/TECH-STACK.md)
- Art, layers, motion: [docs/DESIGN.md](docs/DESIGN.md)
- Testing: [docs/TESTING.md](docs/TESTING.md)
- Code style: [docs/STYLEGUIDE.md](docs/STYLEGUIDE.md)

English is the source; [docs/zh/](docs/zh/) is kept in step.

## Rules

- The baseline behaviour is fixed. Changing it means recording the divergence in
  [BEHAVIORS.md](docs/BEHAVIORS.md#divergences).
- New interactions go in [BEHAVIORS.md](docs/BEHAVIORS.md#extensions) and never change
  the baseline. Every look must perform every act.
- The plugin protocol is fixed at version 1. Changes to protocol, manifest, capabilities
  or limits are recorded in [PLUGINS.md](docs/PLUGINS.md#divergences).
- Built-in art in `app/assets/styles` is for private use only. Don't publish builds with
  it, and don't edit the SVGs by hand.
- Tools are pinned in `mise.toml`; don't install them globally. Run `mise run fmt`,
  `mise run lint`, `mise run test`.
- Monorepo (`go.work`): `app`, `sdk`, `plugins/*`, `tools`. `sdk`,
  `app/internal/inputhook` and `app/internal/desktop` don't import the rest of the app
  or MyGo.
- Motion follows [DESIGN.md](docs/DESIGN.md#motion-rules): no teleporting, same feel at
  any refresh rate, momentum and weight.
- Settings stay the list in [DESIGN.md](docs/DESIGN.md#settings-window). Behaviour values
  live in `Tuning`, not in settings.
- Behaviour is decided in `behavior`, drawing is done in `view`
  ([ARCHITECTURE.md](docs/ARCHITECTURE.md)).
- Never read key identities beyond the special keys in the architecture, and never read
  or store conversation content from AI agents.
- Hooks written into agent config files must be removable without a trace
  ([ARCHITECTURE.md](docs/ARCHITECTURE.md#hook-install-and-cleanup)).
- Keep SVG layer ids in sync with [DESIGN.md](docs/DESIGN.md); code depends on them.
- Commit only finished, reviewed work. Don't overwrite or revert unrelated local changes.

## Before Finishing a Change

1. Run the checks. A behaviour change needs a matching test change.
2. Update the doc that owns what changed: behaviour in BEHAVIORS, protocol in PLUGINS,
   modules and messages in ARCHITECTURE, scope in PLAN, dependencies in TECH-STACK, art
   and motion in DESIGN.
3. Make the same change in [docs/zh/](docs/zh/).
