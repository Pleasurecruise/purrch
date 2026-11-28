package pet

import (
	"testing"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/behavior"
)

func TestKnead(t *testing.T) {
	now := time.Unix(1000, 0)
	tun := behavior.DefaultTuning()
	lifted := func(purr time.Duration) bool {
		s := behavior.Snapshot{Now: now, Purring: true, PurrSince: now.Add(-purr)}
		f := compose(s, &motionState{}, tun, now)
		return f.layers["leg-fl"].move.y != 0 || f.layers["leg-fr"].move.y != 0
	}
	if lifted(4 * time.Second) {
		t.Error("kneading before five seconds of purring")
	}
	if !lifted(tun.KneadAfter + 100*time.Millisecond) {
		t.Error("no kneading after five seconds of purring")
	}
}

func TestSideEye(t *testing.T) {
	now := time.Unix(1000, 0)
	for _, side := range []behavior.Side{behavior.Left, behavior.Right} {
		s := behavior.Snapshot{Now: now, Extension: behavior.LaoWuMeow, ExtensionSince: now.Add(-800 * time.Millisecond), ExtensionSide: side}
		f := compose(s, &motionState{}, behavior.DefaultTuning(), now)
		if x := f.layers["pupil-left"].move.x; x*float64(side) < 1.5 {
			t.Errorf("side %v: pupils moved %v", side, x)
		}
	}
}
