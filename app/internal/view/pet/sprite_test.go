package pet

import (
	"image/png"
	"io/fs"
	"math"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/assets"
	"github.com/Pleasurecruise/purrch/app/internal/act"
	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/app/internal/style"
)

func spriteSet(t *testing.T, id string) *style.Set {
	t.Helper()
	if set := builtSets[id]; set != nil {
		return set
	}
	sub, _ := fs.Sub(assets.Styles, "styles")
	s, err := style.Load(sub, id)
	if err != nil {
		t.Fatal(err)
	}
	set, err := s.Build(s.Colors())
	if err != nil {
		t.Fatal(err)
	}
	builtSets[id] = set
	return set
}

func TestSpriteCoverage(t *testing.T) {
	for _, id := range []string{"monthly-salary-cat", "clawd", "capoo"} {
		set := spriteSet(t, id)
		for _, a := range act.All() {
			if set.Acts[a] == nil {
				t.Errorf("%s: no clip for act %s", id, a)
			}
		}
	}
}

func TestSpriteFrames(t *testing.T) {
	set := spriteSet(t, "monthly-salary-cat")
	start := time.Unix(1000, 0)
	m := motionState{}
	m.stepAct(set, behavior.Snapshot{Act: act.Idle}, start)
	idle := set.Acts[act.Idle]
	if f := spriteFrame(set, &m, behavior.Snapshot{}, start); f != idle.Frames[0] {
		t.Error("idle does not start on its first frame")
	}
	if f := spriteFrame(set, &m, behavior.Snapshot{}, start.Add(idle.Step*time.Duration(len(idle.Frames)+1))); f != idle.Frames[1] {
		t.Error("idle does not loop")
	}
	if f := spriteFrame(set, &m, behavior.Snapshot{ReduceMotion: true}, start.Add(idle.Step*time.Duration(len(idle.Frames)+1))); f != idle.Frames[0] {
		t.Error("idle plays with reduce motion")
	}
	later := start.Add(time.Second)
	m.stepAct(set, behavior.Snapshot{Act: act.Typing}, later)
	if m.act != act.Typing || !m.actSince.Equal(later) {
		t.Errorf("clip %s since %v after typing starts", m.act, m.actSince)
	}
	m.stepAct(set, behavior.Snapshot{Act: act.Typing}, later.Add(time.Second))
	if !m.actSince.Equal(later) {
		t.Error("an unchanged clip starts over")
	}
	if n := len(set.Acts[act.Jump].Frames); n != 1 {
		t.Errorf("a single-frame clip plays %d frames", n)
	}
}

func TestFidgets(t *testing.T) {
	set := spriteSet(t, "monthly-salary-cat")
	now := time.Unix(2000, 0)
	m := motionState{}
	m.stepAct(set, behavior.Snapshot{Act: act.Idle}, now)
	if m.nextFidget.Before(now.Add(fidgetGapMin)) {
		t.Fatalf("fidget due %v after idle starts", m.nextFidget.Sub(now))
	}
	at := m.nextFidget
	m.stepAct(set, behavior.Snapshot{Act: act.Idle}, at)
	if !m.fidgeting || m.act != act.Idle || clipOf(set, &m) != set.Fidgets[m.fidget] {
		t.Fatalf("fidgeting %v, act %s when the fidget is due", m.fidgeting, m.act)
	}
	m.stepAct(set, behavior.Snapshot{Act: act.Idle}, at.Add(100*time.Millisecond))
	if !m.fidgeting {
		t.Error("the fidget stops early")
	}
	m.stepAct(set, behavior.Snapshot{Act: act.Idle}, m.fidgetEnd)
	if m.fidgeting || m.act != act.Idle || !m.nextFidget.After(m.fidgetEnd) {
		t.Errorf("fidgeting %v, act %s after the fidget ends", m.fidgeting, m.act)
	}
	m.fidgeting = true
	m.fidgetEnd = now.Add(time.Hour)
	m.stepAct(set, behavior.Snapshot{Act: act.Typing}, now)
	if m.act != act.Typing {
		t.Error("typing waits for the fidget")
	}
}

func TestSpriteMotion(t *testing.T) {
	tu := behavior.DefaultTuning()
	start := time.Unix(3000, 0)
	shake := func(d time.Duration) float64 {
		peak := 0.0
		for i := range 11 {
			f := frame{layers: map[string]xform{}}
			composeSprite(&f, behavior.Snapshot{}, &motionState{act: act.NeedsYou, actSince: start}, tu, start.Add(d+time.Duration(i)*10*time.Millisecond))
			peak = math.Max(peak, math.Abs(f.whole.rotate))
		}
		return peak
	}
	if early, late := shake(0), shake(2*time.Second); early <= late*2 {
		t.Errorf("alert shake %.1f° at first, %.1f° later; want it to settle", early, late)
	}
	m := &motionState{act: act.Held, actSince: start}
	m.chain.offset[0] = 4
	f := frame{layers: map[string]xform{}}
	composeSprite(&f, behavior.Snapshot{}, m, tu, start)
	if f.whole.rotate >= 0 || f.whole.move.x <= 0 {
		t.Errorf("dragged right, held cat turns %.1f° and moves %.1f; want it to swing behind", f.whole.rotate, f.whole.move.x)
	}
	f = frame{layers: map[string]xform{}}
	composeSprite(&f, behavior.Snapshot{}, &motionState{act: act.Done, actSince: start}, tu, start.Add(225*time.Millisecond))
	if f.whole.move.y > -4 {
		t.Errorf("done hop at its top is %.1f units", f.whole.move.y)
	}
}

func TestSpriteDraws(t *testing.T) {
	for _, id := range []string{"monthly-salary-cat", "clawd", "capoo"} {
		p, _, _ := newPet(t)
		p.SetStyle(spriteSet(t, id), nil, nil)
		p.snap.Pressing = true
		tt := tester(t, p)
		x, y := head()
		if !p.hit(p.layout(p.last), float64(x), float64(y+10*testK)) {
			t.Errorf("%s: no hit on the body", id)
		}
		if out := os.Getenv("SPRITE_PNG"); out != "" {
			w, _ := os.Create(out + "-" + id + ".png")
			_ = png.Encode(w, tt.Image())
			w.Close()
		}
	}
}

func TestPropsDraw(t *testing.T) {
	out := os.Getenv("SPRITE_PNG")
	for _, c := range []struct {
		id   string
		act  act.Act
		snap behavior.Snapshot
	}{
		{"monthly-salary-cat", act.Rise, behavior.Snapshot{}},
		{"monthly-salary-cat", act.Idle, behavior.Snapshot{}},
		{"monthly-salary-cat", act.Typing, behavior.Snapshot{Pressing: true}},
		{"monthly-salary-cat", act.Sleep, behavior.Snapshot{}},
	} {
		p, _, _ := newPet(t)
		set := spriteSet(t, c.id)
		p.SetStyle(set, nil, nil)
		p.snap = c.snap
		p.m.act, p.m.actSince, p.m.rising = c.act, time.Unix(0, 0), c.act == act.Rise
		if c.act == act.Rise {
			p.m.balloon = 1
		}
		pl := placement{originX: marginLeft * float64(testK), originY: marginTop * float64(testK), k: float64(testK)}
		tt := ui.NewTester(func(ctx *ui.Context) {
			ctx.Root().Background(ui.Transparent)
			ui.Box(ctx).Absolute().Fill().Draw(func(pt *ui.Painter, _ ui.Rect) {
				p.paintSprite(pt, frame{layers: map[string]xform{}}, pl)
			})
		}, testW, testH)
		tt.Frame()
		if out != "" {
			w, _ := os.Create(out + "-" + c.id + "-" + string(c.act) + ".png")
			_ = png.Encode(w, tt.Image())
			w.Close()
		}
	}
}

func TestBalloon(t *testing.T) {
	set := blackCat(t)
	m := motionState{act: act.Rise, rising: true}
	for range 30 {
		m.stepBalloon(set, frame60)
	}
	if m.balloon < 0.95 || m.balloonGone != 0 {
		t.Fatalf("held balloon %.2f, drifted %.1f", m.balloon, m.balloonGone)
	}
	m.rising, m.act = false, act.Jump
	prev := m.balloon
	m.stepBalloon(set, frame60)
	if m.balloon >= prev || m.balloon < prev*0.8 || m.balloonGone <= 0 {
		t.Errorf("let go: %.2f to %.2f, drift %.2f; want a gentle fade as it floats up", prev, m.balloon, m.balloonGone)
	}
	for range 600 {
		m.stepBalloon(set, frame60)
	}
	if m.balloon != 0 || m.balloonGone != 0 {
		t.Errorf("balloon %.2f still there", m.balloon)
	}
	if m.stepBalloon(spriteSet(t, "monthly-salary-cat"), frame60) {
		t.Error("no balloon still asks for frames")
	}
}

func TestPropFade(t *testing.T) {
	m := motionState{}
	for range 40 {
		m.stepProp(act.Lunch, false, frame60)
	}
	if m.prop != "onigiri" || m.propAlpha < 0.95 {
		t.Fatalf("lunch prop %q at %.2f", m.prop, m.propAlpha)
	}
	m.stepProp(act.Celebrate, false, frame60)
	if m.prop != "onigiri" || m.propAlpha >= 0.95 {
		t.Errorf("switching props pops: %q at %.2f", m.prop, m.propAlpha)
	}
	for range 120 {
		m.stepProp(act.Celebrate, false, frame60)
	}
	if m.prop != "confetti" || m.propAlpha < 0.95 {
		t.Errorf("the next prop never fades in: %q at %.2f", m.prop, m.propAlpha)
	}
	m = motionState{}
	m.stepProp(act.Drink, true, frame60)
	if m.prop != "" {
		t.Error("the layered cat holds milk tea over its own bowl")
	}
}

func TestPropPlacement(t *testing.T) {
	out := os.Getenv("SPRITE_PNG")
	if out == "" {
		t.Skip("renders only with SPRITE_PNG")
	}
	sub, _ := fs.Sub(assets.Props, "props")
	sets, err := style.LoadProps(sub)
	if err != nil {
		t.Fatal(err)
	}
	ext := map[act.Act]behavior.Extension{
		act.Lunch: behavior.Lunch, act.Bedtime: behavior.Bedtime, act.Chime: behavior.Chime, act.Play: behavior.Play,
		act.Confirm: behavior.Confirm, act.Fluster: behavior.Fluster, act.Content: behavior.Content,
		act.Celebrate: behavior.Celebrate, act.Daydream: behavior.Daydream,
	}
	tu := behavior.DefaultTuning()
	for _, id := range []string{"black", "monthly-salary-cat", "clawd", "capoo"} {
		for a := range actProps {
			p, _, _ := newPet(t)
			setName := "pixel"
			if id != "black" {
				set := spriteSet(t, id)
				p.SetStyle(set, nil, nil)
				setName = set.Style.Props
			}
			p.SetProps(sets[setName])
			for range 60 {
				p.m.stepProp(a, ownsProp(p.set, a), frame60)
			}
			pl := placement{originX: marginLeft * float64(testK), originY: marginTop * float64(testK), k: float64(testK)}
			tt := ui.NewTester(func(ctx *ui.Context) {
				ctx.Root().Background(ui.Transparent)
				ui.Box(ctx).Absolute().Fill().Draw(func(pt *ui.Painter, _ ui.Rect) {
					now := pt.Now()
					s := behavior.Snapshot{Now: now, Act: a, PressSide: behavior.Right}
					switch a {
					case act.Drink:
						s.Action, s.ActionSince, s.ActionRuns = behavior.Drink, now.Add(-time.Second), 1
					case act.Reminder:
						s.Bubble = behavior.Bubble{Kind: behavior.BubbleReminder}
					case act.NeedsYou:
						s.Bubble = behavior.Bubble{Kind: behavior.BubbleNeedsYou}
					default:
						s.Extension, s.ExtensionSince = ext[a], now.Add(-tu.ExtensionDuration(ext[a])/2)
					}
					p.snap = s
					p.m.act, p.m.actSince = a, now.Add(-300*time.Millisecond)
					p.paint(pt, compose(s, &p.m, tu, now), pl)
				})
			}, testW, testH)
			tt.Frame()
			w, _ := os.Create(out + "-" + id + "-" + string(a) + ".png")
			_ = png.Encode(w, tt.Image())
			w.Close()
		}
	}
}

var layeredArt = map[act.Act]bool{
	act.Idle: true, act.Sleep: true, act.Dream: true, act.Yawn: true, act.Greet: true, act.Stretch: true,
	act.Drink: true, act.Groom: true, act.Content: true, act.SlowBlink: true, act.HeadTilt: true, act.EarFlick: true,
	act.Typing: true, act.TypingHot: true, act.Scroll: true, act.Pounce: true, act.Stalk: true, act.Startle: true,
	act.Purr: true, act.Knead: true, act.Held: true, act.LaoWu: true, act.Spinosaurus: true,
	act.WalkLeft: true, act.WalkRight: true, act.Jump: true, act.Rise: true, act.Fall: true, act.ShakeOff: true,
	act.Peek: true, act.Paw: true, act.Thinking: true, act.Done: true, act.NeedsYou: true,
	act.Reminder: true, act.FocusOver: true, act.BreakOver: true,
}

func TestLayeredCoverage(t *testing.T) {
	for _, a := range act.All() {
		if layeredArt[a] == wholeOnly[a] {
			t.Errorf("act %s: layer art %v, whole-body only %v; want exactly one", a, layeredArt[a], wholeOnly[a])
		}
	}
}

func TestThoughtCloudBesideHead(t *testing.T) {
	for _, id := range []string{"monthly-salary-cat", "clawd", "capoo"} {
		pose := spriteSet(t, id).Acts[act.Daydream].Frames[0]
		head := headOf(pose)
		b := propBox(actProps[act.Daydream], style.Prop{W: 160, H: 160}, pose)
		if b.X < head.X+head.W/2 {
			t.Errorf("%s: thought cloud at x %.1f sits over the head (%.1f..%.1f), not beside it", id, b.X, head.X, head.X+head.W)
		}
		top := min(head.Y, pose.Bounds().Y)
		if bottom := b.Y + b.H; bottom > top+b.H*0.2 || bottom < top-b.H*0.2 {
			t.Errorf("%s: thought cloud ends at %.1f; want it just above the art at %.1f", id, bottom, top)
		}
	}
}

func TestPropInPaw(t *testing.T) {
	set := spriteSet(t, "monthly-salary-cat")
	flag := style.Prop{W: 91, H: 160}
	for i, pose := range set.Acts[act.NeedsYou].Frames {
		if pose.Paw == nil {
			t.Fatalf("needs-you frame %d has no paw", i)
		}
		b := propBox(actProps[act.NeedsYou], flag, pose)
		g := propGrips["flag"]
		if x, y := b.X+b.W*g.x, b.Y+b.H*g.y; math.Abs(x-pose.Paw.X) > 1e-9 || math.Abs(y-pose.Paw.Y) > 1e-9 {
			t.Errorf("frame %d: flag held at %.1f,%.1f, paw at %.1f,%.1f", i, x, y, pose.Paw.X, pose.Paw.Y)
		}
	}
	a, b := set.Acts[act.NeedsYou].Frames[0].Paw, set.Acts[act.NeedsYou].Frames[2].Paw
	if b.Y >= a.Y || b.X <= a.X {
		t.Errorf("raised paw at %.1f,%.1f is not up and right of the resting paw at %.1f,%.1f", b.X, b.Y, a.X, a.Y)
	}
	if set.Acts[act.Fluster].Frames[0].Paw != nil {
		t.Error("fluster has a paw but its clip sets none")
	}
}

func TestEffectsFollowSprite(t *testing.T) {
	p, _, _ := newPet(t)
	if fx := p.effects(); fx != (effects{}) {
		t.Errorf("layered cat effects moved: %+v", fx)
	}
	p.SetStyle(spriteSet(t, "monthly-salary-cat"), nil, nil)
	p.m.act = act.Doze
	b := p.set.Acts[act.Doze].Frames[0].Bounds()
	fx := p.effects()
	if fx.ownZzz || zzzFoot.y+fx.zzz.y > b.Y+3 {
		t.Errorf("doze zzz at %.1f, own %v; want above the head at %.1f", zzzFoot.y+fx.zzz.y, fx.ownZzz, b.Y)
	}
	p.SetStyle(spriteSet(t, "clawd"), nil, nil)
	for _, a := range []act.Act{act.Thinking, act.Sleep, act.Purr} {
		p.m.act = a
		fx := p.effects()
		if !fx.ownDots && !fx.ownZzz && !fx.ownHearts {
			t.Errorf("clawd %s draws its own effect, the view adds another", a)
		}
	}
}

func TestThinkingDotsClearBubble(t *testing.T) {
	for _, id := range []string{"monthly-salary-cat", "clawd", "capoo"} {
		p, _, _ := newPet(t)
		p.SetStyle(spriteSet(t, id), nil, nil)
		p.m.act = act.Thinking
		fx := p.effects()
		head := headOf(p.set.Acts[act.Thinking].Frames[0])
		if dotsRight := dotsEdge.x + fx.dots.x; dotsRight > head.X {
			t.Errorf("%s: dots end at %.1f, inside the head from %.1f", id, dotsRight, head.X)
		}
		if bubbleY, dotsY := bubbleFoot.y+fx.bubble.y, dotsEdge.y+fx.dots.y; dotsY < bubbleY {
			t.Errorf("%s: dots at %.1f reach into the bubble ending at %.1f", id, dotsY, bubbleY)
		}
		if b := p.set.Acts[act.Thinking].Frames[0].Bounds(); bubbleFoot.y+fx.bubble.y > b.Y {
			t.Errorf("%s: bubble at %.1f covers the art from %.1f", id, bubbleFoot.y+fx.bubble.y, b.Y)
		}
	}
}

func TestBubbleGlides(t *testing.T) {
	p, _, _ := newPet(t)
	p.SetStyle(spriteSet(t, "monthly-salary-cat"), nil, nil)
	p.m.act = act.Thinking
	p.m.bubble = behavior.Bubble{Kind: behavior.BubbleNeedsYou}
	p.stepEffects(frame60)
	from := p.m.fx.bubble
	p.m.act = act.Sleep
	p.stepEffects(frame60)
	to := p.effects().bubble
	if p.m.fx.bubble == to || p.m.fx.bubble == from {
		t.Errorf("bubble jumps from %+v to %+v", from, p.m.fx.bubble)
	}
}
