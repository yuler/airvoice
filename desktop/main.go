package main

import (
	"context"
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"
	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/instance"
)

// version is injected at build time via -ldflags="-X main.version=...".
var version = "0.0.0"

func main() {
	lock, lockErr := instance.Acquire(config.LockPath(), instance.KindDesktop)
	if lockErr != nil {
		log.Printf("Another Airvoice instance is already running: %v", lockErr)
		mygo.App.WhenReady(func() {
			mygo.Dialog.Error("Airvoice Already Running", lockErr.Error())
			mygo.App.Quit()
		})
		_ = mygo.App.Run()
		os.Exit(1)
	}
	defer lock.Release()

	app, err := NewApp()
	if err != nil {
		log.Fatal("Failed to initialize app: ", err)
	}
	defer app.history.Close()

	mygo.Use(updater.Plugin)

	appVersion := mygo.App.Version()
	if appVersion == "" || appVersion == "0.0.0" {
		appVersion = version
	}

	view := NewDesktopView(app, appVersion)
	mygo.Theme.SetSource(mygo.ThemeSource(view.Theme()))
	tray := NewTrayManager(app)
	tray.SetAppearance(view.IsDark)
	app.tray = tray

	appCtx, cancelApp := context.WithCancel(context.Background())

	mygo.App.WhenReady(func() {
		view.SyncSystem(mygo.Theme.IsDark())
		bg := "#ffffff"
		if view.IsDark() {
			bg = "#000000"
		}
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:                "Airvoice",
			Width:                320,
			Height:               500,
			MinWidth:             320,
			MinHeight:            500,
			TitleBarStyle:        mygo.TitleBarHidden,
			TrafficLightPosition: &mygo.Point{X: 12, Y: 14},
			BackgroundColor:      bg,
			Content:              ui.View(view.Render),
		})

		view.AttachWindow(win)
		tray.AttachWindow(win)
		mygo.Theme.OnUpdated(func() {
			if view.Theme() == "system" {
				view.SyncSystem(mygo.Theme.IsDark())
			}
			view.PaintWindow()
			win.Invalidate()
			tray.UpdateStatus()
		})

		// Hide to tray instead of quitting when the window close button is triggered.
		win.OnClose(func(e *mygo.CloseEvent) {
			e.PreventDefault()
			win.Hide()
		})

		mygo.App.OnActivate(func(hasVisibleWindows bool) {
			if !hasVisibleWindows {
				win.Show()
			}
			win.Focus()
			tray.ClearAttention()
		})
		mygo.App.OnDidBecomeActive(func() {
			if win.IsVisible() {
				tray.ClearAttention()
			}
		})

		app.SetCallbacks(
			func() { win.Invalidate() },
			func(msg string) {
				view.AddLog(msg)
				win.Invalidate()
			},
			func(code, message string) {
				if message != "" {
					view.ShowToast(message, "error")
				} else if code != "" {
					view.ShowToast(code, "error")
				}
				win.Invalidate()
			},
			func() {
				view.ReloadPairing()
				win.Invalidate()
			},
		)

		tray.Start()

		go func() {
			if startErr := app.Start(appCtx); startErr != nil {
				log.Printf("Failed to start transport: %v", startErr)
				mygo.Dialog.Error("Airvoice Server Error", startErr.Error())
			}
		}()
	})

	mygo.App.OnWillQuit(func(e *mygo.QuitEvent) {
		cancelApp()
		_ = app.StopServer()
		tray.Destroy()
		_ = lock.Release()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal("Error: ", err)
	}
}
