//go:build !darwin && !windows

package main

func voiceHotkeySupported() bool {
	return false
}

func defaultHotkeyBackend() hotkeyBackend {
	return nil
}
