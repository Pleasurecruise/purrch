# Design

Art, layers and motion rules for the cat, and the look of the settings window.

## Character

- Four built-in looks in `assets/styles`: Black, the layered pixel cat (ten pose SVGs, the
  default), and three sprite characters: Monthly Salary Cat (月薪猫), Clawd and Capoo.
- Don't edit the built-in art by hand.
- The look can be changed (see [Cat Styles](#cat-styles)). Behaviour doesn't change with
  the look.

## Pose Files

- One SVG per pose in each style folder `assets/styles/<name>/`, named as in [BEHAVIORS.md](BEHAVIORS.md#poses):
  `idle.svg`, `press-left.svg`, `press-right.svg`, `scroll-unroll.svg`, `jump-start.svg`,
  `jump-ing.svg`, `stretch-start.svg`, `stretch-pose-default.svg`,
  `stretch-pose-ing.svg`, `stretch-end.svg`.
- All poses use the view box `0 0 50 50`. One unit is one pixel cell, the unit of every
  value in [BEHAVIORS.md](BEHAVIORS.md). Each pose sits in the shared frame top-centred
  (scale 0.98 for the press and scroll poses, 56/62 for the jump poses, 75/80 for the
  stretch chain).
- `data-ground` on the root `<svg>` is the y of the feet. The view puts every pose's feet
  on the surface, except while the cat is held.
- Only use what MyGo can draw: paths and basic shapes, groups, `use` and `symbol`,
  transforms, solid colours, linear and radial gradients, stroke styles, opacity, clip
  paths, masks, simple style sheet selectors.
- No text, embedded images, patterns, markers, filters or SMIL animations. Motion is done
  in code.
- At load time each `<g id>` group becomes a layer and the art between groups is drawn
  as small SVGs ([ADR-0001](adr/0001-layered-svg.md)); art may reach outside the view
  box (ears, the paper strip, the hanging body).

## Outline

The cat has a one-unit outline around its whole shape. MyGo has no filters, so:

- The outlined group is the `cat-outline` layer, marked `data-outline`.
- For every piece of art inside it, the loader also makes an outline piece: the same
  shapes in the outline colour, filled shapes with a two-unit stroke and strokes two
  units wider, square corners. That is the shape grown by one unit.
- The view draws the outline pieces of the whole cat first, then all the art, with the
  same layer transforms. The outline only shows around the outside, as with the filter.
- Outline colour: black when the fur's luma is above 0.5, otherwise white.
- The heat and stretch overlays use a tint build: every shape of the cat in one colour,
  no outline, nothing outside `cat-outline` (the water bowl, the paper roll).

## Layer Contract

Each behaviour in [BEHAVIORS.md](BEHAVIORS.md) moves the layers below. Code depends on
these ids. Renaming or removing one means updating this table and the code together.

| id | What it is |
|---|---|
| `cat-content` | Root group of the cat, every pose |
| `cat-outline` | Everything that gets the outline, every pose |
| `head`, `head-group` | Head; `head-group` is head, ears, whiskers and eyes in `stretch-pose-default` |
| `body` | Body; follows the body gaze in `idle` |
| `ear-left`, `ear-right` | Ears |
| `eye-left`, `eye-right` | Eyes in `idle` |
| `pupil-left`, `pupil-right` | Pupils, one group each, turning around their centre |
| `eye-closed` | Closed-eye lines in `idle`, shown by sleep and purr |
| `whiskers` | Whiskers |
| `tail` | Tail |
| `legs` | Front legs in `idle` |
| `leg-fl`, `leg-fr`, `leg-rl`, `leg-rr` | Front-left, front-right, rear-left, rear-right |
| `eyes-gaze`, `face-gaze`, `body-gaze` | Gaze groups in `idle` |
| `breathe` | Everything that breathes, in `idle` |
| `body-grow`, `tail-rise`, `tail-sway` | Body scale, tail lift and tail sway wrappers |
| `whiskers-flex` | Whisker flex wrapper |
| `ear-twitch-left`, `ear-twitch-right` | Ear wrappers |
| `eye-blink-left`, `eye-blink-right` | Blink wrappers |
| `tongue-layer`, `tongue`, `water-bowl` | Drinking, in `idle`; outside `cat-outline` |
| `paper-strip`, `paw-a`, `paw-b`, `speed-a`, `speed-b` | Scroll, in `scroll-unroll` |
| `keyboards` | The keyboards under the paws in the press poses; hidden in edge peek |
| `eyes-open`, `eyes-closed` | Eye states in `stretch-pose-default` and `jump-ing` |
| `seg-0` … `seg-5` | The six body segments of the stretch chain, in `stretch-start` and `stretch-end` |

- A pose leaves out the layers it doesn't show. A missing layer is simply not drawn, not
  an error. `idle` must have every idle layer above.
- Layers are `<g id="…">` groups, back to front.
- Each layer turns around its pivot, `data-pivot="x y"` on the group, in view box units:
  the group's natural joint, or its centre where it has none. `leg-*`,
  `tail`, `ear-left` and `ear-right` must have one.
- Stretch chain data: `data-stretch="a b"` on each segment says where its rects start
  (y = a + b·y at full stretch, fitted from `stretch-start.svg`); `data-stretch-seg` and
  `data-stretch-delta` on the legs and tail say which segment carries them and how far
  they rise when compressed.

## Cat Styles

A style is a folder with `style.json`, in one of two kinds:

- Layered: the ten pose SVGs, split into layers that move on their own.
- Sprite: one sprite sheet, played a row at a time.

Colours belong to the style; the user can't change them.

### Layered Styles

```json
{
  "id": "black",
  "name": "Black",
  "colors": {
    "fur": "#1A1A1A",
    "eyes": "#1A1A1A",
    "eye-white": "#FFFFFF"
  }
}
```

- Colour slots: `fur`, `eyes`, `eye-white`. The SVGs fill shapes with `var(--fur)` and so
  on; the app sets the style's colours on the root element. A style may leave some out.
- `--outline` is set by the app too ([Outline](#outline)).

### Sprite Styles

- A sprite style plays rows of sprite sheets (8 columns of 192 × 208 cells; V1 has 9 rows, V2
  adds `look-right` and `look-left`). `style.json` maps every act in `app/internal/act`
  to its own row or frames; a style that misses an act or repeats frames won't load.
- Each sheet's idle row fits `fit` units (default 44) with the feet on the ground line.
- Every act shows a pose that means that act. When the standard rows have no such pose,
  the style adds an `extra.webp` sheet: one row per act, named after it, listed in the
  sheet's `rows`, drawn at the scale of another sheet (`like`). Its cells can be bigger
  (`width`, `height`) so wide poses and marks above the head fit; they line up on the
  other sheet's centre and ground.
- A clip with `"prop": "own"` draws its own prop, dots, zzz or hearts; the view adds none.
- A clip whose act holds a prop in a paw gives that paw with `"paw"`: cell pixels, one
  point for every frame or one per frame. The prop's grip (the flag's pole, the bell's
  handle, the middle of the rest) goes on it. Without `"paw"` the prop sits by the body.
- A sprite's head is the top of the biggest shape in the frame. Dots go left of it, zzz
  and hearts above it, the speech bubble above the whole frame.
- The whole-body motion (fall, jump, squash, peek) stays, and each act adds a small move
  of its own. Layer motion, tints and steam don't apply.
- 月薪猫 (`monthly-salary-cat`) and Capoo (`capoo`) have no stated licence. Their
  `extra.webp` rows are generated from their own sheets (gpt-image-1).
- Clawd (`clawd`) is one sheet with a row per act, from a CC BY 4.0 pixel animation set;
  credit in its `NOTICE.md`.

### Props

- `assets/props/pixel` and `assets/props/flat` hold the props; a style picks a set with
  `"props"`. The view's `actProps` table says which act holds which prop and where.
- Props move with the body and fade in and out. A prop leaving a paw fades where it was
  held.
- The thought cloud floats up and right of the head, tail towards it.

### All Styles
- User styles: a folder in the user data directory (`styles/<folder>/`, the settings
  window shows the path). It is loaded only if it passes the layer contract check;
  otherwise the app shows what is wrong and keeps the current style. A user style with
  the id of a built-in one replaces it.

## Extension Art

Art an extension needs is Purrch's own and lives with the extension, not in the styles:
one SVG per extension in `app/assets/extensions/`, drawn with the same rules as the poses.

- The root names where it goes: `data-pose` (the pose), `data-anchor` (the layer id), and
  `data-front` to draw over the anchor's art instead of under it.
- Its `<g id>` groups are grafted into that layer of every style when the style loads, so
  they are layers like any other: outlined, tinted, hit-tested. A style without the
  anchor simply doesn't offer the extension.
- Coordinates are the anchor's: for the built-in styles, the pose's minus (8, 10).
- Colours are the extension's own, muted, never the fur's.
- `spinosaurus.svg`: `spino-sail` behind everything in `breathe` of `idle`, pivoted at its
  base (22.5, 32).

## Motion Rules

Values are in [BEHAVIORS.md](BEHAVIORS.md). Rules for implementing them, so nothing looks
stiff or breaks physics:

- Use the easing in BEHAVIORS. Gaze moves a fixed share of the remaining distance each
  frame. Pick up uses the segment chain. Do not swap in MyGo's spring presets; they feel
  different.
- Same feel at any refresh rate. The values in BEHAVIORS are per frame at 60 Hz. We apply them
  per elapsed time: a share `k` per 60 Hz frame becomes `1 − (1 − k)^(dt / 16.7 ms)`;
  velocities and dampings scale the same way. A 120 Hz screen then looks smoother, not
  faster.
- No teleporting. The cat's window and every layer move continuously. Only an explicit
  menu action ("move to centre") may jump, and it still animates (300 ms ease).
- Interruptions blend. When a new motion starts mid-way through another, it starts from
  the current positions and velocities, never from a reset pose.
- Momentum carries. Speed from a drag, walk or fall carries into the next motion and then
  decays; nothing starts or stops instantly except the typing paw press, which is meant
  to snap.
- Weight. Landings squash, starts and stops ease, the hanging body lags behind the
  head. Pose swaps keep shared layers where they are, so a swap never makes a part jump.
- Contact. Feet stay on the surface while walking or standing; the cat doesn't sink into
  or hover above edges.
- Cap the cursor distance before using it.
- Only request frames while something moves. Slow loops like breathing can use
  `AnimationFrameRate`.
- With `c.Preferences().ReduceMotion` on, keep gaze and typing; drop idle animation,
  steam, stretch, covering motion and wandering. Falls become a short fade to the landing
  spot. (Our addition; listed in [BEHAVIORS.md](BEHAVIORS.md#divergences).)
- Never get in the way. The click region follows the drawn cat, the cat moves off
  where the user is working, and the tray can always hide it.

## Behaviour Parameters

All thresholds and timings live in one `Tuning` struct in `behavior`, filled with the
values in [BEHAVIORS.md](BEHAVIORS.md). They are not user settings. Changing one is a
divergence and goes in BEHAVIORS.

## Settings Window

Keep it very small. Everyday actions are in the right-click menu; the
settings window only holds what can't go there.

One page, no tabs, no advanced section:

- Cat style: pick a style from a row of thumbnails
- Open at login
- Sound: on/off and volume
- AI agents: one switch per agent (installs or removes its hook), and "Remove All Hooks"
- Permissions: shown first, only when one is missing. The problem, numbered steps, and
  one button: Open System Settings on macOS, Copy Command (the `input` group) on Linux.
  Gone as soon as the permission is granted.

Not in settings:

- Behaviour values (timings, thresholds, springs). They are fixed in `Tuning`.
- Per-behaviour on/off switches. Reduce Motion is read from the system.
- Themes for the settings window itself.

Look:

- A fixed-size window, 420 px wide, as tall as the page: it never scrolls.
- From the top: the permission card when one is missing, the chosen cat large on a card,
  a row of small style tiles, then grouped cards (General, AI Agents) of label-left,
  control-right rows with thin dividers, then the user styles folder in small muted text.
- MyGo native controls. Follows light/dark mode and the accent colour from `c.Theme()`.
- Colours, radii and spacing come from the MyGo theme. Any colour of our own is defined
  once by name. Raw colour values only appear there and in the cat art.
