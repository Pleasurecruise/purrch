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

type effects struct {
	hearts, zzz, dots          vec
	bubble                     vec
	ownHearts, ownZzz, ownDots bool
}

var (
	heartsFoot = vec{18, 15.5}
	zzzFoot    = vec{19.5, 19.5}
	dotsEdge   = vec{4.75, 3.5}
	bubbleFoot = vec{boxW / 2, 6}
)

func (p *Pet) effects() effects {
	if !isSprite(p.set) {
		return effects{}
	}
	c := clipOf(p.set, &p.m)
	if c == nil || len(c.Frames) == 0 {
		return effects{}
	}
	own := c.Prop == style.PropOwn
	a := p.m.act
	pose := c.Frames[0]
	b, h := pose.Bounds(), headOf(pose)
	if p.snap.Peek == behavior.Left && !p.snap.PeekExiting {
		b.X, h.X = boxW-b.X-b.W, boxW-h.X-h.W
	}
	return effects{
		hearts:    vec{h.X + h.W*0.6 - heartsFoot.x, h.Y - 1 - heartsFoot.y},
		zzz:       vec{h.X + h.W*0.6 - zzzFoot.x, h.Y + 2 - zzzFoot.y},
		dots:      vec{h.X - 1 - dotsEdge.x, h.Y + 1 - dotsEdge.y},
		bubble:    vec{h.X + h.W/2 - bubbleFoot.x, min(b.Y, h.Y) - 1 - bubbleFoot.y},
		ownHearts: own && a == act.Purr,
		ownZzz:    own && (a == act.Sleep || a == act.Dream || a == act.Doze),
		ownDots:   own && a == act.Thinking,
	}
}

func (p *Pet) stepEffects(dt time.Duration) bool {
	to, fx := p.effects(), &p.m.fx
	fx.ownHearts, fx.ownZzz, fx.ownDots = to.ownHearts, to.ownZzz, to.ownDots
	moving := false
	glide := func(at *vec, target vec, shown bool) {
		if !shown {
			*at = target
			return
		}
		*at = at.easeStandard(target, propEase, dt)
		if at.sub(target).length() < 0.05 {
			*at = target
			return
		}
		moving = true
	}
	glide(&fx.bubble, to.bubble, p.m.bubble.Kind != behavior.NoBubble)
	glide(&fx.dots, to.dots, p.snap.Thinking)
	glide(&fx.zzz, to.zzz, p.snap.Sleep != behavior.Awake)
	glide(&fx.hearts, to.hearts, p.snap.Purring)
	return moving
}
