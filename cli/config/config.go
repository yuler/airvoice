package config

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yuler/airvoice/cli/e2e"
)

const (
	ModeLAN           = "lan"
	ModeRelay         = "relay"
	RelayModeOff      = "off"
	RelayModeOfficial = "official"
	RelayModeCustom   = "custom"
	DefaultPort       = 7654
	MinPort           = 1024
	MaxPort           = 65535
	DefaultRelayURL   = "wss://relay-airvoice.yuler.cc/ws"
)

// Settings is the on-disk ~/.airvoice/settings.json document.
type Settings struct {
	HostID         string `json:"hostId,omitempty"`
	Token          string `json:"token,omitempty"`
	RelayKey       string `json:"relayKey,omitempty"`
	Port           int    `json:"port,omitempty"`
	AutoStart      bool   `json:"autoStart,omitempty"`
	Language       string `json:"language,omitempty"`
	ConnectionMode string `json:"connectionMode,omitempty"`
	RelayMode      string `json:"relayMode,omitempty"`
	RelayURL       string `json:"relayUrl,omitempty"`
	RelayAuthKey   string `json:"relayAuthKey,omitempty"`
	// Theme is "light", "dark", or "system". Empty means system.
	// It is not a knownSettingKey: saves that omit it keep the value on disk.
	Theme string `json:"theme,omitempty"`
	// LastRelayMode remembers the last active relay mode ("official" or "custom")
	// so toggling Relay back on restores the user's previous choice.
	// It is not a knownSettingKey: saves that omit it keep the value on disk.
	LastRelayMode string `json:"lastRelayMode,omitempty"`
	// OmarchyTrayHintDismissed remembers that the user closed the one-time
	// Omarchy tray-pin hint. It is not a knownSettingKey: saves that omit it
	// keep the value on disk.
	OmarchyTrayHintDismissed bool `json:"omarchyTrayHintDismissed,omitempty"`
	// VoiceHotkey is an optional global shortcut string (e.g. "Alt+Space") for
	// triggering mobile voice input from the desktop app. Empty means disabled.
	VoiceHotkey string `json:"voiceHotkey,omitempty"`
	// VoiceDevice is an optional preferred mobile device name for remote voice
	// triggers. Empty means auto-select the most recently active device.
	VoiceDevice string `json:"voiceDevice,omitempty"`
}

var knownSettingKeys = []string{
	"token",
	"relayKey",
	"port",
	"autoStart",
	"language",
	"connectionMode",
	"relayMode",
	"relayUrl",
	"relayAuthKey",
	"voiceHotkey",
	"voiceDevice",
}

// Language values shared by the desktop app and the Omarchy plugin.
const (
	LanguageEnglish = "en-US"
	LanguageChinese = "zh-CN"
	LanguageSystem  = "system"
)

// NormalizeLanguage maps a language setting to "", "en-US", "zh-CN", or
// "system". It reports false for unknown values.
func NormalizeLanguage(lang string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "":
		return "", true
	case "en", "en-us":
		return LanguageEnglish, true
	case "zh", "zh-cn":
		return LanguageChinese, true
	case "system":
		return LanguageSystem, true
	default:
		return "", false
	}
}

// NormalizeTheme returns "light", "dark", or "system". Anything else is system.
func NormalizeTheme(theme string) string {
	switch strings.ToLower(strings.TrimSpace(theme)) {
	case "light", "dark", "system":
		return strings.ToLower(strings.TrimSpace(theme))
	default:
		return "system"
	}
}

// NormalizeConnectionMode returns ModeRelay if mode is "relay" (case-insensitive),
// otherwise ModeLAN.
func NormalizeConnectionMode(mode string) string {
	if strings.EqualFold(strings.TrimSpace(mode), ModeRelay) {
		return ModeRelay
	}
	return ModeLAN
}

// NormalizeRelayMode returns "official", "custom", or "off".
func NormalizeRelayMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case RelayModeOfficial:
		return RelayModeOfficial
	case RelayModeCustom:
		return RelayModeCustom
	default:
		return RelayModeOff
	}
}

// EffectiveRelayMode resolves the 3-state relay mode from Settings,
// automatically migrating legacy connectionMode="relay" entries.
func EffectiveRelayMode(s Settings) string {
	if strings.TrimSpace(s.RelayMode) != "" {
		return NormalizeRelayMode(s.RelayMode)
	}
	if NormalizeConnectionMode(s.ConnectionMode) == ModeRelay {
		u := strings.TrimSpace(s.RelayURL)
		if u != "" && u != DefaultRelayURL {
			return RelayModeCustom
		}
		return RelayModeOfficial
	}
	return RelayModeOff
}

// PreferredRelayMode returns the active relay mode ("official" or "custom")
// to restore when turning Relay on from an off state. It falls back to
// RelayModeOfficial if the remembered mode is custom without a saved URL.
func PreferredRelayMode(s Settings) string {
	if NormalizeRelayMode(s.LastRelayMode) == RelayModeCustom && strings.TrimSpace(s.RelayURL) != "" {
		return RelayModeCustom
	}
	return RelayModeOfficial
}

// ResolveRelayURL applies precedence: override -> saved -> DefaultRelayURL.
func ResolveRelayURL(override, saved string) string {
	if u := strings.TrimSpace(override); u != "" {
		return u
	}
	if u := strings.TrimSpace(saved); u != "" {
		return u
	}
	return DefaultRelayURL
}

// ResolveRelayURLForMode returns the relay WebSocket URL for the given relayMode.
func ResolveRelayURLForMode(relayMode, override, saved string) string {
	if u := strings.TrimSpace(override); u != "" {
		return u
	}
	if NormalizeRelayMode(relayMode) == RelayModeOfficial {
		return DefaultRelayURL
	}
	return ResolveRelayURL("", saved)
}

// ResolvePort returns saved if it is within [MinPort, MaxPort], otherwise DefaultPort.
func ResolvePort(saved int) int {
	if saved >= MinPort && saved <= MaxPort {
		return saved
	}
	return DefaultPort
}

// DataDir returns $HOME/.airvoice.
func DataDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = "."
	}
	return filepath.Join(home, ".airvoice")
}

// Path returns $HOME/.airvoice/settings.json.
func Path() string {
	return filepath.Join(DataDir(), "settings.json")
}

// LockPath returns $HOME/.airvoice/instance.lock.
func LockPath() string {
	return filepath.Join(DataDir(), "instance.lock")
}

// Load reads settings. A missing file returns a zero Settings and nil error.
func Load(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Settings{}, nil
	}
	if err != nil {
		return Settings{}, err
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{}, fmt.Errorf("parse settings: %w", err)
	}
	return s, nil
}

// EnsureToken returns persisted settings, minting and writing a token and hostId if needed.
func EnsureToken(path string) (Settings, error) {
	s, err := Load(path)
	if err != nil {
		return Settings{}, err
	}
	changed := false
	if strings.TrimSpace(s.Token) != "" {
		s.Token = strings.TrimSpace(s.Token)
	} else {
		s.Token = uuid.NewString()
		changed = true
	}
	if strings.TrimSpace(s.HostID) != "" {
		s.HostID = strings.TrimSpace(s.HostID)
	} else {
		s.HostID = uuid.NewString()
		changed = true
	}
	if changed {
		if err := writeFile(path, s); err != nil {
			return Settings{}, err
		}
	}
	return s, nil
}

// EnsureRelayKey returns persisted settings, lazily minting and persisting a
// 32-byte base64url relayKey without modifying Token.
func EnsureRelayKey(path string) (Settings, error) {
	s, err := Load(path)
	if err != nil {
		return Settings{}, err
	}
	trimmed := strings.TrimSpace(s.RelayKey)
	if trimmed != "" {
		if _, err := e2e.ParseKey(trimmed); err == nil {
			s.RelayKey = trimmed
			return s, nil
		}
	}
	key, err := e2e.GenerateKey()
	if err != nil {
		return Settings{}, err
	}
	s.RelayKey = key
	if err := writeFile(path, s); err != nil {
		return Settings{}, err
	}
	return s, nil
}

// RotateToken replaces both the LAN pairing token and the E2E relayKey,
// preserving all other settings fields.
func RotateToken(path string) (Settings, error) {
	s, err := Load(path)
	if err != nil {
		return Settings{}, err
	}
	key, err := e2e.GenerateKey()
	if err != nil {
		return Settings{}, err
	}
	s.Token = uuid.NewString()
	s.RelayKey = key
	if err := writeFile(path, s); err != nil {
		return Settings{}, err
	}
	return s, nil
}

// Save writes settings. Empty incoming Token or RelayKey preserves existing
// persisted credentials (minting a Token if none exists yet).
func Save(path string, incoming Settings) error {
	existing, err := Load(path)
	if err != nil {
		return err
	}
	if strings.TrimSpace(incoming.HostID) == "" {
		incoming.HostID = existing.HostID
	}
	if strings.TrimSpace(incoming.HostID) == "" {
		incoming.HostID = uuid.NewString()
	}
	if strings.TrimSpace(incoming.Token) == "" {
		incoming.Token = existing.Token
	}
	if strings.TrimSpace(incoming.Token) == "" {
		incoming.Token = uuid.NewString()
	}
	if strings.TrimSpace(incoming.RelayKey) == "" {
		incoming.RelayKey = existing.RelayKey
	}
	if mode := NormalizeRelayMode(incoming.RelayMode); mode == RelayModeOfficial || mode == RelayModeCustom {
		incoming.LastRelayMode = mode
	} else if strings.TrimSpace(incoming.LastRelayMode) == "" {
		if prev := NormalizeRelayMode(existing.LastRelayMode); prev == RelayModeOfficial || prev == RelayModeCustom {
			incoming.LastRelayMode = prev
		}
	}
	return writeFile(path, incoming)
}

// WatchToken polls path and calls onChange when the token string changes.
func WatchToken(ctx context.Context, path string, interval time.Duration, current string, onChange func(token string)) {
	if interval <= 0 {
		interval = time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s, err := Load(path)
			if err != nil {
				continue
			}
			tok := strings.TrimSpace(s.Token)
			if tok == "" || tok == current {
				continue
			}
			current = tok
			onChange(tok)
		}
	}
}

// WatchCredentials polls path and calls onChange whenever either Token or
// RelayKey changes externally (e.g. via `airvoice token refresh`).
func WatchCredentials(ctx context.Context, path string, interval time.Duration, currentToken, currentRelayKey string, onChange func(Settings)) {
	if interval <= 0 {
		interval = time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s, err := Load(path)
			if err != nil {
				continue
			}
			tok := strings.TrimSpace(s.Token)
			rk := strings.TrimSpace(s.RelayKey)

			tokChanged := tok != "" && tok != currentToken
			rkChanged := rk != "" && rk != currentRelayKey
			if !tokChanged && !rkChanged {
				continue
			}
			if tokChanged {
				currentToken = tok
				s.Token = tok
			}
			if rkChanged {
				currentRelayKey = rk
				s.RelayKey = rk
			}
			onChange(s)
		}
	}
}

func writeFile(path string, s Settings) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	merged, err := mergeWithExisting(path, s)
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmpFile, err := os.CreateTemp(dir, ".settings-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// mergeWithExisting overlays Settings onto any existing JSON object on disk,
// preserving unknown fields from future versions cleanly.
func mergeWithExisting(path string, s Settings) (map[string]any, error) {
	merged := make(map[string]any)
	if raw, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(raw, &merged); err != nil {
			return nil, fmt.Errorf("parse settings: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	encoded, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	var known map[string]any
	if err := json.Unmarshal(encoded, &known); err != nil {
		return nil, err
	}

	for _, k := range knownSettingKeys {
		delete(merged, k)
	}
	for k, v := range known {
		merged[k] = v
	}
	return merged, nil
}
