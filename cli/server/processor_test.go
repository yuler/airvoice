package server

import (
	"errors"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/yuler/airvoice/cli/paste"
	"github.com/yuler/airvoice/cli/protocol"
)

type stubErrorPaster struct {
	err error
}

func (s stubErrorPaster) Paste(string) error { return s.err }
func (s stubErrorPaster) Name() string       { return "stub" }

type stubKeyPaster struct {
	mu      sync.Mutex
	events  []string
	keyErr  error
	blockCh chan struct{}
	started chan struct{}
}

func (s *stubKeyPaster) Paste(text string) error {
	if s.started != nil {
		select {
		case s.started <- struct{}{}:
		default:
		}
	}
	if s.blockCh != nil {
		<-s.blockCh
	}
	s.mu.Lock()
	s.events = append(s.events, "paste:"+text)
	s.mu.Unlock()
	return nil
}

func (s *stubKeyPaster) SendKey(combo paste.KeyCombo) error {
	s.mu.Lock()
	s.events = append(s.events, "key:"+combo.Key)
	s.mu.Unlock()
	return s.keyErr
}

func (s *stubKeyPaster) Name() string { return "stub-key" }

func (s *stubKeyPaster) snapshot() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, len(s.events))
	copy(out, s.events)
	return out
}

func TestMessageProcessorEmitsAccessibilityPermissionCode(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS accessibility permission detection is darwin-only")
	}

	var mu sync.Mutex
	got := make(chan protocol.Outbound, 1)
	proc := NewMessageProcessor(ProcessorConfig{
		Hostname: "mac-host",
		Version:  "1.0.0",
		Paster:   stubErrorPaster{err: errors.New("osascript is not allowed to send keystrokes (1002)")},
		WriteOutbound: func(o protocol.Outbound) error {
			mu.Lock()
			defer mu.Unlock()
			got <- o
			return nil
		},
	})
	defer proc.Close()

	if err := proc.HandleInbound(protocol.Inbound{
		Type:    "text",
		ID:      "msg-1",
		Content: "hello",
	}); err != nil {
		t.Fatalf("HandleInbound error: %v", err)
	}

	select {
	case ack := <-got:
		if ack.Type != "ack" || ack.ID != "msg-1" || ack.OK {
			t.Fatalf("unexpected ack: %+v", ack)
		}
		if ack.Code != protocol.ErrCodeAccessibilityPermission {
			t.Fatalf("ack.Code = %q, want %q", ack.Code, protocol.ErrCodeAccessibilityPermission)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for ack")
	}
}

func TestMessageProcessorHelloIncludesOSAndCapabilities(t *testing.T) {
	t.Run("with KeySender paster and OS override", func(t *testing.T) {
		var reply protocol.Outbound
		proc := NewMessageProcessor(ProcessorConfig{
			Hostname: "dev-box",
			Version:  "1.5.0",
			OS:       "linux",
			Paster:   &stubKeyPaster{},
			WriteOutbound: func(o protocol.Outbound) error {
				reply = o
				return nil
			},
		})
		defer proc.Close()

		if err := proc.HandleInbound(protocol.Inbound{Type: "hello", Device: "iPhone"}); err != nil {
			t.Fatalf("HandleInbound error: %v", err)
		}
		if reply.Type != "hello" || reply.OS != "linux" {
			t.Fatalf("unexpected hello reply: %+v", reply)
		}
		if !reflect.DeepEqual(reply.Capabilities, []string{"key"}) {
			t.Fatalf("Capabilities = %v, want [key]", reply.Capabilities)
		}
	})

	t.Run("defaults OS to runtime.GOOS and omits key capability when unsupported", func(t *testing.T) {
		var reply protocol.Outbound
		proc := NewMessageProcessor(ProcessorConfig{
			Hostname: "dev-box",
			Version:  "1.5.0",
			Paster:   stubErrorPaster{},
			WriteOutbound: func(o protocol.Outbound) error {
				reply = o
				return nil
			},
		})
		defer proc.Close()

		if err := proc.HandleInbound(protocol.Inbound{Type: "hello"}); err != nil {
			t.Fatalf("HandleInbound error: %v", err)
		}
		if reply.OS != runtime.GOOS {
			t.Fatalf("OS = %q, want %q", reply.OS, runtime.GOOS)
		}
		if len(reply.Capabilities) != 0 {
			t.Fatalf("Capabilities = %v, want empty", reply.Capabilities)
		}
	})
}

func TestMessageProcessorKeyExecutionAndOrdering(t *testing.T) {
	paster := &stubKeyPaster{}
	acks := make(chan protocol.Outbound, 4)
	proc := NewMessageProcessor(ProcessorConfig{
		Hostname: "host",
		Version:  "1.0.0",
		Paster:   paster,
		WriteOutbound: func(o protocol.Outbound) error {
			acks <- o
			return nil
		},
	})
	defer proc.Close()

	if err := proc.HandleInbound(protocol.Inbound{Type: "text", ID: "t-1", Content: "echo hi"}); err != nil {
		t.Fatalf("HandleInbound text error: %v", err)
	}
	if err := proc.HandleInbound(protocol.Inbound{Type: "key", ID: "k-1", Key: "enter"}); err != nil {
		t.Fatalf("HandleInbound key error: %v", err)
	}

	var received []protocol.Outbound
	for i := 0; i < 2; i++ {
		select {
		case ack := <-acks:
			received = append(received, ack)
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for ack %d", i)
		}
	}

	if received[0].ID != "t-1" || !received[0].OK {
		t.Fatalf("first ack unexpected: %+v", received[0])
	}
	if received[1].ID != "k-1" || !received[1].OK {
		t.Fatalf("second ack unexpected: %+v", received[1])
	}
	wantEvents := []string{"paste:echo hi", "key:enter"}
	if got := paster.snapshot(); !reflect.DeepEqual(got, wantEvents) {
		t.Fatalf("execution order = %v, want %v", got, wantEvents)
	}
}

func TestMessageProcessorKeyInvalidKey(t *testing.T) {
	paster := &stubKeyPaster{}
	acks := make(chan protocol.Outbound, 1)
	proc := NewMessageProcessor(ProcessorConfig{
		Hostname: "host",
		Version:  "1.0.0",
		Paster:   paster,
		WriteOutbound: func(o protocol.Outbound) error {
			acks <- o
			return nil
		},
	})
	defer proc.Close()

	if err := proc.HandleInbound(protocol.Inbound{
		Type:      "key",
		ID:        "k-bad",
		Key:       "not_a_key",
		Modifiers: []string{"cmd"},
	}); err != nil {
		t.Fatalf("HandleInbound error: %v", err)
	}

	select {
	case ack := <-acks:
		if ack.OK || ack.Code != protocol.ErrCodeInvalidKey || ack.ID != "k-bad" {
			t.Fatalf("unexpected ack: %+v", ack)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for ack")
	}
	if len(paster.snapshot()) != 0 {
		t.Fatalf("expected SendKey not to be called for invalid key, got %v", paster.snapshot())
	}
}

func TestMessageProcessorKeyQueueFull(t *testing.T) {
	blockCh := make(chan struct{})
	started := make(chan struct{}, 1)
	paster := &stubKeyPaster{blockCh: blockCh, started: started}
	acks := make(chan protocol.Outbound, 4)
	proc := NewMessageProcessor(ProcessorConfig{
		Hostname:         "host",
		Version:          "1.0.0",
		Paster:           paster,
		MaxPendingPastes: 1,
		WriteOutbound: func(o protocol.Outbound) error {
			acks <- o
			return nil
		},
	})
	defer func() {
		close(blockCh)
		proc.Close()
	}()

	// Occupy the single queue slot with a blocked paste.
	if err := proc.HandleInbound(protocol.Inbound{Type: "text", ID: "t-1", Content: "slow"}); err != nil {
		t.Fatalf("HandleInbound text error: %v", err)
	}
	<-started

	// Queue is full, so key message should immediately get queue_full ack.
	if err := proc.HandleInbound(protocol.Inbound{Type: "key", ID: "k-full", Key: "enter"}); err != nil {
		t.Fatalf("HandleInbound key error: %v", err)
	}

	select {
	case ack := <-acks:
		if ack.OK || ack.ID != "k-full" || ack.Code != protocol.ErrCodeQueueFull {
			t.Fatalf("unexpected ack: %+v", ack)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for queue_full ack")
	}
}

func TestMessageProcessorKeyPermissionError(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS accessibility permission detection is darwin-only")
	}

	paster := &stubKeyPaster{
		keyErr: errors.New("osascript is not allowed to send keystrokes (1002)"),
	}
	acks := make(chan protocol.Outbound, 1)
	proc := NewMessageProcessor(ProcessorConfig{
		Hostname: "mac-host",
		Version:  "1.0.0",
		Paster:   paster,
		WriteOutbound: func(o protocol.Outbound) error {
			acks <- o
			return nil
		},
	})
	defer proc.Close()

	if err := proc.HandleInbound(protocol.Inbound{Type: "key", ID: "k-perm", Key: "c", Modifiers: []string{"cmd"}}); err != nil {
		t.Fatalf("HandleInbound error: %v", err)
	}

	select {
	case ack := <-acks:
		if ack.OK || ack.ID != "k-perm" || ack.Code != protocol.ErrCodeAccessibilityPermission {
			t.Fatalf("unexpected ack: %+v", ack)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for ack")
	}
}
