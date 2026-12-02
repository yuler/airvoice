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

	// Tray icon is rendered at 72x72 (4x of macOS 18pt menu bar height) using
	// anti-aliased capsule geometry so the 5 waveform bars and top-right logo
	// dot stay bold and crisp as a monochrome macOS template image.
	trayCanvasSize = 72
	trayBarWidth   = 8.8
	trayBarGap     = 6.0
	trayMaxHeight  = 0.80
	trayDotCenterX = 64.0
	trayDotCenterY = 10.5
	trayDotRadius  = 5.5
)

// Relative bar heights matching the Airvoice waveform logo proportions.
var trayBarRatios = [5]float64{0.34, 0.66, 1.00, 0.58, 0.34}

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
		trayFrames[i] = trayFrame(scale)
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

// trayFrame draws the 5 waveform bars and the stationary top-right logo dot as
// anti-aliased monochrome shapes filling the menu bar canvas, with bars scaled
// vertically by barScale for the incoming-message pulse animation.
func trayFrame(barScale float64) []byte {
	if barScale <= 0 {
		barScale = 1
	}
	const size = trayCanvasSize
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))

	n := len(trayBarRatios)
	totalW := float64(n)*trayBarWidth + float64(n-1)*trayBarGap
	startX := (float64(size)-totalW)/2 + trayBarWidth/2
	radius := trayBarWidth / 2
	centerY := float64(size) / 2
	maxHalfH := float64(size)/2 - 1.5

	for y := 0; y < size; y++ {
		py := float64(y) + 0.5
		for x := 0; x < size; x++ {
			px := float64(x) + 0.5
			cov := capsuleCoverage(px, py, trayDotCenterX, trayDotCenterY, trayDotCenterY, trayDotRadius)
			for i, ratio := range trayBarRatios {
				cx := startX + float64(i)*(trayBarWidth+trayBarGap)
				barH := float64(size) * trayMaxHeight * ratio * barScale
				halfH := barH / 2
				if halfH < radius {
					halfH = radius
				}
				if halfH > maxHalfH {
					halfH = maxHalfH
				}
				c := capsuleCoverage(px, py, cx, centerY-halfH+radius, centerY+halfH-radius, radius)
				if c > cov {
					cov = c
				}
			}
			if cov > 0 {
				a := uint8(math.Round(cov * 255))
				if a > 0 {
					dst.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: a})
				}
			}
		}
	}
	return encodePNG(dst)
}

func capsuleCoverage(px, py, cx, y0, y1, r float64) float64 {
	cy := py
	if cy < y0 {
		cy = y0
	} else if cy > y1 {
		cy = y1
	}
	d := r - math.Hypot(px-cx, py-cy)
	switch {
	case d >= 0.5:
		return 1
	case d <= -0.5:
		return 0
	default:
		return d + 0.5
	}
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
