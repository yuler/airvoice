package server

import (
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/yuler/airvoice/cli/protocol"
)

// ClientInfo describes a connected LAN WebSocket client.
type ClientInfo struct {
	ID           uint64
	RemoteAddr   string
	DeviceName   string
	App          string
	Capabilities []string
	LastActiveAt time.Time
}

// HasCapability reports whether the client advertised the given capability.
func (c ClientInfo) HasCapability(cap string) bool {
	for _, existing := range c.Capabilities {
		if existing == cap {
			return true
		}
	}
	return false
}

type clientEntry struct {
	info          ClientInfo
	writeOutbound func(protocol.Outbound) error
}

// Hub maintains all active WebSocket connections.
type Hub struct {
	mu      sync.Mutex
	conns   map[*websocket.Conn]*clientEntry
	nextID  uint64
	pending int
}

// NewHub initializes and returns a Hub.
func NewHub() *Hub {
	return &Hub{
		conns: make(map[*websocket.Conn]*clientEntry),
	}
}

// TryReserve reserves a connection slot if active + pending connections are below max.
func (h *Hub) TryReserve(max int) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if max > 0 && len(h.conns)+h.pending >= max {
		return false
	}
	h.pending++
	return true
}

// CancelReserve releases a previously reserved connection slot after a failed upgrade.
func (h *Hub) CancelReserve() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.pending > 0 {
		h.pending--
	}
}

// AddReserved promotes a reserved slot into an active connection.
func (h *Hub) AddReserved(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.pending > 0 {
		h.pending--
	}
	h.addLocked(conn)
}

// Add registers a connection.
func (h *Hub) Add(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.addLocked(conn)
}

func (h *Hub) addLocked(conn *websocket.Conn) {
	if _, exists := h.conns[conn]; exists {
		return
	}
	h.nextID++
	remote := ""
	if conn != nil && conn.RemoteAddr() != nil {
		remote = conn.RemoteAddr().String()
	}
	h.conns[conn] = &clientEntry{
		info: ClientInfo{
			ID:           h.nextID,
			RemoteAddr:   remote,
			LastActiveAt: time.Now(),
		},
	}
}

// SetWriteFunc registers the thread-safe outbound writer for a connection.
func (h *Hub) SetWriteFunc(conn *websocket.Conn, fn func(protocol.Outbound) error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if entry, ok := h.conns[conn]; ok {
		entry.writeOutbound = fn
	}
}

// SetDevice records the device name reported in a client's hello handshake.
func (h *Hub) SetDevice(conn *websocket.Conn, name string) bool {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	entry, ok := h.conns[conn]
	if !ok || entry.info.DeviceName == trimmed {
		return false
	}
	entry.info.DeviceName = trimmed
	return true
}

// SetHello records device metadata and capabilities from a client hello frame.
func (h *Hub) SetHello(conn *websocket.Conn, device, app string, capabilities []string, now time.Time) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	entry, ok := h.conns[conn]
	if !ok {
		return false
	}
	changed := false
	if trimmed := strings.TrimSpace(device); trimmed != "" && entry.info.DeviceName != trimmed {
		entry.info.DeviceName = trimmed
		changed = true
	}
	if trimmedApp := strings.TrimSpace(app); trimmedApp != "" && entry.info.App != trimmedApp {
		entry.info.App = trimmedApp
		changed = true
	}
	caps := normalizeCapabilities(capabilities)
	if !stringSlicesEqual(entry.info.Capabilities, caps) {
		entry.info.Capabilities = caps
		changed = true
	}
	if now.IsZero() {
		now = time.Now()
	}
	entry.info.LastActiveAt = now
	return changed
}

// Touch updates the last-active timestamp for a connected client.
func (h *Hub) Touch(conn *websocket.Conn, now time.Time) {
	if now.IsZero() {
		now = time.Now()
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if entry, ok := h.conns[conn]; ok {
		entry.info.LastActiveAt = now
	}
}

// SelectVoiceTarget chooses the best LAN client advertising "voice_trigger".
// When deviceFilter is non-empty, only clients whose DeviceName matches
// (case-insensitive) are considered. Ties are broken by most recent activity,
// then highest connection ID.
func (h *Hub) SelectVoiceTarget(deviceFilter string) (ClientInfo, func(protocol.Outbound) error, bool) {
	filter := strings.TrimSpace(deviceFilter)
	h.mu.Lock()
	defer h.mu.Unlock()

	var best *clientEntry
	for _, entry := range h.conns {
		if entry.writeOutbound == nil || !entry.info.HasCapability(protocol.CapabilityVoiceTrigger) {
			continue
		}
		if filter != "" && !strings.EqualFold(strings.TrimSpace(entry.info.DeviceName), filter) {
			continue
		}
		if best == nil ||
			entry.info.LastActiveAt.After(best.info.LastActiveAt) ||
			(entry.info.LastActiveAt.Equal(best.info.LastActiveAt) && entry.info.ID > best.info.ID) {
			best = entry
		}
	}
	if best == nil {
		return ClientInfo{}, nil, false
	}
	return cloneClientInfo(best.info), best.writeOutbound, true
}

// Clients returns a stable snapshot of all connected clients ordered by connection ID.
func (h *Hub) Clients() []ClientInfo {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]ClientInfo, 0, len(h.conns))
	for _, entry := range h.conns {
		out = append(out, cloneClientInfo(entry.info))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Remove unregisters a connection and closes it.
// Returns true if the connection was present.
func (h *Hub) Remove(conn *websocket.Conn) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.conns[conn]; ok {
		conn.Close()
		delete(h.conns, conn)
		return true
	}
	return false
}

// Count returns the number of active connections.
func (h *Hub) Count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.conns)
}

// CloseAll closes all tracked connections and returns how many were closed.
func (h *Hub) CloseAll() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	n := len(h.conns)
	for conn := range h.conns {
		conn.Close()
	}
	h.conns = make(map[*websocket.Conn]*clientEntry)
	return n
}

func cloneClientInfo(info ClientInfo) ClientInfo {
	if len(info.Capabilities) > 0 {
		info.Capabilities = append([]string(nil), info.Capabilities...)
	}
	return info
}

func normalizeCapabilities(caps []string) []string {
	if len(caps) == 0 {
		return nil
	}
	out := make([]string, 0, len(caps))
	seen := make(map[string]struct{}, len(caps))
	for _, c := range caps {
		trimmed := strings.TrimSpace(c)
		if trimmed == "" {
			continue
		}
		if _, dup := seen[trimmed]; dup {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func stringSlicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
