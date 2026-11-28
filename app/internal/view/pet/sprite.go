package pet

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/internal/act"
	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/app/internal/style"
)

func isSprite(set *style.Set) bool { return set != nil && set.Acts != nil }

func clipOf(set *style.Set, m *motionState) *style.Clip {
	if m.fidgeting && m.fidget < len(set.Fidgets) {
		return set.Fidgets[m.fidget]
	}
	if c := set.Acts[m.act]; c != nil {
		return c
	}
	return set.Acts[act.Idle]
}

func (m *motionState) stepAct(set *style.Set, s behavior.Snapshot, now time.Time) {
	if !isSprite(set) {
		return
	}
	a := s.Act
	if m.held || m.lift > 0 {
		a = act.Held
	}
	if a == act.Idle && m.act == act.Idle && !s.ReduceMotion {
		switch {
		case m.fidgeting && now.Before(m.fidgetEnd):
			return
		case m.fidgeting:
			m.fidgetRest(now)
			return
		case len(set.Fidgets) > 0 && !now.Before(m.nextFidget):
			m.fidget = int(spriteHash(now) % uint64(len(set.Fidgets)))
			f := set.Fidgets[m.fidget]
			m.fidgeting, m.actSince = true, now
			m.fidgetEnd = now.Add(time.Duration(len(f.Frames)*fidgetRuns) * f.Step)
			return
		}
	}
	if a == m.act && !m.fidgeting {
		return
	}
	m.act = a
	m.fidgetRest(now)
}

func (m *motionState) fidgetRest(now time.Time) {
	m.fidgeting, m.actSince = false, now
	m.nextFidget = now.Add(fidgetGapMin + time.Duration(spriteHash(now)%fidgetGapSpread)*time.Second)
}

func spriteHash(t time.Time) uint64 {
	n := uint64(t.UnixNano())
	n ^= n >> 33
	n *= 0xff51afd7ed558ccd
	n ^= n >> 33
	return n
}

func spriteFrame(set *style.Set, m *motionState, s behavior.Snapshot, now time.Time) *style.Pose {
	c := clipOf(set, m)
	if c == nil || len(c.Frames) == 0 {
		return nil
	}
	i := 0
	if len(c.Frames) > 1 && c.Step > 0 && (!s.ReduceMotion || m.act != act.Idle) {
		i = int(now.Sub(m.actSince)/c.Step) % len(c.Frames)
	}
	return c.Frames[i]
}

func (p *Pet) spriteFrame(f *frame, now time.Time) *style.Pose {
	f.mirror = p.snap.Peek == behavior.Left && !p.snap.PeekExiting
	if !p.snap.ReduceMotion {
		composeSprite(f, p.snap, &p.m, p.opts.Tuning, now)
	}
	return spriteFrame(p.set, &p.m, p.snap, now)
}

func (p *Pet) paintSprite(pt *ui.Painter, f frame, pl placement) {
	now := pt.Now()
	pose := p.spriteFrame(&f, now)
	if pose == nil {
		return
	}
	clock := time.Duration(now.UnixNano())
	b := pose.Bounds()
	withWhole(pt, pose, f, pl, 0, func() { drawBalloon(pt, pl, b, &p.m, clock) })
	drawCat(pt, pose, f, pl, 0)
	p.drawProp(pt, pose, f, pl, 0)
	switch {
	case p.snap.ReduceMotion:
	case p.m.act == act.Idle || p.m.act == act.Sleep:
		pt.AnimationFrameRate(30)
	default:
		pt.AnimationFrameRate(60)
	}
}
