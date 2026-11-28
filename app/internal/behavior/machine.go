package behavior

import (
	"math/rand/v2"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/input"
	"github.com/Pleasurecruise/purrch/app/internal/inputhook"
)

// Clock tells the time. Tests use a fake one.
type Clock interface {
	Now() time.Time
}

// Machine is the state machine. It is owned by one goroutine; every method
// reads the clock once and leaves the snapshot current for that time.
type Machine struct {
	t     Tuning
	clock Clock
	rng   *rand.Rand
	s     Snapshot

	keys       []time.Time
	lastPress  time.Time
	pressUntil time.Time
	heatAt     time.Time

	scrollUntil time.Time

	lastInput time.Time
	sleepAt   time.Time

	purrStopAt   time.Time
	purrLeaveAt  time.Time
	purrPushedAt time.Time
	leanAt       time.Time

	energy      float64
	focusTaps   int
	focusTapAt  time.Time
	lastVX      float64
	lastVY      float64
	pounceUntil time.Time

	dragEndedAt time.Time

	actionUntil time.Time

	cover        coverState
	coverQueue   []coverRequest
	notifyInPeek bool
	peekPopUntil time.Time
	peekPopSide  Side

	agents     map[string]*agentState
	dotsUntil  time.Time
	base       Bubble
	short      Bubble
	shortUntil time.Time

	wanderOn  bool
	lastTouch time.Time
	wanderAt  time.Time

	rested    map[Extension]time.Time
	nearX     float64
	nearY     float64
	nearAt    time.Time
	stalkFrom time.Time
	greetAt   time.Time
	dreamAt   time.Time
	yawnAt    time.Time
	groomBy   time.Time
	restSeen  bool
	moving    bool
	trig      triggerState
}

// New makes a machine. seed makes wander times repeatable in tests.
func New(t Tuning, clock Clock, seed uint64) *Machine {
	now := clock.Now()
	m := &Machine{
		t:        t,
		clock:    clock,
		rng:      rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)),
		agents:   map[string]*agentState{},
		wanderOn: true,
		rested:   map[Extension]time.Time{},
	}
	m.s.Now = now
	m.s.PressSide = Right
	m.heatAt = now
	m.lastInput = now
	m.sleepAt = now.Add(t.SleepAfter)
	m.lastTouch = now
	m.wanderAt = now.Add(m.wanderGap())
	m.trig.day, m.trig.chimed = day(now), now.Truncate(time.Hour)
	return m
}

// Tuning returns the values the machine runs with.
func (m *Machine) Tuning() Tuning { return m.t }

// Snapshot brings the machine to the clock's time and returns its state.
func (m *Machine) Snapshot() Snapshot {
	m.advance(m.clock.Now())
	return m.s
}

// Input handles one anonymous input edge.
func (m *Machine) Input(f input.Frame) {
	now := m.clock.Now()
	m.advance(now)
	asleep := m.s.Sleep == FallingAsleep || m.s.Sleep == Asleep
	m.noteInput(now)
	if !asleep {
		m.watchKey(now, f)
	}
	switch f.Kind {
	case inputhook.KeyDown:
		if f.Key == inputhook.KeyEscape {
			m.cancelCover(now)
		}
		if !asleep && !m.moving {
			m.keyDown(now)
		}
	case inputhook.Wheel:
		if m.moving {
			break
		}
		m.s.Scrolling = true
		if m.scrollUntil.Before(now) {
			m.s.ScrollSince = now
		}
		m.scrollUntil = now.Add(m.t.ScrollRelease)
	}
}

func (m *Machine) keyDown(now time.Time) {
	m.keys = append(m.keys, now)
	if m.lastPress.IsZero() || now.Sub(m.lastPress) >= m.t.PressMinGap {
		m.s.PressSide = -m.s.PressSide
		m.lastPress = now
	}
	m.s.Pressing = true
	m.pressUntil = now.Add(m.t.PressRelease)
}

func (m *Machine) noteInput(now time.Time) {
	defer m.noteDay(now)
	m.lastInput = now
	m.sleepAt = now.Add(m.t.SleepAfter)
	if m.s.Sleep == FallingAsleep || m.s.Sleep == Asleep {
		m.wake(now)
		m.s.Now = now
		m.s.SleepFrom = m.s.SleepAmount(m.t)
		m.s.Sleep = Waking
		m.s.SleepSince = now
	}
}

// SetReduceMotion follows the system setting.
func (m *Machine) SetReduceMotion(on bool) {
	m.advance(m.clock.Now())
	m.s.ReduceMotion = on
	if on && m.s.Action == Stretch {
		m.s.Action = NoAction
	}
}

// SetWander turns wandering on or off.
func (m *Machine) SetWander(on bool) { m.advance(m.clock.Now()); m.wanderOn = on }

// SetNotifyInPeek sets whether agent notifications pop the cat out of peek.
func (m *Machine) SetNotifyInPeek(on bool) { m.notifyInPeek = on }

func (m *Machine) wanderGap() time.Duration {
	span := m.t.WanderMaxEvery - m.t.WanderMinEvery
	return m.t.WanderMinEvery + time.Duration(m.rng.Int64N(int64(span)+1))
}

func (m *Machine) canWander(now time.Time) bool {
	s := m.s
	return m.wanderOn && !s.ReduceMotion && now.Sub(m.lastTouch) >= m.t.WanderIdle &&
		now.Sub(m.lastPress) >= m.t.WanderIdle && s.Peek == NoSide && !s.Thinking &&
		s.Sleep == Awake && s.Action == NoAction && s.Cover == NotCovering && !s.Dragging
}

func (m *Machine) advance(now time.Time) {
	if now.Before(m.s.Now) {
		now = m.s.Now
	}
	m.s.Now = now
	for m.focusTaps > 0 && !now.Before(m.focusTapAt.Add(m.t.FocusTapGap)) {
		m.focusTapAt = m.focusTapAt.Add(m.t.FocusTapGap)
		m.focusTaps--
		m.keyDown(m.focusTapAt)
	}
	m.advanceHeat(now)

	if m.s.Pressing && !now.Before(m.pressUntil) {
		m.s.Pressing = false
	}
	if m.s.Scrolling && !now.Before(m.scrollUntil) {
		m.s.Scrolling = false
	}
	if m.s.Pouncing && !now.Before(m.pounceUntil) {
		m.endPounce(m.pounceUntil)
	}
	if m.s.Purring && ((!m.purrStopAt.IsZero() && !now.Before(m.purrStopAt)) ||
		(!m.purrLeaveAt.IsZero() && !now.Before(m.purrLeaveAt))) {
		m.endPurr(now)
	}
	if m.s.MenuBlocked && !m.s.Dragging && !now.Before(m.dragEndedAt.Add(m.t.MenuBlockAfter)) {
		m.s.MenuBlocked = false
	}
	if m.s.PeekExiting && !now.Before(m.s.PeekExitSince.Add(m.t.PeekExitHop)) {
		m.s.Peek, m.s.PeekExiting = NoSide, false
	}
	if !m.peekPopUntil.IsZero() && !now.Before(m.peekPopUntil) {
		if m.s.Peek == NoSide && m.s.Cover == NotCovering {
			m.enterPeek(m.peekPopSide)
		}
		m.peekPopUntil = time.Time{}
	}
	m.advanceCover(now)
	if m.s.Action != NoAction && m.s.Cover == NotCovering && !now.Before(m.actionUntil) {
		m.s.Action = NoAction
		m.s.OpenEyes = false
	}
	if m.s.Thinking && !now.Before(m.dotsUntil) {
		m.s.Thinking = false
	}
	m.refreshBubble(now)
	m.advanceSleep(now)
	m.advanceExtensions(now)
	m.advanceTriggers(now)
	if !now.Before(m.wanderAt) {
		if m.canWander(now) {
			m.s.Wander++
		}
		m.wanderAt = now.Add(m.wanderGap())
	}
	m.s.Act = m.currentAct()
}

// Next is when the machine next changes on its own, for the owner's timer.
func (m *Machine) Next() time.Time {
	var next time.Time
	consider := func(t time.Time) {
		if !t.IsZero() && t.After(m.s.Now) && (next.IsZero() || t.Before(next)) {
			next = t
		}
	}
	if m.s.Heat > 0 || len(m.keys) > 0 {
		consider(m.heatAt.Add(m.t.HeatStep))
	}
	if m.s.Pressing {
		consider(m.pressUntil)
	}
	if m.focusTaps > 0 {
		consider(m.focusTapAt.Add(m.t.FocusTapGap))
	}
	if m.s.Scrolling {
		consider(m.scrollUntil)
	}
	if m.s.Pouncing {
		consider(m.pounceUntil)
	}
	if m.s.Purring {
		consider(m.purrStopAt)
		consider(m.purrLeaveAt)
	}
	if m.s.MenuBlocked && !m.s.Dragging {
		consider(m.dragEndedAt.Add(m.t.MenuBlockAfter))
	}
	if m.s.PeekExiting {
		consider(m.s.PeekExitSince.Add(m.t.PeekExitHop))
	}
	consider(m.peekPopUntil)
	switch m.s.Cover {
	case Covering:
		consider(m.cover.actionAt)
		consider(m.cover.endAt)
	case Uncovering:
		consider(m.cover.doneAt)
	}
	if len(m.coverQueue) > 0 {
		consider(m.cover.nextAt)
	}
	if m.s.Action != NoAction && m.s.Cover == NotCovering {
		consider(m.actionUntil)
	}
	if m.s.Thinking {
		consider(m.dotsUntil)
	}
	if m.s.Extension != NoExtension {
		consider(m.s.ExtensionSince.Add(m.t.ExtensionDuration(m.s.Extension)))
	}
	if m.short.Kind != NoBubble {
		consider(m.shortUntil)
	}
	switch m.s.Sleep {
	case Awake:
		consider(m.sleepAt)
	case FallingAsleep:
		consider(m.s.SleepSince.Add(m.t.FallAsleep))
	case Waking:
		consider(m.s.SleepSince.Add(m.t.WakeDuration))
	case Asleep:
		consider(m.dreamAt)
	}
	consider(m.greetAt)
	consider(m.yawnAt)
	if !m.restSeen && !m.nearAt.IsZero() {
		consider(m.nearAt.Add(min(m.t.BlinkRest, m.t.TiltRest)))
		consider(m.nearAt.Add(max(m.t.BlinkRest, m.t.TiltRest)))
	}
	consider(m.wanderAt)
	return next
}
