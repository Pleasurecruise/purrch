package behavior

import (
	"math"
	"testing"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/ease"

	"github.com/Pleasurecruise/purrch/app/internal/input"
	"github.com/Pleasurecruise/purrch/app/internal/inputhook"
)

// Values below are literals copied from docs/BEHAVIORS.md, not read from
// Tuning, so a changed value without a changed doc fails here.

type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time { return c.t }

func (c *fakeClock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newMachine() (*Machine, *fakeClock) {
	c := &fakeClock{t: time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)}
	m := New(DefaultTuning(), c, 1)
	m.SetWander(false)
	return m, c
}

const ms = time.Millisecond

func key(m *Machine) { m.Input(input.Frame{Kind: inputhook.KeyDown}) }

func TestPressSide(t *testing.T) {
	m, c := newMachine()
	key(m)
	if s := m.Snapshot(); !s.Pressing || s.PressSide != Left {
		t.Fatalf("first press on side %d", s.PressSide)
	}
	c.advance(179 * ms)
	if !m.Snapshot().Pressing {
		t.Error("released before 180 ms")
	}
	c.advance(1 * ms)
	if m.Snapshot().Pressing {
		t.Error("still pressed at 180 ms")
	}
	key(m)
	if m.Snapshot().PressSide != Right {
		t.Error("second press did not flip")
	}
	c.advance(69 * ms)
	key(m)
	if m.Snapshot().PressSide != Right {
		t.Error("flipped within 70 ms")
	}
	c.advance(1 * ms)
	key(m)
	if m.Snapshot().PressSide != Left {
		t.Error("did not flip at 70 ms")
	}
}

func TestHeatCurve(t *testing.T) {
	tu := DefaultTuning()
	cases := map[float64]float64{4: 0, 14: 1, 9: math.Pow(0.5, 1.5), 2: 0, 30: 1}
	for kps, want := range cases {
		if got := HeatCurve(kps, tu); math.Abs(got-want) > 1e-9 {
			t.Errorf("heat(%v) = %v, want %v", kps, got, want)
		}
	}
	if got := HeatCurve(9, tu); math.Abs(got-0.354) > 0.001 {
		t.Errorf("9 kps = %v, want about 0.354", got)
	}
}

func TestShownHeat(t *testing.T) {
	m, c := newMachine()
	for range 21 {
		key(m)
		c.advance(70 * ms)
	}
	h1 := m.Snapshot().Heat
	if h1 <= 0 || h1 >= 1 {
		t.Fatalf("heat %v after typing", h1)
	}
	m.keys = append(m.keys, c.t)
	before := m.Snapshot().Heat
	target := m.heatTarget(m.heatAt.Add(66 * ms))
	c.advance(66 * ms)
	after := m.Snapshot().Heat
	if want := before + (target-before)*0.10; math.Abs(after-want) > 1e-9 {
		t.Errorf("heat step %v -> %v, want %v", before, after, want)
	}
	c.advance(30 * time.Second)
	if m.Snapshot().Heat != 0 {
		t.Error("heat did not cool down")
	}
}

func TestScroll(t *testing.T) {
	m, c := newMachine()
	m.Input(input.Frame{Kind: inputhook.Wheel})
	if !m.Snapshot().Scrolling {
		t.Fatal("not scrolling")
	}
	c.advance(359 * ms)
	if !m.Snapshot().Scrolling {
		t.Error("released before 360 ms")
	}
	c.advance(1 * ms)
	if m.Snapshot().Scrolling {
		t.Error("held past 360 ms")
	}
}

func TestReduceMotion(t *testing.T) {
	m, _ := newMachine()
	m.SetReduceMotion(true)
	m.Do(CmdStretch)
	if m.Snapshot().Action != NoAction {
		t.Error("stretched with reduce motion")
	}
	m.Remind(RemindDrink, "")
	if s := m.Snapshot(); s.Cover != NotCovering || s.Action != Drink {
		t.Errorf("drink with reduce motion: cover %v action %v", s.Cover, s.Action)
	}
}

func TestWander(t *testing.T) {
	c := &fakeClock{t: time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)}
	m := New(DefaultTuning(), c, 7)
	start := m.Snapshot().Wander
	for range 120 {
		c.advance(time.Second)
		m.CursorStep(1, 0)
	}
	if m.Snapshot().Wander == start {
		t.Error("never wandered in two idle minutes")
	}
	m.SetWander(false)
	before := m.Snapshot().Wander
	for range 120 {
		c.advance(time.Second)
		m.CursorStep(1, 0)
	}
	if m.Snapshot().Wander != before {
		t.Error("wandered with wander off")
	}
}

func TestNextTimer(t *testing.T) {
	m, c := newMachine()
	key(m)
	if got := m.Next().Sub(c.t); got != 66*ms {
		t.Errorf("next timer in %v, want the 66 ms heat step", got)
	}
}

func TestSleepCurve(t *testing.T) {
	if ease.Settle(0) != 0 || ease.Settle(1) != 1 {
		t.Error("ends")
	}
	if v := ease.Settle(0.5); v < 0.8 || v > 0.95 {
		t.Errorf("curve(0.5) = %v, want an early rise", v)
	}
}

func TestMoving(t *testing.T) {
	m, c := newMachine()
	m.Body(Body{Walking: true})
	key(m)
	m.Input(input.Frame{Kind: inputhook.Wheel})
	m.Pointer(0.40, 0.33, true)
	if s := m.Snapshot(); s.Pressing || s.Scrolling || s.Purring {
		t.Errorf("posed while climbing: pressing %v scrolling %v purring %v", s.Pressing, s.Scrolling, s.Purring)
	}
	m.Body(Body{})
	c.advance(100 * ms)
	key(m)
	if !m.Snapshot().Pressing {
		t.Error("no press pose once the cat stopped")
	}
}
