// Package world gives the cat somewhere to stand. It builds surfaces from
// the displays, the Dock or taskbar and other windows, and moves the cat's
// feet on them: falls, landings, walks, climbs and leaps. It neither draws
// nor decides when to wander; behavior asks for a walk, the view draws it.
package world

import (
	"math"
	"math/rand/v2"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/ease"

	"github.com/Pleasurecruise/purrch/app/internal/desktop"
)

// BuildScene makes the surfaces: each work area's bottom (the Dock or
// taskbar top, or the screen bottom) and sides, and the top edges and sides
// of other windows, front to back, minus what windows in front cover.
// Full-screen windows and windows outside every work area count for
// nothing.
func BuildScene(displays []Display, windows []desktop.Rect) Scene {
	var s Scene
	for _, d := range displays {
		w := d.WorkArea
		s.Work = append(s.Work, w)
		s.Floors = append(s.Floors, Floor{Y: w.Y + w.H, X0: w.X, X1: w.X + w.W, Window: -1})
		s.Walls = append(s.Walls,
			Wall{X: w.X, Y0: w.Y, Y1: w.Y + w.H, Faces: 1, Window: -1},
			Wall{X: w.X + w.W, Y0: w.Y, Y1: w.Y + w.H, Faces: -1, Window: -1})
	}
	var front []desktop.Rect
	for _, r := range windows {
		if fullScreen(r, displays) || !inWork(r, s.Work) {
			continue
		}
		idx := len(s.Windows)
		s.Windows = append(s.Windows, r)
		for _, seg := range uncovered(r.X, r.X+r.W, r.Y, front) {
			s.Floors = append(s.Floors, Floor{Y: r.Y, X0: seg[0], X1: seg[1], Window: idx})
		}
		s.Walls = append(s.Walls,
			Wall{X: r.X, Y0: r.Y, Y1: r.Y + r.H, Faces: -1, Window: idx},
			Wall{X: r.X + r.W, Y0: r.Y, Y1: r.Y + r.H, Faces: 1, Window: idx})
		front = append(front, r)
	}
	return s
}

func fullScreen(r desktop.Rect, displays []Display) bool {
	for _, d := range displays {
		b := d.Bounds
		if r.X <= b.X+1 && r.Y <= b.Y+1 && r.X+r.W >= b.X+b.W-1 && r.Y+r.H >= b.Y+b.H-1 {
			return true
		}
	}
	return false
}

func inWork(r desktop.Rect, work []desktop.Rect) bool {
	for _, w := range work {
		if r.Y >= w.Y && r.Y < w.Y+w.H && r.X+r.W > w.X && r.X < w.X+w.W {
			return true
		}
	}
	return false
}

func uncovered(x0, x1, y float64, front []desktop.Rect) [][2]float64 {
	segs := [][2]float64{{x0, x1}}
	for _, f := range front {
		if y < f.Y || y > f.Y+f.H {
			continue
		}
		var next [][2]float64
		for _, s := range segs {
			if f.X+f.W <= s[0] || f.X >= s[1] {
				next = append(next, s)
				continue
			}
			if f.X > s[0] {
				next = append(next, [2]float64{s[0], f.X})
			}
			if f.X+f.W < s[1] {
				next = append(next, [2]float64{f.X + f.W, s[1]})
			}
		}
		segs = next
	}
	return segs
}

// World moves the cat's feet: the bottom centre of the cat, in DIPs.
type World struct {
	P     Params
	scene Scene
	rng   *rand.Rand

	X, Y     float64
	VX, VY   float64
	Mode     Mode
	floor    Floor
	fellFrom float64

	Facing   float64
	walkDir  float64
	walkLeft float64 // px still to walk
	speed    float64 // share of walk speed, 0 to 1
	Phase    float64 // gait cycle, 0 to 1
	turning  time.Duration
	squashAt time.Duration // time since the landing squash started; <0 none
	clock    time.Duration
	carry    time.Duration // time not yet stepped
	crouch   time.Duration
	leapTo   Floor
	jumpTo   *Floor
	jumpX    float64
	half     float64 // half the cat's width, px

	Landings int
	LastFall float64
	Edges    int
	EdgeSide float64
	Shifts   int
	Losses   int
}

// New makes a world with the cat's feet at x, y.
func New(p Params, x, y, catWidth float64, seed uint64) *World {
	return &World{
		P: p, X: x, Y: y, fellFrom: y, Facing: 1, Mode: Falling, squashAt: -1, half: catWidth / 2,
		rng: rand.New(rand.NewPCG(seed, seed+1)),
	}
}

// SetCatWidth follows a size change.
func (w *World) SetCatWidth(px float64) { w.half = px / 2 }

// Scene returns the current surfaces.
func (w *World) Scene() Scene { return w.scene }

// SetScene replaces the surfaces. A cat on a window that moved rides it;
// one whose surface is gone falls.
func (w *World) SetScene(s Scene) {
	w.scene = s
	if w.Mode != Resting && w.Mode != Walking {
		return
	}
	if f, ok := w.floorAt(w.X, w.Y); ok {
		if f.Window >= 0 && f.Window == w.floor.Window && (f.X0 != w.floor.X0 || f.Y != w.floor.Y) {
			w.Shifts++
		}
		w.floor = f
		w.Y = f.Y
		return
	}
	w.Losses++
	w.fall()
}

func (w *World) floorAt(x, y float64) (Floor, bool) {
	for _, f := range w.scene.Floors {
		if math.Abs(f.Y-y) <= w.P.SurfaceLevel && x >= f.X0 && x <= f.X1 {
			return f, true
		}
	}
	return Floor{}, false
}

// FloorBelow is the nearest floor at or under x, y.
func (w *World) FloorBelow(x, y float64) (Floor, bool) {
	best, found := Floor{}, false
	for _, f := range w.scene.Floors {
		if x >= f.X0 && x <= f.X1 && f.Y >= y-w.P.SurfaceLevel && (!found || f.Y < best.Y) {
			best, found = f, true
		}
	}
	return best, found
}

func (w *World) fall() {
	w.Mode = Falling
	w.fellFrom = w.Y
	w.speed = 0
}

// Hold puts the feet where the pointer carries them.
func (w *World) Hold(x, y float64) {
	w.Mode = Held
	w.X, w.Y = x, y
	w.speed = 0
}

// Release drops the cat with the drag's horizontal speed (px/s).
func (w *World) Release(vx float64) {
	w.VX, w.VY = vx, 0
	w.fall()
}

// Place fixes the feet where the view puts them (peek, covering motion).
func (w *World) Place(x, y float64) {
	w.Mode = Fixed
	w.X, w.Y = x, y
	w.speed = 0
}

// Unfix lets a placed cat fall to the surface below.
func (w *World) Unfix() {
	if w.Mode == Fixed {
		w.fall()
	}
}

// Wander starts a walk along the current surface, if standing.
func (w *World) Wander() {
	if w.Mode != Resting {
		return
	}
	w.walkDir = w.Facing
	if w.rng.Float64() < 0.5 {
		w.walkDir = -w.Facing
	}
	w.walkLeft = 80 + w.rng.Float64()*320
	w.jumpTo = nil
	if f, x, ok := w.jumpTarget(); ok && w.rng.Float64() < w.P.JumpChance {
		w.jumpTo, w.jumpX = &f, x
		w.walkDir = 1
		if x < w.X {
			w.walkDir = -1
		}
		w.walkLeft = math.Abs(x-w.X) + w.half
	}
	w.Mode = Walking
	if w.walkDir != w.Facing {
		w.turning = w.P.TurnTime
	}
}

func (w *World) jumpTarget() (Floor, float64, bool) {
	best, bx, found := Floor{}, 0.0, false
	for _, f := range w.scene.Floors {
		if f.Y > w.Y-40 || f.Y < w.Y-w.half*2*w.P.JumpUp || f.X1-f.X0 < w.half*3 {
			continue
		}
		x := math.Max(f.X0+w.half*1.5, math.Min(w.X, f.X1-w.half*1.5))
		if math.Abs(x-w.X) > 300 || x < w.floor.X0+w.half || x > w.floor.X1-w.half {
			continue
		}
		if !found || math.Abs(x-w.X) < math.Abs(bx-w.X) {
			best, bx, found = f, x, true
		}
	}
	return best, bx, found
}

// WalkAway walks off a point the user clicked through to.
func (w *World) WalkAway(x float64) {
	if w.Mode != Resting && w.Mode != Walking {
		return
	}
	w.walkDir = 1
	if x > w.X {
		w.walkDir = -1
	}
	w.walkLeft = w.half*2 + 40
	if w.Mode == Resting {
		w.Mode = Walking
	}
	if w.walkDir != w.Facing {
		w.turning = w.P.TurnTime
	}
}

// Squash is the landing or turning squash now, as scales.
func (w *World) Squash() (sx, sy float64) {
	sx, sy = 1, 1
	if w.squashAt >= 0 {
		in, out := w.P.SquashIn, w.P.SquashOut
		var k float64
		switch t := w.squashAt; {
		case t < in:
			k = float64(t) / float64(in)
		case t < in+out:
			k = 1 - ease.Settle(float64(t-in)/float64(out))
		}
		sx, sy = 1+(w.P.SquashX-1)*k, 1+(w.P.SquashY-1)*k
	}
	if w.turning > 0 {
		half := w.P.TurnTime / 2
		k := 1 - math.Abs(float64(w.turning-half))/float64(half)
		sx *= 1 + (w.P.TurnSquash-1)*k
	}
	return sx, sy
}

// Speed is the walk speed as a share of full speed, for the gait.
func (w *World) Speed() float64 { return w.speed }

// Airborne reports a fall or leap.
func (w *World) Airborne() bool { return w.Mode == Falling || w.Mode == Leaping }

// Rising reports the way up of a leap to a higher surface.
func (w *World) Rising() bool {
	return w.Mode == Leaping && w.crouch <= 0 && w.VY < 0 && w.leapTo.Y < w.fellFrom-w.P.RiseMin
}

// Crouching reports the crouch before a leap.
func (w *World) Crouching() bool { return w.Mode == Leaping && w.crouch > 0 }

// Busy reports whether the feet move on their own, so frames must go on.
func (w *World) Busy() bool {
	return w.Mode == Falling || w.Mode == Walking || w.Mode == Leaping ||
		w.squashAt >= 0 || w.turning > 0
}

// NeedsScene reports whether other windows matter now: on, or falling
// toward, a window, or walking.
func (w *World) NeedsScene() bool {
	return w.Mode == Held || w.Mode == Falling || w.Mode == Walking || w.Mode == Leaping ||
		(w.Mode == Resting && w.floor.Window >= 0)
}
