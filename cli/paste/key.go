package paste

import (
	"fmt"
	"strings"
)

// KeyCombo represents a canonical key and optional modifier keys.
type KeyCombo struct {
	Key       string
	Modifiers []string
}

// KeySender sends a validated key or key combination to the active window.
type KeySender interface {
	SendKey(combo KeyCombo) error
}

var canonicalModifierOrder = []string{"ctrl", "alt", "shift", "cmd"}

var canonicalModifiers = map[string]bool{
	"cmd":   true,
	"ctrl":  true,
	"alt":   true,
	"shift": true,
}

var canonicalKeys = map[string]bool{
	// Control keys
	"enter":     true,
	"escape":    true,
	"tab":       true,
	"backspace": true,
	"delete":    true,
	"space":     true,
	"up":        true,
	"down":      true,
	"left":      true,
	"right":     true,
	"home":      true,
	"end":       true,
	"pageup":    true,
	"pagedown":  true,

	// Letters
	"a": true, "b": true, "c": true, "d": true, "e": true, "f": true,
	"g": true, "h": true, "i": true, "j": true, "k": true, "l": true,
	"m": true, "n": true, "o": true, "p": true, "q": true, "r": true,
	"s": true, "t": true, "u": true, "v": true, "w": true, "x": true,
	"y": true, "z": true,

	// Digits
	"0": true, "1": true, "2": true, "3": true, "4": true,
	"5": true, "6": true, "7": true, "8": true, "9": true,

	// Function keys
	"f1": true, "f2": true, "f3": true, "f4": true, "f5": true, "f6": true,
	"f7": true, "f8": true, "f9": true, "f10": true, "f11": true, "f12": true,

	// Symbols
	"-": true, "=": true, "[": true, "]": true, `\`: true,
	";": true, "'": true, ",": true, ".": true, "/": true, "`": true,
}

// NormalizeKeyCombo validates and normalizes a KeyCombo to lowercase canonical
// key and deduplicated modifiers in deterministic order (ctrl, alt, shift, cmd).
func NormalizeKeyCombo(combo KeyCombo) (KeyCombo, error) {
	key := strings.ToLower(strings.TrimSpace(combo.Key))
	if key == "" {
		return KeyCombo{}, fmt.Errorf("invalid key: empty key")
	}
	if !canonicalKeys[key] {
		return KeyCombo{}, fmt.Errorf("invalid key: %q", combo.Key)
	}

	seen := make(map[string]bool, len(combo.Modifiers))
	for _, rawMod := range combo.Modifiers {
		mod := strings.ToLower(strings.TrimSpace(rawMod))
		if !canonicalModifiers[mod] {
			return KeyCombo{}, fmt.Errorf("invalid modifier: %q", rawMod)
		}
		seen[mod] = true
	}

	var mods []string
	if len(seen) > 0 {
		mods = make([]string, 0, len(seen))
		for _, m := range canonicalModifierOrder {
			if seen[m] {
				mods = append(mods, m)
			}
		}
	}

	return KeyCombo{Key: key, Modifiers: mods}, nil
}

// ValidateKeyCombo checks that combo.Key and combo.Modifiers belong to the
// canonical key vocabulary.
func ValidateKeyCombo(combo KeyCombo) error {
	_, err := NormalizeKeyCombo(combo)
	return err
}
