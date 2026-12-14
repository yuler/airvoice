package relay

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/yuler/airvoice/cli/e2e"
)

func TestStatsAtomicCounters(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	st := newStats(func() time.Time { return now })

	st.RecordRoomCreated()
	st.RecordRoomCreated()
	st.RecordForward("room-a", 128)
	st.RecordForward("room-b", 256)
	st.RecordRateLimited()
	st.RecordQuotaExceeded()
	st.RecordMessageTooLarge()
	st.RecordAuthFailure()

	snap := st.AdminSnapshot(3)
	if snap.OnlineRooms != 3 {
		t.Fatalf("OnlineRooms = %d, want 3", snap.OnlineRooms)
	}
	if snap.TotalRooms != 2 {
		t.Fatalf("TotalRooms = %d, want 2", snap.TotalRooms)
	}
	if snap.MessagesForwarded != 2 {
		t.Fatalf("MessagesForwarded = %d, want 2", snap.MessagesForwarded)
	}
	if snap.BytesForwarded != 384 {
		t.Fatalf("BytesForwarded = %d, want 384", snap.BytesForwarded)
	}
	if snap.Messages24h != 2 {
		t.Fatalf("Messages24h = %d, want 2", snap.Messages24h)
	}
	if snap.Bytes24h != 384 {
		t.Fatalf("Bytes24h = %d, want 384", snap.Bytes24h)
	}
	if snap.RateLimited != 1 || snap.QuotaExceeded != 1 || snap.MessageTooLarge != 1 || snap.AuthFailures != 1 {
		t.Fatalf("unexpected rejection counters: %+v", snap)
	}
}

func TestStatsRingBufferRolloverAnd24hExpiry(t *testing.T) {
	now := time.Unix(1700000040, 0).UTC() // aligned to some minute
	st := newStats(func() time.Time { return now })

	st.RecordForward("room-1", 100)
	st.RecordForward("room-1", 50)

	// Advance 5 minutes and record another message.
	now = now.Add(5 * time.Minute)
	st.RecordForward("room-2", 200)

	pub := st.PublicSnapshot(2)
	if pub.Messages24h != 3 {
		t.Fatalf("Messages24h = %d, want 3", pub.Messages24h)
	}
	if len(pub.PerMinute) != publicPerMinuteBuckets {
		t.Fatalf("len(PerMinute) = %d, want %d", len(pub.PerMinute), publicPerMinuteBuckets)
	}
	// Latest bucket is index len-1, 5 minutes ago is index len-6.
	lastIdx := len(pub.PerMinute) - 1
	if pub.PerMinute[lastIdx] != 1 {
		t.Fatalf("PerMinute[last] = %d, want 1", pub.PerMinute[lastIdx])
	}
	if pub.PerMinute[lastIdx-5] != 2 {
		t.Fatalf("PerMinute[last-5] = %d, want 2", pub.PerMinute[lastIdx-5])
	}

	// Advance 24 hours from the first message (so first bucket expires, second is still within 24h).
	now = now.Add(23*time.Hour + 55*time.Minute)
	pub = st.PublicSnapshot(1)
	if pub.Messages24h != 1 {
		t.Fatalf("Messages24h after 24h = %d, want 1", pub.Messages24h)
	}

	// Advance another 10 minutes: all 24h buckets expired, lifetime counter remains.
	now = now.Add(10 * time.Minute)
	admin := st.AdminSnapshot(0)
	if admin.Messages24h != 0 {
		t.Fatalf("Messages24h after full expiry = %d, want 0", admin.Messages24h)
	}
	if admin.MessagesForwarded != 3 {
		t.Fatalf("lifetime MessagesForwarded = %d, want 3", admin.MessagesForwarded)
	}
}

func TestStatsActiveWindowDecay(t *testing.T) {
	now := time.Unix(1700000000, 0).UTC()
	st := newStats(func() time.Time { return now })

	st.RecordForward("room-secret-a", 64)
	st.RecordForward("room-secret-a", 64)
	now = now.Add(4 * time.Second)
	st.RecordForward("room-secret-b", 64)

	pub := st.PublicSnapshot(2)
	if len(pub.Active) != 2 {
		t.Fatalf("len(Active) = %d, want 2 (got %v)", len(pub.Active), pub.Active)
	}
	sum := 0
	for _, n := range pub.Active {
		sum += n
	}
	if sum != 3 {
		t.Fatalf("sum(Active) = %d, want 3 (got %v)", sum, pub.Active)
	}

	// Advance 7s (total 11s since room-a, 7s since room-b): room-a should decay out.
	now = now.Add(7 * time.Second)
	pub = st.PublicSnapshot(2)
	if len(pub.Active) != 1 || pub.Active[0] != 1 {
		t.Fatalf("Active after partial decay = %v, want [1]", pub.Active)
	}

	// Advance another 5s: everything decayed; Sweep cleans up map.
	now = now.Add(5 * time.Second)
	st.Sweep()
	pub = st.PublicSnapshot(0)
	if len(pub.Active) != 0 {
		t.Fatalf("Active after full decay = %v, want empty", pub.Active)
	}
}

func TestServerStatsHooks(t *testing.T) {
	cfg := DefaultConfig()
	cfg.AuthKey = "secret-relay-key"
	cfg.MaxMessageBytes = 256
	cfg.RatePerMinute = 60
	cfg.RateBurst = 2
	cfg.DailyMessageLimit = 3

	srv, baseURL := newTestServer(t, cfg)
	keys := newDerivedPair(t)

	// 1. Auth failure via wrong bearer token.
	if _, resp, err := dialPeer(t, baseURL, keys.RoomID, RoleHost, keys.HostAuth, "wrong-key", nil); err == nil {
		t.Fatal("expected auth failure")
	} else if resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %v", resp)
	}

	// 2. Connect host and client.
	host := mustDialPeer(t, baseURL, keys.RoomID, RoleHost, keys.HostAuth, cfg.AuthKey, nil)
	_ = readJSON(t, host) // peer_status false

	client := mustDialPeer(t, baseURL, keys.RoomID, RoleClient, keys.ClientAuth, cfg.AuthKey, nil)
	_ = readJSON(t, host)   // peer_status true
	_ = readJSON(t, client) // peer_status true

	// 3. Forward 2 valid messages (burst = 2).
	frame, err := json.Marshal(map[string]any{"type": e2e.EnvelopeType, "v": 1, "n": "aa", "c": "bb"})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := client.WriteMessage(websocket.TextMessage, frame); err != nil {
			t.Fatalf("write %d: %v", i, err)
		}
		_ = readJSON(t, host)
	}

	// 4. Third immediate message hits rate_limited.
	if err := client.WriteMessage(websocket.TextMessage, frame); err != nil {
		t.Fatalf("write rate limit: %v", err)
	}
	errMsg := readJSON(t, client)
	if errMsg["code"] != "rate_limited" {
		t.Fatalf("expected rate_limited, got %v", errMsg)
	}

	// 5. Oversized frame hits message_too_large.
	big := `{"type":"e2e","c":"` + strings.Repeat("x", 300) + `"}`
	if err := client.WriteMessage(websocket.TextMessage, []byte(big)); err != nil {
		t.Fatalf("write big: %v", err)
	}
	errMsg = readJSON(t, client)
	if errMsg["code"] != "message_too_large" {
		t.Fatalf("expected message_too_large, got %v", errMsg)
	}

	snap := srv.Stats().AdminSnapshot(srv.Hub().RoomCount())
	if snap.AuthFailures != 1 {
		t.Fatalf("AuthFailures = %d, want 1", snap.AuthFailures)
	}
	if snap.TotalRooms != 1 || snap.OnlineRooms != 1 {
		t.Fatalf("rooms: total=%d online=%d, want 1/1", snap.TotalRooms, snap.OnlineRooms)
	}
	if snap.MessagesForwarded != 2 {
		t.Fatalf("MessagesForwarded = %d, want 2", snap.MessagesForwarded)
	}
	if snap.BytesForwarded != int64(2*len(frame)) {
		t.Fatalf("BytesForwarded = %d, want %d", snap.BytesForwarded, 2*len(frame))
	}
	if snap.RateLimited != 1 {
		t.Fatalf("RateLimited = %d, want 1", snap.RateLimited)
	}
	if snap.MessageTooLarge != 1 {
		t.Fatalf("MessageTooLarge = %d, want 1", snap.MessageTooLarge)
	}

	// 6. Test quota_exceeded with a separate server that has DailyMessageLimit = 1.
	cfg2 := DefaultConfig()
	cfg2.RatePerMinute = 0
	cfg2.DailyMessageLimit = 1
	srv2, baseURL2 := newTestServer(t, cfg2)
	keys2 := newDerivedPair(t)
	h2 := mustDialPeer(t, baseURL2, keys2.RoomID, RoleHost, keys2.HostAuth, "", nil)
	_ = readJSON(t, h2)
	c2 := mustDialPeer(t, baseURL2, keys2.RoomID, RoleClient, keys2.ClientAuth, "", nil)
	_ = readJSON(t, h2)
	_ = readJSON(t, c2)

	if err := c2.WriteMessage(websocket.TextMessage, frame); err != nil {
		t.Fatal(err)
	}
	_ = readJSON(t, h2)
	if err := c2.WriteMessage(websocket.TextMessage, frame); err != nil {
		t.Fatal(err)
	}
	errMsg = readJSON(t, c2)
	if errMsg["code"] != "quota_exceeded" {
		t.Fatalf("expected quota_exceeded, got %v", errMsg)
	}
	snap2 := srv2.Stats().AdminSnapshot(srv2.Hub().RoomCount())
	if snap2.QuotaExceeded != 1 {
		t.Fatalf("QuotaExceeded = %d, want 1", snap2.QuotaExceeded)
	}
}
