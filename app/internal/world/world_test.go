package world

import (
	"math"
	"testing"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/desktop"
)

var screen = Display{
	Bounds:   desktop.Rect{X: 0, Y: 0, W: 1440, H: 900},
	WorkArea: desktop.Rect{X: 0, Y: 25, W: 1440, H: 805},
}

func newWorld(x, y float64, windows ...desktop.Rect) *World {
	w := New(DefaultParams(), x, y, 100, 1)
	w.SetScene(BuildScene([]Display{screen}, windows))
	return w
}

func run(w *World, d time.Duration, frame time.Duration) {
	for d > 0 {
		w.Step(min(d, frame), -1000, -1000, false)
		d -= frame
	}
}

func TestWindowDrop(t *testing.T) {
	win := desktop.Rect{X: 300, Y: 400, W: 600, H: 300}
	w := newWorld(500, 100, win)
	run(w, 2*time.Second, time.Second/60)
	if w.Mode != Resting || w.Y != 400 {
		t.Fatalf("mode %v at y %v, want resting on 400", w.Mode, w.Y)
	}
	w.SetScene(BuildScene([]Display{screen}, nil))
	if w.Mode != Falling {
		t.Fatal("did not fall when the window closed")
	}
	run(w, 2*time.Second, time.Second/60)
	if w.Y != 830 {
		t.Errorf("landed at %v, want the Dock top 830", w.Y)
	}
}

func TestHeldScene(t *testing.T) {
	w := newWorld(500, 830)
	run(w, time.Second, time.Second/60)
	if w.NeedsScene() {
		t.Fatal("resting on the Dock asks for windows")
	}
	w.Hold(500, 300)
	if !w.NeedsScene() {
		t.Error("a held cat doesn't ask for windows, so a drop misses the window under it")
	}
}

func TestMovedWindow(t *testing.T) {
	win := desktop.Rect{X: 300, Y: 400, W: 600, H: 300}
	w := newWorld(500, 400, win)
	run(w, 100*time.Millisecond, time.Second/60)
	slid := win
	slid.X += 50
	w.SetScene(BuildScene([]Display{screen}, []desktop.Rect{slid}))
	if w.X != 500 || w.Y != 400 || w.Mode != Resting || w.Shifts != 1 {
		t.Errorf("window slid under the cat: at %v,%v mode %v shifts %d, want still at 500,400, one shift", w.X, w.Y, w.Mode, w.Shifts)
	}
	raised := slid
	raised.Y -= 30
	w.SetScene(BuildScene([]Display{screen}, []desktop.Rect{raised}))
	if w.X != 500 || w.Y != 400 || w.Mode != Falling || w.Losses != 1 {
		t.Fatalf("window raised: at %v,%v mode %v losses %d, want falling from where it was", w.X, w.Y, w.Mode, w.Losses)
	}
	prev := w.Y
	for range 120 {
		w.Step(time.Second/60, -1000, -1000, false)
		if w.Y < prev {
			t.Fatal("moved up while falling")
		}
		if d := w.Y - prev; d > 1800.0/60+1 {
			t.Fatalf("jumped %v px in one frame", d)
		}
		prev = w.Y
	}
	if w.Y != 830 {
		t.Errorf("landed at %v, want the Dock", w.Y)
	}
}

func TestFallFrameRate(t *testing.T) {
	ys := map[int]float64{}
	for _, hz := range []int{60, 120, 144} {
		w := newWorld(500, 100)
		run(w, 300*time.Millisecond, time.Second/time.Duration(hz))
		ys[hz] = w.Y
	}
	if math.Abs(ys[60]-ys[120]) > 0.1 || math.Abs(ys[60]-ys[144]) > 0.1 {
		t.Errorf("positions differ by refresh rate: %v", ys)
	}
}

func TestLandingSquash(t *testing.T) {
	w := newWorld(500, 500)
	run(w, time.Second, time.Second/60)
	if _, sy := w.Squash(); sy != 1 {
		t.Logf("squash %v", sy)
	}
	w2 := newWorld(500, 820)
	run(w2, 50*time.Millisecond, time.Second/60)
	if w2.squashAt >= 0 {
		t.Error("a 10 px fall squashed")
	}
	w3 := newWorld(500, 700)
	for w3.Mode == Falling {
		w3.Step(time.Second/120, 0, 0, false)
	}
	w3.Step(80*time.Millisecond, 0, 0, false)
	if sx, sy := w3.Squash(); math.Abs(sx-1.08) > 0.01 || math.Abs(sy-0.9) > 0.01 {
		t.Errorf("squash at 80 ms = %v, %v, want 1.08, 0.9", sx, sy)
	}
}

func TestWalkTurn(t *testing.T) {
	w := newWorld(1300, 830)
	run(w, 100*time.Millisecond, time.Second/60)
	w.Facing = 1
	w.Mode, w.walkDir, w.walkLeft = Walking, 1, 1000
	run(w, 4*time.Second, time.Second/60)
	if w.X > 1440-50+0.01 {
		t.Errorf("walked off the work area to %v", w.X)
	}
	if w.Facing != -1 {
		t.Errorf("didn't turn back at the screen edge: facing %v mode %v", w.Facing, w.Mode)
	}
}

func TestWalkCursorStop(t *testing.T) {
	w := newWorld(400, 830)
	run(w, 100*time.Millisecond, time.Second/60)
	w.Facing = 1
	w.Mode, w.walkDir, w.walkLeft = Walking, 1, 1000
	for range 600 {
		w.Step(time.Second/60, 600, 800, true)
	}
	front := w.X + 50
	if gap := 600 - front; gap < 0 || gap > 40+1 {
		t.Errorf("stopped %v px from the cursor", gap)
	}
	if w.Mode != Resting {
		t.Errorf("mode %v", w.Mode)
	}
}

func TestWalkRamp(t *testing.T) {
	w := newWorld(400, 830)
	run(w, 100*time.Millisecond, time.Second/60)
	w.Facing = 1
	w.Mode, w.walkDir, w.walkLeft = Walking, 1, 1000
	w.Step(100*time.Millisecond, 0, 0, false)
	if math.Abs(w.Speed()-0.5) > 0.01 {
		t.Errorf("speed after 100 ms %v, want half", w.Speed())
	}
	x := w.X
	w.Step(time.Second, 0, 0, false)
	if d := w.X - x; d < 55 || d > 60.01 {
		t.Errorf("walked %v px in a second at full speed", d)
	}
}

func TestLeap(t *testing.T) {
	a := desktop.Rect{X: 100, Y: 500, W: 300, H: 200}
	b := desktop.Rect{X: 480, Y: 460, W: 300, H: 200}
	w := newWorld(300, 500, a, b)
	run(w, 50*time.Millisecond, time.Second/60)
	w.Facing = 1
	w.Mode, w.walkDir, w.walkLeft = Walking, 1, 1000
	for range 600 {
		w.Step(time.Second/60, 0, 0, false)
		if w.Mode == Leaping {
			break
		}
	}
	if w.Mode != Leaping {
		t.Fatalf("no leap, mode %v at %v", w.Mode, w.X)
	}
	run(w, 2*time.Second, time.Second/60)
	if w.Y != 460 || w.X < 480 {
		t.Errorf("landed at %v,%v, want on the second window", w.X, w.Y)
	}
}

func TestFullScreenWindows(t *testing.T) {
	s := BuildScene([]Display{screen}, []desktop.Rect{screen.Bounds})
	if len(s.Windows) != 0 {
		t.Error("full-screen window became a surface")
	}
}

func TestCoveredTops(t *testing.T) {
	front := desktop.Rect{X: 200, Y: 300, W: 200, H: 400}
	back := desktop.Rect{X: 100, Y: 400, W: 600, H: 300}
	s := BuildScene([]Display{screen}, []desktop.Rect{front, back})
	for _, f := range s.Floors {
		if f.Window == 1 && f.X0 < 400 && f.X1 > 200 {
			t.Errorf("covered part of a top is a floor: %+v", f)
		}
	}
}

func TestWindowEdge(t *testing.T) {
	win := desktop.Rect{X: 300, Y: 400, W: 400, H: 200}
	dropped, stopped := 0, 0
	for seed := range uint64(20) {
		w := New(DefaultParams(), 500, 400, 100, seed)
		w.SetScene(BuildScene([]Display{screen}, []desktop.Rect{win}))
		run(w, 50*time.Millisecond, time.Second/60)
		w.Facing = 1
		w.Mode, w.walkDir, w.walkLeft = Walking, 1, 1000
		edges := w.Edges
		run(w, 6*time.Second, time.Second/60)
		switch {
		case w.Edges > edges:
			stopped++
			if w.Mode != Resting || w.EdgeSide != 1 {
				t.Fatalf("stopped at the edge in mode %v facing %v", w.Mode, w.EdgeSide)
			}
		case w.Y == 830:
			dropped++
			if w.LastFall < 400 {
				t.Errorf("dropped %v px to the Dock, want 430", w.LastFall)
			}
		default:
			t.Fatalf("seed %d: at %v,%v in mode %v", seed, w.X, w.Y, w.Mode)
		}
	}
	if dropped == 0 || stopped == 0 {
		t.Errorf("%d drops and %d stops at the window edge, want some of each", dropped, stopped)
	}
}

func TestJumpUp(t *testing.T) {
	win := desktop.Rect{X: 300, Y: 700, W: 400, H: 60}
	jumped := false
	for seed := range uint64(20) {
		w := New(DefaultParams(), 450, 830, 100, seed)
		w.SetScene(BuildScene([]Display{screen}, []desktop.Rect{win}))
		run(w, 50*time.Millisecond, time.Second/60)
		w.Wander()
		run(w, 8*time.Second, time.Second/60)
		if w.Y == 700 {
			jumped = true
			if w.X < 300 || w.X > 700 {
				t.Errorf("landed off the window at %v", w.X)
			}
		}
	}
	if !jumped {
		t.Error("never jumped onto a window 130 px above")
	}
}

func TestSideJump(t *testing.T) {
	win := desktop.Rect{X: 600, Y: 720, W: 400, H: 80}
	jumped, passed := 0, 0
	for seed := range uint64(20) {
		w := New(DefaultParams(), 400, 830, 100, seed)
		w.SetScene(BuildScene([]Display{screen}, []desktop.Rect{win}))
		run(w, 50*time.Millisecond, time.Second/60)
		w.Facing = 1
		w.Mode, w.walkDir, w.walkLeft = Walking, 1, 400
		px, py := w.X, w.Y
		crouched := false
		for range 8 * 60 {
			w.Step(time.Second/60, -1000, -1000, false)
			crouched = crouched || w.Crouching()
			if d := math.Hypot(w.X-px, w.Y-py); d > 1800.0/60+1 {
				t.Fatalf("seed %d: moved %v px in one frame in mode %v", seed, d, w.Mode)
			}
			px, py = w.X, w.Y
		}
		if w.Y == 720 {
			jumped++
			if !crouched || w.X < 600 || w.X > 1000 {
				t.Errorf("seed %d: on the top at %v, crouched %v", seed, w.X, crouched)
			}
		} else {
			passed++
		}
	}
	if jumped == 0 || passed == 0 {
		t.Errorf("%d jumps and %d walks past the window side, want some of each", jumped, passed)
	}
}

func TestJumpReach(t *testing.T) {
	win := desktop.Rect{X: 300, Y: 600, W: 400, H: 200}
	for seed := range uint64(20) {
		w := New(DefaultParams(), 450, 830, 100, seed)
		w.SetScene(BuildScene([]Display{screen}, []desktop.Rect{win}))
		run(w, 50*time.Millisecond, time.Second/60)
		w.Wander()
		run(w, 8*time.Second, time.Second/60)
		if w.Y == 600 {
			t.Fatalf("seed %d: jumped 230 px, more than 1.5 cat heights", seed)
		}
	}
}

func TestRising(t *testing.T) {
	a := desktop.Rect{X: 100, Y: 500, W: 300, H: 200}
	b := desktop.Rect{X: 480, Y: 440, W: 300, H: 200}
	w := newWorld(300, 500, a, b)
	run(w, 50*time.Millisecond, time.Second/60)
	w.leapAt(Floor{X0: 480, X1: 780, Y: 440, Window: 1}, 530)
	rose, topped := false, false
	for range 240 {
		w.Step(time.Second/60, -1000, -1000, false)
		if w.Rising() {
			rose = true
			if w.VY >= 0 {
				t.Fatal("rising while coming down")
			}
		} else if rose && w.Mode == Leaping {
			topped = true
		}
	}
	if !rose || !topped {
		t.Errorf("rose %v, stopped rising at the top %v", rose, topped)
	}
	w = newWorld(300, 500, a)
	run(w, 50*time.Millisecond, time.Second/60)
	w.leapAt(Floor{X0: 100, X1: 400, Y: 500}, 350)
	for range 60 {
		w.Step(time.Second/60, -1000, -1000, false)
		if w.Rising() {
			t.Fatal("a hop on the same surface counts as rising")
		}
	}
}
