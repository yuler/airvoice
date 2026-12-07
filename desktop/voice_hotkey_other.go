//go:build !darwin && !windows && !linux

package main

func voiceHotkeySupported() bool {
	return false
}

func defaultHotkeyBackend() hotkeyBackend {
	return nil
}
