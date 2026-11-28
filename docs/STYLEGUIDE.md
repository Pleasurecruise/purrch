# Style Guide

This guide defines the local style for Purrch. Prefer clear domain names, explicit
boundaries, and ordinary Go over decorative abstraction. When in doubt, follow nearby
code and keep changes small.

## Scope

- These rules apply to all Go code and to every module in the repo.
- Artwork rules are in [DESIGN.md](DESIGN.md).

## Tools

- Formatting is whatever `mise run fmt` produces (gofumpt + goimports). Don't hand-format.
- `mise run lint` must pass. Don't silence a linter with `//nolint` without a reason on
  the same line.

## Core Rules

- Prefer readable code over clever code.
- Prefer project conventions over personal preference.
- Prefer MyGo, platform, and standard library APIs before adding wrappers.
- Keep helpers close to the feature that owns them.
- Add abstraction only when it removes real duplication, isolates an external boundary,
  or gives a domain operation a useful name.
- Keep unrelated refactors out of feature changes.
- Comments explain why, not what. Do not add comments that restate the code.

## Naming

Names should describe the domain role of a value, not its implementation type.

```go
heat := typingHeat(frames)
canPounce := shakeEnergy > pounceThreshold
pupilOffset := parallaxOffset(cursor, layers.pupil)
```

Avoid names that only say "something exists":

```go
data := getData()
flag := check(snapshot)
layerSlice := collectLayers()
```

- `PascalCase` for exported identifiers, `camelCase` otherwise.
- Short package names without underscores: `behavior`, `agent`, `input`.
- Use verbs for functions (`nextSnapshot`, `installHooks`), predicates for booleans
  (`isAsleep`, `hasPermission`).
- Avoid vague names: `data`, `info`, `payload`, `result`, `item`, `obj`, `temp`, `utils`.
- Avoid type-encoded names: `layerSlice`, `nameString`, `eventMap`.
- Avoid leading underscores and long snake-case names.

Allowed suffixes: `Options`, `Config`, `Error`, `Request`, `Response`.

## Types

Types describe contracts, not obvious local inference.

- Use `:=` inference for local values.
- Define message types (`InputFrame`, `CursorSample`, `AgentEvent`, `Snapshot`) once, in
  the package that produces them, and pass them by value.
- Plugin protocol types are defined only in `sdk/protocol`; the app imports them.
- Avoid display-only type aliases unless the name is reused across packages or documents
  a stable contract.
- A package's data types go in its `types.go`. A type with methods stays in the file that
  holds its methods.
- No `any`, `interface{}` or type assertions where a concrete type will do. Type switches
  over a closed set (protocol messages, view nodes) are fine.

## Files

- One file per job: types, the main object, input, install and so on. Reads and writes of
  one kind of thing (load, save, install, remove) live together.
- Keep files under about 500 lines. Split by job before that, not by size alone.

## Validation

Validate external input once at the boundary and pass typed values inward.

- External input means hook requests, session log lines, settings files, plugin frames
  and anything from `inputhook`.
- Parse into a named type at the boundary; return an error for invalid input instead of
  guessing.
- Avoid `any` and unchecked type assertions; use a type switch or a parser.

## Helpers And Abstractions

Create a helper when it:

- removes repeated logic in three or more places;
- isolates `inputhook`, the file system, the hook server or another external
  boundary;
- gives one name to a real domain operation;
- makes error handling or cleanup consistent.

Avoid helpers that only rename one line. Avoid generic utility packages.

## Constants

Constants name shared policy, not ordinary literals.

- Behaviour values belong in the `Tuning` struct described in
  [DESIGN.md](DESIGN.md#behaviour-parameters), not in scattered constants.
- Keep one-off literals inline when the literal is clearer than a name.

## Fallbacks

Fallbacks describe deliberate product behaviour, not hide invalid state.

- Display fallbacks are fine, for example not drawing a layer that a pose omits.
- Do not fall back on permissions, hook installation state or settings parse failures;
  surface them.
- Avoid broad error handling that returns empty values or success.

## Errors And Concurrency

- Return errors and wrap them with context:
  `fmt.Errorf("install claude hook: %w", err)`. Do not panic outside start-up.
- Pass `context.Context` to anything that blocks or runs in the background.
- Define interfaces where they are consumed, not where they are implemented.
- One goroutine owns each piece of mutable state; communicate through channels or the
  state machine, not shared variables.
- Drawing and UI state live on the main thread; other goroutines hand results over with
  `Window.Update`.

## View

- `Draw` callbacks only draw. They compute positions from `p.Now()` and the latest
  snapshot and cursor sample; they do not change behaviour state.
- Request the next frame with `AnimationFrame` only while something moves.
- Address layers by the ids in [DESIGN.md](DESIGN.md#layer-contract); never by drawing
  order or index.
- Use the MyGo theme for settings window colours; no colour literals outside the shared
  colour definitions and the cat artwork.

## Tests

- Tests sit next to the code (`foo_test.go`), in the same package unless they test the
  public API of `sdk`.
- Table tests for anything with more than two cases.
- Time comes from an injected clock, never `time.Now()` inside `behavior` or `view`.
- No sleeps in tests. Advance the fake clock (or `tt.Advance` in view tests).
- Fixtures go in `testdata/`. Never put real conversation logs there; write synthetic
  ones.
- See [TESTING.md](TESTING.md).

## Review Checklist

Before committing non-trivial code, check for:

- vague names or identifiers that encode implementation types
- one-call-site helpers with no boundary value
- constants that hide obvious literals, or behaviour values outside `Tuning`
- changed behaviour without a matching test change
- `any` or unchecked type assertions
- fallbacks that hide permission, hook or settings state
- behaviour decided inside `Draw`, or frames requested while nothing moves
- key identity or conversation content read anywhere beyond the documented boundary
