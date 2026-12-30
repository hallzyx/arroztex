package main

import (
	"os/exec"
	"syscall"
)

// Keeps the engine from opening a console window over the app.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
