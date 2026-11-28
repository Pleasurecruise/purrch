package brain

import (
	"context"
	"testing"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/app/internal/routine"
)

func TestPublish(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := New()
	snaps := make(chan behavior.Snapshot, 8)
	m := behavior.New(behavior.DefaultTuning(), Clock{}, 1)
	go b.Run(ctx, m, &routine.Scheduler{}, func(s behavior.Snapshot) { snaps <- s })
	<-snaps
	b.Machine(func(m *behavior.Machine) { m.Do(behavior.CmdJump) })
	select {
	case s := <-snaps:
		if s.Action != behavior.Jump {
			t.Errorf("published action %v after the jump command", s.Action)
		}
	case <-time.After(time.Second):
		t.Fatal("no snapshot published after a change")
	}
}
