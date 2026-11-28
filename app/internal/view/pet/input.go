package pet

import (
	"log/slog"
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/internal/behavior"
)

func (p *Pet) input(ev ui.InputEvent, now time.Time) bool {
	sx := float64(p.winRect.X) + float64(ev.X)
	sy := float64(p.winRect.Y) + float64(ev.Y)
	if p.opts.Cursor != nil && (ev.Kind == ui.InputPointerDown || p.armed) {
		if cx, cy, ok := p.opts.Cursor(); ok {
			sx, sy = cx, cy
		}
	}
	switch ev.Kind {
	case ui.InputPointerDown:
		if ev.Button != 0 {
			return false
		}
		p.pressedOnCat = true
		p.armed = true
		p.downAt, p.longPressed = now, false
		p.downX, p.downY = sx, sy
		p.feetX0, p.feetY0 = p.world.X, p.world.Y
		return true
	case ui.InputPointerMove:
		if ev.Button == 0 && p.armed {
			p.drag(sx, sy, now)
			return true
		}
		pl := p.layout(now)
		nx := (float64(ev.X) - pl.originX) / (boxW * pl.k)
		ny := (float64(ev.Y) - pl.originY) / (boxH * pl.k)
		p.hovering = true
		p.opts.Brain.Pointer(nx, ny, true)
		return true
	case ui.InputPointerUp:
		if !p.armed {
			return false
		}
		p.armed = false
		if ev.Canceled {
			if p.dragging {
				p.drop(sx)
			}
			return true
		}
		slog.Debug("release", "clicks", ev.Clicks, "dragging", p.dragging, "longPress", p.longPressed)
		switch {
		case p.dragging:
			p.drop(sx)
		case p.longPressed:
		case ev.Clicks >= 2 && p.offers(behavior.Spinosaurus):
			p.opts.Brain.Extend(behavior.Spinosaurus, behavior.NoSide)
		default:
			p.opts.Brain.Clicked()
		}
		return true
	}
	return false
}

func (p *Pet) drag(sx, sy float64, now time.Time) {
	if !p.dragging {
		if math.Hypot(sx-p.downX, sy-p.downY) <= p.opts.Tuning.DragStart {
			return
		}
		p.dragging = true
		p.m.rise = 0
		slog.Debug("drag start", "x", sx, "y", sy)
		if p.snap.Action == behavior.Jump {
			jy, _ := jumpOffset(jumpTime(now.Sub(p.snap.ActionSince), p.snap.ActionRuns, p.opts.Tuning))
			p.feetY0 += jy
			p.snap.Action = behavior.NoAction
		}
		p.lastDragX = p.world.X
		p.lastDragAt = now
		p.dragTurns, p.shaken = p.dragTurns[:0], false
		p.opts.Brain.DragStarted()
	}
	x, y := p.feetX0+sx-p.downX, p.feetY0+sy-p.downY
	if dt := now.Sub(p.lastDragAt); dt > 0 {
		v := 0.7*p.dragVX + 0.3*(x-p.world.X)/dt.Seconds()
		p.noteTurn(v, now)
		p.dragVX = v
	}
	p.lastDragAt = now
	p.world.Hold(x, y)
	p.m.rise = math.Max(p.m.rise, math.Min(1, math.Max(0, (p.downY-sy)/liftReach)))
	room, hangs := p.liftRoom()
	p.m.held = hangs
	p.m.lift = 0
	if hangs {
		p.m.lift = math.Min(p.m.rise, room)
	}
}

func (p *Pet) drop(sx float64) {
	p.dragging = false
	side := behavior.NoSide
	if d, ok := p.displayOf(p.world.X, p.world.Y); ok {
		left := p.world.X - p.size/2
		right := p.world.X + p.size/2
		switch {
		case p.opts.Tuning.PeekOverhangReached(d.Bounds.X-left, p.size):
			side = behavior.Left
		case p.opts.Tuning.PeekOverhangReached(right-(d.Bounds.X+d.Bounds.W), p.size):
			side = behavior.Right
		}
	}
	if p.m.lift == 0 {
		p.m.held = false
	}
	if side == behavior.NoSide {
		if p.shaken {
			p.opts.Brain.Shaken()
		}
		if math.Abs(p.dragVX) >= p.opts.Tuning.FlingSpeed {
			p.opts.Brain.Flung()
		}
	}
	p.opts.Brain.DragEnded(side)
	if side == behavior.NoSide {
		p.world.Release(p.dragVX)
	}
	p.dragVX = 0
}

func (p *Pet) noteTurn(v float64, now time.Time) {
	t := p.opts.Tuning
	if math.Abs(v) < t.DragShakeSpeed || math.Signbit(v) == math.Signbit(p.dragVX) || math.Abs(p.dragVX) < t.DragShakeSpeed {
		return
	}
	kept := p.dragTurns[:0]
	for _, at := range p.dragTurns {
		if now.Sub(at) < t.DragShakeWithin {
			kept = append(kept, at)
		}
	}
	p.dragTurns = append(kept, now)
	if len(p.dragTurns) >= t.DragShakeTurns {
		p.shaken = true
	}
}

func (p *Pet) offers(e behavior.Extension) bool {
	art, needs := behavior.ExtensionArt[e]
	return !needs || p.set != nil && p.set.Style.HasExtension(art)
}
