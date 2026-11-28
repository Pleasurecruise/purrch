package behavior

import (
	"math"
	"time"
)

func (m *Machine) heatTarget(t time.Time) float64 {
	n := 0
	for _, k := range m.keys {
		if !k.After(t) && t.Sub(k) < m.t.HeatWindow {
			n++
		}
	}
	return HeatCurve(float64(n)/m.t.HeatWindow.Seconds(), m.t)
}

// HeatCurve maps keys per second to target heat.
func HeatCurve(kps float64, t Tuning) float64 {
	x := (kps - t.HeatStartKPS) / (t.HeatFullKPS - t.HeatStartKPS)
	x = math.Max(0, math.Min(1, x))
	return math.Pow(x, t.HeatExponent)
}

func (m *Machine) advanceHeat(now time.Time) {
	for len(m.keys) > 0 && now.Sub(m.keys[0]) >= m.t.HeatWindow+m.t.HeatStep {
		m.keys = m.keys[1:]
	}
	if m.s.Heat == 0 && len(m.keys) == 0 {
		m.heatAt = now
		return
	}
	for !now.Before(m.heatAt.Add(m.t.HeatStep)) {
		m.heatAt = m.heatAt.Add(m.t.HeatStep)
		target := m.heatTarget(m.heatAt)
		m.s.Heat += (target - m.s.Heat) * m.t.HeatFollow
		if target == 0 && m.s.Heat < 0.001 {
			m.s.Heat = 0
			if len(m.keys) == 0 {
				m.heatAt = now
				return
			}
		}
	}
}
