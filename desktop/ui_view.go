package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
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
	app         *App
	win         *mygo.Window
	settingsWin *mygo.Window
	statsWin    *mygo.Window
	version     string

	mu                 sync.Mutex
	theme              string
	systemDark         bool
	lang               string
	uiLocale           string
	langIdx            int
	themeIdx           int
	wideLayout          bool
	settingsOpen        bool
	statsOpen           bool
	statsRangeIdx       int
	statsResetConfirm   bool
	statsToastMsg       string
	statsToastKind      string
	statsToastUntil     time.Time
	storageClearConfirm bool
	hostIP             string
	hostCheckedAt      time.Time
	qrBitmap           *ui.Bitmap
	qrGrid             qrGrid
	qrAnim             *qrAnim
	qrRotating         bool
	qrQueued           bool
	pairingLink        string
	pairingMeta        string
	qrErr              string
	logs               []logEntry
	toastMsg           string
	toastKind          string
	toastUntil         time.Time
	settingsToastMsg   string
	settingsToastKind  string
	settingsToastUntil time.Time
	formModeIdx        int
	formPort           string
	formRelayURL       string
	formRelayAuth      string
	formVoiceHotkey    string
	formVoiceDevice    string
	formAutoStart      bool
	formErr            string
	portFocused        bool
	relayFocused       bool
	authFocused        bool
	hotkeyRecording    bool
	hotkeyRecordErr    string
	access             accessibilityState
	newSettingsWin     func(mygo.WindowOptions) *mygo.Window
	newStatsWin        func(mygo.WindowOptions) *mygo.Window
}

func NewDesktopView(app *App, version string) *DesktopView {
	s := app.GetSettings()
	theme := normalizeTheme(s.Theme)
	v := &DesktopView{
		app:      app,
		version:  version,
		theme:    theme,
		themeIdx: themeIndex(theme),
		lang:     s.Language,
		langIdx:  langIndex(s.Language),
		access:   newAccessibilityState(),
	}
	if v.syncFormFromSettings(s) {
		v.app.ResumeVoiceHotkey()
	}
	v.ReloadPairing()
	return v
}

func (v *DesktopView) AttachWindow(win *mygo.Window) {
	v.mu.Lock()
	v.win = win
	v.mu.Unlock()
}

// syncFormFromSettings copies persisted settings into the form and aborts any
// in-progress hotkey recording. The caller must invoke ResumeVoiceHotkey
// outside the view mutex when the returned flag is true, the same way
// cancelHotkeyRecording does.
func (v *DesktopView) syncFormFromSettings(s Settings) (wasRecording bool) {
	wasRecording = v.hotkeyRecording
	v.formModeIdx = relayModeIndex(resolveDesktopRelayMode(s))
	v.formPort = strconv.Itoa(s.Port)
	v.formRelayURL = s.RelayURL
	v.formRelayAuth = s.RelayAuthKey
	v.formVoiceHotkey = s.VoiceHotkey
	v.formVoiceDevice = strings.TrimSpace(s.VoiceDevice)
	v.hotkeyRecording = false
	v.hotkeyRecordErr = ""
	v.formAutoStart = s.AutoStart
	v.formErr = ""
	v.langIdx = langIndex(v.lang)
	v.themeIdx = themeIndex(v.theme)
	return wasRecording
}

func (v *DesktopView) Theme() string {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.theme
}

func (v *DesktopView) IsDark() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.effectiveDark()
}

func (v *DesktopView) effectiveDark() bool {
	switch v.theme {
	case "light":
		return false
	case "dark":
		return true
	default:
		return v.systemDark
	}
}

// SyncSystem records the current system appearance. It does not change an
// explicit light or dark choice.
func (v *DesktopView) SyncSystem(systemDark bool) {
	v.mu.Lock()
	v.systemDark = systemDark
	v.mu.Unlock()
	v.PaintWindow()
}

// PaintWindow matches window chrome to the effective appearance.
func (v *DesktopView) PaintWindow() {
	v.mu.Lock()
	win := v.win
	sw := v.settingsWin
	stw := v.statsWin
	dark := v.effectiveDark()
	v.mu.Unlock()
	bg := "#ffffff"
	if dark {
		bg = "#000000"
	}
	if win != nil {
		_ = win.SetBackgroundColor(bg)
	}
	if sw != nil {
		_ = sw.SetBackgroundColor(bg)
	}
	if stw != nil {
		_ = stw.SetBackgroundColor(bg)
	}
}

// Invalidate requests a redraw on the main window and, if open, secondary windows.
func (v *DesktopView) Invalidate() {
	v.mu.Lock()
	win := v.win
	sw := v.settingsWin
	stw := v.statsWin
	v.mu.Unlock()
	if win != nil {
		win.Invalidate()
	}
	if sw != nil {
		sw.Invalidate()
	}
	if stw != nil {
		stw.Invalidate()
	}
}

func (v *DesktopView) ReloadPairing() {
	bmp, grid, bmpErr := v.app.currentQR()
	link, linkErr := v.app.GetPairingLink()
	s := v.app.GetSettings()

	relayMode := resolveDesktopRelayMode(s)
	meta := ""
	if relayMode != config.RelayModeOff {
		raw := config.ResolveRelayURLForMode(relayMode, "", s.RelayURL)
		if u, err := url.Parse(raw); err == nil && u.Host != "" {
			meta = "LAN + " + u.Host
		} else {
			meta = "LAN + " + raw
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
	if ip, err := pairing.LocalIPv4(); err == nil {
		hostIP = ip
	}

	v.mu.Lock()
	defer v.mu.Unlock()
	v.hostIP = hostIP
	v.hostCheckedAt = time.Now()
	if bmpErr != nil {
		v.qrErr = bmpErr.Error()
		v.qrBitmap = nil
		v.qrGrid = qrGrid{}
	} else {
		v.qrErr = ""
		v.qrBitmap = bmp
		v.qrGrid = grid
	}
	if linkErr == nil {
		v.pairingLink = link
	}
	v.pairingMeta = meta
}

// refreshHostIP updates the LAN host badge. It keeps the last address for two
// seconds so redraws do not walk the interface list every frame.
func (v *DesktopView) refreshHostIP() {
	v.mu.Lock()
	stale := time.Since(v.hostCheckedAt) >= 2*time.Second
	v.mu.Unlock()
	if !stale {
		return
	}
	ip := ""
	if got, err := pairing.LocalIPv4(); err == nil {
		ip = got
	}
	v.mu.Lock()
	v.hostIP = ip
	v.hostCheckedAt = time.Now()
	v.mu.Unlock()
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

// ShowToast, ShowSettingsToast, and renderToast live in ui_toast.go.

func (v *DesktopView) Render(c *ui.Context) {
	v.handleKeys(c)
	status := v.app.GetConnectionStatus()
	settings := v.app.GetSettings()

	now := c.Now()
	locale := c.Locale()
	v.mu.Lock()
	v.uiLocale = locale
	v.mu.Unlock()
	v.refreshHostIP()
	v.mu.Lock()
	dark := v.effectiveDark()
	lang := v.lang
	hostIP := v.hostIP
	settingsOpen := v.settingsOpen
	qrBmp := v.qrBitmap
	qrErr := v.qrErr
	pairingLink := v.pairingLink
	pairingMeta := v.pairingMeta
	anim := v.qrAnim
	if anim != nil && !now.Before(anim.end) {
		v.qrAnim = nil
		anim = nil
		if v.qrQueued {
			v.qrQueued = false
			go v.requestRotate(getStrings(displayLang(lang, locale)))
		}
	}
	logs := append([]logEntry(nil), v.logs...)
	toastMsg := ""
	toastKind := v.toastKind
	toastUntil := v.toastUntil
	if v.toastMsg != "" && now.Before(v.toastUntil) {
		toastMsg = v.toastMsg
	}
	width, _ := c.Size()
	wide := nextWide(v.wideLayout, width)
	v.wideLayout = wide
	showAccessBanner := v.access.supported && !v.access.trusted && !v.access.open
	showAccessGuide := v.access.supported && !v.access.trusted && v.access.open
	v.mu.Unlock()

	if anim != nil {
		qrBmp = anim.bitmapAt(now)
		c.AnimationFrame()
	}
	if toastMsg != "" {
		c.AnimationFrame()
	}

	pal := lightPalette
	if dark {
		pal = darkPalette
	}
	c.SetTheme(mygoTheme(dark))
	str := getStrings(displayLang(lang, locale))
	relayEnabled := resolveDesktopRelayMode(settings) != config.RelayModeOff
	isConnected := status.State == "connected"

	hint := v.app.GetFirewallHint()

	ui.Column(c).Fill().Background(pal.BgPrimary).Children(func() {
		v.renderHeader(c, pal, settingsOpen)
		v.renderStatusStrip(c, pal, str, status, settings, relayEnabled, hostIP)
		v.renderFirewallBanner(c, pal, str, hint, false)
		v.renderOmarchyTrayHint(c, pal, str)
		if showAccessBanner {
			v.renderAccessibilityBanner(c, pal, str)
		}
		v.renderBody(c, pal, str, status, relayEnabled, isConnected, wide, qrBmp, qrErr, pairingLink, pairingMeta, logs)
		v.renderFooter(c, pal, str, isConnected)
	})
	if showAccessGuide {
		v.renderAccessibilityGuide(c, pal, str, dark, now)
	}
	v.renderToast(c, pal, toastMsg, toastKind, toastUntil)
}

func (v *DesktopView) renderHeader(c *ui.Context, pal palette, settingsOpen bool) {
	bar := c.TitleBar()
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
	ui.Box(c).FillWidth().Height(height).
		BorderWidth(0, 0, 1, 0).BorderColor(pal.Border).DragWindow().Children(func() {
		ui.Row(c).Fill().Center().Gap(8).Children(func() {
			if logoBitmap != nil {
				ui.Box(c).Size(28, 28).Radius(7).Clip().Border(1, pal.Border).Children(func() {
					ui.Image(c, logoBitmap).Size(28, 28).Fit(ui.Cover)
				})
			}
			ui.Text(c, "Airvoice").FontSize(15).Bold().TextColor(pal.PrimaryText)
		})
		v.mu.Lock()
		statsOpen := v.statsOpen
		v.mu.Unlock()
		if v.statsIconButton(c, pal, statsOpen, right+36, (height-36)/2) {
			v.OpenStats()
		}
		if v.iconButton(c, pal, settingsOpen, right, (height-36)/2) {
			v.OpenSettings()
		}
	})
}

func (v *DesktopView) statsIconButton(c *ui.Context, pal palette, active bool, right, top float32) bool {
	btn := ui.Button(c, "").Absolute().Right(right).Top(top).Size(36, 36).Padding(0).Center()
	fg := pal.SecondaryText
	if active {
		fg = pal.AccentBlue
	}
	btn.Children(func() {
		ui.Icon(c, statsIcon).Size(18, 18).TextColor(fg)
	})
	return btn.Clicked()
}

func (v *DesktopView) iconButton(c *ui.Context, pal palette, active bool, right, top float32) bool {
	btn := ui.Button(c, "").Absolute().Right(right).Top(top).Size(36, 36).Padding(0).Center()
	fg := pal.SecondaryText
	if active {
		fg = pal.AccentBlue
	}
	btn.Children(func() {
		ui.Text(c, "⚙").FontSize(24).TextColor(fg)
	})
	return btn.Clicked()
}

func (v *DesktopView) renderStatusStrip(c *ui.Context, pal palette, str uiStrings, status ConnectionStatus, settings Settings, isRelay bool, hostIP string) {
	dotColor := pal.Warning
	label := str.StatusWaiting
	switch status.State {
	case "connected":
		dotColor = pal.Success
		switch {
		case len(status.Devices) > 1:
			label = fmt.Sprintf(str.StatusConnectedCount, len(status.Devices))
		case status.DeviceName != "":
			label = fmt.Sprintf("%s · %s", str.StatusConnected, status.DeviceName)
		default:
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

	lanPort := status.Port
	if lanPort <= 0 {
		lanPort = settings.Port
	}
	lanText := fmt.Sprintf("LAN :%d", lanPort)
	relayMode := resolveDesktopRelayMode(settings)
	relayTagText := ""
	if isRelay {
		if relayMode == config.RelayModeCustom {
			relayTagText = str.RelayTagCustom
		} else {
			relayTagText = str.RelayTagOfficial
		}
	}
	relayStateText := ""
	relayStateColor := pal.MutedText
	if isRelay {
		switch status.RelayState {
		case "error":
			relayStateText = str.RelayStatusError
			relayStateColor = pal.Error
		case "connecting", "disconnected":
			relayStateText = str.RelayStatusConnecting
			relayStateColor = pal.Warning
		}
	}
	relayLabelColor := pal.SecondaryText
	if isRelay {
		relayLabelColor = pal.PrimaryText
	}

	ui.Column(c).Margin(12, 16, 0, 16).Padding(8, 12).Radius(12).
		Background(pal.BgSecondary).Border(1, pal.Border).Gap(8).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Grow(1).Shrink(1).Clip().Children(func() {
				ui.Box(c).Size(8, 8).Radius(9999).Background(dotColor).Shrink(0)
				ui.Text(c, label).FontSize(12).TextColor(pal.PrimaryText).Ellipsis("…")
			})
			ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(1).Children(func() {
				if !isRelay && hostIP != "" {
					ui.Box(c).Padding(2, 6).Radius(6).Border(1, pal.Border).Shrink(1).Children(func() {
						ui.Text(c, "HOST:"+hostIP).FontSize(11).TextColor(pal.SecondaryText).Ellipsis("…")
					})
				}
				ui.Box(c).Padding(2, 6).Radius(6).Border(1, pal.Border).Shrink(0).Children(func() {
					ui.Text(c, lanText).FontSize(11).TextColor(pal.SecondaryText)
				})
			})
		})

		ui.Box(c).FillWidth().Height(1).Background(pal.Border)

		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(6).Grow(1).Shrink(1).Clip().Children(func() {
				ui.Text(c, str.RelayRowLabel).FontSize(12).TextColor(relayLabelColor).Shrink(0)
				if relayTagText != "" {
					tag := ui.Button(c, "").Padding(2, 6).Radius(6).Border(1, pal.Border).Shrink(0)
					tag.Children(func() {
						ui.Text(c, relayTagText).FontSize(11).TextColor(pal.AccentBlue)
					})
					if tag.Clicked() {
						v.OpenSettings()
					}
				}
				if relayStateText != "" {
					ui.Text(c, relayStateText).FontSize(11).TextColor(relayStateColor).Ellipsis("…")
				}
			})
			relayOn := isRelay
			sw := ui.Switch(c, &relayOn)
			if sw.Changed() {
				v.toggleRelay(relayOn)
			}
		})

		if hk := FormatVoiceHotkeyDisplay(settings.VoiceHotkey, runtime.GOOS); hk != "" {
			ui.Box(c).FillWidth().Height(1).Background(pal.Border)

			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Grow(1).Shrink(1).Clip().Children(func() {
					ui.Icon(c, micIcon).Size(12, 12).TextColor(pal.AccentBlue)
					ui.Text(c, str.VoiceHotkeyRowLabel).FontSize(12).TextColor(pal.PrimaryText).Shrink(0)
				})
				tag := ui.Button(c, "").Padding(2, 6).Radius(6).Border(1, pal.Border).Shrink(0)
				tag.Children(func() {
					ui.Text(c, hk).FontSize(11).TextColor(pal.AccentBlue)
				})
				if tag.Clicked() {
					v.OpenSettings()
				}
			})
		}
	})
}

func (v *DesktopView) toggleRelay(enabled bool) {
	if err := v.app.ToggleRelay(enabled); err != nil {
		v.ShowToast(err.Error(), "error")
		return
	}
	v.mu.Lock()
	wasRecording := v.syncFormFromSettings(v.app.GetSettings())
	v.mu.Unlock()
	if wasRecording {
		v.app.ResumeVoiceHotkey()
	}
	v.ReloadPairing()
	v.Invalidate()
}

func (v *DesktopView) renderFirewallBanner(c *ui.Context, pal palette, str uiStrings, hint FirewallHint, isRelay bool) {
	if isRelay || !hint.Visible || hint.Port <= 0 {
		return
	}
	frontend := hint.Frontend
	if frontend == "" {
		frontend = "firewall"
	}
	msg := fmt.Sprintf(str.FirewallBlocked, hint.Port, frontend)

	ui.Column(c).Margin(8, 16, 0, 16).Padding(10, 12).Radius(12).
		Background(pal.BgSecondary).Border(1, pal.Warning).Gap(8).Children(func() {
		ui.Text(c, msg).FontSize(12).TextColor(pal.PrimaryText)
		if hint.AllowCommand != "" {
			ui.Text(c, hint.AllowCommand).FontSize(11).TextColor(pal.MutedText).Ellipsis("…")
		}
		ui.Row(c).Gap(8).Children(func() {
			if hint.AllowCommand != "" && v.button(c, pal, str.FirewallCopy, "normal") {
				mygo.Clipboard.WriteText(hint.AllowCommand)
				v.ShowToast(str.FirewallCopied, "success")
			}
			if v.button(c, pal, str.FirewallRecheck, "normal") {
				go v.runFirewallRecheck(str)
			}
		})
	})
}

func (v *DesktopView) runFirewallRecheck(str uiStrings) {
	res := v.app.RecheckFirewall()
	if res.LikelyBlocked {
		v.ShowToast(str.FirewallStillBlocked, "error")
		return
	}
	v.ShowToast(str.FirewallLooksOpen, "success")
}

const (
	splitEnter = 680
	splitLeave = 640
	splitLeft  = 336
)

func nextWide(wide bool, width float32) bool {
	if wide {
		return width >= splitLeave
	}
	return width >= splitEnter
}

func (v *DesktopView) renderBody(c *ui.Context, pal palette, str uiStrings, status ConnectionStatus, isRelay, isConnected, wide bool, qrBmp *ui.Bitmap, qrErr, pairingLink, pairingMeta string, logs []logEntry) {
	ui.Column(c).Grow(1).FillWidth().Padding(16).Gap(14).Children(func() {
		switch {
		case wide:
			ui.Row(c).Fill().Gap(16).AlignItems(ui.Stretch).Children(func() {
				ui.Column(c).Width(splitLeft).Shrink(0).Children(func() {
					v.renderPairing(c, pal, str, isRelay, qrBmp, qrErr, pairingLink, pairingMeta)
				})
				ui.Column(c).Grow(1).Shrink(1).Gap(14).Children(func() {
					if isConnected {
						v.renderDeviceCard(c, pal, str, status, isRelay)
					}
					v.renderLogs(c, pal, str, logs)
				})
			})
		case isConnected:
			v.renderDeviceCard(c, pal, str, status, isRelay)
			v.renderLogs(c, pal, str, logs)
		default:
			v.renderPairing(c, pal, str, isRelay, qrBmp, qrErr, pairingLink, pairingMeta)
		}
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

		ui.Row(c).FillWidth().Center().Gap(6).Children(func() {
			if pairingMeta != "" {
				ui.Text(c, pairingMeta).FontSize(11).TextColor(pal.SecondaryText).Ellipsis("…").Shrink(1)
			}
			if isRelay && pairingLink != "" {
				if v.svgIconButton(c, pal, copyLinkIcon, str.CopyLink) {
					mygo.Clipboard.WriteText(pairingLink)
					v.ShowToast(str.LinkCopied, "success")
				}
			}
			if v.svgIconButton(c, pal, refreshIcon, str.Refresh) {
				v.requestRotate(str)
			}
		})
	})
}

func (v *DesktopView) svgIconButton(c *ui.Context, pal palette, icon *ui.SVG, label string) bool {
	btn := ui.Button(c, "").Size(26, 26).Padding(0).Radius(6).Center().Shrink(0).Label(label)
	btn.Children(func() {
		ui.Icon(c, icon).Size(14, 14).TextColor(pal.SecondaryText)
	})
	return btn.Clicked()
}

// renderDeviceCard and renderLogs live in ui_activity.go.
// renderSettings lives in ui_settings.go.

func (v *DesktopView) renderFooter(c *ui.Context, pal palette, str uiStrings, isConnected bool) {
	ui.Row(c).FillWidth().Padding(12, 16, 14, 16).
		BorderWidth(1, 0, 0, 0).BorderColor(pal.Border).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		if isConnected {
			ui.Text(c, "v"+v.version).FontSize(11).TextColor(pal.MutedText)
			if v.button(c, pal, str.Disconnect, "danger") {
				go v.app.DisconnectClients()
			}
		} else {
			ui.Text(c, "v"+v.version).FontSize(11).TextColor(pal.MutedText)
		}
	})
}

func (v *DesktopView) button(c *ui.Context, pal palette, label, kind string) bool {
	btn := ui.Button(c, label)
	if kind == "danger" {
		btn.TextColor(pal.Error)
	}
	return btn.Clicked()
}

func (v *DesktopView) requestRotate(str uiStrings) {
	v.mu.Lock()
	busy := v.qrRotating || (v.qrAnim != nil && time.Now().Before(v.qrAnim.end))
	if busy {
		v.qrQueued = true
		v.mu.Unlock()
		return
	}
	v.qrRotating = true
	from := v.qrGrid
	v.mu.Unlock()
	go v.runRotate(str, from)
}

func (v *DesktopView) runRotate(str uiStrings, from qrGrid) {
	defer func() {
		v.mu.Lock()
		v.qrRotating = false
		animating := v.qrAnim != nil && time.Now().Before(v.qrAnim.end)
		queued := v.qrQueued
		if !animating {
			v.qrQueued = false
		}
		v.mu.Unlock()
		if queued && !animating {
			v.requestRotate(str)
		}
	}()
	if err := v.app.RefreshPairing(); err != nil {
		v.ShowToast(err.Error(), "error")
		v.app.notifyUI()
		return
	}
	v.ReloadPairing()
	v.mu.Lock()
	to := v.qrGrid
	if from.n > 0 && to.n > 0 {
		v.qrAnim = newQRAnim(from, to, time.Now())
	}
	v.mu.Unlock()
	v.ShowToast(str.Refreshed, "success")
	v.app.notifyUI()
}
