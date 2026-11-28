package behavior

import (
	"testing"

	"github.com/Pleasurecruise/purrch/app/internal/agent"
	"github.com/Pleasurecruise/purrch/app/internal/input"
	"github.com/Pleasurecruise/purrch/app/internal/inputhook"
)

func TestJumpDuration(t *testing.T) {
	m, c := newMachine()
	m.Do(CmdJump)
	c.advance(2219 * ms)
	if m.Snapshot().Action != Jump {
		t.Error("jump ended early")
	}
	c.advance(1 * ms)
	if m.Snapshot().Action != NoAction {
		t.Error("jump longer than 1040 ms")
	}
}

func TestCoveringMotion(t *testing.T) {
	m, c := newMachine()
	m.Remind(RemindStretch, "Stand up")
	s := m.Snapshot()
	if s.Cover != Covering || s.Action != NoAction || s.Bubble.Kind != BubbleReminder {
		t.Fatalf("cover start: %+v", s)
	}
	c.advance(399 * ms)
	if m.Snapshot().Action != NoAction {
		t.Error("action before 400 ms")
	}
	c.advance(1 * ms)
	if m.Snapshot().Action != Stretch {
		t.Error("no action at 400 ms")
	}
	m.Do(CmdDrink)
	c.advance(3199 * ms)
	if m.Snapshot().Cover != Covering {
		t.Error("cover ended before 3600 ms")
	}
	c.advance(1 * ms)
	if m.Snapshot().Cover != Uncovering {
		t.Error("cover not ending at 3600 ms")
	}
	c.advance(899 * ms)
	if m.Snapshot().Cover == Covering {
		t.Error("queued cover started before 900 ms")
	}
	c.advance(1 * ms)
	if s := m.Snapshot(); s.Cover != Covering {
		t.Errorf("queued cover not started 900 ms after: %v", s.Cover)
	}
	c.advance(500 * ms)
	m.Input(input.Frame{Kind: inputhook.KeyDown, Key: inputhook.KeyEscape})
	if s := m.Snapshot(); s.Cover != Uncovering || s.Action != NoAction {
		t.Error("Escape did not cancel")
	}
}

func TestPeekCover(t *testing.T) {
	m, c := newMachine()
	m.Do(CmdPeekRight)
	m.Remind(RemindDrink, "")
	if m.Snapshot().Peek != NoSide {
		t.Fatal("did not come out of peek")
	}
	c.advance(3600*ms + 400*ms)
	if m.Snapshot().Peek != Right {
		t.Error("did not go back to peek")
	}
}

func TestReminderBubble(t *testing.T) {
	m, _ := newMachine()
	m.Remind(RemindJump, "Water")
	m.Agent(agent.Event{Agent: "claude", State: agent.StateComplete})
	if b := m.Snapshot().Bubble; b.Kind != BubbleReminder || b.Text != "Water" {
		t.Errorf("reminder bubble replaced by %+v", b)
	}
	if s := m.Snapshot(); s.ActionRuns != 3 || !s.OpenEyes {
		t.Error("reminder jump runs once or has closed eyes")
	}
}

func TestFocusTaps(t *testing.T) {
	m, c := newMachine()
	m.Do(CmdFocusStarted)
	if m.Snapshot().Pressing {
		t.Error("first tap before 110 ms")
	}
	sides := map[Side]int{}
	for range 10 {
		c.advance(110 * ms)
		s := m.Snapshot()
		if !s.Pressing {
			t.Fatal("tap missing")
		}
		sides[s.PressSide]++
	}
	if sides[Left] != 5 || sides[Right] != 5 {
		t.Errorf("sides %v, want five each", sides)
	}
	c.advance(200 * ms)
	if m.Snapshot().Pressing {
		t.Error("still pressing after the last tap")
	}
}
