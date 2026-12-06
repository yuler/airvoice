//go:build darwin || windows

package main

import "github.com/egoist/mygo"

func voiceHotkeySupported() bool {
	return true
}

type mygoHotkeyBackend struct{}

func defaultHotkeyBackend() hotkeyBackend {
	return mygoHotkeyBackend{}
}

func (mygoHotkeyBackend) Register(accelerator string, fn func()) error {
	return mygo.GlobalShortcut.Register(accelerator, fn)
}

func (mygoHotkeyBackend) Unregister(accelerator string) {
	mygo.GlobalShortcut.Unregister(accelerator)
}
