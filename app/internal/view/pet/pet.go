package pet

import (
	"log/slog"
	"math"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/ease"

	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/app/internal/style"
	"github.com/Pleasurecruise/purrch/app/internal/world"
)

const (
	marginLeft   = 64.0
	marginRight  = 18.0
	marginTop    = 68.0
	marginBottom = 100.0
	boxW, boxH   = 50.0, 50.0
	layoutW      = marginLeft + boxW + marginRight
	layoutH      = marginTop + boxH + marginBottom
	liftReach    = 140.0
)

const catLabel = "Purrch"

const headCentreY = 21.0

const moveDuration = 300 * time.Millisecond

// SetName shows the cat's name under it; empty hides it.
func (p *Pet) SetName(name string) { p.name = name }

// SetReminderButton shows or hides the reminder button beside the cat.
func (p *Pet) SetReminderButton(on bool) { p.reminderButton = on }

// New makes the view with the cat's feet at x, y on the desktop.
func New(opts Options, size, x, y float64) *Pet {
	p := &Pet{opts: opts, size: size}
	p.world = world.New(world.DefaultParams(), x, y, size, uint64(x*7919+y*104729))
	p.m.facing = behavior.Right
	p.snap.PressSide = behavior.Right
	return p
}

// SetStyle shows another style, with its overlay sets for heat and the
// break stretch.
func (p *Pet) SetStyle(set, heat, green *style.Set) {
	p.set, p.heat, p.green = set, heat, green
	p.hang = hangTable(set)
}

// SetSnapshot shows what behavior decided.
func (p *Pet) SetSnapshot(s behavior.Snapshot) {
	if s.Wander != p.snap.Wander {
		p.world.Wander()
	}
	p.snap = s
}

// SetCursor takes the latest cursor sample; known is false where the
// cursor can't be read outside the window (Wayland).
func (p *Pet) SetCursor(x, y float64, known bool) {
	p.cursorX, p.cursorY, p.cursorKnown = x, y, known
	if known {
		headY := p.world.Y - (p.ground()-headCentreY)*p.k()
		p.opts.Brain.Near((x-p.world.X)/p.size, (y-headY)/p.size)
	}
}

// SetSize changes the cat's width in px.
func (p *Pet) SetSize(px float64) {
	p.size = px
	p.world.SetCatWidth(px)
}

// SetDisplays and SetWindows rebuild the surfaces.
func (p *Pet) SetDisplays(d []world.Display) { p.displays = d }

// SetScene gives the world new surfaces.
func (p *Pet) SetScene(s world.Scene) { p.world.SetScene(s) }

// NeedsScene reports whether other windows' positions matter now.
func (p *Pet) NeedsScene() bool {
	return p.world.NeedsScene() || p.snap.Wander != 0 && p.world.Mode == world.Walking
}

// SetBadges shows plugin views next to the cat.
func (p *Pet) SetBadges(b []Badge) { p.badges = b }

// Feet returns where the cat stands, to save it.
func (p *Pet) Feet() (x, y float64) { return p.world.X, p.world.Y }

// MoveTo moves the cat somewhere over 300 ms, as "move to centre" does; it
// falls from there.
func (p *Pet) MoveTo(x, y float64) {
	p.moveFromX, p.moveFromY = p.world.X, p.world.Y
	p.moveToX, p.moveToY = x, y
	p.moveStart = time.Time{}
	p.moving = true
}

// GlobalClick reports a click anywhere on the desktop: a click through to
// the window under the cat makes it walk off.
func (p *Pet) GlobalClick(x, y float64) {
	if p.pressedOnCat {
		p.pressedOnCat = false
		return
	}
	cat := p.catRect()
	if x >= cat.X-cat.W/2 && x <= cat.X+cat.W*1.5 && y >= cat.Y && y <= cat.Y+cat.H+40 {
		p.world.WalkAway(x)
	}
	side := behavior.Right
	if x < p.world.X {
		side = behavior.Left
	}
	p.opts.Brain.GlobalClick(side)
}

func (p *Pet) k() float64 { return p.size / boxW }

func (p *Pet) catRect() struct{ X, Y, W, H float64 } {
	k := p.k()
	return struct{ X, Y, W, H float64 }{p.world.X - boxW/2*k, p.world.Y - boxH*k, boxW * k, boxH * k}
}

// View builds the cat's window content.
func (p *Pet) View(c *ui.Context) {
	now := c.Now()
	dt := now.Sub(p.last)
	if p.last.IsZero() || dt > 100*time.Millisecond {
		dt = time.Second / 60
	}
	p.last = now
	p.canvases.reset()
	moving := p.step(now, dt)
	pl := p.layout(now)
	p.placeWindow(pl)

	c.Root().Background(ui.Transparent)
	el := ui.Box(c.Key("cat")).Absolute().Fill().Label(catLabel)
	el.HitTest(func(x, y float32, r ui.Rect) bool { return p.hit(pl, float64(x), float64(y)) })
	el.HandleInput(func(ev ui.InputEvent) bool { return p.input(ev, now) })
	el.ContextMenu(func(m *ui.Menu) {
		if !p.snap.MenuBlocked && !p.dragging && p.opts.Menu != nil {
			p.opts.Menu(m)
		}
	})
	if !el.Hovered() && p.hovering {
		p.hovering = false
		p.opts.Brain.Pointer(0, 0, false)
	}
	f := compose(p.snap, &p.m, p.opts.Tuning, now)
	f.canvases = &p.canvases
	el.Draw(func(pt *ui.Painter, r ui.Rect) {
		p.canvases.reset()
		frame := compose(p.snap, &p.m, p.opts.Tuning, pt.Now())
		frame.canvases = &p.canvases
		p.paint(pt, frame, pl)
		if !moving && !frame.moving && p.m.idleWeight > 0 {
			pt.AnimationFrameRate(30)
		}
	})
	p.bubble(c, pl)
	p.badgeViews(c, pl)
	p.extras(c, pl)
	if moving || f.moving {
		c.AnimationFrame()
	}
}

func (p *Pet) step(now time.Time, dt time.Duration) bool {
	if b := p.snap.Bubble; b.Kind != p.m.bubble.Kind || b.Text != p.m.bubble.Text {
		p.m.bubble, p.m.bubbleSince = b, now
	}
	pl := p.layout(now)
	ex, ey := pl.at(boxW/2, 22)
	dx := p.cursorX - (float64(p.winRect.X) + float64(ex))
	dy := p.cursorY - (float64(p.winRect.Y) + float64(ey))
	if !p.cursorKnown {
		dx, dy = 1e9, 1e9
	}
	look := lookAll
	switch {
	case p.snap.Action == behavior.Stretch || p.m.held:
		look = lookNone
	case p.snap.Peek != behavior.NoSide:
		look = lookPupils
		if p.snap.Peek == behavior.Left {
			dx = -dx
		}
	case !p.cursorKnown:
		look = lookNone
	}
	if !p.cursorKnown {
		dx, dy = 0, 0
	}
	p.m.gaze = p.m.gaze.step(dx, dy, look, dt)
	moving := !p.m.gaze.settled(gazeTargets(dx, dy, look))

	target := 0.0
	if idleWanted(p.snap, &p.m, math.Hypot(dx, dy)) {
		target = 1
	}
	p.m.idleWeight = easeScalar(p.m.idleWeight, target, 0.08, dt)
	if math.Abs(p.m.idleWeight-target) < 0.005 {
		p.m.idleWeight = target
	} else {
		moving = true
	}

	if p.m.held {
		push := 0.0
		if p.dragging {
			push = p.world.X - p.lastDragX
			p.lastDragX = p.world.X
		} else {
			p.m.lift = easeScalar(p.m.lift, 0, releaseEase, dt)
			if room, hangs := p.liftRoom(); hangs {
				p.m.lift = math.Min(p.m.lift, room)
			} else {
				p.m.held, p.m.lift = false, 0
			}
		}
		p.m.chain.advance(dt, push)
		if !p.dragging && p.m.lift < 0.01 && p.m.chain.motion() < 0.15 {
			p.m.held, p.m.lift = false, 0
			p.m.chain = chain{}
		}
		moving = true
	}

	if p.armed && !p.dragging && !p.longPressed && now.Sub(p.downAt) >= p.opts.Tuning.LongPress {
		p.longPressed = true
		slog.Debug("long press")
		if p.offers(behavior.LaoWuMeow) {
			side := behavior.Right
			if p.downX < p.world.X {
				side = behavior.Left
			}
			p.opts.Brain.Extend(behavior.LaoWuMeow, side)
		}
	}
	if p.armed && !p.dragging && !p.longPressed {
		moving = true
	}

	if p.moving {
		if p.moveStart.IsZero() {
			p.moveStart = now
		}
		k := ease.CubicBezier(0.25, 0.1, 0.25, 1)(math.Min(1, float64(now.Sub(p.moveStart))/float64(moveDuration)))
		p.world.Place(p.moveFromX+(p.moveToX-p.moveFromX)*k, p.moveFromY+(p.moveToY-p.moveFromY)*k)
		if k >= 1 {
			p.moving = false
			p.world.Unfix()
		}
		moving = true
	}
	p.placeForPeek()
	p.world.Step(dt, p.cursorX, p.cursorY, p.cursorKnown)
	sx, sy := p.world.Squash()
	p.m.squash = vec{sx - 1, sy - 1}
	p.m.walkSpeed = p.world.Speed()
	p.m.walkPhase = p.world.Phase
	p.m.crouching = p.world.Crouching()
	p.m.airborne = p.world.Airborne()
	if p.world.Facing < 0 {
		p.m.facing = behavior.Left
	} else {
		p.m.facing = behavior.Right
	}
	if p.snap.Peek != behavior.NoSide && !p.snap.PeekExiting {
		p.m.facing = behavior.Right
		p.m.crouching = false
	}
	p.m.rising = p.world.Rising()
	p.reportWorld()
	p.m.stepAct(p.set, p.snap, now)
	if p.m.stepBalloon(p.set, dt) {
		moving = true
	}
	if p.m.stepProp(p.snap.Act, ownsProp(p.set, p.snap.Act), dt) {
		moving = true
	}
	if p.stepEffects(dt) {
		moving = true
	}
	return moving || p.world.Busy() || p.snap.Cover != behavior.NotCovering || p.snap.PeekExiting
}

func (p *Pet) paint(pt *ui.Painter, f frame, pl placement) {
	clock := time.Duration(pt.Now().UnixNano())
	if isSprite(p.set) {
		p.paintSprite(pt, f, pl)
	} else {
		pose := poseFor(p.set, f.pose)
		stand := 0.0
		if pose != nil {
			stand = p.stand(pose, f)
		}
		if pose != nil && p.m.balloon > 0 {
			b := pose.Bounds()
			withWhole(pt, pose, f, pl, stand, func() { drawBalloon(pt, pl, b, &p.m, clock) })
		}
		drawCat(pt, pose, f, pl, stand)
		if pose != nil {
			p.drawProp(pt, pose, f, pl, stand)
		}
		overlay(pt, poseFor(p.heat, f.pose), f, pl, stand, f.heat)
		overlay(pt, poseFor(p.green, f.pose), f, pl, stand, f.green)
		drawSteam(pt, pl, f.steam, clock)
	}
	fx := p.m.fx
	if f.hearts && !fx.ownHearts {
		drawHearts(pt, pl, clock, fx.hearts)
	}
	if f.zzz && !fx.ownZzz {
		drawZzz(pt, pl, clock, fx.zzz)
	}
	if f.dots && !fx.ownDots {
		drawDots(pt, pl, clock, fx.dots)
	}
}

func (p *Pet) reportWorld() {
	mode := p.world.Mode
	body := behavior.Body{
		Walking:   mode == world.Walking && p.m.walkSpeed > 0,
		Facing:    p.m.facing,
		Airborne:  p.m.airborne,
		Rising:    p.m.rising,
		Crouching: p.m.crouching,
	}
	if body != p.seen.body {
		p.seen.body = body
		p.opts.Brain.Body(body)
	}
	if p.world.Shifts != p.seen.shifts {
		p.seen.shifts = p.world.Shifts
		p.opts.Brain.FloorShifted()
	}
	if p.world.Losses != p.seen.losses {
		p.seen.losses = p.world.Losses
		p.opts.Brain.FloorLost()
	}
	if p.world.Landings != p.seen.landings {
		p.seen.landings = p.world.Landings
		p.opts.Brain.Landed(p.world.LastFall)
	}
	if p.world.Edges != p.seen.edges {
		p.seen.edges = p.world.Edges
		side := behavior.Right
		if p.world.EdgeSide < 0 {
			side = behavior.Left
		}
		p.opts.Brain.AtEdge(side)
	}
}
