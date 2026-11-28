// Purrch is a cat that sits on your desktop. It taps along when you type,
// pounces when you shake the cursor, sleeps when you leave it alone, and
// reacts when your AI coding agent is thinking, working or waiting for you.
//
//	go tool mygo dev           # run it
//	purrch hooks remove        # remove its agent hooks, without the UI
package main

import (
	"os"

	"github.com/Pleasurecruise/purrch/app/internal/shell"
)

func main() {
	if len(os.Args) == 3 && os.Args[1] == "hooks" && os.Args[2] == "remove" {
		os.Exit(shell.RemoveHooks())
	}
	shell.Run()
}
