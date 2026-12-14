package relay

import (
	"crypto/rand"
	"encoding/binary"
	"hash/fnv"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

const (
	statsRingMinutes       = 24 * 60 // 1440 per-minute buckets (rolling 24h)
	publicPerMinuteBuckets = 30
	activeWindowSeconds    = 10
)

type minuteBucket struct {
	minute   int64
	messages int64
	bytes    int64
}

type recentRoomWindow struct {
	orderKey uint64
	lastSec  int64
	secs     [activeWindowSeconds]int64
	counts   [activeWindowSeconds]int
}

// PublicStats is the coarse, zero-knowledge payload returned by GET /stats.
type PublicStats struct {
	// Process-wide counters of encrypted frames, without room or payload details.
	ToHost        int64 `json:"to_host"`
	ToClient      int64 `json:"to_client"`
	OnlineRooms   int   `json:"online_rooms"`
	Messages24h   int64 `json:"messages_24h"`
	PerMinute     []int `json:"per_minute"`
	Active        []int `json:"active"`
	WindowSeconds int   `json:"window_seconds"`
}

// MinutePoint is a single per-minute data point in AdminStats.
type MinutePoint struct {
	Time     int64 `json:"t"`
	Messages int64 `json:"messages"`
	Bytes    int64 `json:"bytes"`
}

// AdminStats is the full operational snapshot returned by GET /admin/stats.
type AdminStats struct {
	UptimeSeconds     int64         `json:"uptime_seconds"`
	OnlineRooms       int           `json:"online_rooms"`
	TotalRooms        int64         `json:"total_rooms"`
	MessagesForwarded int64         `json:"messages_forwarded"`
	BytesForwarded    int64         `json:"bytes_forwarded"`
	Messages24h       int64         `json:"messages_24h"`
	Bytes24h          int64         `json:"bytes_24h"`
	RateLimited       int64         `json:"rate_limited"`
	QuotaExceeded     int64         `json:"quota_exceeded"`
	MessageTooLarge   int64         `json:"message_too_large"`
	AuthFailures      int64         `json:"auth_failures"`
	PerMinute         []MinutePoint `json:"per_minute"`
}

// Stats tracks in-memory relay traffic counters, a rolling 24h per-minute ring
// buffer, and a short anonymous per-room activity window.
type Stats struct {
	now       func() time.Time
	startedAt time.Time
	hashSalt  uint64

	messagesForwarded atomic.Int64
	bytesForwarded    atomic.Int64
	totalRooms        atomic.Int64
	rateLimited       atomic.Int64
	quotaExceeded     atomic.Int64
	messageTooLarge   atomic.Int64
	authFailures      atomic.Int64

	mu               sync.Mutex
	toHost, toClient int64
	ring             [statsRingMinutes]minuteBucket
	roomActivity     map[string]*recentRoomWindow
}

func newStats(now func() time.Time) *Stats {
	if now == nil {
		now = time.Now
	}
	var saltBuf [8]byte
	_, _ = rand.Read(saltBuf[:])
	return &Stats{
		now:          now,
		startedAt:    now(),
		hashSalt:     binary.LittleEndian.Uint64(saltBuf[:]),
		roomActivity: make(map[string]*recentRoomWindow),
	}
}

func (s *Stats) RecordRoomCreated()     { s.totalRooms.Add(1) }
func (s *Stats) RecordRateLimited()     { s.rateLimited.Add(1) }
func (s *Stats) RecordQuotaExceeded()   { s.quotaExceeded.Add(1) }
func (s *Stats) RecordMessageTooLarge() { s.messageTooLarge.Add(1) }
func (s *Stats) RecordAuthFailure()     { s.authFailures.Add(1) }

// RecordForward records a successfully forwarded encrypted frame.
func (s *Stats) RecordForward(roomID string, nBytes int64, sender Role) {
	s.messagesForwarded.Add(1)
	s.bytesForwarded.Add(nBytes)

	nowSec := s.now().Unix()
	nowMin := nowSec / 60

	s.mu.Lock()
	switch sender {
	case RoleClient:
		s.toHost++
	case RoleHost:
		s.toClient++
	}
	idx := int(nowMin % statsRingMinutes)
	if idx < 0 {
		idx += statsRingMinutes
	}
	b := &s.ring[idx]
	if b.minute != nowMin {
		*b = minuteBucket{minute: nowMin}
	}
	b.messages++
	b.bytes += nBytes

	if roomID != "" {
		w, ok := s.roomActivity[roomID]
		if !ok {
			w = &recentRoomWindow{orderKey: s.saltedKey(roomID)}
			s.roomActivity[roomID] = w
		}
		secIdx := int(nowSec % activeWindowSeconds)
		if secIdx < 0 {
			secIdx += activeWindowSeconds
		}
		if w.secs[secIdx] != nowSec {
			w.secs[secIdx] = nowSec
			w.counts[secIdx] = 0
		}
		w.counts[secIdx]++
		w.lastSec = nowSec
	}
	s.mu.Unlock()
}

// Sweep removes expired per-room activity entries.
func (s *Stats) Sweep() {
	cutoff := s.now().Unix() - activeWindowSeconds
	s.mu.Lock()
	for id, w := range s.roomActivity {
		if w.lastSec <= cutoff {
			delete(s.roomActivity, id)
		}
	}
	s.mu.Unlock()
}

// PublicSnapshot returns the coarse public stats payload.
func (s *Stats) PublicSnapshot(onlineRooms int) PublicStats {
	nowSec := s.now().Unix()
	curMin := nowSec / 60
	cutoff24h := curMin - statsRingMinutes + 1
	activeCutoff := nowSec - activeWindowSeconds

	s.mu.Lock()
	toHost, toClient := s.toHost, s.toClient
	var msgs24h int64
	for i := range s.ring {
		b := s.ring[i]
		if b.minute >= cutoff24h && b.minute <= curMin {
			msgs24h += b.messages
		}
	}

	perMin := make([]int, publicPerMinuteBuckets)
	startMin := curMin - int64(publicPerMinuteBuckets) + 1
	for i := 0; i < publicPerMinuteBuckets; i++ {
		targetMin := startMin + int64(i)
		idx := int(targetMin % statsRingMinutes)
		if idx < 0 {
			idx += statsRingMinutes
		}
		if s.ring[idx].minute == targetMin {
			perMin[i] = int(s.ring[idx].messages)
		}
	}

	type activeEntry struct {
		key   uint64
		count int
	}
	entries := make([]activeEntry, 0, len(s.roomActivity))
	for _, w := range s.roomActivity {
		if w.lastSec <= activeCutoff {
			continue
		}
		sum := 0
		for j := 0; j < activeWindowSeconds; j++ {
			if w.secs[j] > activeCutoff && w.secs[j] <= nowSec {
				sum += w.counts[j]
			}
		}
		if sum > 0 {
			entries = append(entries, activeEntry{key: w.orderKey, count: sum})
		}
	}
	s.mu.Unlock()

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].key < entries[j].key
	})
	active := make([]int, len(entries))
	for i, e := range entries {
		active[i] = e.count
	}

	return PublicStats{
		ToHost: toHost, ToClient: toClient,
		OnlineRooms:   onlineRooms,
		Messages24h:   msgs24h,
		PerMinute:     perMin,
		Active:        active,
		WindowSeconds: activeWindowSeconds,
	}
}

// AdminSnapshot returns the complete operational stats payload.
func (s *Stats) AdminSnapshot(onlineRooms int) AdminStats {
	now := s.now()
	curMin := now.Unix() / 60
	cutoff24h := curMin - statsRingMinutes + 1

	s.mu.Lock()
	var msgs24h, bytes24h int64
	perMin := make([]MinutePoint, statsRingMinutes)
	for i := 0; i < statsRingMinutes; i++ {
		targetMin := cutoff24h + int64(i)
		idx := int(targetMin % statsRingMinutes)
		if idx < 0 {
			idx += statsRingMinutes
		}
		pt := MinutePoint{Time: targetMin * 60}
		if s.ring[idx].minute == targetMin {
			pt.Messages = s.ring[idx].messages
			pt.Bytes = s.ring[idx].bytes
			msgs24h += pt.Messages
			bytes24h += pt.Bytes
		}
		perMin[i] = pt
	}
	s.mu.Unlock()

	uptime := int64(now.Sub(s.startedAt).Seconds())
	if uptime < 0 {
		uptime = 0
	}

	return AdminStats{
		UptimeSeconds:     uptime,
		OnlineRooms:       onlineRooms,
		TotalRooms:        s.totalRooms.Load(),
		MessagesForwarded: s.messagesForwarded.Load(),
		BytesForwarded:    s.bytesForwarded.Load(),
		Messages24h:       msgs24h,
		Bytes24h:          bytes24h,
		RateLimited:       s.rateLimited.Load(),
		QuotaExceeded:     s.quotaExceeded.Load(),
		MessageTooLarge:   s.messageTooLarge.Load(),
		AuthFailures:      s.authFailures.Load(),
		PerMinute:         perMin,
	}
}

func (s *Stats) saltedKey(roomID string) uint64 {
	h := fnv.New64a()
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], s.hashSalt)
	_, _ = h.Write(buf[:])
	_, _ = h.Write([]byte(roomID))
	return h.Sum64()
}
