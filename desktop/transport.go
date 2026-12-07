package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/pairing"
	"github.com/yuler/airvoice/cli/paste"
	"github.com/yuler/airvoice/cli/protocol"
	"github.com/yuler/airvoice/cli/relayclient"
	"github.com/yuler/airvoice/cli/server"
)

// pickLANDeviceName chooses a stable primary LAN device label for the status
// strip. Prefer the newest client that already reported a hello name; if the
// newest socket is still unnamed, keep the previous label instead of wiping it.
func pickLANDeviceName(clients []server.ClientInfo, fallback string) string {
	for i := len(clients) - 1; i >= 0; i-- {
		if name := strings.TrimSpace(clients[i].DeviceName); name != "" {
			return name
		}
	}
	return strings.TrimSpace(fallback)
}

func (a *App) recomputeStatusLocked() {
	relayMode := resolveDesktopRelayMode(a.settings)
	st := ConnectionStatus{
		State:      "disconnected",
		Mode:       config.ModeLAN,
		Port:       a.port,
		RelayMode:  relayMode,
		RelayState: a.relayState,
		RelayHost:  a.relayHost,
		RelayError: a.relayError,
	}

	devices := make([]ConnectedDevice, 0, len(a.lanClients)+1)
	if len(a.lanClients) > 0 {
		for _, cl := range a.lanClients {
			addr := cl.RemoteAddr
			if host, _, err := net.SplitHostPort(addr); err == nil && host != "" {
				addr = host
			}
			if addr == "" && a.lanHost != "" && a.port > 0 {
				addr = fmt.Sprintf("%s:%d", a.lanHost, a.port)
			}
			devices = append(devices, ConnectedDevice{
				ID:           fmt.Sprintf("lan-%d", cl.ID),
				Name:         cl.DeviceName,
				Mode:         config.ModeLAN,
				Addr:         addr,
				VoiceCapable: cl.HasCapability(protocol.CapabilityVoiceTrigger),
			})
		}
	} else if a.lanConnected {
		addr := a.lanHost
		if addr != "" && a.port > 0 {
			addr = fmt.Sprintf("%s:%d", addr, a.port)
		}
		devices = append(devices, ConnectedDevice{
			ID:   "lan",
			Name: a.lanDevice,
			Mode: config.ModeLAN,
			Addr: addr,
		})
	}
	if a.relayState == string(relayclient.StateConnected) {
		relayCapable := false
		if a.relayClient != nil {
			if online, _, capable, _ := a.relayClient.PeerVoiceInfo(); online && capable {
				relayCapable = true
			}
		}
		devices = append(devices, ConnectedDevice{
			ID:           "relay",
			Name:         a.relayDevice,
			Mode:         config.ModeRelay,
			Addr:         a.relayHost,
			VoiceCapable: relayCapable,
		})
	}
	deduped := deduplicateTransportDevices(devices, a.activeTransport)
	markVoiceTarget(deduped, a.server, a.relayClient, a.settings.VoiceDevice)
	st.Devices = deduped

	lanUp := len(a.lanClients) > 0 || a.lanConnected
	relayUp := a.relayState == string(relayclient.StateConnected)
	switch {
	case lanUp && relayUp && a.activeTransport == config.ModeRelay:
		st.State = "connected"
		st.Mode = config.ModeRelay
		st.DeviceName = a.relayDevice
		st.Host = a.relayHost
	case lanUp:
		st.State = "connected"
		st.Mode = config.ModeLAN
		st.DeviceName = a.lanDevice
		st.Host = a.lanHost
	case relayUp:
		st.State = "connected"
		st.Mode = config.ModeRelay
		st.DeviceName = a.relayDevice
		st.Host = a.relayHost
	case a.lanRunning:
		st.State = "waiting"
		st.Mode = config.ModeLAN
	case a.relayClient != nil && a.relayState != "":
		st.State = a.relayState
		st.Mode = config.ModeRelay
		st.Host = a.relayHost
		if a.relayState == string(relayclient.StateError) {
			st.Error = a.relayError
		}
	}

	if !a.lanRunning {
		a.firewallHint = FirewallHint{}
		a.firewallGen++
	}
	a.status = st
}

// deduplicateTransportDevices removes a stale half-open ghost when the same
// device name is temporarily present on both LAN and Relay after a network
// switch (before the old socket hits its 90s PongWait timeout).
func deduplicateTransportDevices(devices []ConnectedDevice, activeTransport string) []ConnectedDevice {
	if len(devices) <= 1 {
		return devices
	}
	hasLAN := make(map[string]bool)
	hasRelay := make(map[string]bool)
	for _, d := range devices {
		key := strings.ToLower(strings.TrimSpace(d.Name))
		if key == "" {
			continue
		}
		if d.Mode == config.ModeRelay {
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
	for _, d := range devices {
		key := strings.ToLower(strings.TrimSpace(d.Name))
		if key != "" && hasLAN[key] && hasRelay[key] && d.Mode != prefer {
			continue
		}
		out = append(out, d)
	}
	return out
}

// markVoiceTarget flags the single connected device that would receive the
// next PC-triggered remote voice command.
func markVoiceTarget(devices []ConnectedDevice, srv *server.Server, rc *relayclient.Client, preferredDevice string) {
	if len(devices) == 0 {
		return
	}
	targetName, targetMode, ok := relayclient.ResolveVoiceTargetWithPreference(srv, rc, preferredDevice)
	if !ok && srv == nil && rc == nil {
		// Fallback for unit tests that populate lanClients without a live server/relay.
		pref := strings.TrimSpace(preferredDevice)
		if pref != "" {
			for i := range devices {
				if devices[i].VoiceCapable && strings.EqualFold(strings.TrimSpace(devices[i].Name), pref) {
					devices[i].VoiceTarget = true
					return
				}
			}
		}
		for i := range devices {
			if devices[i].VoiceCapable {
				devices[i].VoiceTarget = true
				return
			}
		}
		return
	}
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

func (a *App) setStatus(status ConnectionStatus) {
	a.mu.Lock()
	a.status = status
	if status.Mode != config.ModeLAN || (status.State != "waiting" && status.State != "connected") {
		a.firewallHint = FirewallHint{}
		a.firewallGen++
	}
	a.mu.Unlock()
	a.notifyStatusChange()
}

func (a *App) notifyStatusChange() {
	if a.tray != nil {
		a.tray.UpdateStatus()
	}
	a.notifyUI()
}

type pasteObserver struct {
	inner             paste.Paster
	onPermissionError func()
}

func (p *pasteObserver) Paste(text string) error {
	err := p.inner.Paste(text)
	if err != nil && paste.IsKeystrokePermissionError(err) && p.onPermissionError != nil {
		p.onPermissionError()
	}
	return err
}

func (p *pasteObserver) SendKey(combo paste.KeyCombo) error {
	ks, ok := p.inner.(paste.KeySender)
	if !ok {
		return fmt.Errorf("key input not supported by paster")
	}
	err := ks.SendKey(combo)
	if err != nil && paste.IsKeystrokePermissionError(err) && p.onPermissionError != nil {
		p.onPermissionError()
	}
	return err
}

func (p *pasteObserver) Name() string {
	return p.inner.Name()
}

func (a *App) ensurePaster() (paste.Paster, error) {
	a.mu.RLock()
	p := a.paster
	a.mu.RUnlock()
	if p != nil {
		return p, nil
	}

	created, err := paste.New()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize paster: %w", err)
	}
	wrapped := &pasteObserver{
		inner:             created,
		onPermissionError: a.emitPastePermissionError,
	}
	a.mu.Lock()
	if a.paster == nil {
		a.paster = wrapped
	} else {
		wrapped = nil
		created = a.paster
	}
	a.mu.Unlock()
	if wrapped != nil {
		return wrapped, nil
	}
	return created, nil
}

func (a *App) startActiveTransport(allowFallback bool) error {
	a.mu.RLock()
	relayMode := resolveDesktopRelayMode(a.settings)
	port := a.settings.Port
	a.mu.RUnlock()

	lanErr := a.startServer(port, allowFallback)
	if relayMode == config.RelayModeOff {
		return lanErr
	}
	relayErr := a.startRelay()
	if lanErr != nil && relayErr != nil {
		return lanErr
	}
	return nil
}

func (a *App) applyCredentials(newToken, newRelayKey string, disconnect bool) {
	newToken = strings.TrimSpace(newToken)
	newRelayKey = strings.TrimSpace(newRelayKey)

	a.mu.Lock()
	tokenChanged := newToken != "" && newToken != a.token
	relayChanged := newRelayKey != "" && newRelayKey != a.relayKey
	if !tokenChanged && !relayChanged {
		a.mu.Unlock()
		return
	}
	if tokenChanged {
		a.token = newToken
		a.settings.Token = newToken
	}
	if relayChanged {
		a.relayKey = newRelayKey
		a.settings.RelayKey = newRelayKey
	}
	srv := a.server
	rc := a.relayClient
	a.mu.Unlock()

	if srv != nil && tokenChanged {
		srv.SetToken(newToken)
		if disconnect {
			srv.DisconnectClients()
		}
	}
	if rc != nil && relayChanged {
		_ = rc.UpdateRelayKey(newRelayKey)
	}

	a.emitLog("[airvoice] pairing credentials refreshed")
	a.emitPairingChanged()
	a.notifyUI()
}

func (a *App) StartServer(port int) error {
	return a.startServer(port, false)
}

func (a *App) startServer(preferredPort int, allowFallback bool) error {
	ln, port, err := server.ListenAvailable(preferredPort, allowFallback)
	if err != nil {
		return err
	}
	listenerOwned := true
	defer func() {
		if listenerOwned {
			_ = ln.Close()
		}
	}()

	a.mu.Lock()
	if a.server != nil {
		a.mu.Unlock()
		return fmt.Errorf("server already running")
	}
	a.port = port
	lock := a.instanceLock
	a.lanRunning = true
	a.lanConnected = false
	a.lanClients = nil
	a.lanDevice = ""
	a.lanHost = ""
	a.recomputeStatusLocked()
	a.mu.Unlock()
	if lock != nil {
		_ = lock.SetPort(port)
	}
	if port != preferredPort {
		a.emitLog(fmt.Sprintf("[airvoice] port %d is in use, listening on %d instead", preferredPort, port))
		a.emitPairingChanged()
	}
	a.notifyStatusChange()

	paster, err := a.ensurePaster()
	if err != nil {
		a.mu.Lock()
		a.lanRunning = false
		a.recomputeStatusLocked()
		a.mu.Unlock()
		a.notifyStatusChange()
		return err
	}

	a.emitLog(fmt.Sprintf("[airvoice] listening on :%d (health: /health, ws: /ws)", port))
	a.scheduleFirewallCheck(port)

	srv := server.New(server.Config{
		Addr:     fmt.Sprintf(":%d", port),
		Port:     port,
		Hostname: getLocalHostname(),
		Paster:   paster,
		OnTextReceived: func(content, device string) {
			if a.history != nil {
				_ = a.history.Add(content, device)
			}
			a.mu.Lock()
			changed := a.activeTransport != config.ModeLAN
			a.activeTransport = config.ModeLAN
			if changed {
				a.recomputeStatusLocked()
			}
			a.mu.Unlock()
			if changed {
				a.notifyStatusChange()
			}
			a.emitLog(content)
			a.setVoiceListening(false)
			a.noteIncoming()
		},
		OnConnect: func(string) {
			host := ""
			if ip, err := pairing.LocalIPv4(); err == nil {
				host = ip
			}
			a.mu.Lock()
			a.lanConnected = true
			// OnConnect runs before OnClientsChange for the new socket. Clearing
			// lanDevice here would wipe the name of any already-connected phone
			// when a second client joins.
			if len(a.lanClients) == 0 {
				a.lanDevice = ""
			}
			a.lanHost = host
			a.activeTransport = config.ModeLAN
			a.recomputeStatusLocked()
			a.mu.Unlock()
			a.notifyStatusChange()
		},
		OnHello: func(device, _ string) {
			name := strings.TrimSpace(device)
			if name == "" {
				return
			}
			a.mu.Lock()
			if a.lanConnected {
				a.lanDevice = name
				a.activeTransport = config.ModeLAN
				a.recomputeStatusLocked()
			}
			a.mu.Unlock()
			a.notifyStatusChange()
		},
		OnDisconnect: func() {
			a.mu.Lock()
			a.lanConnected = false
			a.lanClients = nil
			a.lanDevice = ""
			a.lanHost = ""
			a.recomputeStatusLocked()
			a.mu.Unlock()
			a.setVoiceListening(false)
			a.notifyStatusChange()
		},
		OnVoiceTrigger: func(ctx context.Context, req server.VoiceTriggerRequest) server.VoiceTriggerResult {
			return a.TriggerVoice(ctx, req.Action, req.Device)
		},
		OnClientsChange: func(clients []server.ClientInfo) {
			a.mu.Lock()
			a.lanClients = append([]server.ClientInfo(nil), clients...)
			a.lanConnected = len(clients) > 0
			if len(clients) > 0 {
				a.lanDevice = pickLANDeviceName(clients, a.lanDevice)
			} else {
				a.lanDevice = ""
				a.lanHost = ""
			}
			a.recomputeStatusLocked()
			a.mu.Unlock()
			a.notifyStatusChange()
		},
	})

	a.mu.Lock()
	if a.server != nil {
		a.mu.Unlock()
		return fmt.Errorf("server already running")
	}
	token := a.token
	a.server = srv
	a.mu.Unlock()
	srv.SetToken(token)

	listenerOwned = false
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			a.mu.Lock()
			if a.server == srv {
				a.server = nil
				a.lanRunning = false
				a.lanConnected = false
				a.lanClients = nil
				a.lanDevice = ""
				a.lanHost = ""
				a.recomputeStatusLocked()
			}
			a.mu.Unlock()
			a.notifyStatusChange()
		}
	}()

	return nil
}

func (a *App) startRelay() error {
	a.mu.RLock()
	if a.relayClient != nil {
		a.mu.RUnlock()
		return fmt.Errorf("relay client already running")
	}
	relayMode := resolveDesktopRelayMode(a.settings)
	relayURL := a.resolvedRelayURL(relayMode, a.settings.RelayURL)
	authKey := ""
	if relayMode == config.RelayModeCustom {
		authKey = strings.TrimSpace(a.settings.RelayAuthKey)
	}
	a.mu.RUnlock()

	relayKey, err := a.ensureRelayKey()
	if err != nil {
		return err
	}

	relayHost := relayclient.RelayHost(relayURL)
	a.mu.Lock()
	a.relayState = string(relayclient.StateConnecting)
	a.relayHost = relayHost
	a.relayDevice = ""
	a.relayError = ""
	a.recomputeStatusLocked()
	a.mu.Unlock()
	a.notifyStatusChange()

	paster, err := a.ensurePaster()
	if err != nil {
		a.mu.Lock()
		a.relayState = string(relayclient.StateError)
		a.relayError = err.Error()
		a.recomputeStatusLocked()
		a.mu.Unlock()
		a.notifyStatusChange()
		return err
	}

	var client *relayclient.Client
	client, err = relayclient.New(relayclient.Config{
		RelayURL: relayURL,
		RelayKey: relayKey,
		AuthKey:  authKey,
		Hostname: getLocalHostname(),
		Paster:   paster,
		OnTextReceived: func(content, device string) {
			if a.history != nil {
				_ = a.history.Add(content, device)
			}
			a.mu.Lock()
			changed := a.activeTransport != config.ModeRelay
			a.activeTransport = config.ModeRelay
			if changed {
				a.recomputeStatusLocked()
			}
			a.mu.Unlock()
			if changed {
				a.notifyStatusChange()
			}
			a.emitLog(content)
			a.setVoiceListening(false)
			a.noteIncoming()
		},
		OnStateChange: func(state relayclient.RelayState, detail string) {
			a.mu.Lock()
			if a.relayClient != client {
				a.mu.Unlock()
				return
			}
			a.relayState = string(state)
			a.relayHost = relayHost
			switch state {
			case relayclient.StateConnected:
				a.relayDevice = detail
				a.relayError = ""
				a.activeTransport = config.ModeRelay
			case relayclient.StateError:
				a.relayDevice = ""
				a.relayError = detail
			default:
				a.relayDevice = ""
				a.relayError = ""
			}
			a.recomputeStatusLocked()
			a.mu.Unlock()
			a.notifyStatusChange()
		},
		OnRelayError: func(code, message string) {
			a.emitRelayError(code, message)
		},
	})
	if err != nil {
		a.mu.Lock()
		a.relayState = string(relayclient.StateError)
		a.relayError = err.Error()
		a.recomputeStatusLocked()
		a.mu.Unlock()
		a.notifyStatusChange()
		return err
	}

	a.mu.Lock()
	if a.relayClient != nil {
		a.mu.Unlock()
		return fmt.Errorf("relay client already running")
	}
	a.relayClient = client
	a.mu.Unlock()

	client.Start()
	return nil
}

func (a *App) stopLAN() {
	a.mu.Lock()
	srv := a.server
	a.server = nil
	a.lanRunning = false
	a.lanConnected = false
	a.lanClients = nil
	a.lanDevice = ""
	a.lanHost = ""
	a.clearFirewallHintLocked()
	a.recomputeStatusLocked()
	a.mu.Unlock()
	if srv != nil {
		_ = srv.Close()
	}
	a.notifyStatusChange()
}

func (a *App) stopRelay() {
	a.mu.Lock()
	rc := a.relayClient
	a.relayClient = nil
	a.relayState = ""
	a.relayDevice = ""
	a.relayHost = ""
	a.relayError = ""
	a.recomputeStatusLocked()
	a.mu.Unlock()
	if rc != nil {
		_ = rc.Close()
	}
	a.notifyStatusChange()
}

// DisconnectClients disconnects active clients on both LAN and Relay transports.
func (a *App) DisconnectClients() {
	a.mu.RLock()
	srv := a.server
	rc := a.relayClient
	a.mu.RUnlock()

	if srv != nil {
		srv.DisconnectClients()
	}
	if rc != nil {
		rc.Reconnect()
	}
	a.mu.Lock()
	a.lanConnected = false
	a.lanClients = nil
	a.lanDevice = ""
	a.lanHost = ""
	if rc != nil && a.relayState == string(relayclient.StateConnected) {
		a.relayState = string(relayclient.StateWaiting)
		a.relayDevice = ""
	}
	a.recomputeStatusLocked()
	a.mu.Unlock()
	a.notifyStatusChange()
}

// StopServer stops both the LAN server and the Relay client.
func (a *App) StopServer() error {
	a.mu.Lock()
	srv := a.server
	rc := a.relayClient
	hotkeyMgr := a.voiceHotkey
	a.server = nil
	a.relayClient = nil
	a.lanRunning = false
	a.lanConnected = false
	a.lanClients = nil
	a.lanDevice = ""
	a.lanHost = ""
	a.relayState = ""
	a.relayDevice = ""
	a.relayHost = ""
	a.relayError = ""
	a.clearFirewallHintLocked()
	a.recomputeStatusLocked()
	a.mu.Unlock()

	if hotkeyMgr != nil {
		hotkeyMgr.Clear()
	}
	a.setVoiceListening(false)
	a.notifyStatusChange()

	var firstErr error
	if rc != nil {
		if err := rc.Close(); err != nil {
			firstErr = err
		}
	}
	if srv != nil {
		if err := srv.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
