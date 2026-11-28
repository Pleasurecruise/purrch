package pet

import (
	"math"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/behavior"
)

func composeExtension(f *frame, s behavior.Snapshot, t behavior.Tuning, now time.Time) {
	if s.Extension != behavior.Spinosaurus {
		f.hide("spino-sail")
	}
	if s.Extension == behavior.NoExtension {
		return
	}
	d := now.Sub(s.ExtensionSince)
	total := t.ExtensionDuration(s.Extension)
	x := math.Min(1, float64(d)/float64(total))
	inOut := func(in, out time.Duration) float64 {
		switch {
		case d < in:
			return settle(float64(d) / float64(in))
		case d > total-out:
			return 1 - settle(float64(d-(total-out))/float64(out))
		}
		return 1
	}
	side := float64(s.ExtensionSide)
	f.moving = true
	switch s.Extension {
	case behavior.Spinosaurus:
		rise := inOut(420*time.Millisecond, 580*time.Millisecond)
		f.set("spino-sail", func(x *xform) {
			x.sy = math.Max(0.01, rise)
			if rise == 1 {
				x.rotate = stepped([]key{{0, -2}, {0.5, 2}, {1, -2}}, d, 480*time.Millisecond, 2)
			}
		})
		f.turn("face-gaze", -6*rise)
	case behavior.LaoWuMeow:
		look := inOut(220*time.Millisecond, 320*time.Millisecond)
		f.move("pupil-left", 2*side*look, 0)
		f.move("pupil-right", 2*side*look, 0)
		f.scale("eye-blink-left", 1, 1-0.55*look)
		f.scale("eye-blink-right", 1, 1-0.55*look)
		f.turn("face-gaze", -5*side*look)
		f.move("face-gaze", -0.8*side*look, 0)
		if side < 0 {
			f.turn("ear-twitch-left", -14*look)
		} else {
			f.turn("ear-twitch-right", 14*look)
		}
	case behavior.EarFlick:
		k := keyAt([]key{{0, 0}, {0.35, 1}, {1, 0}}, x, easeStandard)
		if side < 0 {
			f.turn("ear-twitch-left", -20*k)
		} else {
			f.turn("ear-twitch-right", 20*k)
		}
	case behavior.Startle:
		k := keyAt([]key{{0, 0}, {0.15, 1}, {1, 0}}, x, easeOut)
		f.whole.move = f.whole.move.add(vec{2 * side * k, -3 * k})
		f.turn("ear-twitch-left", -22*k)
		f.turn("ear-twitch-right", 22*k)
		f.move("tail-rise", 0, -4*k)
	case behavior.Stalk:
		c := inOut(400*time.Millisecond, 400*time.Millisecond)
		f.move("face-gaze", 0, 4*c)
		f.scale("body-grow", 1+0.06*c, 1-0.08*c)
		f.turn("tail-sway", stepped([]key{{0, -8}, {0.5, 8}, {1, -8}}, d, 300*time.Millisecond, 2)*c)
	case behavior.Greet:
		hop := keyAt([]key{{0, 0}, {0.25, 1}, {0.5, 0}, {1, 0}}, x, settle)
		lift := inOut(200*time.Millisecond, 400*time.Millisecond)
		f.whole.move = f.whole.move.add(vec{0, -4 * hop})
		f.move("tail-rise", 0, -3*lift)
		f.turn("tail-sway", 12*lift)
		f.move("ear-twitch-left", 0, -0.8*lift)
		f.move("ear-twitch-right", 0, -0.8*lift)
		f.turn("face-gaze", 6*keyAt([]key{{0, 0}, {0.4, 1}, {1, 0}}, x, easeInOut))
	case behavior.Content:
		f.turn("tail-sway", 10*math.Sin(2*math.Pi*2*x)*(1-x))
		squint := 1 - 0.4*inOut(300*time.Millisecond, 400*time.Millisecond)
		f.scale("eye-blink-left", 1, squint)
		f.scale("eye-blink-right", 1, squint)
	case behavior.Dream:
		k := keyAt([]key{{0, 0}, {0.3, 1}, {0.6, 0}, {1, 0}}, x, easeStandard)
		switch s.ExtensionKind {
		case 0:
			f.turn("ear-twitch-left", -12*k)
		case 1:
			f.turn("tail-sway", 14*k)
		default:
			f.turn("leg-fl", -10*k)
		}
	case behavior.ShakeOff:
		swing := math.Copysign(1, math.Sin(2*math.Pi*4*x)) * (1 - x)
		f.whole.rotate += 7 * swing
		f.move("body-grow", 0.8*swing, 0)
		f.turn("ear-twitch-left", -14*swing)
		f.turn("ear-twitch-right", -14*swing)
	case behavior.Groom:
		up := inOut(350*time.Millisecond, 400*time.Millisecond)
		rub := 0.0
		if up == 1 {
			rub = loop([]key{{0, 0}, {0.5, 1}, {1, 0}}, d, 500*time.Millisecond, easeInOut)
		}
		f.turn("leg-fl", 25*up)
		f.move("leg-fl", -3*up, (-10-2*rub)*up)
		f.turn("face-gaze", -6*up)
		f.move("face-gaze", 0, 1.5*up)
		f.move("tongue-layer", -1*up, 1.5*up)
		f.set("tongue", func(x *xform) {
			x.sy = 0.3 + 0.2*rub
			x.hidden = up < 1
		})
		f.scale("eye-blink-left", 1, 1-0.7*up)
		f.scale("eye-blink-right", 1, 1-0.7*up)
	case behavior.Yawn:
		open := keyAt([]key{{0, 0}, {0.3, 1}, {0.7, 1}, {1, 0}}, x, easeInOut)
		f.turn("face-gaze", -8*open)
		f.move("face-gaze", 0, -1.5*open)
		f.move("tongue-layer", 0, -1.5*open)
		f.set("tongue", func(x *xform) {
			x.sy = 0.4 * open
			x.hidden = open < 0.3
		})
		f.scale("eye-blink-left", 1, 1-0.9*open)
		f.scale("eye-blink-right", 1, 1-0.9*open)
		f.turn("ear-twitch-left", -10*open)
		f.turn("ear-twitch-right", 10*open)
		f.scale("whiskers-flex", 1+0.1*open, 1)
	case behavior.SlowBlink:
		shut := keyAt([]key{{0, 0}, {0.45, 1}, {0.6, 1}, {1, 0}}, x, easeInOut)
		f.scale("eye-blink-left", 1, 1-0.9*shut)
		f.scale("eye-blink-right", 1, 1-0.9*shut)
	case behavior.HeadTilt:
		tilt := inOut(300*time.Millisecond, 400*time.Millisecond)
		f.turn("face-gaze", 12*side*tilt)
		if side < 0 {
			f.move("ear-twitch-right", 0, -0.8*tilt)
		} else {
			f.move("ear-twitch-left", 0, -0.8*tilt)
		}
	case behavior.Paw:
		bat := keyAt([]key{{0, 0}, {0.15, 1}, {0.35, 0}, {0.5, 0}, {0.65, 1}, {0.85, 0}, {1, 0}}, x, easeStandard)
		f.turn("leg-fr", -60*bat)
		f.move("leg-fr", 3.5*bat, -4*bat)
		f.move("pupil-left", 0.6, 1)
		f.move("pupil-right", 0.6, 1)
	}
}
