package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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

	// 3. Settings view in Light mode + English
	v.mu.Lock()
	v.showSettings = true
	v.theme = "light"
	v.lang = "en-US"
	v.mu.Unlock()
	imgSettings := ui.Render(v.Render, 320, 500, 1)
	if imgSettings == nil || imgSettings.Bounds().Dx() != 320 {
		t.Fatalf("unexpected settings render bounds")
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
	if got.Port != 7655 {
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
