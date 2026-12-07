//go:build darwin || windows || linux

package main

import (
	"os"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
)

func isLinuxWaylandEnv(goos string, getenv func(string) string) bool {
	if goos != "linux" {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(getenv("XDG_SESSION_TYPE")), "wayland") {
		return true
	}
	return strings.TrimSpace(getenv("WAYLAND_DISPLAY")) != ""
}

func voiceHotkeySupported() bool {
	return !isLinuxWaylandEnv(runtime.GOOS, os.Getenv)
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
