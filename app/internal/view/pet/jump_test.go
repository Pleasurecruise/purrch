package pet

import (
	"math"
	"testing"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/app/internal/style"
)

func TestJumpTimeline(t *testing.T) {
	want := []struct {
		at   time.Duration
		pose style.PoseID
		y    float64
	}{
		{0, style.PoseJumpStart, 0},
		{299 * time.Millisecond, style.PoseJumpStart, 0},
		{300 * time.Millisecond, style.PoseJumping, 0},
		{500 * time.Millisecond, style.PoseJumping, 0},
		{760 * time.Millisecond, style.PoseJumping, 0},
		{1240 * time.Millisecond, style.PoseJumping, 0},
		{2240 * time.Millisecond, style.PoseJumpStart, 0},
	}
	for _, w := range want {
		if p := jumpPose(w.at); p != w.pose {
			t.Errorf("pose at %v = %s, want %s", w.at, p, w.pose)
		}
	}
	if y, _ := jumpOffset(1239 * time.Millisecond); math.Abs(y) > 0.5 {
		t.Errorf("offset before the second hop = %v, want about 0", y)
	}
	if y, _ := jumpOffset(659 * time.Millisecond); y > -20 {
		t.Errorf("offset at the top of the hop = %v", y)
	}
	if y, _ := jumpOffset(430 * time.Millisecond); y >= 0 || y <= -16 {
		t.Errorf("offset mid transition = %v, want between 0 and -16", y)
	}
	if y, _ := jumpOffset(2240 * time.Millisecond); math.Abs(y) > 0.01 {
		t.Errorf("offset at rest = %v", y)
	}
	tu := behavior.DefaultTuning()
	if d := jumpTime(1600*time.Millisecond, 3, tu); d != 100*time.Millisecond {
		t.Errorf("reminder jump restarts at 1.5 s: %v", d)
	}
	if d := jumpTime(4000*time.Millisecond, 3, tu); d != 1000*time.Millisecond {
		t.Errorf("the third jump plays out: %v", d)
	}
}

func TestPoseOf(t *testing.T) {
	tu := behavior.DefaultTuning()
	for _, c := range []struct {
		s    behavior.Snapshot
		want style.PoseID
	}{
		{behavior.Snapshot{}, style.PoseIdle},
		{behavior.Snapshot{Pressing: true, PressSide: behavior.Left}, style.PosePressLeft},
		{behavior.Snapshot{Pressing: true, PressSide: behavior.Right}, style.PosePressRight},
		{behavior.Snapshot{Scrolling: true}, style.PoseScroll},
		{behavior.Snapshot{Peek: behavior.Left}, style.PosePressLeft},
		{behavior.Snapshot{Action: behavior.Stretch}, style.PoseStretchHold},
		{behavior.Snapshot{Action: behavior.Jump}, style.PoseJumpStart},
	} {
		if got := poseOf(c.s, tu); got != c.want {
			t.Errorf("%+v: %s, want %s", c.s, got, c.want)
		}
	}
}
