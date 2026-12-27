package main

import (
	"fmt"
	"log"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/yuler/airvoice/cli/config"
)

type TrayManager struct {
	app            *App
	win            *mygo.Window
	onOpenSettings func()
	once           sync.Once
	mu             sync.Mutex
	tray           *mygo.Tray
	statusItem     *mygo.MenuItem
	pulseGen       int
	pulsing        bool
	voiceListening bool
	dark           func() bool
}

func NewTrayManager(app *App) *TrayManager {
	return &TrayManager{app: app}
}

func (t *TrayManager) AttachWindow(win *mygo.Window) {
	t.mu.Lock()
	t.win = win
	t.mu.Unlock()
}

// SetOnOpenSettings registers the callback invoked when the user clicks
// Settings… in the tray menu.
func (t *TrayManager) SetOnOpenSettings(fn func()) {
	t.mu.Lock()
	t.onOpenSettings = fn
	t.mu.Unlock()
}

// SetAppearance reports whether the window is currently dark. The Dock dot
// uses the same palette as the status strip.
func (t *TrayManager) SetAppearance(dark func() bool) {
	t.mu.Lock()
	t.dark = dark
	t.mu.Unlock()
}

// Start creates the native system tray icon and menu using MyGo's pure-Go Tray API.
func (t *TrayManager) Start() {
	t.once.Do(func() {
		t.pushDockIcon()
		statusItem := &mygo.MenuItem{
			Label: t.statusLabel(),
		}
		statusItem.SetEnabled(false)
		showItem := &mygo.MenuItem{
			Label: "Show Airvoice",
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				t.showWindow()
			},
		}
		hideItem := &mygo.MenuItem{
			Label: "Hide Window",
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				t.hideWindow()
			},
		}
		settingsItem := &mygo.MenuItem{
			Label: "Settings…",
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				t.openSettings()
			},
		}
		quitItem := &mygo.MenuItem{
			Label: "Quit Airvoice",
			Click: func(_ *mygo.MenuItem, _ *mygo.Window) {
				mygo.App.Quit()
			},
		}

		menu := mygo.NewMenu([]*mygo.MenuItem{
			statusItem,
			mygo.Separator(),
			showItem,
			hideItem,
			settingsItem,
			updater.MenuItem(),
			mygo.Separator(),
			quitItem,
		})

		tr, err := mygo.NewTray(mygo.TrayOptions{
			ID:             "airvoice-tray",
			Icon:           trayIcon,
			IconIsTemplate: true,
			ToolTip:        "Airvoice",
			Menu:           menu,
		})
		if err != nil {
			log.Printf("Failed to create system tray: %v", err)
			return
		}

		t.mu.Lock()
		t.tray = tr
		t.statusItem = statusItem
		t.mu.Unlock()
	})
}

func (t *TrayManager) showWindow() {
	t.mu.Lock()
	win := t.win
	t.mu.Unlock()
	if win != nil {
		win.Show()
		win.Focus()
	}
	t.ClearAttention()
}

func (t *TrayManager) hideWindow() {
	t.mu.Lock()
	win := t.win
	t.mu.Unlock()
	if win != nil {
		win.Hide()
	}
}

func (t *TrayManager) openSettings() {
	t.mu.Lock()
	fn := t.onOpenSettings
	t.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func (t *TrayManager) UpdateStatus() {
	t.mu.Lock()
	item := t.statusItem
	t.mu.Unlock()
	if item != nil {
		item.SetLabel(t.statusLabel())
	}
	t.pushDockIcon()
}

func (t *TrayManager) appearanceDark() bool {
	t.mu.Lock()
	dark := t.dark
	t.mu.Unlock()
	if dark == nil {
		return false
	}
	return dark()
}

func (t *TrayManager) pushDockIcon() {
	if t.app == nil {
		return
	}
	t.mu.Lock()
	listening := t.voiceListening
	pulsing := t.pulsing
	t.mu.Unlock()
	dot := dockDotNRGBA(t.app.GetConnectionStatus(), t.app.GetSettings().ConnectionMode, t.appearanceDark())
	if listening {
		dot = dockListeningNRGBA(t.appearanceDark())
	}
	_, idle := installDockIcons(dot)
	if pulsing || len(idle) == 0 {
		return
	}
	_ = mygo.App.Dock.SetIcon(idle)
}

func (t *TrayManager) Destroy() {
	t.mu.Lock()
	tr := t.tray
	t.tray = nil
	t.mu.Unlock()
	if tr != nil {
		tr.Destroy()
	}
}

func (t *TrayManager) statusLabel() string {
	status := t.app.GetConnectionStatus()
	if t.isVoiceListening() {
		if status.DeviceName != "" {
			return fmt.Sprintf("Listening: %s", status.DeviceName)
		}
		return "Listening..."
	}
	switch status.State {
	case "connected":
		if status.Mode == config.ModeRelay {
			if status.DeviceName != "" {
				return fmt.Sprintf("Connected (Relay · E2E): %s", status.DeviceName)
			}
			return "Connected (Relay · E2E)"
		}
		if status.DeviceName != "" {
			return fmt.Sprintf("Connected (LAN): %s", status.DeviceName)
		}
		return "Connected (LAN)"
	case "waiting":
		return "Waiting for phone"
	case "connecting":
		if status.Mode == config.ModeRelay {
			return "Connecting to relay..."
		}
		return "Connecting..."
	case "error":
		return "Relay error"
	default:
		if status.Mode == config.ModeRelay {
			return "Relay disconnected (reconnecting...)"
		}
		return "Disconnected"
	}
}
