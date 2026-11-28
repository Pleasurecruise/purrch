package shell

import (
	"time"

	"github.com/egoist/mygo"

	"github.com/Pleasurecruise/purrch/app/internal/behavior"
	"github.com/Pleasurecruise/purrch/app/internal/routine"
)

func (a *app) tickPomodoro() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-a.ctx.Done():
			return
		case <-t.C:
		}
		var running bool
		mygo.RunOnMain(func() { running = a.pomodoro.Phase != routine.Idle })
		if !running {
			continue
		}
		a.brain.Do(func(_ *behavior.Machine, s *routine.Scheduler) {
			p := s.Pomodoro
			a.win.Update(func() { a.pomodoro = p; a.refreshBadges() })
		})
	}
}
