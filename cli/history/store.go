package history

import (
	"database/sql"
	"os"
	"path/filepath"
	"time"

	"github.com/yuler/airvoice/cli/config"
	_ "modernc.org/sqlite"
)

// Entry represents a single received voice/text item stored in history.db.
type Entry struct {
	ID        int64     `json:"id"`
	Content   string    `json:"content"`
	Device    string    `json:"device"`
	CreatedAt time.Time `json:"createdAt"`
}

// Store persists received text history in SQLite (~/.airvoice/history.db).
type Store struct {
	db *sql.DB
}

// DefaultPath returns $HOME/.airvoice/history.db.
func DefaultPath() string {
	return filepath.Join(config.DataDir(), "history.db")
}

// Open opens (or creates) the SQLite history database at dbPath.
func Open(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	if _, err := db.Exec("PRAGMA busy_timeout = 5000;"); err != nil {
		_ = db.Close()
		return nil, err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			content TEXT NOT NULL,
			device TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		_ = db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}

// Add inserts a received text entry into history.
func (s *Store) Add(content, device string) error {
	if s == nil || s.db == nil {
		return nil
	}
	_, err := s.db.Exec(
		"INSERT INTO history (content, device) VALUES (?, ?)",
		content, device,
	)
	return err
}

// List returns up to limit most recent history entries, newest first.
func (s *Store) List(limit int) ([]Entry, error) {
	if s == nil || s.db == nil {
		return []Entry{}, nil
	}
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.Query(
		"SELECT id, content, device, created_at FROM history ORDER BY id DESC LIMIT ?",
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := []Entry{}
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.Content, &e.Device, &e.CreatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// Clear removes all history entries.
func (s *Store) Clear() error {
	if s == nil || s.db == nil {
		return nil
	}
	_, err := s.db.Exec("DELETE FROM history")
	return err
}

// Search returns up to limit history entries whose content matches query.
func (s *Store) Search(query string, limit int) ([]Entry, error) {
	if s == nil || s.db == nil {
		return []Entry{}, nil
	}
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.Query(
		"SELECT id, content, device, created_at FROM history WHERE content LIKE ? ORDER BY id DESC LIMIT ?",
		"%"+query+"%", limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := []Entry{}
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.Content, &e.Device, &e.CreatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// Close closes the underlying SQLite connection.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}
