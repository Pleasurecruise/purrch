package pet

import (
	"math"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/act"
	"github.com/Pleasurecruise/purrch/app/internal/behavior"
)

var wholeOnly = map[act.Act]bool{
	act.Morning: true, act.Lunch: true, act.Bedtime: true, act.Chime: true, act.Play: true, act.Daydream: true,
	act.Confirm: true, act.Fluster: true, act.Bounce: true, act.LookAround: true, act.Perk: true,
	act.Huff: true, act.Chase: true, act.Nuzzle: true,
	act.Slump: true, act.Doze: true, act.Juggle: true, act.Celebrate: true,
	act.Dizzy: true, act.Tumble: true, act.Wobble: true, act.Dropped: true,
}

func wave(t, period time.Duration) float64 {
	return math.Sin(2 * math.Pi * float64(t%period) / float64(period))
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func (x *xform) squash(sx, sy float64) { x.sx, x.sy = x.scaleX()*sx, x.scaleY()*sy }

func composeSprite(f *frame, s behavior.Snapshot, m *motionState, t behavior.Tuning, now time.Time) {
	composeWhole(f, m.act, now.Sub(m.actSince), s, m, t, now)
	f.moving = true
}

func composeWhole(f *frame, a act.Act, d time.Duration, s behavior.Snapshot, m *motionState, t behavior.Tuning, now time.Time) {
	clock := time.Duration(now.UnixNano())
	in := once(d, spriteBlend, easeOut)
	arc := 0.0
	if total := t.ExtensionDuration(s.Extension); total > 0 && d < total {
		arc = math.Sin(math.Pi * float64(d) / float64(total))
	}
	side := float64(s.ExtensionSide)
	if side == 0 {
		side = 1
	}
	w := &f.whole
	switch a {
	case act.Idle:
		b := wave(clock, spriteBreath)
		w.squash(1-0.012*b, 1+0.018*b)
		w.rotate += clamp(m.gaze.face.x*1.6, -3.5, 3.5)
		w.move.x += m.gaze.body.x
	case act.Typing:
		bob := math.Abs(wave(clock, 360*time.Millisecond))
		w.squash(1+0.02*bob, 1-0.03*bob)
	case act.TypingHot:
		w.move.x += 0.5 * wave(clock, 60*time.Millisecond) * in
		w.rotate += 1.5 * wave(clock, 90*time.Millisecond) * in
		w.squash(1+0.03*in, 1-0.03*in)
	case act.Scroll:
		w.rotate += 1.5 * wave(clock, 1600*time.Millisecond) * in
	case act.Thinking:
		w.rotate += 3 * wave(clock, 2400*time.Millisecond) * in
		w.move.y -= 0.6 * (1 + wave(clock, 1200*time.Millisecond)) * in
	case act.Held:
		swing := clamp(-m.chain.sumTo(chainSegments)*3, -25, 25) + 3*wave(clock, 1100*time.Millisecond)*in
		w.rotate += swing
		w.move.x -= spriteHang * math.Sin(swing*math.Pi/180)
	case act.Sleep, act.Dream:
		k := s.SleepAmount(t)
		b := wave(clock, spriteSleepBreath)
		w.squash(1+(0.04+0.02*b)*k, 1-(0.06-0.025*b)*k)
	case act.Purr:
		w.rotate += 4 * wave(clock, 700*time.Millisecond) * in
		w.squash(1+0.03*math.Abs(wave(clock, 700*time.Millisecond)), 1)
	case act.Knead:
		w.move.y += 0.6 * math.Abs(wave(clock, 500*time.Millisecond))
	case act.Content:
		w.squash(1+0.04*arc, 1-0.03*arc)
	case act.Done, act.FocusOver, act.BreakOver:
		if d < 900*time.Millisecond {
			w.move.y -= 5 * math.Abs(math.Sin(math.Pi*float64(d)/float64(450*time.Millisecond)))
		} else {
			w.move.y -= 0.8 * math.Abs(wave(clock, 800*time.Millisecond))
		}
	case act.NeedsYou, act.Reminder:
		a := 6*math.Exp(-float64(d)/float64(350*time.Millisecond)) + 1.2
		w.rotate += a * wave(d, 110*time.Millisecond)
	case act.Pounce:
		w.squash(1+0.08*in, 1-0.1*in)
		w.move.x += 0.8 * wave(clock, 500*time.Millisecond) * in
	case act.Stalk:
		w.squash(1+0.06*in, 1-0.08*in)
		w.move.x += 1.5 * side * arc
	case act.WalkLeft, act.WalkRight:
		step := math.Sin(2 * math.Pi * m.walkPhase)
		w.move.y -= 1.2 * math.Abs(step) * m.walkSpeed
		w.rotate += 3 * step * m.walkSpeed
	case act.Stretch:
		k := math.Sin(math.Pi * once(d, 1600*time.Millisecond, easeInOut))
		w.squash(1-0.06*k, 1+0.1*k)
	case act.Drink:
		w.rotate += 4 * once(d, 400*time.Millisecond, easeOut)
	case act.Fall:
		w.squash(1-0.04*in, 1+0.06*in)
	case act.HeadTilt:
		w.rotate += 8 * side * arc
	case act.ShakeOff:
		w.rotate += 7 * wave(d, 90*time.Millisecond) * arc
	case act.EarFlick:
		if d < 300*time.Millisecond {
			w.rotate += 2 * wave(d, 80*time.Millisecond)
		}
	case act.Yawn:
		w.squash(1-0.05*arc, 1+0.08*arc)
	case act.Startle:
		w.move.y -= 6 * math.Sin(math.Pi*math.Min(1, float64(d)/float64(350*time.Millisecond)))
	case act.LaoWu, act.Spinosaurus:
		w.squash(1+0.08*arc, 1+0.08*arc)
	case act.SlowBlink:
		w.squash(1+0.02*arc, 1-0.03*arc)
	case act.Groom:
		w.rotate -= 3 * side * arc
	case act.Greet:
		w.move.y -= 2 * arc
	case act.Paw:
		w.rotate += 5 * side * arc
	case act.Morning:
		k := math.Sin(math.Pi * once(d, 1800*time.Millisecond, easeInOut))
		w.squash(1-0.05*k, 1+0.09*k)
	case act.Lunch:
		w.move.y += 0.5 * math.Abs(wave(clock, 420*time.Millisecond)) * arc
	case act.Bedtime:
		w.rotate += 4 * arc
		w.squash(1+0.03*arc, 1-0.04*arc)
	case act.Chime:
		w.rotate += 3 * wave(d, 400*time.Millisecond) * arc
	case act.Play:
		w.move.x += 2 * wave(d, 900*time.Millisecond) * arc
		w.move.y -= 1.5 * math.Abs(wave(d, 450*time.Millisecond)) * arc
	case act.Daydream:
		w.rotate += 2 * wave(clock, 3000*time.Millisecond) * arc
		w.move.y -= 0.8 * arc
	case act.Confirm:
		w.move.y += 1.2 * math.Sin(math.Pi*once(d, 300*time.Millisecond, easeOut))
	case act.Fluster:
		w.move.x += 0.8 * wave(d, 80*time.Millisecond) * arc
	case act.Bounce:
		w.move.y -= 4 * math.Abs(math.Sin(math.Pi*float64(d)/float64(350*time.Millisecond))) * arc
	case act.LookAround:
		w.rotate += 4 * wave(d, 800*time.Millisecond) * arc
	case act.Perk:
		w.squash(1-0.03*arc, 1+0.06*arc)
	case act.Huff:
		w.squash(1+0.1*arc, 1+0.06*arc)
		w.move.x += 0.4 * wave(d, 120*time.Millisecond) * arc
	case act.Chase:
		w.rotate += 12 * side * math.Sin(2*math.Pi*float64(d)/float64(600*time.Millisecond)) * arc
	case act.Nuzzle:
		w.rotate += 3 * wave(clock, 900*time.Millisecond) * arc
		w.squash(1+0.02*arc, 1-0.02*arc)
	case act.Slump:
		w.squash(1+0.08*arc, 1-0.12*arc)
	case act.Doze:
		w.rotate += 3 * math.Max(0, wave(clock, 2600*time.Millisecond))
		w.squash(1.02, 0.97)
	case act.Juggle:
		w.move.x += 1.2 * wave(d, 300*time.Millisecond) * arc
		w.rotate += 3 * wave(d, 600*time.Millisecond) * arc
	case act.Dizzy:
		w.rotate += 8 * math.Sin(2*math.Pi*float64(d)/float64(700*time.Millisecond)) * arc
		w.move.x += 1.5 * math.Cos(2*math.Pi*float64(d)/float64(700*time.Millisecond)) * arc
	case act.Tumble:
		k := once(d, 900*time.Millisecond, easeOut)
		w.rotate += 25 * side * math.Sin(math.Pi*k)
		w.move.x += 6 * side * k * arc
	case act.Wobble:
		w.rotate += 6 * wave(d, 350*time.Millisecond) * arc
	case act.Dropped:
		w.squash(1+0.06*in, 1-0.04*in)
		w.rotate += 4 * wave(clock, 200*time.Millisecond) * in
	case act.Celebrate:
		w.move.y -= 6 * math.Abs(math.Sin(math.Pi*float64(d)/float64(500*time.Millisecond))) * arc
		w.rotate += 6 * wave(d, 1000*time.Millisecond) * arc
	}
}
