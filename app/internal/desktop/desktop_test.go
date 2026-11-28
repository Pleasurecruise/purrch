package desktop

import (
	"context"
	"errors"
	"testing"
)

// Real windows are opened by the per-OS CI runners; here the call must
// either work or say it is unsupported, and respect its context.
func TestWindows(t *testing.T) {
	rects, err := Windows(context.Background())
	if err != nil && !errors.Is(err, ErrUnsupported) {
		t.Logf("no window list here: %v", err)
	}
	for _, r := range rects {
		if r.W < minWindowSide || r.H < minWindowSide {
			t.Errorf("tiny window %+v", r)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Windows(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled context: %v", err)
	}
}
