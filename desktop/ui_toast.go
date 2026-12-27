package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

func (v *DesktopView) ShowToast(msg, kind string) {
	v.mu.Lock()
	v.toastMsg = msg
	v.toastKind = kind
	v.toastUntil = time.Now().Add(2500 * time.Millisecond)
	v.mu.Unlock()
}

func (v *DesktopView) ShowSettingsToast(msg, kind string) {
	v.mu.Lock()
	v.settingsToastMsg = msg
	v.settingsToastKind = kind
	v.settingsToastUntil = time.Now().Add(2500 * time.Millisecond)
	sw := v.settingsWin
	v.mu.Unlock()
	if sw != nil {
		sw.Invalidate()
	}
}

func (v *DesktopView) renderToast(c *ui.Context, pal palette, msg, kind string, until time.Time) {
	if msg == "" {
		return
	}
	const life = 2500 * time.Millisecond
	const boxW float32 = 220
	left := until.Sub(c.Now())
	if left < 0 {
		left = 0
	}
	frac := float32(left) / float32(life)
	if frac > 1 {
		frac = 1
	}
	bar := c.TitleBar()
	top := bar.Height
	if top < 48 {
		top = 48
	}
	top += 8
	dot := pal.Success
	if kind == "error" {
		dot = pal.Error
	} else if kind == "info" {
		dot = pal.AccentBlue
	}
	ui.Overlay(c, func() {
		ui.Column(c).Absolute().Right(16).Top(top).Width(boxW).Height(36).
			Radius(12).Clip().Background(pal.BgSecondary).Border(1, pal.Border).Children(func() {
			ui.Row(c).Grow(1).Padding(0, 12).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Box(c).Size(8, 8).Radius(9999).Background(dot).Shrink(0)
				ui.Text(c, msg).FontSize(12).TextColor(pal.PrimaryText).Ellipsis("…")
			})
			ui.Box(c).Height(2).Width(boxW * frac).Background(pal.AccentBlue)
		})
	})
}
