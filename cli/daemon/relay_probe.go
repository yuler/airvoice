package daemon

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/yuler/airvoice/cli/e2e"
	"github.com/yuler/airvoice/cli/relayclient"
)

const relayProbeTimeout = 5 * time.Second

// ProbeRelay tests reachability, TLS, WebSocket upgrade, and optional Bearer auth
// against a candidate Airvoice relay WebSocket URL using an ephemeral throwaway room.
func ProbeRelay(ctx context.Context, rawURL, authKey string) RelayTestResult {
	rawURL = strings.TrimSpace(rawURL)
	authKey = strings.TrimSpace(authKey)
	if rawURL == "" {
		return RelayTestResult{OK: false, Error: "relay URL is empty"}
	}
	if err := relayclient.ValidateRelayURL(rawURL); err != nil {
		return RelayTestResult{OK: false, Error: err.Error()}
	}

	probeKey, err := e2e.GenerateKey()
	if err != nil {
		return RelayTestResult{OK: false, Error: err.Error()}
	}
	keys, err := e2e.DeriveKeysFromBase64(probeKey)
	if err != nil {
		return RelayTestResult{OK: false, Error: err.Error()}
	}

	probeCtx, cancel := context.WithTimeout(ctx, relayProbeTimeout)
	defer cancel()

	headers := http.Header{}
	headers.Set("X-Airvoice-Room", keys.RoomID)
	headers.Set("X-Airvoice-Role", "host")
	headers.Set("X-Airvoice-Auth", keys.HostAuth)
	if authKey != "" {
		headers.Set("Authorization", "Bearer "+authKey)
	}

	dialer := websocket.Dialer{
		HandshakeTimeout: relayProbeTimeout,
	}

	start := time.Now()
	conn, resp, err := dialer.DialContext(probeCtx, rawURL, headers)
	elapsed := time.Since(start).Milliseconds()
	if elapsed < 1 {
		elapsed = 1
	}

	if err != nil {
		statusCode := 0
		if resp != nil {
			statusCode = resp.StatusCode
			_ = resp.Body.Close()
		}
		if statusCode == http.StatusUnauthorized || statusCode == http.StatusForbidden {
			return RelayTestResult{
				OK:        false,
				Status:    statusCode,
				LatencyMS: elapsed,
				Error:     fmt.Sprintf("HTTP %d unauthorized (check Relay Auth Key)", statusCode),
			}
		}
		if statusCode > 0 {
			return RelayTestResult{
				OK:        false,
				Status:    statusCode,
				LatencyMS: elapsed,
				Error:     fmt.Sprintf("HTTP %d: %v", statusCode, err),
			}
		}
		return RelayTestResult{
			OK:        false,
			LatencyMS: elapsed,
			Error:     err.Error(),
		}
	}

	_ = conn.WriteControl(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseNormalClosure, "probe"),
		time.Now().Add(time.Second),
	)
	_ = conn.Close()

	return RelayTestResult{
		OK:        true,
		Status:    http.StatusSwitchingProtocols,
		LatencyMS: elapsed,
	}
}
