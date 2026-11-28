package style

import "image"

const headBand = 0.35

// Head guesses the head of a pose drawn as one picture: the top of its
// largest connected shape, leaving out marks drawn apart from the body.
func (p *Pose) Head() Box {
	if p.head != nil {
		return *p.head
	}
	b := p.Bounds()
	r := largestShape(p.mask)
	if !r.body.Empty() {
		band := r.body.Min.Y + max(1, int(float64(r.body.Dy())*headBand))
		minX, maxX := r.body.Max.X, r.body.Min.X
		for _, pt := range r.points {
			if pt.Y < band {
				minX, maxX = min(minX, pt.X), max(maxX, pt.X+1)
			}
		}
		b = Box{
			X: p.padded.X + float64(minX)/p.scale, Y: p.padded.Y + float64(r.body.Min.Y)/p.scale,
			W: float64(maxX-minX) / p.scale, H: float64(band-r.body.Min.Y) / p.scale,
		}
	}
	p.head = &b
	return b
}

type shape struct {
	body   image.Rectangle
	points []image.Point
}

func largestShape(a *image.Alpha) shape {
	w, h := a.Rect.Dx(), a.Rect.Dy()
	seen := make([]bool, w*h)
	solid := func(x, y int) bool { return a.Pix[y*a.Stride+x] > 24 }
	var best shape
	var stack []image.Point
	for y := range h {
		for x := range w {
			if seen[y*w+x] || !solid(x, y) {
				continue
			}
			var cur shape
			cur.body = image.Rect(x, y, x+1, y+1).Add(a.Rect.Min)
			seen[y*w+x] = true
			stack = append(stack[:0], image.Pt(x, y))
			for len(stack) > 0 {
				pt := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				at := pt.Add(a.Rect.Min)
				cur.points = append(cur.points, at)
				cur.body = cur.body.Union(image.Rect(at.X, at.Y, at.X+1, at.Y+1))
				for _, n := range [4]image.Point{{pt.X + 1, pt.Y}, {pt.X - 1, pt.Y}, {pt.X, pt.Y + 1}, {pt.X, pt.Y - 1}} {
					if n.X >= 0 && n.Y >= 0 && n.X < w && n.Y < h && !seen[n.Y*w+n.X] && solid(n.X, n.Y) {
						seen[n.Y*w+n.X] = true
						stack = append(stack, n)
					}
				}
			}
			if len(cur.points) > len(best.points) {
				best = cur
			}
		}
	}
	return best
}
