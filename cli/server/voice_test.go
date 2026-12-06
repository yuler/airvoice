package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/yuler/airvoice/cli/protocol"
)

func dialTestClient(t *testing.T, wsURL string, hello protocol.Inbound) *websocket.Conn {
	t.Helper()
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial %s: %v", wsURL, err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	data, err := json.Marshal(hello)
	if err != nil {
		t.Fatalf("marshal hello: %v", err)
	}
	if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
		t.Fatalf("write hello: %v", err)
	}
	var resp protocol.Outbound
	if err := conn.ReadJSON(&resp); err != nil {
		t.Fatalf("read hello ack: %v", err)
	}
	if resp.Type != "hello" {
		t.Fatalf("expected hello response, got %+v", resp)
	}
	return conn
}

func TestServerTriggerVoice_SuccessAndError(t *testing.T) {
	s := New(Config{
		Addr:                ":0",
		Port:                7654,
		Hostname:            "host-pc",
		Version:             "0.1.0",
		VoiceTriggerTimeout: 500 * time.Millisecond,
	})
	s.SetToken("secret")
	ts := httptest.NewServer(http.HandlerFunc(s.handleWS))
	defer ts.Close()

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "?token=secret"
	// Connect one non-capable client and one capable client.
	_ = dialTestClient(t, wsURL, protocol.Inbound{
		Type:   "hello",
		Device: "OldPhone",
		App:    "android",
	})
	capable := dialTestClient(t, wsURL, protocol.Inbound{
		Type:         "hello",
		Device:       "Pixel 9",
		App:          "android",
		Capabilities: []string{protocol.CapabilityVoiceTrigger},
	})

	// Responder goroutine handles two voice commands: ok then error.
	go func() {
		for i := 0; i < 2; i++ {
			var cmd protocol.Outbound
			if err := capable.ReadJSON(&cmd); err != nil {
				return
			}
			var ack protocol.Inbound
			if i == 0 {
				ack = protocol.Inbound{
					Type:  "voice_ack",
					ID:    cmd.ID,
					OK:    true,
					State: protocol.VoiceStateListening,
				}
			} else {
				ack = protocol.Inbound{
					Type:    "voice_ack",
					ID:      cmd.ID,
					OK:      false,
					Code:    protocol.ErrCodeAppNotInForeground,
					Message: "Open Airvoice on your phone first",
				}
			}
			raw, _ := json.Marshal(ack)
			_ = capable.WriteMessage(websocket.TextMessage, raw)
		}
	}()

	res := s.TriggerVoice(context.Background(), "", "")
	if !res.OK || res.State != protocol.VoiceStateListening || res.Device != "Pixel 9" {
		t.Fatalf("unexpected success result: %+v", res)
	}

	res2 := s.TriggerVoice(context.Background(), protocol.VoiceActionStop, "pixel 9")
	if res2.OK || res2.Code != protocol.ErrCodeAppNotInForeground || res2.Device != "Pixel 9" {
		t.Fatalf("unexpected error result: %+v", res2)
	}
}

func TestServerTriggerVoice_TimeoutAndDeviceFilter(t *testing.T) {
	s := New(Config{
		Addr:                ":0",
		Port:                7654,
		Hostname:            "host-pc",
		Version:             "0.1.0",
		VoiceTriggerTimeout: 80 * time.Millisecond,
	})
	s.SetToken("secret")
	ts := httptest.NewServer(http.HandlerFunc(s.handleWS))
	defer ts.Close()

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "?token=secret"
	_ = dialTestClient(t, wsURL, protocol.Inbound{
		Type:         "hello",
		Device:       "Pixel 9",
		App:          "android",
		Capabilities: []string{protocol.CapabilityVoiceTrigger},
	})

	// Unknown device filter fails fast.
	res := s.TriggerVoice(context.Background(), protocol.VoiceActionToggle, "iPhone 16")
	if res.OK || res.Code != protocol.ErrCodeNoCapableDevice {
		t.Fatalf("expected no_capable_device for unknown device, got %+v", res)
	}

	// Unresponsive phone times out.
	resTimeout := s.TriggerVoice(context.Background(), protocol.VoiceActionToggle, "")
	if resTimeout.OK || resTimeout.Code != protocol.ErrCodeTimeout || resTimeout.Device != "Pixel 9" {
		t.Fatalf("expected timeout result, got %+v", resTimeout)
	}
}

func TestServerHandleTriggerEndpoint(t *testing.T) {
	s := New(Config{Addr: ":0", Port: 7654, Hostname: "host-pc", Version: "0.1.0"})
	s.SetToken("secret-token")

	var gotReq VoiceTriggerRequest
	s.SetVoiceTriggerHandler(func(_ context.Context, req VoiceTriggerRequest) VoiceTriggerResult {
		gotReq = req
		return VoiceTriggerResult{
			OK:     true,
			State:  protocol.VoiceStateListening,
			Device: "Pixel 9",
		}
	})

	// 1. Reject GET
	req := httptest.NewRequest(http.MethodGet, "/api/trigger", nil)
	req.RemoteAddr = "127.0.0.1:54321"
	req.Header.Set("Authorization", "Bearer secret-token")
	rr := httptest.NewRecorder()
	s.handleTrigger(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET status: got %d, want 405", rr.Code)
	}

	// 2. Reject non-loopback RemoteAddr
	req = httptest.NewRequest(http.MethodPost, "/api/trigger", bytes.NewBufferString(`{"action":"toggle"}`))
	req.RemoteAddr = "192.168.1.50:54321"
	req.Header.Set("Authorization", "Bearer secret-token")
	rr = httptest.NewRecorder()
	s.handleTrigger(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("non-loopback status: got %d, want 403", rr.Code)
	}

	// 3. Reject missing/invalid Bearer token (query param must not bypass)
	req = httptest.NewRequest(http.MethodPost, "/api/trigger?token=secret-token", bytes.NewBufferString(`{"action":"toggle"}`))
	req.RemoteAddr = "127.0.0.1:54321"
	rr = httptest.NewRecorder()
	s.handleTrigger(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("missing bearer status: got %d, want 401", rr.Code)
	}

	// 4. Accept loopback IPv6 + valid Bearer token
	req = httptest.NewRequest(http.MethodPost, "/api/trigger", bytes.NewBufferString(`{"action":"start","device":"Pixel 9"}`))
	req.RemoteAddr = "[::1]:54321"
	req.Header.Set("Authorization", "Bearer secret-token")
	rr = httptest.NewRecorder()
	s.handleTrigger(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("valid POST status: got %d, want 200 (body=%s)", rr.Code, rr.Body.String())
	}
	var res VoiceTriggerResult
	if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !res.OK || res.State != protocol.VoiceStateListening || res.Device != "Pixel 9" {
		t.Fatalf("unexpected response: %+v", res)
	}
	if gotReq.Action != protocol.VoiceActionStart || gotReq.Device != "Pixel 9" {
		t.Fatalf("handler received %+v", gotReq)
	}
}
