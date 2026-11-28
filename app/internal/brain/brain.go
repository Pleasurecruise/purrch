// Package brain runs the behaviour machine and the scheduler on one goroutine.
package brain

import (
	"context"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/agent"
	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/app/internal/input"
	"github.com/Pleasurecruise/purrch/app/internal/routine"
)

// Brain is the behaviour goroutine.
type Brain struct {
	work chan func(*behavior.Machine, *routine.Scheduler)
}

// New makes a brain.
func New() *Brain {
	return &Brain{work: make(chan func(*behavior.Machine, *routine.Scheduler), 256)}
}

// Clock is the wall clock.
type Clock struct{}

// Now is time.Now.
func (Clock) Now() time.Time { return time.Now() }

// Run runs until ctx ends, publishing every new snapshot.
func (b *Brain) Run(ctx context.Context, m *behavior.Machine, s *routine.Scheduler, publish func(behavior.Snapshot)) {
	routineTick := time.NewTicker(time.Second)
	defer routineTick.Stop()
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	last := m.Snapshot()
	publish(last)
	for {
		select {
		case <-ctx.Done():
			return
		case f := <-b.work:
			f(m, s)
		case now := <-routineTick.C:
			for _, fire := range s.Due(now) {
				apply(m, fire)
			}
		case <-timer.C:
		}
		snap := m.Snapshot()
		if snap != last {
			last = snap
			publish(snap)
		}
		next := m.Next()
		wait := time.Hour
		if !next.IsZero() {
			wait = max(time.Until(next), time.Millisecond)
		}
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(wait)
	}
}

func apply(m *behavior.Machine, f routine.Fire) {
	switch f.Kind {
	case routine.Stretch:
		m.Do(behavior.CmdStretch)
	case routine.Reminder:
		kind := behavior.RemindDrink
		switch f.Reminder.Action {
		case "stretch":
			kind = behavior.RemindStretch
		case "jump":
			kind = behavior.RemindJump
		}
		m.Remind(kind, f.Reminder.Message)
	case routine.FocusOver:
		m.PomodoroEnded(true)
	case routine.BreakOver:
		m.PomodoroEnded(false)
	}
}

// Do runs f on the brain's goroutine.
func (b *Brain) Do(f func(*behavior.Machine, *routine.Scheduler)) { b.work <- f }

// Machine runs f on the brain's goroutine.
func (b *Brain) Machine(f func(*behavior.Machine)) {
	b.Do(func(m *behavior.Machine, _ *routine.Scheduler) { f(m) })
}

// Pointer reports the cursor over the cat's box.
func (b *Brain) Pointer(nx, ny float64, over bool) {
	b.Machine(func(m *behavior.Machine) { m.Pointer(nx, ny, over) })
}

// DragStarted reports a drag of the cat.
func (b *Brain) DragStarted() { b.Machine(func(m *behavior.Machine) { m.DragStarted() }) }

// DragEnded reports the drop.
func (b *Brain) DragEnded(side behavior.Side) {
	b.Machine(func(m *behavior.Machine) { m.DragEnded(side) })
}

// Clicked reports a click on the cat.
func (b *Brain) Clicked() { b.Machine(func(m *behavior.Machine) { m.Clicked() }) }

// Extend plays an extension.
func (b *Brain) Extend(e behavior.Extension, side behavior.Side) {
	b.Machine(func(m *behavior.Machine) { m.Extend(e, side) })
}

// GlobalClick passes a click away from the cat.
func (b *Brain) GlobalClick(side behavior.Side) {
	b.Machine(func(m *behavior.Machine) { m.GlobalClick(side) })
}

// Near passes where the cursor is from the cat's head.
func (b *Brain) Near(x, y float64) { b.Machine(func(m *behavior.Machine) { m.Near(x, y) }) }

// Landed passes a landing after a fall of px.
func (b *Brain) Landed(px float64) { b.Machine(func(m *behavior.Machine) { m.Landed(px) }) }

// AtEdge passes a stop at the end of a window top.
func (b *Brain) AtEdge(side behavior.Side) { b.Machine(func(m *behavior.Machine) { m.AtEdge(side) }) }

// Shaken passes a shake while held.
func (b *Brain) Shaken() { b.Machine(func(m *behavior.Machine) { m.Shaken() }) }

// Flung passes a throw on letting go.
func (b *Brain) Flung() { b.Machine(func(m *behavior.Machine) { m.Flung() }) }

// FloorShifted passes a move of the window under the cat.
func (b *Brain) FloorShifted() { b.Machine(func(m *behavior.Machine) { m.FloorShifted() }) }

// FloorLost passes the loss of the surface under the cat.
func (b *Brain) FloorLost() { b.Machine(func(m *behavior.Machine) { m.FloorLost() }) }

// Body passes how the cat's body moves.
func (b *Brain) Body(body behavior.Body) { b.Machine(func(m *behavior.Machine) { m.Body(body) }) }

// Input passes one global input edge.
func (b *Brain) Input(f input.Frame) { b.Machine(func(m *behavior.Machine) { m.Input(f) }) }

// CursorStep passes one 60 Hz cursor step.
func (b *Brain) CursorStep(dx, dy float64) {
	b.Machine(func(m *behavior.Machine) { m.CursorStep(dx, dy) })
}

// Agent passes an AI agent event.
func (b *Brain) Agent(e agent.Event) { b.Machine(func(m *behavior.Machine) { m.Agent(e) }) }
