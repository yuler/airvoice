package server

import (
	"sort"
	"strings"
	"sync"

	"github.com/gorilla/websocket"
)

// ClientInfo describes a connected LAN WebSocket client.
type ClientInfo struct {
	ID         uint64
	RemoteAddr string
	DeviceName string
}

// Hub maintains all active WebSocket connections.
type Hub struct {
	mu      sync.Mutex
	conns   map[*websocket.Conn]*ClientInfo
	nextID  uint64
	pending int
}

// NewHub initializes and returns a Hub.
func NewHub() *Hub {
	return &Hub{
		conns: make(map[*websocket.Conn]*ClientInfo),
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
	h.conns[conn] = &ClientInfo{
		ID:         h.nextID,
		RemoteAddr: remote,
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
	info, ok := h.conns[conn]
	if !ok || info.DeviceName == trimmed {
		return false
	}
	info.DeviceName = trimmed
	return true
}

// Clients returns a stable snapshot of all connected clients ordered by connection ID.
func (h *Hub) Clients() []ClientInfo {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]ClientInfo, 0, len(h.conns))
	for _, info := range h.conns {
		out = append(out, *info)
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
	h.conns = make(map[*websocket.Conn]*ClientInfo)
	return n
}
