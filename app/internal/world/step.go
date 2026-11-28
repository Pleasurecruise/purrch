package world

import (
	"math"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/desktop"
)

const physicsStep = time.Second / 120

// Step advances the feet by dt. cursorX, cursorY is the cursor on the
// desktop; known is false where it can't be read (Wayland).
func (w *World) Step(dt time.Duration, cursorX, cursorY float64, known bool) {
	w.carry += dt
	for w.carry >= physicsStep {
		d := physicsStep
		w.carry -= d
		w.clock += d
		if w.squashAt >= 0 {
			w.squashAt += d
			if w.squashAt >= w.P.SquashIn+w.P.SquashOut {
				w.squashAt = -1
			}
		}
		switch w.Mode {
		case Falling, Leaping:
			w.stepAir(d)
		case Walking:
			w.stepWalk(d, cursorX, cursorY, known)
		}
	}
}

func (w *World) stepAir(d time.Duration) {
	if w.crouch > 0 {
		w.crouch -= d
		return
	}
	s := d.Seconds()
	prevY := w.Y
	w.VY = math.Min(w.VY+w.P.Gravity*s, w.P.MaxFall)
	if w.Mode == Falling {
		w.VX *= math.Pow(w.P.DriftDecay, float64(d)/float64(time.Second/60))
	}
	w.X += w.VX * s
	w.Y += w.VY * s
	w.keepOnScreen()
	if w.VY < 0 {
		return
	}
	if w.Mode == Leaping {
		f := w.leapTo
		if prevY <= f.Y+w.P.SurfaceLevel && w.Y >= f.Y && w.X >= f.X0 && w.X <= f.X1 {
			w.land(f)
			return
		}
	}
	for _, f := range w.scene.Floors {
		if w.X >= f.X0 && w.X <= f.X1 && prevY <= f.Y+w.P.SurfaceLevel && w.Y >= f.Y {
			w.land(f)
			return
		}
	}
	if wa, ok := w.nearestWork(); ok && w.Y >= wa.Y+wa.H {
		w.land(Floor{Y: wa.Y + wa.H, X0: wa.X, X1: wa.X + wa.W, Window: -1})
	}
}

func (w *World) land(f Floor) {
	if w.Y-w.fellFrom >= w.P.MinSquash || w.Mode == Leaping {
		w.squashAt = 0
	}
	w.Landings++
	w.LastFall = f.Y - w.fellFrom
	w.Y = f.Y
	w.floor = f
	w.VX, w.VY = 0, 0
	w.Mode = Resting
	if w.walkLeft > 0 {
		w.Mode = Walking
	}
}

func (w *World) keepOnScreen() {
	wa, ok := w.nearestWork()
	if !ok {
		return
	}
	lo, hi := wa.X+w.half, wa.X+wa.W-w.half
	if w.X < lo {
		w.X, w.VX = lo, 0
	} else if w.X > hi {
		w.X, w.VX = hi, 0
	}
}

func (w *World) nearestWork() (r desktop.Rect, ok bool) {
	best := math.Inf(1)
	for _, a := range w.scene.Work {
		if d := a.Distance(w.X, w.Y); d < best {
			best, ok = d, true
			r = a
		}
	}
	return r, ok
}

func (w *World) ramp(d time.Duration, target float64) {
	step := float64(d) / float64(w.P.WalkRamp)
	if w.speed < target {
		w.speed = math.Min(target, w.speed+step)
	} else {
		w.speed = math.Max(target, w.speed-step)
	}
}

func (w *World) stepWalk(d time.Duration, cx, cy float64, known bool) {
	if w.walkDir != w.Facing || w.turning > 0 {
		w.ramp(d, 0)
		if w.speed > 0 {
			return
		}
		half := w.P.TurnTime / 2
		before := w.turning
		w.turning -= d
		if before > half && w.turning <= half {
			w.Facing = w.walkDir
		}
		if w.turning <= 0 {
			w.turning = 0
			w.Facing = w.walkDir
		}
		return
	}
	if w.jumpTo != nil && math.Abs(w.X-w.jumpX) <= 2 {
		f := *w.jumpTo
		w.jumpTo = nil
		w.leapAt(f, w.jumpX+w.Facing*w.half)
		return
	}
	target := 1.0
	brake := w.P.WalkSpeed * w.P.WalkRamp.Seconds() / 2
	ahead := w.X + w.Facing*brake
	if w.walkLeft <= brake {
		target = 0
	}
	if known && w.cursorAhead(cx, cy) {
		target, w.walkLeft = 0, 0
	}
	end := w.floor.X1
	if w.Facing < 0 {
		end = w.floor.X0
	}
	atEnd := (w.Facing > 0 && ahead >= end) || (w.Facing < 0 && ahead <= end)
	w.ramp(d, target)
	move := w.Facing * w.speed * w.P.WalkSpeed * d.Seconds()
	front := w.X + w.Facing*w.half
	w.X += move
	if f, ok := w.topBetween(front, front+move); ok && w.rng.Float64() < w.P.SideJumpChance {
		w.leapAt(f, w.X+w.Facing*w.half*1.5)
		return
	}
	w.walkLeft -= math.Abs(move)
	w.Phase = math.Mod(w.Phase+w.speed*float64(d)/float64(w.P.StepCycle), 1)
	if (w.Facing > 0 && w.X >= end) || (w.Facing < 0 && w.X <= end) {
		w.X = end
		w.reachedEnd()
		return
	}
	if atEnd && target > 0 {
		if !w.canLeave() {
			w.walkLeft = math.Min(w.walkLeft, math.Abs(end-w.X))
		}
	}
	if w.speed == 0 && target == 0 {
		w.Mode, w.walkLeft = Resting, 0
	}
}

func (w *World) cursorAhead(cx, cy float64) bool {
	front := w.X + w.Facing*w.half
	gap := (cx - front) * w.Facing
	return gap >= -w.half && gap <= w.P.CursorStop && cy <= w.Y && cy >= w.Y-w.half*2.4
}

func (w *World) canLeave() bool {
	_, leap := w.leapTarget()
	_, up := w.topAhead()
	return leap || up
}

func (w *World) reachedEnd() {
	if f, ok := w.leapTarget(); ok {
		w.leap(f)
		return
	}
	if f, ok := w.topAhead(); ok && w.rng.Float64() < w.P.SideJumpChance {
		w.leapAt(f, w.X+w.Facing*w.half*1.5)
		return
	}
	if w.floor.Window >= 0 {
		if _, ok := w.FloorBelow(w.X+w.Facing*w.half*1.5, w.Y+1); ok && w.rng.Float64() < w.P.DropChance {
			w.VX, w.VY = w.Facing*90, -140
			w.fellFrom = w.Y
			w.Mode, w.walkLeft, w.speed = Falling, 0, 0
			return
		}
		w.Mode, w.walkLeft, w.speed = Resting, 0, 0
		w.Edges++
		w.EdgeSide = w.Facing
		return
	}
	w.walkDir = -w.Facing
	w.turning = w.P.TurnTime
	w.walkLeft = math.Max(w.walkLeft, 60)
}

func (w *World) leapTarget() (Floor, bool) {
	edge := w.floor.X1
	if w.Facing < 0 {
		edge = w.floor.X0
	}
	best, found, bestGap := Floor{}, false, math.Inf(1)
	for _, f := range w.scene.Floors {
		if f == w.floor || f.Y < w.Y-w.P.LeapUp || f.Y > w.Y+w.P.LeapUp*3 {
			continue
		}
		near := f.X0
		if w.Facing < 0 {
			near = f.X1
		}
		gap := (near - edge) * w.Facing
		if gap < -w.half || gap > w.P.LeapAcross {
			continue
		}
		if f.X1-f.X0 < w.half*2 {
			continue
		}
		if gap < bestGap {
			best, found, bestGap = f, true, gap
		}
	}
	return best, found
}

func (w *World) leap(f Floor) {
	x1 := f.X0 + w.half
	if w.Facing < 0 {
		x1 = f.X1 - w.half
	}
	w.leapAt(f, x1)
}

func (w *World) leapAt(f Floor, x1 float64) {
	w.crouch = w.P.Crouch
	g := w.P.Gravity
	rise := math.Max(0, w.Y-f.Y) + 30
	vy := -math.Sqrt(2 * g * rise)
	t := -vy/g + math.Sqrt(2*math.Max(1, rise-(w.Y-f.Y))/g)
	w.VX, w.VY = (x1-w.X)/t, vy
	w.leapTo = f
	w.fellFrom = w.Y
	w.Mode = Leaping
	w.speed = 0
}

func (w *World) topAhead() (Floor, bool) {
	front := w.X + w.Facing*w.half
	return w.topBetween(front-w.Facing*2, front+w.Facing*(w.half+2))
}

func (w *World) topBetween(from, to float64) (Floor, bool) {
	for _, wall := range w.scene.Walls {
		if wall.Window < 0 || wall.Faces != -w.Facing || wall.Window == w.floor.Window {
			continue
		}
		if (wall.X-from)*w.Facing < 0 || (wall.X-to)*w.Facing > 0 {
			continue
		}
		if wall.Y0 >= w.Y-w.half || wall.Y0 < w.Y-w.half*2*w.P.JumpUp || wall.Y1 < w.Y-w.half*2 {
			continue
		}
		if f, ok := w.floorAt(wall.X+w.Facing*w.half*1.5, wall.Y0); ok {
			return f, true
		}
	}
	return Floor{}, false
}
