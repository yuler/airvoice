package main

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestIsLinuxWaylandEnv(t *testing.T) {
	cases := []struct {
		name string
		goos string
		env  map[string]string
		want bool
	}{
		{
			name: "linux wayland by XDG_SESSION_TYPE",
			goos: "linux",
			env:  map[string]string{"XDG_SESSION_TYPE": "wayland"},
			want: true,
		},
		{
			name: "linux wayland by WAYLAND_DISPLAY",
			goos: "linux",
			env:  map[string]string{"WAYLAND_DISPLAY": "wayland-1"},
			want: true,
		},
		{
			name: "linux x11",
			goos: "linux",
			env:  map[string]string{"XDG_SESSION_TYPE": "x11", "DISPLAY": ":0"},
			want: false,
		},
		{
			name: "darwin ignores wayland env",
			goos: "darwin",
			env:  map[string]string{"WAYLAND_DISPLAY": "wayland-0"},
			want: false,
		},
		{
			name: "windows ignores wayland env",
			goos: "windows",
			env:  map[string]string{"XDG_SESSION_TYPE": "wayland"},
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := isLinuxWaylandEnv(tc.goos, func(k string) string { return tc.env[k] })
			if got != tc.want {
				t.Fatalf("isLinuxWaylandEnv(%q) = %v, want %v", tc.goos, got, tc.want)
			}
		})
	}
}

func TestHotkeyFromInputEvent(t *testing.T) {
	cases := []struct {
		name       string
		ev         ui.InputEvent
		wantCombo  string
		wantAction hotkeyCaptureAction
	}{
		{
			name:       "ctrl shift a",
			ev:         ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyA, Mods: ui.Ctrl | ui.Shift},
			wantCombo:  "Ctrl+Shift+A",
			wantAction: hotkeyCaptureCommit,
		},
		{
			name:       "alt space",
			ev:         ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeySpace, Mods: ui.Alt},
			wantCombo:  "Alt+Space",
			wantAction: hotkeyCaptureCommit,
		},
		{
			name:       "standalone F8",
			ev:         ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyF8},
			wantCombo:  "F8",
			wantAction: hotkeyCaptureCommit,
		},
		{
			name:       "standalone F15 via code",
			ev:         ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyUnknown, Code: ui.CodeF15},
			wantCombo:  "F15",
			wantAction: hotkeyCaptureCommit,
		},
		{
			name:       "physical key fallback on non-latin layout",
			ev:         ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyUnknown, PhysicalKey: ui.KeyV, Mods: ui.Super | ui.Shift},
			wantCombo:  "Shift+Cmd+V",
			wantAction: hotkeyCaptureCommit,
		},
		{
			name:       "plain letter requires modifier",
			ev:         ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyA},
			wantCombo:  "",
			wantAction: hotkeyCaptureNeedModifier,
		},
		{
			name:       "escape cancels",
			ev:         ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyEscape},
			wantCombo:  "",
			wantAction: hotkeyCaptureCancel,
		},
		{
			name:       "backspace clears",
			ev:         ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyBackspace},
			wantCombo:  "",
			wantAction: hotkeyCaptureClear,
		},
		{
			name:       "delete clears",
			ev:         ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyDelete},
			wantCombo:  "",
			wantAction: hotkeyCaptureClear,
		},
		{
			name:       "modifier only ignored",
			ev:         ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyUnknown, Code: ui.CodeControlLeft, Mods: ui.Ctrl},
			wantCombo:  "",
			wantAction: hotkeyCaptureIgnore,
		},
		{
			name:       "repeat ignored",
			ev:         ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyA, Mods: ui.Ctrl, Repeat: true},
			wantCombo:  "",
			wantAction: hotkeyCaptureIgnore,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotCombo, gotAction := hotkeyFromInputEvent(tc.ev)
			if gotAction != tc.wantAction || gotCombo != tc.wantCombo {
				t.Fatalf("got (%q, %v), want (%q, %v)", gotCombo, gotAction, tc.wantCombo, tc.wantAction)
			}
		})
	}
}

func TestVoiceHotkeyKeycaps(t *testing.T) {
	if got := voiceHotkeyKeycaps("Ctrl+Alt+Shift+Cmd+Space", "darwin"); !slices.Equal(got, []string{"⌃", "⌥", "⇧", "⌘", "Space"}) {
		t.Fatalf("darwin keycaps = %v", got)
	}
	if got := voiceHotkeyKeycaps("Ctrl+Shift+Cmd+A", "linux"); !slices.Equal(got, []string{"Ctrl", "Shift", "Super", "A"}) {
		t.Fatalf("linux keycaps = %v", got)
	}
	if got := voiceHotkeyKeycaps("Ctrl+Cmd+A", "windows"); !slices.Equal(got, []string{"Ctrl", "Win", "A"}) {
		t.Fatalf("windows keycaps = %v", got)
	}
	if got := heldModifierKeycaps(ui.Ctrl|ui.Shift, "linux"); !slices.Equal(got, []string{"Ctrl", "Shift"}) {
		t.Fatalf("held linux mods = %v", got)
	}
	if got := heldModifierKeycaps(ui.Alt|ui.Super, "darwin"); !slices.Equal(got, []string{"⌥", "⌘"}) {
		t.Fatalf("held darwin mods = %v", got)
	}
}

func TestVoiceHotkeyManagerSuspendAndResume(t *testing.T) {
	backend := &fakeHotkeyBackend{}
	mgr := newVoiceHotkeyManager(backend)

	if err := mgr.Apply("Ctrl+Shift+A", func() {}); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if !backend.registered["Ctrl+Shift+A"] {
		t.Fatal("expected Ctrl+Shift+A registered")
	}

	mgr.Suspend()
	if backend.registered["Ctrl+Shift+A"] {
		t.Fatal("expected Ctrl+Shift+A unregistered while suspended")
	}
	if mgr.Current() != "Ctrl+Shift+A" {
		t.Fatalf("expected Current to retain Ctrl+Shift+A while suspended, got %q", mgr.Current())
	}

	// Re-applying the exact same shortcut while suspended must re-register it.
	if err := mgr.Apply("Ctrl+Shift+A", func() {}); err != nil {
		t.Fatalf("Apply same while suspended: %v", err)
	}
	if !backend.registered["Ctrl+Shift+A"] {
		t.Fatal("expected Ctrl+Shift+A re-registered")
	}

	// Suspend then Resume restores it.
	mgr.Suspend()
	if backend.registered["Ctrl+Shift+A"] {
		t.Fatal("expected unregistered after second Suspend")
	}
	mgr.Resume(func() {})
	if !backend.registered["Ctrl+Shift+A"] {
		t.Fatal("expected re-registered after Resume")
	}
}

func TestHotkeyRecorderFlowWithTester(t *testing.T) {
	origSupported := isVoiceHotkeySupported
	isVoiceHotkeySupported = func() bool { return true }
	t.Cleanup(func() { isVoiceHotkeySupported = origSupported })

	app := newTestApp(t)
	backend := &fakeHotkeyBackend{}
	app.voiceHotkey = newVoiceHotkeyManager(backend)
	if err := app.voiceHotkey.Apply("Alt+Space", app.onVoiceHotkeyPressed); err != nil {
		t.Fatalf("initial Apply: %v", err)
	}
	s := app.GetSettings()
	s.VoiceHotkey = "Alt+Space"
	if err := app.SaveSettings(s); err != nil {
		t.Fatalf("initial SaveSettings: %v", err)
	}

	v := NewDesktopView(app, "0.7.0")
	v.mu.Lock()
	v.settingsOpen = true
	v.lang = "en-US"
	v.mu.Unlock()

	tester := ui.NewTester(v.RenderSettings, 320, 960)

	// 1. Start recording via click on the keycap label ("Alt" or "Option") -> suspends active hotkey.
	clickLabel := voiceHotkeyKeycaps("Alt+Space", "linux")[0]
	if err := tester.Click(clickLabel); err != nil {
		// On darwin tests, keycap is "⌥".
		if err2 := tester.Click("⌥"); err2 != nil {
			t.Fatalf("click recorder failed: %v / %v", err, err2)
		}
	}
	if !v.hotkeyRecording {
		t.Fatal("expected hotkeyRecording=true after clicking recorder")
	}
	if backend.registered["Alt+Space"] {
		t.Fatal("expected active hotkey suspended while recording")
	}

	// 2. Pressing a plain letter stays in recording mode and sets inline error.
	tester.Key(0, ui.KeyA)
	if !v.hotkeyRecording {
		t.Fatal("expected recorder to stay active after plain letter")
	}
	if v.hotkeyRecordErr == "" {
		t.Fatal("expected inline modifier error after plain letter")
	}

	// 3. Pressing Escape cancels recording, restores hotkey, and keeps Settings open.
	tester.Key(0, ui.KeyEscape)
	if v.hotkeyRecording {
		t.Fatal("expected Escape to exit recording mode")
	}
	if !v.settingsOpen {
		t.Fatal("expected Escape while recording not to close Settings")
	}
	if !backend.registered["Alt+Space"] {
		t.Fatal("expected Escape to resume previous hotkey")
	}

	// 4. Record a new combo: Ctrl+Shift+A.
	if err := tester.Click(clickLabel); err != nil {
		if err2 := tester.Click("⌥"); err2 != nil {
			t.Fatalf("second click recorder failed: %v / %v", err, err2)
		}
	}
	tester.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	if v.hotkeyRecording {
		t.Fatal("expected valid combo to finish recording")
	}
	if got := app.GetSettings().VoiceHotkey; got != "Ctrl+Shift+A" {
		t.Fatalf("persisted VoiceHotkey = %q, want Ctrl+Shift+A", got)
	}
	if !backend.registered["Ctrl+Shift+A"] || backend.registered["Alt+Space"] {
		t.Fatalf("unexpected backend state: %v", backend.registered)
	}

	// 5. Re-recording the exact same combo still resumes the suspended hotkey.
	if err := tester.Click("Ctrl"); err != nil {
		if err2 := tester.Click("⌃"); err2 != nil {
			t.Fatalf("click Ctrl keycap failed: %v / %v", err, err2)
		}
	}
	tester.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	if v.hotkeyRecording {
		t.Fatal("expected re-recording same combo to finish")
	}
	if !backend.registered["Ctrl+Shift+A"] {
		t.Fatal("expected Ctrl+Shift+A to remain registered after re-recording same combo")
	}

	// 6. Backspace while recording clears the shortcut.
	if err := tester.Click("Ctrl"); err != nil {
		if err2 := tester.Click("⌃"); err2 != nil {
			t.Fatalf("click Ctrl keycap for clear failed: %v / %v", err, err2)
		}
	}
	tester.Key(0, ui.KeyBackspace)
	if got := app.GetSettings().VoiceHotkey; got != "" {
		t.Fatalf("expected cleared VoiceHotkey, got %q", got)
	}
	if len(backend.registered) != 0 {
		t.Fatalf("expected all hotkeys unregistered, got %v", backend.registered)
	}
}

func TestWaylandHidesRecorderAndShowsTriggerTip(t *testing.T) {
	origSupported := isVoiceHotkeySupported
	isVoiceHotkeySupported = func() bool { return false }
	t.Cleanup(func() { isVoiceHotkeySupported = origSupported })

	var copied string
	origCopy := writeClipboardText
	writeClipboardText = func(text string) { copied = text }
	t.Cleanup(func() { writeClipboardText = origCopy })

	app := newTestApp(t)
	v := NewDesktopView(app, "0.7.0")
	v.mu.Lock()
	v.settingsOpen = true
	v.lang = "en-US"
	v.mu.Unlock()

	tester := ui.NewTester(v.RenderSettings, 320, 960)

	// Recorder placeholder should not be rendered on Wayland.
	if err := tester.Click("Click to record shortcut"); err == nil {
		t.Fatal("expected hotkey recorder to be hidden on Wayland")
	}
	// Copy button for `airvoice trigger` should be present and copy the CLI command.
	if err := tester.Click("Copy airvoice trigger"); err != nil {
		t.Fatalf("expected Wayland tip copy button, got error: %v", err)
	}
	if copied != "airvoice trigger" {
		t.Fatalf("copied = %q, want %q", copied, "airvoice trigger")
	}
}

func TestToggleRelayWhileRecordingResumesHotkey(t *testing.T) {
	origSupported := isVoiceHotkeySupported
	isVoiceHotkeySupported = func() bool { return true }
	t.Cleanup(func() { isVoiceHotkeySupported = origSupported })

	app := newTestApp(t)
	backend := &fakeHotkeyBackend{}
	app.voiceHotkey = newVoiceHotkeyManager(backend)
	if err := app.voiceHotkey.Apply("Alt+Space", app.onVoiceHotkeyPressed); err != nil {
		t.Fatalf("initial Apply: %v", err)
	}
	s := app.GetSettings()
	s.VoiceHotkey = "Alt+Space"
	if err := app.SaveSettings(s); err != nil {
		t.Fatalf("initial SaveSettings: %v", err)
	}

	v := NewDesktopView(app, "0.7.0")
	v.mu.Lock()
	v.settingsOpen = true
	v.lang = "en-US"
	v.mu.Unlock()

	v.startHotkeyRecording()
	if !v.hotkeyRecording {
		t.Fatal("expected hotkeyRecording=true")
	}
	if backend.registered["Alt+Space"] {
		t.Fatal("expected active hotkey suspended while recording")
	}

	// The Relay switch stays visible while Settings is open and syncs the form
	// under the view mutex. That path must still resume the suspended hotkey.
	v.toggleRelay(true)
	if v.hotkeyRecording {
		t.Fatal("expected recording to stop after toggleRelay syncs settings")
	}
	if !backend.registered["Alt+Space"] {
		t.Fatal("expected Alt+Space to be re-registered after toggleRelay")
	}
	if got := app.GetSettings().VoiceHotkey; got != "Alt+Space" {
		t.Fatalf("VoiceHotkey = %q, want Alt+Space", got)
	}
}

func TestPersistFormWhileRecordingResumesHotkey(t *testing.T) {
	origSupported := isVoiceHotkeySupported
	isVoiceHotkeySupported = func() bool { return true }
	t.Cleanup(func() { isVoiceHotkeySupported = origSupported })

	app := newTestApp(t)
	backend := &fakeHotkeyBackend{}
	app.voiceHotkey = newVoiceHotkeyManager(backend)
	if err := app.voiceHotkey.Apply("Alt+Space", app.onVoiceHotkeyPressed); err != nil {
		t.Fatalf("initial Apply: %v", err)
	}
	s := app.GetSettings()
	s.VoiceHotkey = "Alt+Space"
	if err := app.SaveSettings(s); err != nil {
		t.Fatalf("initial SaveSettings: %v", err)
	}

	v := NewDesktopView(app, "0.7.0")
	v.mu.Lock()
	v.settingsOpen = true
	v.lang = "en-US"
	v.mu.Unlock()

	v.startHotkeyRecording()
	if !v.hotkeyRecording {
		t.Fatal("expected hotkeyRecording=true")
	}
	if backend.registered["Alt+Space"] {
		t.Fatal("expected active hotkey suspended while recording")
	}

	// Language (and other in-Settings persist paths) must abort recording and
	// leave the global hotkey registered, not leave UI capturing while live.
	v.applyLanguage("zh-CN")
	if v.hotkeyRecording {
		t.Fatal("expected recording to stop after applyLanguage persistForm")
	}
	if v.hotkeyRecordErr != "" {
		t.Fatalf("expected record error cleared, got %q", v.hotkeyRecordErr)
	}
	if !backend.registered["Alt+Space"] {
		t.Fatal("expected Alt+Space to be re-registered after persistForm")
	}
	if got := app.GetSettings().VoiceHotkey; got != "Alt+Space" {
		t.Fatalf("VoiceHotkey = %q, want Alt+Space", got)
	}
	if got := app.GetSettings().Language; got != "zh-CN" {
		t.Fatalf("Language = %q, want zh-CN", got)
	}
}
