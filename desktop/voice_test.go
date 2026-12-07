package main

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/protocol"
	"github.com/yuler/airvoice/cli/server"
)

func TestNormalizeVoiceHotkey(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"", "", false},
		{"  ", "", false},
		{"Option+Space", "Alt+Space", false},
		{"alt+space", "Alt+Space", false},
		{"Cmd+Shift+v", "Shift+Cmd+V", false},
		{"Ctrl+Alt+Shift+Space", "Ctrl+Alt+Shift+Space", false},
		{"F8", "F8", false},
		{"Space", "", true},
		{"a", "", true},
		{"Alt+", "", true},
		{"Alt+Ctrl", "", true},
	}
	for _, tc := range cases {
		got, err := NormalizeVoiceHotkey(tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("NormalizeVoiceHotkey(%q) err=%v, wantErr=%v", tc.in, err, tc.wantErr)
			continue
		}
		if got != tc.want {
			t.Errorf("NormalizeVoiceHotkey(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFormatVoiceHotkeyDisplay(t *testing.T) {
	if got := FormatVoiceHotkeyDisplay("Alt+Space", "darwin"); got != "Option+Space" {
		t.Errorf("darwin display: got %q, want Option+Space", got)
	}
	if got := FormatVoiceHotkeyDisplay("Alt+Space", "windows"); got != "Alt+Space" {
		t.Errorf("windows display: got %q, want Alt+Space", got)
	}
}

type fakeHotkeyBackend struct {
	registered map[string]bool
	failOn     string
}

func (f *fakeHotkeyBackend) Register(acc string, _ func()) error {
	if acc == f.failOn {
		return errors.New("already in use")
	}
	if f.registered == nil {
		f.registered = make(map[string]bool)
	}
	f.registered[acc] = true
	return nil
}

func (f *fakeHotkeyBackend) Unregister(acc string) {
	delete(f.registered, acc)
}

func TestVoiceHotkeyManager(t *testing.T) {
	backend := &fakeHotkeyBackend{failOn: "Cmd+Space"}
	mgr := newVoiceHotkeyManager(backend)

	if err := mgr.Apply("Option+Space", func() {}); err != nil {
		t.Fatalf("Apply Option+Space: %v", err)
	}
	if mgr.Current() != "Alt+Space" || !backend.registered["Alt+Space"] {
		t.Fatalf("expected Alt+Space registered, got current=%q map=%v", mgr.Current(), backend.registered)
	}

	// Conflicting shortcut fails and restores previous shortcut.
	if err := mgr.Apply("Cmd+Space", func() {}); err == nil {
		t.Fatal("expected error for conflicting Cmd+Space")
	}
	if mgr.Current() != "Alt+Space" || !backend.registered["Alt+Space"] {
		t.Fatalf("expected rollback to Alt+Space, got current=%q map=%v", mgr.Current(), backend.registered)
	}

	// Clearing unregisters.
	if err := mgr.Apply("", func() {}); err != nil {
		t.Fatalf("Apply empty: %v", err)
	}
	if mgr.Current() != "" || len(backend.registered) != 0 {
		t.Fatalf("expected cleared hotkey, got current=%q map=%v", mgr.Current(), backend.registered)
	}
}

type stubVoiceFeedback struct {
	chimes        []voiceChimeKind
	listeningLog  []bool
	notifications []string
}

func (s *stubVoiceFeedback) PlayChime(kind voiceChimeKind) {
	s.chimes = append(s.chimes, kind)
}

func (s *stubVoiceFeedback) SetListening(listening bool) {
	s.listeningLog = append(s.listeningLog, listening)
}

func (s *stubVoiceFeedback) NotifyError(message string) {
	s.notifications = append(s.notifications, message)
}

func TestAppTriggerVoiceFeedbackAndSettings(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	app := &App{
		settingsPath: settingsPath,
		port:         config.DefaultPort,
		settings: Settings{
			Port:           config.DefaultPort,
			Language:       "en-US",
			ConnectionMode: config.ModeLAN,
			RelayMode:      config.RelayModeOff,
		},
	}
	if err := app.loadSettings(); err != nil {
		t.Fatalf("loadSettings: %v", err)
	}
	if app.GetSettings().VoiceHotkey != "" {
		t.Fatalf("expected VoiceHotkey default OFF, got %q", app.GetSettings().VoiceHotkey)
	}

	fb := &stubVoiceFeedback{}
	app.voiceFeedback = fb

	// No connected phone -> error chime + OS notification.
	res := app.TriggerVoice(context.Background(), protocol.VoiceActionToggle, "")
	if res.OK || res.Code != protocol.ErrCodeNoCapableDevice {
		t.Fatalf("expected no_capable_device, got %+v", res)
	}
	if len(fb.chimes) != 1 || fb.chimes[0] != voiceChimeError {
		t.Fatalf("expected error chime, got %v", fb.chimes)
	}
	if len(fb.notifications) != 1 {
		t.Fatalf("expected 1 error notification, got %v", fb.notifications)
	}

	// Saving and clearing VoiceHotkey + VoiceDevice persists cleanly.
	s := app.GetSettings()
	s.VoiceHotkey = "Option+Space"
	s.VoiceDevice = "Xiaomi 12"
	if err := app.SaveSettings(s); err != nil {
		t.Fatalf("SaveSettings with hotkey and device: %v", err)
	}
	if got := app.GetSettings().VoiceHotkey; got != "Alt+Space" {
		t.Fatalf("expected canonical Alt+Space, got %q", got)
	}
	if got := app.GetSettings().VoiceDevice; got != "Xiaomi 12" {
		t.Fatalf("expected VoiceDevice Xiaomi 12, got %q", got)
	}

	s.VoiceHotkey = ""
	s.VoiceDevice = ""
	if err := app.SaveSettings(s); err != nil {
		t.Fatalf("SaveSettings clear hotkey and device: %v", err)
	}
	disk, err := config.Load(settingsPath)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	if disk.VoiceHotkey != "" || disk.VoiceDevice != "" {
		t.Fatalf("expected cleared VoiceHotkey and VoiceDevice on disk, got %q / %q", disk.VoiceHotkey, disk.VoiceDevice)
	}
}

func TestVoiceTargetMarkedOnConnectedDevicesAndSwitchable(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	app := &App{
		settingsPath: settingsPath,
		port:         config.DefaultPort,
		settings: Settings{
			Port:           config.DefaultPort,
			Language:       "en-US",
			ConnectionMode: config.ModeLAN,
			RelayMode:      config.RelayModeOff,
		},
	}
	if err := app.loadSettings(); err != nil {
		t.Fatalf("loadSettings: %v", err)
	}

	app.mu.Lock()
	app.lanRunning = true
	app.lanClients = []server.ClientInfo{
		{ID: 1, DeviceName: "Pixel 9", RemoteAddr: "192.168.1.10:5000", Capabilities: []string{protocol.CapabilityVoiceTrigger}},
		{ID: 2, DeviceName: "iPhone 16", RemoteAddr: "192.168.1.11:5001", Capabilities: []string{protocol.CapabilityVoiceTrigger}},
	}
	app.recomputeStatusLocked()
	app.mu.Unlock()

	st := app.GetConnectionStatus()
	if len(st.Devices) != 2 {
		t.Fatalf("expected 2 devices, got %d", len(st.Devices))
	}
	if !st.Devices[0].VoiceCapable || !st.Devices[1].VoiceCapable {
		t.Fatalf("expected both devices VoiceCapable, got %+v", st.Devices)
	}
	if !st.Devices[0].VoiceTarget || st.Devices[1].VoiceTarget {
		t.Fatalf("expected first device as default VoiceTarget, got %+v", st.Devices)
	}

	if err := app.SetPreferredVoiceDevice("iPhone 16"); err != nil {
		t.Fatalf("SetPreferredVoiceDevice: %v", err)
	}
	st = app.GetConnectionStatus()
	if st.Devices[0].VoiceTarget || !st.Devices[1].VoiceTarget {
		t.Fatalf("expected iPhone 16 as VoiceTarget after switch, got %+v", st.Devices)
	}
	disk, err := config.Load(settingsPath)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	if disk.VoiceDevice != "iPhone 16" {
		t.Fatalf("expected persisted VoiceDevice iPhone 16, got %q", disk.VoiceDevice)
	}
}
