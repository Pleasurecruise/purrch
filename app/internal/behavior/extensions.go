package behavior

import (
	"math"
	"time"
)

// Extend plays an extension the user asked for: double-click or long press,
// toward side where it has one.
func (m *Machine) Extend(e Extension, side Side) {
	now := m.clock.Now()
	m.advance(now)
	m.lastTouch = now
	if m.s.Purring {
		m.stopPurr()
	}
	m.start(now, e, side, 0)
}

// GlobalClick reports a click away from the cat, on its side.
func (m *Machine) GlobalClick(side Side) {
	now := m.clock.Now()
	m.advance(now)
	m.start(now, EarFlick, side, 0)
}

// Near reports where the cursor is from the cat's head, in cat sizes, x to
// the right and y down.
func (m *Machine) Near(x, y float64) {
	now := m.clock.Now()
	m.nearX, m.nearY, m.nearAt = x, y, now
	m.restSeen, m.trig.nuzzled = false, false
	m.watchCircle(now, x, y)
}

// Landed reports a landing after a fall of px.
func (m *Machine) Landed(px float64) {
	now := m.clock.Now()
	m.advance(now)
	shaken := !m.trig.shakenAt.IsZero() && now.Sub(m.trig.shakenAt) <= m.t.LandingWithin
	flung := !m.trig.flungAt.IsZero() && now.Sub(m.trig.flungAt) <= m.t.LandingWithin
	m.trig.shakenAt, m.trig.flungAt, m.trig.droppedAt = time.Time{}, time.Time{}, time.Time{}
	switch {
	case shaken:
		m.start(now, Dizzy, NoSide, 0)
	case flung:
		m.start(now, Tumble, NoSide, 0)
	case px >= m.t.ShakeOffFall:
		m.start(now, ShakeOff, NoSide, 0)
	case now.Sub(m.dragEndedAt) <= m.t.GroomAfterDrop && m.rng.Float64() < m.t.GroomChance:
		m.start(now, Groom, NoSide, 0)
	}
}

// AtEdge reports the cat stopped at the end of a window top, facing side.
func (m *Machine) AtEdge(side Side) {
	now := m.clock.Now()
	m.advance(now)
	m.start(now, Paw, side, 0)
}

func (m *Machine) start(now time.Time, e Extension, side Side, kind uint8) bool {
	if e == NoExtension || m.s.Extension != NoExtension || now.Before(m.rested[e]) {
		return false
	}
	if e == Dream {
		if m.s.Sleep != Asleep {
			return false
		}
	} else if !m.canExtend(e) {
		return false
	}
	m.rested[e] = now.Add(m.t.ExtensionDuration(e) + m.t.extensionRest(e))
	m.s.ExtensionSeq++
	m.s.LastExtension = e
	if m.s.ReduceMotion {
		return true
	}
	m.s.Extension, m.s.ExtensionSince, m.s.ExtensionSide, m.s.ExtensionKind = e, now, side, kind
	return true
}

func (m *Machine) watchCursor(now time.Time, speed float64) {
	if now.Sub(m.nearAt) > 100*time.Millisecond {
		m.stalkFrom = time.Time{}
		return
	}
	dist := math.Hypot(m.nearX, m.nearY)
	toward := Right
	if m.nearX < 0 {
		toward = Left
	}
	if speed > m.t.StartleSpeed && dist < m.t.StartleNear && !m.s.Pouncing {
		m.start(now, Startle, -toward, 0)
		return
	}
	stalking := speed > m.t.StalkSlow && speed < m.t.StalkFast && dist >= m.t.StalkNear &&
		dist <= m.t.StalkFar && m.nearY > -0.1
	switch {
	case !stalking:
		m.stalkFrom = time.Time{}
	case m.stalkFrom.IsZero():
		m.stalkFrom = now
	case now.Sub(m.stalkFrom) >= m.t.StalkHold:
		if m.start(now, Stalk, toward, 0) {
			m.stalkFrom = time.Time{}
		}
	}
}

func (m *Machine) advanceExtensions(now time.Time) {
	if m.s.Extension != NoExtension && !now.Before(m.s.ExtensionSince.Add(m.t.ExtensionDuration(m.s.Extension))) {
		m.s.Extension = NoExtension
	}
	if !m.greetAt.IsZero() && !now.Before(m.greetAt) {
		m.greetAt = time.Time{}
		m.start(now, Greet, NoSide, 0)
	}
	if !m.yawnAt.IsZero() && !now.Before(m.yawnAt) {
		m.yawnAt = time.Time{}
		m.start(now, Yawn, NoSide, 0)
	}
	if !m.groomBy.IsZero() {
		if now.After(m.groomBy) || m.start(now, Groom, NoSide, 0) {
			m.groomBy = time.Time{}
		}
	}
	m.watchRest(now)
	if m.s.Sleep != Asleep {
		m.dreamAt = time.Time{}
		return
	}
	if m.dreamAt.IsZero() {
		m.dreamAt = m.s.SleepSince.Add(m.t.DreamAfter + m.dreamGap())
	}
	if !now.Before(m.dreamAt) {
		m.start(now, Dream, NoSide, uint8(m.rng.IntN(3)))
		m.dreamAt = now.Add(m.dreamGap())
	}
}

func (m *Machine) dreamGap() time.Duration {
	return m.t.DreamMinGap + time.Duration(m.rng.Int64N(int64(m.t.DreamMaxGap-m.t.DreamMinGap)+1))
}

func (m *Machine) wake(now time.Time) {
	if m.s.Extension == Dream {
		m.s.Extension = NoExtension
	}
	slept := now.Sub(m.s.SleepSince)
	switch {
	case m.s.Sleep != Asleep:
	case slept >= m.t.GreetAfter:
		m.greetAt = now.Add(m.t.WakeDuration)
	case slept >= m.t.YawnAfter:
		m.yawnAt = now.Add(m.t.WakeDuration)
	}
}

func (m *Machine) canExtend(e Extension) bool {
	if !whileBusy[e] {
		return m.canPurr()
	}
	s := m.s
	return !m.moving && !s.Dragging && s.Peek == NoSide && s.Action == NoAction && s.Cover == NotCovering &&
		s.Sleep == Awake && !s.Pouncing && s.Extension == NoExtension
}

func (m *Machine) watchRest(now time.Time) {
	if m.nearAt.IsZero() {
		return
	}
	still := now.Sub(m.nearAt)
	if m.trig.over && !m.trig.nuzzled && still >= m.t.NuzzleRest && m.start(now, Nuzzle, NoSide, 0) {
		m.trig.nuzzled = true
	}
	if m.restSeen {
		return
	}
	dist := math.Hypot(m.nearX, m.nearY)
	toward := Right
	if m.nearX < 0 {
		toward = Left
	}
	switch {
	case dist < m.t.BlinkNear && still >= m.t.BlinkRest:
		m.restSeen = true
		m.start(now, SlowBlink, NoSide, 0)
	case dist >= m.t.BlinkNear && dist <= m.t.TiltFar && math.Abs(m.nearY) < 0.6 && still >= m.t.TiltRest:
		m.restSeen = true
		m.start(now, HeadTilt, toward, 0)
	}
}

func (m *Machine) endDrink(now time.Time) { m.groomBy = now.Add(m.t.CoverLead + m.t.GroomAfterDrop) }

func (m *Machine) endPurr(now time.Time) {
	if now.Sub(m.s.PurrSince) >= m.t.ContentAfter {
		m.stopPurr()
		m.start(now, Content, NoSide, 0)
		return
	}
	m.stopPurr()
}

// ExtensionDuration is how long an extension plays.
func (t Tuning) ExtensionDuration(e Extension) time.Duration { return t.Extensions[e].Duration }

func (t Tuning) extensionRest(e Extension) time.Duration { return t.Extensions[e].Rest }
