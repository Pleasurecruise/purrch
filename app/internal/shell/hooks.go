package shell

import (
	"errors"
	"fmt"
	"os"

	"github.com/egoist/mygo"

	"github.com/Pleasurecruise/purrch/app/internal/agent"
	"github.com/Pleasurecruise/purrch/app/internal/store"
)

// RemoveHooks removes every agent hook and returns the exit code.
func RemoveHooks() int {
	var (
		s        *store.Store
		set      store.Settings
		state    store.State
		setErr   = errors.New("no store")
		stateErr = setErr
	)
	if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
		if s, err = store.Open(dir); err == nil {
			set, setErr = s.LoadSettings()
			state, stateErr = s.LoadState()
		}
	}
	errs := removeAllHooks(&set, &state)
	if setErr == nil {
		_ = s.SaveSettings(set)
	}
	if stateErr == nil {
		_ = s.SaveState(state)
	}
	for _, err := range errs {
		fmt.Fprintln(os.Stderr, err)
	}
	if len(errs) > 0 {
		return 1
	}
	fmt.Fprintln(os.Stdout, "Purrch hooks removed.")
	return 0
}

func removeAllHooks(set *store.Settings, state *store.State) []error {
	for id := range set.Agents {
		set.Agents[id] = false
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return []error{err}
	}
	errs := agent.RemoveAll(home, state.Hooks)
	if len(errs) == 0 {
		state.Hooks = nil
	}
	return errs
}
