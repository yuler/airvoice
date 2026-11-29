package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg"
	"image/png"
	"strconv"
	"time"

	"github.com/egoist/mygo"
)

var (
	trayAlert []byte
	dockAlert []byte
)

func init() {
	trayAlert, _ = iconWithDot(trayIcon, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	dockAlert, _ = iconWithDot(logoPNG, color.NRGBA{R: 0, G: 110, B: 254, A: 255})
}

// iconWithDot returns a PNG of src with a filled circle in the top-right corner.
func iconWithDot(src []byte, dot color.NRGBA) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(src))
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	dst := image.NewNRGBA(b)
	draw.Draw(dst, b, img, b.Min, draw.Src)
	d := b.Dx() / 5
	if d < 8 {
		d = 8
	}
	margin := b.Dx() / 14
	cx := b.Max.X - margin - d/2
	cy := b.Min.Y + margin + d/2
	r := d / 2
	r2 := r * r
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy <= r2 {
				dst.SetNRGBA(x, y, dot)
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// NoteIncoming plays a short dock and tray icon pulse when a message arrives.
// A focused window only blinks the tray icon. Otherwise the Dock bounces,
// shows an unread count, and both icons flash until the window is shown.
func (t *TrayManager) NoteIncoming() {
	quiet := t.windowInFront()
	t.mu.Lock()
	t.pulseGen++
	gen := t.pulseGen
	if !quiet {
		if t.unread < 99 {
			t.unread++
		}
	}
	unread := t.unread
	t.mu.Unlock()

	if !quiet {
		mygo.App.Dock.Bounce(false)
		mygo.App.Dock.SetBadge(strconv.Itoa(unread))
	}
	go t.animateIcons(gen, quiet)
}

// ClearAttention restores the idle dock and tray icons.
func (t *TrayManager) ClearAttention() {
	t.mu.Lock()
	t.pulseGen++
	t.unread = 0
	tr := t.tray
	t.mu.Unlock()
	mygo.App.Dock.SetBadge("")
	_ = mygo.App.Dock.SetIcon(nil)
	if tr != nil {
		_ = tr.SetIcon(trayIcon, true)
	}
}

func (t *TrayManager) windowInFront() bool {
	t.mu.Lock()
	win := t.win
	t.mu.Unlock()
	if win == nil {
		return false
	}
	return win.IsVisible() && win.IsFocused() && mygo.App.IsActive()
}

func (t *TrayManager) animateIcons(gen int, quiet bool) {
	steps := 4
	for i := 0; i < steps; i++ {
		if !t.pulseLive(gen) {
			return
		}
		on := i%2 == 0
		t.mu.Lock()
		tr := t.tray
		t.mu.Unlock()
		if tr != nil && len(trayAlert) > 0 {
			frame := trayIcon
			if on {
				frame = trayAlert
			}
			_ = tr.SetIcon(frame, true)
		}
		if !quiet && len(dockAlert) > 0 {
			if on {
				_ = mygo.App.Dock.SetIcon(dockAlert)
			} else {
				_ = mygo.App.Dock.SetIcon(nil)
			}
		}
		if i != steps-1 {
			time.Sleep(160 * time.Millisecond)
		}
	}
	if !t.pulseLive(gen) {
		return
	}
	t.mu.Lock()
	tr := t.tray
	t.mu.Unlock()
	if quiet {
		if tr != nil {
			_ = tr.SetIcon(trayIcon, true)
		}
		return
	}
	if tr != nil && len(trayAlert) > 0 {
		_ = tr.SetIcon(trayAlert, true)
	}
	if len(dockAlert) > 0 {
		_ = mygo.App.Dock.SetIcon(dockAlert)
	}
}

func (t *TrayManager) pulseLive(gen int) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.pulseGen == gen
}
