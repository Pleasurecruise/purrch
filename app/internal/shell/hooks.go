package shell

import (
	"fmt"
	"os"

	"github.com/egoist/mygo"

	"github.com/Pleasurecruise/purrch/app/internal/agent"
	"github.com/Pleasurecruise/purrch/app/internal/store"
)

// RemoveHooks removes every agent hook and returns the exit code.
func RemoveHooks() int {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	var recorded []store.HookRecord
	if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
		if s, err := store.Open(dir); err == nil {
			if state, err := s.LoadState(); err == nil {
				recorded = state.Hooks
				state.Hooks = nil
				defer func() { _ = s.SaveState(state) }()
			}
			if set, err := s.LoadSettings(); err == nil {
				for id := range set.Agents {
					set.Agents[id] = false
				}
				_ = s.SaveSettings(set)
			}
		}
	}
	errs := agent.RemoveAll(home, recorded)
	for _, err := range errs {
		fmt.Fprintln(os.Stderr, err)
	}
	if len(errs) > 0 {
		return 1
	}
	fmt.Fprintln(os.Stdout, "Purrch hooks removed.")
	return 0
}
