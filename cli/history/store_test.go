package history

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

func TestStoreLifecycle(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "nested", "history.db")

	store, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer store.Close()

	if err := store.Add("hello world", "iPhone"); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	if err := store.Add("second message", "Pixel"); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	entries, err := store.List(10)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("List() len = %d, want 2", len(entries))
	}
	if entries[0].Content != "second message" || entries[0].Device != "Pixel" {
		t.Errorf("newest entry = %+v, want second message / Pixel", entries[0])
	}

	found, err := store.Search("hello", 10)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(found) != 1 || found[0].Content != "hello world" {
		t.Errorf("Search() = %+v, want 1 match", found)
	}

	if got := store.ClearableBytes(); got <= 0 {
		t.Errorf("ClearableBytes() before Clear = %d, want > 0", got)
	}

	if err := store.Clear(); err != nil {
		t.Fatalf("Clear() error = %v", err)
	}
	entries, err = store.List(10)
	if err != nil {
		t.Fatalf("List() after Clear error = %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("List() after Clear len = %d, want 0", len(entries))
	}
	if got := store.ClearableBytes(); got != 0 {
		t.Errorf("ClearableBytes() after Clear = %d, want 0", got)
	}

	// Clearing history must preserve usage_stats.
	stats, err := store.Stats(time.Now())
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}
	if stats.TotalCount != 2 {
		t.Errorf("Stats().TotalCount after Clear = %d, want 2", stats.TotalCount)
	}
	if stats.TotalChars != CountChars("hello world")+CountChars("second message") {
		t.Errorf("Stats().TotalChars = %d, want %d", stats.TotalChars, CountChars("hello world")+CountChars("second message"))
	}

	// ResetStats clears aggregated stats.
	if err := store.ResetStats(); err != nil {
		t.Fatalf("ResetStats() error = %v", err)
	}
	stats, err = store.Stats(time.Now())
	if err != nil {
		t.Fatalf("Stats() after ResetStats error = %v", err)
	}
	if stats.TotalCount != 0 || stats.TotalChars != 0 || stats.PeakHour != -1 {
		t.Errorf("Stats() after ResetStats = %+v, want empty", stats)
	}
}

func TestStatsAggregationAndStreak(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "history.db")
	store, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer store.Close()

	now := time.Date(2026, 6, 15, 14, 30, 0, 0, time.Local)
	// Today: 2 messages at 14:xx
	_ = store.AddAt("你好世界", "iPhone", now)
	_ = store.AddAt("  hello  ", "iPhone", now.Add(5*time.Minute))
	// Yesterday: 1 message at 9:xx
	_ = store.AddAt("yesterday", "Pixel", now.AddDate(0, 0, -1).Add(-5*time.Hour))
	// 3 days ago (gap on -2): 1 message
	_ = store.AddAt("older", "iPhone", now.AddDate(0, 0, -3))

	stats, err := store.Stats(now)
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}
	if stats.TotalCount != 4 {
		t.Errorf("TotalCount = %d, want 4", stats.TotalCount)
	}
	// 4 + 5 + 9 + 5 = 23
	if stats.TotalChars != 23 {
		t.Errorf("TotalChars = %d, want 23", stats.TotalChars)
	}
	if stats.ActiveDays != 3 {
		t.Errorf("ActiveDays = %d, want 3", stats.ActiveDays)
	}
	if stats.CurrentStreak != 2 {
		t.Errorf("CurrentStreak = %d, want 2", stats.CurrentStreak)
	}
	if stats.PeakHour != 14 {
		t.Errorf("PeakHour = %d, want 14", stats.PeakHour)
	}
	if len(stats.Daily7) != 7 || stats.Daily7[6].Count != 2 {
		t.Errorf("Daily7 today = %+v, want count 2", stats.Daily7[6])
	}
	if len(stats.Devices) != 2 || stats.Devices[0].Device != "iPhone" || stats.Devices[0].Count != 3 {
		t.Errorf("Devices = %+v, want iPhone(3) first", stats.Devices)
	}
}

func TestLegacyHistoryBackfill(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "legacy.db")

	// Simulate an older database with only the history table.
	rawDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	_, err = rawDB.Exec(`
		CREATE TABLE history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			content TEXT NOT NULL,
			device TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		INSERT INTO history (content, device, created_at) VALUES ('legacy one', 'iPhone', '2026-06-14 10:00:00');
		INSERT INTO history (content, device, created_at) VALUES ('中文测试', '', '2026-06-15 11:00:00');
	`)
	if err != nil {
		t.Fatalf("seed legacy db error = %v", err)
	}
	_ = rawDB.Close()

	store, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer store.Close()

	stats, err := store.Stats(time.Date(2026, 6, 15, 12, 0, 0, 0, time.Local))
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}
	if stats.TotalCount != 2 {
		t.Errorf("backfilled TotalCount = %d, want 2", stats.TotalCount)
	}
	if stats.TotalChars != 14 {
		t.Errorf("backfilled TotalChars = %d, want 14", stats.TotalChars)
	}
	_ = store.Close()

	// Reopening must not double-count.
	store2, err := Open(dbPath)
	if err != nil {
		t.Fatalf("re-Open() error = %v", err)
	}
	defer store2.Close()
	stats2, err := store2.Stats(time.Date(2026, 6, 15, 12, 0, 0, 0, time.Local))
	if err != nil {
		t.Fatalf("Stats() second open error = %v", err)
	}
	if stats2.TotalCount != 2 {
		t.Errorf("re-opened TotalCount = %d, want 2", stats2.TotalCount)
	}
}

func TestFormatBytes(t *testing.T) {
	cases := []struct {
		in   int64
		want string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1536, "1.5 KB"},
		{2 * 1024 * 1024, "2.0 MB"},
	}
	for _, tc := range cases {
		if got := FormatBytes(tc.in); got != tc.want {
			t.Errorf("FormatBytes(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
