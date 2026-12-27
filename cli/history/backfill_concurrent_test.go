package history

import (
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// TestBackfillConcurrentHelper is re-executed as a child process by
// TestConcurrentLegacyBackfill; it opens the database once the start file exists.
func TestBackfillConcurrentHelper(t *testing.T) {
	p := os.Getenv("AIRVOICE_BACKFILL_RACE_DB")
	if p == "" {
		t.Skip("helper process only")
	}
	start := p + ".start"
	for {
		if _, err := os.Stat(start); err == nil {
			break
		}
		time.Sleep(200 * time.Microsecond)
	}
	s, err := Open(p)
	if err != nil {
		t.Fatalf("Open() in concurrent process error = %v", err)
	}
	_ = s.Close()
}

func TestConcurrentLegacyBackfill(t *testing.T) {
	for round := 0; round < 5; round++ {
		dbPath := filepath.Join(t.TempDir(), "legacy.db")
		raw, err := sql.Open("sqlite", dbPath)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := raw.Exec(`CREATE TABLE history (id INTEGER PRIMARY KEY AUTOINCREMENT, content TEXT NOT NULL, device TEXT, created_at DATETIME DEFAULT CURRENT_TIMESTAMP);`); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 500; i++ {
			if _, err := raw.Exec(`INSERT INTO history (content, device) VALUES ('hello world', 'iPhone')`); err != nil {
				t.Fatal(err)
			}
		}
		_ = raw.Close()

		var cmds []*exec.Cmd
		for i := 0; i < 3; i++ {
			c := exec.Command(os.Args[0], "-test.run=^TestBackfillConcurrentHelper$")
			c.Env = append(os.Environ(), "AIRVOICE_BACKFILL_RACE_DB="+dbPath)
			if err := c.Start(); err != nil {
				t.Fatal(err)
			}
			cmds = append(cmds, c)
		}
		time.Sleep(300 * time.Millisecond)
		if err := os.WriteFile(dbPath+".start", nil, 0o600); err != nil {
			t.Fatal(err)
		}
		for _, c := range cmds {
			if err := c.Wait(); err != nil {
				t.Errorf("round %d: concurrent Open failed: %v", round, err)
			}
		}

		s, err := Open(dbPath)
		if err != nil {
			t.Fatal(err)
		}
		stats, err := s.Stats(time.Now())
		_ = s.Close()
		if err != nil {
			t.Fatal(err)
		}
		if stats.TotalCount != 500 {
			t.Errorf("round %d: TotalCount after concurrent backfill = %d, want 500", round, stats.TotalCount)
		}
	}
}
