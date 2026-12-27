package main

import (
	"context"
	"log"
	"os"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"
	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/instance"
)

const (
	defaultWindowWidth     = 740
	defaultWindowHeight    = 560
	defaultWindowMinWidth  = 320
	defaultWindowMinHeight = 500
)

// shouldHideOnWindowClose reports whether closing the main window should hide
// to the system tray instead of quitting the process.
func shouldHideOnWindowClose(goos string) bool {
	return goos != "linux"
}

func isDevEnv() bool {
	return os.Getenv("MYGO_ENV") == "development" || os.Getenv("MYGO_DEV") == "1"
}

// resolveAppVersion returns "0.0.0" in dev mode (overriding MyGo's "0.1.0"
// fallback when mygo.json omits version), and otherwise prefers the packaged
// app version followed by the -ldflags version.
func resolveAppVersion(pkgVersion, ldVersion string, dev bool) string {
	if dev {
		return "0.0.0"
	}
	if pkgVersion != "" && pkgVersion != "0.0.0" {
		return pkgVersion
	}
	if ldVersion != "" {
		return ldVersion
	}
	return "0.0.0"
}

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
	app.SetInstanceLock(lock)
	defer app.history.Close()

	mygo.Use(updater.Plugin)

	appVersion := resolveAppVersion(mygo.App.Version(), version, isDevEnv())
	if appVersion != mygo.App.Version() {
		mygo.App.SetVersion(appVersion)
	}
	mygo.Updater.SetSource(newGitHubUpdaterSource(mygo.App.Version))

	view := NewDesktopView(app, appVersion)
	mygo.Theme.SetSource(mygo.ThemeSource(view.Theme()))
	tray := NewTrayManager(app)
	tray.SetAppearance(view.IsDark)
	app.tray = tray

	appCtx, cancelApp := context.WithCancel(context.Background())
	quitting := false
	mygo.App.OnBeforeQuit(func(_ *mygo.QuitEvent) {
		quitting = true
	})
	mygo.App.OnQuitCanceled(func() {
		quitting = false
	})

	mygo.App.WhenReady(func() {
		view.SyncSystem(mygo.Theme.IsDark())
		bg := "#ffffff"
		if view.IsDark() {
			bg = "#000000"
		}
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:                "Airvoice",
			Width:                defaultWindowWidth,
			Height:               defaultWindowHeight,
			MinWidth:             defaultWindowMinWidth,
			MinHeight:            defaultWindowMinHeight,
			TitleBarStyle:        mygo.TitleBarHidden,
			TrafficLightPosition: &mygo.Point{X: 12, Y: 14},
			BackgroundColor:      bg,
			Content:              ui.View(view.Render),
		})

		view.AttachWindow(win)
		tray.AttachWindow(win)
		tray.SetOnOpenSettings(view.OpenSettings)
		mygo.Theme.OnUpdated(func() {
			if view.Theme() == "system" {
				view.SyncSystem(mygo.Theme.IsDark())
			}
			view.PaintWindow()
			view.Invalidate()
			tray.UpdateStatus()
		})

		// On Linux, closing the window quits the app directly instead of hiding
		// to a system tray. On macOS and Windows, hide to tray unless quitting.
		win.OnClose(func(e *mygo.CloseEvent) {
			if shouldHideOnWindowClose(runtime.GOOS) && !quitting {
				e.PreventDefault()
				win.Hide()
				return
			}
			view.CloseSettings()
		})
		// Make Linux quit explicit: registering OnWindowAllClosed disables
		// MyGo's implicit last-window quit, so call Quit ourselves. This also
		// keeps quit working if another listener is registered later.
		if !shouldHideOnWindowClose(runtime.GOOS) {
			mygo.App.OnWindowAllClosed(func() {
				mygo.App.Quit()
			})
		}

		mygo.App.OnActivate(func(hasVisibleWindows bool) {
			// Bring the main window back even when the Settings window is
			// still visible, e.g. after the main window was closed to the tray.
			if !hasVisibleWindows || !win.IsVisible() {
				win.Show()
			}
			win.Focus()
			tray.ClearAttention()
		})
		mygo.App.OnDidBecomeActive(func() {
			if win.IsVisible() {
				tray.ClearAttention()
			}
			view.RefreshAccessibility()
		})

		app.SetCallbacks(
			func() { view.Invalidate() },
			func(msg string) {
				view.AddLog(msg)
				view.Invalidate()
			},
			func(code, message string) {
				if message != "" {
					view.ShowToast(message, "error")
				} else if code != "" {
					view.ShowToast(code, "error")
				}
				view.Invalidate()
			},
			func() {
				view.ReloadPairing()
				view.Invalidate()
			},
		)
		app.SetOnPastePermissionError(func() {
			view.HandlePastePermissionError()
		})

		tray.Start()
		app.EnableDesktopVoiceFeedback(tray)
		app.EnableDesktopVoiceHotkey()
		view.StartAccessibilityCheck()

		go func() {
			if startErr := app.Start(appCtx); startErr != nil {
				log.Printf("Failed to start transport: %v", startErr)
				mygo.Dialog.Error("Airvoice Server Error", startErr.Error())
			}
		}()

		go syncInstalledCLIForDesktop(appCtx, appVersion, app.emitLog)
	})

	mygo.App.OnWillQuit(func(e *mygo.QuitEvent) {
		view.CloseSettings()
		view.StopAccessibilityPoll()
		cancelApp()
		_ = app.StopServer()
		tray.Destroy()
		_ = lock.Release()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal("Error: ", err)
	}
}
