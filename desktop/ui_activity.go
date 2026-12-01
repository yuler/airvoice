package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/yuler/airvoice/cli/config"
)

func connectedDevices(status ConnectionStatus) []ConnectedDevice {
	if len(status.Devices) > 0 {
		return status.Devices
	}
	addr := status.Host
	if status.Mode != config.ModeRelay && status.Host != "" && status.Port > 0 {
		addr = fmt.Sprintf("%s:%d", status.Host, status.Port)
	}
	return []ConnectedDevice{{
		ID:   status.Mode,
		Name: status.DeviceName,
		Mode: status.Mode,
		Addr: addr,
	}}
}

func (v *DesktopView) renderDeviceCard(c *ui.Context, pal palette, str uiStrings, status ConnectionStatus, _ bool) {
	devices := connectedDevices(status)
	ui.Column(c).FillWidth().Gap(8).Shrink(0).Children(func() {
		for _, dev := range devices {
			device := dev.Name
			if device == "" {
				device = str.StatusConnected
			}
			modeLabel := str.ConnModeLAN
			modeColor := pal.Success
			if dev.Mode == config.ModeRelay {
				modeLabel = str.ConnModeRelay
				modeColor = pal.AccentBlue
			}
			ui.Row(c).FillWidth().Padding(12).Radius(12).Shrink(0).
				Background(pal.BgSecondary).Border(1, pal.Border).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Column(c).Gap(2).Grow(1).Shrink(1).Clip().Children(func() {
					ui.Text(c, device).FontSize(14).Bold().TextColor(pal.PrimaryText).Ellipsis("…")
					if dev.Addr != "" {
						ui.Text(c, dev.Addr).FontSize(11).TextColor(pal.MutedText).Ellipsis("…")
					}
				})
				ui.Row(c).AlignItems(ui.Center).Gap(8).Shrink(0).Children(func() {
					ui.Box(c).Padding(2, 6).Radius(6).Border(1, pal.Border).Children(func() {
						ui.Text(c, modeLabel).FontSize(11).TextColor(modeColor)
					})
					ui.Box(c).Size(8, 8).Radius(9999).Background(pal.Success)
				})
			})
		}
	})
}

func formatLogs(logs []logEntry) string {
	if len(logs) == 0 {
		return ""
	}
	var b strings.Builder
	for i, l := range logs {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteByte('[')
		b.WriteString(l.Time)
		b.WriteString("] ")
		b.WriteString(l.Text)
	}
	return b.String()
}

func (v *DesktopView) renderLogs(c *ui.Context, pal palette, str uiStrings, logs []logEntry) {
	logText := formatLogs(logs)
	ui.TextArea(c, &logText).Grow(1).FillWidth().Padding(12).Radius(12).
		Background(pal.BgSecondary).Border(1, pal.Border).
		FontSize(11).TextColor(pal.SecondaryText).
		Placeholder(str.EmptyLog).ReadOnly(true)
}
