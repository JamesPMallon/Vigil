//go:build linux
// +build linux

package main

// Stub implementations for Linux (build machine)
func (a *App) setupSystray() {
	// No-op on Linux
}

func (a *App) onSystrayReady() {
	// No-op
}

func (a *App) onSystrayExit() {
	// No-op
}

func quitSystray() {
	// No-op
}
