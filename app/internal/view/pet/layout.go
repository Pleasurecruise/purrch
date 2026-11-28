package pet

import (
	"math"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/ease"

	"github.com/egoist/mygo"

	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/app/internal/style"
	"github.com/Pleasurecruise/purrch/app/internal/world"
)

func (p *Pet) placeForPeek() {
	side := p.snap.Peek
	if p.snap.PeekExiting {
		side = behavior.NoSide
	}
	if side == p.peekPlaced {
		return
	}
	d, ok := p.displayOf(p.world.X, p.world.Y)
	k := p.k()
	switch {
	case side != behavior.NoSide && ok:
		visible := p.opts.Tuning.PeekVisible * boxW * k
		x := d.Bounds.X + d.Bounds.W + boxW*k/2 - visible
		if side == behavior.Left {
			x = d.Bounds.X - boxW*k/2 + visible
		}
		p.world.Place(x, p.world.Y)
	case side == behavior.NoSide && ok:
		x := math.Max(d.WorkArea.X+p.size/2, math.Min(p.world.X, d.WorkArea.X+d.WorkArea.W-p.size/2))
		p.world.Place(x, p.world.Y)
		p.world.Unfix()
	}
	p.peekPlaced = side
}

func (p *Pet) displayOf(x, y float64) (world.Display, bool) {
	best, found, dist := world.Display{}, false, math.Inf(1)
	for _, d := range p.displays {
		if dd := d.Bounds.Distance(x, y); dd < dist {
			best, found, dist = d, true, dd
		}
	}
	return best, found
}

func (p *Pet) layout(now time.Time) placement {
	k := p.k()
	pl := placement{originX: marginLeft * k, originY: marginTop * k, k: k}
	if a := p.coverAmount(now); a > 0 {
		if d, ok := p.displayOf(p.world.X, p.world.Y); ok {
			side := p.opts.Tuning.CoverSize * d.WorkArea.H
			kc := side / math.Max(layoutW, layoutH)
			pl.k = k + (kc-k)*a
			pl.originX = marginLeft * pl.k
			pl.originY = marginTop * pl.k
		}
	}
	return pl
}

func (p *Pet) coverAmount(now time.Time) float64 {
	lead := p.opts.Tuning.CoverLead
	switch p.snap.Cover {
	case behavior.Covering:
		return ease.Settle(math.Min(1, float64(now.Sub(p.snap.CoverSince))/float64(lead)))
	case behavior.Uncovering:
		return 1 - ease.Settle(math.Min(1, float64(now.Sub(p.snap.CoverSince))/float64(lead)))
	}
	return 0
}

func (p *Pet) placeWindow(pl placement) {
	k := pl.k
	w, h := layoutW*k, layoutH*k
	feetX, feetY := p.world.X, p.world.Y
	if a := p.coverAmount(p.last); a > 0 {
		if d, ok := p.displayOf(p.world.X, p.world.Y); ok {
			cx := d.WorkArea.X + d.WorkArea.W/2
			cy := d.WorkArea.Y + d.WorkArea.H/2 + boxH*k/2
			feetX += (cx - feetX) * a
			feetY += (cy - feetY) * a
		}
	}
	x := feetX - (marginLeft+boxW/2)*k
	y := feetY - (marginTop+p.ground())*k
	r := mygo.Rectangle{X: int(math.Floor(x)), Y: int(math.Floor(y)), Width: int(math.Ceil(w)), Height: int(math.Ceil(h))}
	if r != p.winRect {
		p.winRect = r
		p.opts.Window.SetBounds(r)
	}
	region := []mygo.Rectangle{p.catRegion(pl)}
	region = append(region, p.extraRegions...)
	if !sameRects(region, p.region) {
		p.region = region
		p.opts.Window.SetInputRegion(region)
	}
}

func sameRects(a, b []mygo.Rectangle) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (p *Pet) ground() float64 {
	if idle := poseFor(p.set, style.PoseIdle); idle != nil {
		return idle.Ground
	}
	return boxH
}

func (p *Pet) catRegion(pl placement) mygo.Rectangle {
	x0, y0 := pl.at(-7, -9)
	x1, y1 := pl.at(boxW+7, boxH+8)
	if p.m.held || p.m.lift > 0 {
		y1 = float32(pl.layoutH())
	}
	if p.snap.Peek != behavior.NoSide {
		x0, _ = pl.at(-45, 0)
		x1, _ = pl.at(boxW+45, 0)
	}
	return mygo.Rectangle{X: int(x0), Y: int(y0), Width: int(x1 - x0), Height: int(y1 - y0)}
}

func (p *Pet) hit(pl placement, x, y float64) bool {
	f := compose(p.snap, &p.m, p.opts.Tuning, p.last)
	pose := poseFor(p.set, f.pose)
	if isSprite(p.set) {
		pose = p.spriteFrame(&f, p.last)
	}
	if pose == nil {
		return false
	}
	ux := (x - pl.originX) / pl.k
	uy := (y-pl.originY-f.jumpPx)/pl.k + p.stand(pose, f) - f.whole.move.y - f.peekHop
	ux -= f.whole.move.x
	if f.whole.rotate != 0 {
		fx, fy := boxW/2, pose.Ground
		a := -f.whole.rotate * math.Pi / 180
		dx, dy := ux-fx, uy-fy
		ux, uy = fx+dx*math.Cos(a)-dy*math.Sin(a), fy+dx*math.Sin(a)+dy*math.Cos(a)
	}
	if f.mirror {
		ux = boxW - ux
	}
	return pose.Hit(ux, uy)
}

func (p *Pet) stand(pose *style.Pose, f frame) float64 {
	if f.held {
		return 0
	}
	return pose.Ground - p.ground()
}
