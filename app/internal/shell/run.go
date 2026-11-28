// Package shell wires the cat to the system: windows, menus, tray, input.
package shell

import (
	"log"
	"log/slog"
	"os"

	"github.com/egoist/mygo"

	"github.com/Pleasurecruise/purrch/app/internal/platform"
)

// Run runs the app.
func Run() {
	if os.Getenv("PURRCH_DEBUG") != "" {
		slog.SetLogLoggerLevel(slog.LevelDebug)
	}
	platform.Prepare()
	mygo.App.OnWindowAllClosed(func() {})
	a := &app{}
	mygo.App.WhenReady(func() {
		a.start()
		go a.tickPomodoro()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
