package main

import (
	"bytes"
	"image"
	"image/png"
	"testing"
	"time"
)

func TestDockIconRounded(t *testing.T) {
	if len(dockIdle) == 0 {
		t.Fatal("dock icon was not built")
	}
	img, err := png.Decode(bytes.NewReader(dockIdle))
	if err != nil {
		t.Fatalf("dock icon is not a png: %v", err)
	}
	b := img.Bounds()
	if b.Dx() < 16 || b.Dy() < 16 {
		t.Fatalf("dock icon is too small: %v", b)
	}
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Fatal("dock icon corner should be transparent")
	}
	if _, _, _, a := img.At(b.Dx()/2, b.Dy()/2).RGBA(); a == 0 {
		t.Fatal("dock icon center should be opaque")
	}
	if len(dockFrames) != 8 {
		t.Fatalf("dock frames = %d, want 8", len(dockFrames))
	}
	if string(dockFrames[3]) == string(dockIdle) {
		t.Fatal("waveform frame matches the idle dock icon")
	}
	if len(trayFrames) != len(dockFrames) {
		t.Fatalf("tray frames = %d, want %d", len(trayFrames), len(dockFrames))
	}
	if string(trayFrames[3]) == string(trayIcon) {
		t.Fatal("tray pulse frame matches the idle tray icon")
	}
	if string(trayFrames[len(trayFrames)-1]) != string(trayIcon) {
		t.Fatal("last tray frame should be the idle icon")
	}
	tray, err := png.Decode(bytes.NewReader(trayIcon))
	if err != nil {
		t.Fatalf("tray icon is not a png: %v", err)
	}
	if _, _, _, a := tray.At(0, 0).RGBA(); a != 0 {
		t.Fatal("tray icon corner should be transparent")
	}
	tb := tray.Bounds()
	opaque := 0
	for y := tb.Min.Y; y < tb.Max.Y; y++ {
		for x := tb.Min.X; x < tb.Max.X; x++ {
			_, _, _, a := tray.At(x, y).RGBA()
			if a > 0 {
				opaque++
			}
		}
	}
	if opaque == 0 || opaque > tb.Dx()*tb.Dy()/2 {
		t.Fatalf("tray glyph coverage = %d pixels", opaque)
	}
}

func TestQRAnimDissolvesThenRebuilds(t *testing.T) {
	from := qrGrid{n: 4, black: []bool{
		true, true, true, true,
		true, false, false, true,
		true, false, false, true,
		true, true, true, true,
	}}
	to := qrGrid{n: 4, black: []bool{
		false, true, false, true,
		true, false, true, false,
		false, true, false, true,
		true, false, true, false,
	}}
	anim := newQRAnim(from, to, time.Now())
	start := blackCount(anim.imageAt(0))
	mid := blackCount(anim.imageAt(0.5))
	end := blackCount(anim.imageAt(1))
	if start <= mid {
		t.Fatalf("dissolve did not hide modules: start %d mid %d", start, mid)
	}
	if end <= mid {
		t.Fatalf("rebuild did not draw modules: mid %d end %d", mid, end)
	}
	if end == start {
		t.Fatal("end frame matches the start frame")
	}
}

func blackCount(img image.Image) int {
	b := img.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			if r+g+bl < 0x18000 {
				n++
			}
		}
	}
	return n
}
