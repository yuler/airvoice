package relayclient

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/yuler/airvoice/cli/e2e"
	"github.com/yuler/airvoice/cli/protocol"
)

func TestRelayClientTriggerVoice(t *testing.T) {
	wsURL, _, _ := startTestRelay(t, "")
	relayKey, err := e2e.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}

	connectedCh := make(chan string, 1)
	client, err := New(Config{
		RelayURL:            wsURL,
		RelayKey:            relayKey,
		Hostname:            "host-pc",
		Version:             "0.1.0",
		Paster:              newStubPaster(),
		VoiceTriggerTimeout: time.Second,
		OnPeerStatus: func(online bool, device string) {
			if online && device != "" {
				select {
				case connectedCh <- device:
				default:
				}
			}
		},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	client.Start()
	defer client.Close()

	phone := dialSimPhone(t, wsURL, relayKey, "")
	defer phone.close()
	phone.waitPeerOnline()

	// Send hello advertising voice_trigger.
	phone.sendEncrypted(protocol.Inbound{
		Type:         "hello",
		Device:       "Pixel 9",
		App:          "android",
		Capabilities: []string{protocol.CapabilityVoiceTrigger},
		TS:           time.Now().Unix(),
	})
	helloResp := phone.readEncrypted()
	if helloResp.Type != "hello" {
		t.Fatalf("expected hello response, got %+v", helloResp)
	}

	select {
	case dev := <-connectedCh:
		if dev != "Pixel 9" {
			t.Fatalf("connected device: got %q, want Pixel 9", dev)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for peer online")
	}

	online, dev, capable, lastActive := client.PeerVoiceInfo()
	if !online || dev != "Pixel 9" || !capable || lastActive.IsZero() {
		t.Fatalf("unexpected PeerVoiceInfo: online=%v dev=%q capable=%v lastActive=%v", online, dev, capable, lastActive)
	}

	// Phone replies to the encrypted voice command with an encrypted voice_ack.
	done1 := make(chan struct{})
	go func() {
		defer close(done1)
		cmd := phone.readEncrypted()
		if cmd.Type != "voice" || cmd.Action != protocol.VoiceActionToggle {
			return
		}
		phone.sendEncrypted(protocol.Inbound{
			Type:  "voice_ack",
			ID:    cmd.ID,
			OK:    true,
			State: protocol.VoiceStateListening,
		})
	}()

	res := client.TriggerVoice(context.Background(), protocol.VoiceActionToggle)
	<-done1
	if !res.OK || res.State != protocol.VoiceStateListening || res.Device != "Pixel 9" {
		t.Fatalf("unexpected relay TriggerVoice result: %+v", res)
	}

	// RouteVoiceTrigger with nil LAN server should also route to relay.
	done2 := make(chan struct{})
	go func() {
		defer close(done2)
		cmd := phone.readEncrypted()
		if cmd.Type != "voice" || cmd.Action != protocol.VoiceActionStop {
			return
		}
		ack := protocol.Inbound{
			Type:  "voice_ack",
			ID:    cmd.ID,
			OK:    true,
			State: protocol.VoiceStateStopped,
		}
		raw, _ := json.Marshal(ack)
		var parsed protocol.Inbound
		_ = json.Unmarshal(raw, &parsed)
		phone.sendEncrypted(parsed)
	}()

	res2 := RouteVoiceTrigger(context.Background(), nil, client, protocol.VoiceActionStop, "Pixel 9")
	<-done2
	if !res2.OK || res2.State != protocol.VoiceStateStopped || res2.Device != "Pixel 9" {
		t.Fatalf("unexpected RouteVoiceTrigger result: %+v", res2)
	}

	// RouteVoiceTriggerWithPreference falls back to online Pixel 9 when preferred device is offline.
	done3 := make(chan struct{})
	go func() {
		defer close(done3)
		cmd := phone.readEncrypted()
		if cmd.Type != "voice" || cmd.Action != protocol.VoiceActionToggle {
			return
		}
		phone.sendEncrypted(protocol.Inbound{
			Type:  "voice_ack",
			ID:    cmd.ID,
			OK:    true,
			State: protocol.VoiceStateListening,
		})
	}()
	res3 := RouteVoiceTriggerWithPreference(context.Background(), nil, client, protocol.VoiceActionToggle, "", "Offline Phone")
	<-done3
	if !res3.OK || res3.State != protocol.VoiceStateListening || res3.Device != "Pixel 9" {
		t.Fatalf("expected fallback to Pixel 9 when preferred offline, got %+v", res3)
	}

	// Explicit device filter remains strict and does not fall back.
	res4 := RouteVoiceTriggerWithPreference(context.Background(), nil, client, protocol.VoiceActionToggle, "Offline Phone", "Pixel 9")
	if res4.OK || res4.Code != protocol.ErrCodeNoCapableDevice {
		t.Fatalf("expected strict no_capable_device for explicit offline device, got %+v", res4)
	}
}
