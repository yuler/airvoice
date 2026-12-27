package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDesktopStorageAndUsageStats(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "history.db")
	store, err := NewHistoryStore(dbPath)
	if err != nil {
		t.Fatalf("NewHistoryStore() error = %v", err)
	}
	defer store.Close()

	app := &App{history: store}
	if err := store.Add("hello desktop", "iPhone"); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	if got := app.GetClearableStorageBytes(); got <= 0 {
		t.Errorf("GetClearableStorageBytes() before clear = %d, want > 0", got)
	}

	if err := app.ClearStorage(); err != nil {
		t.Fatalf("ClearStorage() error = %v", err)
	}

	// Only history.db is counted inside temp dir (upgrade cache may not exist).
	if got := store.ClearableBytes(); got != 0 {
		t.Errorf("store.ClearableBytes() after ClearStorage = %d, want 0", got)
	}

	stats, err := app.GetUsageStats()
	if err != nil {
		t.Fatalf("GetUsageStats() error = %v", err)
	}
	if stats.TotalCount != 1 {
		t.Errorf("TotalCount after ClearStorage = %d, want 1", stats.TotalCount)
	}

	if err := app.ResetUsageStats(); err != nil {
		t.Fatalf("ResetUsageStats() error = %v", err)
	}
	stats, err = app.GetUsageStats()
	if err != nil {
		t.Fatalf("GetUsageStats() after reset error = %v", err)
	}
	if stats.TotalCount != 0 {
		t.Errorf("TotalCount after ResetUsageStats = %d, want 0", stats.TotalCount)
	}
	_ = os.Remove(dbPath)
}
