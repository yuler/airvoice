package main

import (
	"testing"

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
