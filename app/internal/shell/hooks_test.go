package shell

import (
	"testing"

	"github.com/Pleasurecruise/purrch/app/internal/store"
)

func TestRemoveAllHooks(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	set := store.Settings{Agents: map[string]bool{"claude": true, "codex": true}}
	state := store.State{}
	if errs := removeAllHooks(&set, &state); len(errs) > 0 {
		t.Fatal(errs)
	}
	for id, on := range set.Agents {
		if on {
			t.Errorf("%s still on", id)
		}
	}
	if state.Hooks != nil {
		t.Errorf("hook records kept: %v", state.Hooks)
	}
}
