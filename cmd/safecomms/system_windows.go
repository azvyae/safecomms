package main

import (
	"os"

	"golang.org/x/sys/windows"
)

func noCoreDumps() {}

// consoleReady turns on escape sequences. Consoles before Windows 10 refuse.
func consoleReady() bool {
	h := windows.Handle(os.Stdout.Fd())
	var mode uint32
	if windows.GetConsoleMode(h, &mode) != nil {
		return false
	}
	return windows.SetConsoleMode(h, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) == nil
}
