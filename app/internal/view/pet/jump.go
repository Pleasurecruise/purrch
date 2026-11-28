package pet

import (
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/ease"

	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/app/internal/style"
)

func poseOf(s behavior.Snapshot, t behavior.Tuning) style.PoseID {
	switch s.Action {
	case behavior.Jump:
		return jumpPose(jumpTime(s.Now.Sub(s.ActionSince), s.ActionRuns, t))
	case behavior.Stretch:
		return style.PoseStretchHold
	}
	if s.Peek != behavior.NoSide && !s.PeekExiting {
		return style.PosePressLeft
	}
	if s.Pressing {
		if s.PressSide == behavior.Left {
			return style.PosePressLeft
		}
		return style.PosePressRight
	}
	if s.Scrolling {
		return style.PoseScroll
	}
	return style.PoseIdle
}

var jumpTimeline = []jumpKey{
	{0, style.PoseJumpStart, 0, 0},
	{140 * time.Millisecond, style.PoseJumpStart, 0, 0},
	{300 * time.Millisecond, style.PoseJumping, -16, -18},
	{500 * time.Millisecond, style.PoseJumping, -26, -26},
	{660 * time.Millisecond, style.PoseJumping, -24, -24},
	{860 * time.Millisecond, style.PoseJumpStart, -5, -8},
	{1040 * time.Millisecond, style.PoseJumpStart, 0, 0},
	{1240 * time.Millisecond, style.PoseJumping, -16, -18},
	{1440 * time.Millisecond, style.PoseJumping, -26, -26},
	{1600 * time.Millisecond, style.PoseJumping, -24, -24},
	{1800 * time.Millisecond, style.PoseJumpStart, -5, -8},
	{1980 * time.Millisecond, style.PoseJumpStart, 0, 0},
}

func jumpTime(d time.Duration, runs int, t behavior.Tuning) time.Duration {
	if runs > 1 {
		k := min(int(d/t.JumpRepeat), runs-1)
		d -= time.Duration(k) * t.JumpRepeat
	}
	return d
}

func jumpPose(t time.Duration) style.PoseID {
	pose := jumpTimeline[0].pose
	for _, k := range jumpTimeline {
		if t >= k.at {
			pose = k.pose
		}
	}
	return pose
}

var jumpEase = ease.CubicBezier(0.2, 0.78, 0.25, 1)

func jumpOffset(t time.Duration) (y, bubbleY float64) {
	const transition = 260 * time.Millisecond
	for _, k := range jumpTimeline {
		if t < k.at {
			break
		}
		f := 1.0
		if d := t - k.at; d < transition {
			f = jumpEase(float64(d) / float64(transition))
		}
		y += (k.y - y) * f
		bubbleY += (k.bubbleY - bubbleY) * f
	}
	return y, bubbleY
}
