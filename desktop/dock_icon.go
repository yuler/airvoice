package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
)

const (
	dockCornerRatio = 0.22
	dockInset       = 0.82
)

var (
	logoSrc    *image.NRGBA
	dockIdle   []byte
	dockFrames [][]byte
	trayIcon   []byte
	trayFrames [][]byte
)

func init() {
	logoSrc = decodeNRGBA(logoPNG)
	if logoSrc == nil {
		return
	}
	measureStatusDot(logoSrc)
	scales := []float64{0.72, 0.86, 1, 1.18, 1, 0.86, 0.72, 1}
	trayFrames = make([][]byte, len(scales))
	for i, scale := range scales {
		trayFrames[i] = trayFrame(logoSrc, scale)
	}
	trayIcon = trayFrames[len(trayFrames)-1]
	// LAN with the server stopped is gray, which is also the app's initial state.
	installDockIcons(dockDotNRGBA(ConnectionStatus{State: "disconnected", Mode: "lan"}, "lan", false))
}

func decodeNRGBA(src []byte) *image.NRGBA {
	img, err := png.Decode(bytes.NewReader(src))
	if err != nil {
		return nil
	}
	b := img.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			dst.SetNRGBA(x, y, colorNRGBA(img.At(x+b.Min.X, y+b.Min.Y)))
		}
	}
	return dst
}

func isInk(c color.NRGBA) bool {
	return int(c.R)+int(c.G)+int(c.B) > 180
}

// trayFrame is the waveform in white on a clear background, stretched the same
// way as the Dock frame so the menu bar can play the same pulse.
func trayFrame(src *image.NRGBA, barScale float64) []byte {
	if barScale <= 0 {
		barScale = 1
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		barY := h/2 + int(float64(y-h/2)/barScale)
		if barY < 0 || barY >= h {
			continue
		}
		for x := 0; x < w; x++ {
			c := src.NRGBAAt(x, barY)
			if isWaveformPixel(c, x, barY) {
				dst.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			}
		}
	}
	return encodePNG(dst)
}

// dockPlate draws the logo inside 82% of the tile so it matches other Dock icons.
// barScale stretches the light waveform vertically around its center. The status
// dot is painted afterward so it stays a circle at its original position.
func dockPlate(src *image.NRGBA, barScale float64, dot color.NRGBA) []byte {
	if barScale <= 0 {
		barScale = 1
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	margin := int(float64(w) * (1 - dockInset) / 2)
	cw, ch := w-2*margin, h-2*margin
	if cw < 1 || ch < 1 {
		return nil
	}
	radius := float64(cw) * dockCornerRatio
	for y := 0; y < ch; y++ {
		for x := 0; x < cw; x++ {
			if roundCoverage(x, y, cw, ch, radius) < 0.5 {
				continue
			}
			sx := b.Min.X + x*w/cw
			baseY := y * h / ch
			sy := b.Min.Y + baseY
			barY := h/2 + int(float64(baseY-h/2)/barScale)
			if barY < 0 {
				barY = 0
			}
			if barY >= h {
				barY = h - 1
			}
			c := src.NRGBAAt(sx, sy)
			if statusDotContains(sx, sy) {
				c = color.NRGBA{A: 255}
			} else if ink := src.NRGBAAt(sx, b.Min.Y+barY); isWaveformPixel(ink, sx, b.Min.Y+barY) {
				c = ink
			}
			c.A = 255
			dst.SetNRGBA(margin+x, margin+y, c)
		}
	}
	stampStatusDot(dst, w, h, dot)
	return encodePNG(dst)
}

func roundCoverage(x, y, w, h int, r float64) float64 {
	px := float64(x) + 0.5
	py := float64(y) + 0.5
	dx, dy := 0.0, 0.0
	if px < r {
		dx = r - px
	} else if px > float64(w)-r {
		dx = px - (float64(w) - r)
	}
	if py < r {
		dy = r - py
	} else if py > float64(h)-r {
		dy = py - (float64(h) - r)
	}
	dist := math.Hypot(dx, dy)
	d := r - dist
	switch {
	case d >= 0.5:
		return 1
	case d <= -0.5:
		return 0
	default:
		return d + 0.5
	}
}

func colorNRGBA(c color.Color) color.NRGBA {
	r, g, b, a := c.RGBA()
	return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
}

func encodePNG(img image.Image) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}
