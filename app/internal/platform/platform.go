// Package platform holds the per-OS settings of the pet window and the
// permission checks. It makes no product decisions.
package platform

import (
	"errors"
	"os"

	"github.com/egoist/mygo"

	"github.com/Pleasurecruise/purrch/app/internal/inputhook"
)

// Prepare runs before App.Run.
func Prepare() { prepare() }

// SetupPetWindow makes the pet window show on every workspace, over
// full-screen apps where the system allows it, and lets it move anywhere on
// the desktop.
func SetupPetWindow(w *mygo.Window) {
	w.SetVisibleOnAllWorkspaces(true)
	unconstrain()
}

// Wayland reports a Wayland session, where other windows and the cursor
// outside the app can't be read.
func Wayland() bool { return os.Getenv("WAYLAND_DISPLAY") != "" }

// CursorKnown reports whether the cursor can be read anywhere.
func CursorKnown() bool { return !Wayland() }

// InputFix is what lets Purrch read input.
type InputFix int

// The fixes.
const (
	NoFix InputFix = iota
	InputMonitoring
	InputGroup
)

// InputProblem tells which fix an inputhook error needs.
func InputProblem(err error) InputFix {
	switch {
	case !errors.Is(err, inputhook.ErrPermission):
		return NoFix
	case inputGroupNeeded():
		return InputGroup
	}
	return InputMonitoring
}
