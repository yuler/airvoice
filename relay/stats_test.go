package relay

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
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
	st.RecordForward("room-a", 128, RoleClient)
	st.RecordForward("room-b", 256, RoleClient)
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

	st.RecordForward("room-1", 100, RoleClient)
	st.RecordForward("room-1", 50, RoleClient)

	// Advance 5 minutes and record another message.
	now = now.Add(5 * time.Minute)
	st.RecordForward("room-2", 200, RoleClient)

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

	st.RecordForward("room-secret-a", 64, RoleClient)
	st.RecordForward("room-secret-a", 64, RoleClient)
	now = now.Add(4 * time.Second)
	st.RecordForward("room-secret-b", 64, RoleClient)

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

func TestPublicStatsEndpoint(t *testing.T) {
	var mu sync.Mutex
	now := time.Unix(1700000000, 0).UTC()
	nowFn := func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return now
	}
	advance := func(d time.Duration) {
		mu.Lock()
		now = now.Add(d)
		mu.Unlock()
	}

	cfg := DefaultConfig()
	cfg.Now = nowFn
	cfg.StatsRateLimit = 60
	cfg.StatsRateBurst = 5
	_, baseURL := newTestServer(t, cfg)
	keys := newDerivedPair(t)

	host := mustDialPeer(t, baseURL, keys.RoomID, RoleHost, keys.HostAuth, "", nil)
	_ = readJSON(t, host)
	client := mustDialPeer(t, baseURL, keys.RoomID, RoleClient, keys.ClientAuth, "", nil)
	_ = readJSON(t, host)
	_ = readJSON(t, client)

	frame, _ := json.Marshal(map[string]any{"type": e2e.EnvelopeType, "v": 1, "n": "aa", "c": "bb"})
	if err := client.WriteMessage(websocket.TextMessage, frame); err != nil {
		t.Fatal(err)
	}
	_ = readJSON(t, host)

	// 1. CORS preflight OPTIONS.
	req, _ := http.NewRequest(http.MethodOptions, baseURL+"/stats", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("OPTIONS /stats = %d, want 204", resp.StatusCode)
	}
	if resp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("missing CORS header on OPTIONS")
	}

	// 2. GET /stats returns coarse data with CORS and no sensitive fields.
	resp, err = http.Get(baseURL + "/stats")
	if err != nil {
		t.Fatal(err)
	}
	rawBody, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /stats = %d, want 200", resp.StatusCode)
	}
	if resp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("missing CORS header on GET")
	}
	bodyStr := string(rawBody)
	for _, forbidden := range []string{keys.RoomID, "127.0.0.1", "bytes", "rate_limited", "quota_exceeded", "message_too_large", "auth_failures"} {
		if strings.Contains(bodyStr, forbidden) {
			t.Fatalf("/stats body leaked forbidden token %q: %s", forbidden, bodyStr)
		}
	}
	var pub PublicStats
	if err := json.Unmarshal(rawBody, &pub); err != nil {
		t.Fatalf("unmarshal /stats: %v", err)
	}
	if pub.OnlineRooms != 1 || pub.Messages24h != 1 || len(pub.Active) != 1 || pub.Active[0] != 1 {
		t.Fatalf("unexpected /stats payload: %+v", pub)
	}

	// 3. Within 1s cache TTL, new message does not immediately appear.
	if pub.ToHost != 1 || pub.ToClient != 0 {
		t.Fatalf("unexpected client forward counters: %+v", pub)
	}
	if err := host.WriteMessage(websocket.TextMessage, frame); err != nil {
		t.Fatal(err)
	}
	_ = readJSON(t, client)
	resp, err = http.Get(baseURL + "/stats")
	if err != nil {
		t.Fatal(err)
	}
	rawBody, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	var cached PublicStats
	_ = json.Unmarshal(rawBody, &cached)
	if cached.Messages24h != 1 {
		t.Fatalf("expected cached Messages24h=1, got %d", cached.Messages24h)
	}

	// 4. After 1s cache TTL expires, new message appears.
	advance(1100 * time.Millisecond)
	resp, err = http.Get(baseURL + "/stats")
	if err != nil {
		t.Fatal(err)
	}
	rawBody, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	var fresh PublicStats
	_ = json.Unmarshal(rawBody, &fresh)
	if fresh.ToHost != 1 || fresh.ToClient != 1 {
		t.Fatalf("unexpected return counters: %+v", fresh)
	}
	if fresh.Messages24h != 2 {
		t.Fatalf("expected refreshed Messages24h=2, got %d", fresh.Messages24h)
	}
}

func TestPublicStatsDisabledAndRateLimited(t *testing.T) {
	// Disabled returns 404.
	cfg := DefaultConfig()
	cfg.PublicStats = false
	_, baseURL := newTestServer(t, cfg)
	resp, err := http.Get(baseURL + "/stats")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("disabled /stats = %d, want 404", resp.StatusCode)
	}

	// Rate limited returns 429 after burst.
	cfg2 := DefaultConfig()
	cfg2.StatsRateLimit = 60
	cfg2.StatsRateBurst = 2
	_, baseURL2 := newTestServer(t, cfg2)
	for i := 0; i < 2; i++ {
		r, err := http.Get(baseURL2 + "/stats")
		if err != nil {
			t.Fatal(err)
		}
		_ = r.Body.Close()
		if r.StatusCode != http.StatusOK {
			t.Fatalf("req %d = %d, want 200", i, r.StatusCode)
		}
	}
	r, err := http.Get(baseURL2 + "/stats")
	if err != nil {
		t.Fatal(err)
	}
	_ = r.Body.Close()
	if r.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("burst+1 /stats = %d, want 429", r.StatusCode)
	}
}

func TestAdminEndpoints(t *testing.T) {
	// 1. Unset token -> 404 for both /admin and /admin/stats.
	cfgOff := DefaultConfig()
	_, baseOff := newTestServer(t, cfgOff)
	for _, path := range []string{"/admin", "/admin/stats"} {
		resp, err := http.Get(baseOff + path)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("GET %s without token = %d, want 404", path, resp.StatusCode)
		}
	}

	// 2. Configured token -> /admin serves HTML, /admin/stats enforces Bearer auth.
	cfgOn := DefaultConfig()
	cfgOn.AdminToken = "super-secret-admin"
	srv, baseOn := newTestServer(t, cfgOn)
	srv.Stats().RecordForward("room-x", 512, RoleClient)

	resp, err := http.Get(baseOn + "/admin")
	if err != nil {
		t.Fatal(err)
	}
	htmlBody, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /admin = %d, want 200", resp.StatusCode)
	}
	if !strings.Contains(resp.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("GET /admin Content-Type = %q", resp.Header.Get("Content-Type"))
	}
	if !strings.Contains(string(htmlBody), "Airvoice Relay") {
		t.Fatalf("unexpected /admin HTML")
	}

	// Missing / wrong token -> 401.
	for _, header := range []string{"", "Bearer wrong-token"} {
		req, _ := http.NewRequest(http.MethodGet, baseOn+"/admin/stats", nil)
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = r.Body.Close()
		if r.StatusCode != http.StatusUnauthorized {
			t.Fatalf("GET /admin/stats (%q) = %d, want 401", header, r.StatusCode)
		}
	}

	// Valid token -> 200 with full AdminStats.
	req, _ := http.NewRequest(http.MethodGet, baseOn+"/admin/stats", nil)
	req.Header.Set("Authorization", "Bearer super-secret-admin")
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(r.Body)
	_ = r.Body.Close()
	if r.StatusCode != http.StatusOK {
		t.Fatalf("GET /admin/stats valid = %d, want 200", r.StatusCode)
	}
	var admin AdminStats
	if err := json.Unmarshal(raw, &admin); err != nil {
		t.Fatalf("unmarshal /admin/stats: %v", err)
	}
	if admin.MessagesForwarded != 1 || admin.BytesForwarded != 512 {
		t.Fatalf("unexpected admin counters: %+v", admin)
	}
	if admin.AuthFailures != 2 {
		t.Fatalf("AuthFailures = %d, want 2 (from bad admin attempts)", admin.AuthFailures)
	}
	if len(admin.PerMinute) != statsRingMinutes {
		t.Fatalf("len(PerMinute) = %d, want %d", len(admin.PerMinute), statsRingMinutes)
	}
}

func TestConfigFromEnvStatsFlags(t *testing.T) {
	t.Setenv("AIRVOICE_RELAY_PUBLIC_STATS", "false")
	t.Setenv("AIRVOICE_RELAY_ADMIN_TOKEN", "  tok-123  ")
	cfg, err := ConfigFromEnv()
	if err != nil {
		t.Fatalf("ConfigFromEnv: %v", err)
	}
	if cfg.PublicStats {
		t.Fatal("expected PublicStats=false")
	}
	if cfg.AdminToken != "tok-123" {
		t.Fatalf("AdminToken = %q, want tok-123", cfg.AdminToken)
	}
}
