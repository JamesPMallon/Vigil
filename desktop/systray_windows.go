//go:build windows
// +build windows

package main

import (
	_ "embed"
	"os"

	"github.com/getlantern/systray"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed build/windows/icon.ico
var trayIconData []byte

func (a *App) setupSystray() {
	systray.Run(a.onSystrayReady, a.onSystrayExit)
}

func (a *App) onSystrayReady() {
	// Set embedded icon (ICO format)
	if len(trayIconData) > 0 {
		systray.SetIcon(trayIconData)
	}

	systray.SetTitle("Vigil")
	systray.SetTooltip("Vigil")

	mShow := systray.AddMenuItem("Show Vigil", "Show the main window")
	mHide := systray.AddMenuItem("Hide Vigil", "Hide the main window")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "Quit Vigil")

	go func() {
		for {
			select {
			case <-mShow.ClickedCh:
				runtime.WindowShow(a.ctx)
			case <-mHide.ClickedCh:
				runtime.WindowHide(a.ctx)
			case <-mQuit.ClickedCh:
				systray.Quit()
				runtime.Quit(a.ctx)
				os.Exit(0)
				return
			}
		}
	}()
}

func (a *App) onSystrayExit() {
	// Cleanup when systray exits
}

func quitSystray() {
	systray.Quit()
}
