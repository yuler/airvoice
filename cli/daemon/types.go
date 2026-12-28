package daemon

import (
	"os"
	"path/filepath"
	"strings"
)

// ConnectedDevice describes one active mobile client on LAN or Relay.
type ConnectedDevice struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Mode         string `json:"mode"`
	Addr         string `json:"addr,omitempty"`
	VoiceCapable bool   `json:"voice_capable"`
	VoiceTarget  bool   `json:"voice_target"`
}

// FirewallStatus reports native Linux firewall (UFW / firewalld) reachability hints.
type FirewallStatus struct {
	LikelyBlocked bool   `json:"likely_blocked"`
	Frontend      string `json:"frontend,omitempty"`
	Port          int    `json:"port,omitempty"`
	AllowCommand  string `json:"allow_command,omitempty"`
}

// Status is the JSON snapshot returned by GET /status on the daemon Unix socket.
type Status struct {
	DaemonVersion  string `json:"daemon_version"`
	Channel        string `json:"channel,omitempty"`
	Hostname       string `json:"hostname"`
	State          string `json:"state"` // "connected" | "waiting" | "connecting" | "disconnected" | "error"
	Mode           string `json:"mode"`  // "lan" | "relay"
	Port           int    `json:"port"`
	ConfiguredPort int    `json:"configured_port"`
	LANAddr        string `json:"lan_addr,omitempty"`
	LANRunning     bool   `json:"lan_running"`
	LANError       string `json:"lan_error,omitempty"`
	RelayMode      string `json:"relay_mode"` // "off" | "official" | "custom"
	RelayURL       string `json:"relay_url,omitempty"`
	RelayHasAuth   bool   `json:"relay_has_auth"`
	RelayState     string `json:"relay_state,omitempty"`
	RelayError     string `json:"relay_error,omitempty"`
	VoiceDevice    string `json:"voice_device,omitempty"`
	VoiceListening bool   `json:"voice_listening"`
	PasteBackend   string `json:"paste_backend,omitempty"`
	// Language is the saved UI language: "" (default English), "en-US",
	// "zh-CN", or "system" (follow the desktop environment).
	Language     string            `json:"language"`
	HistoryTotal int               `json:"history_total"`
	Devices      []ConnectedDevice `json:"devices"`
	Firewall     FirewallStatus    `json:"firewall"`
}

// PairingInfo is returned by GET /pairing for in-process QR rendering.
type PairingInfo struct {
	Mode       string `json:"mode"` // "lan" | "relay"
	QRPayload  string `json:"qr_payload"`
	PairingURI string `json:"pairing_uri"`
	LANWS      string `json:"lan_ws,omitempty"`
	RelayURL   string `json:"relay_url,omitempty"`
	Hostname   string `json:"hostname"`
	Port       int    `json:"port,omitempty"`
}

// ConfigUpdateRequest is the JSON body accepted by POST /config.
type ConfigUpdateRequest struct {
	Port         *int    `json:"port,omitempty"`
	RelayMode    *string `json:"relay_mode,omitempty"`
	RelayURL     *string `json:"relay_url,omitempty"`
	RelayAuthKey *string `json:"relay_auth_key,omitempty"`
	VoiceDevice  *string `json:"voice_device,omitempty"`
	Language     *string `json:"language,omitempty"`
}

// RelayTestRequest is the JSON body accepted by POST /relay/test.
type RelayTestRequest struct {
	URL     string `json:"url"`
	AuthKey string `json:"auth_key,omitempty"`
}

// RelayTestResult is returned by POST /relay/test.
type RelayTestResult struct {
	OK        bool   `json:"ok"`
	Status    int    `json:"status,omitempty"`
	LatencyMS int64  `json:"latency_ms,omitempty"`
	Error     string `json:"error,omitempty"`
}

// Event is pushed over GET /events SSE.
type Event struct {
	Type string `json:"type"`
}

// SocketPath returns the daemon Unix domain socket path.
// Order: AIRVOICE_SOCKET env -> $XDG_STATE_HOME/airvoice/daemon.sock -> ~/.local/state/airvoice/daemon.sock.
func SocketPath() string {
	if env := strings.TrimSpace(os.Getenv("AIRVOICE_SOCKET")); env != "" {
		return env
	}
	stateHome := strings.TrimSpace(os.Getenv("XDG_STATE_HOME"))
	if stateHome == "" {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			home = "."
		}
		stateHome = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(stateHome, "airvoice", "daemon.sock")
}
