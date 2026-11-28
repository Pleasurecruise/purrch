# Testing

How Purrch is tested, and what each kind of test proves.

## Commands

From the repository root (`go.work` covers every module):

| Command | Runs |
|---|---|
| `mise run check` | `fmt:check`, `lint`, `tidy`, `vuln` and `test`, as CI runs them |
| `mise run test` | Every Go test, then the race detector on `app` and `sdk` |
| `mise run fuzz` | Fuzz the frame reader for 30 s |
| `mise run e2e` | Drive the built app |
| `mise run lint` | golangci-lint in every module |
| `mise run tidy` | Fail if any `go.mod` or `go.sum` is not tidy |
| `mise run vuln` | govulncheck in every module |
| `mise run fmt` | Format; `fmt:check` fails if it would change anything |

Code outside `inputhook` never uses the real hooks in tests; it uses the fake (see
[Input](#input)).

## Layers

| Layer | Tool | Needs a window | Runs in CI |
|---|---|---|---|
| Unit: pure functions (gaze easing, chain physics, heat curve) | `go test` | No | Yes |
| Behaviour: the state machine over time | `go test` + fake clock | No | Yes |
| View: drawing and pointer input | MyGo `ui.NewTester` | No (renders in memory) | Yes |
| Protocol: plugin wire format | `go test`, fuzzing | No | Yes |
| Plugin integration: real plugin processes | `go test`, builds `plugins/counter` | No | Yes |
| `inputhook` | `go test` per OS + fake for everyone else | No | Yes |
| End to end: the built app | MyGo automation plugin | Yes | macOS and Windows runners; Linux under Xvfb |
| Manual | Checklist below | Yes | No |

## Behaviour Tests

The goal is to prove Purrch matches [BEHAVIORS.md](BEHAVIORS.md). Every section there with
numbers gets a test that checks those numbers.

- `behavior` takes a clock interface. Tests use a fake clock and step it by hand, so a
  5000 ms sleep test runs instantly.
- Tests feed events (`InputFrame`, `CursorSample`, `AgentEvent`) and check the
  `Snapshot` after each step.
- Values come from `Tuning`. Tests compare against literal numbers copied from
  BEHAVIORS, not against `Tuning` itself, so changing a value without updating the doc
  fails a test.

Examples:

| Test | Checks |
|---|---|
| Typing | Press pose released at 180 ms, not before; second press within 70 ms doesn't flip the pose |
| Heat | 4 kps → 0, 14 kps → 1, 9 kps → 0.5^1.5 ≈ 0.354; steam opacity 0 at 0.62 |
| Sleep | Asleep after 5000 ms of no input; blocked state retries every 1000 ms; wake takes 620 ms |
| Purr | Starts on movement inside the head ellipse only; stops 420 ms after movement stops and 260 ms after leaving |
| Pick up | Drag starts after 4 px, not at 3; stretch amount keeps its maximum; lifted 300 px off the Dock, the body never reaches below it; drop near an edge enters peek at 25 % overhang |
| Pounce | Shake energy reaches 2.34 with a recorded shake path; decays by 0.82 |
| Jump | Pose and offset at each timeline point (0, 140, 300, 500, 660, 860, 1040 ms) |
| Agent states | Every hook event maps to its state; "waiting for input" notification ignored; 1600 ms ignore window after complete |
| Covering motion | Starts 400 ms after the window moves, ends at 3600 ms; `Escape` cancels; second request queues 900 ms |

| Extensions | Each plays from its trigger and not from a near miss: ear flick and its rest, startle only within 0.8 sizes, stalk only at or below the head, greet only after a long sleep, content after a long purr, dream only asleep and ended by a key, shake off only after 200 px, paw at an edge, side-eye toward the pressed side, groom after drinking and after some drops but not after a fall nobody caused, yawn after a short sleep, slow blink and head tilt on a resting cursor and not again within their rest, kneading only after 5 s of purring |
| Surfaces | A dragged window drops the cat smoothly to the Dock, never moving it up or more than one frame of fall at a time; a window sliding sideways under it leaves it in place. At a window edge the cat both steps off to the Dock and stops to paw (over seeds); it jumps up onto a window 130 px above but never 230 px; walking into a window side it sometimes crouches and jumps onto the top and sometimes walks past, never moving more than a frame of fall at a time. While moving, keys, the wheel and petting don't pose it |
| Extension art | The sail is grafted into every built-in style as an outlined layer; a pose without the anchor doesn't get it |

Extensions get the same kind of test, plus one more: with the extension present, every
baseline test still passes unchanged.

Motion detail tests ([DESIGN.md](DESIGN.md#motion-rules)):

- Refresh rate: run the same input at 60, 120 and 144 Hz frame steps; positions at
  each 100 ms mark match within 0.1.
- No teleporting: across every scripted scenario, no layer and no window moves more than
  a speed-based limit in one frame (except the animated "move to centre").
- Interruption: start a jump, then a drag mid-air; the first dragged frame starts from
  the mid-air position.
- Energy: after release, the chain's total motion only goes down until it stops: the
  peak of each half second is lower than the last (within one, motion passes down the
  segments and back, so single frames may rise).
- Surfaces with a fake `desktop`: drop over a window falls onto its top edge; closing the
  window makes the cat fall again; moving the window carries the cat; walking stops at
  the surface end and 40 px before the cursor; with no reachable surface the cat turns
  back.

Physics such as the gaze easing and the 6-segment chain are pure functions. They get
step-by-step tests: given state and input, the next state matches values worked out by
hand for the first few frames.

## View Tests

MyGo's `ui.NewTester` runs a view without a window. It renders frames in memory, has its
own clock (`tt.Advance`), and simulates pointer input (`tt.Press`, `tt.Move`,
`tt.Release`, right button with `tt.PressButton`).

- Pointer tests: press on the cat and move 5 px → drag started; right-click → context
  menu requested; move over the head → purr starts.
- Hit tests: a click on a transparent pixel next to the cat is not handled by the cat.
- Reduce Motion: with `tt.SetPreferences` set to reduce motion, idle animation and steam
  frames are not requested.
- Settings window: find each control by label and check the list matches
  [DESIGN.md](DESIGN.md#settings-window); every control has an accessible name
  (`tt.AccessAll`).

## Style Tests

- Every built-in style passes the layer contract check: all ten poses present, same view
  box, required ids present, no unsupported SVG features (text, images, patterns,
  markers, filters).
- A broken user style (missing pose, missing id, a filter) is rejected with a message
  naming the file and the problem, and the app keeps the previous style.
- Every built-in sprite style builds all its clips; its idle stands on the ground line,
  its hit mask covers the body, and it has a thumbnail and no tint.
- A broken sprite style (no idle clip, unknown clip or row, frame outside its row,
  colour slots, a sheet outside the folder or missing) is rejected.
- Act registry: every act is in exactly one category. Every extension and bubble maps to
  its own act, and the built-in sprite style has a clip for every act.
- A sprite style that leaves out an act, files one under the wrong category or names an
  unknown one is rejected; so are unknown sheets and rows, frames outside a row, look rows
  on a V1 sheet and a `fit` out of range.
- Sprite acts: the view picks acts in the documented order, starts a clip at its first
  frame and loops it; idle fidgets come after the gap, play through and give way to
  anything else.
- Sprite motion: the alert shake settles, the held cat swings behind the drag, done
  hops. The balloon is held while rising, then floats up and fades; a rise only counts
  on the way up to a higher surface. A broken prop or fidget row is rejected.
- Props and frames are drawn where expected (`SPRITE_PNG=<prefix>` writes the renders).
- Triggers (`behavior/triggers_test.go`): each new extension fires on its trigger and not
  before; time-of-day ones fire once; agent ones wake the cat when they must.
- Rules (`behavior/rules_test.go`): no sleep while walking or falling; a sleeper set
  moving wakes; no pounce while moving; an action wakes a sleeper and doesn't start on a
  held or moving cat.
- A style without an extension's layers doesn't offer that extension.

## Protocol Tests

`sdk/protocol` is shared by host and SDK, so its tests protect both.

- Round trip every host message and every `PluginOutput` field through encode and decode.
- Every limit in [PLUGINS.md](PLUGINS.md): exactly at the limit passes, one over fails
  (frame 262,144 bytes, 16 nodes, 64 config entries, 65,536 state bytes, 8 errors, text
  lengths).
- Handshake: wrong version, wrong id, second handshake, message before handshake. Each
  returns the exact error string.
- Unknown manifest fields are rejected.
- Fuzz the frame reader and JSON decoding. It must return an error, never panic or hang.
- Compatibility fixtures: frames recorded from the Rust reference SDK in
  `sdk/protocol/testdata/reference/`. Our encoder must produce the same bytes and our
  decoder must accept them.

## Plugin Integration Tests

- The test builds `plugins/counter`, starts it through the real host, and checks
  handshake, `start`, a few `input_activity` messages, `stop`.
- A misbehaving test plugin (in `app/internal/plugin/testdata/`) covers: crashing,
  hanging past the timeout, writing garbage to stdout, oversized frames. The host must
  stop it and stay up.
- Catalog: signature checks with a test Minisign key, selection by platform and app
  version; a tampered catalog or package hash is rejected.
- `tools/plugincheck` runs the same checks against any plugin binary or ZIP. Running a
  downloaded third-party plugin is a maintainer's step, by hand:
  `go run ./tools/plugincheck plugin.zip`.

## Input

- The Go side depends on an interface. Tests use a fake that emits scripted key and
  button edges.
- Privacy test: feed every key code through the mapping and check that only the allowed
  special keys come out with identity; everything else becomes a plain key edge.
- `inputhook` tests the mapping from each OS's raw event (virtual key codes, CG key codes,
  X11 keycodes, evdev codes) to our edge type with recorded raw values, on each OS in CI.
- `desktop` gets the same treatment: per-OS tests with a few real windows opened by the
  test on macOS, Windows and X11 runners; everyone else uses a fake.
- Real hooks can't be tested in CI (no permission on macOS runners, no input devices on
  Linux). They are on the manual checklist.

## Agent Tests

- Hook server: `httptest` requests with each Claude Code and Codex hook payload from
  `app/internal/agent/testdata/hooks/`. Only `127.0.0.1` is accepted.
- Log watching: synthetic JSONL files written during the test, line by line. The test
  checks the events and that no message text ends up in any `AgentEvent`.
- Hook install and remove run against a temporary home directory, never the real one.
- Cleanup cases ([ARCHITECTURE.md](ARCHITECTURE.md#hook-install-and-cleanup)): install
  then remove gives back a byte-identical file; the user's own hooks are untouched;
  entries with the marker that the store doesn't know about are still removed; an older
  marker version is rewritten on start; duplicates are removed; an unparsable config file
  is left alone and reported; `purrch hooks remove` works without the UI.
- The hook command itself: run it with nothing listening and check it exits 0 within
  about a second.

## End-To-End Tests

With MyGo's automation plugin compiled into a test build, a test process starts the real
app and drives it: the window appears, is transparent and on top, the cat responds to a
click, the settings window opens. Run in CI on macOS and Windows, and on Linux under
Xvfb (X11). Wayland is checked by hand.

## Manual Checklist

Before each release, on macOS, Windows, Linux X11 and one Wayland desktop with layer
shell:

- Global typing makes the cat tap while another app has focus.
- Click-through works next to the cat; the cat itself takes clicks.
- Cat stays above a full-screen app.
- Permission prompt (macOS) and `input` group message (Wayland) appear when needed.
- Pick up, swing, drop at an edge, peek, come out.
- Claude Code and Codex hooks install, react, and remove cleanly.
- Gaze, purr, pick up and jump match the values in [BEHAVIORS.md](BEHAVIORS.md).

## CI

GitHub Actions, one workflow, matrix of `macos-latest`, `windows-latest`,
`ubuntu-latest`:

1. `mise install` (pinned tools)
2. `mise run check`: format check, lint, tidy check, govulncheck, `go test -race`
3. 30 s fuzz run on the frame reader
4. End-to-end tests (Linux under Xvfb)

A pull request merges only when all three platforms pass.
