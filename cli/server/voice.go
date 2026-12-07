package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/yuler/airvoice/cli/protocol"
)

const (
	// DefaultVoiceTriggerTimeout is how long the host waits for a mobile voice_ack.
	DefaultVoiceTriggerTimeout = 2 * time.Second
	maxTriggerRequestBytes     = 4096
)

// VoiceTriggerRequest is the JSON payload accepted by POST /api/trigger.
type VoiceTriggerRequest struct {
	Action string `json:"action"`
	Device string `json:"device,omitempty"`
}

// VoiceTriggerResult is the structured result returned by TriggerVoice and /api/trigger.
type VoiceTriggerResult struct {
	OK      bool   `json:"ok"`
	State   string `json:"state,omitempty"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
	Device  string `json:"device,omitempty"`
}

// VoiceTriggerHandler handles a local /api/trigger request, allowing hosts with
// multiple transports (LAN + Relay) to route across all connected clients.
type VoiceTriggerHandler func(ctx context.Context, req VoiceTriggerRequest) VoiceTriggerResult

// VoiceAckTracker correlates outbound voice commands with inbound voice_ack frames.
type VoiceAckTracker struct {
	mu      sync.Mutex
	pending map[string]chan protocol.Inbound
}

// NewVoiceAckTracker creates a VoiceAckTracker.
func NewVoiceAckTracker() *VoiceAckTracker {
	return &VoiceAckTracker{
		pending: make(map[string]chan protocol.Inbound),
	}
}

// Register creates a buffered response channel for a voice command ID.
func (t *VoiceAckTracker) Register(id string) chan protocol.Inbound {
	ch := make(chan protocol.Inbound, 1)
	t.mu.Lock()
	t.pending[id] = ch
	t.mu.Unlock()
	return ch
}

// Resolve delivers a voice_ack to a waiting caller if its ID is pending.
func (t *VoiceAckTracker) Resolve(ack protocol.Inbound) bool {
	if ack.ID == "" {
		return false
	}
	t.mu.Lock()
	ch, ok := t.pending[ack.ID]
	if ok {
		delete(t.pending, ack.ID)
	}
	t.mu.Unlock()
	if !ok {
		return false
	}
	select {
	case ch <- ack:
	default:
	}
	return true
}

// Cancel removes a pending voice command ID without delivering an ack.
func (t *VoiceAckTracker) Cancel(id string) {
	t.mu.Lock()
	delete(t.pending, id)
	t.mu.Unlock()
}

// CloseAll unblocks all pending waiters (e.g. when a peer disconnects).
func (t *VoiceAckTracker) CloseAll() {
	t.mu.Lock()
	pending := t.pending
	t.pending = make(map[string]chan protocol.Inbound)
	t.mu.Unlock()
	for _, ch := range pending {
		close(ch)
	}
}

// SetVoiceTriggerHandler overrides the handler used by POST /api/trigger.
func (s *Server) SetVoiceTriggerHandler(fn VoiceTriggerHandler) {
	s.voiceHandlerMu.Lock()
	s.voiceHandler = fn
	s.voiceHandlerMu.Unlock()
}

func (s *Server) voiceTriggerTimeout() time.Duration {
	if s.cfg.VoiceTriggerTimeout > 0 {
		return s.cfg.VoiceTriggerTimeout
	}
	return DefaultVoiceTriggerTimeout
}

// BestVoiceTarget returns metadata for the LAN client that would be selected
// for a voice trigger matching deviceFilter.
func (s *Server) BestVoiceTarget(deviceFilter string) (ClientInfo, bool) {
	info, _, ok := s.hub.SelectVoiceTarget(deviceFilter)
	return info, ok
}

// VoiceCapableDevices returns a deduplicated, sorted list of connected LAN
// device names that advertise the "voice_trigger" capability.
func (s *Server) VoiceCapableDevices() []string {
	clients := s.hub.Clients()
	seen := make(map[string]struct{}, len(clients))
	out := make([]string, 0, len(clients))
	for _, c := range clients {
		if !c.HasCapability(protocol.CapabilityVoiceTrigger) {
			continue
		}
		name := strings.TrimSpace(c.DeviceName)
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// TriggerVoice sends a voice command to the best matching LAN client that
// advertises "voice_trigger" and awaits its voice_ack response.
func (s *Server) TriggerVoice(ctx context.Context, action, deviceFilter string) VoiceTriggerResult {
	normAction, err := protocol.NormalizeVoiceAction(action)
	if err != nil {
		return VoiceTriggerResult{
			OK:      false,
			Code:    protocol.ErrCodeUnsupported,
			Message: err.Error(),
		}
	}

	info, writeOutbound, ok := s.hub.SelectVoiceTarget(deviceFilter)
	if !ok {
		msg := "No connected phone supports remote voice trigger"
		if strings.TrimSpace(deviceFilter) != "" {
			msg = "Target device not connected or does not support remote voice trigger"
		}
		return VoiceTriggerResult{
			OK:      false,
			Code:    protocol.ErrCodeNoCapableDevice,
			Message: msg,
		}
	}

	id := uuid.NewString()
	ch := s.voiceTracker.Register(id)
	defer s.voiceTracker.Cancel(id)

	cmd := protocol.Outbound{
		Type:   "voice",
		ID:     id,
		Action: normAction,
		TS:     time.Now().Unix(),
	}
	if err := writeOutbound(cmd); err != nil {
		return VoiceTriggerResult{
			OK:      false,
			Code:    protocol.ErrCodeNoCapableDevice,
			Message: "Failed to send voice command to phone",
			Device:  info.DeviceName,
		}
	}

	return WaitVoiceAck(ctx, ch, s.voiceTriggerTimeout(), info.DeviceName)
}

// WaitVoiceAck waits for a voice_ack on ch up to timeout or ctx cancellation.
func WaitVoiceAck(ctx context.Context, ch <-chan protocol.Inbound, timeout time.Duration, device string) VoiceTriggerResult {
	if timeout <= 0 {
		timeout = DefaultVoiceTriggerTimeout
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case ack, ok := <-ch:
		if !ok {
			return VoiceTriggerResult{
				OK:      false,
				Code:    protocol.ErrCodeNoCapableDevice,
				Message: "Phone disconnected before responding",
				Device:  device,
			}
		}
		return VoiceTriggerResult{
			OK:      ack.OK,
			State:   ack.State,
			Code:    ack.Code,
			Message: ack.Message,
			Device:  device,
		}
	case <-timer.C:
		return VoiceTriggerResult{
			OK:      false,
			Code:    protocol.ErrCodeTimeout,
			Message: "Phone did not respond",
			Device:  device,
		}
	case <-ctx.Done():
		return VoiceTriggerResult{
			OK:      false,
			Code:    protocol.ErrCodeTimeout,
			Message: "Voice trigger canceled",
			Device:  device,
		}
	}
}

func (s *Server) handleTrigger(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isLoopbackRemoteAddr(r.RemoteAddr) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if !s.validToken(extractBearerToken(r)) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req VoiceTriggerRequest
	if r.Body != nil {
		data, err := io.ReadAll(io.LimitReader(r.Body, maxTriggerRequestBytes))
		if err != nil {
			writeTriggerJSON(w, http.StatusBadRequest, VoiceTriggerResult{
				OK:      false,
				Code:    protocol.ErrCodeUnsupported,
				Message: "Failed to read request body",
			})
			return
		}
		if len(strings.TrimSpace(string(data))) > 0 {
			if err := json.Unmarshal(data, &req); err != nil {
				writeTriggerJSON(w, http.StatusBadRequest, VoiceTriggerResult{
					OK:      false,
					Code:    protocol.ErrCodeUnsupported,
					Message: "Invalid JSON request body",
				})
				return
			}
		}
	}

	normAction, err := protocol.NormalizeVoiceAction(req.Action)
	if err != nil {
		writeTriggerJSON(w, http.StatusBadRequest, VoiceTriggerResult{
			OK:      false,
			Code:    protocol.ErrCodeUnsupported,
			Message: err.Error(),
		})
		return
	}
	req.Action = normAction

	s.voiceHandlerMu.RLock()
	handler := s.voiceHandler
	s.voiceHandlerMu.RUnlock()

	var res VoiceTriggerResult
	if handler != nil {
		res = handler(r.Context(), req)
	} else {
		res = s.TriggerVoice(r.Context(), req.Action, req.Device)
	}
	writeTriggerJSON(w, http.StatusOK, res)
}

func writeTriggerJSON(w http.ResponseWriter, status int, res VoiceTriggerResult) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(res)
}

func isLoopbackRemoteAddr(remoteAddr string) bool {
	ipStr := clientIP(remoteAddr)
	ip := net.ParseIP(ipStr)
	return ip != nil && ip.IsLoopback()
}

func extractBearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if len(auth) >= 7 && strings.EqualFold(auth[:7], "Bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}

// ErrTriggerFailed is a helper sentinel when wrapping non-OK VoiceTriggerResult.
var ErrTriggerFailed = errors.New("voice trigger failed")
