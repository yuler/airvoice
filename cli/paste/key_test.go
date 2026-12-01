package paste

import (
	"reflect"
	"testing"
)

func TestValidateKeyCombo_AllCanonicalKeysMappedOnAllPlatforms(t *testing.T) {
	if len(canonicalKeys) != 73 {
		t.Fatalf("expected 73 canonical keys, got %d", len(canonicalKeys))
	}

	for key := range canonicalKeys {
		combo := KeyCombo{Key: key, Modifiers: []string{"ctrl"}}
		if err := ValidateKeyCombo(combo); err != nil {
			t.Errorf("ValidateKeyCombo(%q) failed: %v", key, err)
		}
		if _, err := buildDarwinKeyScript(combo); err != nil {
			t.Errorf("buildDarwinKeyScript(%q) failed: %v", key, err)
		}
		if _, err := buildXdotoolKeyArg(combo); err != nil {
			t.Errorf("buildXdotoolKeyArg(%q) failed: %v", key, err)
		}
		if _, err := buildHyprlandKeyLua(combo); err != nil {
			t.Errorf("buildHyprlandKeyLua(%q) failed: %v", key, err)
		}
		if _, err := buildYdotoolKeyArgs(combo); err != nil {
			t.Errorf("buildYdotoolKeyArgs(%q) failed: %v", key, err)
		}
		if _, err := buildWindowsKeyEvents(combo); err != nil {
			t.Errorf("buildWindowsKeyEvents(%q) failed: %v", key, err)
		}
	}
}

func TestNormalizeKeyCombo(t *testing.T) {
	got, err := NormalizeKeyCombo(KeyCombo{
		Key:       "  C ",
		Modifiers: []string{"CMD", "shift", "cmd", " CTRL "},
	})
	if err != nil {
		t.Fatalf("NormalizeKeyCombo unexpected error: %v", err)
	}
	want := KeyCombo{
		Key:       "c",
		Modifiers: []string{"ctrl", "shift", "cmd"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("NormalizeKeyCombo: got %+v, want %+v", got, want)
	}
}

func TestValidateKeyCombo_RejectsInvalidInputs(t *testing.T) {
	cases := []KeyCombo{
		{Key: ""},
		{Key: "   "},
		{Key: "return"},
		{Key: "esc"},
		{Key: "f13"},
		{Key: "cmd"},
		{Key: "a; rm -rf /"},
		{Key: "c", Modifiers: []string{"meta"}},
		{Key: "c", Modifiers: []string{"super"}},
		{Key: "c", Modifiers: []string{""}},
		{Key: "c", Modifiers: []string{"ctrl+shift"}},
	}
	for _, tc := range cases {
		if err := ValidateKeyCombo(tc); err == nil {
			t.Errorf("ValidateKeyCombo(%+v) expected error, got nil", tc)
		}
	}
}

func TestBuildDarwinKeyScript(t *testing.T) {
	tests := []struct {
		name  string
		combo KeyCombo
		want  string
	}{
		{
			name:  "enter without modifiers",
			combo: KeyCombo{Key: "enter"},
			want:  `tell application "System Events" to key code 36`,
		},
		{
			name:  "cmd+c",
			combo: KeyCombo{Key: "c", Modifiers: []string{"cmd"}},
			want:  `tell application "System Events" to key code 8 using {command down}`,
		},
		{
			name:  "cmd+shift+z normalized order",
			combo: KeyCombo{Key: "z", Modifiers: []string{"cmd", "shift"}},
			want:  `tell application "System Events" to key code 6 using {shift down, command down}`,
		},
		{
			name:  "ctrl+alt+delete",
			combo: KeyCombo{Key: "delete", Modifiers: []string{"alt", "ctrl"}},
			want:  `tell application "System Events" to key code 117 using {control down, option down}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := buildDarwinKeyScript(tc.combo)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBuildXdotoolKeyArg(t *testing.T) {
	tests := []struct {
		combo KeyCombo
		want  string
	}{
		{KeyCombo{Key: "enter"}, "Return"},
		{KeyCombo{Key: "c", Modifiers: []string{"ctrl"}}, "ctrl+c"},
		{KeyCombo{Key: "d", Modifiers: []string{"cmd"}}, "Super_L+d"},
		{KeyCombo{Key: "v", Modifiers: []string{"shift", "ctrl"}}, "ctrl+shift+v"},
		{KeyCombo{Key: "`"}, "grave"},
		{KeyCombo{Key: "pageup"}, "Prior"},
	}
	for _, tc := range tests {
		got, err := buildXdotoolKeyArg(tc.combo)
		if err != nil {
			t.Fatalf("buildXdotoolKeyArg(%+v) error: %v", tc.combo, err)
		}
		if got != tc.want {
			t.Errorf("buildXdotoolKeyArg(%+v) = %q, want %q", tc.combo, got, tc.want)
		}
	}
}

func TestBuildHyprlandKeyLua(t *testing.T) {
	tests := []struct {
		combo KeyCombo
		want  string
	}{
		{
			combo: KeyCombo{Key: "escape"},
			want:  `hl.dsp.send_shortcut({ mods = "", key = "Escape", window = "activewindow" })`,
		},
		{
			combo: KeyCombo{Key: "c", Modifiers: []string{"ctrl", "shift"}},
			want:  `hl.dsp.send_shortcut({ mods = "CTRL,SHIFT", key = "c", window = "activewindow" })`,
		},
		{
			combo: KeyCombo{Key: "d", Modifiers: []string{"cmd"}},
			want:  `hl.dsp.send_shortcut({ mods = "SUPER", key = "d", window = "activewindow" })`,
		},
	}
	for _, tc := range tests {
		got, err := buildHyprlandKeyLua(tc.combo)
		if err != nil {
			t.Fatalf("buildHyprlandKeyLua(%+v) error: %v", tc.combo, err)
		}
		if got != tc.want {
			t.Errorf("buildHyprlandKeyLua(%+v) = %q, want %q", tc.combo, got, tc.want)
		}
	}
}

func TestBuildYdotoolKeyArgs(t *testing.T) {
	got, err := buildYdotoolKeyArgs(KeyCombo{Key: "c", Modifiers: []string{"shift", "ctrl"}})
	if err != nil {
		t.Fatalf("buildYdotoolKeyArgs error: %v", err)
	}
	want := []string{"key", "29:1", "42:1", "46:1", "46:0", "42:0", "29:0"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	gotSingle, err := buildYdotoolKeyArgs(KeyCombo{Key: "enter"})
	if err != nil {
		t.Fatalf("buildYdotoolKeyArgs(enter) error: %v", err)
	}
	wantSingle := []string{"key", "28:1", "28:0"}
	if !reflect.DeepEqual(gotSingle, wantSingle) {
		t.Errorf("got %v, want %v", gotSingle, wantSingle)
	}
}

func TestBuildWindowsKeyEvents(t *testing.T) {
	got, err := buildWindowsKeyEvents(KeyCombo{Key: "up", Modifiers: []string{"cmd", "shift"}})
	if err != nil {
		t.Fatalf("buildWindowsKeyEvents error: %v", err)
	}
	// Normalized modifier order: shift (0x10), cmd (0x5B extended)
	// Key: up (0x26 extended)
	want := []windowsKeyEvent{
		{VK: 0x10, Extended: false, KeyUp: false},
		{VK: 0x5B, Extended: true, KeyUp: false},
		{VK: 0x26, Extended: true, KeyUp: false},
		{VK: 0x26, Extended: true, KeyUp: true},
		{VK: 0x5B, Extended: true, KeyUp: true},
		{VK: 0x10, Extended: false, KeyUp: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
