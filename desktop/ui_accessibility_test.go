package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAccessibilityGuideLifecycleAndRender(t *testing.T) {
	app := newTestApp(t)
	v := NewDesktopView(app, "0.6.0")

	trusted := false
	v.mu.Lock()
	v.access.supported = true
	v.access.trusted = true
	v.access.checkFn = func() bool { return trusted }
	v.access.openSettingsFn = func() error { return nil }
	v.mu.Unlock()
	defer v.StopAccessibilityPoll()

	// 1. Launch check detects untrusted and opens the guide overlay.
	v.StartAccessibilityCheck()
	v.mu.Lock()
	if v.access.trusted || !v.access.open {
		v.mu.Unlock()
		t.Fatalf("expected guide open when untrusted: trusted=%v open=%v", v.access.trusted, v.access.open)
	}
	v.mu.Unlock()

	if img := ui.Render(v.Render, 320, 500, 1); img == nil || img.Bounds().Dx() != 320 {
		t.Fatalf("failed rendering guide overlay in zh/dark")
	}

	// 2. Dismissing the guide keeps the compact warning banner visible.
	v.DismissAccessibilityGuide()
	v.mu.Lock()
	if v.access.open || v.access.trusted {
		v.mu.Unlock()
		t.Fatalf("expected guide closed and still untrusted after dismiss")
	}
	v.theme = "light"
	v.lang = "en-US"
	v.mu.Unlock()

	if img := ui.Render(v.Render, 320, 500, 1); img == nil || img.Bounds().Dx() != 320 {
		t.Fatalf("failed rendering warning banner in en/light")
	}

	// 3. A paste permission failure re-opens the guide.
	v.HandlePastePermissionError()
	v.mu.Lock()
	if !v.access.open {
		v.mu.Unlock()
		t.Fatalf("expected HandlePastePermissionError to reopen guide")
	}
	v.mu.Unlock()

	// 4. Granting permission auto-dismisses the guide and shows a localized toast.
	trusted = true
	v.RefreshAccessibility()
	v.mu.Lock()
	if !v.access.trusted || v.access.open {
		v.mu.Unlock()
		t.Fatalf("expected trusted=true and open=false after grant")
	}
	toast := v.toastMsg
	v.mu.Unlock()
	if toast != stringsEN.AccessGrantedToast {
		t.Fatalf("toast = %q, want %q", toast, stringsEN.AccessGrantedToast)
	}
}
