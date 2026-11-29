package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"
	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/pairing"
)

type logEntry struct {
	Time string
	Text string
}

// DesktopView renders the 320x500 Native UI matching prototypes/desktop.html and DESIGN.md.
type DesktopView struct {
	app     *App
	win     *mygo.Window
	version string

	mu            sync.Mutex
	dark          bool
	lang          string
	langIdx       int
	themeIdx      int
	showSettings  bool
	hostIP        string
	qrBitmap      *ui.Bitmap
	pairingLink   string
	pairingMeta   string
	qrErr         string
	logs          []logEntry
	toastMsg      string
	toastKind     string
	toastUntil    time.Time
	formModeIdx   int
	formPort      string
	formRelayURL  string
	formRelayAuth string
	formAutoStart bool
	formErr       string
}

func NewDesktopView(app *App, version string) *DesktopView {
	s := app.GetSettings()
	v := &DesktopView{
		app:      app,
		version:  version,
		dark:     true,
		themeIdx: 1,
		lang:     s.Language,
		langIdx:  langIndex(s.Language),
	}
	v.syncFormFromSettings(s)
	v.ReloadPairing()
	return v
}

func (v *DesktopView) AttachWindow(win *mygo.Window) {
	v.mu.Lock()
	v.win = win
	v.mu.Unlock()
}

func (v *DesktopView) syncFormFromSettings(s Settings) {
	if config.NormalizeConnectionMode(s.ConnectionMode) == config.ModeRelay {
		v.formModeIdx = 1
	} else {
		v.formModeIdx = 0
	}
	v.formPort = strconv.Itoa(s.Port)
	v.formRelayURL = s.RelayURL
	v.formRelayAuth = s.RelayAuthKey
	v.formAutoStart = s.AutoStart
	v.formErr = ""
	v.langIdx = langIndex(v.lang)
	if v.dark {
		v.themeIdx = 1
	} else {
		v.themeIdx = 0
	}
}

func (v *DesktopView) ReloadPairing() {
	bmp, bmpErr := v.app.GetQRBitmap()
	link, linkErr := v.app.GetPairingLink()
	s := v.app.GetSettings()

	meta := ""
	if config.NormalizeConnectionMode(s.ConnectionMode) == config.ModeRelay {
		raw := strings.TrimSpace(s.RelayURL)
		if raw == "" {
			raw = config.DefaultRelayURL
		}
		if u, err := url.Parse(raw); err == nil && u.Host != "" {
			meta = u.Host
		} else {
			meta = raw
		}
	} else {
		var p struct {
			WS    string `json:"ws"`
			Token string `json:"token"`
		}
		if err := json.Unmarshal([]byte(link), &p); err == nil {
			meta = p.Token
		}
	}
	hostIP := ""
	if config.NormalizeConnectionMode(s.ConnectionMode) != config.ModeRelay {
		if ip, err := pairing.LocalIPv4(); err == nil {
			hostIP = ip
		}
	}

	v.mu.Lock()
	defer v.mu.Unlock()
	v.hostIP = hostIP
	if bmpErr != nil {
		v.qrErr = bmpErr.Error()
		v.qrBitmap = nil
	} else {
		v.qrErr = ""
		v.qrBitmap = bmp
	}
	if linkErr == nil {
		v.pairingLink = link
	}
	v.pairingMeta = meta
}

func (v *DesktopView) AddLog(msg string) {
	v.mu.Lock()
	v.logs = append(v.logs, logEntry{
		Time: time.Now().Format("15:04:05"),
		Text: strings.TrimSpace(msg),
	})
	if len(v.logs) > 80 {
		v.logs = v.logs[len(v.logs)-80:]
	}
	v.mu.Unlock()
}

func (v *DesktopView) ShowToast(msg, kind string) {
	v.mu.Lock()
	v.toastMsg = msg
	v.toastKind = kind
	v.toastUntil = time.Now().Add(2500 * time.Millisecond)
	v.mu.Unlock()
}

func (v *DesktopView) Render(c *ui.Context) {
	status := v.app.GetConnectionStatus()
	settings := v.app.GetSettings()

	v.mu.Lock()
	dark := v.dark
	lang := v.lang
	hostIP := v.hostIP
	showSettings := v.showSettings
	qrBmp := v.qrBitmap
	qrErr := v.qrErr
	pairingLink := v.pairingLink
	pairingMeta := v.pairingMeta
	logs := append([]logEntry(nil), v.logs...)
	toastMsg := ""
	toastKind := v.toastKind
	if v.toastMsg != "" && time.Now().Before(v.toastUntil) {
		toastMsg = v.toastMsg
	}
	v.mu.Unlock()

	pal := lightPalette
	if dark {
		pal = darkPalette
	}
	str := getStrings(lang)
	isRelay := config.NormalizeConnectionMode(settings.ConnectionMode) == config.ModeRelay || status.Mode == config.ModeRelay
	isConnected := status.State == "connected"

	ui.Column(c).Fill().Background(pal.BgPrimary).Children(func() {
		// Header (draggable frameless title bar)
		v.renderHeader(c, pal, showSettings)

		// Always-visible Status Strip (per DESIGN.md)
		v.renderStatusStrip(c, pal, str, status, settings, isRelay, hostIP)

		// Inline toast bar when active
		if toastMsg != "" {
			dotColor := pal.Success
			if toastKind == "error" {
				dotColor = pal.Error
			} else if toastKind == "info" {
				dotColor = pal.AccentBlue
			}
			ui.Row(c).Margin(8, 16, 0, 16).Padding(8, 12).Radius(12).
				Background(pal.BgSecondary).Border(1, pal.Border).
				AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Box(c).Size(8, 8).Radius(9999).Background(dotColor)
				ui.Text(c, toastMsg).FontSize(12).TextColor(pal.PrimaryText).Ellipsis("…")
			})
		}

		// Main View
		ui.Column(c).Grow(1).FillWidth().Padding(16).Gap(14).Children(func() {
			switch {
			case showSettings:
				v.renderSettings(c, pal, str)
			case isConnected:
				v.renderConnected(c, pal, str, status, isRelay, logs)
			default:
				v.renderPairing(c, pal, str, isRelay, qrBmp, qrErr, pairingLink, pairingMeta)
			}
		})

		// Footer
		v.renderFooter(c, pal, str, showSettings, isConnected)
	})
}

func (v *DesktopView) renderHeader(c *ui.Context, pal palette, showSettings bool) {
	bar := c.TitleBar()
	left := bar.Left
	if left < 8 {
		left = 12
	} else {
		left += 8
	}
	right := bar.Right
	if right < 8 {
		right = 12
	} else {
		right += 8
	}
	height := bar.Height
	if height < 48 {
		height = 48
	}
	ui.Row(c).FillWidth().Height(height).Padding(0, right, 0, left).
		BorderWidth(0, 0, 1, 0).BorderColor(pal.Border).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).DragWindow().Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			if logoBitmap != nil {
				ui.Box(c).Size(28, 28).Radius(7).Clip().Border(1, pal.Border).Children(func() {
					ui.Image(c, logoBitmap).Size(28, 28).Fit(ui.Cover)
				})
			}
			ui.Text(c, "Airvoice").FontSize(15).Bold().TextColor(pal.PrimaryText)
		})
		if v.iconButton(c, pal, "⚙", showSettings) {
			v.mu.Lock()
			v.showSettings = !v.showSettings
			if v.showSettings {
				v.syncFormFromSettings(v.app.GetSettings())
			}
			v.mu.Unlock()
		}
	})
}

func (v *DesktopView) iconButton(c *ui.Context, pal palette, label string, active bool) bool {
	bg := ui.Transparent
	fg := pal.SecondaryText
	if active {
		bg = pal.BgSecondary
		fg = pal.AccentBlue
	}
	btn := ui.ButtonBase(c).Size(36, 36).Radius(9999).Background(bg).Center().Cursor(ui.CursorPointer)
	if active {
		btn.Border(1, pal.Border)
	}
	btn.Children(func() {
		ui.Text(c, label).FontSize(18).TextColor(fg)
	})
	return btn.Clicked()
}

func (v *DesktopView) renderStatusStrip(c *ui.Context, pal palette, str uiStrings, status ConnectionStatus, settings Settings, isRelay bool, hostIP string) {
	dotColor := pal.Warning
	label := str.StatusWaiting
	switch status.State {
	case "connected":
		dotColor = pal.Success
		if status.DeviceName != "" {
			label = fmt.Sprintf("%s · %s", str.StatusConnected, status.DeviceName)
		} else {
			label = str.StatusConnected
		}
	case "connecting":
		dotColor = pal.Warning
		label = str.StatusConnecting
	case "error":
		dotColor = pal.Error
		if status.Error != "" {
			label = status.Error
		} else {
			label = str.StatusRelayError
		}
	case "disconnected":
		if isRelay {
			dotColor = pal.Warning
			label = str.StatusReconnecting
		} else {
			dotColor = pal.Neutral
			label = str.StatusDisconnected
		}
	}

	modeText := fmt.Sprintf("LAN :%d", settings.Port)
	modeColor := pal.SecondaryText
	if isRelay {
		modeText = "Relay · E2E"
		modeColor = pal.AccentBlue
	}

	ui.Row(c).Margin(12, 16, 0, 16).Padding(8, 12).Radius(12).
		Background(pal.BgSecondary).Border(1, pal.Border).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(8).Grow(1).Shrink(1).Clip().Children(func() {
			ui.Box(c).Size(8, 8).Radius(9999).Background(dotColor).Shrink(0)
			ui.Text(c, label).FontSize(12).TextColor(pal.PrimaryText).Ellipsis("…")
		})
		ui.Row(c).AlignItems(ui.Center).Gap(6).Shrink(0).Children(func() {
			if !isRelay && hostIP != "" {
				ui.Box(c).Padding(2, 6).Radius(6).Border(1, pal.Border).Children(func() {
					ui.Text(c, "HOST:"+hostIP).FontSize(11).TextColor(pal.SecondaryText)
				})
			}
			ui.Box(c).Padding(2, 6).Radius(6).Border(1, pal.Border).Children(func() {
				ui.Text(c, modeText).FontSize(11).TextColor(modeColor)
			})
		})
	})
}

func (v *DesktopView) renderPairing(c *ui.Context, pal palette, str uiStrings, isRelay bool, qrBmp *ui.Bitmap, qrErr, pairingLink, pairingMeta string) {
	ui.Column(c).Fill().Center().Gap(12).Children(func() {
		ui.Column(c).Center().Gap(4).Children(func() {
			ui.Text(c, str.PairTitle).FontSize(20).Bold().TextColor(pal.PrimaryText)
			ui.Text(c, str.PairSubtitle).FontSize(12).TextColor(pal.SecondaryText)
		})

		ui.Box(c).Size(176, 176).Padding(12).Radius(12).
			Background(pal.White).Border(1, pal.Border).Center().Children(func() {
			switch {
			case qrErr != "":
				ui.Text(c, str.QRError).FontSize(12).TextColor(pal.Error)
			case qrBmp != nil:
				ui.Image(c, qrBmp).Size(152, 152).Fit(ui.Contain)
			default:
				ui.Text(c, "…").FontSize(12).TextColor(pal.SecondaryText)
			}
		})

		if pairingMeta != "" {
			ui.Text(c, pairingMeta).FontSize(11).TextColor(pal.SecondaryText).Ellipsis("…").MaxWidth(280)
		}

		ui.Row(c).Center().Gap(8).Children(func() {
			if isRelay && pairingLink != "" {
				if v.pillButton(c, pal, str.CopyLink, false, false) {
					mygo.Clipboard.WriteText(pairingLink)
					v.ShowToast(str.LinkCopied, "success")
				}
			}
			if v.pillButton(c, pal, "↻ "+str.Refresh, false, false) {
				go func() {
					if err := v.app.RefreshPairing(); err != nil {
						v.ShowToast(err.Error(), "error")
					} else {
						v.ReloadPairing()
						v.ShowToast(str.Refreshed, "success")
					}
					v.app.notifyUI()
				}()
			}
		})
	})
}

func (v *DesktopView) renderConnected(c *ui.Context, pal palette, str uiStrings, status ConnectionStatus, isRelay bool, logs []logEntry) {
	addr := status.Host
	if !isRelay && status.Host != "" && status.Port > 0 {
		addr = fmt.Sprintf("%s:%d", status.Host, status.Port)
	}
	device := status.DeviceName
	if device == "" {
		device = str.StatusConnected
	}

	ui.Row(c).FillWidth().Padding(12).Radius(12).
		Background(pal.BgSecondary).Border(1, pal.Border).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		ui.Column(c).Gap(2).Children(func() {
			ui.Text(c, device).FontSize(14).Bold().TextColor(pal.PrimaryText)
			if addr != "" {
				ui.Text(c, addr).FontSize(11).TextColor(pal.MutedText)
			}
		})
		ui.Box(c).Size(8, 8).Radius(9999).Background(pal.Success)
	})

	ui.Scroll(c).Grow(1).FillWidth().Padding(12).Radius(12).
		ScrollbarAxes(true, false).
		Background(pal.BgSecondary).Border(1, pal.Border).Children(func() {
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			for _, l := range logs {
				ui.Text(c, fmt.Sprintf("[%s] %s", l.Time, l.Text)).
					FontSize(11).TextColor(pal.SecondaryText).Wrap()
			}
		})
	})
}

func (v *DesktopView) renderSettings(c *ui.Context, pal palette, str uiStrings) {
	ui.Scroll(c).Fill().ScrollbarAxes(true, false).Children(func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				ui.Text(c, str.Language).FontSize(12).TextColor(pal.SecondaryText)
				langCtl := ui.Segmented(c, &v.langIdx, str.LangZH, str.LangEN).FillWidth()
				if langCtl.Changed() {
					lang := "zh-CN"
					if v.langIdx == 1 {
						lang = "en-US"
					}
					v.applyLanguage(lang)
				}
			})
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				ui.Text(c, str.Theme).FontSize(12).TextColor(pal.SecondaryText)
				themeCtl := ui.Segmented(c, &v.themeIdx, str.ThemeLight, str.ThemeDark).FillWidth()
				if themeCtl.Changed() {
					v.mu.Lock()
					v.dark = v.themeIdx == 1
					v.mu.Unlock()
				}
			})
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				ui.Text(c, str.ConnectionMode).FontSize(12).TextColor(pal.SecondaryText)
				ui.Segmented(c, &v.formModeIdx, str.ModeLAN, str.ModeRelay).FillWidth()
			})

			if v.formModeIdx == 0 {
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Text(c, str.Port).FontSize(12).TextColor(pal.SecondaryText)
					ui.TextInput(c, &v.formPort).FillWidth().Placeholder("7655")
				})
			} else {
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Text(c, str.RelayURL).FontSize(12).TextColor(pal.SecondaryText)
					ui.TextInput(c, &v.formRelayURL).FillWidth().Placeholder(config.DefaultRelayURL)
					ui.Text(c, str.RelayHint).FontSize(11).TextColor(pal.MutedText)
				})
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Text(c, str.RelayAuthKey).FontSize(12).TextColor(pal.SecondaryText)
					ui.TextInput(c, &v.formRelayAuth).FillWidth().Password().Placeholder("Optional")
				})
			}

			ui.Row(c).FillWidth().Padding(10, 12).Radius(12).
				Background(pal.BgSecondary).Border(1, pal.Border).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Text(c, str.AutoStart).FontSize(12).TextColor(pal.PrimaryText)
				ui.Switch(c, &v.formAutoStart)
			})

			ui.Row(c).FillWidth().Padding(10, 12).Radius(12).
				Background(pal.BgSecondary).Border(1, pal.Border).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Text(c, str.Updates).FontSize(12).TextColor(pal.PrimaryText)
				if v.pillButton(c, pal, str.CheckUpdate, false, false) {
					updater.CheckForUpdates()
				}
			})

			if v.formErr != "" {
				ui.Text(c, v.formErr).FontSize(11).TextColor(pal.Error).Wrap()
			}
		})
	})
}

func (v *DesktopView) renderFooter(c *ui.Context, pal palette, str uiStrings, showSettings, isConnected bool) {
	ui.Row(c).FillWidth().Padding(12, 16, 14, 16).
		BorderWidth(1, 0, 0, 0).BorderColor(pal.Border).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		switch {
		case showSettings:
			if v.pillButton(c, pal, str.Back, false, false) {
				v.mu.Lock()
				v.showSettings = false
				v.mu.Unlock()
			}
			if v.pillButton(c, pal, str.Save, true, false) {
				v.saveSettings(str)
			}
		case isConnected:
			ui.Text(c, "v"+v.version).FontSize(11).TextColor(pal.MutedText)
			if v.pillButton(c, pal, str.Disconnect, false, true) {
				go v.app.DisconnectClients()
			}
		default:
			ui.Text(c, "v"+v.version).FontSize(11).TextColor(pal.MutedText)
		}
	})
}

func (v *DesktopView) pillButton(c *ui.Context, pal palette, label string, primary, danger bool) bool {
	bg := ui.Transparent
	fg := pal.PrimaryText
	if primary {
		bg = pal.AccentBlue
		fg = pal.White
	} else if danger {
		fg = pal.Error
	}
	btn := ui.ButtonBase(c).Height(36).Padding(0, 14).Radius(9999).
		Background(bg).Center().Cursor(ui.CursorPointer)
	if !primary {
		btn.Border(1, pal.Border)
	}
	btn.Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(fg)
	})
	return btn.Clicked()
}

func langIndex(lang string) int {
	if lang == "en-US" {
		return 1
	}
	return 0
}

func (v *DesktopView) applyLanguage(lang string) {
	v.mu.Lock()
	v.lang = lang
	v.langIdx = langIndex(lang)
	v.mu.Unlock()

	s := v.app.GetSettings()
	s.Language = lang
	go func() {
		_ = v.app.SaveSettings(s)
	}()
}

func (v *DesktopView) saveSettings(str uiStrings) {
	port, err := strconv.Atoi(strings.TrimSpace(v.formPort))
	if err != nil {
		v.formErr = "invalid port"
		return
	}
	mode := config.ModeLAN
	if v.formModeIdx == 1 {
		mode = config.ModeRelay
	}
	next := Settings{
		Port:           port,
		AutoStart:      v.formAutoStart,
		Language:       v.lang,
		ConnectionMode: mode,
		RelayURL:       strings.TrimSpace(v.formRelayURL),
		RelayAuthKey:   strings.TrimSpace(v.formRelayAuth),
	}
	if err := v.app.SaveSettings(next); err != nil {
		v.formErr = err.Error()
		return
	}
	_ = mygo.App.SetOpenAtLogin(next.AutoStart)
	v.mu.Lock()
	v.showSettings = false
	v.formErr = ""
	v.mu.Unlock()
	v.ReloadPairing()
	v.ShowToast(str.Saved, "success")
}
