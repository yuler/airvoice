package main

import (
	"fmt"
	"strings"
	"sync"
)

type hotkeyBackend interface {
	Register(accelerator string, fn func()) error
	Unregister(accelerator string)
}

// isVoiceHotkeySupported is a package-level hook so tests can simulate
// Wayland vs X11/macOS/Windows environments deterministically.
var isVoiceHotkeySupported = voiceHotkeySupported

// VoiceHotkeyManager manages registration of the single optional global
// shortcut for triggering mobile voice input.
type VoiceHotkeyManager struct {
	mu        sync.Mutex
	backend   hotkeyBackend
	active    string
	suspended bool
}

func newVoiceHotkeyManager(backend hotkeyBackend) *VoiceHotkeyManager {
	if backend == nil {
		backend = defaultHotkeyBackend()
	}
	return &VoiceHotkeyManager{backend: backend}
}

// Apply updates the active global hotkey. Empty shortcut disables it.
// If registering the new shortcut fails, the previous shortcut is restored.
func (m *VoiceHotkeyManager) Apply(shortcut string, onTrigger func()) error {
	norm, err := NormalizeVoiceHotkey(shortcut)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if !isVoiceHotkeySupported() && m.backend == nil {
		m.active = ""
		m.suspended = false
		return nil
	}
	if m.active == norm && !m.suspended {
		return nil
	}

	prev := m.active
	wasSuspended := m.suspended
	m.suspended = false

	if prev != "" && !wasSuspended && m.backend != nil {
		m.backend.Unregister(prev)
	}
	m.active = ""

	if norm == "" || m.backend == nil {
		return nil
	}
	if err := m.backend.Register(norm, onTrigger); err != nil {
		if prev != "" {
			if restoreErr := m.backend.Register(prev, onTrigger); restoreErr == nil {
				m.active = prev
			}
		}
		return fmt.Errorf("hotkey %q unavailable: %w", norm, err)
	}
	m.active = norm
	return nil
}

// Suspend temporarily unregisters the active global hotkey without forgetting
// it, so an in-app hotkey recorder can capture the same combo without firing it.
func (m *VoiceHotkeyManager) Suspend() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.suspended || m.active == "" || m.backend == nil {
		return
	}
	m.backend.Unregister(m.active)
	m.suspended = true
}

// Resume re-registers a suspended global hotkey.
func (m *VoiceHotkeyManager) Resume(onTrigger func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.suspended {
		return
	}
	m.suspended = false
	if m.active == "" || m.backend == nil {
		return
	}
	if err := m.backend.Register(m.active, onTrigger); err != nil {
		m.active = ""
	}
}

// Clear unregisters any active global hotkey.
func (m *VoiceHotkeyManager) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.active != "" && !m.suspended && m.backend != nil {
		m.backend.Unregister(m.active)
	}
	m.active = ""
	m.suspended = false
}

// Current returns the currently registered canonical hotkey, or "".
func (m *VoiceHotkeyManager) Current() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.active
}

// NormalizeVoiceHotkey validates and canonicalizes a global hotkey string into
// MyGo's accelerator syntax (e.g. "Alt+Space", "Cmd+Shift+V", "F8").
// An empty string is valid and means disabled.
func NormalizeVoiceHotkey(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}

	parts := strings.Split(trimmed, "+")
	var (
		hasCtrl  bool
		hasAlt   bool
		hasShift bool
		hasCmd   bool
		key      string
	)

	for _, part := range parts {
		tok := strings.TrimSpace(part)
		if tok == "" {
			return "", fmt.Errorf("invalid hotkey %q", raw)
		}
		switch strings.ToLower(tok) {
		case "ctrl", "control":
			hasCtrl = true
		case "alt", "option", "opt", "⌥":
			hasAlt = true
		case "shift", "⇧":
			hasShift = true
		case "cmd", "command", "meta", "super", "win", "⌘":
			hasCmd = true
		default:
			if key != "" {
				return "", fmt.Errorf("hotkey %q must have a single main key", raw)
			}
			normKey, ok := normalizeHotkeyMainKey(tok)
			if !ok {
				return "", fmt.Errorf("unsupported hotkey key %q", tok)
			}
			key = normKey
		}
	}

	if key == "" {
		return "", fmt.Errorf("hotkey %q is missing a main key", raw)
	}

	hasMod := hasCtrl || hasAlt || hasShift || hasCmd
	if !hasMod && !isFunctionKey(key) {
		return "", fmt.Errorf("hotkey %q requires a modifier (e.g. Alt+Space)", raw)
	}

	out := make([]string, 0, 5)
	if hasCtrl {
		out = append(out, "Ctrl")
	}
	if hasAlt {
		out = append(out, "Alt")
	}
	if hasShift {
		out = append(out, "Shift")
	}
	if hasCmd {
		out = append(out, "Cmd")
	}
	out = append(out, key)
	return strings.Join(out, "+"), nil
}

func normalizeHotkeyMainKey(tok string) (string, bool) {
	lower := strings.ToLower(tok)
	switch lower {
	case "space", "spacebar":
		return "Space", true
	case "tab":
		return "Tab", true
	case "enter", "return":
		return "Return", true
	case "esc", "escape":
		return "Escape", true
	case "backspace":
		return "Backspace", true
	case "delete", "del":
		return "Delete", true
	case "up":
		return "Up", true
	case "down":
		return "Down", true
	case "left":
		return "Left", true
	case "right":
		return "Right", true
	}
	if len(tok) == 1 {
		ch := tok[0]
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') {
			return strings.ToUpper(tok), true
		}
		if ch >= '0' && ch <= '9' {
			return tok, true
		}
		switch ch {
		case ',', '.', '/', ';', '\'', '[', ']', '\\', '-', '=', '`':
			return tok, true
		}
	}
	if isFunctionKey(strings.ToUpper(tok)) {
		return strings.ToUpper(tok), true
	}
	return "", false
}

func isFunctionKey(upper string) bool {
	if len(upper) < 2 || len(upper) > 3 || upper[0] != 'F' {
		return false
	}
	num := 0
	for i := 1; i < len(upper); i++ {
		if upper[i] < '0' || upper[i] > '9' {
			return false
		}
		num = num*10 + int(upper[i]-'0')
	}
	return num >= 1 && num <= 24
}

// FormatVoiceHotkeyDisplay formats a canonical hotkey for display on the given OS.
func FormatVoiceHotkeyDisplay(acc, goos string) string {
	if strings.TrimSpace(acc) == "" {
		return ""
	}
	if goos == "darwin" {
		parts := strings.Split(acc, "+")
		for i, p := range parts {
			switch p {
			case "Alt":
				parts[i] = "Option"
			case "Cmd":
				parts[i] = "Cmd"
			}
		}
		return strings.Join(parts, "+")
	}
	return acc
}
