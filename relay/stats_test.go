package relay

import (
	"testing"
	"time"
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
