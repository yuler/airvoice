package main

import (
	"time"

	"github.com/egoist/mygo"
)

// NoteIncoming pulses the menu-bar icon on every message. The Dock plays the
// same frames only when the window is not in front.
func (t *TrayManager) NoteIncoming() {
	skipDock := t.windowInFront()
	t.mu.Lock()
	t.pulseGen++
	gen := t.pulseGen
	t.mu.Unlock()
	go t.playAttention(gen, skipDock)
}

// ClearAttention stops the pop and restores the idle dock icon.
func (t *TrayManager) ClearAttention() {
	t.mu.Lock()
	t.pulseGen++
	tr := t.tray
	t.mu.Unlock()
	mygo.App.Dock.SetBadge("")
	if len(dockIdle) > 0 {
		_ = mygo.App.Dock.SetIcon(dockIdle)
	}
	if tr != nil && len(trayIcon) > 0 {
		_ = tr.SetIcon(trayIcon, true)
	}
}

func (t *TrayManager) windowInFront() bool {
	t.mu.Lock()
	win := t.win
	t.mu.Unlock()
	if win == nil {
		return false
	}
	return win.IsVisible() && win.IsFocused() && mygo.App.IsActive()
}

func (t *TrayManager) playAttention(gen int, skipDock bool) {
	n := len(trayFrames)
	if !skipDock && len(dockFrames) < n {
		n = len(dockFrames)
	}
	if n == 0 {
		return
	}
	for i := 0; i < n; i++ {
		if !t.pulseLive(gen) {
			return
		}
		if !skipDock {
			_ = mygo.App.Dock.SetIcon(dockFrames[i])
		}
		t.mu.Lock()
		tr := t.tray
		t.mu.Unlock()
		if tr != nil {
			_ = tr.SetIcon(trayFrames[i], true)
		}
		if i != n-1 {
			time.Sleep(114 * time.Millisecond)
		}
	}
}

func (t *TrayManager) pulseLive(gen int) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.pulseGen == gen
}
