package server

import (
	"errors"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/yuler/airvoice/cli/protocol"
)

type stubErrorPaster struct {
	err error
}

func (s stubErrorPaster) Paste(string) error { return s.err }
func (s stubErrorPaster) Name() string       { return "stub" }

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
