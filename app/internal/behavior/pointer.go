package behavior

import (
	"math"
	"time"
)

// CursorStep takes one 60 Hz step of the cursor: how far it moved, in px.
func (m *Machine) CursorStep(dx, dy float64) {
	now := m.clock.Now()
	m.advance(now)
	speed := math.Hypot(dx, dy)
	if speed > 0 {
		m.noteInput(now)
	}
	prev := math.Hypot(m.lastVX, m.lastVY)
	reversed := prev > 0 && speed > 0 && (dx*m.lastVX+dy*m.lastVY)/(speed*prev) < -0.28
	accel := math.Max(0, speed-prev)
	m.lastVX, m.lastVY = dx, dy
	m.energy *= m.t.ShakeDecay
	if m.canPounce() && speed > m.t.ShakeSpeed {
		over := speed - m.t.ShakeSpeed
		m.energy += math.Min(0.22, over/42)
		if reversed && speed > m.t.ShakeSpeed*1.28 {
			m.energy += math.Min(0.42, over/34+0.12)
		}
		if accel > 14 {
			m.energy += math.Min(0.18, accel/52)
		}
		if speed > m.t.ShakeSpeed*3.2 && accel > 18 {
			m.energy += 0.28
		}
	}
	if m.energy >= m.t.ShakeEnergy {
		m.energy = m.t.ShakeEnergy * 0.35
		if m.canPounce() {
			m.s.Pouncing = true
			m.s.PounceSince = now
			m.pounceUntil = now.Add(m.t.PounceDuration)
			m.stopPurr()
		}
	}
	m.watchCursor(now, speed)
}

// ShakeEnergy is the current shake energy, for tests.
func (m *Machine) ShakeEnergy() float64 { return m.energy }

func (m *Machine) endPounce(at time.Time) {
	if m.s.Pouncing {
		m.s.Pouncing = false
		m.s.PounceEnded = at
	}
}

func (m *Machine) canPounce() bool {
	s := m.s
	return !m.moving && !s.Pouncing && !s.Dragging && s.Action == NoAction && s.Cover == NotCovering &&
		s.Peek == NoSide && s.Sleep == Awake
}

// Pointer reports the cursor over the cat's box at nx, ny (fractions of
// the box), or that it left the box.
func (m *Machine) Pointer(nx, ny float64, over bool) {
	now := m.clock.Now()
	m.advance(now)
	if over {
		m.lastTouch = now
	}
	m.trig.over = over
	inHead := over && m.inHead(nx, ny)
	if !inHead {
		if m.s.Purring && m.purrLeaveAt.IsZero() {
			m.purrLeaveAt = now.Add(m.t.PurrStopLeft)
		}
		return
	}
	m.purrLeaveAt = time.Time{}
	if !m.canPurr() {
		return
	}
	if !m.s.Purring {
		m.s.Purring = true
		m.s.PurrSince = now
		m.purrStopAt = now.Add(m.t.PurrStopStill)
		m.purrPushedAt = now
	} else if now.Sub(m.purrPushedAt) >= m.t.PurrPushEvery {
		m.purrStopAt = now.Add(m.t.PurrStopStill)
		m.purrPushedAt = now
	}
	if m.leanAt.IsZero() || now.Sub(m.leanAt) >= m.t.LeanEvery {
		lx := max(-1, min(1, (nx-m.t.HeadCenterX)/m.t.HeadRadiusX)) * m.t.LeanX
		ly := max(-1, min(1, (ny-m.t.HeadCenterY)/m.t.HeadRadiusY)) * m.t.LeanY
		if math.Abs(lx-m.s.LeanX) >= m.t.LeanMinChange || math.Abs(ly-m.s.LeanY) >= m.t.LeanMinChange {
			m.s.LeanX, m.s.LeanY = lx, ly
			m.leanAt = now
		}
	}
}

func (m *Machine) inHead(nx, ny float64) bool {
	dx := (nx - m.t.HeadCenterX) / m.t.HeadRadiusX
	dy := (ny - m.t.HeadCenterY) / m.t.HeadRadiusY
	return dx*dx+dy*dy <= 1
}

func (m *Machine) canPurr() bool {
	s := m.s
	return !m.moving && !s.Dragging && s.Peek == NoSide && s.Action == NoAction && s.Cover == NotCovering &&
		!s.Pressing && !s.Scrolling && s.Sleep == Awake && !s.Pouncing && s.Extension == NoExtension
}

func (m *Machine) stopPurr() {
	m.s.Purring = false
	m.s.LeanX, m.s.LeanY = 0, 0
	m.purrStopAt, m.purrLeaveAt, m.leanAt = time.Time{}, time.Time{}, time.Time{}
}

// DragStarted reports that a drag of the cat began.
func (m *Machine) DragStarted() {
	now := m.clock.Now()
	m.advance(now)
	m.noteInput(now)
	m.lastTouch = now
	m.s.Dragging = true
	m.s.MenuBlocked = true
	if m.s.Action == Jump && m.s.Cover == NotCovering {
		m.s.Action = NoAction
	}
	m.stopPurr()
	m.endPounce(now)
	m.energy, m.lastVX, m.lastVY = 0, 0, 0
}

// DragEnded reports the drop. peek is the edge the cat was dropped over,
// or NoSide.
func (m *Machine) DragEnded(peek Side) {
	now := m.clock.Now()
	m.advance(now)
	m.s.Dragging = false
	m.dragEndedAt = now
	m.lastTouch = now
	if peek != NoSide {
		m.enterPeek(peek)
	}
}

// Clicked reports a click on the cat: it leaves edge peek.
func (m *Machine) Clicked() {
	now := m.clock.Now()
	m.advance(now)
	m.lastTouch = now
	if m.s.Peek != NoSide {
		m.exitPeek(now)
		return
	}
	m.watchClicks(now)
}

// PeekOverhangReached tells whether a cat of size px sticking out by overhang px
// past a screen edge snaps into peek.
func (t Tuning) PeekOverhangReached(overhang, size float64) bool {
	return overhang >= math.Max(t.PeekOverhangMin, t.PeekOverhang*size)
}

func (m *Machine) enterPeek(side Side) {
	m.s.Peek = side
	m.s.PeekExiting = false
	m.stopPurr()
	m.s.Pressing, m.s.Scrolling = false, false
}

func (m *Machine) exitPeek(now time.Time) {
	if m.s.Peek == NoSide || m.s.PeekExiting {
		return
	}
	m.s.PeekExiting = true
	m.s.PeekExitSince = now
}
