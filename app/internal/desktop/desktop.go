// Package desktop returns the rectangles of other visible windows, front to
// back. Nothing else: no titles, no app names, no contents.
package desktop

import (
	"context"
	"errors"
	"math"
)

// Rect is a window's frame in desktop coordinates (DIPs, origin at the
// top-left of the primary display), as MyGo's Screen uses.
type Rect struct {
	X, Y, W, H float64
}

// Distance is how far the point x, y is from r: 0 inside it.
func (r Rect) Distance(x, y float64) float64 {
	return math.Hypot(x-max(r.X, min(x, r.X+r.W)), y-max(r.Y, min(y, r.Y+r.H)))
}

// ErrUnsupported means other windows can't be read here, as under Wayland.
var ErrUnsupported = errors.New("desktop: window geometry unsupported")

// Windows returns the frames of other visible, normal windows, front to
// back, leaving out the calling process's own windows.
func Windows(ctx context.Context) ([]Rect, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return listWindows(ctx)
}

const minWindowSide = 40
