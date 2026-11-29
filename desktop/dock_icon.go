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
	// trayIconHeight is the menu-bar bitmap in pixels. macOS draws it at 18
	// points; Windows and Linux scale the same PNG into the tray.
	trayIconHeight = 72
)

var (
	dockIdle   []byte
	dockFrames [][]byte
	trayIcon   []byte
	trayFrames [][]byte
)

func init() {
	src := decodeNRGBA(logoPNG)
	if src == nil {
		return
	}
	scales := []float64{0.72, 0.86, 1, 1.18, 1, 0.86, 0.72, 1}
	maxScale := 1.0
	for _, scale := range scales {
		if scale > maxScale {
			maxScale = scale
		}
	}
	tray := trayCanvasFrom(src, maxScale)
	dockFrames = make([][]byte, len(scales))
	trayFrames = make([][]byte, len(scales))
	for i, scale := range scales {
		dockFrames[i] = dockPlate(src, scale)
		trayFrames[i] = trayFrame(src, scale, tray)
	}
	dockIdle = dockFrames[len(dockFrames)-1]
	trayIcon = trayFrames[len(trayFrames)-1]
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

// trayCanvas is the waveform's own bounds, tall enough for the largest pulse.
// The app-icon plate stays out of the bitmap, so the menu bar does not scale
// the bars down inside a field of empty pixels.
type trayCanvas struct {
	originX, originY int
	srcW, srcH       int
	width, height    int
}

func trayCanvasFrom(src *image.NRGBA, maxScale float64) trayCanvas {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	minX, minY, maxX, maxY := w, h, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if !isBar(src.NRGBAAt(b.Min.X+x, b.Min.Y+y)) {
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
	if maxX < 0 {
		return trayCanvas{srcW: w, srcH: h, width: w, height: h}
	}
	cy := h / 2
	half := cy - minY
	if below := maxY - cy; below > half {
		half = below
	}
	pulseHalf := int(math.Ceil(float64(half) * maxScale))
	if pulseHalf < 1 {
		pulseHalf = 1
	}
	originY := cy - pulseHalf
	if originY < 0 {
		originY = 0
	}
	glyphH := pulseHalf * 2
	if originY+glyphH > h {
		glyphH = h - originY
	}
	return trayCanvas{
		originX: minX,
		originY: originY,
		srcW:    w,
		srcH:    h,
		width:   maxX - minX + 1,
		height:  glyphH,
	}
}

// isBar is a white waveform bar. The blue dot is bright too, and a template
// icon would turn it into a second blob.
func isBar(c color.NRGBA) bool {
	if int(c.R)+int(c.G)+int(c.B) <= 180 {
		return false
	}
	return int(c.R)+20 >= int(c.B) && int(c.G)+20 >= int(c.B)
}

// trayFrame is the waveform in white on a clear background, stretched the same
// way as the Dock frame so the menu bar can play the same pulse.
func trayFrame(src *image.NRGBA, barScale float64, lay trayCanvas) []byte {
	if barScale <= 0 {
		barScale = 1
	}
	full := image.NewNRGBA(image.Rect(0, 0, lay.width, lay.height))
	cy := lay.srcH / 2
	b := src.Bounds()
	for y := 0; y < lay.height; y++ {
		srcY := lay.originY + y
		barY := cy + int(float64(srcY-cy)/barScale)
		if barY < 0 || barY >= lay.srcH {
			continue
		}
		for x := 0; x < lay.width; x++ {
			if isBar(src.NRGBAAt(b.Min.X+lay.originX+x, b.Min.Y+barY)) {
				full.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			}
		}
	}
	return encodePNG(fitTrayHeight(full, trayIconHeight))
}

// fitTrayHeight scales the cropped frame to the tray bitmap and keeps a hard
// edge, so template tinting does not pick up a gray fringe.
func fitTrayHeight(src *image.NRGBA, height int) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dstW := w
	dst := src
	if h != height && h > 0 {
		dstW = int(math.Round(float64(w) * float64(height) / float64(h)))
		if dstW < 1 {
			dstW = 1
		}
		dst = scaleNRGBA(src, dstW, height)
	}
	for y := 0; y < dst.Bounds().Dy(); y++ {
		for x := 0; x < dst.Bounds().Dx(); x++ {
			c := dst.NRGBAAt(x, y)
			if c.A >= 128 {
				dst.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
			} else {
				dst.SetNRGBA(x, y, color.NRGBA{})
			}
		}
	}
	return dst
}

// scaleNRGBA averages source pixels into dstW×dstH. Tray frames only shrink.
func scaleNRGBA(src *image.NRGBA, dstW, dstH int) *image.NRGBA {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	for y := 0; y < dstH; y++ {
		sy0 := y * sh / dstH
		sy1 := (y + 1) * sh / dstH
		if sy1 == sy0 {
			sy1 = sy0 + 1
		}
		for x := 0; x < dstW; x++ {
			sx0 := x * sw / dstW
			sx1 := (x + 1) * sw / dstW
			if sx1 == sx0 {
				sx1 = sx0 + 1
			}
			var r, g, bl, a, n int
			for sy := sy0; sy < sy1 && sy < sh; sy++ {
				for sx := sx0; sx < sx1 && sx < sw; sx++ {
					c := src.NRGBAAt(b.Min.X+sx, b.Min.Y+sy)
					r += int(c.R)
					g += int(c.G)
					bl += int(c.B)
					a += int(c.A)
					n++
				}
			}
			if n == 0 {
				continue
			}
			dst.SetNRGBA(x, y, color.NRGBA{
				R: uint8(r / n), G: uint8(g / n), B: uint8(bl / n), A: uint8(a / n),
			})
		}
	}
	return dst
}

// dockPlate draws the logo inside 82% of the tile so it matches other Dock icons.
// barScale stretches the light waveform vertically around its center.
func dockPlate(src *image.NRGBA, barScale float64) []byte {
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
			ink := src.NRGBAAt(sx, b.Min.Y+barY)
			if isInk(ink) {
				c = ink
			}
			c.A = 255
			dst.SetNRGBA(margin+x, margin+y, c)
		}
	}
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
