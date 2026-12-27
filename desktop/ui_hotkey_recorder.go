package main

import (
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type hotkeyCaptureAction uint8

const (
	hotkeyCaptureIgnore hotkeyCaptureAction = iota
	hotkeyCaptureCancel
	hotkeyCaptureClear
	hotkeyCaptureNeedModifier
	hotkeyCaptureCommit
)

func (v *DesktopView) startHotkeyRecording() {
	v.mu.Lock()
	already := v.hotkeyRecording
	v.hotkeyRecording = true
	v.hotkeyRecordErr = ""
	v.mu.Unlock()
	if !already {
		v.app.SuspendVoiceHotkey()
	}
}

func (v *DesktopView) cancelHotkeyRecording() {
	v.mu.Lock()
	was := v.hotkeyRecording
	v.hotkeyRecording = false
	v.hotkeyRecordErr = ""
	v.mu.Unlock()
	if was {
		v.app.ResumeVoiceHotkey()
	}
}

func (v *DesktopView) commitRecordedHotkey(canonical string) {
	v.mu.Lock()
	v.hotkeyRecording = false
	v.hotkeyRecordErr = ""
	v.formVoiceHotkey = canonical
	v.mu.Unlock()
	v.persistForm()
	// Ensure a suspended hotkey is always restored if persistForm returned
	// early (e.g. re-recording the exact same combo or validation failure).
	v.app.ResumeVoiceHotkey()
}

func isModifierOnlyCode(code ui.KeyCode) bool {
	switch code {
	case ui.CodeControlLeft, ui.CodeControlRight,
		ui.CodeShiftLeft, ui.CodeShiftRight,
		ui.CodeAltLeft, ui.CodeAltRight,
		ui.CodeSuperLeft, ui.CodeSuperRight,
		ui.CodeCapsLock, ui.CodeNumLock, ui.CodeScrollLock:
		return true
	}
	return false
}

func uiKeyToHotkeyToken(k ui.Key) string {
	if k >= ui.KeyA && k <= ui.KeyZ {
		return string(rune('A' + (k - ui.KeyA)))
	}
	if k >= ui.Key0 && k <= ui.Key9 {
		return string(rune('0' + (k - ui.Key0)))
	}
	if k >= ui.KeyF1 && k <= ui.KeyF12 {
		return "F" + itoaSmall(int(k-ui.KeyF1)+1)
	}
	switch k {
	case ui.KeySpace:
		return "Space"
	case ui.KeyTab:
		return "Tab"
	case ui.KeyEnter:
		return "Return"
	case ui.KeyEscape:
		return "Escape"
	case ui.KeyBackspace:
		return "Backspace"
	case ui.KeyDelete:
		return "Delete"
	case ui.KeyUp:
		return "Up"
	case ui.KeyDown:
		return "Down"
	case ui.KeyLeft:
		return "Left"
	case ui.KeyRight:
		return "Right"
	case ui.KeyComma:
		return ","
	case ui.KeyPeriod:
		return "."
	case ui.KeySlash:
		return "/"
	case ui.KeySemicolon:
		return ";"
	case ui.KeyQuote:
		return "'"
	case ui.KeyBracketLeft:
		return "["
	case ui.KeyBracketRight:
		return "]"
	case ui.KeyBackslash:
		return `\`
	case ui.KeyMinus:
		return "-"
	case ui.KeyEqual:
		return "="
	case ui.KeyBackquote:
		return "`"
	}
	return ""
}

func uiCodeToFunctionKey(code ui.KeyCode) string {
	if code >= ui.CodeF13 && code <= ui.CodeF24 {
		return "F" + itoaSmall(int(code-ui.CodeF13)+13)
	}
	return ""
}

func itoaSmall(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return string([]rune{rune('0' + n/10), rune('0' + n%10)})
}

// hotkeyFromInputEvent interprets a raw key event while the hotkey recorder is
// listening. It returns the canonical accelerator (when action == hotkeyCaptureCommit)
// and what action the recorder should take.
func hotkeyFromInputEvent(ev ui.InputEvent) (string, hotkeyCaptureAction) {
	if ev.Kind != ui.InputKeyDown || ev.Repeat {
		return "", hotkeyCaptureIgnore
	}
	if isModifierOnlyCode(ev.Code) {
		return "", hotkeyCaptureIgnore
	}
	if ev.Mods == 0 {
		if ev.Key == ui.KeyEscape || ev.PhysicalKey == ui.KeyEscape {
			return "", hotkeyCaptureCancel
		}
		if ev.Key == ui.KeyBackspace || ev.Key == ui.KeyDelete ||
			ev.PhysicalKey == ui.KeyBackspace || ev.PhysicalKey == ui.KeyDelete {
			return "", hotkeyCaptureClear
		}
	}

	mainKey := uiKeyToHotkeyToken(ev.Key)
	if mainKey == "" {
		mainKey = uiKeyToHotkeyToken(ev.PhysicalKey)
	}
	if mainKey == "" {
		mainKey = uiCodeToFunctionKey(ev.Code)
	}
	if mainKey == "" {
		return "", hotkeyCaptureIgnore
	}

	parts := make([]string, 0, 5)
	if ev.Mods&ui.Ctrl != 0 {
		parts = append(parts, "Ctrl")
	}
	if ev.Mods&ui.Alt != 0 {
		parts = append(parts, "Alt")
	}
	if ev.Mods&ui.Shift != 0 {
		parts = append(parts, "Shift")
	}
	if ev.Mods&ui.Super != 0 {
		parts = append(parts, "Cmd")
	}
	if len(parts) == 0 && !isFunctionKey(mainKey) {
		return "", hotkeyCaptureNeedModifier
	}

	parts = append(parts, mainKey)
	norm, err := NormalizeVoiceHotkey(strings.Join(parts, "+"))
	if err != nil {
		return "", hotkeyCaptureIgnore
	}
	return norm, hotkeyCaptureCommit
}

func formatKeycapToken(tok, goos string) string {
	if goos == "darwin" {
		switch tok {
		case "Ctrl":
			return "⌃"
		case "Alt":
			return "⌥"
		case "Shift":
			return "⇧"
		case "Cmd":
			return "⌘"
		case "Return":
			return "↩"
		case "Backspace":
			return "⌫"
		case "Delete":
			return "⌦"
		case "Escape":
			return "Esc"
		}
	} else {
		switch tok {
		case "Cmd":
			if goos == "windows" {
				return "Win"
			}
			return "Super"
		case "Escape":
			return "Esc"
		}
	}
	switch tok {
	case "Up":
		return "↑"
	case "Down":
		return "↓"
	case "Left":
		return "←"
	case "Right":
		return "→"
	}
	return tok
}

// voiceHotkeyKeycaps splits a canonical hotkey into platform-formatted keycap labels.
func voiceHotkeyKeycaps(acc, goos string) []string {
	norm, err := NormalizeVoiceHotkey(acc)
	if err != nil || norm == "" {
		return nil
	}
	parts := strings.Split(norm, "+")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, formatKeycapToken(p, goos))
	}
	return out
}

// heldModifierKeycaps formats currently pressed modifier keys as keycap labels.
func heldModifierKeycaps(mods ui.Modifiers, goos string) []string {
	if mods == 0 {
		return nil
	}
	out := make([]string, 0, 4)
	if mods&ui.Ctrl != 0 {
		out = append(out, formatKeycapToken("Ctrl", goos))
	}
	if mods&ui.Alt != 0 {
		out = append(out, formatKeycapToken("Alt", goos))
	}
	if mods&ui.Shift != 0 {
		out = append(out, formatKeycapToken("Shift", goos))
	}
	if mods&ui.Super != 0 {
		out = append(out, formatKeycapToken("Cmd", goos))
	}
	return out
}

func renderKeycapBadge(c *ui.Context, pal palette, label string) {
	ui.Box(c).Padding(2, 6).Radius(5).
		Background(pal.BgPrimary).Border(1, pal.Border).Children(func() {
		ui.Text(c, label).FontSize(11).Bold().TextColor(pal.PrimaryText)
	})
}

var writeClipboardText = func(text string) {
	mygo.Clipboard.WriteText(text)
}

func (v *DesktopView) renderVoiceHotkeySection(c *ui.Context, pal palette, str uiStrings) {
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		ui.Text(c, str.VoiceHotkeySection).FontSize(12).TextColor(pal.SecondaryText)

		if isVoiceHotkeySupported() {
			v.renderVoiceHotkeyRecorder(c, pal, str)
		} else {
			ui.Column(c).FillWidth().Padding(8, 10).Radius(10).Gap(8).
				Background(pal.BgSecondary).Border(1, pal.Border).Children(func() {
				ui.Text(c, str.VoiceHotkeyWaylandHint).FontSize(11).TextColor(pal.SecondaryText).Wrap()
				ui.Row(c).FillWidth().Children(func() {
					if v.button(c, pal, str.VoiceHotkeyCopyCmd, "normal") {
						writeClipboardText("airvoice trigger")
						v.ShowSettingsToast(str.VoiceHotkeyCmdCopied, "success")
					}
				})
			})
		}

		v.renderVoiceDeviceSelector(c, pal, str)
	})
}

func (v *DesktopView) renderVoiceHotkeyRecorder(c *ui.Context, pal palette, str uiStrings) {
	v.mu.Lock()
	recording := v.hotkeyRecording
	recordErr := v.hotkeyRecordErr
	hotkey := v.formVoiceHotkey
	v.mu.Unlock()

	borderColor := pal.Border
	var borderWidth float32 = 1
	if recording {
		borderColor = pal.AccentBlue
		borderWidth = 1.5
	}

	ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
		rec := ui.Row(c).Key("voice-hotkey-recorder").Grow(1).MinHeight(34).
			Padding(6, 10).Radius(8).Gap(4).AlignItems(ui.Center).
			Background(pal.BgSecondary).Border(borderWidth, borderColor).
			Cursor(ui.CursorPointer).Focusable().
			HandleInput(func(ev ui.InputEvent) bool {
				v.mu.Lock()
				isRec := v.hotkeyRecording
				v.mu.Unlock()
				if !isRec {
					return false
				}
				if ev.Kind != ui.InputKeyDown {
					return false
				}
				combo, action := hotkeyFromInputEvent(ev)
				switch action {
				case hotkeyCaptureCancel:
					v.cancelHotkeyRecording()
				case hotkeyCaptureClear:
					v.commitRecordedHotkey("")
				case hotkeyCaptureNeedModifier:
					v.mu.Lock()
					v.hotkeyRecordErr = str.VoiceHotkeyNeedMod
					v.mu.Unlock()
				case hotkeyCaptureCommit:
					v.commitRecordedHotkey(combo)
				}
				return true
			}).Children(func() {
			if recording {
				held := heldModifierKeycaps(c.Modifiers(), runtime.GOOS)
				if len(held) > 0 {
					for _, capLabel := range held {
						renderKeycapBadge(c, pal, capLabel)
					}
					ui.Text(c, "…").FontSize(12).TextColor(pal.MutedText)
				} else {
					ui.Text(c, str.VoiceHotkeyRecording).FontSize(12).TextColor(pal.AccentBlue)
				}
				return
			}
			caps := voiceHotkeyKeycaps(hotkey, runtime.GOOS)
			if len(caps) > 0 {
				for _, capLabel := range caps {
					renderKeycapBadge(c, pal, capLabel)
				}
			} else {
				ui.Text(c, str.VoiceHotkeyPlaceholder).FontSize(12).TextColor(pal.MutedText)
			}
		})

		justStarted := false
		if rec.Clicked() {
			v.startHotkeyRecording()
			rec.Focus()
			justStarted = true
		}
		if recording && !justStarted && rec.FocusLeft() {
			v.cancelHotkeyRecording()
		}

		if recording {
			if v.button(c, pal, str.VoiceHotkeyCancel, "normal") {
				v.cancelHotkeyRecording()
			}
		} else if strings.TrimSpace(hotkey) != "" {
			if v.button(c, pal, str.VoiceHotkeyClear, "normal") {
				v.commitRecordedHotkey("")
			}
		}
	})

	if recordErr != "" {
		ui.Text(c, recordErr).FontSize(11).TextColor(pal.Error).Wrap()
	} else {
		ui.Text(c, str.VoiceHotkeyHint).FontSize(11).TextColor(pal.MutedText).Wrap()
	}
}
