package main

import (
	"fmt"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/yuler/airvoice/cli/history"
)

const (
	statsWindowStateKey = "stats"
	statsWindowWidth    = 320
	statsWindowHeight   = 500
	statsWindowMinW     = 320
	statsWindowMinH     = 420
)

func statsWindowOptions(title, bg string, render func(*ui.Context)) mygo.WindowOptions {
	return mygo.WindowOptions{
		Title:                title,
		Width:                statsWindowWidth,
		Height:               statsWindowHeight,
		MinWidth:             statsWindowMinW,
		MinHeight:            statsWindowMinH,
		TitleBarStyle:        mygo.TitleBarHidden,
		TrafficLightPosition: &mygo.Point{X: 12, Y: 14},
		BackgroundColor:      bg,
		StateKey:             statsWindowStateKey,
		Content:              ui.View(render),
	}
}

func (v *DesktopView) handleStatsKeys(c *ui.Context) {
	if (c.Shortcut(ui.Cmd, ui.KeyW) || c.Shortcut(0, ui.KeyEscape)) && !c.ShortcutRepeated() {
		v.CloseStats()
	}
}

// OpenStats opens the standalone Usage Stats window, or focuses and raises it
// if it is already open.
func (v *DesktopView) OpenStats() {
	v.mu.Lock()
	if stw := v.statsWin; stw != nil {
		v.mu.Unlock()
		stw.Show()
		stw.Focus()
		return
	}
	v.statsOpen = true
	v.statsResetConfirm = false
	dark := v.effectiveDark()
	lang := v.lang
	locale := v.uiLocale
	factory := v.newStatsWin
	v.mu.Unlock()

	if factory == nil {
		factory = mygo.NewWindow
	}
	bg := "#ffffff"
	if dark {
		bg = "#000000"
	}
	title := getStrings(displayLang(lang, locale)).StatsTitle
	stw := factory(statsWindowOptions(title, bg, v.RenderStats))
	if stw != nil {
		v.mu.Lock()
		v.statsWin = stw
		v.mu.Unlock()
		stw.OnClose(func(_ *mygo.CloseEvent) {
			v.onStatsWindowClosed(stw)
		})
	}
	v.Invalidate()
}

// CloseStats closes the standalone Stats window if open.
func (v *DesktopView) CloseStats() {
	v.mu.Lock()
	stw := v.statsWin
	if stw == nil {
		v.statsOpen = false
		v.statsResetConfirm = false
		v.statsToastMsg = ""
	}
	v.mu.Unlock()
	if stw != nil {
		stw.Close()
		return
	}
	v.Invalidate()
}

func (v *DesktopView) onStatsWindowClosed(stw *mygo.Window) {
	v.mu.Lock()
	if v.statsWin == stw {
		v.statsWin = nil
		v.statsOpen = false
		v.statsResetConfirm = false
		v.statsToastMsg = ""
	}
	v.mu.Unlock()
	v.Invalidate()
}

func (v *DesktopView) showStatsToast(msg, kind string) {
	v.mu.Lock()
	v.statsToastMsg = msg
	v.statsToastKind = kind
	v.statsToastUntil = time.Now().Add(2 * time.Second)
	v.mu.Unlock()
	v.Invalidate()
}

// RenderStats renders the standalone Usage Stats window.
func (v *DesktopView) RenderStats(c *ui.Context) {
	v.handleStatsKeys(c)
	now := c.Now()
	locale := c.Locale()

	v.mu.Lock()
	v.uiLocale = locale
	dark := v.effectiveDark()
	lang := v.lang
	toastMsg := ""
	toastKind := v.statsToastKind
	toastUntil := v.statsToastUntil
	if v.statsToastMsg != "" && now.Before(v.statsToastUntil) {
		toastMsg = v.statsToastMsg
	}
	v.mu.Unlock()

	if toastMsg != "" {
		c.AnimationFrame()
	}

	pal := lightPalette
	if dark {
		pal = darkPalette
	}
	c.SetTheme(mygoTheme(dark))
	str := getStrings(displayLang(lang, locale))
	stats, _ := v.app.GetUsageStats()

	ui.Column(c).Fill().Background(pal.BgPrimary).Children(func() {
		v.renderStatsHeader(c, pal, str)
		ui.Column(c).Grow(1).FillWidth().Padding(16).Children(func() {
			v.renderStatsBody(c, pal, str, stats)
		})
	})
	v.renderToast(c, pal, toastMsg, toastKind, toastUntil)
}

func (v *DesktopView) renderStatsHeader(c *ui.Context, pal palette, str uiStrings) {
	bar := c.TitleBar()
	height := bar.Height
	if height < 48 {
		height = 48
	}
	ui.Box(c).FillWidth().Height(height).
		BorderWidth(0, 0, 1, 0).BorderColor(pal.Border).DragWindow().Children(func() {
		ui.Row(c).Fill().Center().Children(func() {
			ui.Text(c, str.StatsTitle).FontSize(15).Bold().TextColor(pal.PrimaryText)
		})
	})
}

func (v *DesktopView) renderStatsBody(c *ui.Context, pal palette, str uiStrings, stats history.StatsSummary) {
	ui.Scroll(c).Fill().ScrollbarAxes(true, false).Children(func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			v.renderStatsSummaryCards(c, pal, str, stats)
			v.renderStatsTrendCard(c, pal, str, stats)
			v.renderStatsHourlyCard(c, pal, str, stats)
			v.renderStatsDevicesCard(c, pal, str, stats)
			if stats.TotalCount > 0 {
				v.renderStatsResetCard(c, pal, str)
			}
		})
	})
}

func (v *DesktopView) renderStatsSummaryCards(c *ui.Context, pal palette, str uiStrings, stats history.StatsSummary) {
	ui.Row(c).FillWidth().Gap(8).Children(func() {
		v.renderMetricCard(c, pal, str.StatsTotalCount, formatCompactInt(stats.TotalCount))
		v.renderMetricCard(c, pal, str.StatsTotalChars, formatCompactInt(stats.TotalChars))
		v.renderMetricCard(c, pal, str.StatsStreak, fmt.Sprintf("%d%s", stats.CurrentStreak, str.StatsDaysUnit))
	})
}

func (v *DesktopView) renderMetricCard(c *ui.Context, pal palette, label, value string) {
	ui.Column(c).Grow(1).Basis(0).Padding(10, 8).Radius(12).
		Background(pal.BgSecondary).Border(1, pal.Border).Gap(4).Children(func() {
		ui.Text(c, value).FontSize(17).Bold().TextColor(pal.PrimaryText)
		ui.Text(c, label).FontSize(11).TextColor(pal.SecondaryText).Ellipsis("…")
	})
}

func (v *DesktopView) renderStatsTrendCard(c *ui.Context, pal palette, str uiStrings, stats history.StatsSummary) {
	series := stats.Daily7
	if v.statsRangeIdx == 1 {
		series = stats.Daily30
	}
	var maxVal int64
	for _, d := range series {
		if d.Count > maxVal {
			maxVal = d.Count
		}
	}

	ui.Column(c).FillWidth().Padding(12).Radius(12).
		Background(pal.BgSecondary).Border(1, pal.Border).Gap(10).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Text(c, str.StatsTrend).FontSize(12).Bold().TextColor(pal.PrimaryText)
			ui.Segmented(c, &v.statsRangeIdx, str.StatsRange7D, str.StatsRange30D)
		})

		const maxBarH float32 = 76
		gap := float32(6)
		if len(series) > 10 {
			gap = 2
		}
		ui.Row(c).FillWidth().Height(maxBarH + 4).AlignItems(ui.End).Gap(gap).Children(func() {
			for _, d := range series {
				barH := float32(3)
				barCol := pal.Border
				if d.Count > 0 && maxVal > 0 {
					barH = float32(d.Count) / float32(maxVal) * maxBarH
					if barH < 6 {
						barH = 6
					}
					barCol = pal.AccentBlue
				}
				ui.Box(c).Grow(1).Basis(0).Height(barH).Radius(3).Background(barCol)
			}
		})

		if len(series) > 0 {
			first := shortDateLabel(series[0].Date)
			last := shortDateLabel(series[len(series)-1].Date)
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
				ui.Text(c, first).FontSize(10).TextColor(pal.MutedText)
				ui.Text(c, last).FontSize(10).TextColor(pal.MutedText)
			})
		}
	})
}

func (v *DesktopView) renderStatsHourlyCard(c *ui.Context, pal palette, str uiStrings, stats history.StatsSummary) {
	var maxH int64
	for _, cnt := range stats.Hourly {
		if cnt > maxH {
			maxH = cnt
		}
	}

	ui.Column(c).FillWidth().Padding(12).Radius(12).
		Background(pal.BgSecondary).Border(1, pal.Border).Gap(8).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Text(c, str.StatsActiveHours).FontSize(12).Bold().TextColor(pal.PrimaryText)
			if stats.PeakHour >= 0 {
				ui.Text(c, fmt.Sprintf(str.StatsPeakHourFmt, stats.PeakHour)).FontSize(11).TextColor(pal.AccentBlue)
			}
		})

		const maxBarH float32 = 42
		ui.Row(c).FillWidth().Height(maxBarH + 2).AlignItems(ui.End).Gap(2).Children(func() {
			for h, cnt := range stats.Hourly {
				barH := float32(2)
				col := pal.Border
				if cnt > 0 && maxH > 0 {
					barH = float32(cnt) / float32(maxH) * maxBarH
					if barH < 4 {
						barH = 4
					}
					if h == stats.PeakHour {
						col = pal.AccentBlue
					} else {
						col = pal.SecondaryText
					}
				}
				ui.Box(c).Grow(1).Basis(0).Height(barH).Radius(2).Background(col)
			}
		})

		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
			ui.Text(c, "00").FontSize(10).TextColor(pal.MutedText)
			ui.Text(c, "06").FontSize(10).TextColor(pal.MutedText)
			ui.Text(c, "12").FontSize(10).TextColor(pal.MutedText)
			ui.Text(c, "18").FontSize(10).TextColor(pal.MutedText)
			ui.Text(c, "23").FontSize(10).TextColor(pal.MutedText)
		})
	})
}

func (v *DesktopView) renderStatsDevicesCard(c *ui.Context, pal palette, str uiStrings, stats history.StatsSummary) {
	ui.Column(c).FillWidth().Padding(12).Radius(12).
		Background(pal.BgSecondary).Border(1, pal.Border).Gap(8).Children(func() {
		ui.Text(c, str.StatsDevices).FontSize(12).Bold().TextColor(pal.PrimaryText)
		if len(stats.Devices) == 0 {
			ui.Text(c, str.StatsEmpty).FontSize(11).TextColor(pal.MutedText)
			return
		}
		maxDev := stats.Devices[0].Count
		for _, dev := range stats.Devices {
			pct := 0
			if stats.TotalCount > 0 {
				pct = int(dev.Count * 100 / stats.TotalCount)
			}
			fillGrow := float32(dev.Count)
			restGrow := float32(maxDev - dev.Count)
			if fillGrow < 1 {
				fillGrow = 1
			}
			ui.Column(c).FillWidth().Gap(4).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
					ui.Text(c, dev.Device).FontSize(12).TextColor(pal.PrimaryText).Ellipsis("…").Grow(1)
					ui.Text(c, fmt.Sprintf("%d (%d%%)", dev.Count, pct)).FontSize(11).TextColor(pal.SecondaryText).Shrink(0)
				})
				ui.Row(c).FillWidth().Height(5).Radius(3).Clip().Background(pal.Border).Children(func() {
					ui.Box(c).Grow(fillGrow).Basis(0).Height(5).Background(pal.AccentBlue)
					if restGrow > 0 {
						ui.Box(c).Grow(restGrow).Basis(0).Height(5)
					}
				})
			})
		}
	})
}

func (v *DesktopView) renderStatsResetCard(c *ui.Context, pal palette, str uiStrings) {
	v.mu.Lock()
	confirming := v.statsResetConfirm
	v.mu.Unlock()

	if !confirming {
		ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
			if v.button(c, pal, str.StatsResetBtn, "danger") {
				v.mu.Lock()
				v.statsResetConfirm = true
				v.mu.Unlock()
			}
		})
		return
	}

	ui.Column(c).FillWidth().Padding(10, 12).Radius(12).
		Background(pal.BgSecondary).Border(1, pal.Error).Gap(8).Children(func() {
		ui.Text(c, str.StatsResetConfirm).FontSize(11).TextColor(pal.Error).Wrap()
		ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
			if v.button(c, pal, str.StorageCancel, "normal") {
				v.mu.Lock()
				v.statsResetConfirm = false
				v.mu.Unlock()
			}
			if v.button(c, pal, str.StatsResetConfirmBtn, "danger") {
				v.mu.Lock()
				v.statsResetConfirm = false
				v.mu.Unlock()
				if err := v.app.ResetUsageStats(); err != nil {
					v.showStatsToast(err.Error(), "error")
				} else {
					v.showStatsToast(str.StatsResetDone, "success")
				}
			}
		})
	})
}

func shortDateLabel(date string) string {
	if len(date) >= 10 {
		return date[5:10]
	}
	return date
}

func formatCompactInt(n int64) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	case n >= 10_000:
		return fmt.Sprintf("%.1fK", float64(n)/1_000)
	default:
		return strconv.FormatInt(n, 10)
	}
}
