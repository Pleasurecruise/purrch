package pet

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestReduceMotionIdle(t *testing.T) {
	p, _, _ := newPet(t)
	p.SetCursor(700, 700, true)
	p.snap.ReduceMotion = true
	tt := ui.NewTesterWith(p.View, testW, testH, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Advance(3 * time.Second)
	if tt.FramePending() {
		t.Error("frames keep coming with reduce motion and nothing moving")
	}
}
