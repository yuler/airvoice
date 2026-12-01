package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/png"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/e2e"
	"github.com/yuler/airvoice/cli/protocol"
	"github.com/yuler/airvoice/cli/server"
	"github.com/yuler/airvoice/relay"
)

func TestNewApp(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "airvoice-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	origHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", origHome)

	origUserProfile := os.Getenv("USERPROFILE")
	os.Setenv("USERPROFILE", tmpDir)
	defer os.Setenv("USERPROFILE", origUserProfile)

	app, err := NewApp()
	if err != nil {
		t.Fatalf("NewApp() error = %v", err)
	}
	if app.token == "" {
		t.Error("token should not be empty")
	}
	if app.port != config.DefaultPort {
		t.Errorf("port = %d, want %d", app.port, config.DefaultPort)
	}
}

func TestGetSettings(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "airvoice-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	origHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", origHome)

	origUserProfile := os.Getenv("USERPROFILE")
	os.Setenv("USERPROFILE", tmpDir)
	defer os.Setenv("USERPROFILE", origUserProfile)

	app, _ := NewApp()
	settings := app.GetSettings()

	if settings.Port != config.DefaultPort {
		t.Errorf("settings.Port = %d, want %d", settings.Port, config.DefaultPort)
	}
	if settings.Language != "zh-CN" {
		t.Errorf("settings.Language = %s, want zh-CN", settings.Language)
	}
}

func TestGetQRCode(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "airvoice-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	origHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", origHome)

	origUserProfile := os.Getenv("USERPROFILE")
	os.Setenv("USERPROFILE", tmpDir)
	defer os.Setenv("USERPROFILE", origUserProfile)

	app, _ := NewApp()
	qrCodeStr, err := app.GetQRCode()
	if err != nil {
		t.Fatalf("GetQRCode() error = %v", err)
	}

	if qrCodeStr == "" {
		t.Fatal("GetQRCode() returned empty string")
	}

	// Verify it's a data URL
	prefix := "data:image/png;base64,"
	if len(qrCodeStr) <= len(prefix) || qrCodeStr[:len(prefix)] != prefix {
		t.Fatalf("invalid QR code data URL prefix: %s", qrCodeStr)
	}

	rawB64 := qrCodeStr[len(prefix):]
	data, err := base64.StdEncoding.DecodeString(rawB64)
	if err != nil {
		t.Fatalf("failed to decode base64: %v", err)
	}

	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("failed to decode PNG image: %v", err)
	}

	bounds := img.Bounds()

	// Analyze unique colors and assert correct structure.
	var blackCount, whiteCount int
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r == 0 && g == 0 && b == 0 {
				blackCount++
			} else if r == 0xFFFF && g == 0xFFFF && b == 0xFFFF {
				whiteCount++
			}
		}
	}

	if bounds.Dx() < 100 || bounds.Dy() < 100 {
		t.Errorf("QR code dimensions are too small: %dx%d", bounds.Dx(), bounds.Dy())
	}
	if blackCount == 0 || whiteCount == 0 {
		t.Error("QR code should contain both black and white pixels")
	}
	// A correct QR code of scale=8 will have a substantial amount of both black and white pixels.
	// If it was bugged (1-pixel scale), blackCount would be extremely small (e.g. < 1000).
	if blackCount < 5000 {
		t.Errorf("QR code black pixels count is too low (%d), indicating scaling issue", blackCount)
	}
}

func TestRefreshPairing(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "airvoice-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	origHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", origHome)

	origUserProfile := os.Getenv("USERPROFILE")
	os.Setenv("USERPROFILE", tmpDir)
	defer os.Setenv("USERPROFILE", origUserProfile)

	app, err := NewApp()
	if err != nil {
		t.Fatalf("NewApp() error = %v", err)
	}

	oldToken := app.token
	linkBefore, err := app.GetPairingLink()
	if err != nil {
		t.Fatalf("GetPairingLink() error = %v", err)
	}

	if err := app.RefreshPairing(); err != nil {
		t.Fatalf("RefreshPairing() error = %v", err)
	}
	if app.token == oldToken {
		t.Fatal("token should change after RefreshPairing")
	}

	linkAfter, err := app.GetPairingLink()
	if err != nil {
		t.Fatalf("GetPairingLink() after refresh error = %v", err)
	}
	if linkBefore == linkAfter {
		t.Fatal("pairing link should change after RefreshPairing")
	}

	disk, err := os.ReadFile(app.settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(disk, []byte(app.token)) {
		t.Fatal("refreshed token should be persisted")
	}
}

func TestRefreshPairingWhileConnected(t *testing.T) {
	app := newTestApp(t)
	app.status.State = "connected"
	if err := app.RefreshPairing(); err != nil {
		t.Fatalf("RefreshPairing while connected: %v", err)
	}
}

func TestNewAppReusesPersistedToken(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	app1, err := NewApp()
	if err != nil {
		t.Fatal(err)
	}
	token := app1.token

	app2, err := NewApp()
	if err != nil {
		t.Fatal(err)
	}
	if app2.token != token {
		t.Fatalf("token not reused: %q vs %q", app2.token, token)
	}
}

func TestSaveSettingsPreservesToken(t *testing.T) {
	app := newTestApp(t)
	token := app.token
	if err := app.SaveSettings(Settings{Port: config.DefaultPort, Language: "en-US"}); err != nil {
		t.Fatal(err)
	}
	if app.token != token {
		t.Fatalf("token changed on SaveSettings: %q vs %q", app.token, token)
	}
	if app.GetSettings().Theme != "system" {
		t.Fatalf("theme = %q, want system", app.GetSettings().Theme)
	}
	if err := app.SaveSettings(Settings{Port: config.DefaultPort, Language: "en-US", Theme: "dark"}); err != nil {
		t.Fatal(err)
	}
	if app.GetSettings().Theme != "dark" {
		t.Fatalf("theme = %q, want dark", app.GetSettings().Theme)
	}
}

func TestSaveSettingsPreservesExternallyRotatedToken(t *testing.T) {
	app := newTestApp(t)
	oldToken := app.token

	rotated, err := config.RotateToken(app.settingsPath)
	if err != nil {
		t.Fatalf("RotateToken: %v", err)
	}
	if rotated.Token == oldToken {
		t.Fatal("expected rotated token to differ from initial token")
	}

	if err := app.SaveSettings(Settings{Port: app.port, Language: "en-US", AutoStart: true}); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}

	if app.token != rotated.Token {
		t.Fatalf("app.token = %q, want externally rotated token %q", app.token, rotated.Token)
	}
	disk, err := config.Load(app.settingsPath)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	if disk.Token != rotated.Token {
		t.Fatalf("disk token = %q, want externally rotated token %q", disk.Token, rotated.Token)
	}
}

type stubPaster struct{}

func (stubPaster) Paste(string) error { return nil }
func (stubPaster) Name() string       { return "stub" }

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	return port
}

func TestDisconnectClientsKeepsServerRunning(t *testing.T) {
	app := newTestApp(t)
	app.paster = stubPaster{}

	port := freePort(t)
	if err := app.StartServer(port); err != nil {
		t.Fatalf("StartServer: %v", err)
	}
	defer func() { _ = app.StopServer() }()

	wsURL := fmt.Sprintf("ws://127.0.0.1:%d/ws?token=%s", port, app.token)

	// Wait briefly for ListenAndServe goroutine to bind.
	var conn *websocket.Conn
	var err error
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		conn, _, err = websocket.DefaultDialer.Dial(wsURL, nil)
		if err == nil {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("failed to connect websocket client: %v", err)
	}
	defer conn.Close()

	// Wait for OnConnect to update status to connected.
	deadline = time.Now().Add(time.Second)
	for app.GetConnectionStatus().State != "connected" && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := app.GetConnectionStatus().State; got != "connected" {
		t.Fatalf("status = %q, want connected", got)
	}

	// DisconnectClients should drop client, move state to waiting, and keep server running.
	app.DisconnectClients()

	if got := app.GetConnectionStatus().State; got != "waiting" {
		t.Fatalf("status after DisconnectClients = %q, want waiting", got)
	}

	_ = conn.SetReadDeadline(time.Now().Add(time.Second))
	if _, _, err := conn.ReadMessage(); err == nil {
		t.Fatal("expected disconnected client read to fail")
	}

	// Server must still be running and accept a new connection.
	conn2, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("expected server to remain listening after DisconnectClients, got err=%v", err)
	}
	conn2.Close()
}

func TestHelloSetsDeviceName(t *testing.T) {
	app := newTestApp(t)
	app.paster = stubPaster{}
	port := freePort(t)
	if err := app.StartServer(port); err != nil {
		t.Fatalf("StartServer: %v", err)
	}
	defer func() { _ = app.StopServer() }()

	wsURL := fmt.Sprintf("ws://127.0.0.1:%d/ws?token=%s", port, app.token)
	var conn *websocket.Conn
	var err error
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		conn, _, err = websocket.DefaultDialer.Dial(wsURL, nil)
		if err == nil {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	deadline = time.Now().Add(time.Second)
	for app.GetConnectionStatus().State != "connected" && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if name := app.GetConnectionStatus().DeviceName; name != "" {
		t.Fatalf("device name before hello = %q", name)
	}
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"hello","device":"Yule iPhone","app":"0.1.0"}`)); err != nil {
		t.Fatalf("write hello: %v", err)
	}
	deadline = time.Now().Add(time.Second)
	for app.GetConnectionStatus().DeviceName != "Yule iPhone" && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got := app.GetConnectionStatus().DeviceName; got != "Yule iPhone" {
		t.Fatalf("device name = %q, want Yule iPhone", got)
	}
}

func TestStartServerPasterFailureRollsBackStatus(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux session-detection failure test")
	}
	app := newTestApp(t)
	t.Setenv("XDG_SESSION_TYPE", "unknown")
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("DISPLAY", "")
	t.Setenv("PATH", "")

	port := freePort(t)
	if err := app.StartServer(port); err == nil {
		_ = app.StopServer()
		t.Fatal("expected StartServer to fail when paster initialization fails")
	}
	if got := app.GetConnectionStatus().State; got != "disconnected" {
		t.Fatalf("status after paster failure = %q, want disconnected", got)
	}
}

func newTestApp(t *testing.T) *App {
	t.Helper()
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)
	t.Setenv("USERPROFILE", tmpDir)
	app, err := NewApp()
	if err != nil {
		t.Fatal(err)
	}
	return app
}

func TestRelayPairingLinkQRAndRefresh(t *testing.T) {
	app := newTestApp(t)

	if err := app.SaveSettings(Settings{
		Port:         7655,
		Language:     "en-US",
		RelayMode:    config.RelayModeCustom,
		RelayURL:     "wss://relay.example.com/ws",
		RelayAuthKey: "my-secret",
	}); err != nil {
		t.Fatalf("SaveSettings(relay): %v", err)
	}

	link1, err := app.GetPairingLink()
	if err != nil {
		t.Fatalf("GetPairingLink(relay): %v", err)
	}
	if !strings.HasPrefix(link1, "airvoice://pair?v=2&mode=relay&ws=wss%3A%2F%2Frelay.example.com%2Fws&key=") {
		t.Fatalf("unexpected relay pairing link: %q", link1)
	}
	if !strings.Contains(link1, "&auth=my-secret") {
		t.Fatalf("expected auth query param in relay pairing link: %q", link1)
	}
	if !strings.Contains(link1, "&lanWs=") || !strings.Contains(link1, "&token=") {
		t.Fatalf("expected hybrid lanWs/token in relay pairing link: %q", link1)
	}

	qrData, err := app.GetQRCode()
	if err != nil {
		t.Fatalf("GetQRCode(relay): %v", err)
	}
	if !strings.HasPrefix(qrData, "data:image/png;base64,") {
		t.Fatalf("unexpected QR data URL: %q", qrData[:min(30, len(qrData))])
	}

	oldRelayKey := app.relayKey
	if err := app.RefreshPairing(); err != nil {
		t.Fatalf("RefreshPairing: %v", err)
	}
	if app.relayKey == "" || app.relayKey == oldRelayKey {
		t.Fatalf("relayKey did not rotate: %q vs %q", app.relayKey, oldRelayKey)
	}

	link2, err := app.GetPairingLink()
	if err != nil {
		t.Fatalf("GetPairingLink after refresh: %v", err)
	}
	if link2 == link1 {
		t.Fatal("expected relay pairing link to change after RefreshPairing")
	}
}

func TestSaveSettingsRejectsInsecureRelayURL(t *testing.T) {
	app := newTestApp(t)
	err := app.SaveSettings(Settings{
		Port:           7655,
		Language:       "en-US",
		ConnectionMode: config.ModeRelay,
		RelayURL:       "ws://relay-airvoice.yuler.cc/ws",
	})
	if err == nil {
		t.Fatal("expected SaveSettings to reject public ws:// relay URL")
	}
}

func TestDesktopRelayLifecycleAndModeSwitch(t *testing.T) {
	rs, err := relay.NewServer(relay.Config{})
	if err != nil {
		t.Fatalf("relay.NewServer: %v", err)
	}
	ts := httptest.NewServer(rs.Handler())
	defer func() {
		ts.Close()
		_ = rs.Close(context.Background())
	}()
	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws"

	app := newTestApp(t)
	app.paster = stubPaster{}

	// Start in LAN mode, then switch to Relay mode via SaveSettings.
	lanPort := freePort(t)
	if err := app.StartServer(lanPort); err != nil {
		t.Fatalf("StartServer: %v", err)
	}
	defer func() { _ = app.StopServer() }()

	if err := app.SaveSettings(Settings{
		Port:      lanPort,
		Language:  "en-US",
		RelayMode: config.RelayModeCustom,
		RelayURL:  wsURL,
	}); err != nil {
		t.Fatalf("SaveSettings(relay): %v", err)
	}

	// Wait until Desktop relay client connects and enters waiting state alongside LAN.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		st := app.GetConnectionStatus()
		if st.RelayState == "waiting" && st.State == "waiting" {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if st := app.GetConnectionStatus(); st.RelayMode != config.RelayModeCustom || st.RelayState != "waiting" || st.State != "waiting" {
		t.Fatalf("status = %+v, want relayMode=custom relayState=waiting state=waiting", st)
	}
	if app.server == nil || app.relayClient == nil {
		t.Fatalf("expected both LAN server and relay client to run concurrently")
	}

	// Simulate an encrypted phone connecting through the relay.
	keys, err := e2e.DeriveKeysFromBase64(app.relayKey)
	if err != nil {
		t.Fatal(err)
	}
	headers := http.Header{}
	headers.Set("X-Airvoice-Room", keys.RoomID)
	headers.Set("X-Airvoice-Role", "client")
	headers.Set("X-Airvoice-Auth", keys.ClientAuth)
	phoneConn, _, err := websocket.DefaultDialer.Dial(wsURL, headers)
	if err != nil {
		t.Fatalf("phone dial: %v", err)
	}
	defer phoneConn.Close()

	sender, _ := e2e.NewSender(keys.KeyC2H, e2e.DirC2H, keys.RoomID)
	guard, _ := e2e.NewSessionGuard(keys.KeyH2C, e2e.DirH2C, keys.RoomID)

	sendPhone := func(in protocol.Inbound) {
		raw, _ := json.Marshal(in)
		env, err := sender.Seal(raw)
		if err != nil {
			t.Fatal(err)
		}
		wire, _ := json.Marshal(env)
		if err := phoneConn.WriteMessage(websocket.TextMessage, wire); err != nil {
			t.Fatal(err)
		}
	}

	sendPhone(protocol.Inbound{Type: "hello", Device: "iPhone Test", TS: time.Now().Unix()})
	sendPhone(protocol.Inbound{Type: "text", ID: "d1", Content: "desktop relay text", Device: "iPhone Test"})

	// Read encrypted hello reply + ack.
	_ = phoneConn.SetReadDeadline(time.Now().Add(3 * time.Second))
	gotAck := false
	for !gotAck {
		_, data, err := phoneConn.ReadMessage()
		if err != nil {
			t.Fatalf("phone read: %v", err)
		}
		var env e2e.Envelope
		if err := json.Unmarshal(data, &env); err != nil || env.Type != e2e.EnvelopeType {
			continue
		}
		pt, err := guard.Open(env)
		if err != nil {
			t.Fatalf("phone guard.Open: %v", err)
		}
		var out protocol.Outbound
		_ = json.Unmarshal(pt, &out)
		if out.Type == "ack" && out.ID == "d1" && out.OK {
			gotAck = true
		}
	}

	st := app.GetConnectionStatus()
	if st.State != "connected" || st.Mode != config.ModeRelay || st.DeviceName != "iPhone Test" {
		t.Fatalf("status after relay hello = %+v", st)
	}

	entries, err := app.GetHistory(10)
	if err != nil {
		t.Fatalf("GetHistory: %v", err)
	}
	if len(entries) == 0 || entries[0].Content != "desktop relay text" {
		t.Fatalf("history missing relay text: %+v", entries)
	}

	// Switch back to LAN mode -> stops relay client and restarts LAN server.
	nextPort := freePort(t)
	if err := app.SaveSettings(Settings{
		Port:           nextPort,
		Language:       "en-US",
		ConnectionMode: config.ModeLAN,
	}); err != nil {
		t.Fatalf("SaveSettings(lan): %v", err)
	}
	if app.relayClient != nil {
		t.Fatal("expected relayClient to be nil after switching back to LAN")
	}
	if app.server == nil {
		t.Fatal("expected LAN server to be running after switching back to LAN")
	}
}

func TestDesktopStartupPortFallbackIsEphemeral(t *testing.T) {
	// Occupy a base port before starting Desktop.
	occupied, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	basePort := occupied.Addr().(*net.TCPAddr).Port

	app := newTestApp(t)
	app.paster = stubPaster{}
	app.settings.Port = basePort
	app.port = basePort
	if err := config.Save(app.settingsPath, config.Settings{
		Port:           basePort,
		Language:       "zh-CN",
		ConnectionMode: config.ModeLAN,
	}); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := app.Start(ctx); err != nil {
		t.Fatalf("Start() with occupied port failed: %v", err)
	}
	defer func() { _ = app.StopServer() }()

	status := app.GetConnectionStatus()
	if status.Port <= basePort {
		t.Fatalf("expected fallback status.Port > %d, got %d", basePort, status.Port)
	}

	// Configured port on disk and in settings must NOT be overwritten by ephemeral fallback.
	if got := app.GetSettings().Port; got != basePort {
		t.Fatalf("settings.Port = %d, want preserved %d", got, basePort)
	}
	disk, err := config.Load(app.settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if disk.Port != basePort {
		t.Fatalf("disk.Port = %d, want preserved %d", disk.Port, basePort)
	}

	// Pairing link must advertise the actual listening fallback port.
	link, err := app.GetPairingLink()
	if err != nil {
		t.Fatalf("GetPairingLink: %v", err)
	}
	wantPortStr := fmt.Sprintf(":%d/ws", status.Port)
	if !strings.Contains(link, wantPortStr) {
		t.Fatalf("pairing link %q does not contain fallback port %q", link, wantPortStr)
	}

	// Saving an unrelated setting (Language) while on a fallback port must succeed.
	if err := app.SaveSettings(Settings{
		Port:           basePort,
		Language:       "en-US",
		ConnectionMode: config.ModeLAN,
	}); err != nil {
		t.Fatalf("SaveSettings(language only) failed while on fallback port: %v", err)
	}

	// Persisting the already-advertised fallback port must succeed even though
	// this process currently occupies it.
	if err := app.SaveSettings(Settings{
		Port:           status.Port,
		Language:       "en-US",
		ConnectionMode: config.ModeLAN,
	}); err != nil {
		t.Fatalf("SaveSettings(advertised fallback port %d) failed: %v", status.Port, err)
	}
	if got := app.GetSettings().Port; got != status.Port {
		t.Fatalf("settings.Port = %d after persisting advertised port, want %d", got, status.Port)
	}

	// Explicitly changing to another occupied port must fail fast.
	occupied2, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied2.Close()
	otherOccupiedPort := occupied2.Addr().(*net.TCPAddr).Port

	if err := app.SaveSettings(Settings{
		Port:           otherOccupiedPort,
		Language:       "en-US",
		ConnectionMode: config.ModeLAN,
	}); err == nil {
		t.Fatalf("expected SaveSettings with explicitly occupied port %d to fail", otherOccupiedPort)
	}
}

func TestActiveTransportSwitchesBetweenLANAndRelay(t *testing.T) {
	app := newTestApp(t)

	// Phone connects over LAN first.
	app.mu.Lock()
	app.lanRunning = true
	app.lanConnected = true
	app.lanDevice = "iPhone"
	app.lanHost = "192.168.1.10"
	app.activeTransport = config.ModeLAN
	app.recomputeStatusLocked()
	app.mu.Unlock()

	if st := app.GetConnectionStatus(); st.Mode != config.ModeLAN || st.DeviceName != "iPhone" {
		t.Fatalf("initial LAN status = %+v", st)
	}

	// Phone switches to Relay while the old LAN socket is still half-open.
	app.mu.Lock()
	app.relayState = "connected"
	app.relayDevice = "iPhone"
	app.relayHost = "relay-airvoice.yuler.cc"
	app.activeTransport = config.ModeRelay
	app.recomputeStatusLocked()
	app.mu.Unlock()

	if st := app.GetConnectionStatus(); st.Mode != config.ModeRelay || st.Host != "relay-airvoice.yuler.cc" {
		t.Fatalf("expected immediate switch to relay while LAN is still open, got %+v", st)
	}

	// Phone reconnects back over LAN while Relay is still connected.
	app.mu.Lock()
	app.activeTransport = config.ModeLAN
	app.recomputeStatusLocked()
	app.mu.Unlock()

	if st := app.GetConnectionStatus(); st.Mode != config.ModeLAN || st.Host != "192.168.1.10" {
		t.Fatalf("expected immediate switch back to LAN, got %+v", st)
	}

	// When LAN finally drops, status falls back to Relay.
	app.mu.Lock()
	app.lanConnected = false
	app.recomputeStatusLocked()
	app.mu.Unlock()

	if st := app.GetConnectionStatus(); st.State != "connected" || st.Mode != config.ModeRelay {
		t.Fatalf("expected fallback to relay after LAN disconnect, got %+v", st)
	}
}

func TestMultipleConnectedDevicesLANAndRelay(t *testing.T) {
	app := newTestApp(t)

	app.mu.Lock()
	app.lanRunning = true
	app.lanConnected = true
	app.lanClients = []server.ClientInfo{
		{ID: 1, RemoteAddr: "192.168.1.11:51234", DeviceName: "iPhone 16 Pro"},
		{ID: 2, RemoteAddr: "192.168.1.12:51235", DeviceName: "Pixel 9"},
	}
	app.relayState = "connected"
	app.relayDevice = "iPad Air"
	app.relayHost = "relay-airvoice.yuler.cc"
	app.activeTransport = config.ModeRelay
	app.recomputeStatusLocked()
	app.mu.Unlock()

	st := app.GetConnectionStatus()
	if st.State != "connected" {
		t.Fatalf("state = %q, want connected", st.State)
	}
	if len(st.Devices) != 3 {
		t.Fatalf("len(Devices) = %d, want 3 (%+v)", len(st.Devices), st.Devices)
	}
	if st.Devices[0].Name != "iPhone 16 Pro" || st.Devices[0].Mode != config.ModeLAN || st.Devices[0].Addr != "192.168.1.11" {
		t.Fatalf("device[0] = %+v", st.Devices[0])
	}
	if st.Devices[1].Name != "Pixel 9" || st.Devices[1].Mode != config.ModeLAN || st.Devices[1].Addr != "192.168.1.12" {
		t.Fatalf("device[1] = %+v", st.Devices[1])
	}
	if st.Devices[2].Name != "iPad Air" || st.Devices[2].Mode != config.ModeRelay || st.Devices[2].Addr != "relay-airvoice.yuler.cc" {
		t.Fatalf("device[2] = %+v", st.Devices[2])
	}
}

func TestPickLANDeviceNameKeepsFallbackForUnnamedNewest(t *testing.T) {
	clients := []server.ClientInfo{
		{ID: 1, DeviceName: "iPhone"},
		{ID: 2, DeviceName: ""},
	}
	if got := pickLANDeviceName(clients, "iPhone"); got != "iPhone" {
		t.Fatalf("pickLANDeviceName = %q, want iPhone fallback", got)
	}
	clients[1].DeviceName = "Pixel"
	if got := pickLANDeviceName(clients, "iPhone"); got != "Pixel" {
		t.Fatalf("pickLANDeviceName = %q, want Pixel", got)
	}
	if got := pickLANDeviceName(nil, "stale"); got != "stale" {
		t.Fatalf("empty clients pickLANDeviceName = %q, want stale", got)
	}
}

func TestOnConnectPreservesExistingLANDevice(t *testing.T) {
	app := newTestApp(t)

	// Simulate first phone already connected with a hello name.
	app.mu.Lock()
	app.lanRunning = true
	app.lanConnected = true
	app.lanClients = []server.ClientInfo{{ID: 1, RemoteAddr: "192.168.1.11:1", DeviceName: "iPhone"}}
	app.lanDevice = "iPhone"
	app.lanHost = "192.168.1.10"
	app.mu.Unlock()

	// Mirror OnConnect when a second client joins before OnClientsChange.
	app.mu.Lock()
	app.lanConnected = true
	if len(app.lanClients) == 0 {
		app.lanDevice = ""
	}
	app.lanHost = "192.168.1.10"
	app.activeTransport = config.ModeLAN
	app.recomputeStatusLocked()
	app.mu.Unlock()

	if got := app.GetConnectionStatus().DeviceName; got != "iPhone" {
		t.Fatalf("DeviceName after second OnConnect = %q, want iPhone", got)
	}

	// OnClientsChange with newest still unnamed should keep iPhone.
	app.mu.Lock()
	clients := []server.ClientInfo{
		{ID: 1, RemoteAddr: "192.168.1.11:1", DeviceName: "iPhone"},
		{ID: 2, RemoteAddr: "192.168.1.12:2", DeviceName: ""},
	}
	app.lanClients = append([]server.ClientInfo(nil), clients...)
	app.lanConnected = true
	app.lanDevice = pickLANDeviceName(clients, app.lanDevice)
	app.recomputeStatusLocked()
	app.mu.Unlock()

	if got := app.GetConnectionStatus().DeviceName; got != "iPhone" {
		t.Fatalf("DeviceName after unnamed newest client = %q, want iPhone", got)
	}
}

func TestDeduplicateStaleGhostAfterNetworkSwitch(t *testing.T) {
	app := newTestApp(t)

	// Android Phone on LAN + iPhone switched from Relay to LAN (old Relay socket still half-open).
	app.mu.Lock()
	app.lanRunning = true
	app.lanConnected = true
	app.lanClients = []server.ClientInfo{
		{ID: 1, RemoteAddr: "192.168.88.235:51000", DeviceName: "Android Phone"},
		{ID: 2, RemoteAddr: "192.168.88.160:51001", DeviceName: "iPhone"},
	}
	app.relayState = "connected"
	app.relayDevice = "iPhone"
	app.relayHost = "relay-airvoice.yuler.cc"
	app.activeTransport = config.ModeLAN
	app.recomputeStatusLocked()
	app.mu.Unlock()

	st := app.GetConnectionStatus()
	if len(st.Devices) != 2 {
		t.Fatalf("len(Devices) = %d, want 2 (stale relay iPhone deduplicated): %+v", len(st.Devices), st.Devices)
	}
	if st.Devices[0].Name != "Android Phone" || st.Devices[0].Mode != config.ModeLAN {
		t.Fatalf("device[0] = %+v", st.Devices[0])
	}
	if st.Devices[1].Name != "iPhone" || st.Devices[1].Mode != config.ModeLAN {
		t.Fatalf("device[1] = %+v", st.Devices[1])
	}

	// Now iPhone switches from LAN to Relay (old LAN socket still half-open).
	app.mu.Lock()
	app.activeTransport = config.ModeRelay
	app.recomputeStatusLocked()
	app.mu.Unlock()

	st = app.GetConnectionStatus()
	if len(st.Devices) != 2 {
		t.Fatalf("len(Devices) = %d, want 2 (stale LAN iPhone deduplicated): %+v", len(st.Devices), st.Devices)
	}
	if st.Devices[0].Name != "Android Phone" || st.Devices[0].Mode != config.ModeLAN {
		t.Fatalf("device[0] = %+v", st.Devices[0])
	}
	if st.Devices[1].Name != "iPhone" || st.Devices[1].Mode != config.ModeRelay {
		t.Fatalf("device[1] = %+v", st.Devices[1])
	}
}
