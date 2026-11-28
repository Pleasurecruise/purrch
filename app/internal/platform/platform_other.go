//go:build !darwin

package platform

import (
	"context"
	"runtime"
)

func prepare() {}

func unconstrain() {}

func inputGroupNeeded() bool { return runtime.GOOS == "linux" }

// PetPanel is off here: on Windows a panel gets rounded corners, and on Linux
// it moves to the layer shell, which the pet window doesn't use.
const PetPanel = false

// FixInput has nothing to open: Windows and X11 need no permission, and the
// input group is joined from a terminal, as settings says.
func FixInput(context.Context) error { return nil }

// InputGranted reports whether input can be read.
func InputGranted() bool { return false }
