package main

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/instance"
	"github.com/yuler/airvoice/cli/protocol"
	"github.com/yuler/airvoice/cli/server"
)

func init() {
	// Keep tests from showing real desktop notifications.
	notifyTriggerFailure = func(string, string, string) {}
}

func TestResolveTriggerPort(t *testing.T) {
	dir := t.TempDir()
	lockPath := filepath.Join(dir, "instance.lock")

	lock, err := instance.Acquire(lockPath, instance.KindCLI)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	defer lock.Release()

	if err := lock.SetPort(7659); err != nil {
		t.Fatalf("SetPort: %v", err)
	}

	// 1. Explicit flag wins.
	if got := resolveTriggerPort(8888, lockPath, 7655); got != 8888 {
		t.Errorf("flag port: got %d, want 8888", got)
	}
	// 2. Lock file port beats saved port.
	if got := resolveTriggerPort(0, lockPath, 7655); got != 7659 {
		t.Errorf("lock port: got %d, want 7659", got)
	}
	// 3. Fallback to saved port when lock has no port.
	if got := resolveTriggerPort(0, filepath.Join(dir, "missing.lock"), 7655); got != 7655 {
		t.Errorf("saved port: got %d, want 7655", got)
	}
}

func TestRunTriggerIO(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, "settings.json")
	lockPath := filepath.Join(dir, "instance.lock")

	if err := config.Save(settingsPath, config.Settings{Token: "tok-123", Port: 7654}); err != nil {
		t.Fatalf("Save settings: %v", err)
	}

	var nextResult server.VoiceTriggerResult
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/trigger" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer tok-123" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(nextResult)
	}))
	defer ts.Close()

	_, portStr, err := net.SplitHostPort(ts.Listener.Addr().String())
	if err != nil {
		t.Fatalf("SplitHostPort: %v", err)
	}
	port, _ := strconv.Atoi(portStr)

	// Success case
	nextResult = server.VoiceTriggerResult{
		OK:     true,
		State:  protocol.VoiceStateListening,
		Device: "Pixel 9",
	}
	var stdout, stderr bytes.Buffer
	code := runTriggerIO([]string{"--action", "toggle", "--port", strconv.Itoa(port)}, settingsPath, lockPath, ts.Client(), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr=%q)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "listening (Pixel 9)") {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}

	// Error ack case
	nextResult = server.VoiceTriggerResult{
		OK:      false,
		Code:    protocol.ErrCodeAppNotInForeground,
		Message: "Open Airvoice on your phone first",
	}
	stdout.Reset()
	stderr.Reset()
	code = runTriggerIO([]string{"--port", strconv.Itoa(port)}, settingsPath, lockPath, ts.Client(), &stdout, &stderr)
	if code == 0 {
		t.Fatalf("expected non-zero exit on error ack")
	}
	if !strings.Contains(stderr.String(), "app_not_in_foreground") {
		t.Fatalf("expected error code in stderr, got %q", stderr.String())
	}
}
