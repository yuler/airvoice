package history

import (
	"path/filepath"
	"testing"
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
}
