// Package input turns raw edges from inputhook into anonymous Frames, and
// samples the cursor at a fixed 60 Hz step for gaze and shake detection.
package input

import (
	"context"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/inputhook"
)

// Frame is one anonymous input edge. Key identity is only the special keys
// inputhook keeps.
type Frame struct {
	Kind   inputhook.Kind
	Key    inputhook.Key
	Button inputhook.Button
	Repeat bool
	Time   time.Time
}

// CursorSample is the cursor's position on the desktop, in DIPs.
type CursorSample struct {
	X, Y float64
	Time time.Time
}

// FrameOf converts an edge.
func FrameOf(e inputhook.Edge) Frame {
	return Frame{Kind: e.Kind, Key: e.Key, Button: e.Button, Repeat: e.Repeat, Time: e.Time}
}

// Edges is where edges come from: inputhook, or a fake in tests.
type Edges interface {
	Listen(ctx context.Context) (<-chan inputhook.Edge, error)
}

// Hook listens with inputhook.
type Hook struct{}

// Listen starts inputhook.
func (Hook) Listen(ctx context.Context) (<-chan inputhook.Edge, error) { return inputhook.Listen(ctx) }

// Forward sends every edge as a Frame to each sink until ctx is done or the
// edges end.
func Forward(ctx context.Context, edges <-chan inputhook.Edge, sinks ...func(Frame)) {
	for {
		select {
		case <-ctx.Done():
			return
		case e, ok := <-edges:
			if !ok {
				return
			}
			f := FrameOf(e)
			for _, s := range sinks {
				s(f)
			}
		}
	}
}

// Step is the cursor sampling step; the shake values are per 60 Hz frame.
const Step = time.Second / 60

// SampleCursor reads the cursor every Step and reports each sample with
// how far it moved since the last.
func SampleCursor(ctx context.Context, read func() (x, y float64), sink func(s CursorSample, dx, dy float64)) {
	t := time.NewTicker(Step)
	defer t.Stop()
	x, y := read()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			nx, ny := read()
			sink(CursorSample{X: nx, Y: ny, Time: now}, nx-x, ny-y)
			x, y = nx, ny
		}
	}
}
