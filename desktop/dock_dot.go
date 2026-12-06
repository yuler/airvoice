package main

import (
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/yuler/airvoice/cli/config"
)

// statusDotGeom is the blue circle baked into logo.png, in source pixels.
type statusDotGeom struct {
	cx, cy, r float64
	ok        bool
}

var (
	statusDot statusDotGeom
	dockMu    sync.Mutex
	dockColor color.NRGBA
	dockBuilt bool
)

func measureStatusDot(src *image.NRGBA) {
	b := src.Bounds()
	minX, minY := b.Max.X, b.Max.Y
	maxX, maxY := -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := src.NRGBAAt(x, y)
			if int(c.B) <= int(c.R)+40 || c.B <= 80 {
				continue
			}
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
	if maxX < minX || maxY < minY {
		return
	}
	statusDot = statusDotGeom{
		cx: (float64(minX) + float64(maxX) + 1) / 2,
		cy: (float64(minY) + float64(maxY) + 1) / 2,
		r:  float64(maxX-minX+1) / 2,
		ok: true,
	}
}

func statusDotContains(x, y int) bool {
	if !statusDot.ok {
		return false
	}
	dx := float64(x) + 0.5 - statusDot.cx
	dy := float64(y) + 0.5 - statusDot.cy
	limit := statusDot.r + 1.5
	return dx*dx+dy*dy <= limit*limit
}

func isWaveformPixel(c color.NRGBA, x, y int) bool {
	if statusDotContains(x, y) {
		return false
	}
	return isInk(c)
}

// dockDotNRGBA matches the color of the window status strip.
func dockDotNRGBA(status ConnectionStatus, settingsMode string, dark bool) color.NRGBA {
	pal := lightPalette
	if dark {
		pal = darkPalette
	}
	c := pal.Warning
	isRelay := config.NormalizeConnectionMode(settingsMode) == config.ModeRelay || status.Mode == config.ModeRelay
	switch status.State {
	case "connected":
		c = pal.Success
	case "error":
		c = pal.Error
	case "disconnected":
		if !isRelay {
			c = pal.Neutral
		}
	}
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: 255}
}

// dockListeningNRGBA returns the accent color used while remote voice input is active.
func dockListeningNRGBA(dark bool) color.NRGBA {
	pal := lightPalette
	if dark {
		pal = darkPalette
	}
	c := pal.AccentBlue
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: 255}
}

func installDockIcons(dot color.NRGBA) (frames [][]byte, idle []byte) {
	dockMu.Lock()
	defer dockMu.Unlock()
	if dockBuilt && dockColor == dot && len(dockFrames) > 0 {
		return dockFrames, dockIdle
	}
	if logoSrc == nil {
		return nil, nil
	}
	scales := []float64{0.72, 0.86, 1, 1.18, 1, 0.86, 0.72, 1}
	frames = make([][]byte, len(scales))
	for i, scale := range scales {
		frames[i] = dockPlate(logoSrc, scale, dot)
	}
	dockFrames = frames
	dockIdle = frames[len(frames)-1]
	dockColor = dot
	dockBuilt = true
	return dockFrames, dockIdle
}

func currentDockIcons() (frames [][]byte, idle []byte) {
	dockMu.Lock()
	defer dockMu.Unlock()
	return dockFrames, dockIdle
}

func stampStatusDot(dst *image.NRGBA, srcW, srcH int, dot color.NRGBA) {
	if !statusDot.ok || srcW < 1 || srcH < 1 {
		return
	}
	margin := int(float64(srcW) * (1 - dockInset) / 2)
	cw := srcW - 2*margin
	ch := srcH - 2*margin
	if cw < 1 || ch < 1 {
		return
	}
	sx := float64(cw) / float64(srcW)
	sy := float64(ch) / float64(srcH)
	cx := float64(margin) + statusDot.cx*sx
	cy := float64(margin) + statusDot.cy*sy
	rx := statusDot.r * sx
	ry := statusDot.r * sy
	x0 := int(math.Floor(cx - rx - 1))
	y0 := int(math.Floor(cy - ry - 1))
	x1 := int(math.Ceil(cx + rx + 1))
	y1 := int(math.Ceil(cy + ry + 1))
	b := dst.Bounds()
	for y := y0; y <= y1; y++ {
		if y < b.Min.Y || y >= b.Max.Y {
			continue
		}
		for x := x0; x <= x1; x++ {
			if x < b.Min.X || x >= b.Max.X {
				continue
			}
			base := dst.NRGBAAt(x, y)
			if base.A == 0 {
				continue
			}
			dx := (float64(x) + 0.5 - cx) / rx
			dy := (float64(y) + 0.5 - cy) / ry
			cov := 1 - math.Hypot(dx, dy)
			// One pixel of coverage, in units of the circle radius.
			cov = cov*math.Min(rx, ry) + 0.5
			if cov <= 0 {
				continue
			}
			if cov > 1 {
				cov = 1
			}
			dst.SetNRGBA(x, y, blendOver(base, dot, cov))
		}
	}
}

func blendOver(dst, src color.NRGBA, cov float64) color.NRGBA {
	if cov >= 1 {
		return src
	}
	d := 1 - cov
	return color.NRGBA{
		R: uint8(float64(src.R)*cov + float64(dst.R)*d + 0.5),
		G: uint8(float64(src.G)*cov + float64(dst.G)*d + 0.5),
		B: uint8(float64(src.B)*cov + float64(dst.B)*d + 0.5),
		A: 255,
	}
}

func nrgbaOf(c ui.Color) color.NRGBA {
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: 255}
}
