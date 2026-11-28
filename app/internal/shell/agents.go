package shell

import (
	"context"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Pleasurecruise/purrch/app/internal/agent"
)

func (a *app) startAgents() {
	if a.agentStop != nil {
		a.agentStop()
		a.agentStop = nil
	}
	anyOn := false
	for _, on := range a.set.Agents {
		anyOn = anyOn || on
	}
	home, _ := os.UserHomeDir()
	if !anyOn {
		if len(a.state.Hooks) > 0 {
			_, errs := agent.Reconcile(home, nil, agent.BasePort)
			a.noteHookErrors(errs)
			a.state.Hooks = nil
			a.saveState()
		}
		return
	}
	ctx, stop := context.WithCancel(a.ctx)
	a.agentStop = stop
	var dedupeMu sync.Mutex
	dedupe := agent.Dedupe{Window: 2 * time.Second}
	emit := func(e agent.Event) {
		dedupeMu.Lock()
		keep := dedupe.Keep(e, time.Now())
		dedupeMu.Unlock()
		if keep {
			a.brain.Agent(e)
		}
	}
	srv, err := agent.Listen(emit)
	if err != nil {
		a.hookProblem = err.Error()
		return
	}
	a.hookPort = srv.Port()
	go func() { _ = srv.Serve(ctx) }()
	enabled := map[string]bool{}
	for k, v := range a.set.Agents {
		enabled[k] = v
	}
	records, errs := agent.Reconcile(home, enabled, a.hookPort)
	a.noteHookErrors(errs)
	a.state.Hooks = records
	a.saveState()
	watcher := &agent.LogWatcher{Home: home, Enabled: func(id string) bool { return enabled[id] }, Emit: emit}
	go watcher.Run(ctx)
}

func (a *app) noteHookErrors(errs []error) {
	a.hookProblem = ""
	for _, err := range errs {
		a.hookProblem += err.Error() + "\n"
	}
	a.hookProblem = strings.TrimSpace(a.hookProblem)
}
