package main

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/yuler/airvoice/cli/config"
)

func (v *DesktopView) handleKeys(c *ui.Context) {
	if c.Shortcut(ui.Cmd, ui.KeyComma) && !c.ShortcutRepeated() {
		v.toggleSettings()
	}
	v.mu.Lock()
	open := v.showSettings
	v.mu.Unlock()
	if open && c.Shortcut(0, ui.KeyEscape) && !c.ShortcutRepeated() {
		v.closeSettings()
	}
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
	mode := config.ModeLAN
	if v.formModeIdx == 1 {
		mode = config.ModeRelay
	}
	v.mu.Lock()
	theme := v.theme
	lang := v.lang
	v.mu.Unlock()
	next := Settings{
		Port:           port,
		AutoStart:      v.formAutoStart,
		Language:       lang,
		ConnectionMode: mode,
		RelayURL:       strings.TrimSpace(v.formRelayURL),
		RelayAuthKey:   strings.TrimSpace(v.formRelayAuth),
		Theme:          theme,
	}
	if cur.Port == next.Port && cur.AutoStart == next.AutoStart && cur.Language == next.Language &&
		cur.ConnectionMode == next.ConnectionMode && cur.RelayURL == next.RelayURL &&
		cur.RelayAuthKey == next.RelayAuthKey && cur.Theme == next.Theme {
		v.formErr = portErr
		return
	}
	if err := v.app.SaveSettings(next); err != nil {
		v.formErr = err.Error()
		return
	}
	v.formErr = portErr
	autoStart := next.AutoStart
	go func() { _ = mygo.App.SetOpenAtLogin(autoStart) }()
	if cur.Port != next.Port || cur.ConnectionMode != next.ConnectionMode ||
		cur.RelayURL != next.RelayURL || cur.RelayAuthKey != next.RelayAuthKey {
		v.ReloadPairing()
	}
}
