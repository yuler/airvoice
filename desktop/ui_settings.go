package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"
	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/history"
)

const (
	selfHostDeployCommand  = "git clone https://github.com/yuler/airvoice.git && cd airvoice/deploy/relay && docker compose up -d"
	settingsWindowStateKey = "settings"
	settingsWindowWidth    = 320
	settingsWindowHeight   = 500
	settingsWindowMinW     = 320
	settingsWindowMinH     = 420
)

func relayModeIndex(mode string) int {
	switch config.NormalizeRelayMode(mode) {
	case config.RelayModeOfficial:
		return 1
	case config.RelayModeCustom:
		return 2
	default:
		return 0
	}
}

func relayModeFromIndex(idx int) string {
	switch idx {
	case 1:
		return config.RelayModeOfficial
	case 2:
		return config.RelayModeCustom
	default:
		return config.RelayModeOff
	}
}

func settingsWindowOptions(title, bg string, render func(*ui.Context)) mygo.WindowOptions {
	return mygo.WindowOptions{
		Title:                title,
		Width:                settingsWindowWidth,
		Height:               settingsWindowHeight,
		MinWidth:             settingsWindowMinW,
		MinHeight:            settingsWindowMinH,
		TitleBarStyle:        mygo.TitleBarHidden,
		TrafficLightPosition: &mygo.Point{X: 12, Y: 14},
		BackgroundColor:      bg,
		StateKey:             settingsWindowStateKey,
		Content:              ui.View(render),
	}
}

func (v *DesktopView) handleKeys(c *ui.Context) {
	v.mu.Lock()
	accessOpen := v.access.open
	v.mu.Unlock()
	if c.Shortcut(ui.Cmd, ui.KeyComma) && !c.ShortcutRepeated() {
		v.OpenSettings()
	}
	if c.Shortcut(0, ui.KeyEscape) && !c.ShortcutRepeated() && accessOpen {
		v.DismissAccessibilityGuide()
	}
}

func (v *DesktopView) handleSettingsKeys(c *ui.Context) {
	v.mu.Lock()
	recording := v.hotkeyRecording
	v.mu.Unlock()
	if recording {
		return
	}
	if (c.Shortcut(ui.Cmd, ui.KeyW) || c.Shortcut(0, ui.KeyEscape)) && !c.ShortcutRepeated() {
		v.CloseSettings()
	}
}

// OpenSettings opens the standalone Settings window, or focuses and raises it
// if it is already open.
func (v *DesktopView) OpenSettings() {
	v.mu.Lock()
	if sw := v.settingsWin; sw != nil {
		v.mu.Unlock()
		sw.Show()
		sw.Focus()
		return
	}
	wasOpen := v.settingsOpen
	v.settingsOpen = true
	wasRecording := false
	if !wasOpen {
		v.portFocused = false
		v.relayFocused = false
		v.authFocused = false
		wasRecording = v.syncFormFromSettings(v.app.GetSettings())
	}
	dark := v.effectiveDark()
	lang := v.lang
	locale := v.uiLocale
	factory := v.newSettingsWin
	v.mu.Unlock()

	if wasRecording {
		v.app.ResumeVoiceHotkey()
	}
	if factory == nil {
		factory = mygo.NewWindow
	}
	bg := "#ffffff"
	if dark {
		bg = "#000000"
	}
	title := getStrings(displayLang(lang, locale)).SettingsTitle
	sw := factory(settingsWindowOptions(title, bg, v.RenderSettings))
	if sw != nil {
		v.mu.Lock()
		v.settingsWin = sw
		v.mu.Unlock()
		sw.OnClose(func(_ *mygo.CloseEvent) {
			v.onSettingsWindowClosed(sw)
		})
	}
	v.Invalidate()
}

// CloseSettings flushes any pending Settings edits, cancels active hotkey
// recording, and closes the standalone Settings window if open.
func (v *DesktopView) CloseSettings() {
	v.flushSettingsOnClose()
	v.mu.Lock()
	sw := v.settingsWin
	if sw == nil {
		v.settingsOpen = false
		v.settingsToastMsg = ""
	}
	v.mu.Unlock()
	if sw != nil {
		sw.Close()
		return
	}
	v.Invalidate()
}

func (v *DesktopView) onSettingsWindowClosed(sw *mygo.Window) {
	v.flushSettingsOnClose()
	v.mu.Lock()
	if v.settingsWin == sw {
		v.settingsWin = nil
		v.settingsOpen = false
		v.settingsToastMsg = ""
	}
	v.mu.Unlock()
	v.Invalidate()
}

func (v *DesktopView) flushSettingsOnClose() {
	v.mu.Lock()
	dirtyText := v.portFocused || v.relayFocused || v.authFocused
	v.portFocused = false
	v.relayFocused = false
	v.authFocused = false
	v.mu.Unlock()
	if dirtyText {
		v.persistForm()
	} else {
		v.cancelHotkeyRecording()
	}
}

func (v *DesktopView) commitText(in ui.Element, focused *bool) {
	lost := *focused && !in.Focused()
	*focused = in.Focused()
	if in.Submitted() || lost {
		v.persistForm()
	}
}

func langIndex(lang string) int {
	switch lang {
	case "en-US":
		return 1
	case "zh-CN":
		return 2
	default:
		return 0
	}
}

func langFromIndex(idx int) string {
	switch idx {
	case 1:
		return "en-US"
	case 2:
		return "zh-CN"
	default:
		return "system"
	}
}

func (v *DesktopView) applyLanguage(lang string) {
	v.mu.Lock()
	v.lang = lang
	v.langIdx = langIndex(lang)
	sw := v.settingsWin
	stw := v.statsWin
	locale := v.uiLocale
	v.mu.Unlock()
	v.persistForm()
	s := getStrings(displayLang(lang, locale))
	if sw != nil {
		sw.SetTitle(s.SettingsTitle)
	}
	if stw != nil {
		stw.SetTitle(s.StatsTitle)
	}
	v.Invalidate()
}

func (v *DesktopView) applyTheme(theme string) {
	theme = normalizeTheme(theme)
	v.mu.Lock()
	v.theme = theme
	v.themeIdx = themeIndex(theme)
	v.mu.Unlock()
	mygo.Theme.SetSource(mygo.ThemeSource(theme))
	if theme == "system" {
		v.SyncSystem(mygo.Theme.IsDark())
	} else {
		v.PaintWindow()
	}
	v.persistForm()
	v.Invalidate()
}

func (v *DesktopView) persistForm() {
	// Mid-recording Settings mutations (language/theme/autostart/text commits)
	// reach SaveSettings → Apply, which clears suspended and re-registers the
	// global hotkey. Abort recording first so the UI matches and Resume is
	// safe if Apply is skipped on an early return. Double-resume is a no-op.
	v.cancelHotkeyRecording()

	cur := v.app.GetSettings()
	port, err := strconv.Atoi(strings.TrimSpace(v.formPort))
	portErr := ""
	if err != nil || port < 1024 || port > 65535 {
		port = cur.Port
		portErr = "invalid port"
	}
	relayMode := relayModeFromIndex(v.formModeIdx)
	relayURL := strings.TrimSpace(v.formRelayURL)
	relayAuth := strings.TrimSpace(v.formRelayAuth)
	voiceHotkey := cur.VoiceHotkey
	if isVoiceHotkeySupported() {
		normHotkey, hkErr := NormalizeVoiceHotkey(v.formVoiceHotkey)
		if hkErr != nil {
			v.formErr = hkErr.Error()
			return
		}
		voiceHotkey = normHotkey
	}

	// Allow user to switch to "Custom" and type a URL before validating/saving.
	if relayMode == config.RelayModeCustom && relayURL == "" {
		v.formErr = portErr
		return
	}

	connMode := config.ModeLAN
	if relayMode != config.RelayModeOff {
		connMode = config.ModeRelay
	}
	v.mu.Lock()
	theme := v.theme
	lang := v.lang
	v.mu.Unlock()
	next := Settings{
		Port:           port,
		AutoStart:      v.formAutoStart,
		Language:       lang,
		ConnectionMode: connMode,
		RelayMode:      relayMode,
		RelayURL:       relayURL,
		RelayAuthKey:   relayAuth,
		Theme:          theme,
		VoiceHotkey:    voiceHotkey,
		VoiceDevice:    strings.TrimSpace(v.formVoiceDevice),
	}
	curRelayMode := resolveDesktopRelayMode(cur)
	if cur.Port == next.Port && cur.AutoStart == next.AutoStart && cur.Language == next.Language &&
		curRelayMode == next.RelayMode && cur.RelayURL == next.RelayURL &&
		cur.RelayAuthKey == next.RelayAuthKey && cur.Theme == next.Theme &&
		cur.VoiceHotkey == next.VoiceHotkey && cur.VoiceDevice == next.VoiceDevice {
		v.formErr = portErr
		return
	}
	if err := v.app.SaveSettings(next); err != nil {
		v.formErr = err.Error()
		if isVoiceHotkeySupported() {
			v.formVoiceHotkey = cur.VoiceHotkey
		}
		return
	}
	if isVoiceHotkeySupported() {
		v.formVoiceHotkey = voiceHotkey
	}
	v.formErr = portErr
	autoStart := next.AutoStart
	go func() { _ = mygo.App.SetOpenAtLogin(autoStart) }()
	if cur.Port != next.Port || curRelayMode != next.RelayMode ||
		cur.RelayURL != next.RelayURL || cur.RelayAuthKey != next.RelayAuthKey {
		v.ReloadPairing()
	}
	v.Invalidate()
}

// RenderSettings renders the standalone Settings window.
func (v *DesktopView) RenderSettings(c *ui.Context) {
	v.handleSettingsKeys(c)
	now := c.Now()
	locale := c.Locale()

	v.mu.Lock()
	v.uiLocale = locale
	dark := v.effectiveDark()
	lang := v.lang
	toastMsg := ""
	toastKind := v.settingsToastKind
	toastUntil := v.settingsToastUntil
	if v.settingsToastMsg != "" && now.Before(v.settingsToastUntil) {
		toastMsg = v.settingsToastMsg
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

	ui.Column(c).Fill().Background(pal.BgPrimary).Children(func() {
		v.renderSettingsHeader(c, pal, str)
		ui.Column(c).Grow(1).FillWidth().Padding(16).Children(func() {
			v.renderSettings(c, pal, str)
		})
	})
	v.renderToast(c, pal, toastMsg, toastKind, toastUntil)
}

func (v *DesktopView) renderSettingsHeader(c *ui.Context, pal palette, str uiStrings) {
	bar := c.TitleBar()
	height := bar.Height
	if height < 48 {
		height = 48
	}
	ui.Box(c).FillWidth().Height(height).
		BorderWidth(0, 0, 1, 0).BorderColor(pal.Border).DragWindow().Children(func() {
		ui.Row(c).Fill().Center().Children(func() {
			ui.Text(c, str.SettingsTitle).FontSize(15).Bold().TextColor(pal.PrimaryText)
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
				ui.Text(c, str.Port).FontSize(12).TextColor(pal.SecondaryText)
				portIn := ui.TextInput(c, &v.formPort).FillWidth().Placeholder("7654")
				v.commitText(portIn, &v.portFocused)
			})

			ui.Column(c).FillWidth().Gap(6).Children(func() {
				ui.Text(c, str.RelaySection).FontSize(12).TextColor(pal.SecondaryText)
				modeCtl := ui.Segmented(c, &v.formModeIdx, str.RelayOff, str.RelayOfficial, str.RelayCustom).FillWidth()
				if modeCtl.Changed() {
					v.persistForm()
				}
			})

			switch v.formModeIdx {
			case 1:
				ui.Box(c).FillWidth().Padding(8, 10).Radius(10).
					Background(pal.BgSecondary).Border(1, pal.Border).Children(func() {
					ui.Text(c, str.RelayOfficialHint).FontSize(11).TextColor(pal.SecondaryText).Wrap()
				})
			case 2:
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Text(c, str.RelayURL).FontSize(12).TextColor(pal.SecondaryText)
					urlIn := ui.TextInput(c, &v.formRelayURL).FillWidth().Placeholder(str.RelayHint)
					v.commitText(urlIn, &v.relayFocused)
					ui.Text(c, str.RelayCustomHint).FontSize(11).TextColor(pal.MutedText).Wrap()
				})
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Text(c, str.RelayAuthKey).FontSize(12).TextColor(pal.SecondaryText)
					authIn := ui.TextInput(c, &v.formRelayAuth).FillWidth().Password().Placeholder("Optional")
					v.commitText(authIn, &v.authFocused)
				})
				ui.Row(c).FillWidth().Children(func() {
					if v.button(c, pal, str.RelayCopyDeploy, "normal") {
						mygo.Clipboard.WriteText(selfHostDeployCommand)
						v.ShowSettingsToast(str.RelayDeployCopied, "success")
					}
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

			v.renderVoiceHotkeySection(c, pal, str)

			v.renderStorageSection(c, pal, str)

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

func (v *DesktopView) renderVoiceDeviceSelector(c *ui.Context, pal palette, str uiStrings) {
	connected := v.app.ConnectedVoiceDevices()
	saved := strings.TrimSpace(v.formVoiceDevice)

	options := make([]string, 0, len(connected)+2)
	values := make([]string, 0, len(connected)+2)
	options = append(options, str.VoiceDeviceAuto)
	values = append(values, "")

	savedOnline := false
	for _, dev := range connected {
		options = append(options, dev)
		values = append(values, dev)
		if saved != "" && strings.EqualFold(dev, saved) {
			savedOnline = true
		}
	}
	if saved != "" && !savedOnline {
		options = append(options, fmt.Sprintf(str.VoiceDeviceOfflineFmt, saved))
		values = append(values, saved)
	}

	selectedLabel := options[0]
	for i, val := range values {
		if saved != "" && strings.EqualFold(val, saved) {
			selectedLabel = options[i]
			break
		}
	}

	ui.Column(c).FillWidth().Gap(4).Children(func() {
		ui.Text(c, str.VoiceDeviceLabel).FontSize(12).TextColor(pal.SecondaryText)
		sel := ui.Select(c, &selectedLabel, options).FillWidth()
		if sel.Changed() {
			for i, opt := range options {
				if opt == selectedLabel {
					v.formVoiceDevice = values[i]
					v.persistForm()
					break
				}
			}
		}
		ui.Text(c, str.VoiceDeviceHint).FontSize(11).TextColor(pal.MutedText).Wrap()
	})
}

func (v *DesktopView) renderStorageSection(c *ui.Context, pal palette, str uiStrings) {
	clearable := v.app.GetClearableStorageBytes()
	sizeText := history.FormatBytes(clearable)

	v.mu.Lock()
	confirming := v.storageClearConfirm && clearable > 0
	v.mu.Unlock()

	ui.Column(c).FillWidth().Padding(10, 12).Radius(12).
		Background(pal.BgSecondary).Border(1, pal.Border).Gap(8).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Column(c).Gap(2).Grow(1).Shrink(1).Children(func() {
				ui.Text(c, str.StorageSection).FontSize(12).TextColor(pal.PrimaryText)
				ui.Text(c, sizeText).FontSize(11).TextColor(pal.SecondaryText)
			})
			if !confirming {
				if clearable > 0 {
					if v.button(c, pal, str.StorageClearBtn, "normal") {
						v.mu.Lock()
						v.storageClearConfirm = true
						v.mu.Unlock()
					}
				} else {
					ui.Box(c).Padding(5, 10).Radius(8).Border(1, pal.Border).Children(func() {
						ui.Text(c, str.StorageClearBtn).FontSize(12).TextColor(pal.MutedText)
					})
				}
			}
		})
		if confirming {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).Children(func() {
				ui.Text(c, str.StorageClearConfirm).FontSize(11).TextColor(pal.Error).Grow(1).Wrap()
				ui.Row(c).Gap(6).Shrink(0).Children(func() {
					if v.button(c, pal, str.StorageCancel, "normal") {
						v.mu.Lock()
						v.storageClearConfirm = false
						v.mu.Unlock()
					}
					if v.button(c, pal, str.StorageClearConfirmBtn, "danger") {
						v.mu.Lock()
						v.storageClearConfirm = false
						v.mu.Unlock()
						if err := v.app.ClearStorage(); err != nil {
							v.ShowSettingsToast(err.Error(), "error")
						} else {
							v.ShowSettingsToast(str.StorageClearedToast, "success")
						}
					}
				})
			})
		} else {
			ui.Text(c, str.StorageHint).FontSize(11).TextColor(pal.MutedText).Wrap()
		}
	})
}
