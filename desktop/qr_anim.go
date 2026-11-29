package main

import (
	"image"
	"image/color"
	"math/rand"
	"time"

	"github.com/egoist/mygo/ui"
	qr "rsc.io/qr"
)

const qrAnimDuration = 450 * time.Millisecond

// qrGrid is the QR module matrix including the 4-module quiet zone.
type qrGrid struct {
	n     int
	black []bool
}

type qrAnim struct {
	from, to qrGrid
	order    []int
	start    time.Time
	end      time.Time
}

func gridFromCode(code *qr.Code) qrGrid {
	n := code.Size + 8
	black := make([]bool, n*n)
	for y := 0; y < code.Size; y++ {
		for x := 0; x < code.Size; x++ {
			if code.Black(x, y) {
				black[(y+4)*n+(x+4)] = true
			}
		}
	}
	return qrGrid{n: n, black: black}
}

func newQRAnim(from, to qrGrid, now time.Time) *qrAnim {
	n := len(to.black)
	if len(from.black) > n {
		n = len(from.black)
	}
	order := rand.Perm(n)
	return &qrAnim{
		from:  from,
		to:    to,
		order: order,
		start: now,
		end:   now.Add(qrAnimDuration),
	}
}

// imageAt returns the transitional QR. p is 0 at the start and 1 at the end.
// The first half hides the old modules in order; the second half reveals the new ones.
func (a *qrAnim) imageAt(p float64) *image.NRGBA {
	if p < 0 {
		p = 0
	}
	if p > 1 {
		p = 1
	}
	if p < 0.5 {
		k := int(float64(len(a.order)) * (p / 0.5))
		return drawQR(a.from, hideModules(a.from, a.order[:k]))
	}
	k := int(float64(len(a.order)) * ((p - 0.5) / 0.5))
	return drawQR(a.to, showModules(a.to, a.order[:k]))
}

func (a *qrAnim) bitmapAt(now time.Time) *ui.Bitmap {
	p := float64(now.Sub(a.start)) / float64(qrAnimDuration)
	return ui.NewBitmap(a.imageAt(p))
}

func hideModules(g qrGrid, hidden []int) []bool {
	mask := make([]bool, len(g.black))
	for i := range mask {
		mask[i] = true
	}
	for _, i := range hidden {
		if i >= 0 && i < len(mask) {
			mask[i] = false
		}
	}
	return mask
}

func showModules(g qrGrid, shown []int) []bool {
	mask := make([]bool, len(g.black))
	for _, i := range shown {
		if i >= 0 && i < len(mask) {
			mask[i] = true
		}
	}
	return mask
}

func drawQR(g qrGrid, visible []bool) *image.NRGBA {
	const px = 152
	img := image.NewNRGBA(image.Rect(0, 0, px, px))
	for i := range img.Pix {
		if i%4 == 3 {
			img.Pix[i] = 255
		} else {
			img.Pix[i] = 255
		}
	}
	if g.n <= 0 {
		return img
	}
	cell := float64(px) / float64(g.n)
	for i, on := range g.black {
		if !on || i >= len(visible) || !visible[i] {
			continue
		}
		x0 := int(float64(i%g.n) * cell)
		y0 := int(float64(i/g.n) * cell)
		x1 := int(float64(i%g.n+1) * cell)
		y1 := int(float64(i/g.n+1) * cell)
		for y := y0; y < y1 && y < px; y++ {
			for x := x0; x < x1 && x < px; x++ {
				img.SetNRGBA(x, y, color.NRGBA{A: 255})
			}
		}
	}
	return img
}
