package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

type accessibilityState struct {
	supported      bool
	trusted        bool
	open           bool
	pinned         bool
	bundlePath     string
	dragData       transfer.Data
	hasDragData    bool
	dragPreview    image.Image
	checkFn        func() bool
	openSettingsFn func() error
	pollStop       chan struct{}
}

func newAccessibilityState() accessibilityState {
	st := accessibilityState{
		supported:      accessibilitySupported(),
		trusted:        true,
		checkFn:        checkAccessibilityTrusted,
		openSettingsFn: openAccessibilitySettings,
		dragPreview:    buildDragPreviewIcon(),
	}
	if st.supported {
		st.setBundlePath(accessibilityBundlePath())
	}
	return st
}

func (s *accessibilityState) setBundlePath(path string) {
	s.bundlePath = path
	s.hasDragData = false
	if path == "" {
		return
	}
	if _, err := os.Stat(path); err != nil {
		return
	}
	if data, err := transfer.FileData(path); err == nil {
		s.dragData = data
		s.hasDragData = true
	}
}

func buildDragPreviewIcon() image.Image {
	src := decodeNRGBA(logoPNG)
	if src == nil {
		return nil
	}
	pngBytes := dockPlate(src, 1.0, color.NRGBA{})
	if len(pngBytes) == 0 {
		return nil
	}
	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		return nil
	}
	return scaleImageNearest(img, 56, 56)
}

func scaleImageNearest(src image.Image, dstW, dstH int) image.Image {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if sw <= 0 || sh <= 0 || dstW <= 0 || dstH <= 0 {
		return src
	}
	dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	for y := 0; y < dstH; y++ {
		sy := b.Min.Y + y*sh/dstH
		for x := 0; x < dstW; x++ {
			sx := b.Min.X + x*sw/dstW
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return dst
}

// StartAccessibilityCheck checks macOS Accessibility permission on launch and
// opens the drag-to-settings guide if permission is not yet granted.
func (v *DesktopView) StartAccessibilityCheck() {
	v.mu.Lock()
	if !v.access.supported || v.access.checkFn == nil {
		v.mu.Unlock()
		return
	}
	checkFn := v.access.checkFn
	v.mu.Unlock()

	if checkFn() {
		return
	}

	v.mu.Lock()
	v.access.trusted = false
	v.access.open = true
	v.startAccessibilityPollLocked()
	win := v.win
	v.mu.Unlock()
	if win != nil {
		win.Invalidate()
	}
}

// RefreshAccessibility re-checks macOS Accessibility permission and dismisses
// the guide automatically once granted.
func (v *DesktopView) RefreshAccessibility() {
	v.mu.Lock()
	if !v.access.supported || v.access.trusted || v.access.checkFn == nil {
		v.mu.Unlock()
		return
	}
	checkFn := v.access.checkFn
	v.mu.Unlock()

	if !checkFn() {
		return
	}

	v.mu.Lock()
	if v.access.trusted {
		v.mu.Unlock()
		return
	}
	v.access.trusted = true
	v.access.open = false
	wasPinned := v.access.pinned
	v.access.pinned = false
	v.stopAccessibilityPollLocked()
	lang := v.lang
	win := v.win
	v.mu.Unlock()

	if wasPinned && win != nil {
		win.SetAlwaysOnTop(false)
	}
	str := getStrings(displayLang(lang, ""))
	v.ShowToast(str.AccessGrantedToast, "success")
	if win != nil {
		win.Invalidate()
	}
}

// OpenAccessibilityGuide shows the drag-to-settings modal and begins polling.
func (v *DesktopView) OpenAccessibilityGuide() {
	v.mu.Lock()
	if !v.access.supported {
		v.mu.Unlock()
		return
	}
	v.access.open = true
	v.startAccessibilityPollLocked()
	win := v.win
	v.mu.Unlock()
	if win != nil {
		win.Invalidate()
	}
}

// DismissAccessibilityGuide hides the guide modal, keeps the top warning
// banner visible, and restores normal window layering.
func (v *DesktopView) DismissAccessibilityGuide() {
	v.mu.Lock()
	v.access.open = false
	wasPinned := v.access.pinned
	v.access.pinned = false
	v.stopAccessibilityPollLocked()
	win := v.win
	v.mu.Unlock()

	if wasPinned && win != nil {
		win.SetAlwaysOnTop(false)
	}
	if win != nil {
		win.Invalidate()
	}
}

// HandlePastePermissionError re-opens the Accessibility guide when a paste
// fails due to missing macOS Accessibility permission.
func (v *DesktopView) HandlePastePermissionError() {
	v.mu.Lock()
	if !v.access.supported {
		v.mu.Unlock()
		return
	}
	v.access.trusted = false
	v.access.open = true
	v.startAccessibilityPollLocked()
	win := v.win
	v.mu.Unlock()

	if win != nil {
		if !win.IsVisible() {
			win.Show()
		}
		win.Focus()
		win.Invalidate()
	}
}

// StopAccessibilityPoll stops any running permission polling goroutine.
func (v *DesktopView) StopAccessibilityPoll() {
	v.mu.Lock()
	v.stopAccessibilityPollLocked()
	v.mu.Unlock()
}

func (v *DesktopView) openAccessibilitySettingsAndPin() {
	v.mu.Lock()
	openFn := v.access.openSettingsFn
	win := v.win
	needPin := win != nil && !v.access.pinned
	if needPin {
		v.access.pinned = true
	}
	v.startAccessibilityPollLocked()
	v.mu.Unlock()

	if needPin {
		win.SetAlwaysOnTop(true)
	}
	if openFn != nil {
		go func() { _ = openFn() }()
	}
}

func (v *DesktopView) startAccessibilityPollLocked() {
	if v.access.pollStop != nil {
		return
	}
	stop := make(chan struct{})
	v.access.pollStop = stop
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				v.RefreshAccessibility()
			}
		}
	}()
}

func (v *DesktopView) stopAccessibilityPollLocked() {
	if v.access.pollStop != nil {
		close(v.access.pollStop)
		v.access.pollStop = nil
	}
}

func (v *DesktopView) renderAccessibilityBanner(c *ui.Context, pal palette, str uiStrings) {
	bar := ui.Row(c).Margin(8, 16, 0, 16).Padding(7, 12).Radius(10).
		Background(pal.BgSecondary).Border(1, pal.Error).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).
		Cursor(ui.CursorPointer)
	bar.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(8).Grow(1).Shrink(1).Clip().Children(func() {
			ui.Box(c).Size(7, 7).Radius(9999).Background(pal.Error).Shrink(0)
			ui.Text(c, str.AccessBanner).FontSize(11).TextColor(pal.PrimaryText).Ellipsis("…")
		})
		ui.Text(c, "›").FontSize(14).TextColor(pal.SecondaryText).Shrink(0)
	})
	if bar.Clicked() {
		v.OpenAccessibilityGuide()
	}
}

func (v *DesktopView) renderAccessibilityGuide(c *ui.Context, pal palette, str uiStrings, dark bool, now time.Time) {
	v.mu.Lock()
	bundlePath := v.access.bundlePath
	hasDragData := v.access.hasDragData
	dragData := v.access.dragData
	dragPreview := v.access.dragPreview
	v.mu.Unlock()

	appLabel := "Airvoice.app"
	if bundlePath != "" {
		appLabel = filepath.Base(bundlePath)
	}

	backdropColor := ui.RGBA(0, 0, 0, 0.45)
	if dark {
		backdropColor = ui.RGBA(0, 0, 0, 0.72)
	}

	// Smooth 1.4s horizontal glide for the drag direction arrow.
	phase := float64(now.UnixMilli()%1400) / 1400.0
	arrowOffset := float32(math.Sin(phase*2*math.Pi)) * 4
	c.AnimationFrame()

	ui.Overlay(c, func() {
		ui.Box(c).Fill().Background(backdropColor).Center().Padding(16).Children(func() {
			ui.Column(c).Width(288).Padding(16).Radius(16).Gap(12).
				Background(pal.BgPrimary).Border(1, pal.Border).Children(func() {
				// Header
				ui.Column(c).FillWidth().Gap(4).Children(func() {
					ui.Text(c, str.AccessTitle).FontSize(15).Bold().TextColor(pal.PrimaryText)
					ui.Text(c, str.AccessSubtitle).FontSize(11).TextColor(pal.SecondaryText).Wrap()
				})

				// Drag-to-Accessibility visual stage
				ui.Column(c).FillWidth().Padding(12).Radius(12).Gap(10).
					Background(pal.BgSecondary).Border(1, pal.Border).Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).Children(func() {
						// Left: Draggable Airvoice app tile
						tile := ui.Column(c).Width(98).Padding(10, 6).Radius(10).Center().Gap(6).
							Background(pal.BgPrimary).Border(1, pal.AccentBlue).BorderStyle(ui.BorderDashed).
							Cursor(ui.CursorGrab)
						if hasDragData {
							opts := transfer.DragOptions{}
							if dragPreview != nil {
								opts.Preview = dragPreview
								opts.Hotspot = image.Pt(28, 28)
							}
							tile.DragData(dragData, opts)
						}
						if tile.Dragging() {
							tile.Opacity(0.55).Cursor(ui.CursorGrabbing)
						}
						tile.Children(func() {
							if logoBitmap != nil {
								ui.Box(c).Size(36, 36).Radius(9).Clip().Border(1, pal.Border).Children(func() {
									ui.Image(c, logoBitmap).Size(36, 36).Fit(ui.Cover)
								})
							}
							ui.Text(c, appLabel).FontSize(10).Bold().TextColor(pal.PrimaryText).Ellipsis("…")
						})

						// Center: Animated drag arrow
						ui.Box(c).Width(24).Center().Children(func() {
							ui.Text(c, "→").FontSize(16).Bold().TextColor(pal.AccentBlue).
								Transform(ui.Translation(arrowOffset, 0))
						})

						// Right: Mini macOS Accessibility list illustration
						ui.Column(c).Width(98).Padding(8, 8).Radius(10).Gap(6).
							Background(pal.BgPrimary).Border(1, pal.Border).Children(func() {
							ui.Text(c, str.AccessTargetLabel).FontSize(10).Bold().TextColor(pal.SecondaryText).Ellipsis("…")
							ui.Row(c).FillWidth().Padding(4, 6).Radius(6).
								Background(pal.BgSecondary).Border(1, pal.Border).
								AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(4).Children(func() {
								ui.Text(c, "Airvoice").FontSize(9).TextColor(pal.PrimaryText).Ellipsis("…")
								ui.Box(c).Size(16, 9).Radius(9999).Background(pal.AccentBlue).
									Padding(1, 1).AlignItems(ui.Center).Justify(ui.End).Children(func() {
									ui.Box(c).Size(7, 7).Radius(9999).Background(pal.White)
								})
							})
						})
					})

					ui.Text(c, str.AccessDragHint).FontSize(11).TextColor(pal.SecondaryText).Wrap()
				})

				// Subtle post-update tip
				ui.Text(c, str.AccessUpdateHint).FontSize(10).TextColor(pal.MutedText).Wrap()

				// Actions
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					if ui.PrimaryButton(c, str.AccessOpenSettings).FillWidth().Clicked() {
						v.openAccessibilitySettingsAndPin()
					}
					if ui.Button(c, str.AccessLater).FillWidth().Clicked() {
						v.DismissAccessibilityGuide()
					}
				})
			})
		})
	})
}
