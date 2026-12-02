package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"testing"
)

func TestDockDotFollowsConnectionAndTheme(t *testing.T) {
	cases := []struct {
		name     string
		status   ConnectionStatus
		settings string
		dark     bool
		want     color.NRGBA
	}{
		{
			name:     "client connected",
			status:   ConnectionStatus{State: "connected", Mode: "lan"},
			settings: "lan",
			want:     nrgbaOf(lightPalette.Success),
		},
		{
			name:     "waiting",
			status:   ConnectionStatus{State: "waiting", Mode: "lan"},
			settings: "lan",
			want:     nrgbaOf(lightPalette.Warning),
		},
		{
			name:     "connecting",
			status:   ConnectionStatus{State: "connecting", Mode: "relay"},
			settings: "relay",
			want:     nrgbaOf(lightPalette.Warning),
		},
		{
			name:     "relay reconnect",
			status:   ConnectionStatus{State: "disconnected", Mode: "relay"},
			settings: "lan",
			want:     nrgbaOf(lightPalette.Warning),
		},
		{
			name:     "error",
			status:   ConnectionStatus{State: "error", Mode: "relay"},
			settings: "relay",
			dark:     true,
			want:     nrgbaOf(darkPalette.Error),
		},
		{
			name:     "lan stopped",
			status:   ConnectionStatus{State: "disconnected", Mode: "lan"},
			settings: "lan",
			want:     nrgbaOf(lightPalette.Neutral),
		},
		{
			name:     "dark connected",
			status:   ConnectionStatus{State: "connected", Mode: "lan"},
			settings: "lan",
			dark:     true,
			want:     nrgbaOf(darkPalette.Success),
		},
	}
	if nrgbaOf(lightPalette.Success) == nrgbaOf(darkPalette.Success) {
		t.Fatal("light and dark greens should differ")
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := dockDotNRGBA(tc.status, tc.settings, tc.dark)
			if got != tc.want {
				t.Fatalf("color = #%02x%02x%02x, want #%02x%02x%02x", got.R, got.G, got.B, tc.want.R, tc.want.G, tc.want.B)
			}
			img := decodePlate(t, dockPlate(logoSrc, 1, got))
			n, minX, minY, maxX, maxY := coloredBounds(img, got)
			if n < 200 {
				t.Fatalf("status dot pixels = %d", n)
			}
			if maxX-minX < 8 || absInt(maxX-minX-(maxY-minY)) > 2 {
				t.Fatalf("dot bounds = (%d,%d)-(%d,%d)", minX, minY, maxX, maxY)
			}
		})
	}
}

func TestDockDotStaysPutWhileWaveformStretches(t *testing.T) {
	col := nrgbaOf(lightPalette.Success)
	idle := decodePlate(t, dockPlate(logoSrc, 1, col))
	stretched := decodePlate(t, dockPlate(logoSrc, 1.18, col))
	_, ix0, iy0, ix1, iy1 := coloredBounds(idle, col)
	_, sx0, sy0, sx1, sy1 := coloredBounds(stretched, col)
	icx := float64(ix0+ix1) / 2
	icy := float64(iy0+iy1) / 2
	scx := float64(sx0+sx1) / 2
	scy := float64(sy0+sy1) / 2
	if math.Hypot(icx-scx, icy-scy) > 1.5 {
		t.Fatalf("dot moved from (%.1f,%.1f) to (%.1f,%.1f)", icx, icy, scx, scy)
	}
	if absInt((sx1-sx0)-(sy1-sy0)) > 2 {
		t.Fatalf("stretched dot is not round: %dx%d", sx1-sx0, sy1-sy0)
	}
}

func TestTrayIconDrawsMonochromeDot(t *testing.T) {
	idle := decodePlate(t, trayIcon)
	b := idle.Bounds()
	if b.Dx() != trayCanvasSize || b.Dy() != trayCanvasSize {
		t.Fatalf("tray icon size = %dx%d, want %dx%d", b.Dx(), b.Dy(), trayCanvasSize, trayCanvasSize)
	}
	cx, cy := int(math.Floor(trayDotCenterX)), int(math.Floor(trayDotCenterY))
	r, g, bl, a := idle.At(cx, cy).RGBA()
	if a == 0 || r != g || g != bl {
		t.Fatalf("tray dot center (%d,%d) = rgba(%d,%d,%d,%d), want opaque monochrome", cx, cy, r>>8, g>>8, bl>>8, a>>8)
	}
	// The dot stays stationary when the waveform stretches during a pulse.
	stretched := decodePlate(t, trayFrame(1.18))
	if _, _, _, sa := stretched.At(cx, cy).RGBA(); sa == 0 {
		t.Fatalf("tray dot center (%d,%d) disappeared when waveform stretched", cx, cy)
	}
}

func decodePlate(t *testing.T, pngBytes []byte) image.Image {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("decode dock icon: %v", err)
	}
	return img
}

func coloredBounds(img image.Image, want color.NRGBA) (n, minX, minY, maxX, maxY int) {
	b := img.Bounds()
	minX, minY = b.Max.X, b.Max.Y
	maxX, maxY = -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := colorNRGBA(img.At(x, y))
			if absInt(int(c.R)-int(want.R)) > 24 || absInt(int(c.G)-int(want.G)) > 24 || absInt(int(c.B)-int(want.B)) > 24 {
				continue
			}
			n++
			if x < minX {
				minX = x
			}
			if y < minY {
				minY = y
			}
			if x > maxX {
				maxX = x
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	return n, minX, minY, maxX, maxY
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
