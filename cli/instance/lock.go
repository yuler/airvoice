package instance

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	KindCLI     = "cli"
	KindDaemon  = "daemon"
	KindDesktop = "desktop"
)

var errLocked = errors.New("lock held by another process")

// Info describes the running Airvoice instance that holds the lock.
type Info struct {
	Kind      string `json:"kind"`
	PID       int    `json:"pid"`
	Port      int    `json:"port,omitempty"`
	StartedAt string `json:"startedAt,omitempty"`
}

// AlreadyRunningError indicates another Airvoice process already holds the instance lock.
type AlreadyRunningError struct {
	Info Info
}

func (e *AlreadyRunningError) Error() string {
	label := instanceLabel(e.Info.Kind)
	if e.Info.PID > 0 {
		return fmt.Sprintf("%s (PID %d) is already running. Stop it before starting another Airvoice instance.", label, e.Info.PID)
	}
	return fmt.Sprintf("%s is already running. Stop it before starting another Airvoice instance.", label)
}

func instanceLabel(kind string) string {
	switch kind {
	case KindCLI:
		return "Airvoice CLI"
	case KindDaemon:
		return "Airvoice Daemon"
	case KindDesktop:
		return "Airvoice Desktop"
	default:
		return "Another Airvoice instance"
	}
}

// Lock holds an OS-level exclusive advisory lock for a single Airvoice instance.
type Lock struct {
	mu   sync.Mutex
	file *os.File
	info Info
}

// Acquire obtains an exclusive non-blocking lock on path for the given instance kind.
// If another Airvoice process holds the lock, it returns *AlreadyRunningError.
func Acquire(path, kind string) (*Lock, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create lock dir: %w", err)
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open lock file: %w", err)
	}

	if err := tryLockFile(f); err != nil {
		if errors.Is(err, errLocked) {
			info := readLockInfo(f)
			_ = f.Close()
			return nil, &AlreadyRunningError{Info: info}
		}
		_ = f.Close()
		return nil, fmt.Errorf("acquire instance lock: %w", err)
	}

	info := Info{
		Kind:      kind,
		PID:       os.Getpid(),
		StartedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := writeLockInfo(f, info); err != nil {
		_ = unlockFile(f)
		_ = f.Close()
		return nil, fmt.Errorf("write lock info: %w", err)
	}

	return &Lock{
		file: f,
		info: info,
	}, nil
}

// Info returns the metadata written for this lock holder.
func (l *Lock) Info() Info {
	if l == nil {
		return Info{}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.info
}

// SetPort updates the active HTTP port stored in the lock file so local IPC
// commands (such as `airvoice trigger`) can discover fallback or custom ports.
func (l *Lock) SetPort(port int) error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	l.info.Port = port
	return writeLockInfo(l.file, l.info)
}

// ReadInfo reads the instance metadata stored at path without acquiring the lock.
func ReadInfo(path string) Info {
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		return Info{}
	}
	var info Info
	if err := json.Unmarshal(data, &info); err != nil {
		return Info{}
	}
	return info
}

// Release unlocks and closes the underlying lock file. Safe to call multiple times.
func (l *Lock) Release() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	f := l.file
	l.file = nil
	unlockErr := unlockFile(f)
	closeErr := f.Close()
	if unlockErr != nil {
		return unlockErr
	}
	return closeErr
}

func readLockInfo(f *os.File) Info {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return Info{}
	}
	data, err := io.ReadAll(io.LimitReader(f, 4096))
	if err != nil || len(data) == 0 {
		return Info{}
	}
	var info Info
	if err := json.Unmarshal(data, &info); err != nil {
		return Info{}
	}
	return info
}

func writeLockInfo(f *os.File, info Info) error {
	data, err := json.Marshal(info)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := f.Truncate(0); err != nil {
		return err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		return err
	}
	return f.Sync()
}
