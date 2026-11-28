package behavior

import (
	"math"
	"testing"
	"time"
)

func TestSleepWake(t *testing.T) {
	m, c := newMachine()
	c.advance(4999 * ms)
	if m.Snapshot().Sleep != Awake {
		t.Fatal("asleep before 5000 ms")
	}
	c.advance(1 * ms)
	if m.Snapshot().Sleep != FallingAsleep {
		t.Fatal("not falling asleep at 5000 ms")
	}
	c.advance(820 * ms)
	if m.Snapshot().Sleep != Asleep {
		t.Fatal("not asleep after 820 ms")
	}
	key(m)
	if s := m.Snapshot(); s.Sleep != Waking || s.SleepFrom != 1 {
		t.Fatalf("not waking: %v from %v", s.Sleep, s.SleepFrom)
	}
	c.advance(619 * ms)
	if m.Snapshot().Sleep != Waking {
		t.Error("awake before 620 ms")
	}
	c.advance(1 * ms)
	if m.Snapshot().Sleep != Awake {
		t.Error("still waking at 620 ms")
	}
}

func TestSleepRetry(t *testing.T) {
	m, c := newMachine()
	m.DragStarted()
	c.advance(5000 * ms)
	if m.Snapshot().Sleep != Awake {
		t.Fatal("fell asleep while dragged")
	}
	m.DragEnded(NoSide)
	c.advance(999 * ms)
	if m.Snapshot().Sleep != Awake {
		t.Error("retried before 1000 ms")
	}
	c.advance(1 * ms)
	if m.Snapshot().Sleep != FallingAsleep {
		t.Error("did not retry at 1000 ms")
	}
}

func TestEarlyWake(t *testing.T) {
	m, c := newMachine()
	c.advance(5000*ms + 410*ms)
	key(m)
	s := m.Snapshot()
	if s.Sleep != Waking || s.SleepFrom <= 0 || s.SleepFrom >= 1 {
		t.Errorf("wake from %v, want between 0 and 1", s.SleepFrom)
	}
	if got := s.SleepAmount(m.t); math.Abs(got-s.SleepFrom) > 1e-9 {
		t.Errorf("wake jumps from %v to %v", s.SleepFrom, got)
	}
}

func TestWakingKey(t *testing.T) {
	m, c := newMachine()
	c.advance(6 * time.Second)
	m.Snapshot()
	if s := m.Snapshot(); s.Sleep != Asleep && s.Sleep != FallingAsleep {
		t.Fatalf("not asleep: %v", s.Sleep)
	}
	key(m)
	if s := m.Snapshot(); s.Pressing || s.Sleep != Waking {
		t.Errorf("first key: pressing %v, sleep %v", s.Pressing, s.Sleep)
	}
	c.advance(10 * ms)
	key(m)
	if !m.Snapshot().Pressing {
		t.Error("second key did not press")
	}
}
