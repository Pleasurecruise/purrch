package behavior

import (
	"math"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/agent"
	"github.com/Pleasurecruise/purrch/app/internal/input"
	"github.com/Pleasurecruise/purrch/app/internal/inputhook"
)

var whileBusy = map[Extension]bool{
	Confirm: true, Fluster: true, Bounce: true, LookAround: true, Perk: true,
	Bedtime: true, Chime: true, Slump: true, Juggle: true, Celebrate: true,
}

func (b *burst) add(now time.Time, within time.Duration) int {
	kept := b.times[:0]
	for _, t := range b.times {
		if now.Sub(t) < within {
			kept = append(kept, t)
		}
	}
	b.times = append(kept, now)
	return len(b.times)
}

func (b *burst) clear() { b.times = b.times[:0] }

func day(t time.Time) time.Time {
	y, mo, d := t.Date()
	return time.Date(y, mo, d, 0, 0, 0, 0, t.Location())
}

func (m *Machine) watchKey(now time.Time, f input.Frame) {
	if f.Repeat {
		return
	}
	switch {
	case f.Kind == inputhook.KeyUp && f.Key == inputhook.KeyControlLeft:
		m.trig.controlSince = time.Time{}
	case f.Kind != inputhook.KeyDown:
	case f.Key == inputhook.KeyReturn:
		m.start(now, Confirm, NoSide, 0)
	case f.Key == inputhook.KeyDelete:
		if m.trig.deletes.add(now, m.t.FlusterWithin) >= m.t.FlusterPresses && m.start(now, Fluster, NoSide, 0) {
			m.trig.deletes.clear()
		}
	case f.Key == inputhook.KeySpace:
		if m.trig.spaces.add(now, m.t.BounceWithin) >= m.t.BouncePresses && m.start(now, Bounce, NoSide, 0) {
			m.trig.spaces.clear()
		}
	case f.Key == inputhook.KeyTab:
		if m.trig.tabs.add(now, m.t.LookAroundWithin) >= m.t.LookAroundPresses && m.start(now, LookAround, NoSide, 0) {
			m.trig.tabs.clear()
		}
	case f.Key == inputhook.KeyControlLeft:
		if m.trig.controlSince.IsZero() {
			m.trig.controlSince = now
		}
	}
	if f.Kind == inputhook.KeyDown && f.Key != inputhook.KeyControlLeft {
		m.watchBedtime(now)
	}
}

func (m *Machine) watchBedtime(now time.Time) {
	h := now.Hour()
	if (h >= m.t.BedtimeFrom || h < m.t.BedtimeUntil) && !now.Before(m.trig.bedtimeNext) && m.start(now, Bedtime, NoSide, 0) {
		m.trig.bedtimeNext = now.Add(m.t.BedtimeEvery)
	}
}

func (m *Machine) watchClicks(now time.Time) {
	if m.trig.clicks.add(now, m.t.HuffWithin) < m.t.HuffClicks {
		return
	}
	if m.s.Extension == Spinosaurus {
		m.s.Extension = NoExtension
	}
	if m.start(now, Huff, NoSide, 0) {
		m.trig.clicks.clear()
	}
}

func (m *Machine) watchCircle(now time.Time, x, y float64) {
	dist := math.Hypot(x, y)
	a := math.Atan2(y, x)
	if dist < m.t.ChaseNear || dist > m.t.ChaseFar || now.Sub(m.trig.chaseAt) > m.t.ChaseGap {
		m.trig.chaseTurn, m.trig.chaseFrom = 0, now
	} else {
		d := math.Remainder(a-m.trig.chaseAngle, 2*math.Pi)
		m.trig.chaseTurn += d
	}
	m.trig.chaseAngle, m.trig.chaseAt = a, now
	if now.Sub(m.trig.chaseFrom) > m.t.ChaseWithin {
		m.trig.chaseTurn, m.trig.chaseFrom = 0, now
	}
	if math.Abs(m.trig.chaseTurn) >= m.t.ChaseTurns*2*math.Pi {
		side := Right
		if m.trig.chaseTurn < 0 {
			side = Left
		}
		if m.start(now, Chase, side, 0) {
			m.trig.chaseTurn = 0
		}
	}
}

func (m *Machine) noteDay(now time.Time) {
	if d := day(now); d.After(m.trig.day) {
		m.trig.day = d
		m.trig.morningAt = now.Add(m.t.WakeDuration)
		m.greetAt, m.yawnAt = time.Time{}, time.Time{}
	}
}

func (m *Machine) watchAgent(now time.Time, st *agentState, e agent.Event) bool {
	switch e.State {
	case agent.StateThinking, agent.StateWorking:
		if st.workingSince.IsZero() {
			st.workingSince = now
		}
		st.lastWork = now
	case agent.StateComplete:
		long := !st.workingSince.IsZero() && now.Sub(st.workingSince) >= m.t.CelebrateAfter
		st.workingSince = time.Time{}
		if !long {
			return false
		}
		if m.s.Sleep == Awake {
			m.start(now, Celebrate, NoSide, 0)
			return true
		}
		m.noteInput(now)
		m.greetAt, m.yawnAt = time.Time{}, time.Time{}
		m.trig.celebrateAt = now.Add(m.t.WakeDuration)
		return true
	case agent.StateError:
		st.workingSince = time.Time{}
		m.start(now, Slump, NoSide, 0)
	case agent.StateIdle:
		st.workingSince = time.Time{}
	}
	return false
}

func (m *Machine) advanceTriggers(now time.Time) {
	t := &m.trig
	if !t.controlSince.IsZero() && now.Sub(t.controlSince) >= m.t.PerkHold && m.start(now, Perk, NoSide, 0) {
		t.controlSince = time.Time{}
	}
	if !t.celebrateAt.IsZero() && !now.Before(t.celebrateAt) {
		t.celebrateAt = time.Time{}
		m.start(now, Celebrate, NoSide, 0)
	}
	if !t.morningAt.IsZero() && !now.Before(t.morningAt) {
		t.morningAt = time.Time{}
		m.start(now, Morning, NoSide, 0)
	}
	if h := now.Truncate(time.Hour); now.Minute() == 0 && !h.Equal(t.chimed) && m.s.Sleep == Awake && m.start(now, Chime, NoSide, 0) {
		t.chimed = h
	}
	idle := now.Sub(m.lastInput)
	if idle < m.t.IdleShowAfter {
		t.idleShown = false
	}
	if h := now.Hour(); h >= m.t.LunchFrom && h < m.t.LunchUntil && !day(now).Equal(t.lunchDay) &&
		idle >= m.t.LunchIdle && m.start(now, Lunch, NoSide, 0) {
		t.lunchDay, t.idleShown = day(now), true
	}
	if !t.idleShown && idle >= m.t.IdleShowAfter && m.s.Sleep == Awake {
		t.idleShown = true
		if m.rng.Float64() < m.t.IdleShowChance {
			e := Play
			if m.rng.IntN(2) == 1 {
				e = Daydream
			}
			m.start(now, e, NoSide, 0)
		}
	}
	busy := 0
	for _, st := range m.agents {
		if st.workingSince.IsZero() || now.Sub(st.lastWork) > m.t.JuggleWithin {
			continue
		}
		busy++
	}
	if busy >= 2 && !now.Before(t.juggleNext) && m.start(now, Juggle, NoSide, 0) {
		t.juggleNext = now.Add(m.t.ExtensionDuration(Juggle) + m.t.extensionRest(Juggle))
	}
}

// Shaken reports the cat was shaken back and forth while held.
func (m *Machine) Shaken() {
	now := m.clock.Now()
	m.advance(now)
	m.trig.shakenAt = now
}

// Flung reports the cat was thrown when let go.
func (m *Machine) Flung() {
	now := m.clock.Now()
	m.advance(now)
	m.trig.flungAt = now
}

// FloorShifted reports the window under the cat moved.
func (m *Machine) FloorShifted() {
	now := m.clock.Now()
	m.advance(now)
	m.start(now, Wobble, NoSide, 0)
}

// FloorLost reports the surface under the cat went away; it falls.
func (m *Machine) FloorLost() {
	now := m.clock.Now()
	m.advance(now)
	m.trig.droppedAt = now
	m.s.Act = m.currentAct()
}
