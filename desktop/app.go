package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/history"
	"github.com/yuler/airvoice/cli/instance"
	"github.com/yuler/airvoice/cli/pairing"
	"github.com/yuler/airvoice/cli/paste"
	"github.com/yuler/airvoice/cli/protocol"
	"github.com/yuler/airvoice/cli/relayclient"
	"github.com/yuler/airvoice/cli/server"
	"github.com/yuler/airvoice/cli/upgrade"
	qr "rsc.io/qr"
)

type ConnectedDevice struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Mode         string `json:"mode"`
	Addr         string `json:"addr,omitempty"`
	VoiceCapable bool   `json:"voiceCapable,omitempty"`
	VoiceTarget  bool   `json:"voiceTarget,omitempty"`
}

type ConnectionStatus struct {
	State      string            `json:"state"`
	Mode       string            `json:"mode"`
	DeviceName string            `json:"deviceName"`
	Host       string            `json:"host"`
	Port       int               `json:"port"`
	Error      string            `json:"error,omitempty"`
	RelayMode  string            `json:"relayMode"`
	RelayState string            `json:"relayState,omitempty"`
	RelayHost  string            `json:"relayHost,omitempty"`
	RelayError string            `json:"relayError,omitempty"`
	Devices    []ConnectedDevice `json:"devices,omitempty"`
}

type Settings struct {
	Token          string `json:"token,omitempty"`
	RelayKey       string `json:"relayKey,omitempty"`
	Port           int    `json:"port"`
	AutoStart      bool   `json:"autoStart"`
	Language       string `json:"language"`
	ConnectionMode string `json:"connectionMode"`
	RelayMode      string `json:"relayMode"`
	RelayURL       string `json:"relayUrl"`
	RelayAuthKey   string `json:"relayAuthKey"`
	Theme          string `json:"theme,omitempty"`
	LastRelayMode  string `json:"lastRelayMode,omitempty"`
	VoiceHotkey    string `json:"voiceHotkey,omitempty"`
	VoiceDevice    string `json:"voiceDevice,omitempty"`
}

type App struct {
	ctx            context.Context
	server         *server.Server
	relayClient    *relayclient.Client
	history        *HistoryStore
	paster         paste.Paster
	hostID         string
	token          string
	relayKey       string
	port           int
	settingsPath   string
	settings       Settings
	mu             sync.RWMutex
	status          ConnectionStatus
	activeTransport string
	lanRunning      bool
	lanConnected    bool
	lanClients      []server.ClientInfo
	lanDevice       string
	lanHost        string
	relayState     string
	relayDevice    string
	relayHost      string
	relayError     string
	firewallHint             FirewallHint
	firewallGen              int
	omarchyTrayHintDismissed bool
	instanceLock             *instance.Lock
	voiceFeedback            voiceFeedbackSink
	voiceListening           bool
	voiceHotkey              *VoiceHotkeyManager
	tray           *TrayManager
	onUIInvalidate   func()
	onLog            func(msg string)
	onRelayError     func(code, message string)
	onPairing        func()
	onPastePermError func()
}

func NewApp() (*App, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home dir: %w", err)
	}
	dbPath := filepath.Join(homeDir, ".airvoice", "history.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0700); err != nil {
		return nil, fmt.Errorf("failed to create data dir: %w", err)
	}

	history, err := NewHistoryStore(dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize history store: %w", err)
	}

	settingsPath := config.Path()

	app := &App{
		history:      history,
		port:         config.DefaultPort,
		settingsPath: settingsPath,
		settings: Settings{
			Port:           config.DefaultPort,
			Language:       "zh-CN",
			ConnectionMode: config.ModeLAN,
			RelayMode:      config.RelayModeOff,
		},
		status: ConnectionStatus{
			State:     "disconnected",
			Mode:      config.ModeLAN,
			RelayMode: config.RelayModeOff,
		},
	}

	if err := app.loadSettings(); err != nil {
		return nil, err
	}

	return app, nil
}

// SetCallbacks wires UI redraw and event callbacks without coupling App to a windowing toolkit.
func (a *App) SetCallbacks(
	onInvalidate func(),
	onLog func(msg string),
	onRelayError func(code, message string),
	onPairing func(),
) {
	a.mu.Lock()
	a.onUIInvalidate = onInvalidate
	a.onLog = onLog
	a.onRelayError = onRelayError
	a.onPairing = onPairing
	a.mu.Unlock()
}

// SetOnPastePermissionError registers a handler invoked when pasting fails due
// to missing OS accessibility permission.
func (a *App) SetOnPastePermissionError(fn func()) {
	a.mu.Lock()
	a.onPastePermError = fn
	a.mu.Unlock()
}

// SetInstanceLock attaches the process lock so startServer can persist the
// active LAN port for local IPC commands like `airvoice trigger`.
func (a *App) SetInstanceLock(lock *instance.Lock) {
	a.mu.Lock()
	a.instanceLock = lock
	a.mu.Unlock()
}

// EnableDesktopVoiceHotkey initializes native global hotkey registration and
// applies any persisted VoiceHotkey setting.
func (a *App) EnableDesktopVoiceHotkey() {
	if !isVoiceHotkeySupported() {
		return
	}
	a.mu.Lock()
	if a.voiceHotkey == nil {
		a.voiceHotkey = newVoiceHotkeyManager(nil)
	}
	mgr := a.voiceHotkey
	hotkey := a.settings.VoiceHotkey
	a.mu.Unlock()
	if hotkey != "" {
		if err := mgr.Apply(hotkey, a.onVoiceHotkeyPressed); err != nil {
			a.emitLog(fmt.Sprintf("[airvoice] global hotkey error: %v", err))
		}
	}
}

// SuspendVoiceHotkey temporarily unregisters the active global hotkey while
// the Settings hotkey recorder is capturing input.
func (a *App) SuspendVoiceHotkey() {
	a.mu.RLock()
	mgr := a.voiceHotkey
	a.mu.RUnlock()
	if mgr != nil {
		mgr.Suspend()
	}
}

// ResumeVoiceHotkey restores a global hotkey paused by SuspendVoiceHotkey.
func (a *App) ResumeVoiceHotkey() {
	a.mu.RLock()
	mgr := a.voiceHotkey
	a.mu.RUnlock()
	if mgr != nil {
		mgr.Resume(a.onVoiceHotkeyPressed)
	}
}

func (a *App) onVoiceHotkeyPressed() {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		a.TriggerVoice(ctx, protocol.VoiceActionToggle, "")
	}()
}

func (a *App) emitPastePermissionError() {
	a.mu.RLock()
	fn := a.onPastePermError
	a.mu.RUnlock()
	if fn != nil {
		fn()
	}
}

func (a *App) notifyUI() {
	a.mu.RLock()
	fn := a.onUIInvalidate
	a.mu.RUnlock()
	if fn != nil {
		fn()
	}
}

func (a *App) noteIncoming() {
	a.mu.RLock()
	tray := a.tray
	a.mu.RUnlock()
	if tray != nil {
		tray.NoteIncoming()
	}
}

func (a *App) emitLog(msg string) {
	a.mu.RLock()
	fn := a.onLog
	a.mu.RUnlock()
	if fn != nil {
		fn(msg)
	}
}

func (a *App) emitRelayError(code, message string) {
	a.mu.RLock()
	fn := a.onRelayError
	a.mu.RUnlock()
	if fn != nil {
		fn(code, message)
	}
}

func (a *App) emitPairingChanged() {
	a.mu.RLock()
	fn := a.onPairing
	a.mu.RUnlock()
	if fn != nil {
		fn()
	}
}

// Start launches the active transport (LAN or Relay) and watches credential changes on disk.
func (a *App) Start(ctx context.Context) error {
	a.mu.Lock()
	a.ctx = ctx
	token := a.token
	relayKey := a.relayKey
	path := a.settingsPath
	a.mu.Unlock()

	server.SetLogHook(func(msg string) {
		a.emitLog(msg)
	})

	go config.WatchCredentials(ctx, path, time.Second, token, relayKey, func(updated config.Settings) {
		a.applyCredentials(updated.Token, updated.RelayKey, true)
	})

	return a.startActiveTransport(true)
}

func resolveDesktopRelayMode(s Settings) string {
	return config.EffectiveRelayMode(config.Settings{
		ConnectionMode: s.ConnectionMode,
		RelayMode:      s.RelayMode,
		RelayURL:       s.RelayURL,
	})
}

func (a *App) resolvedRelayURL(relayMode, savedURL string) string {
	return config.ResolveRelayURLForMode(relayMode, "", savedURL)
}

// GetPairingLink returns an airvoice://pair?... hybrid URI when Relay is enabled,
// or the v1 JSON payload when Relay is off.
func (a *App) GetPairingLink() (string, error) {
	a.mu.RLock()
	relayMode := resolveDesktopRelayMode(a.settings)
	port := a.port
	hostID := a.hostID
	token := a.token
	relayURL := a.resolvedRelayURL(relayMode, a.settings.RelayURL)
	relayAuthKey := ""
	if relayMode == config.RelayModeCustom {
		relayAuthKey = strings.TrimSpace(a.settings.RelayAuthKey)
	}
	a.mu.RUnlock()

	hostName := getLocalHostname()
	if relayMode != config.RelayModeOff {
		relayKey, err := a.ensureRelayKey()
		if err != nil {
			return "", err
		}
		lanWS := ""
		if ip, ipErr := pairing.LocalIPv4(); ipErr == nil && port > 0 && token != "" {
			lanWS = fmt.Sprintf("ws://%s:%d/ws", ip, port)
		}
		return pairing.BuildHybridPairingURIWithIdentity(relayURL, relayKey, relayAuthKey, lanWS, token, hostID, hostName)
	}

	ip, err := pairing.LocalIPv4()
	if err != nil {
		return "", fmt.Errorf("failed to get LAN IP: %w", err)
	}

	payload := pairing.Payload{
		Version: pairing.VersionLAN,
		WS:      fmt.Sprintf("ws://%s:%d/ws", ip, port),
		Token:   token,
		ID:      hostID,
		Name:    hostName,
	}
	payloadBytes, err := payload.Marshal()
	if err != nil {
		return "", fmt.Errorf("failed to marshal payload: %w", err)
	}
	return string(payloadBytes), nil
}

// RefreshPairing rotates both the LAN pairing token and the E2E relayKey,
// persists them, and disconnects/reconnects active sessions.
func (a *App) RefreshPairing() error {
	s, err := config.RotateToken(a.settingsPath)
	if err != nil {
		return err
	}
	a.applyCredentials(s.Token, s.RelayKey, true)
	return nil
}

func (a *App) qrCode() (*qr.Code, error) {
	a.mu.RLock()
	relayMode := resolveDesktopRelayMode(a.settings)
	port := a.port
	hostID := a.hostID
	token := a.token
	relayURL := a.resolvedRelayURL(relayMode, a.settings.RelayURL)
	relayAuthKey := ""
	if relayMode == config.RelayModeCustom {
		relayAuthKey = strings.TrimSpace(a.settings.RelayAuthKey)
	}
	a.mu.RUnlock()

	hostName := getLocalHostname()
	var payloadBytes []byte
	var err error

	if relayMode != config.RelayModeOff {
		relayKey, keyErr := a.ensureRelayKey()
		if keyErr != nil {
			return nil, keyErr
		}
		payload := pairing.PayloadV2{
			Version: pairing.VersionRelay,
			Mode:    pairing.ModeRelay,
			WS:      relayURL,
			Key:     relayKey,
			Auth:    relayAuthKey,
			ID:      hostID,
			Name:    hostName,
		}
		if ip, ipErr := pairing.LocalIPv4(); ipErr == nil && port > 0 && token != "" {
			payload.LANWS = fmt.Sprintf("ws://%s:%d/ws", ip, port)
			payload.Token = token
		}
		payloadBytes, err = payload.Marshal()
	} else {
		ip, ipErr := pairing.LocalIPv4()
		if ipErr != nil {
			return nil, fmt.Errorf("failed to get LAN IP: %w", ipErr)
		}
		payload := pairing.Payload{
			Version: pairing.VersionLAN,
			WS:      fmt.Sprintf("ws://%s:%d/ws", ip, port),
			Token:   token,
			ID:      hostID,
			Name:    hostName,
		}
		payloadBytes, err = payload.Marshal()
	}
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	code, err := qr.Encode(string(payloadBytes), qr.M)
	if err != nil {
		return nil, fmt.Errorf("failed to encode QR: %w", err)
	}
	return code, nil
}

func (a *App) qrPNGBytes() ([]byte, error) {
	code, err := a.qrCode()
	if err != nil {
		return nil, err
	}
	return code.PNG(), nil
}

func (a *App) currentQR() (*ui.Bitmap, qrGrid, error) {
	code, err := a.qrCode()
	if err != nil {
		return nil, qrGrid{}, err
	}
	img, err := png.Decode(bytes.NewReader(code.PNG()))
	if err != nil {
		return nil, qrGrid{}, fmt.Errorf("failed to decode QR PNG: %w", err)
	}
	return ui.NewBitmap(img), gridFromCode(code), nil
}

func (a *App) GetQRCode() (string, error) {
	pngBytes, err := a.qrPNGBytes()
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes), nil
}

func (a *App) GetQRBitmap() (*ui.Bitmap, error) {
	pngBytes, err := a.qrPNGBytes()
	if err != nil {
		return nil, err
	}
	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to decode QR PNG: %w", err)
	}
	return ui.NewBitmap(img), nil
}

func (a *App) GetConnectionStatus() ConnectionStatus {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.status
}

func (a *App) loadSettings() error {
	s, err := config.EnsureToken(a.settingsPath)
	if err != nil {
		return fmt.Errorf("failed to load settings: %w", err)
	}
	relayMode := config.EffectiveRelayMode(s)
	if relayMode != config.RelayModeOff && strings.TrimSpace(s.RelayKey) == "" {
		s, err = config.EnsureRelayKey(a.settingsPath)
		if err != nil {
			return fmt.Errorf("failed to ensure relay key: %w", err)
		}
	}
	port := config.ResolvePort(s.Port)
	lang := s.Language
	if lang == "" {
		lang = "zh-CN"
	}
	connMode := config.ModeLAN
	if relayMode != config.RelayModeOff {
		connMode = config.ModeRelay
	}
	lastRelayMode := config.NormalizeRelayMode(s.LastRelayMode)
	if relayMode == config.RelayModeOfficial || relayMode == config.RelayModeCustom {
		lastRelayMode = relayMode
	} else if lastRelayMode == config.RelayModeOff {
		lastRelayMode = ""
	}
	a.settings = Settings{
		Token:          s.Token,
		RelayKey:       s.RelayKey,
		Port:           port,
		AutoStart:      s.AutoStart,
		Language:       lang,
		ConnectionMode: connMode,
		RelayMode:      relayMode,
		RelayURL:       strings.TrimSpace(s.RelayURL),
		RelayAuthKey:   strings.TrimSpace(s.RelayAuthKey),
		Theme:          config.NormalizeTheme(s.Theme),
		LastRelayMode:  lastRelayMode,
		VoiceHotkey:    strings.TrimSpace(s.VoiceHotkey),
		VoiceDevice:    strings.TrimSpace(s.VoiceDevice),
	}
	a.omarchyTrayHintDismissed = s.OmarchyTrayHintDismissed
	a.hostID = s.HostID
	a.token = s.Token
	a.relayKey = s.RelayKey
	a.port = port
	a.status.Mode = config.ModeLAN
	a.status.RelayMode = relayMode
	return nil
}

func (a *App) ensureRelayKey() (string, error) {
	a.mu.RLock()
	existing := strings.TrimSpace(a.relayKey)
	a.mu.RUnlock()
	if existing != "" {
		return existing, nil
	}
	s, err := config.EnsureRelayKey(a.settingsPath)
	if err != nil {
		return "", fmt.Errorf("failed to generate relay key: %w", err)
	}
	a.mu.Lock()
	a.relayKey = s.RelayKey
	a.settings.RelayKey = s.RelayKey
	a.mu.Unlock()
	return s.RelayKey, nil
}

func (a *App) GetSettings() Settings {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.settings
}

func (a *App) SaveSettings(s Settings) error {
	relayMode := resolveDesktopRelayMode(s)
	connMode := config.ModeLAN
	if relayMode != config.RelayModeOff {
		connMode = config.ModeRelay
	}
	if s.Port < 1024 || s.Port > 65535 {
		return fmt.Errorf("invalid port: must be between 1024 and 65535")
	}

	relayURL := strings.TrimSpace(s.RelayURL)
	relayAuthKey := strings.TrimSpace(s.RelayAuthKey)
	voiceHotkey, err := NormalizeVoiceHotkey(s.VoiceHotkey)
	if err != nil {
		return err
	}
	if relayMode == config.RelayModeCustom {
		if relayURL == "" {
			return fmt.Errorf("custom relay URL is required")
		}
		if err := relayclient.ValidateRelayURL(relayURL); err != nil {
			return err
		}
	}

	a.mu.RLock()
	oldRelayMode := resolveDesktopRelayMode(a.settings)
	relayModeChanged := oldRelayMode != relayMode
	portChanged := a.settings.Port != s.Port
	currentPort := a.port
	relayConfigChanged := relayMode == config.RelayModeCustom &&
		(a.settings.RelayURL != relayURL || a.settings.RelayAuthKey != relayAuthKey)
	wasRunning := a.server != nil || a.relayClient != nil
	theme := config.NormalizeTheme(s.Theme)
	if strings.TrimSpace(s.Theme) == "" {
		theme = config.NormalizeTheme(a.settings.Theme)
	}
	a.mu.RUnlock()

	// Skip the pre-check when this process already owns s.Port (e.g. after
	// ephemeral startup fallback). CheckPortAvailable would otherwise
	// false-positive and block saving the already-advertised LAN port.
	if portChanged && s.Port != currentPort {
		if err := server.CheckPortAvailable(s.Port); err != nil {
			return fmt.Errorf("port %d is already in use: %w", s.Port, err)
		}
	}

	a.mu.RLock()
	hotkeyMgr := a.voiceHotkey
	a.mu.RUnlock()
	if hotkeyMgr != nil && isVoiceHotkeySupported() {
		if err := hotkeyMgr.Apply(voiceHotkey, a.onVoiceHotkeyPressed); err != nil {
			return err
		}
	}

	if err := config.Save(a.settingsPath, config.Settings{
		Port:           s.Port,
		AutoStart:      s.AutoStart,
		Language:       s.Language,
		ConnectionMode: connMode,
		RelayMode:      relayMode,
		RelayURL:       relayURL,
		RelayAuthKey:   relayAuthKey,
		Theme:          theme,
		LastRelayMode:  s.LastRelayMode,
		VoiceHotkey:    voiceHotkey,
		VoiceDevice:    strings.TrimSpace(s.VoiceDevice),
	}); err != nil {
		return err
	}

	if relayMode != config.RelayModeOff {
		if _, err := config.EnsureRelayKey(a.settingsPath); err != nil {
			return err
		}
	}

	disk, err := config.Load(a.settingsPath)
	if err != nil {
		return err
	}

	lang := s.Language
	if lang == "" {
		lang = a.settings.Language
	}

	a.mu.Lock()
	oldToken := a.token
	oldRelayKey := a.relayKey
	a.settings = Settings{
		Token:          disk.Token,
		RelayKey:       disk.RelayKey,
		Port:           s.Port,
		AutoStart:      s.AutoStart,
		Language:       lang,
		ConnectionMode: connMode,
		RelayMode:      relayMode,
		RelayURL:       relayURL,
		RelayAuthKey:   relayAuthKey,
		Theme:          theme,
		LastRelayMode:  disk.LastRelayMode,
		VoiceHotkey:    voiceHotkey,
		VoiceDevice:    strings.TrimSpace(s.VoiceDevice),
	}
	if portChanged {
		a.port = s.Port
	}
	a.token = disk.Token
	a.relayKey = disk.RelayKey
	srv := a.server
	rc := a.relayClient
	ctx := a.ctx
	a.recomputeStatusLocked()
	a.mu.Unlock()

	active := ctx != nil || wasRunning
	lanPortChanged := portChanged && s.Port != currentPort
	if active && (lanPortChanged || srv == nil) {
		a.stopLAN()
		if err := a.startServer(s.Port, false); err != nil {
			return err
		}
	}
	if active && (relayModeChanged || relayConfigChanged) {
		a.stopRelay()
		if relayMode != config.RelayModeOff {
			if err := a.startRelay(); err != nil {
				return err
			}
		}
	}

	if srv != nil && !lanPortChanged && disk.Token != "" && disk.Token != oldToken {
		srv.SetToken(disk.Token)
	}
	if rc != nil && !relayModeChanged && !relayConfigChanged && disk.RelayKey != "" && disk.RelayKey != oldRelayKey {
		_ = rc.UpdateRelayKey(disk.RelayKey)
	}
	if portChanged || relayModeChanged || relayConfigChanged {
		a.emitPairingChanged()
	}
	if a.tray != nil {
		a.tray.UpdateStatus()
	}
	a.notifyUI()

	return nil
}

// ToggleRelay switches Relay E2E on or off from the main UI, restoring the last
// active relay mode (official or custom) when turning it back on.
func (a *App) ToggleRelay(enabled bool) error {
	cur := a.GetSettings()
	next := cur
	if enabled {
		next.RelayMode = config.PreferredRelayMode(config.Settings{
			LastRelayMode: cur.LastRelayMode,
			RelayURL:      cur.RelayURL,
		})
		next.ConnectionMode = config.ModeRelay
	} else {
		next.RelayMode = config.RelayModeOff
		next.ConnectionMode = config.ModeLAN
	}
	return a.SaveSettings(next)
}

func (a *App) GetHistory(limit int) ([]HistoryEntry, error) {
	if a.history == nil {
		return nil, fmt.Errorf("history store not initialized")
	}
	return a.history.List(limit)
}

func (a *App) ClearHistory() error {
	if a.history == nil {
		return fmt.Errorf("history store not initialized")
	}
	return a.history.Clear()
}

func (a *App) GetClearableStorageBytes() int64 {
	var total int64
	if a.history != nil {
		total += a.history.ClearableBytes()
	}
	total += history.FileSize(upgrade.CachePath())
	return total
}

func (a *App) ClearStorage() error {
	if a.history != nil {
		if err := a.history.Clear(); err != nil {
			return err
		}
	}
	if p := upgrade.CachePath(); p != "" {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func (a *App) GetUsageStats() (history.StatsSummary, error) {
	if a.history == nil {
		return history.StatsSummary{PeakHour: -1}, nil
	}
	return a.history.Stats(time.Now())
}

func (a *App) ResetUsageStats() error {
	if a.history == nil {
		return nil
	}
	return a.history.ResetStats()
}

func (a *App) SearchHistory(query string, limit int) ([]HistoryEntry, error) {
	if a.history == nil {
		return nil, fmt.Errorf("history store not initialized")
	}
	return a.history.Search(query, limit)
}

func getLocalHostname() string {
	name, _ := os.Hostname()
	return name
}
