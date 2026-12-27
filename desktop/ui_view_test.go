package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/yuler/airvoice/cli/config"
)

func TestDesktopViewRendersAllStates(t *testing.T) {
	app := newTestApp(t)
	v := NewDesktopView(app, "0.6.0")

	// 1. Pairing (LAN) in Dark mode
	img := ui.Render(v.Render, 320, 500, 1)
	if img == nil || img.Bounds().Dx() != 320 || img.Bounds().Dy() != 500 {
		t.Fatalf("unexpected pairing render bounds: %v", img.Bounds())
	}

	// 2. Connected state with logs
	app.setStatus(ConnectionStatus{
		State:      "connected",
		Mode:       "lan",
		DeviceName: "iPhone 16 Pro",
		Host:       "192.168.1.42",
		Port:       7655,
	})
	v.AddLog("测试中文语音粘贴")
	imgConn := ui.Render(v.Render, 320, 500, 1)
	if imgConn == nil || imgConn.Bounds().Dx() != 320 {
		t.Fatalf("unexpected connected render bounds")
	}

	// 3. Standalone Settings window in Light mode + English
	v.mu.Lock()
	v.settingsOpen = true
	v.theme = "light"
	v.lang = "en-US"
	v.mu.Unlock()
	imgSettings := ui.Render(v.RenderSettings, 320, 500, 1)
	if imgSettings == nil || imgSettings.Bounds().Dx() != 320 || imgSettings.Bounds().Dy() != 500 {
		t.Fatalf("unexpected settings render bounds")
	}

	// Main window still renders its main content while Settings is open.
	imgMainWithSettingsOpen := ui.Render(v.Render, 320, 500, 1)
	if imgMainWithSettingsOpen == nil || imgMainWithSettingsOpen.Bounds().Dx() != 320 {
		t.Fatalf("unexpected main render bounds while settings open")
	}

	imgWide := ui.Render(v.Render, 800, 500, 1)
	if imgWide == nil || imgWide.Bounds().Dx() != 800 {
		t.Fatalf("unexpected wide render bounds")
	}
}

func TestPersistFormKeepsAppearanceWhenPortIsInvalid(t *testing.T) {
	app := newTestApp(t)
	v := NewDesktopView(app, "0.6.0")
	v.mu.Lock()
	v.theme = "dark"
	v.lang = "en-US"
	v.mu.Unlock()
	v.formPort = "nope"
	v.formAutoStart = true

	v.persistForm()

	got := app.GetSettings()
	if got.Theme != "dark" || got.Language != "en-US" || !got.AutoStart {
		t.Fatalf("settings = %+v, want appearance saved beside the old port", got)
	}
	if got.Port != 7654 {
		t.Fatalf("port = %d, want the previous port", got.Port)
	}
	if v.formErr != "invalid port" {
		t.Fatalf("formErr = %q, want invalid port", v.formErr)
	}
}

func TestRefreshHostIPKeepsAFreshAddress(t *testing.T) {
	app := newTestApp(t)
	v := NewDesktopView(app, "0.6.0")
	v.mu.Lock()
	v.hostIP = "keep"
	v.hostCheckedAt = time.Now()
	v.mu.Unlock()

	v.refreshHostIP()

	v.mu.Lock()
	if v.hostIP != "keep" {
		t.Fatalf("host = %q, want the fresh address kept", v.hostIP)
	}
	v.hostIP = "stale"
	v.hostCheckedAt = time.Now().Add(-3 * time.Second)
	v.mu.Unlock()

	v.refreshHostIP()

	v.mu.Lock()
	defer v.mu.Unlock()
	if v.hostIP == "stale" {
		t.Fatal("stale host address was not refreshed")
	}
	if time.Since(v.hostCheckedAt) > time.Second {
		t.Fatal("host check time was not updated")
	}
}

func TestNextWideHysteresis(t *testing.T) {
	if !nextWide(false, defaultWindowWidth) {
		t.Fatalf("default launch width %d should open in wide layout (>= %d)", defaultWindowWidth, splitEnter)
	}
	if defaultWindowMinWidth != 320 || defaultWindowMinHeight != 500 {
		t.Fatalf("min window size = %dx%d, want 320x500", defaultWindowMinWidth, defaultWindowMinHeight)
	}
	if nextWide(false, 679) {
		t.Fatal("narrow layout should hold below 680")
	}
	if !nextWide(false, 680) {
		t.Fatal("layout should split at 680")
	}
	if !nextWide(true, 640) {
		t.Fatal("split layout should hold at 640")
	}
	if nextWide(true, 639) {
		t.Fatal("split layout should collapse below 640")
	}
}

func TestToggleRelayRemembersLastMode(t *testing.T) {
	app := newTestApp(t)
	v := NewDesktopView(app, "0.6.0")

	// Turning on from default off enables official relay.
	v.toggleRelay(true)
	got := app.GetSettings()
	if got.RelayMode != config.RelayModeOfficial || got.LastRelayMode != config.RelayModeOfficial {
		t.Fatalf("after first toggle on: %+v, want official", got)
	}
	if v.formModeIdx != relayModeIndex(config.RelayModeOfficial) {
		t.Fatalf("formModeIdx = %d, want official", v.formModeIdx)
	}

	// Switch to custom relay, then toggle off and back on -> restores custom.
	custom := got
	custom.RelayMode = config.RelayModeCustom
	custom.RelayURL = "wss://relay.example.com/ws"
	if err := app.SaveSettings(custom); err != nil {
		t.Fatal(err)
	}
	v.toggleRelay(false)
	got = app.GetSettings()
	if got.RelayMode != config.RelayModeOff || got.LastRelayMode != config.RelayModeCustom {
		t.Fatalf("after toggle off from custom: %+v", got)
	}
	v.toggleRelay(true)
	got = app.GetSettings()
	if got.RelayMode != config.RelayModeCustom {
		t.Fatalf("after toggle on: relayMode = %q, want custom", got.RelayMode)
	}
	if v.formModeIdx != relayModeIndex(config.RelayModeCustom) {
		t.Fatalf("formModeIdx = %d, want custom", v.formModeIdx)
	}

	// Render both official and custom relay states (connecting / ready / error).
	for _, relayState := range []string{"connecting", "connected", "error"} {
		app.setStatus(ConnectionStatus{
			State:      "waiting",
			Mode:       config.ModeLAN,
			Port:       7654,
			RelayMode:  config.RelayModeCustom,
			RelayState: relayState,
		})
		if img := ui.Render(v.Render, 320, 500, 1); img == nil || img.Bounds().Dx() != 320 {
			t.Fatalf("unexpected render bounds for relayState=%s", relayState)
		}
	}

	// If custom URL is cleared while off, toggling back on falls back to official.
	cleared := app.GetSettings()
	cleared.RelayMode = config.RelayModeOff
	cleared.RelayURL = ""
	if err := app.SaveSettings(cleared); err != nil {
		t.Fatal(err)
	}
	v.toggleRelay(true)
	if got := app.GetSettings().RelayMode; got != config.RelayModeOfficial {
		t.Fatalf("fallback relayMode = %q, want official", got)
	}
}

func TestShouldHideOnWindowClose(t *testing.T) {
	if shouldHideOnWindowClose("linux") {
		t.Fatal("linux should quit on window close instead of hiding to tray")
	}
	if !shouldHideOnWindowClose("darwin") {
		t.Fatal("darwin should hide to tray on window close")
	}
	if !shouldHideOnWindowClose("windows") {
		t.Fatal("windows should hide to tray on window close")
	}
}

func TestResolveAppVersion(t *testing.T) {
	if got := resolveAppVersion("0.1.0", "0.0.0", true); got != "0.0.0" {
		t.Fatalf("dev mode version = %q, want 0.0.0", got)
	}
	if got := resolveAppVersion("1.2.3", "0.0.0", false); got != "1.2.3" {
		t.Fatalf("packaged version = %q, want 1.2.3", got)
	}
	if got := resolveAppVersion("0.0.0", "1.2.3", false); got != "1.2.3" {
		t.Fatalf("ldflags fallback = %q, want 1.2.3", got)
	}
	if got := resolveAppVersion("", "", false); got != "0.0.0" {
		t.Fatalf("empty fallback = %q, want 0.0.0", got)
	}
}

func TestFormatLogsAndConnectedModes(t *testing.T) {
	if got := formatLogs(nil); got != "" {
		t.Fatalf("empty formatLogs = %q, want empty", got)
	}
	got := formatLogs([]logEntry{
		{Time: "12:00:01", Text: "hello"},
		{Time: "12:00:02", Text: "world"},
	})
	if got != "[12:00:01] hello\n[12:00:02] world" {
		t.Fatalf("formatLogs = %q", got)
	}

	app := newTestApp(t)
	v := NewDesktopView(app, "0.0.0")
	v.AddLog("first line")
	v.AddLog("second line")

	for _, mode := range []string{config.ModeLAN, config.ModeRelay} {
		app.setStatus(ConnectionStatus{
			State:      "connected",
			Mode:       mode,
			DeviceName: "iPhone 16 Pro",
			Host:       "192.168.1.42",
			Port:       7654,
			RelayMode:  config.RelayModeOfficial,
			RelayState: "connected",
			Devices: []ConnectedDevice{
				{ID: "lan-1", Name: "iPhone 16 Pro", Mode: config.ModeLAN, Addr: "192.168.1.42"},
				{ID: "relay", Name: "Pixel 9", Mode: config.ModeRelay, Addr: "relay-airvoice.yuler.cc"},
			},
		})
		if img := ui.Render(v.Render, 800, 500, 1); img == nil || img.Bounds().Dx() != 800 {
			t.Fatalf("unexpected wide render for connected mode=%s", mode)
		}
		if img := ui.Render(v.Render, 320, 500, 1); img == nil || img.Bounds().Dx() != 320 {
			t.Fatalf("unexpected narrow render for connected mode=%s", mode)
		}
	}
}

func TestSettingsWindowOptionsDefaultsAndPersistenceKey(t *testing.T) {
	opts := settingsWindowOptions("Settings", "#ffffff", func(*ui.Context) {})
	if opts.StateKey != settingsWindowStateKey {
		t.Fatalf("StateKey = %q, want %q", opts.StateKey, settingsWindowStateKey)
	}
	if opts.X != 0 || opts.Y != 0 {
		t.Fatalf("initial position = (%d,%d), want (0,0) for default centering", opts.X, opts.Y)
	}
	if opts.Width != 320 || opts.Height != 500 {
		t.Fatalf("size = %dx%d, want 320x500", opts.Width, opts.Height)
	}
	if opts.MinWidth != 320 || opts.MinHeight != 420 {
		t.Fatalf("min size = %dx%d, want 320x420", opts.MinWidth, opts.MinHeight)
	}
	if opts.DisableResize {
		t.Fatal("expected Settings window to be resizable")
	}
	if opts.Parent != nil {
		t.Fatal("expected Settings window to be an independent top-level window")
	}
}

func TestSettingsWindowLifecycleAndShortcuts(t *testing.T) {
	app := newTestApp(t)
	v := NewDesktopView(app, "0.7.0")

	var opened int
	var lastOpts mygo.WindowOptions
	v.newSettingsWin = func(opts mygo.WindowOptions) *mygo.Window {
		opened++
		lastOpts = opts
		return nil
	}

	// Main window Cmd+, opens the standalone Settings window.
	mainTester := ui.NewTester(v.Render, 320, 500)
	mainTester.Key(ui.Cmd, ui.KeyComma)
	if opened != 1 {
		t.Fatalf("opened = %d, want 1", opened)
	}
	if !v.settingsOpen {
		t.Fatal("expected settingsOpen=true after Cmd+,")
	}
	if lastOpts.StateKey != settingsWindowStateKey {
		t.Fatalf("lastOpts.StateKey = %q, want %q", lastOpts.StateKey, settingsWindowStateKey)
	}

	// Settings window Esc closes it when not recording a hotkey.
	settingsTester := ui.NewTester(v.RenderSettings, 320, 500)
	settingsTester.Key(0, ui.KeyEscape)
	if v.settingsOpen {
		t.Fatal("expected settingsOpen=false after Esc in Settings window")
	}

	// Re-open, edit a focused port field, then close via Cmd+W -> flushes form.
	v.OpenSettings()
	v.mu.Lock()
	v.formPort = "7777"
	v.portFocused = true
	v.mu.Unlock()
	settingsTester.Key(ui.Cmd, ui.KeyW)
	if v.settingsOpen {
		t.Fatal("expected settingsOpen=false after Cmd+W in Settings window")
	}
	if got := app.GetSettings().Port; got != 7777 {
		t.Fatalf("Port = %d, want 7777 flushed on close", got)
	}
}

func TestSettingsToastIsIsolatedFromMainToast(t *testing.T) {
	app := newTestApp(t)
	v := NewDesktopView(app, "0.7.0")
	v.ShowSettingsToast("Copied", "success")

	v.mu.Lock()
	defer v.mu.Unlock()
	if v.settingsToastMsg != "Copied" {
		t.Fatalf("settingsToastMsg = %q, want Copied", v.settingsToastMsg)
	}
	if v.toastMsg != "" {
		t.Fatalf("main toastMsg = %q, want empty", v.toastMsg)
	}
}
