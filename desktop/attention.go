package main

import (
	"time"

	"github.com/egoist/mygo"
)

// NoteIncoming plays a short waveform on the Dock icon when a message
// arrives and the window is not in front. A focused window stays still.
func (t *TrayManager) NoteIncoming() {
	if t.windowInFront() {
		return
	}
	t.mu.Lock()
	t.pulseGen++
	gen := t.pulseGen
	t.mu.Unlock()
	go t.playDock(gen)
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

func (t *TrayManager) playDock(gen int) {
	if len(dockFrames) == 0 {
		return
	}
	for i, frame := range dockFrames {
		if !t.pulseLive(gen) {
			return
		}
		_ = mygo.App.Dock.SetIcon(frame)
		if i != len(dockFrames)-1 {
			time.Sleep(114 * time.Millisecond)
		}
	}
}

func (t *TrayManager) pulseLive(gen int) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.pulseGen == gen
}
