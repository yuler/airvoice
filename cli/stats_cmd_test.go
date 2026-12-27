package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yuler/airvoice/cli/history"
)

func TestStatsAndHistoryCommands(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "history.db")
	cachePath := filepath.Join(dir, "update-check.json")

	store, err := history.Open(dbPath)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if err := store.Add("你好 Airvoice", "iPhone"); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	_ = store.Close()

	if err := os.WriteFile(cachePath, []byte(`{"latest_version":"1.0.0"}`), 0o600); err != nil {
		t.Fatalf("WriteFile(cache) error = %v", err)
	}

	// JSON stats output
	var out, errOut bytes.Buffer
	if code := runStatsWithIO([]string{"--json"}, dbPath, &out, &errOut); code != 0 {
		t.Fatalf("runStats --json exit=%d err=%s", code, errOut.String())
	}
	var summary history.StatsSummary
	if err := json.Unmarshal(out.Bytes(), &summary); err != nil {
		t.Fatalf("Unmarshal stats JSON error = %v", err)
	}
	if summary.TotalCount != 1 || summary.TotalChars != history.CountChars("你好 Airvoice") {
		t.Errorf("unexpected summary = %+v", summary)
	}

	// history clear removes history & cache but preserves stats
	out.Reset()
	errOut.Reset()
	if code := runHistoryWithIO([]string{"clear"}, dbPath, cachePath, &out, &errOut); code != 0 {
		t.Fatalf("runHistory clear exit=%d err=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Usage stats preserved") {
		t.Errorf("unexpected clear output = %q", out.String())
	}
	if _, err := os.Stat(cachePath); !os.IsNotExist(err) {
		t.Errorf("cache file should have been removed")
	}

	// stats still preserved after history clear
	out.Reset()
	if code := runStatsWithIO([]string{"--json"}, dbPath, &out, &errOut); code != 0 {
		t.Fatalf("runStats after clear exit=%d", code)
	}
	if err := json.Unmarshal(out.Bytes(), &summary); err != nil {
		t.Fatalf("Unmarshal after clear error = %v", err)
	}
	if summary.TotalCount != 1 {
		t.Errorf("TotalCount after history clear = %d, want 1", summary.TotalCount)
	}

	// stats --reset clears stats
	out.Reset()
	if code := runStatsWithIO([]string{"--reset"}, dbPath, &out, &errOut); code != 0 {
		t.Fatalf("runStats --reset exit=%d", code)
	}
	out.Reset()
	if code := runStatsWithIO([]string{"--json"}, dbPath, &out, &errOut); code != 0 {
		t.Fatalf("runStats after reset exit=%d", code)
	}
	if err := json.Unmarshal(out.Bytes(), &summary); err != nil {
		t.Fatalf("Unmarshal after reset error = %v", err)
	}
	if summary.TotalCount != 0 {
		t.Errorf("TotalCount after reset = %d, want 0", summary.TotalCount)
	}
}
