package behavior

import (
	"math"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/ease"
)

// SleepAmount is how far asleep the snapshot's cat is.
func (s Snapshot) SleepAmount(t Tuning) float64 {
	switch s.Sleep {
	case FallingAsleep:
		return ease.Settle(progress(s.Now.Sub(s.SleepSince), t.FallAsleep))
	case Asleep:
		return 1
	case Waking:
		return s.SleepFrom * (1 - ease.Settle(progress(s.Now.Sub(s.SleepSince), t.WakeDuration)))
	}
	return 0
}

func progress(d, total time.Duration) float64 {
	if total <= 0 {
		return 1
	}
	return math.Max(0, math.Min(1, float64(d)/float64(total)))
}

func (m *Machine) advanceSleep(now time.Time) {
	switch m.s.Sleep {
	case Awake:
		if now.Before(m.sleepAt) {
			return
		}
		if m.blocksSleep() {
			m.sleepAt = now.Add(m.t.SleepRetry)
			return
		}
		m.s.Sleep = FallingAsleep
		m.s.SleepSince = m.sleepAt
		m.stopPurr()
	case FallingAsleep:
		if !now.Before(m.s.SleepSince.Add(m.t.FallAsleep)) {
			m.s.Sleep = Asleep
			m.s.SleepSince = m.s.SleepSince.Add(m.t.FallAsleep)
		}
	case Waking:
		if !now.Before(m.s.SleepSince.Add(m.t.WakeDuration)) {
			m.s.Sleep = Awake
			m.s.SleepFrom = 0
		}
	}
}

func (m *Machine) blocksSleep() bool {
	s := m.s
	return m.moving || s.Pressing || s.Scrolling || s.Purring || s.Pouncing || s.Dragging || s.Extension != NoExtension ||
		s.Action != NoAction || s.Cover != NotCovering || s.Peek != NoSide
}
