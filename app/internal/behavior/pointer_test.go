package behavior

import (
	"math"
	"testing"
	"time"
)

func TestPurr(t *testing.T) {
	m, c := newMachine()
	m.Pointer(0.9, 0.9, true)
	if m.Snapshot().Purring {
		t.Fatal("purred outside the head")
	}
	m.Pointer(0.40, 0.33, true)
	if !m.Snapshot().Purring {
		t.Fatal("no purr on the head")
	}
	c.advance(419 * ms)
	if !m.Snapshot().Purring {
		t.Error("stopped before 420 ms")
	}
	c.advance(1 * ms)
	if m.Snapshot().Purring {
		t.Error("purring 420 ms after the cursor stopped")
	}
	m.Pointer(0.40, 0.33, true)
	m.Pointer(0.40, 0.90, true)
	c.advance(259 * ms)
	if !m.Snapshot().Purring {
		t.Error("stopped before 260 ms after leaving")
	}
	c.advance(1 * ms)
	if m.Snapshot().Purring {
		t.Error("purring 260 ms after leaving")
	}
}

func TestPurrStopThrottle(t *testing.T) {
	m, c := newMachine()
	m.Pointer(0.40, 0.33, true)
	c.advance(100 * ms)
	m.Pointer(0.41, 0.33, true)
	c.advance(320 * ms)
	if m.Snapshot().Purring {
		t.Error("stop timer was pushed within 180 ms")
	}
}

func TestPurrLean(t *testing.T) {
	m, c := newMachine()
	m.Pointer(0.65, 0.33, true)
	if s := m.Snapshot(); math.Abs(s.LeanX-1.15) > 1e-9 || s.LeanY != 0 {
		t.Errorf("lean %v, %v", s.LeanX, s.LeanY)
	}
	c.advance(10 * ms)
	m.Pointer(0.40, 0.33, true)
	if m.Snapshot().LeanX == 0 {
		t.Error("lean updated within 66 ms")
	}
	c.advance(66 * ms)
	m.Pointer(0.41, 0.33, true)
	if math.Abs(m.Snapshot().LeanX-0.046) > 1e-9 {
		t.Errorf("lean %v", m.Snapshot().LeanX)
	}
	c.advance(66 * ms)
	m.Pointer(0.42, 0.33, true)
	if math.Abs(m.Snapshot().LeanX-0.046) > 1e-9 {
		t.Errorf("small lean change applied: %v", m.Snapshot().LeanX)
	}
}

func TestBusyPurr(t *testing.T) {
	m, _ := newMachine()
	key(m)
	m.Pointer(0.40, 0.33, true)
	if m.Snapshot().Purring {
		t.Error("purred while typing")
	}
}

func TestPounceEnergy(t *testing.T) {
	m, c := newMachine()
	for i := range 8 {
		dx := 40.0
		if i%2 == 1 {
			dx = -40
		}
		m.CursorStep(dx, 0)
		c.advance(16700 * time.Microsecond)
		if i == 4 && m.Snapshot().Pouncing {
			t.Fatal("pounce after five shakes")
		}
		if i == 5 && !m.Snapshot().Pouncing {
			t.Fatalf("no pounce after six shakes, energy %v", m.ShakeEnergy())
		}
	}
	if math.Abs(m.ShakeEnergy()-2.34*0.35*0.82*0.82) > 0.7 {
		t.Errorf("energy kept after the pounce %v", m.ShakeEnergy())
	}
	c.advance(1100 * ms)
	if m.Snapshot().Pouncing {
		t.Error("pounce longer than 1100 ms")
	}
	m2, _ := newMachine()
	m2.CursorStep(20, 0)
	want := math.Min(0.22, 8.8/42) + math.Min(0.18, 20.0/52)
	if math.Abs(m2.ShakeEnergy()-want) > 1e-9 {
		t.Errorf("energy %v after one fast step, want %v", m2.ShakeEnergy(), want)
	}
	m2.CursorStep(1, 0)
	if math.Abs(m2.ShakeEnergy()-want*0.82) > 1e-9 {
		t.Errorf("energy %v after one decay, want %v", m2.ShakeEnergy(), want*0.82)
	}
	m3, _ := newMachine()
	for range 3 {
		m3.CursorStep(11.2, 0)
	}
	if m3.ShakeEnergy() != 0 {
		t.Error("slow moves built energy")
	}
}

func TestDragMenuBlock(t *testing.T) {
	m, c := newMachine()
	m.Pointer(0.40, 0.33, true)
	m.DragStarted()
	if s := m.Snapshot(); s.Purring || !s.MenuBlocked {
		t.Fatal("drag kept purr or allowed the menu")
	}
	m.DragEnded(NoSide)
	c.advance(349 * ms)
	if !m.Snapshot().MenuBlocked {
		t.Error("menu open before 350 ms")
	}
	c.advance(1 * ms)
	if m.Snapshot().MenuBlocked {
		t.Error("menu blocked after 350 ms")
	}
}

func TestEdgeDrop(t *testing.T) {
	tu := DefaultTuning()
	if !tu.PeekOverhangReached(25, 100) || tu.PeekOverhangReached(24.9, 100) {
		t.Error("25 % overhang rule")
	}
	if !tu.PeekOverhangReached(16, 60) || tu.PeekOverhangReached(15.9, 60) {
		t.Error("16 px minimum")
	}
	m, c := newMachine()
	m.DragStarted()
	m.DragEnded(Left)
	if s := m.Snapshot(); s.Peek != Left {
		t.Fatal("drop at the edge did not peek")
	}
	m.Clicked()
	c.advance(479 * ms)
	if m.Snapshot().Peek == NoSide {
		t.Error("left peek before the 480 ms hop ended")
	}
	c.advance(1 * ms)
	if m.Snapshot().Peek != NoSide {
		t.Error("still peeking after the hop")
	}
}

func TestJumpDrag(t *testing.T) {
	m, c := newMachine()
	m.Do(CmdJump)
	c.advance(500 * ms)
	m.DragStarted()
	if m.Snapshot().Action != NoAction {
		t.Error("the jump went on in the hand")
	}
}
