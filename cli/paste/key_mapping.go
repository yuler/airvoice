package paste

import (
	"fmt"
	"strings"
)

// macOS ANSI virtual key codes (<Carbon/Events.h> kVK_*).
var darwinKeyCodes = map[string]int{
	// Letters
	"a": 0x00, "s": 0x01, "d": 0x02, "f": 0x03, "h": 0x04, "g": 0x05,
	"z": 0x06, "x": 0x07, "c": 0x08, "v": 0x09, "b": 0x0B, "q": 0x0C,
	"w": 0x0D, "e": 0x0E, "r": 0x0F, "y": 0x10, "t": 0x11, "o": 0x1F,
	"u": 0x20, "i": 0x22, "p": 0x23, "l": 0x25, "j": 0x26, "k": 0x28,
	"n": 0x2D, "m": 0x2E,

	// Digits
	"1": 0x12, "2": 0x13, "3": 0x14, "4": 0x15, "6": 0x16,
	"5": 0x17, "9": 0x19, "7": 0x1A, "8": 0x1C, "0": 0x1D,

	// Symbols
	"=": 0x18, "-": 0x1B, "]": 0x1E, "[": 0x21, "'": 0x27,
	";": 0x29, `\`: 0x2A, ",": 0x2B, "/": 0x2C, ".": 0x2F, "`": 0x32,

	// Control
	"enter": 0x24, "tab": 0x30, "space": 0x31, "backspace": 0x33,
	"escape": 0x35, "home": 0x73, "pageup": 0x74, "delete": 0x75,
	"end": 0x77, "pagedown": 0x79, "left": 0x7B, "right": 0x7C,
	"down": 0x7D, "up": 0x7E,

	// Function
	"f1": 0x7A, "f2": 0x78, "f3": 0x63, "f4": 0x76, "f5": 0x60, "f6": 0x61,
	"f7": 0x62, "f8": 0x64, "f9": 0x65, "f10": 0x6D, "f11": 0x67, "f12": 0x6F,
}

var darwinModifiers = map[string]string{
	"cmd":   "command down",
	"ctrl":  "control down",
	"alt":   "option down",
	"shift": "shift down",
}

func buildDarwinKeyScript(combo KeyCombo) (string, error) {
	norm, err := NormalizeKeyCombo(combo)
	if err != nil {
		return "", err
	}
	vk, ok := darwinKeyCodes[norm.Key]
	if !ok {
		return "", fmt.Errorf("unmapped darwin key: %q", norm.Key)
	}
	if len(norm.Modifiers) == 0 {
		return fmt.Sprintf(`tell application "System Events" to key code %d`, vk), nil
	}
	mods := make([]string, 0, len(norm.Modifiers))
	for _, m := range norm.Modifiers {
		mods = append(mods, darwinModifiers[m])
	}
	return fmt.Sprintf(`tell application "System Events" to key code %d using {%s}`, vk, strings.Join(mods, ", ")), nil
}

// X11 / XKB keysym names for xdotool and Hyprland send_shortcut.
var x11KeySyms = map[string]string{
	"enter": "Return", "escape": "Escape", "tab": "Tab",
	"backspace": "BackSpace", "delete": "Delete", "space": "space",
	"up": "Up", "down": "Down", "left": "Left", "right": "Right",
	"home": "Home", "end": "End", "pageup": "Prior", "pagedown": "Next",
	"f1": "F1", "f2": "F2", "f3": "F3", "f4": "F4", "f5": "F5", "f6": "F6",
	"f7": "F7", "f8": "F8", "f9": "F9", "f10": "F10", "f11": "F11", "f12": "F12",
	"-": "minus", "=": "equal", "[": "bracketleft", "]": "bracketright",
	`\`: "backslash", ";": "semicolon", "'": "apostrophe", ",": "comma",
	".": "period", "/": "slash", "`": "grave",
}

func x11KeySym(canonicalKey string) string {
	if sym, ok := x11KeySyms[canonicalKey]; ok {
		return sym
	}
	return canonicalKey
}

var xdotoolModifiers = map[string]string{
	"cmd":   "Super_L",
	"ctrl":  "ctrl",
	"alt":   "alt",
	"shift": "shift",
}

func buildXdotoolKeyArg(combo KeyCombo) (string, error) {
	norm, err := NormalizeKeyCombo(combo)
	if err != nil {
		return "", err
	}
	parts := make([]string, 0, len(norm.Modifiers)+1)
	for _, m := range norm.Modifiers {
		parts = append(parts, xdotoolModifiers[m])
	}
	parts = append(parts, x11KeySym(norm.Key))
	return strings.Join(parts, "+"), nil
}

var hyprlandModifiers = map[string]string{
	"cmd":   "SUPER",
	"ctrl":  "CTRL",
	"alt":   "ALT",
	"shift": "SHIFT",
}

func buildHyprlandKeyLua(combo KeyCombo) (string, error) {
	norm, err := NormalizeKeyCombo(combo)
	if err != nil {
		return "", err
	}
	mods := make([]string, 0, len(norm.Modifiers))
	for _, m := range norm.Modifiers {
		mods = append(mods, hyprlandModifiers[m])
	}
	return fmt.Sprintf(
		`hl.dsp.send_shortcut({ mods = "%s", key = "%s", window = "activewindow" })`,
		strings.Join(mods, ","),
		x11KeySym(norm.Key),
	), nil
}

// Linux evdev keycodes (<linux/input-event-codes.h>) for ydotool.
var evdevModifierCodes = map[string]int{
	"cmd":   125, // KEY_LEFTMETA
	"ctrl":  29,  // KEY_LEFTCTRL
	"alt":   56,  // KEY_LEFTALT
	"shift": 42,  // KEY_LEFTSHIFT
}

var evdevKeyCodes = map[string]int{
	// Control
	"escape": 1, "backspace": 14, "tab": 15, "enter": 28, "space": 57,
	"home": 102, "up": 103, "pageup": 104, "left": 105, "right": 106,
	"end": 107, "down": 108, "pagedown": 109, "delete": 111,

	// Digits
	"1": 2, "2": 3, "3": 4, "4": 5, "5": 6,
	"6": 7, "7": 8, "8": 9, "9": 10, "0": 11,

	// Symbols
	"-": 12, "=": 13, "[": 26, "]": 27, ";": 39,
	"'": 40, "`": 41, `\`: 43, ",": 51, ".": 52, "/": 53,

	// Letters
	"q": 16, "w": 17, "e": 18, "r": 19, "t": 20, "y": 21, "u": 22, "i": 23, "o": 24, "p": 25,
	"a": 30, "s": 31, "d": 32, "f": 33, "g": 34, "h": 35, "j": 36, "k": 37, "l": 38,
	"z": 44, "x": 45, "c": 46, "v": 47, "b": 48, "n": 49, "m": 50,

	// Function
	"f1": 59, "f2": 60, "f3": 61, "f4": 62, "f5": 63, "f6": 64,
	"f7": 65, "f8": 66, "f9": 67, "f10": 68, "f11": 87, "f12": 88,
}

func buildYdotoolKeyArgs(combo KeyCombo) ([]string, error) {
	norm, err := NormalizeKeyCombo(combo)
	if err != nil {
		return nil, err
	}
	keyCode, ok := evdevKeyCodes[norm.Key]
	if !ok {
		return nil, fmt.Errorf("unmapped evdev key: %q", norm.Key)
	}
	args := make([]string, 0, len(norm.Modifiers)*2+3)
	args = append(args, "key")
	for _, m := range norm.Modifiers {
		args = append(args, fmt.Sprintf("%d:1", evdevModifierCodes[m]))
	}
	args = append(args, fmt.Sprintf("%d:1", keyCode), fmt.Sprintf("%d:0", keyCode))
	for i := len(norm.Modifiers) - 1; i >= 0; i-- {
		args = append(args, fmt.Sprintf("%d:0", evdevModifierCodes[norm.Modifiers[i]]))
	}
	return args, nil
}

// Win32 virtual key mapping for SendInput.
type windowsVK struct {
	vk       uint16
	extended bool
}

type windowsKeyEvent struct {
	VK       uint16
	Extended bool
	KeyUp    bool
}

var windowsModifierVKs = map[string]windowsVK{
	"cmd":   {vk: 0x5B, extended: true}, // VK_LWIN
	"ctrl":  {vk: 0x11},                 // VK_CONTROL
	"alt":   {vk: 0x12},                 // VK_MENU
	"shift": {vk: 0x10},                 // VK_SHIFT
}

var windowsKeyVKs = map[string]windowsVK{
	// Control
	"backspace": {vk: 0x08},
	"tab":       {vk: 0x09},
	"enter":     {vk: 0x0D},
	"escape":    {vk: 0x1B},
	"space":     {vk: 0x20},
	"pageup":    {vk: 0x21, extended: true},
	"pagedown":  {vk: 0x22, extended: true},
	"end":       {vk: 0x23, extended: true},
	"home":      {vk: 0x24, extended: true},
	"left":      {vk: 0x25, extended: true},
	"up":        {vk: 0x26, extended: true},
	"right":     {vk: 0x27, extended: true},
	"down":      {vk: 0x28, extended: true},
	"delete":    {vk: 0x2E, extended: true},

	// Digits
	"0": {vk: 0x30}, "1": {vk: 0x31}, "2": {vk: 0x32}, "3": {vk: 0x33}, "4": {vk: 0x34},
	"5": {vk: 0x35}, "6": {vk: 0x36}, "7": {vk: 0x37}, "8": {vk: 0x38}, "9": {vk: 0x39},

	// Letters
	"a": {vk: 0x41}, "b": {vk: 0x42}, "c": {vk: 0x43}, "d": {vk: 0x44}, "e": {vk: 0x45},
	"f": {vk: 0x46}, "g": {vk: 0x47}, "h": {vk: 0x48}, "i": {vk: 0x49}, "j": {vk: 0x4A},
	"k": {vk: 0x4B}, "l": {vk: 0x4C}, "m": {vk: 0x4D}, "n": {vk: 0x4E}, "o": {vk: 0x4F},
	"p": {vk: 0x50}, "q": {vk: 0x51}, "r": {vk: 0x52}, "s": {vk: 0x53}, "t": {vk: 0x54},
	"u": {vk: 0x55}, "v": {vk: 0x56}, "w": {vk: 0x57}, "x": {vk: 0x58}, "y": {vk: 0x59},
	"z": {vk: 0x5A},

	// Function
	"f1": {vk: 0x70}, "f2": {vk: 0x71}, "f3": {vk: 0x72}, "f4": {vk: 0x73},
	"f5": {vk: 0x74}, "f6": {vk: 0x75}, "f7": {vk: 0x76}, "f8": {vk: 0x77},
	"f9": {vk: 0x78}, "f10": {vk: 0x79}, "f11": {vk: 0x7A}, "f12": {vk: 0x7B},

	// Symbols (US OEM)
	";": {vk: 0xBA}, "=": {vk: 0xBB}, ",": {vk: 0xBC}, "-": {vk: 0xBD},
	".": {vk: 0xBE}, "/": {vk: 0xBF}, "`": {vk: 0xC0}, "[": {vk: 0xDB},
	`\`: {vk: 0xDC}, "]": {vk: 0xDD}, "'": {vk: 0xDE},
}

func buildWindowsKeyEvents(combo KeyCombo) ([]windowsKeyEvent, error) {
	norm, err := NormalizeKeyCombo(combo)
	if err != nil {
		return nil, err
	}
	keyInfo, ok := windowsKeyVKs[norm.Key]
	if !ok {
		return nil, fmt.Errorf("unmapped windows key: %q", norm.Key)
	}
	events := make([]windowsKeyEvent, 0, len(norm.Modifiers)*2+2)
	for _, m := range norm.Modifiers {
		mod := windowsModifierVKs[m]
		events = append(events, windowsKeyEvent{VK: mod.vk, Extended: mod.extended})
	}
	events = append(events,
		windowsKeyEvent{VK: keyInfo.vk, Extended: keyInfo.extended},
		windowsKeyEvent{VK: keyInfo.vk, Extended: keyInfo.extended, KeyUp: true},
	)
	for i := len(norm.Modifiers) - 1; i >= 0; i-- {
		mod := windowsModifierVKs[norm.Modifiers[i]]
		events = append(events, windowsKeyEvent{VK: mod.vk, Extended: mod.extended, KeyUp: true})
	}
	return events, nil
}
