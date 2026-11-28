# Behaviours

Poses, interactions and timings of the cat.

Everything up to [Extensions](#extensions) is the baseline. Any change to it must be
listed under [Divergences](#divergences). Extensions are our own
additions on top.

Units: lengths without `px` are in pose units: one pixel cell of the idle pose, the unit
the SVGs and CSS keyframes use. Every pose is drawn in one 50 × 50 frame, the idle view
box, which fills the cat's size (100 px by default, so 2 px a unit).
`px` is screen pixels and does not scale with the cat. Times are in ms unless marked `s`.

## Poses

Ten poses.

| Pose | Used for |
|---|---|
| `idle` | Default. Gaze, idle animation, sleep, purr, pounce, drinking |
| `press-left`, `press-right` | Typing. `press-left` is also the edge peek pose |
| `scroll-unroll` | Mouse wheel |
| `jump-start`, `jump-ing` | Completion and reminder jumps |
| `stretch-start`, `stretch-end` | Pick up: the hanging body, compressed and fully stretched ([Pick Up And Drop](#pick-up-and-drop)) |
| `stretch-pose-default` | Break stretch |
| `stretch-pose-ing` | Not shown; kept so every style has ten poses |

Sleep, purr, pounce, drinking, typing heat and edge peek are
changes applied to these poses, mostly to `idle`.

## Layer Ids

Full list in [DESIGN.md](DESIGN.md#layer-contract).

`cat-content`, `cat-outline`, `head`, `head-clip`, `body`, `body-clip`, `ear-left`,
`ear-right`, `eye-left`, `eye-right`, `eye-outline`, `pupil-left`, `pupil-right`,
`whiskers`, `tail`, `legs`, `leg-fl`, `leg-fr`, `leg-rl`, `leg-rr`.

Pose-specific: `tongue`, `water-bowl` (idle), `paper-strip`, `paw-a`, `paw-b`,
`speed-a`, `speed-b` (scroll-unroll), `keyboards` (press poses), `eyes-open`,
`eyes-closed` (stretch-pose-default, jump-ing), `head-group` (stretch-pose-default),
`seg-0` … `seg-5` (stretch-start, stretch-end).

Wrapper groups the view moves: `breathe`, `body-grow`, `tail-rise`, `tail-sway`,
`whiskers-flex`, `ear-twitch-left`, `ear-twitch-right`, `eye-blink-left`,
`eye-blink-right` (idle; some also in press-left and scroll-unroll).

Gaze groups in `idle`: `eyes-gaze`, `face-gaze`, `body-gaze`. `idle` also has a closed-eye line used by sleep and purr.

## Idle Animation

Runs only while the cursor is near (see [Gaze](#gaze)). Stops during sleep, pounce and
drinking.

| Part | Period | Motion |
|---|---:|---|
| Body (breathing) | 3.5 s | At the midpoint: width 1.015, height 0.985, down 0.4 |
| Tail | 4 s | +5° at 35 %, −3° at 75 %. Pivot is inside the body |
| Whiskers | 8 s | Widen to 1.06 twice, between 90 % and 96 % |
| Left ear | 11 s | Twitch to −10° twice, between 88 % and 94 % |
| Right ear | 13 s | Twitch to +10° twice, between 78 % and 84 % |
| Eyes (blink) | 4 s | Height 0.1 at 97.5 % |

The two ears have different periods so they rarely twitch together.

## Gaze

Each layer moves toward its target offset by a fixed share of the remaining distance,
every frame.

| Group | Layers | Max offset | Share per frame |
|---|---|---:|---:|
| Pupils | `pupil-left`, `pupil-right` | 1.6 | 0.42 |
| Eyes | `eyes-gaze` | 0.8 | 0.30 |
| Face | `face-gaze` | 2.2 | 0.20 |
| Body | `body` | 0.7 | 0.09 |

- The groups nest (face, then eyes, then pupils), so offsets add: a pupil
  moves by its own offset plus the eyes' and the face's.
- Cursor distance is capped at 400 px.
- Idle animation is on when the cursor is within 300 px, off beyond that.
- Slow layers lag behind fast ones, so the head turns before the body.
- During a stretch, targets go to zero.
- In edge peek only the pupils move. On the left edge, x is mirrored.

## Typing

| Value | Meaning |
|---:|---|
| 180 ms | Press pose released 180 ms after the key |
| 70 ms | Minimum gap between press poses |

- Each key press flips between `press-left` and `press-right`.
- Key identity is not used. The one exception is `Escape`, which cancels a covering
  motion ([Covering Motion](#covering-motion)).
- The first key while asleep only wakes the cat: no press pose, and it doesn't count
  toward heat.
- Starting a pomodoro focus period plays 10 presses 110 ms apart, alternating paws.

## Typing Heat

| Value | Meaning |
|---:|---|
| 1500 ms | Window for counting keys per second (kps) |
| 4 kps | Heat starts |
| 14 kps | Full heat |
| 1.5 | Curve exponent |
| 0.10 every 66 ms | How fast shown heat follows the target |

- Target heat = `((kps − 4) / 10) ^ 1.5`, kept within 0 to 1.
- Heat is a red overlay (220, 40, 40), opacity up to 0.7.
- Steam appears above 0.62 heat, opacity `(heat − 0.62) × 2.63`. Five particles, 2 s
  loop, 0.4 s apart.
- No steam while dragging or stretching.
- During a break stretch the overlay is green (60, 180, 90), opacity up to 0.42.
- Outline is black on light cats and white on dark cats: luma 0.299 R + 0.587 G +
  0.114 B of the base colour above or below 0.5.

## Scroll

| Value | Meaning |
|---:|---|
| 360 ms | Scroll pose released 360 ms after the last wheel event |
| 17 → 32.5 | Paper strip height: unrolls over 220 ms, ease-out cubic, in 50 ms frames, from the start of each scroll |
| 280 ms | Paw loop: the two front paws turn 18° back and forth, in opposite phase |
| 820 ms | Detail pulse: ears turn 7° and rise 1 (280 ms, two steps), tail turns 12° and rises 1 (360 ms), two speed lines flash and fall (420 ms, three steps, the second 240 ms later) |

## Pounce

Shake the cursor fast and the cat crouches and wiggles.

| Value | Meaning |
|---:|---|
| 11.2 | Cursor speed that counts as shaking |
| 2.34 | Shake energy needed to start |
| 0.82 | Energy decay per step |
| 1100 ms | Duration |

Shake energy, each 60 Hz cursor step (speed in px per step, acceleration = this step's
speed minus the last step's):

- Energy × 0.82.
- If speed > 11.2: + min(0.22, (speed − 11.2) / 42).
  - On a reversal (cosine with the last step < −0.28) with speed > 11.2 × 1.28:
    + min(0.42, (speed − 11.2) / 34 + 0.12).
  - If acceleration > 14: + min(0.18, acceleration / 52).
  - If speed > 11.2 × 3.2 and acceleration > 18: + 0.28.
- At 2.34 the cat pounces and the energy drops to 2.34 × 0.35.

| Phase | Time | Motion |
|---|---:|---|
| Crouch | 420 ms | Face down 11, body to 1.2, tail up 5 |
| Hold | to the end | Body and tail move ±1 sideways, 680 ms loop, tail 120 ms later |
| Return | 420 ms | Back to normal |

No breathing during a pounce.

## Sleep

| Value | Meaning |
|---:|---|
| 5000 ms | No input for this long → sleep |
| 1000 ms | Retry gap if another state blocks sleep |
| 620 ms | Wake-up time |

| Phase | Time | Motion |
|---|---:|---|
| Fall asleep | 820 ms | Face down 11 and to 0.9, body to 1.16, tail down 3. Eyes to 0.18 height in 240 ms, then closed-eye line |
| Asleep | | Tail, body, whiskers, ears and breathing all stop |
| Wake | 620 ms | Reverse |

Both use the curve `cubic-bezier(0.2, 0.78, 0.25, 1)`.

While asleep three Zs float up over the head: 3 s loop in four steps, 550 ms apart,
rising 17.5 and drifting right 5 as they fade.

## Purr (Petting)

Move the cursor over the cat's head. No click and no back-and-forth needed: any movement
inside the head zone counts as a stroke.

- Head zone: an ellipse in the cat's box, centre (0.40, 0.33), radii 0.25 × 0.23 (as
  fractions of width and height).
- Only in plain idle. Not while dragging, peeking, stretching, typing, scrolling,
  jumping, asleep, waking, pouncing or drinking.
- The face leans toward the stroke point: x = clamp((nx − 0.40) / 0.25) × 1.15,
  y = clamp((ny − 0.33) / 0.23) × 0.75, where nx, ny are the cursor's position in the
  cat's box. Updates smaller than 0.08 are skipped.
- A purring sound loops while purring.

| Value | Meaning |
|---:|---|
| 420 ms | Purr stops this long after the cursor stops moving on the head |
| 180 ms | The stop timer is pushed back at most once per 180 ms |
| 66 ms | Face lean updates at most every 66 ms |
| 260 ms | Purr stops this long after the cursor leaves the head |

| Part | Motion |
|---|---|
| Eyes | To 0.24 height in 220 ms, then the closed-eye line |
| Whiskers | Down 0.6 and back, 700 ms loop |
| Face | Down 0.2 and back, 1.8 s loop, on top of the lean |
| Tail | −5° to +12°, 400 ms loop |

These loops jump between two positions instead of easing, which looks like vibration.

Three pixel hearts pop over the head while purring: 1.4 s loop in four steps, 240 ms
apart, rising 17 and drifting right 4.5 as they fade. Hidden while dragging, stretching,
pouncing, typing, scrolling, jumping or asleep.

## Pick Up And Drop

Press the left button on the cat and move. The cat is lifted by the scruff: the window
follows the cursor and the body hangs and stretches below the head.

Starting:

- The press only arms a drag. The drag starts once the cursor moves more than 4 px with
  the button held. A press and release without moving does nothing.
- Starting a drag stops purring and pouncing.
- While held, the window grows from 2.5× to 4.5× the cat's size in height to leave room
  for the hanging body.

While held:

- The window moves with the cursor, once per frame, keeping the grab point under it.
- Stretch amount = how far the cursor has risen above the grab point, divided by 140 px,
  capped at 1. It keeps the highest value of this drag.
- The body never reaches below the surface under the cat (the Dock, a window top). Until
  there is room for the compressed body, the cat stays in `idle`, just off the surface.
  Then the stretch is also capped by the room: the feet touch the surface but never pass
  it. Lowered onto a surface, the body compresses and the cat sits again. The same holds
  while falling after a drop.
  The cat is drawn as `stretch-end`: each body rect slides between its place in
  `stretch-start` and in `stretch-end`, so the body lengthens below the head, the rear
  legs drop and the tail follows.
- The body is a chain of 6 segments. Moving sideways pushes the top segment the other
  way (`velocity₀ −= dx × 0.002`), so the body swings like it is dangling.
- Each frame, for every segment: pull toward the segment above (0.28), pull back to
  centre (0.10), multiply velocity by 0.84, then cap the offset at 2.5 × 0.85^i (lower
  segments swing less). Legs move with the sum of the segments above them; the tail with
  the sum of all.

Dropping:

- If the cat was lifted at all, it springs back: stretch amount eases to 0 by 0.32 per
  frame while the chain keeps swinging. It ends when stretch is below 0.01 and all motion
  is below 0.15.
- If it was only slid sideways, it ends at once.
- If the cat sticks out past the left or right screen edge by at least
  max(16 px, 25 % of its size), it snaps into [Edge Peek](#edge-peek) on that side.
  Otherwise it is pushed back fully on screen.
- The context menu is blocked during a drag and for 350 ms after, so letting go never
  opens it.

## Break Stretch

`stretch-pose-default`, 3000 ms, each part eased (ease-in-out) to its stretched place by
30 %, held to 70 %, and back:

| Part | Stretched |
|---|---|
| Front legs | Left: move (4, 8.7), turn 51°, height 0.69. Right: move (2, 9.7), turn 51°, height 0.69 |
| Rear legs | Move (7, −2) |
| Body | Move (5, 1) |
| Head | Move (5, 4) |
| Tail | Turn −10°, move (1, −2) |

- The eyes close (`eyes-closed`) from 25 to 30 % and open again from 70 to 75 %.
- The whole cat shivers by up to 0.4 between 30 and 70 %.
- Green overlay: rises toward full by 0.12 every 66 ms, falls the same way from 70 %;
  opacity up to 0.42 in steps of 0.05.
- Started from the context menu, the auto timer, or a reminder.
- Auto timer: off, every 1 h, 1.5 h or 2 h.
- From the timer or a reminder it runs as a covering motion.

## Drinking

Played on `idle`. Started from the context menu or a reminder; always a covering motion.

| Part | Time | Motion |
|---|---:|---|
| Face and tongue | 700 ms | Down 15, to 0.9 |
| Body | 700 ms | To 1.2 |
| Tail | 700 ms | Up 5 |
| Eyes | 700 ms | Down 1.4 |
| Water bowl | 320 ms | Fades in, moves up 2 |
| Pupils | 240 ms | Down 1.6 |
| Tongue | 660 ms loop from 500 ms | Height 0.2 → 1.1 → 1.7 → 0.2, fading in and out, in four steps a segment |

Gaze, breathing, tail sway and blinking stop while drinking.

## Covering Motion

Break stretch and drinking from a reminder take over the middle of the screen:

1. The window moves to the centre of the display and becomes a square, 70 % of the work
   area height.
2. The stretch or drink starts 400 ms later.
3. At 3600 ms it ends and the window goes back.

- `Escape` cancels it.
- If one is already running, the next waits and starts 900 ms after it ends.
- If the cat is peeking, it comes out first and goes back after.

## Jump

For agent completion and reminders. One jump is two hops, 2220 ms. From each time the
pose shows and the cat moves toward y (the speech bubble toward bubble y) over a 260 ms
transition, `cubic-bezier(0.2, 0.78, 0.25, 1)`. y is in screen px, up is negative:

| ms | Pose | y | Bubble y |
|---:|---|---:|---:|
| 0, 140 | jump-start | 0 | 0 |
| 300, 1240 | jump-ing | −16 | −18 |
| 500, 1440 | jump-ing | −26 | −26 |
| 660, 1600 | jump-ing | −24 | −24 |
| 860, 1800 | jump-start | −5 | −8 |
| 1040, 1980 | jump-start | 0 | 0 |

- In `jump-ing` the front legs swing 98° ± (14, −10) on a 320 ms loop and the rear legs
  ±7° on a 420 ms loop; the eyes are `> <`.
- A reminder jumps three times, starting again every 1500 ms, with open eyes.
- The context menu has "jump now" for testing.

## Edge Peek

- Start from the context menu (peek from left or right) or by dropping the cat over a
  screen edge ([Pick Up And Drop](#pick-up-and-drop)). Leave with "exit peek mode" or by
  clicking the cat.
- 32 % of the cat stays visible. `press-left` shows only head, ears and front legs; the
  front legs turn a quarter round to hold the edge (`matrix(0 1 −1 0 48 3)` and
  `matrix(0 1 −1 0 52 26)` in pose units before the 0.98 scale). On the left edge the pose is mirrored. The face slice starts at 8 % and its centre sits at 32 % of
  the cat's height.
- Only the pupils follow the cursor; on the left edge x is mirrored.
- Coming out is a 480 ms hop: 8 % down, 18 % up, 3 % down, 5 % up, rest. Curve
  `cubic-bezier(0.18, 0.9, 0.22, 1)`.
- Setting "notify in peek mode": on an agent notification the cat pops out, then goes
  back.

## Click Region

Clicks pass through everywhere except where the cat is drawn, decided by MyGo's
`HitTest`.

## Context Menu

Right-click the cat. This is where everyday actions live. Items, minus
those under [Divergences](#divergences):

- Move to centre
- Wander: on/off
- Peek mode: from left, from right, exit, notify in peek mode
- Size: smaller, larger, reset. Sizes are 60, 80, 100, 120, 140, 160, 200, 240 px;
  default 100
- Break stretch: now, auto interval
- Drink water: now
- Jump now (test)
- Name: your name, cat's name, show cat's name
- Fixed message
- Reminders: open, show button outside the cat
- Pomodoro: start, pause, resume, reset, focus time, break time
- Sound: volume, mute
- Open at login
- Agent monitoring: one toggle per agent
- Settings, check for updates, quit

Supported agents: Claude Code and Codex.

## AI Agent States

Claude Code hook events:

| Hook event | State |
|---|---|
| `SessionStart`, `SessionEnd` | `idle` |
| `UserPromptSubmit` | `thinking` |
| `PreToolUse`, `PostToolUse` | `working` |
| `PermissionRequest`, `Notification`, `Elicitation` | `notification` |
| `PostToolUseFailure`, `StopFailure` | `error` |
| `Stop` | `complete` |

A `Notification` saying the agent is waiting for input is ignored.

| State | What the cat does |
|---|---|
| `thinking`, `working` | Thinking dots: a white box left of the head with three black squares blinking in two steps on a 1.05 s loop, 160 ms apart. Hidden while scrolling, dragging, stretching or drinking. Cleared by the next state, or after 180 s |
| `complete` | Jump, meow, "done" bubble for 1800 ms. Then `thinking`/`working` from that agent is ignored for 1600 ms |
| `notification` | Reminder alert once, "needs you" bubble for 5200 ms |
| `error`, `idle` | Nothing special. Dots cleared |

## Speech Bubbles

- One bubble at a time. A short bubble (1800 ms by default) replaces the base bubble,
  then the base bubble comes back.
- A reminder bubble is not replaced by other short bubbles.
- The user can set a fixed message (max 80 characters) as the base bubble. Double-click
  the bubble to edit it.
- Bubbles use the user's name and the cat's name if set.
- Look: square corners, 1 px black border, a tail under the middle, bold 13 px text. It
  pops in over 210 ms in two steps and moves with the jump's bubble y.
- Colours: done is green (`#23A35B`) with white text; needs you, reminder and break over
  are red (`#E33B3B`) with white text; focus over is white with dark green text; others
  white with near-black text.
- When a focus or break period ends the cat hops four times: up 18 px and to 1.04, 420 ms
  each, in two steps.

## Reminders And Pomodoro

- Reminders: a list the user edits, each with a message and a schedule. When one fires,
  the cat drinks or stretches (covering motion) and shows the reminder bubble. A reminder
  button can sit outside the cat.
- Pomodoro: focus and break periods, start, pause, resume, reset, preset or custom
  lengths. Starting focus plays 10 presses 110 ms apart.

### Further Values

Timings the sections above don't give. They live in `Tuning` like the rest:

| What | Value |
|---|---|
| Drinking end | Leaning back over the last 700 ms and the bowl fading out over the last 320 ms |
| Reminder bubble | 5200 ms, as the attention bubble |
| Notify in peek | The cat stays out while the attention bubble shows (5200 ms), then peeks again |
| Agent events | The same agent, session and state within 2 s is one event (hooks and logs both report it) |

## Rules

States that can't happen together, whatever the trigger:

- No sleep while walking, leaping or falling; the sleep timer retries later.
- A sleeping cat set moving (its surface went away) wakes first.
- No pounce while moving.
- An action (jump, stretch, drink) wakes a sleeping cat first, and doesn't start while
  the cat is held, walking or falling.
- Extensions don't start while moving, held, peeking, covering, typing, scrolling,
  pouncing or asleep (dream only while asleep).
- No wandering while asleep, peeking, held, thinking or in an action.

## Extensions

Interactions added on top of the baseline. Rules:

- The baseline above stays as it is. An extension never changes a baseline value.
- An extension needs its own trigger. It can't take over a baseline trigger (left drag,
  movement over the head, fast shake, typing, wheel, right-click).
- It uses the same motion style: per-frame easing toward a target, small two-step loops
  for vibration, `cubic-bezier` curves for one-off transitions.
- If it needs extra layers, it lists them. A style without those layers simply doesn't
  offer that extension ([DESIGN.md](DESIGN.md#cat-styles)).
- Each extension gets a subsection here with trigger, timings and values, the same way
  as the baseline, and tests in [TESTING.md](TESTING.md#behaviour-tests).

### Surfaces: Fall, Walk, Jump

The cat lives on surfaces and obeys gravity.

Surfaces, recomputed when displays or windows change (at most 4 times a second):

- Screen bottom and the top edge of the Dock / taskbar (from display `Bounds` minus
  `WorkArea`).
- Screen left and right edges.
- Top edges and left/right sides of other visible, normal windows (not menus, not
  full-screen apps). Rectangles only, see [ARCHITECTURE.md](ARCHITECTURE.md#desktop-geometry).
- On Wayland, other windows can't be read, so only screen edges and the Dock/taskbar
  count.

Fall and land:

- Dropping the cat in the air (not over an edge, see [Pick Up And Drop](#pick-up-and-drop))
  makes it fall to the first surface below. Gravity 2400 px/s², max speed 1800 px/s.
  The horizontal speed of the drag at release carries over and decays (×0.9 per 16.7 ms).
- On the way down the body uses the hanging chain from pick up, so it doesn't go stiff.
- Landing: squash to width 1.08, height 0.9 over 80 ms, back over 160 ms with
  `cubic-bezier(0.2, 0.78, 0.25, 1)`. A fall shorter than 24 px skips the squash.
- If the surface under the cat moves or disappears (the window is dragged, closes or is
  minimised), the cat falls from where it is to whatever is below, with the same gravity.
  It never follows the window in steps. A window that only slides sideways and still
  holds the cat leaves it where it is.

Walk along a surface:

- Wander: from time to time an idle cat walks along its surface. Every 20–60 s (random)
  if the user hasn't interacted with the cat for 30 s. Off while typing, in peek, during
  agent states, and with Reduce Motion. Menu item "Wander" turns it off.
- Walk speed 60 px/s, with 200 ms to speed up and slow down (no instant start or stop).
- Gait is procedural: the four leg layers rotate around their pivots, diagonal pairs in
  phase, 0.5 s per cycle at walk speed; the body bobs 0.15 twice per cycle; the tail sways
  opposite to the body.
- Turning around: slow down, a 160 ms squash to width 0.85, mirror, speed up. Never an
  instant flip.
- Stops at the end of a surface, or 40 px before the cursor. Gaze keeps working while
  walking.

Move between surfaces:

- The cat doesn't crawl up walls. Walking into a window's side, or reaching the end of a
  surface at one, whose top is at most 1.5 cat heights above and can be stood on, it jumps onto the
  top with chance 0.5; otherwise it walks on past. Screen sides lead nowhere and are
  never jumped at.
- Every jump starts with a 200 ms crouch in `jump-start`, then flies in `jump-ing` on the
  ballistic arc and lands with the squash.
- While walking, jumping or falling, keys and the wheel don't pose the cat (no typing or
  scroll pose) and it can't purr or play an extension.
- To reach a nearby surface (gap up to 120 px across, 80 px up) it jumps on a ballistic
  arc under the same gravity, using `jump-start` / `jump-ing`, and lands with the squash.
  If no reachable surface, it turns back.
- Jump up: when a wander starts, with chance 0.35, if a window top 40 px to 1.5 cat heights
  above has room for the cat within 300 px, the cat walks under it and jumps up onto it.
- End of a window top with nothing to jump to: with chance 0.5 it steps off (90 px/s
  out, 140 px/s up) and falls to the surface below, often the Dock. Otherwise it stops at
  the edge, facing out, and paws at it ([Paw at the Edge](#paw-at-the-edge)).
- It never walks off the work area into hidden parts of the screen, and never covers a
  surface the user is working in for more than a moment: if the cursor comes within
  40 px, it stops; if the user clicks through to the window under it, it walks off the
  click point.

### Spinosaurus Form

A sail of spines rises behind the cat's head and it roars.

- Trigger: double-click the cat, from plain idle.
- Art: Purrch's own, in `assets/extensions/spinosaurus.svg`, grafted behind the body in
  `idle` of every style ([DESIGN.md](DESIGN.md#extension-art)). Its colours are its own,
  not the fur's: a muted sage membrane with darker spines. It reaches about 5 units above
  the ears and a little past the head on each side.
- Sound: a low roar.

| Value | Meaning |
|---:|---|
| 2600 ms | Duration |
| 420 ms | The sail rises from height 0 to 1, `cubic-bezier(0.2, 0.78, 0.25, 1)` |
| 580 ms | The sail lowers at the end, same curve |
| ±2°, 480 ms loop | The sail shivers while up (two-step) |
| −6° | The face tilts back with the sail |

### Lao Wu Meow

A side-eye and a long, low meow: the lids drop halfway and the pupils slide to one side
while the head turns slightly away.

- Trigger: hold the left button on the cat for 600 ms without moving more than 4 px. The
  cat side-eyes the side of the head that was pressed.
- Sound: a meow lower and longer than the completion meow (about 1.1 s, with a wobble).

| Value | Meaning |
|---:|---|
| 1600 ms | Duration; 220 ms in and 320 ms out, `cubic-bezier(0.2, 0.78, 0.25, 1)` |
| 2 | The pupils slide toward the pressed side, on top of gaze |
| 0.45 | The eyes close to this height |
| ∓5°, ∓0.8 | The face turns and moves away from that side |
| 14° | The ear on that side turns out |

The following extensions all play on `idle` from plain idle, like purring, except
the dream. Each has a rest after it ends before it can play again where listed. With
Reduce Motion only the sound plays. Every baseline test still passes with them.

### Ear Flick

- Trigger: a click anywhere away from the cat. The ear on that side turns toward it.
- 360 ms: the ear turns 20° out by 35 % and eases back. Rest 1200 ms.

### Startle

- Trigger: the cursor passes within 0.8 cat sizes of the head faster than 28 px per 60 Hz
  step, and the cat isn't pouncing.
- 700 ms: the cat hops 3 units and leans 2 units away from the cursor by 15 %, ears
  flatten ±22°, tail lifts 4; then everything eases back. Rest 4 s.

### Stalk

- Trigger: the cursor moves slowly (0.4 to 4 px per step) for 600 ms, 0.7 to 2.5 cat
  sizes from the head, at or below head level.
- 2400 ms, 400 ms in and out: the face lowers 4, the body widens 1.06 and flattens 0.92,
  the tail flicks ±8° on a 300 ms loop (two-step). Gaze keeps following. Rest 8 s.

### Greet

- Trigger: the first input after the cat slept at least 2 minutes, once waking ends.
- 1200 ms: a 4-unit hop peaking at 25 %, tail up 3 and +12°, ears up 0.8, the face tilts
  6° and back. Sound: the short meow.

### Content

- Trigger: a purr of at least 3 s ends on its own.
- 1600 ms: the tail sways ±10° twice, fading; the eyes squint to 0.6.

### Dream

- Trigger: asleep for 30 s, then every 8 to 20 s (random) while still asleep.
- 600 ms: one of the left ear (−12°), the tail (+14°) or the left front paw (−10°)
  twitches and settles. A key or click wakes the cat and ends it.

### Shake Off

- Trigger: landing after a fall of at least 200 px.
- 900 ms: the whole cat tilts ±4° three times, fading out, ears flapping with it.

### Knead

- Trigger: purring for 5 s; it lasts as long as the purr.
- The front paws lift 1.2 in turn, on a 600 ms loop (two-step), half a loop apart.

### Groom

- Trigger: 3 s after drinking ends, or a landing within 3 s of being dropped (chance 0.6,
  and not after a fall of 200 px, which shakes off instead).
- 2200 ms, 350 ms in and 400 ms out: the left front paw rises to the cheek (+25°, left 3,
  up 10) and rubs up and down 2 on a 500 ms loop; the face tilts −6° and dips 1.5; the
  tongue shows at 0.3 to 0.5; the eyes close to 0.3.

### Yawn

- Trigger: the first input after the cat slept 30 s to 2 minutes, once waking ends.
- 1400 ms, open from 30 % to 70 %: the face tilts back −8° and rises 1.5, the tongue
  shows at 0.4, the eyes close to 0.1, the ears turn out ±10°, the whiskers spread 1.1.

### Slow Blink

- Trigger: the cursor rests for 1.5 s within 0.7 cat sizes of the head.
- 1400 ms: the eyes close to 0.1 by 45 %, hold to 60 % and open. Rest 15 s.

### Head Tilt

- Trigger: the cursor rests for 1.2 s 0.7 to 1.8 cat sizes from the head, about level
  with it.
- 1500 ms, 300 ms in and 400 ms out: the face tilts 12° toward the cursor and the far ear
  rises 0.8. Rest 15 s.

### Paw at the Edge

- Trigger: the cat stops at the end of a window top
  ([Surfaces](#surfaces-fall-walk-jump)).
- 1400 ms: the front paw on the edge's side reaches out (−60°, out 3.5, up 4) twice,
  at 15 % and 65 %; the pupils look down toward it.

### More Extensions

One line each: trigger; how long it plays; rest before it can play again. Timings live in
`Tuning.Extensions`. Ones marked * also play while typing.

| Act | Trigger | Plays | Rest |
|---|---|---|---|
| confirm* | `Return` | 900 ms | 3 s |
| fluster* | 5 `Delete` presses within 2 s | 1.6 s | 10 s |
| bounce* | 3 `Space` presses within 1 s | 700 ms | 1.5 s |
| look-around* | 3 `Tab` presses within 1.5 s | 1.6 s | 8 s |
| perk* | left `Control` held 1.5 s | 1.2 s | 5 s |
| huff | 4 clicks on the cat within 2.5 s; cuts the double-click roar short | 1.8 s | 10 s |
| chase | the cursor circles the cat twice, 0.4 to 2 cat sizes out, within 4 s | 1.8 s | 10 s |
| nuzzle | the cursor rests on the cat 3 s | 2 s | 20 s |
| morning | first input of a new day; replaces greet | 2.4 s | |
| lunch | 2 s idle between 12:00 and 13:00, once a day | 4 s | |
| bedtime* | typing between 23:00 and 4:00, every 20 min | 2.6 s | |
| chime* | on the hour, awake | 1.6 s | |
| play, daydream | 3 s idle, chance 0.35, once per idle stretch, either one | 3.6 s | 30 s |
| slump* | an agent reports an error | 2.4 s | 5 s |
| juggle* | two agents working at once | 2.4 s | 60 s |
| celebrate* | an agent finishes a task of 3 min or more; wakes a sleeper first, replaces the jump and greet | 2.6 s | |
| doze | not an extension: asleep while an agent works | | |
| dizzy | landing within 3 s of a drop after 4 drag reversals at 300 px/s within 1.5 s | 2 s | |
| tumble | landing within 3 s of a throw at 1500 px/s or more | 1.2 s | |
| wobble | the window under the cat moves | 1.4 s | 3 s |
| dropped | not an extension: falling because the surface went away, until landing | | |

## Divergences

| What | Baseline | Purrch | Why |
|---|---|---|---|
| Outline | `feMorphology` filter on the whole cat | One-unit grown copy of every part, drawn under the whole cat first | MyGo draws no SVG filters |
| Paper strip | A growing clip | The whole strip scaled from its top | Pieces are drawn as rasterised art |
| Reduce Motion | Ignored | Keep gaze and typing; drop idle animation, steam, stretch, covering motion | Respect the system setting |
| Dropped in mid-air | Stays floating | Falls to the surface below ([Surfaces](#surfaces-fall-walk-jump)) | No motion that breaks physics |
| Frame rate | Easing per display frame, so it runs faster on 120 Hz screens | Same feel at any refresh rate ([DESIGN.md](DESIGN.md#motion-rules)) | Consistent feel |
| Pick up | Stretch follows the cursor only; the body can reach below the Dock | Stretch also limited by the room above the surface below | No motion that breaks physics |
| Language | Chosen in the menu | English only | Fewer options |
| Drinking end | Snaps back | Leans back over 700 ms, bowl fades over 320 ms | No teleporting |
| Colours | Fur and eye colours can be changed | Fixed by the style | Each style is one look; fewer options |
| Sprite styles | Layered art only | A style may be a sprite sheet that plays one clip per state, with whole-body motion, idle fidgets and a balloon prop for rising ([DESIGN.md](DESIGN.md#sprite-styles)); it drops the layer motion | Characters drawn as whole frames |
