package protocol

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestParseInbound_PreservesNewlines(t *testing.T) {
	raw := []byte(`{"type":"text","id":"abc","content":"你好\n世界","ts":1}`)
	msg, err := ParseInbound(raw)
	if err != nil {
		t.Fatalf("ParseInbound error: %v", err)
	}
	if msg.Type != "text" {
		t.Errorf("Type: got %q, want %q", msg.Type, "text")
	}
	if msg.ID != "abc" {
		t.Errorf("ID: got %q, want %q", msg.ID, "abc")
	}
	if msg.TS != 1 {
		t.Errorf("TS: got %d, want 1", msg.TS)
	}
	// JSON \n decodes to a literal newline character
	if !strings.Contains(msg.Content, "\n") {
		t.Errorf("Content should contain a newline; got %q", msg.Content)
	}
	if msg.Content != "你好\n世界" {
		t.Errorf("Content: got %q, want %q", msg.Content, "你好\n世界")
	}
}

func TestOutbound_RoundTrip(t *testing.T) {
	original := Outbound{
		Type:         "hello",
		Host:         "myhost",
		Version:      "1.0.0",
		OS:           "darwin",
		Capabilities: []string{"key"},
		ID:           "xyz",
		OK:           true,
		Code:         ErrCodeAccessibilityPermission,
		Message:      "all good",
		TS:           1700000000,
	}

	data, err := original.Bytes()
	if err != nil {
		t.Fatalf("Bytes() error: %v", err)
	}

	var decoded Outbound
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("json.Unmarshal error: %v", err)
	}

	if !reflect.DeepEqual(decoded, original) {
		t.Errorf("round-trip mismatch:\n  got  %+v\n  want %+v", decoded, original)
	}
}

func TestOutbound_OmitEmpty(t *testing.T) {
	// Only required field set; omitempty fields should be absent from JSON
	o := Outbound{Type: "ping"}
	data, err := o.Bytes()
	if err != nil {
		t.Fatalf("Bytes() error: %v", err)
	}
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	for _, key := range []string{"host", "ok", "os", "capabilities"} {
		if _, ok := m[key]; ok {
			t.Errorf("expected %q to be omitted when empty", key)
		}
	}
	if m["type"] != "ping" {
		t.Errorf("type: got %v, want \"ping\"", m["type"])
	}
}

func TestParseInbound_KeyMessage(t *testing.T) {
	raw := []byte(`{"type":"key","id":"k-1","key":"c","modifiers":["cmd","shift"],"ts":1733060000}`)
	msg, err := ParseInbound(raw)
	if err != nil {
		t.Fatalf("ParseInbound error: %v", err)
	}
	if msg.Type != "key" || msg.ID != "k-1" || msg.Key != "c" || msg.TS != 1733060000 {
		t.Fatalf("unexpected inbound key message: %+v", msg)
	}
	wantMods := []string{"cmd", "shift"}
	if !reflect.DeepEqual(msg.Modifiers, wantMods) {
		t.Errorf("Modifiers: got %v, want %v", msg.Modifiers, wantMods)
	}
}

func TestParseInbound_UnknownFields(t *testing.T) {
	// Extra fields in JSON should be silently ignored
	raw := []byte(`{"type":"text","content":"hello","unknown_field":"ignored"}`)
	msg, err := ParseInbound(raw)
	if err != nil {
		t.Fatalf("ParseInbound error on unknown fields: %v", err)
	}
	if msg.Type != "text" || msg.Content != "hello" {
		t.Errorf("unexpected result: %+v", msg)
	}
}

func TestParseInbound_HelloCapabilities(t *testing.T) {
	raw := []byte(`{"type":"hello","device":"Pixel 9","app":"android","capabilities":["voice_trigger"],"ts":1733060000}`)
	msg, err := ParseInbound(raw)
	if err != nil {
		t.Fatalf("ParseInbound error: %v", err)
	}
	if msg.Type != "hello" || msg.Device != "Pixel 9" || msg.App != "android" || msg.TS != 1733060000 {
		t.Fatalf("unexpected hello message: %+v", msg)
	}
	wantCaps := []string{CapabilityVoiceTrigger}
	if !reflect.DeepEqual(msg.Capabilities, wantCaps) {
		t.Errorf("Capabilities: got %v, want %v", msg.Capabilities, wantCaps)
	}
}

func TestParseInbound_VoiceAck(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		raw := []byte(`{"type":"voice_ack","id":"v-1","ok":true,"state":"listening","ts":1733060000}`)
		msg, err := ParseInbound(raw)
		if err != nil {
			t.Fatalf("ParseInbound error: %v", err)
		}
		if msg.Type != "voice_ack" || msg.ID != "v-1" || !msg.OK || msg.State != VoiceStateListening || msg.TS != 1733060000 {
			t.Fatalf("unexpected voice_ack: %+v", msg)
		}
	})

	t.Run("error", func(t *testing.T) {
		raw := []byte(`{"type":"voice_ack","id":"v-2","ok":false,"code":"app_not_in_foreground","message":"Open Airvoice on your phone first","ts":1733060001}`)
		msg, err := ParseInbound(raw)
		if err != nil {
			t.Fatalf("ParseInbound error: %v", err)
		}
		if msg.Type != "voice_ack" || msg.ID != "v-2" || msg.OK || msg.Code != ErrCodeAppNotInForeground || msg.Message != "Open Airvoice on your phone first" {
			t.Fatalf("unexpected error voice_ack: %+v", msg)
		}
	})
}

func TestOutbound_VoiceCommand(t *testing.T) {
	out := Outbound{
		Type:   "voice",
		ID:     "550e8400-e29b-41d4-a716-446655440000",
		Action: VoiceActionToggle,
		TS:     1733060000,
	}
	data, err := out.Bytes()
	if err != nil {
		t.Fatalf("Bytes() error: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if m["type"] != "voice" || m["id"] != out.ID || m["action"] != "toggle" {
		t.Fatalf("unexpected voice JSON: %s", string(data))
	}
	for _, omitted := range []string{"host", "ok", "code", "message", "capabilities"} {
		if _, exists := m[omitted]; exists {
			t.Errorf("expected %q to be omitted in voice frame", omitted)
		}
	}
}

func TestNormalizeVoiceAction(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"", VoiceActionToggle, false},
		{"toggle", VoiceActionToggle, false},
		{" START ", VoiceActionStart, false},
		{"Stop", VoiceActionStop, false},
		{"hold", "", true},
	}
	for _, tc := range cases {
		got, err := NormalizeVoiceAction(tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("NormalizeVoiceAction(%q) err=%v, wantErr=%v", tc.in, err, tc.wantErr)
			continue
		}
		if got != tc.want {
			t.Errorf("NormalizeVoiceAction(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
