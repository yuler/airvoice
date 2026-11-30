//go:build windows

package instance

import (
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

// lockByteOffset places the mandatory Windows byte-range lock well beyond the
// JSON metadata payload so competing processes can still read the holder's
// kind and PID from offset 0 when Acquire reports AlreadyRunningError.
const lockByteOffset = 0x7fffffff

func tryLockFile(f *os.File) error {
	ol := windows.Overlapped{Offset: lockByteOffset}
	err := windows.LockFileEx(
		windows.Handle(f.Fd()),
		windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
		0,
		1,
		0,
		&ol,
	)
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return errLocked
	}
	return err
}

func unlockFile(f *os.File) error {
	ol := windows.Overlapped{Offset: lockByteOffset}
	return windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, &ol)
}
