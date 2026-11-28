package behavior

import (
	"testing"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/act"
)

func TestCurrentAct(t *testing.T) {
	now := time.Unix(100, 0)
	tu := DefaultTuning()
	for _, c := range []struct {
		name string
		s    Snapshot
		want act.Act
	}{
		{"rest", Snapshot{}, act.Idle},
		{"held over typing", Snapshot{Dragging: true, Pressing: true}, act.Held},
		{"rising", Snapshot{Body: Body{Airborne: true, Rising: true}}, act.Rise},
		{"crouch", Snapshot{Body: Body{Crouching: true, Airborne: true}}, act.Jump},
		{"falling", Snapshot{Body: Body{Airborne: true}}, act.Fall},
		{"walk left", Snapshot{Body: Body{Walking: true, Facing: Left}}, act.WalkLeft},
		{"walk right", Snapshot{Body: Body{Walking: true, Facing: Right}}, act.WalkRight},
		{"asleep", Snapshot{Sleep: Asleep}, act.Sleep},
		{"dream", Snapshot{Sleep: Asleep, Extension: Dream}, act.Dream},
		{"peek", Snapshot{Peek: Left}, act.Peek},
		{"typing", Snapshot{Pressing: true, Heat: 0.3}, act.Typing},
		{"typing hot", Snapshot{Pressing: true, Heat: 0.9}, act.TypingHot},
		{"scroll", Snapshot{Scrolling: true}, act.Scroll},
		{"purr", Snapshot{Now: now, Purring: true, PurrSince: now}, act.Purr},
		{"knead", Snapshot{Now: now, Purring: true, PurrSince: now.Add(-tu.KneadAfter)}, act.Knead},
		{"pounce", Snapshot{Pouncing: true}, act.Pounce},
		{"needs you", Snapshot{Bubble: Bubble{Kind: BubbleNeedsYou}, Thinking: true}, act.NeedsYou},
		{"reminder", Snapshot{Bubble: Bubble{Kind: BubbleReminder}}, act.Reminder},
		{"done", Snapshot{Bubble: Bubble{Kind: BubbleDone}}, act.Done},
		{"focus over", Snapshot{Bubble: Bubble{Kind: BubbleFocusOver}}, act.FocusOver},
		{"break over", Snapshot{Bubble: Bubble{Kind: BubbleBreakOver}}, act.BreakOver},
		{"thinking", Snapshot{Thinking: true}, act.Thinking},
		{"stretch", Snapshot{Action: Stretch}, act.Stretch},
		{"drink", Snapshot{Action: Drink}, act.Drink},
	} {
		m := &Machine{t: tu, s: c.s}
		if got := m.currentAct(); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

func TestTriggerActs(t *testing.T) {
	seen := map[act.Act]bool{}
	for e := Spinosaurus; e <= Wobble; e++ {
		a := extensionActs[e]
		if a == "" || seen[a] || act.CategoryOf(a) == "" {
			t.Errorf("extension %d has act %q", e, a)
		}
		seen[a] = true
	}
	for k, a := range bubbleActs {
		if seen[a] || act.CategoryOf(a) == "" {
			t.Errorf("bubble %d has act %q", k, a)
		}
		seen[a] = true
	}
}

func TestSnapshotAct(t *testing.T) {
	m, _ := newMachine()
	key(m)
	if a := m.Snapshot().Act; a != act.Typing {
		t.Errorf("typing snapshot act %s", a)
	}
	m.Body(Body{Walking: true, Facing: Left})
	if a := m.Snapshot().Act; a != act.WalkLeft {
		t.Errorf("walking snapshot act %s", a)
	}
}
