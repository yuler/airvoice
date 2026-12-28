package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/firewall"
	"github.com/yuler/airvoice/cli/history"
)

type stubPaster struct{}

func (stubPaster) Name() string        { return "stub" }
func (stubPaster) Paste(string) error  { return nil }

func newUnixClient(socketPath string) *http.Client {
	return &http.Client{
		Timeout: 3 * time.Second,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				var d net.Dialer
				return d.DialContext(ctx, "unix", socketPath)
			},
		},
	}
}

func TestDaemonSocketEndpoints(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	socketPath := filepath.Join(dir, "daemon.sock")
	historyPath := filepath.Join(dir, "history.db")

	d, err := New(Options{
		SettingsPath: settingsPath,
		SocketPath:   socketPath,
		HistoryPath:  historyPath,
		Version:      "0.9.9-test",
		Channel:      "dev",
		Hostname:     "test-host",
		Paster:       stubPaster{},
		CheckFirewall: func(_ context.Context, port int) firewall.Result {
			return firewall.Result{
				LikelyBlocked: true,
				Frontend:      firewall.FrontendUFW,
				Port:          port,
				AllowCommand:  firewall.AllowCommand(firewall.FrontendUFW, port),
			}
		},
		ProbeRelay: func(_ context.Context, rawURL, _ string) RelayTestResult {
			return RelayTestResult{OK: true, Status: 101, LatencyMS: 12}
		},
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- d.Run(ctx)
	}()
	defer func() {
		cancel()
		<-errCh
	}()

	client := newUnixClient(socketPath)

	// Wait for socket readiness.
	var status Status
	deadline := time.Now().Add(3 * time.Second)
	for {
		resp, err := client.Get("http://localhost/status")
		if err == nil {
			defer resp.Body.Close()
			if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
				t.Fatalf("decode /status: %v", err)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("daemon socket never became ready: %v", err)
		}
		time.Sleep(25 * time.Millisecond)
	}

	if status.DaemonVersion != "0.9.9-test" || status.Hostname != "test-host" {
		t.Fatalf("unexpected status identity: %+v", status)
	}
	if !status.LANRunning || status.Port <= 0 {
		t.Fatalf("expected running LAN server, got %+v", status)
	}

	// GET /pairing
	resp, err := client.Get("http://localhost/pairing")
	if err != nil {
		t.Fatalf("GET /pairing: %v", err)
	}
	var pair PairingInfo
	if err := json.NewDecoder(resp.Body).Decode(&pair); err != nil {
		t.Fatalf("decode /pairing: %v", err)
	}
	resp.Body.Close()
	if pair.Mode != config.ModeLAN || pair.QRPayload == "" {
		t.Fatalf("unexpected pairing info: %+v", pair)
	}

	// Simulate incoming text and verify GET/DELETE /history.
	d.onTextReceived(config.ModeLAN, "hello omarchy", "iPhone")
	resp, err = client.Get("http://localhost/history?limit=5")
	if err != nil {
		t.Fatalf("GET /history: %v", err)
	}
	var items []history.Entry
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		t.Fatalf("decode /history: %v", err)
	}
	resp.Body.Close()
	if len(items) != 1 || items[0].Content != "hello omarchy" {
		t.Fatalf("unexpected history items: %+v", items)
	}

	req, _ := http.NewRequest(http.MethodDelete, "http://localhost/history", nil)
	resp, err = client.Do(req)
	if err != nil || resp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE /history: err=%v resp=%v", err, resp)
	}
	resp.Body.Close()

	// GET /stats should retain usage stats after DELETE /history.
	resp, err = client.Get("http://localhost/stats")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /stats: err=%v resp=%v", err, resp)
	}
	var stats history.StatsSummary
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		t.Fatalf("decode /stats: %v", err)
	}
	resp.Body.Close()
	if stats.TotalCount != 1 || stats.TotalChars != int64(len("hello omarchy")) || len(stats.Devices) != 1 || stats.Devices[0].Device != "iPhone" {
		t.Fatalf("unexpected stats after history clear: %+v", stats)
	}

	// DELETE /stats resets usage stats.
	req, _ = http.NewRequest(http.MethodDelete, "http://localhost/stats", nil)
	resp, err = client.Do(req)
	if err != nil || resp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE /stats: err=%v resp=%v", err, resp)
	}
	resp.Body.Close()

	resp, err = client.Get("http://localhost/stats")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /stats after reset: err=%v resp=%v", err, resp)
	}
	var clearedStats history.StatsSummary
	if err := json.NewDecoder(resp.Body).Decode(&clearedStats); err != nil {
		t.Fatalf("decode cleared /stats: %v", err)
	}
	resp.Body.Close()
	if clearedStats.TotalCount != 0 || clearedStats.TotalChars != 0 || len(clearedStats.Devices) != 0 {
		t.Fatalf("expected zeroed stats after reset, got %+v", clearedStats)
	}

	// POST /config -> voiceDevice
	body, _ := json.Marshal(map[string]any{"voice_device": "iPhone 16"})
	resp, err = client.Post("http://localhost/config", "application/json", bytes.NewReader(body))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /config: err=%v resp=%v", err, resp)
	}
	var updated Status
	if err := json.NewDecoder(resp.Body).Decode(&updated); err != nil {
		t.Fatalf("decode /config: %v", err)
	}
	resp.Body.Close()
	if updated.VoiceDevice != "iPhone 16" {
		t.Fatalf("VoiceDevice = %q, want iPhone 16", updated.VoiceDevice)
	}

	// POST /token/rotate
	oldSettings, _ := config.Load(settingsPath)
	resp, err = client.Post("http://localhost/token/rotate", "application/json", nil)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /token/rotate: err=%v resp=%v", err, resp)
	}
	resp.Body.Close()
	newSettings, _ := config.Load(settingsPath)
	if newSettings.Token == oldSettings.Token {
		t.Fatalf("expected rotated token to differ from %q", oldSettings.Token)
	}

	// POST /relay/test
	probeBody, _ := json.Marshal(RelayTestRequest{URL: "wss://relay.example.com/ws"})
	resp, err = client.Post("http://localhost/relay/test", "application/json", bytes.NewReader(probeBody))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /relay/test: err=%v resp=%v", err, resp)
	}
	var probeRes RelayTestResult
	if err := json.NewDecoder(resp.Body).Decode(&probeRes); err != nil {
		t.Fatalf("decode /relay/test: %v", err)
	}
	resp.Body.Close()
	if !probeRes.OK || probeRes.LatencyMS != 12 {
		t.Fatalf("unexpected relay probe result: %+v", probeRes)
	}

	// TriggerViaSocket (no peer connected -> structured error, not socket error)
	trigRes, err := TriggerViaSocket(context.Background(), socketPath, struct {
		Action string `json:"action"`
		Device string `json:"device,omitempty"`
	}{Action: "toggle"})
	if err != nil {
		t.Fatalf("TriggerViaSocket() transport error = %v", err)
	}
	if trigRes.OK {
		t.Fatalf("expected trigger with no connected phone to fail cleanly, got %+v", trigRes)
	}
}
