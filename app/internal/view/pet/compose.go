package pet

import (
	"math"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/app/internal/style"
)

func (f *frame) set(id string, change func(*xform)) {
	x := f.layers[id]
	change(&x)
	f.layers[id] = x
}

func (f *frame) hide(ids ...string) {
	for _, id := range ids {
		f.set(id, func(x *xform) { x.hidden = true })
	}
}

func (f *frame) scale(id string, sx, sy float64) {
	f.set(id, func(x *xform) { x.sx, x.sy = x.scaleX()*sx, x.scaleY()*sy })
}

func (f *frame) move(id string, dx, dy float64) {
	f.set(id, func(x *xform) { x.move = x.move.add(vec{dx, dy}) })
}

func (f *frame) turn(id string, deg float64) {
	f.set(id, func(x *xform) { x.rotate += deg })
}

func compose(s behavior.Snapshot, m *motionState, t behavior.Tuning, now time.Time) frame {
	f := frame{layers: map[string]xform{}, pose: poseOf(s, t)}
	if m.held || m.lift > 0 {
		f.pose = style.PoseStretchEnd
		f.held, f.lift, f.chain = true, m.lift, &m.chain
	} else if m.crouching {
		f.pose = style.PoseJumpStart
	} else if m.airborne {
		f.pose = style.PoseJumping
	}
	clock := time.Duration(now.UnixNano())

	f.move("pupil-left", m.gaze.pupils.x, m.gaze.pupils.y)
	f.move("pupil-right", m.gaze.pupils.x, m.gaze.pupils.y)
	f.move("eyes-gaze", m.gaze.eyes.x, m.gaze.eyes.y)
	f.move("face-gaze", m.gaze.face.x, m.gaze.face.y)
	f.move("body", m.gaze.body.x, m.gaze.body.y)

	composeIdle(&f, s, m.idleWeight, clock)
	composeEyes(&f, s, t, now)
	composeSleep(&f, s, t)
	composePurr(&f, s, t, now)
	composeHunt(&f, s, t, now)

	switch s.Action {
	case behavior.Jump:
		composeJump(&f, s, t, now, clock)
	case behavior.Drink:
		composeDrink(&f, now.Sub(s.ActionSince), t)
	case behavior.Stretch:
		composeStretch(&f, now.Sub(s.ActionSince), t)
	}
	if s.Action != behavior.Drink {
		f.hide("water-bowl")
		if s.Extension != behavior.Groom && s.Extension != behavior.Yawn {
			f.hide("tongue-layer")
		}
	}
	if f.pose == style.PoseScroll {
		composeScroll(&f, s, now)
	} else {
		f.hide("speed-a", "speed-b")
	}
	if f.pose == style.PosePressLeft {
		blink := loop(blinkKeys, clock, blinkPeriod, easeStandard)
		f.scale("eye-blink-left", 1, blink)
		f.scale("eye-blink-right", 1, blink)
	}
	composeHop(&f, m, now)
	composePeek(&f, s, t, now)
	composeExtension(&f, s, t, now)
	if wholeOnly[s.Act] && !s.ReduceMotion {
		composeWhole(&f, s.Act, now.Sub(s.ExtensionSince), s, m, t, now)
		f.moving = true
	}
	composeWalk(&f, m)

	f.heat = quantize(math.Min(0.7, s.Heat*0.7))
	if !s.ReduceMotion && !f.held && s.Action != behavior.Stretch {
		f.steam = quantize(math.Max(0, math.Min(1, (s.Heat-0.62)*2.63)))
	}
	f.hearts = s.Purring && s.Sleep == behavior.Awake && !f.held && s.Action == behavior.NoAction &&
		!s.Pressing && !s.Scrolling && !s.Pouncing
	f.zzz = s.Sleep == behavior.FallingAsleep || s.Sleep == behavior.Asleep
	f.dots = s.Thinking && !s.Scrolling && !f.held && s.Action != behavior.Stretch && s.Action != behavior.Drink

	f.whole.sx, f.whole.sy = f.whole.scaleX()*(1+m.squash.x), f.whole.scaleY()*(1+m.squash.y)
	f.mirror = m.facing == behavior.Left
	if s.Peek == behavior.Left && !s.PeekExiting {
		f.mirror = true
	}
	if f.held || f.steam > 0 || f.heat > 0 || f.hearts || f.zzz || f.dots || s.Purring || s.Pouncing ||
		!s.PounceEnded.IsZero() && now.Sub(s.PounceEnded) < t.PounceReturn+pupilTransition {
		f.moving = true
	}
	return f
}

func quantize(v float64) float64 { return math.Round(v/heatQuantum) * heatQuantum }

func composeIdle(f *frame, s behavior.Snapshot, w float64, clock time.Duration) {
	if w <= 0 {
		return
	}
	breath := loop(breathKeys, clock, breathPeriod, easeInOut) * w
	f.scale("breathe", 1+0.015*breath, 1-0.015*breath)
	f.move("breathe", 0, 0.4*breath)
	f.turn("tail-sway", loop(tailKeys, clock, tailPeriod, easeInOut)*w)
	f.scale("whiskers-flex", 1+(loop(whiskerKeys, clock, whiskerPeriod, easeInOut)-1)*w, 1)
	f.turn("ear-twitch-left", loop(earLeftKeys, clock, earLeftPeriod, easeStandard)*w)
	f.turn("ear-twitch-right", loop(earRightKeys, clock, earRightPeriod, easeStandard)*w)
	blink := 1 + (loop(blinkKeys, clock, blinkPeriod, easeStandard)-1)*w
	f.scale("eye-blink-left", 1, blink)
	f.scale("eye-blink-right", 1, blink)
}

func composeEyes(f *frame, s behavior.Snapshot, t behavior.Tuning, now time.Time) {
	closing, to, closed := 0.0, 1.0, false
	switch {
	case s.Sleep == behavior.Asleep:
		closed = true
	case s.Sleep == behavior.FallingAsleep:
		d := now.Sub(s.SleepSince)
		closing, to, closed = once(d, sleepEyeClose, easeOut), 0.18, d >= sleepEyeClose
	case s.Purring:
		d := now.Sub(s.PurrSince)
		closing, to, closed = once(d, purrEyeClose, easeOut), 0.24, d >= purrEyeClose
	}
	if closed {
		f.hide("eye-blink-left", "eye-blink-right")
	} else {
		f.hide("eye-closed")
		k := 1 - (1-to)*closing
		f.scale("eye-blink-left", 1, k)
		f.scale("eye-blink-right", 1, k)
	}
}

func composeSleep(f *frame, s behavior.Snapshot, t behavior.Tuning) {
	k := s.SleepAmount(t)
	if k <= 0 {
		return
	}
	f.move("face-gaze", 0, 11*k)
	f.scale("face-gaze", 1-0.1*k, 1-0.1*k)
	f.scale("body-grow", 1+0.16*k, 1+0.16*k)
	f.move("tail-rise", 0, -3*k)
}

func composePurr(f *frame, s behavior.Snapshot, t behavior.Tuning, now time.Time) {
	if !s.Purring {
		return
	}
	d := now.Sub(s.PurrSince)
	f.move("whiskers", 0, stepped(purrWhiskerKeys, d, purrWhiskerPeriod, 2))
	f.move("face-gaze", s.LeanX, s.LeanY+stepped(purrFaceKeys, d, purrFacePeriod, 2))
	f.set("tail-sway", func(x *xform) { x.rotate = stepped(purrTailKeys, d, purrTailPeriod, 2) })
	if kd := d - t.KneadAfter; kd >= 0 {
		f.move("leg-fl", 0, -1.2*stepped(kneadKeys, kd, kneadPeriod, 2))
		f.move("leg-fr", 0, -1.2*stepped(kneadKeys, kd+kneadPeriod/2, kneadPeriod, 2))
	}
}

func composeHunt(f *frame, s behavior.Snapshot, t behavior.Tuning, now time.Time) {
	crouch, pupil := 0.0, 0.0
	switch {
	case s.Pouncing:
		d := now.Sub(s.PounceSince)
		crouch = once(d, t.PounceCrouch, easeOut)
		pupil = once(d, pupilTransition, easeOut)
		f.move("body", loop(huntWiggleKeys, d, huntWigglePeriod, easeInOut), 0)
		if d > huntTailDelay {
			f.set("tail-sway", func(x *xform) {
				x.rotate = 0
				x.move.x += loop(huntWiggleKeys, d-huntTailDelay, huntWigglePeriod, easeInOut)
			})
		}
		f.set("breathe", func(x *xform) { *x = xform{} })
	case !s.PounceEnded.IsZero():
		d := now.Sub(s.PounceEnded)
		crouch = 1 - once(d, t.PounceReturn, easeOut)
		pupil = 1 - once(d, pupilTransition, easeOut)
		if d < t.PounceReturn {
			f.set("breathe", func(x *xform) { *x = xform{} })
			f.set("tail-sway", func(x *xform) { x.rotate = 0 })
		}
	}
	if crouch > 0 {
		f.move("face-gaze", 0, 11*crouch)
		f.scale("body-grow", 1+0.2*crouch, 1+0.2*crouch)
		f.move("tail-rise", 0, -5*crouch)
	}
	if pupil > 0 {
		k := 1 + (huntPupilScale-1)*pupil
		f.scale("pupil-left", k, k)
		f.scale("pupil-right", k, k)
	}
}

func idleWanted(s behavior.Snapshot, m *motionState, cursorDistance float64) bool {
	return !s.ReduceMotion && s.Sleep == behavior.Awake && !s.Pouncing && s.Action != behavior.Drink &&
		cursorDistance <= idleNear && !m.held && m.lift == 0 && m.walkSpeed == 0
}

func composeWalk(f *frame, m *motionState) {
	if m.walkSpeed <= 0 {
		return
	}
	a := 18 * m.walkSpeed * math.Sin(2*math.Pi*m.walkPhase)
	bob := 0.15 * m.walkSpeed * math.Abs(math.Sin(2*math.Pi*m.walkPhase))
	f.turn("leg-fl", a)
	f.turn("leg-rr", a)
	f.turn("leg-fr", -a)
	f.turn("leg-rl", -a)
	f.move("breathe", 0, -bob)
	f.turn("tail-sway", -a*0.4)
	f.moving = true
}

func composeHop(f *frame, m *motionState, now time.Time) {
	switch m.bubble.Kind {
	case behavior.BubbleFocusOver, behavior.BubbleBreakOver:
	default:
		return
	}
	d := now.Sub(m.bubbleSince)
	if d < 0 || d >= time.Duration(hopRuns)*hopPeriod {
		return
	}
	k := stepped(hopKeys, d, hopPeriod, 2)
	f.jumpPx += hopPx * k
	f.whole.sx, f.whole.sy = f.whole.scaleX()*(1+hopScale*k), f.whole.scaleY()*(1+hopScale*k)
	f.moving = true
}
