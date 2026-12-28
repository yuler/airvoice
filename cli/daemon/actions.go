package daemon

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/history"
	"github.com/yuler/airvoice/cli/pairing"
	"github.com/yuler/airvoice/cli/protocol"
	"github.com/yuler/airvoice/cli/relayclient"
	"github.com/yuler/airvoice/cli/server"
)

// Status returns the live daemon status snapshot.
func (d *Daemon) Status() Status {
	d.mu.RLock()
	s := d.settings
	lanSrv := d.lanSrv
	lanPort := d.lanPort
	lanRunning := d.lanRunning
	lanErr := d.lanError
	lanClients := append([]server.ClientInfo(nil), d.lanClients...)
	rc := d.relayClient
	relayState := d.relayState
	relayDevice := d.relayDevice
	relayErr := d.relayError
	activeTransport := d.activeTransport
	voiceListening := d.voiceListening
	fw := d.firewallStatus
	d.mu.RUnlock()

	relayMode := config.EffectiveRelayMode(s)
	relayURL := ""
	if relayMode != config.RelayModeOff {
		relayURL = config.ResolveRelayURLForMode(relayMode, "", s.RelayURL)
	}

	lanIP, _ := pairing.LocalIPv4()
	lanAddr := ""
	if lanRunning && lanIP != "" && lanPort > 0 {
		lanAddr = fmt.Sprintf("%s:%d", lanIP, lanPort)
	}

	devices := make([]ConnectedDevice, 0, len(lanClients)+1)
	for _, cl := range lanClients {
		addr := cl.RemoteAddr
		if host, _, err := net.SplitHostPort(addr); err == nil && host != "" {
			addr = host
		}
		devices = append(devices, ConnectedDevice{
			ID:           fmt.Sprintf("lan-%d", cl.ID),
			Name:         cl.DeviceName,
			Mode:         config.ModeLAN,
			Addr:         addr,
			VoiceCapable: cl.HasCapability(protocol.CapabilityVoiceTrigger),
		})
	}
	if relayState == string(relayclient.StateConnected) {
		relayCapable := false
		if rc != nil {
			if online, _, capable, _ := rc.PeerVoiceInfo(); online && capable {
				relayCapable = true
			}
		}
		devices = append(devices, ConnectedDevice{
			ID:           "relay",
			Name:         relayDevice,
			Mode:         config.ModeRelay,
			Addr:         relayURL,
			VoiceCapable: relayCapable,
		})
	}

	devices = deduplicateDevices(devices, activeTransport)
	markVoiceTarget(devices, lanSrv, rc, s.VoiceDevice)

	state := "disconnected"
	mode := config.ModeLAN
	lanUp := len(lanClients) > 0
	relayUp := relayState == string(relayclient.StateConnected)
	switch {
	case lanUp && relayUp && activeTransport == config.ModeRelay:
		state = "connected"
		mode = config.ModeRelay
	case lanUp:
		state = "connected"
		mode = config.ModeLAN
	case relayUp:
		state = "connected"
		mode = config.ModeRelay
	case lanRunning:
		state = "waiting"
		mode = config.ModeLAN
	case rc != nil && relayState != "":
		state = relayState
		mode = config.ModeRelay
	case lanErr != "":
		state = "error"
		mode = config.ModeLAN
	}

	pasteName := ""
	if d.opts.Paster != nil {
		pasteName = d.opts.Paster.Name()
	}

	historyTotal := 0
	if d.history != nil {
		historyTotal, _ = d.history.Count()
	}
	lang, _ := config.NormalizeLanguage(s.Language)

	return Status{
		DaemonVersion:  d.opts.Version,
		Channel:        d.opts.Channel,
		Hostname:       d.opts.Hostname,
		State:          state,
		Mode:           mode,
		Port:           lanPort,
		ConfiguredPort: config.ResolvePort(s.Port),
		LANAddr:        lanAddr,
		LANRunning:     lanRunning,
		LANError:       lanErr,
		RelayMode:      relayMode,
		RelayURL:       relayURL,
		RelayHasAuth:   strings.TrimSpace(s.RelayAuthKey) != "",
		RelayState:     relayState,
		RelayError:     relayErr,
		VoiceDevice:    strings.TrimSpace(s.VoiceDevice),
		VoiceListening: voiceListening,
		PasteBackend:   pasteName,
		Language:       lang,
		HistoryTotal:   historyTotal,
		Devices:        devices,
		Firewall:       fw,
	}
}

// Pairing returns the current pairing payload for in-process QR rendering.
func (d *Daemon) Pairing() (PairingInfo, error) {
	d.mu.RLock()
	s := d.settings
	lanPort := d.lanPort
	lanRunning := d.lanRunning
	d.mu.RUnlock()

	relayMode := config.EffectiveRelayMode(s)
	lanWS := ""
	if lanRunning && lanPort > 0 {
		if ip, err := pairing.LocalIPv4(); err == nil && ip != "" {
			lanWS = fmt.Sprintf("ws://%s:%d/ws", ip, lanPort)
		}
	}

	if relayMode != config.RelayModeOff {
		if strings.TrimSpace(s.RelayKey) == "" {
			updated, err := config.EnsureRelayKey(d.opts.SettingsPath)
			if err != nil {
				return PairingInfo{}, err
			}
			s = updated
			d.mu.Lock()
			d.settings = s
			d.mu.Unlock()
		}
		relayURL := config.ResolveRelayURLForMode(relayMode, "", s.RelayURL)
		authKey := strings.TrimSpace(s.RelayAuthKey)
		p := &pairing.PayloadV2{
			Version: pairing.VersionRelay,
			Mode:    pairing.ModeRelay,
			WS:      relayURL,
			Key:     s.RelayKey,
			Auth:    authKey,
			ID:      s.HostID,
			Name:    d.opts.Hostname,
		}
		if lanWS != "" && strings.TrimSpace(s.Token) != "" {
			p.LANWS = lanWS
			p.Token = s.Token
		}
		raw, err := p.Marshal()
		if err != nil {
			return PairingInfo{}, err
		}
		uri, err := p.PairingURI()
		if err != nil {
			return PairingInfo{}, err
		}
		return PairingInfo{
			Mode:       config.ModeRelay,
			QRPayload:  string(raw),
			PairingURI: uri,
			LANWS:      lanWS,
			RelayURL:   relayURL,
			Hostname:   d.opts.Hostname,
			Port:       lanPort,
		}, nil
	}

	if lanWS == "" {
		port := lanPort
		if port <= 0 {
			port = config.ResolvePort(s.Port)
		}
		lanWS = fmt.Sprintf("ws://127.0.0.1:%d/ws", port)
	}
	p := &pairing.Payload{
		Version: pairing.VersionLAN,
		WS:      lanWS,
		Token:   s.Token,
		ID:      s.HostID,
		Name:    d.opts.Hostname,
	}
	raw, err := p.Marshal()
	if err != nil {
		return PairingInfo{}, err
	}
	return PairingInfo{
		Mode:       config.ModeLAN,
		QRPayload:  string(raw),
		PairingURI: string(raw),
		LANWS:      lanWS,
		Hostname:   d.opts.Hostname,
		Port:       lanPort,
	}, nil
}

// UpdateConfig persists partial settings changes and hot-reloads affected transports.
func (d *Daemon) UpdateConfig(req ConfigUpdateRequest) (Status, error) {
	d.mu.RLock()
	cur := d.settings
	runCtx := d.runCtx
	d.mu.RUnlock()

	next := cur
	needLANRestart := false
	needRelayRestart := false

	if req.Port != nil {
		port := *req.Port
		if port < config.MinPort || port > config.MaxPort {
			return Status{}, fmt.Errorf("port must be between %d and %d", config.MinPort, config.MaxPort)
		}
		if port != config.ResolvePort(cur.Port) {
			next.Port = port
			needLANRestart = true
		}
	}

	if req.RelayMode != nil {
		mode := config.NormalizeRelayMode(*req.RelayMode)
		if mode != config.EffectiveRelayMode(cur) {
			next.RelayMode = mode
			if mode == config.RelayModeOff {
				next.ConnectionMode = config.ModeLAN
			} else {
				next.ConnectionMode = config.ModeRelay
				next.LastRelayMode = mode
			}
			needRelayRestart = true
		}
	}

	if req.RelayURL != nil {
		trimmed := strings.TrimSpace(*req.RelayURL)
		if trimmed != "" {
			if err := relayclient.ValidateRelayURL(trimmed); err != nil {
				return Status{}, err
			}
		}
		if trimmed != strings.TrimSpace(cur.RelayURL) {
			next.RelayURL = trimmed
			needRelayRestart = true
		}
	}

	if req.RelayAuthKey != nil {
		trimmed := strings.TrimSpace(*req.RelayAuthKey)
		if trimmed != strings.TrimSpace(cur.RelayAuthKey) {
			next.RelayAuthKey = trimmed
			needRelayRestart = true
		}
	}

	if req.VoiceDevice != nil {
		next.VoiceDevice = strings.TrimSpace(*req.VoiceDevice)
	}

	if req.Language != nil {
		lang, ok := config.NormalizeLanguage(*req.Language)
		if !ok {
			return Status{}, fmt.Errorf("unsupported language %q", *req.Language)
		}
		next.Language = lang
	}

	effectiveRelayMode := config.EffectiveRelayMode(next)
	if effectiveRelayMode == config.RelayModeCustom {
		if strings.TrimSpace(next.RelayURL) == "" {
			return Status{}, fmt.Errorf("custom relay mode requires a Relay URL")
		}
		if err := relayclient.ValidateRelayURL(next.RelayURL); err != nil {
			return Status{}, err
		}
	}

	if err := config.Save(d.opts.SettingsPath, next); err != nil {
		return Status{}, err
	}
	if effectiveRelayMode != config.RelayModeOff {
		var err error
		next, err = config.EnsureRelayKey(d.opts.SettingsPath)
		if err != nil {
			return Status{}, err
		}
	} else {
		var err error
		next, err = config.EnsureToken(d.opts.SettingsPath)
		if err != nil {
			return Status{}, err
		}
	}

	d.mu.Lock()
	d.settings = next
	d.mu.Unlock()

	if runCtx != nil {
		if needLANRestart {
			d.stopTransports()
			d.startTransports(runCtx)
		} else if needRelayRestart {
			d.restartRelay(runCtx)
		}
	}

	d.emit(Event{Type: "status_changed"})
	return d.Status(), nil
}

func (d *Daemon) restartRelay(ctx context.Context) {
	d.mu.Lock()
	rc := d.relayClient
	d.relayClient = nil
	rCancel := d.relayCancel
	d.relayCancel = nil
	d.relayState = ""
	d.relayDevice = ""
	d.relayError = ""
	d.mu.Unlock()

	if rCancel != nil {
		rCancel()
	}
	if rc != nil {
		rc.Close()
	}
	d.startRelayTransport(ctx)
}

// RotateToken mints a fresh LAN token and E2E relay key, disconnecting existing peers.
func (d *Daemon) RotateToken() (Status, error) {
	updated, err := config.RotateToken(d.opts.SettingsPath)
	if err != nil {
		return Status{}, err
	}

	d.mu.Lock()
	d.settings = updated
	lanSrv := d.lanSrv
	rc := d.relayClient
	d.mu.Unlock()

	if lanSrv != nil {
		lanSrv.SetToken(updated.Token)
		lanSrv.DisconnectClients()
	}
	if rc != nil && strings.TrimSpace(updated.RelayKey) != "" {
		if err := rc.UpdateRelayKey(updated.RelayKey); err != nil {
			return Status{}, err
		}
	}

	d.emit(Event{Type: "status_changed"})
	return d.Status(), nil
}

// TriggerVoice routes a remote voice trigger across LAN and Relay transports.
func (d *Daemon) TriggerVoice(ctx context.Context, req server.VoiceTriggerRequest) server.VoiceTriggerResult {
	action := strings.TrimSpace(req.Action)
	if action == "" {
		action = protocol.VoiceActionToggle
	}
	d.mu.RLock()
	lanSrv := d.lanSrv
	rc := d.relayClient
	prefDevice := d.settings.VoiceDevice
	d.mu.RUnlock()

	res := relayclient.RouteVoiceTriggerWithPreference(ctx, lanSrv, rc, action, req.Device, prefDevice)
	if !res.OK {
		d.notifyVoiceError(res.Code, res.Message)
	}
	if res.OK {
		nextListening := res.State == "listening" || res.State == "started"
		d.mu.Lock()
		changed := d.voiceListening != nextListening
		d.voiceListening = nextListening
		d.mu.Unlock()
		if changed {
			d.emit(Event{Type: "voice_changed"})
		}
	}
	return res
}

// History returns up to limit recent received text items, optionally filtered
// to entries whose content contains query.
func (d *Daemon) History(limit int, query string) ([]history.Entry, error) {
	if d.history == nil {
		return []history.Entry{}, nil
	}
	if q := strings.TrimSpace(query); q != "" {
		return d.history.Search(q, limit)
	}
	return d.history.List(limit)
}

// DeleteHistoryItem removes one entry and emits history_changed. It reports
// whether the entry existed.
func (d *Daemon) DeleteHistoryItem(id int64) (bool, error) {
	if d.history == nil {
		return false, nil
	}
	ok, err := d.history.Delete(id)
	if err != nil || !ok {
		return ok, err
	}
	d.emit(Event{Type: "history_changed"})
	return true, nil
}

// ClearHistory deletes all entries from history.db and emits history_changed.
func (d *Daemon) ClearHistory() error {
	if d.history == nil {
		return nil
	}
	if err := d.history.Clear(); err != nil {
		return err
	}
	d.emit(Event{Type: "history_changed"})
	return nil
}

// Stats returns aggregated usage statistics anchored at the current local time.
func (d *Daemon) Stats() (history.StatsSummary, error) {
	if d.history == nil {
		return (&history.Store{}).Stats(time.Now())
	}
	return d.history.Stats(time.Now())
}

// ResetStats clears all usage statistics and emits stats_changed.
func (d *Daemon) ResetStats() error {
	if d.history == nil {
		return nil
	}
	if err := d.history.ResetStats(); err != nil {
		return err
	}
	d.emit(Event{Type: "stats_changed"})
	return nil
}

// TestRelay probes a candidate relay URL + optional auth key.
func (d *Daemon) TestRelay(ctx context.Context, req RelayTestRequest) RelayTestResult {
	return d.probeRelay(ctx, req.URL, req.AuthKey)
}

func deduplicateDevices(devices []ConnectedDevice, activeTransport string) []ConnectedDevice {
	if len(devices) <= 1 {
		return devices
	}
	hasLAN := make(map[string]bool)
	hasRelay := make(map[string]bool)
	for _, dev := range devices {
		key := strings.ToLower(strings.TrimSpace(dev.Name))
		if key == "" {
			continue
		}
		if dev.Mode == config.ModeRelay {
			hasRelay[key] = true
		} else {
			hasLAN[key] = true
		}
	}
	prefer := activeTransport
	if prefer != config.ModeRelay {
		prefer = config.ModeLAN
	}
	out := make([]ConnectedDevice, 0, len(devices))
	for _, dev := range devices {
		key := strings.ToLower(strings.TrimSpace(dev.Name))
		if key != "" && hasLAN[key] && hasRelay[key] && dev.Mode != prefer {
			continue
		}
		out = append(out, dev)
	}
	return out
}

func markVoiceTarget(devices []ConnectedDevice, srv *server.Server, rc *relayclient.Client, preferredDevice string) {
	if len(devices) == 0 {
		return
	}
	targetName, targetMode, ok := relayclient.ResolveVoiceTargetWithPreference(srv, rc, preferredDevice)
	if !ok {
		return
	}
	wantName := strings.TrimSpace(targetName)
	fallbackIdx := -1
	for i := range devices {
		if !devices[i].VoiceCapable {
			continue
		}
		if wantName != "" && !strings.EqualFold(strings.TrimSpace(devices[i].Name), wantName) {
			continue
		}
		if devices[i].Mode == targetMode {
			devices[i].VoiceTarget = true
			return
		}
		if fallbackIdx < 0 {
			fallbackIdx = i
		}
	}
	if fallbackIdx >= 0 {
		devices[fallbackIdx].VoiceTarget = true
	}
}
