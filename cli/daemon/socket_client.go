package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/yuler/airvoice/cli/server"
)

// ErrSocketUnavailable indicates the daemon Unix socket does not exist or could not be connected.
var ErrSocketUnavailable = errors.New("daemon socket unavailable")

// TriggerViaSocket sends a remote voice trigger request to a running airvoice daemon
// over its local Unix domain socket. Returns ErrSocketUnavailable if no daemon socket
// is reachable so callers can fall back to TCP /api/trigger.
func TriggerViaSocket(ctx context.Context, socketPath string, payload server.VoiceTriggerRequest) (server.VoiceTriggerResult, error) {
	if strings.TrimSpace(socketPath) == "" {
		socketPath = SocketPath()
	}
	if _, err := os.Stat(socketPath); err != nil {
		return server.VoiceTriggerResult{}, ErrSocketUnavailable
	}

	dialer := &net.Dialer{Timeout: 2 * time.Second}
	client := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			DialContext: func(dialCtx context.Context, _, _ string) (net.Conn, error) {
				return dialer.DialContext(dialCtx, "unix", socketPath)
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return server.VoiceTriggerResult{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://localhost/trigger", bytes.NewReader(body))
	if err != nil {
		return server.VoiceTriggerResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return server.VoiceTriggerResult{}, fmt.Errorf("%w: %v", ErrSocketUnavailable, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 8192))
	if err != nil {
		return server.VoiceTriggerResult{}, fmt.Errorf("read daemon response: %w", err)
	}

	var res server.VoiceTriggerResult
	if err := json.Unmarshal(respBody, &res); err != nil {
		if resp.StatusCode >= 400 {
			return server.VoiceTriggerResult{}, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
		}
		return server.VoiceTriggerResult{}, fmt.Errorf("invalid daemon JSON: %w", err)
	}
	if resp.StatusCode >= 400 && res.OK {
		res.OK = false
	}
	return res, nil
}
