// Package platform holds the per-OS settings of the pet window and the
// permission checks. It makes no product decisions.
package platform

import (
	"errors"
	"os"

	"github.com/egoist/mygo"

	"github.com/Pleasurecruise/purrch/app/internal/inputhook"
	"github.com/Pleasurecruise/purrch/app/locales"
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

// InputProblem turns an inputhook error into what settings says, or "".
func InputProblem(err error) string {
	if !errors.Is(err, inputhook.ErrPermission) {
		return ""
	}
	if inputGroupNeeded() {
		return locales.InputGroupMissing()
	}
	return locales.InputMonitoringMissing()
}
