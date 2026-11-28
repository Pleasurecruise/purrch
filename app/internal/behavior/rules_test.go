package behavior

import "testing"

func asleep(t *testing.T, m *Machine, c *fakeClock) {
	t.Helper()
	c.advance(m.t.SleepAfter + ms)
	m.Snapshot()
	c.advance(m.t.FallAsleep + ms)
	if m.Snapshot().Sleep != Asleep {
		t.Fatal("not asleep")
	}
}

func TestSleepGate(t *testing.T) {
	m, c := newMachine()
	m.Body(Body{Walking: true})
	c.advance(m.t.SleepAfter * 3)
	if s := m.Snapshot().Sleep; s != Awake {
		t.Errorf("walking or falling cat sleep phase %d", s)
	}
	m.Body(Body{})
	c.advance(m.t.SleepAfter + m.t.SleepRetry)
	if m.Snapshot().Sleep == Awake {
		t.Error("still awake after stopping and resting")
	}
}

func TestMovedSleeper(t *testing.T) {
	m, c := newMachine()
	asleep(t, m, c)
	m.Body(Body{Walking: true})
	if s := m.Snapshot().Sleep; s != Waking {
		t.Errorf("sleeper set falling stays in phase %d", s)
	}
}

func TestPounceGate(t *testing.T) {
	m, _ := newMachine()
	m.Body(Body{Walking: true})
	if m.canPounce() {
		t.Error("a walking cat can pounce")
	}
}

func TestActionGate(t *testing.T) {
	m, c := newMachine()
	asleep(t, m, c)
	m.Do(CmdJump)
	s := m.Snapshot()
	if s.Action != Jump || s.Sleep != Waking {
		t.Errorf("jump while asleep: action %d, sleep phase %d; want the jump and waking", s.Action, s.Sleep)
	}

	m, _ = newMachine()
	m.DragStarted()
	m.Do(CmdJump)
	if m.Snapshot().Action != NoAction {
		t.Error("a held cat jumps")
	}

	m, _ = newMachine()
	m.Body(Body{Walking: true})
	m.Do(CmdJump)
	if m.Snapshot().Action != NoAction {
		t.Error("a walking or falling cat starts a jump")
	}
}
