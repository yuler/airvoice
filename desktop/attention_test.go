package main

import (
	"bytes"
	"image/png"
	"testing"
)

func TestIconWithDot(t *testing.T) {
	if len(trayAlert) == 0 || len(dockAlert) == 0 {
		t.Fatal("alert icons were not built")
	}
	for _, name := range []string{"tray", "dock"} {
		src := trayAlert
		if name == "dock" {
			src = dockAlert
		}
		img, err := png.Decode(bytes.NewReader(src))
		if err != nil {
			t.Fatalf("%s alert is not a png: %v", name, err)
		}
		if img.Bounds().Dx() < 16 || img.Bounds().Dy() < 16 {
			t.Fatalf("%s alert is too small: %v", name, img.Bounds())
		}
	}
}
