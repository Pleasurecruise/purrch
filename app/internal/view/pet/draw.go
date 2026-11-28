package pet

import (
	"image"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/Pleasurecruise/purrch/app/internal/style"
)

func (pl placement) layoutW() float64 { return layoutW * pl.k }
func (pl placement) layoutH() float64 { return layoutH * pl.k }

func (pl placement) at(x, y float64) (float32, float32) {
	return float32(pl.originX + x*pl.k), float32(pl.originY + y*pl.k)
}

type pass uint8

const (
	outlinePass pass = iota
	artPass
)

func drawCat(p *ui.Painter, pose *style.Pose, f frame, pl placement, stand float64) {
	drawPasses(p, pose, f, pl, stand, outlinePass, artPass)
}

func drawPasses(p *ui.Painter, pose *style.Pose, f frame, pl placement, stand float64, passes ...pass) {
	if pose == nil {
		return
	}
	withWhole(p, pose, f, pl, stand, func() {
		for _, ps := range passes {
			drawLayer(p, pose.Root, f, pl, ps)
		}
	})
}

func withWhole(p *ui.Painter, pose *style.Pose, f frame, pl placement, stand float64, draw func()) {
	feetX, feetY := pl.at(pose.ViewBox.X+pose.ViewBox.W/2, pose.Ground)
	whole := ui.Scaling(float32(f.whole.scaleX()), float32(f.whole.scaleY()))
	if f.mirror {
		whole = whole.Then(ui.Scaling(-1, 1))
	}
	dy := (f.whole.move.y-stand+f.peekHop)*pl.k + f.jumpPx
	whole = whole.Then(ui.Rotation(float32(f.whole.rotate))).
		Then(ui.Translation(float32(f.whole.move.x*pl.k), float32(dy)))
	p.Transform(whole, feetX, feetY, draw)
}

func layerXform(l *style.Layer, f frame) xform {
	x := f.layers[l.ID]
	if !f.held || f.chain == nil {
		return x
	}
	t := f.lift
	if ab := l.Floats("stretch"); len(ab) == 2 {
		n, _ := strconv.Atoi(strings.TrimPrefix(l.ID, "seg-"))
		x.sy = x.scaleY() * ((1-t)*ab[1] + t)
		x.move = x.move.add(vec{f.chain.sumTo(n + 1), (1 - t) * ab[0]})
	}
	if seg, ok := l.Data["stretch-seg"]; ok {
		n, _ := strconv.Atoi(seg)
		x.move = x.move.add(vec{f.chain.sumTo(n + 1), l.Float("stretch-delta", 0) * (1 - t)})
	}
	return x
}

func drawLayer(p *ui.Painter, l *style.Layer, f frame, pl placement, ps pass) {
	x := layerXform(l, f)
	if x.hidden {
		return
	}
	t := ui.Scaling(float32(x.scaleX()), float32(x.scaleY())).
		Then(ui.Rotation(float32(x.rotate))).
		Then(ui.Translation(float32(x.move.x*pl.k), float32(x.move.y*pl.k)))
	px, py := pl.at(l.PivotX, l.PivotY)
	paint := func(p *ui.Painter) {
		for _, piece := range l.Pieces {
			if piece.Layer != nil {
				drawLayer(p, piece.Layer, f, pl, ps)
				continue
			}
			art, box := piece.Art, piece.Box
			if ps == outlinePass {
				art, box = piece.Outline, piece.OutlineBox
			}
			if art == nil {
				continue
			}
			bx, by := pl.at(box.X, box.Y)
			p.Image(art, ui.Rect{X: bx, Y: by, W: float32(box.W * pl.k), H: float32(box.H * pl.k)}, ui.FillBox)
		}
	}
	p.Transform(t, px, py, func() {
		if ps == artPass && x.alpha > 0 && x.alpha < 1 && f.canvases != nil {
			f.canvases.faded(p, x.alpha, paint)
			return
		}
		paint(p)
	})
}

func (cs *canvases) reset() { cs.used = 0 }

func (cs *canvases) get(w, h int) *ui.Canvas {
	if cs.used < len(cs.list) {
		cv := cs.list[cs.used]
		if cw, ch := cv.Size(); cw == w && ch == h {
			cs.used++
			return cv
		}
		cs.list[cs.used] = ui.NewCanvas(w, h)
		cs.used++
		return cs.list[cs.used-1]
	}
	cv := ui.NewCanvas(w, h)
	cs.list = append(cs.list, cv)
	cs.used++
	return cv
}

func (cs *canvases) faded(p *ui.Painter, alpha float64, paint func(*ui.Painter)) {
	vis := p.Visible()
	scale := p.Scale()
	w, h := int(math.Ceil(float64(vis.W*scale))), int(math.Ceil(float64(vis.H*scale)))
	if w <= 0 || h <= 0 {
		return
	}
	cv := cs.get(w, h)
	cv.Draw(p, func(cp *ui.Painter) {
		cp.Transform(ui.Scaling(scale, scale).Then(ui.Translation(-vis.X*scale, -vis.Y*scale)), 0, 0, func() {
			paint(cp)
		})
	})
	p.ImageRegion(cv.Bitmap(), ui.Rect{}, vis, ui.ImageOptions{Tint: ui.RGBA(255, 255, 255, float32(alpha))})
}

func overlay(p *ui.Painter, pose *style.Pose, f frame, pl placement, stand, alpha float64) {
	if pose == nil || alpha <= 0 || f.canvases == nil {
		return
	}
	f.canvases.faded(p, alpha, func(cp *ui.Painter) { drawPasses(cp, pose, f, pl, stand, artPass) })
}

func drawSteam(p *ui.Painter, pl placement, opacity float64, clock time.Duration) {
	if opacity <= 0 {
		return
	}
	lefts := []float64{0.32, 0.47, 0.62, 0.39, 0.55}
	const w, h, left, top = 1.5, 4.0, -2.5, -2.0
	for i, at := range lefts {
		d := clock - time.Duration(i)*400*time.Millisecond
		y := loop(steamMoveKeys, d, steamPeriod, linear) * h
		sy := loop(steamScaleKeys, d, steamPeriod, linear)
		a := loop(steamAlphaKeys, d, steamPeriod, linear) * opacity
		x0, y0 := pl.at(left+at*boxW, top+h+y-h*sy)
		x1, y1 := pl.at(left+at*boxW+w, top+h+y)
		p.Fill(ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}, ui.RGBA(255, 69, 56, float32(a)), 0)
	}
}

var heartPixels = []string{
	".##..##.",
	"########",
	"########",
	".######.",
	"..####..",
	"...##...",
}

var zPixels = []string{
	"#####",
	"...#.",
	"..#..",
	".#...",
	"#####",
}

func drawPixels(p *ui.Painter, pl placement, rows []string, x, y, size float64, fill, edge ui.Color) {
	cell := func(cx, cy float64, c ui.Color) {
		x0, y0 := pl.at(x+cx*size, y+cy*size)
		p.Fill(ui.Rect{X: x0, Y: y0, W: float32(size * pl.k), H: float32(size * pl.k)}, c, 0)
	}
	if edge.A > 0 {
		for r, row := range rows {
			for c, ch := range row {
				if ch != '#' {
					continue
				}
				for _, d := range [][2]float64{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
					cell(float64(c)+d[0], float64(r)+d[1], edge)
				}
			}
		}
	}
	for r, row := range rows {
		for c, ch := range row {
			if ch == '#' {
				cell(float64(c), float64(r), fill)
			}
		}
	}
}

func drawHearts(p *ui.Painter, pl placement, clock time.Duration, at vec) {
	type heart struct{ x, y, w float64 }
	hearts := []heart{{21, 8, 7.4}, {26.5, 7, 5.9}, {18, 10.5, 5}}
	for i, h := range hearts {
		d := clock - time.Duration(i)*240*time.Millisecond
		a := stepped(floatAlphaKeys, d, heartPeriod, 4)
		if a <= 0 {
			continue
		}
		s := stepped(heartScale, d, heartPeriod, 4)
		size := h.w / 8 * s
		x := at.x + h.x + stepped(heartMoveX, d, heartPeriod, 4) + h.w*(1-s)/2
		y := at.y + h.y + stepped(heartMoveY, d, heartPeriod, 4) + h.w*0.75*(1-s)/2
		drawPixels(p, pl, heartPixels, x, y, size, ui.RGBA(255, 90, 121, float32(a)), ui.RGBA(255, 255, 255, float32(a)))
	}
}

func drawZzz(p *ui.Painter, pl placement, clock time.Duration, at vec) {
	type z struct{ x, y, size float64 }
	zs := []z{{23, 12, 7}, {27.5, 9.5, 5.5}, {19.5, 15, 4.5}}
	for i, g := range zs {
		d := clock - time.Duration(i)*550*time.Millisecond
		a := stepped(zzzAlphaKeys, d, zzzPeriod, 4)
		if a <= 0 {
			continue
		}
		s := stepped(zzzScale, d, zzzPeriod, 4)
		px := g.size * 0.7 / 5 * s
		x := at.x + g.x + stepped(zzzMoveX, d, zzzPeriod, 4)
		y := at.y + g.y + stepped(zzzMoveY, d, zzzPeriod, 4)
		drawPixels(p, pl, zPixels, x, y, px, ui.RGBA(17, 17, 17, float32(a)), ui.RGBA(255, 255, 255, float32(a)))
	}
}

func drawDots(p *ui.Painter, pl placement, clock time.Duration, at vec) {
	const dot, gap, padX, padY = 2.5, 1.5, 3.5, 2.5
	w := 3*dot + 2*gap + 2*padX
	x0 := at.x + boxW/2 - boxW*0.39 - 9.5 - w/2
	y0 := at.y + 3.5
	bx, by := pl.at(x0, y0)
	p.Fill(ui.Rect{X: bx, Y: by, W: float32(w * pl.k), H: float32((dot + 2*padY) * pl.k)}, ui.RGBA(255, 255, 255, 1), 0)
	for i := range 3 {
		d := clock - time.Duration(i)*thinkDelay
		a := stepped(thinkAlpha, d, thinkPeriod, 2)
		lift := stepped(thinkLift, d, thinkPeriod, 2) / 2
		dx, dy := pl.at(x0+padX+float64(i)*(dot+gap), y0+padY+lift)
		p.Fill(ui.Rect{X: dx, Y: dy, W: float32(dot * pl.k), H: float32(dot * pl.k)}, ui.RGBA(17, 17, 17, float32(a)), 0)
	}
}

func poseFor(set *style.Set, p style.PoseID) *style.Pose {
	if set == nil {
		return nil
	}
	if pose := set.Poses[p]; pose != nil {
		return pose
	}
	return set.Poses[style.PoseIdle]
}

func iconBitmap(rgba []byte) *ui.Bitmap {
	if len(rgba) != 32*32*4 {
		return nil
	}
	key := string(rgba)
	if b, ok := iconCache[key]; ok {
		return b
	}
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	copy(img.Pix, rgba)
	b := ui.NewBitmap(img)
	if len(iconCache) > 64 {
		clear(iconCache)
	}
	iconCache[key] = b
	return b
}

var iconCache = map[string]*ui.Bitmap{}
