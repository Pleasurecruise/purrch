package pet

import (
	"math"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/app/internal/style"
)

func composeJump(f *frame, s behavior.Snapshot, t behavior.Tuning, now time.Time, clock time.Duration) {
	d := jumpTime(now.Sub(s.ActionSince), s.ActionRuns, t)
	f.jumpPx, _ = jumpOffset(d)
	if f.pose == style.PoseJumping {
		front := loop(jumpFrontKeys, clock, jumpFrontPeriod, linear)
		rear := loop(jumpRearKeys, clock, jumpRearPeriod, linear)
		f.turn("leg-fl", front)
		f.turn("leg-fr", -front)
		f.turn("leg-rl", rear)
		f.turn("leg-rr", -rear)
	}
	if s.OpenEyes {
		f.hide("eyes-closed")
	} else {
		f.hide("eyes-open")
	}
	f.moving = true
}

func composeDrink(f *frame, d time.Duration, t behavior.Tuning) {
	in := once(d, drinkLean, settle)
	if out := t.DrinkDuration - d; out < drinkLean {
		in = math.Min(in, once(out, drinkLean, settle))
	}
	f.layers["pupil-left"] = xform{}
	f.layers["pupil-right"] = xform{}
	f.layers["eyes-gaze"] = xform{}
	f.layers["face-gaze"] = xform{}
	f.layers["body"] = xform{}
	for _, id := range []string{"face-gaze", "tongue-layer"} {
		f.move(id, 0, 15*in)
		f.scale(id, 1-0.1*in, 1-0.1*in)
	}
	f.scale("body-grow", 1+0.2*in, 1+0.2*in)
	f.move("tail-rise", 0, -5*in)
	f.move("eyes-gaze", 0, 1.4*in)
	pupil := once(d, pupilTransition, easeOut)
	f.move("pupil-left", 0, drinkPupilDown*pupil)
	f.move("pupil-right", 0, drinkPupilDown*pupil)
	f.set("tail-sway", func(x *xform) { x.rotate = 0 })
	f.set("breathe", func(x *xform) { *x = xform{} })

	bowl := once(d, bowlIn, easeOut)
	if out := t.DrinkDuration - d; out < bowlIn {
		bowl = math.Min(bowl, once(out, bowlIn, easeOut))
	}
	f.set("water-bowl", func(x *xform) {
		x.alpha = bowl
		x.move.y += 2 * (1 - bowl)
	})
	if d < tongueDelay {
		f.hide("tongue")
	} else {
		lap := d - tongueDelay
		f.set("tongue", func(x *xform) {
			x.sy = loop(tongueKeys, lap, tonguePeriod, steppedNone(4))
			x.alpha = loop(tongueAlphaKeys, lap, tonguePeriod, steppedNone(4))
			x.hidden = x.alpha <= 0
		})
	}
	f.moving = true
}

func composeStretch(f *frame, d time.Duration, t behavior.Tuning) {
	x := math.Min(1, float64(d)/float64(t.StretchDuration))
	k := keyAt(stretchKeys, x, easeInOut)
	for id, p := range stretchParts {
		f.set(id, func(xf *xform) {
			xf.move = xf.move.add(p.move.scale(k))
			xf.rotate += p.rotate * k
			xf.sy = xf.scaleY() * (1 + (p.sy-1)*k)
		})
	}
	closed := keyAt(stretchEyeKeys, x, linear)
	f.set("eyes-open", func(xf *xform) { xf.alpha, xf.hidden = 1-closed, closed >= 1 })
	f.set("eyes-closed", func(xf *xform) { xf.alpha, xf.hidden = closed, closed <= 0 })
	for i := 1; i < len(stretchShiverAt); i++ {
		if x < stretchShiverAt[i] && x >= stretchShiverAt[i-1] {
			a, b := stretchShiver[i-1], stretchShiver[i]
			u := (x - stretchShiverAt[i-1]) / (stretchShiverAt[i] - stretchShiverAt[i-1])
			f.move("cat-content", a.x+(b.x-a.x)*u, a.y+(b.y-a.y)*u)
			break
		}
	}
	f.green = stretchGreenAt(d, t)
	f.moving = true
}

func stretchGreenAt(d time.Duration, t behavior.Tuning) float64 {
	cool := time.Duration(float64(t.StretchDuration) * 0.7)
	steps := func(d time.Duration) float64 { return math.Pow(1-stretchHeat, float64(d/heatStep)) }
	r := 1 - steps(min(d, cool))
	if d > cool {
		r *= steps(d - cool)
	}
	return quantize(math.Min(stretchGreen, r*stretchGreen))
}

func composeScroll(f *frame, s behavior.Snapshot, now time.Time) {
	d := now.Sub(s.ScrollSince)
	frames := time.Duration(math.Floor(float64(d)/float64(paperFrame))) * paperFrame
	u := math.Min(1, float64(frames)/float64(paperUnroll))
	rest := 1 - u
	height := paperStart + (paperEnd-paperStart)*(1-rest*rest*rest)
	f.scale("paper-strip", 1, height/paperFull)
	f.turn("paw-a", loop(pawAKeys, d, pawPeriod, linear))
	f.turn("paw-b", loop(pawBKeys, d, pawPeriod, linear))

	p := d % pulseEvery
	ear := stepped(scrollEarKeys, min(p, earPulse-1), earPulse, 2)
	if p >= earPulse {
		ear = 0
	}
	f.turn("ear-twitch-left", scrollEarDegrees*ear)
	f.turn("ear-twitch-right", -scrollEarDegrees*ear)
	f.move("ear-twitch-left", 0, -ear)
	f.move("ear-twitch-right", 0, -ear)
	tail := 0.0
	if p < tailPulse {
		tail = stepped(scrollEarKeys, p, tailPulse, 2)
	}
	f.turn("tail", scrollTailDegree*tail)
	f.move("tail", 0, -tail)
	speed := func(id string, at time.Duration, alpha, move []key) {
		if at < 0 || at >= speedPulse {
			f.hide(id)
			return
		}
		f.set(id, func(x *xform) {
			x.alpha = stepped(alpha, at, speedPulse, 3)
			x.move.y += stepped(move, at, speedPulse, 3)
			x.hidden = x.alpha <= 0
		})
	}
	speed("speed-a", p, speedAlphaAKeys, speedMoveAKeys)
	speed("speed-b", p-speedPulseDelay, speedAlphaBKeys, speedMoveBKeys)
	f.moving = true
}

func composePeek(f *frame, s behavior.Snapshot, t behavior.Tuning, now time.Time) {
	if s.PeekExiting {
		x := float64(now.Sub(s.PeekExitSince)) / float64(t.PeekExitHop)
		f.peekHop = keyAt(peekHopKeys, math.Min(1, x), peekHopCurve) * boxH
		f.moving = true
		return
	}
	if s.Peek == behavior.NoSide {
		return
	}
	f.hide("tail", "body", "keyboards")
	for id, at := range peekPaws {
		f.set(id, func(x *xform) {
			x.rotate = 90
			x.move = at
		})
	}
}

var peekHopCurve = cubicBezier(0.18, 0.9, 0.22, 1)
