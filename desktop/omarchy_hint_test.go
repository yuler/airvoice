package main

import (
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func withOmarchyPresent(t *testing.T, present bool) {
	t.Helper()
	prev := statOmarchyShare
	t.Cleanup(func() { statOmarchyShare = prev })
	if !present {
		statOmarchyShare = func(string) (os.FileInfo, error) {
			return nil, os.ErrNotExist
		}
		return
	}
	dir := t.TempDir()
	statOmarchyShare = func(string) (os.FileInfo, error) {
		return os.Stat(dir)
	}
}

func TestOmarchyTrayHintHiddenWhenOmarchyIsAbsent(t *testing.T) {
	app := newTestApp(t)
	withOmarchyPresent(t, false)
	if app.ShowOmarchyTrayHint() {
		t.Fatal("hint must stay hidden when Omarchy is not installed")
	}
}

func TestOmarchyTrayHintDismissPersistsAcrossSave(t *testing.T) {
	app := newTestApp(t)
	withOmarchyPresent(t, true)
	if !app.ShowOmarchyTrayHint() {
		t.Fatal("expected the hint on a fresh Omarchy install")
	}

	if err := app.DismissOmarchyTrayHint(); err != nil {
		t.Fatal(err)
	}
	if app.ShowOmarchyTrayHint() {
		t.Fatal("hint still visible after dismiss")
	}

	if err := app.SaveSettings(app.GetSettings()); err != nil {
		t.Fatal(err)
	}
	reloaded, err := NewApp()
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.ShowOmarchyTrayHint() {
		t.Fatal("dismiss flag did not survive a settings save")
	}
}

func TestOmarchyTrayHintRendersUntilDismissed(t *testing.T) {
	app := newTestApp(t)
	withOmarchyPresent(t, true)
	v := NewDesktopView(app, "0.6.0")

	for _, lang := range []string{"zh-CN", "en-US"} {
		v.mu.Lock()
		v.lang = lang
		v.mu.Unlock()
		img := ui.Render(v.Render, 320, 640, 1)
		if img == nil || img.Bounds().Dx() != 320 {
			t.Fatalf("failed rendering %s hint", lang)
		}
	}

	if err := app.DismissOmarchyTrayHint(); err != nil {
		t.Fatal(err)
	}
	img := ui.Render(v.Render, 320, 500, 1)
	if img == nil || img.Bounds().Dx() != 320 {
		t.Fatal("failed rendering after dismiss")
	}
}
