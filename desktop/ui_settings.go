package main

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"
	"github.com/yuler/airvoice/cli/config"
)

const selfHostDeployCommand = "git clone https://github.com/yuler/airvoice.git && cd airvoice/deploy/relay && docker compose up -d"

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

func (v *DesktopView) handleKeys(c *ui.Context) {
	if c.Shortcut(ui.Cmd, ui.KeyComma) && !c.ShortcutRepeated() {
		v.toggleSettings()
	}
	v.mu.Lock()
	open := v.showSettings
	accessOpen := v.access.open
	v.mu.Unlock()
	if c.Shortcut(0, ui.KeyEscape) && !c.ShortcutRepeated() {
		if accessOpen {
			v.DismissAccessibilityGuide()
		} else if open {
			v.closeSettings()
		}
	}
}

func (v *DesktopView) openSettings() {
	v.mu.Lock()
	wasOpen := v.showSettings
	v.showSettings = true
	if !wasOpen {
		v.portFocused = false
		v.relayFocused = false
		v.authFocused = false
		v.voiceHotkeyFocused = false
		v.syncFormFromSettings(v.app.GetSettings())
	}
	v.mu.Unlock()
}

func (v *DesktopView) toggleSettings() {
	v.mu.Lock()
	v.showSettings = !v.showSettings
	open := v.showSettings
	v.mu.Unlock()
	if open {
		v.mu.Lock()
		v.portFocused = false
		v.relayFocused = false
		v.authFocused = false
		v.voiceHotkeyFocused = false
		v.syncFormFromSettings(v.app.GetSettings())
		v.mu.Unlock()
	}
}

func (v *DesktopView) closeSettings() {
	v.mu.Lock()
	v.showSettings = false
	v.mu.Unlock()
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
	v.mu.Unlock()
	v.persistForm()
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
}

func (v *DesktopView) persistForm() {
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
	if voiceHotkeySupported() {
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
		return
	}
	if voiceHotkeySupported() {
		v.formVoiceHotkey = FormatVoiceHotkeyDisplay(voiceHotkey, runtime.GOOS)
	}
	v.formErr = portErr
	autoStart := next.AutoStart
	go func() { _ = mygo.App.SetOpenAtLogin(autoStart) }()
	if cur.Port != next.Port || curRelayMode != next.RelayMode ||
		cur.RelayURL != next.RelayURL || cur.RelayAuthKey != next.RelayAuthKey {
		v.ReloadPairing()
	}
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
						v.ShowToast(str.RelayDeployCopied, "success")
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

func (v *DesktopView) renderVoiceHotkeySection(c *ui.Context, pal palette, str uiStrings) {
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		ui.Text(c, str.VoiceHotkeySection).FontSize(12).TextColor(pal.SecondaryText)
		if voiceHotkeySupported() {
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
				hkIn := ui.TextInput(c, &v.formVoiceHotkey).Grow(1).Placeholder(str.VoiceHotkeyPlaceholder)
				v.commitText(hkIn, &v.voiceHotkeyFocused)
				if strings.TrimSpace(v.formVoiceHotkey) != "" {
					if v.button(c, pal, str.VoiceHotkeyClear, "normal") {
						v.formVoiceHotkey = ""
						v.persistForm()
					}
				}
			})
			ui.Text(c, str.VoiceHotkeyHint).FontSize(11).TextColor(pal.MutedText).Wrap()
		}

		v.renderVoiceDeviceSelector(c, pal, str)

		if runtime.GOOS == "linux" || !voiceHotkeySupported() {
			ui.Column(c).FillWidth().Padding(8, 10).Radius(10).Gap(8).
				Background(pal.BgSecondary).Border(1, pal.Border).Children(func() {
				ui.Text(c, str.VoiceHotkeyLinuxHint).FontSize(11).TextColor(pal.SecondaryText).Wrap()
				ui.Row(c).FillWidth().Children(func() {
					if v.button(c, pal, str.VoiceHotkeyCopyCmd, "normal") {
						mygo.Clipboard.WriteText("airvoice trigger")
						v.ShowToast(str.VoiceHotkeyCmdCopied, "success")
					}
				})
			})
		}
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
