package history

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yuler/airvoice/cli/config"
	_ "modernc.org/sqlite"
)

const backfillMetaKey = "stats_backfilled_v1"

// Entry represents a single received voice/text item stored in history.db.
type Entry struct {
	ID        int64     `json:"id"`
	Content   string    `json:"content"`
	Device    string    `json:"device"`
	CreatedAt time.Time `json:"createdAt"`
}

// Store persists received text history and aggregated usage stats in SQLite
// (~/.airvoice/history.db).
type Store struct {
	db     *sql.DB
	dbPath string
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

	// Apply busy_timeout through the DSN so every pooled connection waits for
	// locks held by other Airvoice processes instead of failing immediately.
	db, err := sql.Open("sqlite", sqliteDSN(dbPath))
	if err != nil {
		return nil, err
	}

	if _, err := db.Exec("PRAGMA busy_timeout = 5000;"); err != nil {
		_ = db.Close()
		return nil, err
	}

	schema := `
		CREATE TABLE IF NOT EXISTS history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			content TEXT NOT NULL,
			device TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS usage_stats (
			date TEXT NOT NULL,
			hour INTEGER NOT NULL,
			device TEXT NOT NULL,
			count INTEGER NOT NULL DEFAULT 0,
			chars INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (date, hour, device)
		);
		CREATE TABLE IF NOT EXISTS meta (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);
	`
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, err
	}

	s := &Store{db: db, dbPath: dbPath}
	if err := s.ensureStatsBackfilled(); err != nil {
		_ = db.Close()
		return nil, err
	}

	return s, nil
}

// sqliteDSN returns a file: URI for dbPath with busy_timeout set for all connections.
func sqliteDSN(dbPath string) string {
	abs, err := filepath.Abs(dbPath)
	if err != nil {
		abs = dbPath
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}
	q := url.Values{}
	q.Set("_pragma", "busy_timeout(5000)")
	u.RawQuery = q.Encode()
	return u.String()
}

func (s *Store) ensureStatsBackfilled() error {
	if done, err := s.statsBackfillDone(s.db.QueryRow); err != nil || done {
		return err
	}

	// Take the write lock up front (BEGIN IMMEDIATE) so concurrent openers wait
	// instead of failing with SQLITE_BUSY when upgrading a read lock, then
	// re-check the flag so only the first process performs the backfill.
	ctx := context.Background()
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_, _ = conn.ExecContext(ctx, "ROLLBACK")
		}
	}()

	if done, err := s.statsBackfillDone(func(query string, args ...any) *sql.Row {
		return conn.QueryRowContext(ctx, query, args...)
	}); err != nil || done {
		return err
	}

	rows, err := conn.QueryContext(ctx, "SELECT content, COALESCE(device, ''), created_at FROM history")
	if err != nil {
		return err
	}
	type aggKey struct {
		date   string
		hour   int
		device string
	}
	type aggVal struct {
		count int64
		chars int64
	}
	agg := make(map[aggKey]*aggVal)
	for rows.Next() {
		var (
			content   string
			device    string
			createdAt time.Time
		)
		if err := rows.Scan(&content, &device, &createdAt); err != nil {
			rows.Close()
			return err
		}
		local := createdAt.Local()
		k := aggKey{
			date:   local.Format("2006-01-02"),
			hour:   local.Hour(),
			device: normalizeDevice(device),
		}
		v, ok := agg[k]
		if !ok {
			v = &aggVal{}
			agg[k] = v
		}
		v.count++
		v.chars += CountChars(content)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	for k, v := range agg {
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO usage_stats (date, hour, device, count, chars)
			 VALUES (?, ?, ?, ?, ?)
			 ON CONFLICT(date, hour, device) DO UPDATE SET
			   count = count + excluded.count,
			   chars = chars + excluded.chars`,
			k.date, k.hour, k.device, v.count, v.chars,
		); err != nil {
			return err
		}
	}

	if _, err := conn.ExecContext(ctx,
		"INSERT OR REPLACE INTO meta (key, value) VALUES (?, '1')",
		backfillMetaKey,
	); err != nil {
		return err
	}

	if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
		return err
	}
	committed = true
	return nil
}

func (s *Store) statsBackfillDone(queryRow func(query string, args ...any) *sql.Row) (bool, error) {
	var done string
	err := queryRow("SELECT value FROM meta WHERE key = ?", backfillMetaKey).Scan(&done)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return done == "1", nil
}

// Add inserts a received text entry into history and increments usage_stats.
func (s *Store) Add(content, device string) error {
	return s.AddAt(content, device, time.Now())
}

// AddAt inserts a received text entry with an explicit timestamp and updates usage_stats.
func (s *Store) AddAt(content, device string, at time.Time) error {
	if s == nil || s.db == nil {
		return nil
	}
	local := at.Local()
	date := local.Format("2006-01-02")
	hour := local.Hour()
	dev := normalizeDevice(device)
	chars := CountChars(content)

	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback()
		}
	}()

	if _, err := tx.Exec(
		"INSERT INTO history (content, device, created_at) VALUES (?, ?, ?)",
		content, device, at.UTC().Format("2006-01-02 15:04:05"),
	); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`INSERT INTO usage_stats (date, hour, device, count, chars)
		 VALUES (?, ?, ?, 1, ?)
		 ON CONFLICT(date, hour, device) DO UPDATE SET
		   count = count + 1,
		   chars = chars + excluded.chars`,
		date, hour, dev, chars,
	); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	tx = nil
	return nil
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

// Clear removes all history entries and compacts the database file, while
// preserving aggregated usage statistics.
func (s *Store) Clear() error {
	if s == nil || s.db == nil {
		return nil
	}
	if _, err := s.db.Exec("DELETE FROM history"); err != nil {
		return err
	}
	_, err := s.db.Exec("VACUUM")
	return err
}

// Delete removes one history entry by id. It reports whether a row existed.
// Usage statistics are kept, matching Clear.
func (s *Store) Delete(id int64) (bool, error) {
	if s == nil || s.db == nil {
		return false, nil
	}
	res, err := s.db.Exec("DELETE FROM history WHERE id = ?", id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// Count returns the number of stored history entries.
func (s *Store) Count() (int, error) {
	if s == nil || s.db == nil {
		return 0, nil
	}
	var n int
	err := s.db.QueryRow("SELECT COUNT(*) FROM history").Scan(&n)
	return n, err
}

// ResetStats clears all aggregated usage statistics.
func (s *Store) ResetStats() error {
	if s == nil || s.db == nil {
		return nil
	}
	if _, err := s.db.Exec("DELETE FROM usage_stats"); err != nil {
		return err
	}
	_, err := s.db.Exec("VACUUM")
	return err
}

// Search returns up to limit history entries whose content contains query
// literally (LIKE wildcards in query are escaped).
func (s *Store) Search(query string, limit int) ([]Entry, error) {
	if s == nil || s.db == nil {
		return []Entry{}, nil
	}
	if limit <= 0 {
		limit = 20
	}
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(query)
	rows, err := s.db.Query(
		`SELECT id, content, device, created_at FROM history WHERE content LIKE ? ESCAPE '\' ORDER BY id DESC LIMIT ?`,
		"%"+escaped+"%", limit,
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
