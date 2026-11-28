package pet

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// No teleporting: across a fall, a landing and a walk, the window never
// moves more per frame than the fastest motion allows (the menu's move to
// centre, the one exception, is tested on its own).
func TestWindowContinuity(t *testing.T) {
	p, win, _ := newPet(t)
	p.world.Place(700, 200)
	p.world.Unfix()
	tt := ui.NewTester(p.View, testW, testH)
	tt.Advance(2 * time.Second)
	p.world.Wander()
	tt.Frame()
	tt.Advance(3 * time.Second)
	const limit = 45
	for i := 2; i < len(win.history); i++ {
		a, b := win.history[i-1], win.history[i]
		dx, dy := b.X-a.X, b.Y-a.Y
		if dx*dx+dy*dy > limit*limit && a.Width == b.Width {
			t.Fatalf("frame %d jumped %d,%d", i, dx, dy)
		}
	}
	if len(win.history) < 30 {
		t.Errorf("only %d window moves", len(win.history))
	}
}

func TestCentreMove(t *testing.T) {
	p, _, _ := newPet(t)
	tt := tester(t, p)
	x0 := p.world.X
	p.MoveTo(x0-400, 300)
	tt.Frame()
	tt.Advance(150 * time.Millisecond)
	if x := p.world.X; x >= x0-10 || x <= x0-390 {
		t.Errorf("half-way through the move the cat is at %v (from %v to %v)", x, x0, x0-400)
	}
	tt.Advance(300 * time.Millisecond)
	if x := p.world.X; x != x0-400 {
		t.Errorf("after the move the cat is at %v", x)
	}
}
