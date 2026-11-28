package pet

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/internal/act"
	"github.com/Pleasurecruise/purrch/app/internal/style"
)

var balloonPixels = []string{
	"..###..",
	".#####.",
	"#######",
	"#######",
	"#######",
	".#####.",
	"..###..",
	"...#...",
}

var (
	balloonFill   = ui.RGBA(255, 92, 92, 1)
	balloonEdge   = ui.RGBA(150, 40, 48, 1)
	balloonShine  = ui.RGBA(255, 255, 255, 1)
	balloonString = ui.RGBA(90, 70, 70, 1)
)

var actProps = map[act.Act]propUse{
	act.Drink:     {"milk-tea", inPaw},
	act.Reminder:  {"alarm-clock", inPaw},
	act.Lunch:     {"onigiri", inPaw},
	act.Bedtime:   {"nightcap", onHead},
	act.Chime:     {"bell", inPaw},
	act.NeedsYou:  {"flag", inPaw},
	act.Play:      {"yarn-ball", besideFeet},
	act.Fluster:   {"eraser", inPaw},
	act.Content:   {"flower", byEar},
	act.Celebrate: {"confetti", overHead},
	act.Daydream:  {"thought-cloud", besideHead},
}

var ownArt = map[act.Act]bool{act.Drink: true}

// propGrips is where a paw holds each prop, as a share of its width and height.
var propGrips = map[string]vec{
	"flag": {0.12, 0.78},
	"bell": {0.5, 0.12},
}

var defaultGrip = vec{0.5, 0.55}

// SetProps gives the view the prop set of the current style.
func (p *Pet) SetProps(props map[string]style.Prop) { p.props = props }

func ownsProp(set *style.Set, a act.Act) bool {
	if !isSprite(set) {
		return ownArt[a]
	}
	c := set.Acts[a]
	return c != nil && c.Prop == style.PropOwn
}

func (m *motionState) stepProp(a act.Act, own bool, dt time.Duration) bool {
	use, ok := actProps[a]
	if ok && !own && (m.prop == "" || m.prop == use.name) {
		m.prop = use.name
		m.propAlpha = easeScalar(m.propAlpha, 1, propEase, dt)
	} else if m.propAlpha > 0 {
		m.propAlpha = easeScalar(m.propAlpha, 0, propEase, dt)
	}
	if m.propAlpha < 0.02 && (!ok || m.prop != use.name) {
		m.prop, m.propAlpha, m.propHeld = "", 0, nil
		return false
	}
	return m.propAlpha > 0 && m.propAlpha < 0.98
}

var propSizes = map[propPlace]float64{inPaw: 12, onHead: 17, byEar: 8, overHead: 13, besideHead: 15, besideFeet: 9}

func fit(pr style.Prop, size float64) (w, h float64) {
	if pr.W >= pr.H {
		return size, size * float64(pr.H) / float64(pr.W)
	}
	return size * float64(pr.W) / float64(pr.H), size
}

func headOf(pose *style.Pose) style.Box {
	if h, ok := pose.LayerBox("head"); ok {
		return h
	}
	return pose.Head()
}

func propBox(use propUse, pr style.Prop, pose *style.Pose) style.Box {
	body, head := pose.Bounds(), headOf(pose)
	size := propSizes[use.place]
	if use.place == onHead {
		size = min(size, head.W*0.95)
	}
	w, h := fit(pr, size)
	if use.place == inPaw && pose.Paw != nil {
		g, ok := propGrips[use.name]
		if !ok {
			g = defaultGrip
		}
		return style.Box{X: pose.Paw.X - w*g.x, Y: pose.Paw.Y - h*g.y, W: w, H: h}
	}
	switch use.place {
	case onHead:
		return style.Box{X: head.X + head.W/2 - w/2, Y: head.Y - h*0.55, W: w, H: h}
	case byEar:
		return style.Box{X: head.X + head.W*0.8 - w/2, Y: head.Y - h*0.3, W: w, H: h}
	case overHead:
		return style.Box{X: head.X + head.W*0.6 - w/2, Y: head.Y - h - 1.5, W: w, H: h}
	case besideHead:
		return style.Box{X: head.X + head.W*0.95, Y: min(head.Y, body.Y) - h + h*0.15, W: w, H: h}
	case besideFeet:
		return style.Box{X: body.X + body.W - w*0.3, Y: pose.Ground - h, W: w, H: h}
	}
	return style.Box{X: body.X + body.W*0.82 - w/2, Y: body.Y + body.H*0.6 - h/2, W: w, H: h}
}

func (p *Pet) drawProp(pt *ui.Painter, pose *style.Pose, f frame, pl placement, stand float64) {
	if p.m.prop == "" || p.m.propAlpha <= 0 {
		return
	}
	pr, ok := p.props[p.m.prop]
	if !ok {
		return
	}
	var use propUse
	for _, u := range actProps {
		if u.name == p.m.prop {
			use = u
		}
	}
	b := propBox(use, pr, pose)
	switch {
	case use.place == inPaw && pose.Paw != nil:
		p.m.propHeld = &b
	case p.m.propHeld != nil:
		b = *p.m.propHeld
	}
	withWhole(pt, pose, f, pl, stand, func() {
		x, y := pl.at(b.X, b.Y)
		r := ui.Rect{X: x, Y: y, W: float32(b.W * pl.k), H: float32(b.H * pl.k)}
		pt.ImageRegion(pr.Art, ui.Rect{}, r, ui.ImageOptions{FlipX: use.place == besideHead && !pr.LowLeft, Tint: ui.RGBA(255, 255, 255, float32(p.m.propAlpha))})
	})
}

func (m *motionState) stepBalloon(set *style.Set, dt time.Duration) bool {
	holding := m.rising && set != nil && (!isSprite(set) || clipOf(set, m).Prop == style.PropBalloon)
	switch {
	case holding:
		m.balloon = easeScalar(m.balloon, 1, 0.25, dt)
		m.balloonGone = 0
	case m.balloon > 0:
		m.balloonGone += balloonDrift * dt.Seconds()
		m.balloon = easeScalar(m.balloon, 0, 0.05, dt)
		if m.balloon < 0.02 {
			m.balloon, m.balloonGone = 0, 0
		}
	default:
		return false
	}
	return true
}

func drawBalloon(p *ui.Painter, pl placement, body style.Box, m *motionState, clock time.Duration) {
	if m.balloon <= 0 {
		return
	}
	a := float32(m.balloon)
	pawX, pawY := body.X+body.W*0.7, body.Y+body.H*0.3
	sway := 1.2 * wave(clock, 1800*time.Millisecond)
	x := pawX + 2 + sway
	y := body.Y - balloonRise - m.balloonGone
	tipX, tipY := x+balloonPixel*3.5, y+balloonPixel*float64(len(balloonPixels))
	endY := pawY - m.balloonGone
	const segs = 8
	for i := range segs {
		k := float64(i) / segs
		sx := tipX + (pawX-tipX)*k + 0.6*math.Sin(k*math.Pi)*sway
		sy := tipY + (endY-tipY)*k
		x0, y0 := pl.at(sx, sy)
		x1, y1 := pl.at(sx+0.5, sy+(endY-tipY)/segs+0.4)
		p.Fill(ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}, withAlpha(balloonString, a), 0)
	}
	drawPixels(p, pl, balloonPixels, x, y, balloonPixel, withAlpha(balloonFill, a), withAlpha(balloonEdge, a))
	sx, sy := pl.at(x+balloonPixel*2, y+balloonPixel*2)
	p.Fill(ui.Rect{X: sx, Y: sy, W: float32(balloonPixel * pl.k), H: float32(balloonPixel * pl.k)}, withAlpha(balloonShine, a*0.8), 0)
}

func withAlpha(c ui.Color, a float32) ui.Color {
	c.A = uint8(float32(c.A) * a)
	return c
}
