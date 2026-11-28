package behavior

import (
	"math"
	"testing"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/act"
	"github.com/Pleasurecruise/purrch/app/internal/agent"
	"github.com/Pleasurecruise/purrch/app/internal/input"
	"github.com/Pleasurecruise/purrch/app/internal/inputhook"
)

func press(m *Machine, k inputhook.Key) {
	m.Input(input.Frame{Kind: inputhook.KeyDown, Key: k})
}

func playing(t *testing.T, m *Machine, want Extension, what string) {
	t.Helper()
	if e := m.Snapshot().Extension; e != want {
		t.Errorf("%s: extension %d, want %d", what, e, want)
	}
}

func TestKeyTriggers(t *testing.T) {
	for _, c := range []struct {
		key   inputhook.Key
		times int
		gap   time.Duration
		want  Extension
	}{
		{inputhook.KeyReturn, 1, 0, Confirm},
		{inputhook.KeyDelete, 5, 300 * ms, Fluster},
		{inputhook.KeySpace, 3, 200 * ms, Bounce},
		{inputhook.KeyTab, 3, 300 * ms, LookAround},
	} {
		m, c2 := newMachine()
		for i := range c.times {
			if i > 0 {
				c2.advance(c.gap)
			}
			if i == c.times-1 {
				playing(t, m, NoExtension, "before the last press")
			}
			press(m, c.key)
		}
		playing(t, m, c.want, "after the presses")
	}
	m, c := newMachine()
	for range 4 {
		press(m, inputhook.KeyDelete)
		c.advance(600 * ms)
	}
	playing(t, m, NoExtension, "slow deletes")
}

func TestPerk(t *testing.T) {
	m, c := newMachine()
	press(m, inputhook.KeyControlLeft)
	c.advance(1400 * ms)
	playing(t, m, NoExtension, "control held 1.4 s")
	c.advance(100 * ms)
	playing(t, m, Perk, "control held 1.5 s")

	m, c = newMachine()
	press(m, inputhook.KeyControlLeft)
	c.advance(time.Second)
	m.Input(input.Frame{Kind: inputhook.KeyUp, Key: inputhook.KeyControlLeft})
	c.advance(time.Second)
	playing(t, m, NoExtension, "control released early")
}

func TestHuff(t *testing.T) {
	m, c := newMachine()
	for range 3 {
		m.Clicked()
		c.advance(300 * ms)
	}
	playing(t, m, NoExtension, "three clicks")
	m.Extend(Spinosaurus, NoSide)
	m.Clicked()
	playing(t, m, Huff, "a fourth click, even over the double-click roar")
}

func TestChase(t *testing.T) {
	m, c := newMachine()
	for i := range 40 {
		a := float64(i) * math.Pi / 9
		m.Near(math.Cos(a), math.Sin(a))
		c.advance(50 * ms)
		m.Snapshot()
	}
	playing(t, m, Chase, "two turns around the cat")
}

func TestNuzzle(t *testing.T) {
	m, c := newMachine()
	m.Near(0, 0.5)
	m.Pointer(0.5, 0.8, true)
	for range 29 {
		c.advance(100 * ms)
		if m.Snapshot().Extension == Nuzzle {
			t.Fatal("nuzzle before 3 s")
		}
	}
	c.advance(100 * ms)
	playing(t, m, Nuzzle, "resting on the cat 3 s")
}

func TestChimeAndDay(t *testing.T) {
	m, c := newMachine()
	for range 899 {
		c.advance(4 * time.Second)
		m.CursorStep(0, 0)
		m.Pointer(0, 0, true)
		key(m)
	}
	c.advance(3*time.Minute + 59*time.Second - 899*4*time.Second + 56*time.Minute)
	m.Snapshot()
	c.advance(time.Second)
	if m.Snapshot().LastExtension != Chime {
		t.Errorf("no chime on the hour, last %d", m.Snapshot().LastExtension)
	}
	c.advance(24*time.Hour + 5*time.Minute)
	key(m)
	c.advance(m.t.WakeDuration + ms)
	if e := m.Snapshot().LastExtension; e != Morning {
		t.Errorf("first input of a new day plays %d, want morning", e)
	}
}

func TestLunchAndBedtime(t *testing.T) {
	m, c := newMachine()
	c.advance(3*time.Hour + 10*time.Minute)
	key(m)
	c.advance(m.t.LunchIdle + ms)
	if e := m.Snapshot().Extension; e != Lunch {
		t.Errorf("idle at 12:10 plays %d, want lunch", e)
	}
	m, c = newMachine()
	c.advance(14*time.Hour + 5*time.Minute)
	key(m)
	c.advance(m.t.WakeDuration + ms)
	key(m)
	if e := m.Snapshot().Extension; e != Bedtime {
		t.Errorf("typing at 23:00 plays %d, want bedtime", e)
	}
	seq := m.Snapshot().ExtensionSeq
	c.advance(2 * time.Minute)
	key(m)
	c.advance(m.t.WakeDuration + ms)
	key(m)
	if m.Snapshot().ExtensionSeq != seq {
		t.Error("bedtime again within 20 minutes")
	}
}

func TestAgentTriggers(t *testing.T) {
	m, _ := newMachine()
	m.Agent(agent.Event{Agent: "a", State: agent.StateError})
	playing(t, m, Slump, "agent error")

	m, c := newMachine()
	m.Agent(agent.Event{Agent: "a", State: agent.StateWorking})
	asleep(t, m, c)
	if a := m.Snapshot().Act; a != act.Doze {
		t.Errorf("asleep while an agent works: act %s, want doze", a)
	}

	m, _ = newMachine()
	m.Agent(agent.Event{Agent: "a", State: agent.StateWorking})
	m.Agent(agent.Event{Agent: "b", State: agent.StateWorking})
	m.Snapshot()
	playing(t, m, Juggle, "two agents working")

	m, c = newMachine()
	m.Agent(agent.Event{Agent: "a", State: agent.StateWorking})
	c.advance(10 * time.Second)
	m.Agent(agent.Event{Agent: "a", State: agent.StateComplete})
	if s := m.Snapshot(); s.Extension == Celebrate || s.Action != Jump {
		t.Error("a short task celebrates instead of jumping")
	}
	m, c = newMachine()
	m.Agent(agent.Event{Agent: "a", State: agent.StateWorking})
	c.advance(3 * time.Minute)
	m.Snapshot()
	m.Agent(agent.Event{Agent: "a", State: agent.StateComplete})
	if s := m.Snapshot(); s.Sleep != Waking || s.Action == Jump {
		t.Errorf("a long task while asleep: sleep %d, action %d; want waking, no jump", s.Sleep, s.Action)
	}
	c.advance(m.t.WakeDuration + ms)
	playing(t, m, Celebrate, "a long task, once awake")
}

func TestIdleShows(t *testing.T) {
	shown := map[Extension]bool{}
	for seed := range uint64(40) {
		c := &fakeClock{t: time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)}
		m := New(DefaultTuning(), c, seed)
		m.SetWander(false)
		c.advance(m.t.IdleShowAfter + ms)
		shown[m.Snapshot().Extension] = true
	}
	if !shown[Play] || !shown[Daydream] || !shown[NoExtension] {
		t.Errorf("idle shows over 40 seeds: %v; want play, daydream and sometimes nothing", shown)
	}
}

func TestTypingExtensions(t *testing.T) {
	m, _ := newMachine()
	key(m)
	press(m, inputhook.KeyReturn)
	playing(t, m, Confirm, "return while typing")
}

func TestPhysicalTriggers(t *testing.T) {
	m, c := newMachine()
	m.DragStarted()
	m.Shaken()
	m.Flung()
	m.DragEnded(NoSide)
	c.advance(time.Second)
	m.Landed(50)
	playing(t, m, Dizzy, "landing after a shake beats a throw")

	m, c = newMachine()
	m.DragStarted()
	m.Flung()
	m.DragEnded(NoSide)
	c.advance(time.Second)
	m.Landed(300)
	playing(t, m, Tumble, "landing after a throw beats shake-off")

	m, c = newMachine()
	m.Shaken()
	c.advance(4 * time.Second)
	m.Landed(50)
	playing(t, m, NoExtension, "a shake long ago")

	m, _ = newMachine()
	m.FloorShifted()
	playing(t, m, Wobble, "the window under the cat moved")

	m, _ = newMachine()
	m.FloorLost()
	m.Body(Body{Airborne: true})
	if a := m.Snapshot().Act; a != act.Dropped {
		t.Errorf("falling after the floor went: act %s, want dropped", a)
	}
	m.Body(Body{})
	m.Landed(200)
	m.Body(Body{Airborne: true})
	if a := m.Snapshot().Act; a != act.Fall {
		t.Errorf("a later fall: act %s, want an ordinary fall", a)
	}
}
