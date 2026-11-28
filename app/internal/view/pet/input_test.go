package pet

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/internal/behavior"
)

func TestDragThreshold(t *testing.T) {
	p, _, brain := newPet(t)
	tt := tester(t, p)
	x, y := head()
	tt.Press(x, y)
	tt.Move(x+3, y)
	tt.Advance(20 * time.Millisecond)
	if brain.dragStarts != 0 {
		t.Fatal("drag started at 3 px")
	}
	tt.Move(x+5, y)
	tt.Advance(20 * time.Millisecond)
	if brain.dragStarts != 1 {
		t.Fatalf("drag not started at 5 px")
	}
	tt.Release(x+5, y)
	tt.Advance(20 * time.Millisecond)
	if brain.dragEnds != 1 || brain.clicks != 0 {
		t.Errorf("drop: ends %d clicks %d", brain.dragEnds, brain.clicks)
	}
}

func TestClick(t *testing.T) {
	p, _, brain := newPet(t)
	tt := tester(t, p)
	x, y := head()
	tt.Press(x, y)
	tt.Release(x, y)
	tt.Advance(20 * time.Millisecond)
	if brain.clicks != 1 || brain.dragStarts != 0 {
		t.Errorf("clicks %d drags %d", brain.clicks, brain.dragStarts)
	}
}

func TestClickThrough(t *testing.T) {
	p, _, brain := newPet(t)
	tt := tester(t, p)
	tt.ClickAt(10, 10)
	tt.Advance(20 * time.Millisecond)
	tt.ClickAt(float32(marginLeft)*testK+3*testK, float32(marginTop)*testK+3*testK)
	tt.Advance(20 * time.Millisecond)
	if brain.clicks != 0 {
		t.Errorf("%d clicks went to the cat", brain.clicks)
	}
}

func TestHeadStroke(t *testing.T) {
	p, _, brain := newPet(t)
	tt := tester(t, p)
	x, y := head()
	tt.Move(x, y)
	tt.Move(x+4, y+2)
	if brain.pointers == 0 {
		t.Error("no stroke reported")
	}
}

func TestContextMenu(t *testing.T) {
	p, _, _ := newPet(t)
	opened := 0
	p.opts.Menu = func(m *ui.Menu) {
		opened++
		m.Item("Jump Now (Test)")
	}
	tt := tester(t, p)
	x, y := head()
	rightClick := func() {
		tt.PressButton(1, x, y)
		tt.ReleaseButton(1, x, y)
		tt.Advance(20 * time.Millisecond)
	}
	rightClick()
	if opened == 0 || len(tt.Menu()) == 0 {
		t.Fatal("right-click on the cat opened no menu")
	}
	tt.CloseMenu()
	p.snap.MenuBlocked = true
	before := opened
	rightClick()
	if opened != before && len(tt.Menu()) > 0 {
		t.Error("menu opened while blocked")
	}
}

// Interruption: a drag that starts mid-jump starts from where the cat was
// drawn in the air.
func TestMidAirDrag(t *testing.T) {
	p, win, _ := newPet(t)
	tt := tester(t, p)
	since := tt.Now().Add(-500 * time.Millisecond)
	p.SetSnapshot(behavior.Snapshot{Now: tt.Now(), PressSide: behavior.Right, Action: behavior.Jump, ActionSince: since, ActionRuns: 1})
	tt.Frame()
	before := win.bounds
	jy, _ := jumpOffset(tt.Now().Sub(since))
	x, y := head()
	y += float32(jy)
	tt.Press(x, y)
	tt.Move(x+5, y)
	tt.Advance(20 * time.Millisecond)
	after := win.bounds
	if d := after.X - before.X; d < 2 || d > 8 {
		t.Errorf("window moved %d px sideways, want about 5", d)
	}
	if d := float64(after.Y - before.Y); math.Abs(d-jy) > 6 {
		t.Errorf("window moved %v px up, want about %v", d, jy)
	}
}

func TestDragCursor(t *testing.T) {
	p, win, _ := newPet(t)
	tt := tester(t, p)
	x, y := head()
	cx, cy := float64(win.bounds.X)+float64(x), float64(win.bounds.Y)+float64(y)
	p.opts.Cursor = func() (float64, float64, bool) { return cx, cy, true }
	before := win.bounds
	tt.Press(x, y)
	cx += 100
	tt.Move(x+1, y)
	tt.Advance(20 * time.Millisecond)
	if d := win.bounds.X - before.X; d < 95 || d > 105 {
		t.Errorf("window moved %d px with the pointer 100 px away", d)
	}
}

func TestHangRoom(t *testing.T) {
	p, win, _ := newPet(t)
	tt := tester(t, p)
	floor := p.world.Y
	x, y := head()
	cx, cy := float64(win.bounds.X)+float64(x), float64(win.bounds.Y)+float64(y)
	p.opts.Cursor = func() (float64, float64, bool) { return cx, cy, true }
	tt.Press(x, y)
	hung := false
	for rise := 0; rise <= 300; rise += 20 {
		cx += 1
		if rise > 0 {
			cy -= 20
		}
		tt.Move(x, y-1-float32(rise%40)/20)
		tt.Advance(40 * time.Millisecond)
		hung = hung || p.m.held
		if low := lowestDrawn(tt); float64(win.bounds.Y)+low > floor+4 {
			t.Fatalf("lifted %d px: the cat reaches %.0f px below the surface", rise, float64(win.bounds.Y)+low-floor)
		}
	}
	if !hung || p.m.lift < 0.5 {
		t.Errorf("after 300 px the cat hangs %v with lift %.2f", hung, p.m.lift)
	}
}

func lowestDrawn(tt *ui.Tester) float64 {
	img := tt.Image()
	b := img.Bounds()
	for y := b.Max.Y - 1; y >= b.Min.Y; y-- {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0x8000 {
				return float64(y) * float64(testH) / float64(b.Dy())
			}
		}
	}
	return 0
}

func TestLanding(t *testing.T) {
	p, _, brain := newPet(t)
	tt := tester(t, p)
	p.world.Hold(700, 300)
	p.world.Release(0)
	for range 120 {
		tt.Frame()
		tt.Advance(16 * time.Millisecond)
	}
	big := 0
	for _, px := range brain.falls {
		if px >= 120 {
			big++
		}
	}
	if n := len(brain.falls); big != 1 || brain.falls[n-1] < 500 {
		t.Fatalf("landings %v, want one fall of 530 px", brain.falls)
	}
	if n := len(brain.moves); n < 2 || brain.moves[n-1] {
		t.Errorf("moving reports %v, want it to end stopped before the landing", brain.moves)
	}
}

func TestDragShakeAndFling(t *testing.T) {
	p, _, brain := newPet(t)
	start := time.Unix(500, 0)
	p.dragVX = 0
	v := 800.0
	for i := range 6 {
		p.noteTurn(v, start.Add(time.Duration(i)*200*time.Millisecond))
		p.dragVX = v
		v = -v
	}
	if !p.shaken {
		t.Fatal("six fast reversals in 1.2 s are not a shake")
	}
	p.dragging, p.dragVX = true, 2000
	p.drop(0)
	if brain.shakes != 1 || brain.flings != 1 {
		t.Errorf("drop reports %d shakes, %d flings; want 1, 1", brain.shakes, brain.flings)
	}
}
