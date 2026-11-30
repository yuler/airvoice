package instance

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAcquireConflictAndRelease(t *testing.T) {
	lockPath := filepath.Join(t.TempDir(), "instance.lock")

	first, err := Acquire(lockPath, KindCLI)
	if err != nil {
		t.Fatalf("first Acquire failed: %v", err)
	}
	defer first.Release()
	if first.Info().Kind != KindCLI || first.Info().PID != os.Getpid() {
		t.Fatalf("unexpected first lock info: %+v", first.Info())
	}

	second, err := Acquire(lockPath, KindDesktop)
	if err == nil {
		_ = second.Release()
		t.Fatal("expected second Acquire to fail while lock is held")
	}
	var already *AlreadyRunningError
	if !errors.As(err, &already) {
		t.Fatalf("expected *AlreadyRunningError, got %T: %v", err, err)
	}
	if already.Info.Kind != KindCLI || already.Info.PID != os.Getpid() {
		t.Fatalf("unexpected conflict info: %+v", already.Info)
	}
	if !strings.Contains(already.Error(), "Airvoice CLI") {
		t.Fatalf("error message %q missing instance label", already.Error())
	}

	if err := first.Release(); err != nil {
		t.Fatalf("Release failed: %v", err)
	}
	// Releasing twice should be a no-op.
	if err := first.Release(); err != nil {
		t.Fatalf("second Release failed: %v", err)
	}

	third, err := Acquire(lockPath, KindDesktop)
	if err != nil {
		t.Fatalf("Acquire after Release failed: %v", err)
	}
	defer third.Release()
	if third.Info().Kind != KindDesktop {
		t.Fatalf("third lock kind = %q, want %q", third.Info().Kind, KindDesktop)
	}
}
