package behavior

import (
	"testing"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/agent"
)

func TestAgentStates(t *testing.T) {
	m, c := newMachine()
	m.Agent(agent.Event{Agent: "claude", State: agent.StateThinking})
	if !m.Snapshot().Thinking {
		t.Fatal("no dots while thinking")
	}
	m.Agent(agent.Event{Agent: "claude", State: agent.StateComplete})
	s := m.Snapshot()
	if s.Thinking || s.Action != Jump || s.Bubble.Kind != BubbleDone || s.MeowSeq != 1 {
		t.Fatalf("complete: %+v", s)
	}
	c.advance(1599 * ms)
	m.Agent(agent.Event{Agent: "claude", State: agent.StateWorking})
	if m.Snapshot().Thinking {
		t.Error("working within 1600 ms of complete was not ignored")
	}
	if m.Snapshot().Bubble.Kind != BubbleDone {
		t.Error("done bubble gone before 1800 ms")
	}
	c.advance(201 * ms)
	if m.Snapshot().Bubble.Kind != NoBubble {
		t.Error("done bubble past 1800 ms")
	}
	m.Agent(agent.Event{Agent: "claude", State: agent.StateWorking})
	if !m.Snapshot().Thinking {
		t.Error("working after the ignore window was ignored")
	}
	c.advance(180 * time.Second)
	if m.Snapshot().Thinking {
		t.Error("dots past 180 s")
	}
	m.Agent(agent.Event{Agent: "codex", State: agent.StateNotification})
	if s := m.Snapshot(); s.Bubble.Kind != BubbleNeedsYou || s.AlertSeq != 1 {
		t.Error("no attention bubble")
	}
	c.advance(5200 * ms)
	if m.Snapshot().Bubble.Kind != NoBubble {
		t.Error("attention bubble past 5200 ms")
	}
}

func TestFixedMessage(t *testing.T) {
	m, c := newMachine()
	long := ""
	for range 100 {
		long += "猫"
	}
	m.SetFixedMessage(long)
	if b := m.Snapshot().Bubble; b.Kind != BubbleFixed || len([]rune(b.Text)) != 80 {
		t.Fatalf("fixed message %+v", b)
	}
	m.Agent(agent.Event{Agent: "claude", State: agent.StateComplete})
	c.advance(1800 * ms)
	if m.Snapshot().Bubble.Kind != BubbleFixed {
		t.Error("base bubble did not come back")
	}
}
