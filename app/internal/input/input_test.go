package input

import (
	"context"
	"testing"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/inputhook"
)

type fakeEdges []inputhook.Edge

func (f fakeEdges) Listen(context.Context) (<-chan inputhook.Edge, error) {
	ch := make(chan inputhook.Edge, len(f))
	for _, e := range f {
		ch <- e
	}
	close(ch)
	return ch, nil
}

func TestForward(t *testing.T) {
	src := fakeEdges{
		{Kind: inputhook.KeyDown, Key: inputhook.KeySpace},
		{Kind: inputhook.ButtonUp, Button: inputhook.ButtonLeft},
	}
	ch, _ := src.Listen(context.Background())
	var got []Frame
	Forward(context.Background(), ch, func(f Frame) { got = append(got, f) })
	if len(got) != 2 || got[0].Key != inputhook.KeySpace || got[1].Button != inputhook.ButtonLeft {
		t.Errorf("frames %+v", got)
	}
}

func TestSampleCursor(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	x := 0.0
	samples := 0
	done := make(chan struct{})
	go func() {
		SampleCursor(ctx, func() (float64, float64) { x += 3; return x, 0 }, func(s CursorSample, dx, dy float64) {
			samples++
			if dx != 3 {
				t.Errorf("dx %v", dx)
			}
			if samples == 3 {
				cancel()
			}
		})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("sampler did not stop")
	}
}
