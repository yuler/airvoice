package daemon

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/firewall"
	"github.com/yuler/airvoice/cli/history"
	"github.com/yuler/airvoice/cli/instance"
	"github.com/yuler/airvoice/cli/notify"
	"github.com/yuler/airvoice/cli/paste"
	"github.com/yuler/airvoice/cli/relayclient"
	"github.com/yuler/airvoice/cli/server"
)

// Options configures a Daemon instance.
type Options struct {
	SettingsPath  string
	SocketPath    string
	HistoryPath   string
	Version       string
	Channel       string
	Hostname      string
	Paster        paste.Paster
	Lock          *instance.Lock
	CheckFirewall func(ctx context.Context, port int) firewall.Result
	ProbeRelay    func(ctx context.Context, rawURL, authKey string) RelayTestResult
	// Notifier shows voice trigger failures as transient desktop notifications.
	// Nil disables notifications.
	Notifier *notify.Notifier
}

// Daemon hosts Airvoice's LAN server, optional E2E Relay client, shared SQLite
// history store, and local Unix socket HTTP+SSE control API.
type Daemon struct {
	opts          Options
	history       *history.Store
	checkFirewall func(ctx context.Context, port int) firewall.Result
	probeRelay    func(ctx context.Context, rawURL, authKey string) RelayTestResult

	mu              sync.RWMutex
	runCtx          context.Context
	settings        config.Settings
	lanSrv          *server.Server
	lanPort         int
	lanRunning      bool
	lanError        string
	lanClients      []server.ClientInfo
	relayClient     *relayclient.Client
	relayCancel     context.CancelFunc
	relayState      string
	relayDevice     string
	relayError      string
	activeTransport string
	voiceListening  bool
	firewallStatus  FirewallStatus

	subMu       sync.Mutex
	subscribers map[chan Event]struct{}

	sockServer *http.Server
	sockLn     net.Listener
}

// New constructs a Daemon from opts.
func New(opts Options) (*Daemon, error) {
	if strings.TrimSpace(opts.SettingsPath) == "" {
		opts.SettingsPath = config.Path()
	}
	if strings.TrimSpace(opts.SocketPath) == "" {
		opts.SocketPath = SocketPath()
	}
	if strings.TrimSpace(opts.HistoryPath) == "" {
		opts.HistoryPath = history.DefaultPath()
	}
	if strings.TrimSpace(opts.Hostname) == "" {
		h, _ := os.Hostname()
		if h == "" {
			h = "PC"
		}
		opts.Hostname = h
	}
	if opts.Paster == nil {
		p, err := paste.New()
		if err != nil {
			return nil, fmt.Errorf("initialize paster: %w", err)
		}
		opts.Paster = p
	}
	if opts.CheckFirewall == nil {
		opts.CheckFirewall = firewall.Check
	}
	if opts.ProbeRelay == nil {
		opts.ProbeRelay = ProbeRelay
	}

	hist, err := history.Open(opts.HistoryPath)
	if err != nil {
		return nil, fmt.Errorf("open history store: %w", err)
	}

	s, err := config.EnsureToken(opts.SettingsPath)
	if err != nil {
		_ = hist.Close()
		return nil, fmt.Errorf("load settings: %w", err)
	}
	if config.EffectiveRelayMode(s) != config.RelayModeOff {
		s, err = config.EnsureRelayKey(opts.SettingsPath)
		if err != nil {
			_ = hist.Close()
			return nil, fmt.Errorf("ensure relay key: %w", err)
		}
	}

	return &Daemon{
		opts:          opts,
		history:       hist,
		checkFirewall: opts.CheckFirewall,
		probeRelay:    opts.ProbeRelay,
		settings:      s,
		subscribers:   make(map[chan Event]struct{}),
	}, nil
}

// Run starts transports, credential watcher, and the Unix socket control API,
// blocking until ctx is cancelled.
func (d *Daemon) Run(ctx context.Context) error {
	d.mu.Lock()
	d.runCtx = ctx
	d.mu.Unlock()

	ln, err := listenUnixSocket(d.opts.SocketPath)
	if err != nil {
		d.Close()
		return err
	}

	sockSrv := &http.Server{
		Handler:     d.socketMux(ctx),
		ReadTimeout: 10 * time.Second,
		IdleTimeout: 120 * time.Second,
	}
	d.mu.Lock()
	d.sockLn = ln
	d.sockServer = sockSrv
	d.mu.Unlock()

	d.startTransports(ctx)

	d.mu.RLock()
	curToken := d.settings.Token
	curRelayKey := d.settings.RelayKey
	d.mu.RUnlock()

	go config.WatchCredentials(ctx, d.opts.SettingsPath, time.Second, curToken, curRelayKey, func(updated config.Settings) {
		d.applyExternalCredentials(updated)
	})

	go func() {
		<-ctx.Done()
		d.stopTransports()
		_ = sockSrv.Close()
		_ = os.Remove(d.opts.SocketPath)
	}()

	err = sockSrv.Serve(ln)
	d.Close()
	if err != nil && !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, net.ErrClosed) {
		return err
	}
	return nil
}

// Close releases transports, Unix socket, and history database resources.
func (d *Daemon) Close() {
	d.stopTransports()
	d.mu.Lock()
	srv := d.sockServer
	d.sockServer = nil
	ln := d.sockLn
	d.sockLn = nil
	d.mu.Unlock()
	if srv != nil {
		_ = srv.Close()
	}
	if ln != nil {
		_ = ln.Close()
	}
	_ = os.Remove(d.opts.SocketPath)
	if d.history != nil {
		_ = d.history.Close()
	}
}

func (d *Daemon) startTransports(ctx context.Context) {
	d.mu.RLock()
	s := d.settings
	d.mu.RUnlock()

	preferredPort := config.ResolvePort(s.Port)
	ln, boundPort, listenErr := server.ListenAvailable(preferredPort, true)

	var lanSrv *server.Server
	if listenErr != nil {
		d.mu.Lock()
		d.lanSrv = nil
		d.lanPort = 0
		d.lanRunning = false
		d.lanError = listenErr.Error()
		d.lanClients = nil
		d.firewallStatus = FirewallStatus{}
		d.mu.Unlock()
	} else {
		if d.opts.Lock != nil {
			_ = d.opts.Lock.SetPort(boundPort)
		}
		lanSrv = server.New(server.Config{
			Addr:     fmt.Sprintf("0.0.0.0:%d", boundPort),
			Port:     boundPort,
			Hostname: d.opts.Hostname,
			Version:  d.opts.Version,
			Paster:   d.opts.Paster,
			OnTextReceived: func(content, device string) {
				d.onTextReceived(config.ModeLAN, content, device)
			},
			OnClientsChange: func(clients []server.ClientInfo) {
				d.mu.Lock()
				d.lanClients = clients
				if len(clients) > 0 {
					d.activeTransport = config.ModeLAN
				}
				d.mu.Unlock()
				d.emit(Event{Type: "status_changed"})
			},
		})
		lanSrv.SetToken(s.Token)
		lanSrv.SetVoiceTriggerHandler(func(tCtx context.Context, req server.VoiceTriggerRequest) server.VoiceTriggerResult {
			return d.TriggerVoice(tCtx, req)
		})

		d.mu.Lock()
		d.lanSrv = lanSrv
		d.lanPort = boundPort
		d.lanRunning = true
		d.lanError = ""
		d.mu.Unlock()

		go func(srv *server.Server, l net.Listener) {
			if err := srv.Serve(l); err != nil && !errors.Is(err, http.ErrServerClosed) {
				d.mu.Lock()
				if d.lanSrv == srv {
					d.lanRunning = false
					d.lanError = err.Error()
				}
				d.mu.Unlock()
				d.emit(Event{Type: "status_changed"})
			}
		}(lanSrv, ln)

		go d.RefreshFirewall(ctx)
	}

	d.startRelayTransport(ctx)
	d.emit(Event{Type: "status_changed"})
}

func (d *Daemon) startRelayTransport(ctx context.Context) {
	d.mu.RLock()
	s := d.settings
	d.mu.RUnlock()

	relayMode := config.EffectiveRelayMode(s)
	if relayMode == config.RelayModeOff {
		d.mu.Lock()
		d.relayClient = nil
		d.relayCancel = nil
		d.relayState = ""
		d.relayDevice = ""
		d.relayError = ""
		d.mu.Unlock()
		return
	}

	relayURL := config.ResolveRelayURLForMode(relayMode, "", s.RelayURL)
	if strings.TrimSpace(s.RelayKey) == "" {
		updated, err := config.EnsureRelayKey(d.opts.SettingsPath)
		if err == nil {
			s = updated
			d.mu.Lock()
			d.settings = s
			d.mu.Unlock()
		}
	}

	rc, err := relayclient.New(relayclient.Config{
		RelayURL: relayURL,
		RelayKey: s.RelayKey,
		AuthKey:  strings.TrimSpace(s.RelayAuthKey),
		Hostname: d.opts.Hostname,
		Version:  d.opts.Version,
		Paster:   d.opts.Paster,
		OnStateChange: func(state relayclient.RelayState, detail string) {
			d.mu.Lock()
			d.relayState = string(state)
			if state == relayclient.StateError {
				d.relayError = detail
			} else {
				d.relayError = ""
			}
			if state != relayclient.StateConnected {
				d.relayDevice = ""
			}
			d.mu.Unlock()
			d.emit(Event{Type: "status_changed"})
		},
		OnPeerStatus: func(online bool, device string) {
			d.mu.Lock()
			if online {
				d.relayDevice = strings.TrimSpace(device)
				d.activeTransport = config.ModeRelay
			} else {
				d.relayDevice = ""
			}
			d.mu.Unlock()
			d.emit(Event{Type: "status_changed"})
		},
		OnTextReceived: func(content, device string) {
			d.onTextReceived(config.ModeRelay, content, device)
		},
		OnAuthError: func(statusCode int, message string) {
			d.mu.Lock()
			d.relayState = string(relayclient.StateError)
			d.relayError = fmt.Sprintf("HTTP %d: %s", statusCode, message)
			d.mu.Unlock()
			d.emit(Event{Type: "status_changed"})
		},
	})
	if err != nil {
		d.mu.Lock()
		d.relayClient = nil
		d.relayCancel = nil
		d.relayState = string(relayclient.StateError)
		d.relayError = err.Error()
		d.mu.Unlock()
		return
	}

	relayCtx, relayCancel := context.WithCancel(ctx)
	d.mu.Lock()
	d.relayClient = rc
	d.relayCancel = relayCancel
	d.relayState = string(relayclient.StateConnecting)
	d.relayError = ""
	d.mu.Unlock()

	go func(client *relayclient.Client, rCtx context.Context) {
		if runErr := client.Run(rCtx); runErr != nil && rCtx.Err() == nil {
			d.mu.Lock()
			if d.relayClient == client {
				d.relayState = string(relayclient.StateError)
				d.relayError = runErr.Error()
			}
			d.mu.Unlock()
			d.emit(Event{Type: "status_changed"})
		}
	}(rc, relayCtx)
}

func (d *Daemon) stopTransports() {
	d.mu.Lock()
	lanSrv := d.lanSrv
	d.lanSrv = nil
	d.lanRunning = false
	d.lanClients = nil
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
	if lanSrv != nil {
		_ = lanSrv.Close()
	}
}

func (d *Daemon) onTextReceived(mode, content, device string) {
	if d.history != nil && strings.TrimSpace(content) != "" {
		_ = d.history.Add(content, device)
	}
	d.mu.Lock()
	d.activeTransport = mode
	wasListening := d.voiceListening
	d.voiceListening = false
	d.mu.Unlock()

	if wasListening {
		d.emit(Event{Type: "voice_changed"})
	}
	if strings.TrimSpace(content) != "" {
		d.emit(Event{Type: "text_received"})
	}
	d.emit(Event{Type: "history_changed"})
}

// notifyVoiceError shows a failed voice trigger as a transient notification in
// the saved UI language without blocking the trigger response.
func (d *Daemon) notifyVoiceError(code, message string) {
	if d.opts.Notifier == nil {
		return
	}
	d.mu.RLock()
	lang := notify.ResolveLanguage(d.settings.Language)
	d.mu.RUnlock()
	go d.opts.Notifier.Send(notify.VoiceErrorText(lang, code, message))
}

func (d *Daemon) applyExternalCredentials(updated config.Settings) {
	d.mu.Lock()
	newToken := strings.TrimSpace(updated.Token)
	newKey := strings.TrimSpace(updated.RelayKey)
	changed := false
	if newToken != "" && newToken != d.settings.Token {
		d.settings.Token = newToken
		if d.lanSrv != nil {
			d.lanSrv.SetToken(newToken)
			d.lanSrv.DisconnectClients()
		}
		changed = true
	}
	rc := d.relayClient
	if newKey != "" && newKey != d.settings.RelayKey {
		d.settings.RelayKey = newKey
		changed = true
	}
	d.mu.Unlock()

	if rc != nil && newKey != "" {
		_ = rc.UpdateRelayKey(newKey)
	}
	if changed {
		d.emit(Event{Type: "status_changed"})
	}
}

// RefreshFirewall probes Linux UFW/firewalld status for the active LAN port.
func (d *Daemon) RefreshFirewall(ctx context.Context) {
	d.mu.RLock()
	port := d.lanPort
	running := d.lanRunning
	d.mu.RUnlock()

	if !running || port <= 0 {
		d.mu.Lock()
		d.firewallStatus = FirewallStatus{}
		d.mu.Unlock()
		return
	}

	res := d.checkFirewall(ctx, port)
	next := FirewallStatus{
		LikelyBlocked: res.LikelyBlocked,
		Frontend:      string(res.Frontend),
		Port:          res.Port,
		AllowCommand:  res.AllowCommand,
	}

	d.mu.Lock()
	changed := d.firewallStatus != next
	d.firewallStatus = next
	d.mu.Unlock()

	if changed {
		d.emit(Event{Type: "status_changed"})
	}
}

func (d *Daemon) subscribe() (chan Event, func()) {
	ch := make(chan Event, 16)
	d.subMu.Lock()
	d.subscribers[ch] = struct{}{}
	d.subMu.Unlock()
	return ch, func() {
		d.subMu.Lock()
		if _, ok := d.subscribers[ch]; ok {
			delete(d.subscribers, ch)
			close(ch)
		}
		d.subMu.Unlock()
	}
}

func (d *Daemon) emit(ev Event) {
	d.subMu.Lock()
	for ch := range d.subscribers {
		select {
		case ch <- ev:
		default:
		}
	}
	d.subMu.Unlock()
}
