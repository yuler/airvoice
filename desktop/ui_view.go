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
	theme         string
	systemDark    bool
	lang          string
	langIdx       int
	themeIdx      int
	wideLayout    bool
	showSettings  bool
	hostIP        string
	hostCheckedAt time.Time
	qrBitmap      *ui.Bitmap
	qrGrid        qrGrid
	qrAnim        *qrAnim
	qrRotating    bool
	qrQueued      bool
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
	portFocused   bool
	relayFocused  bool
	authFocused   bool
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
	v.themeIdx = themeIndex(v.theme)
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

// PaintWindow matches the window chrome to the effective appearance.
func (v *DesktopView) PaintWindow() {
	v.mu.Lock()
	win := v.win
	dark := v.effectiveDark()
	v.mu.Unlock()
	if win == nil {
		return
	}
	bg := "#ffffff"
	if dark {
		bg = "#000000"
	}
	_ = win.SetBackgroundColor(bg)
}

func (v *DesktopView) ReloadPairing() {
	bmp, grid, bmpErr := v.app.currentQR()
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

func (v *DesktopView) ShowToast(msg, kind string) {
	v.mu.Lock()
	v.toastMsg = msg
	v.toastKind = kind
	v.toastUntil = time.Now().Add(2500 * time.Millisecond)
	v.mu.Unlock()
}

func (v *DesktopView) Render(c *ui.Context) {
	v.handleKeys(c)
	status := v.app.GetConnectionStatus()
	settings := v.app.GetSettings()

	now := c.Now()
	locale := c.Locale()
	if config.NormalizeConnectionMode(settings.ConnectionMode) != config.ModeRelay {
		v.refreshHostIP()
	}
	v.mu.Lock()
	dark := v.effectiveDark()
	lang := v.lang
	hostIP := v.hostIP
	showSettings := v.showSettings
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
	isRelay := config.NormalizeConnectionMode(settings.ConnectionMode) == config.ModeRelay || status.Mode == config.ModeRelay
	isConnected := status.State == "connected"

	hint := v.app.GetFirewallHint()

	ui.Column(c).Fill().Background(pal.BgPrimary).Children(func() {
		v.renderHeader(c, pal, showSettings)
		v.renderStatusStrip(c, pal, str, status, settings, isRelay, hostIP)
		v.renderFirewallBanner(c, pal, str, hint, isRelay)
		v.renderBody(c, pal, str, status, isRelay, isConnected, showSettings, wide, qrBmp, qrErr, pairingLink, pairingMeta, logs)
		v.renderFooter(c, pal, str, showSettings, isConnected)
	})
	v.renderToast(c, pal, toastMsg, toastKind, toastUntil)
}

func (v *DesktopView) renderHeader(c *ui.Context, pal palette, showSettings bool) {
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
		if v.iconButton(c, pal, showSettings, right, (height-36)/2) {
			v.toggleSettings()
		}
	})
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

	lanPort := status.Port
	if lanPort <= 0 {
		lanPort = settings.Port
	}
	modeText := fmt.Sprintf("LAN :%d", lanPort)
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
		ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(1).Children(func() {
			if !isRelay && hostIP != "" {
				ui.Box(c).Padding(2, 6).Radius(6).Border(1, pal.Border).Shrink(1).Children(func() {
					ui.Text(c, "HOST:"+hostIP).FontSize(11).TextColor(pal.SecondaryText).Ellipsis("…")
				})
			}
			ui.Box(c).Padding(2, 6).Radius(6).Border(1, pal.Border).Shrink(0).Children(func() {
				ui.Text(c, modeText).FontSize(11).TextColor(modeColor)
			})
		})
	})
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

func (v *DesktopView) renderBody(c *ui.Context, pal palette, str uiStrings, status ConnectionStatus, isRelay, isConnected, showSettings, wide bool, qrBmp *ui.Bitmap, qrErr, pairingLink, pairingMeta string, logs []logEntry) {
	ui.Column(c).Grow(1).FillWidth().Padding(16).Gap(14).Children(func() {
		switch {
		case showSettings:
			v.renderSettings(c, pal, str)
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

		if pairingMeta != "" {
			ui.Text(c, pairingMeta).FontSize(11).TextColor(pal.SecondaryText).Ellipsis("…").MaxWidth(280)
		}

		ui.Row(c).Center().Gap(8).Children(func() {
			if isRelay && pairingLink != "" {
				if v.button(c, pal, str.CopyLink, "normal") {
					mygo.Clipboard.WriteText(pairingLink)
					v.ShowToast(str.LinkCopied, "success")
				}
			}
			if v.button(c, pal, "↻ "+str.Refresh, "normal") {
				v.requestRotate(str)
			}
		})
	})
}

func (v *DesktopView) renderDeviceCard(c *ui.Context, pal palette, str uiStrings, status ConnectionStatus, isRelay bool) {
	addr := status.Host
	if !isRelay && status.Host != "" && status.Port > 0 {
		addr = fmt.Sprintf("%s:%d", status.Host, status.Port)
	}
	device := status.DeviceName
	if device == "" {
		device = str.StatusConnected
	}

	ui.Row(c).FillWidth().Padding(12).Radius(12).Shrink(0).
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
}

func (v *DesktopView) renderLogs(c *ui.Context, pal palette, str uiStrings, logs []logEntry) {
	ui.Scroll(c).Grow(1).FillWidth().Padding(12).Radius(12).
		ScrollbarAxes(true, false).
		Background(pal.BgSecondary).Border(1, pal.Border).Children(func() {
		if len(logs) == 0 {
			ui.Text(c, str.EmptyLog).FontSize(12).TextColor(pal.MutedText)
			return
		}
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
				langCtl := ui.Segmented(c, &v.langIdx, str.LangSystem, str.LangEN, str.LangZH).FillWidth()
				if langCtl.Changed() {
					v.applyLanguage(langFromIndex(v.langIdx))
				}
			})
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				ui.Text(c, str.Theme).FontSize(12).TextColor(pal.SecondaryText)
				themeCtl := ui.Segmented(c, &v.themeIdx, str.ThemeSystem, str.ThemeLight, str.ThemeDark).FillWidth()
				if themeCtl.Changed() {
					v.applyTheme(themeFromIndex(v.themeIdx))
				}
			})
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				ui.Text(c, str.ConnectionMode).FontSize(12).TextColor(pal.SecondaryText)
				modeCtl := ui.Segmented(c, &v.formModeIdx, str.ModeLAN, str.ModeRelay).FillWidth()
				if modeCtl.Changed() {
					v.persistForm()
				}
			})

			if v.formModeIdx == 0 {
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Text(c, str.Port).FontSize(12).TextColor(pal.SecondaryText)
					portIn := ui.TextInput(c, &v.formPort).FillWidth().Placeholder("7654")
					v.commitText(portIn, &v.portFocused)
				})
			} else {
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Text(c, str.RelayURL).FontSize(12).TextColor(pal.SecondaryText)
					urlIn := ui.TextInput(c, &v.formRelayURL).FillWidth().Placeholder(config.DefaultRelayURL)
					v.commitText(urlIn, &v.relayFocused)
					ui.Text(c, str.RelayHint).FontSize(11).TextColor(pal.MutedText)
				})
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Text(c, str.RelayAuthKey).FontSize(12).TextColor(pal.SecondaryText)
					authIn := ui.TextInput(c, &v.formRelayAuth).FillWidth().Password().Placeholder("Optional")
					v.commitText(authIn, &v.authFocused)
				})
			}

			ui.Row(c).FillWidth().Padding(10, 12).Radius(12).
				Background(pal.BgSecondary).Border(1, pal.Border).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Text(c, str.AutoStart).FontSize(12).TextColor(pal.PrimaryText)
				auto := ui.Switch(c, &v.formAutoStart)
				if auto.Changed() {
					v.persistForm()
				}
			})

			ui.Row(c).FillWidth().Padding(10, 12).Radius(12).
				Background(pal.BgSecondary).Border(1, pal.Border).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Text(c, str.Updates).FontSize(12).TextColor(pal.PrimaryText)
				if v.button(c, pal, str.CheckUpdate, "normal") {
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
		case isConnected && !showSettings:
			ui.Text(c, "v"+v.version).FontSize(11).TextColor(pal.MutedText)
			if v.button(c, pal, str.Disconnect, "danger") {
				go v.app.DisconnectClients()
			}
		default:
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
