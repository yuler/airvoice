//go:build darwin || windows || linux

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
	return mygo.GlobalShortcut.RegisterWith(accelerator, mygo.GlobalShortcutOptions{
		Description: "Airvoice: Toggle Mobile Voice",
	}, fn)
}

func (mygoHotkeyBackend) Unregister(accelerator string) {
	mygo.GlobalShortcut.Unregister(accelerator)
}
