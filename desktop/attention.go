package main

import (
	"time"

	"github.com/egoist/mygo"
)

const (
	attentionPulseCycles = 3
	attentionFrameDelay  = 114 * time.Millisecond
)

// NoteIncoming pulses the menu-bar icon on every message. The Dock plays the
// same frames only when the window is not in front.
func (t *TrayManager) NoteIncoming() {
	skipDock := t.windowInFront()
	t.mu.Lock()
	t.pulseGen++
	gen := t.pulseGen
	if !skipDock {
		t.pulsing = true
	}
	t.mu.Unlock()
	go t.playAttention(gen, skipDock)
}

// ClearAttention stops the pop and restores the idle dock icon.
func (t *TrayManager) ClearAttention() {
	t.mu.Lock()
	t.pulseGen++
	t.pulsing = false
	tr := t.tray
	t.mu.Unlock()
	mygo.App.Dock.SetBadge("")
	if _, idle := currentDockIcons(); len(idle) > 0 {
		_ = mygo.App.Dock.SetIcon(idle)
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
	frames, _ := currentDockIcons()
	if !skipDock && len(frames) < n {
		n = len(frames)
	}
	if n == 0 {
		return
	}
	for cycle := 0; cycle < attentionPulseCycles; cycle++ {
		for i := 0; i < n; i++ {
			if !t.pulseLive(gen) {
				return
			}
			if !skipDock {
				frames, _ = currentDockIcons()
				if i < len(frames) {
					_ = mygo.App.Dock.SetIcon(frames[i])
				}
			}
			t.mu.Lock()
			tr := t.tray
			t.mu.Unlock()
			if tr != nil {
				_ = tr.SetIcon(trayFrames[i], true)
			}
			if cycle != attentionPulseCycles-1 || i != n-1 {
				time.Sleep(attentionFrameDelay)
			}
		}
	}
	if skipDock || !t.pulseLive(gen) {
		return
	}
	t.mu.Lock()
	if t.pulseGen == gen {
		t.pulsing = false
	}
	t.mu.Unlock()
	if _, idle := currentDockIcons(); t.pulseLive(gen) && len(idle) > 0 {
		_ = mygo.App.Dock.SetIcon(idle)
	}
}

func (t *TrayManager) pulseLive(gen int) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.pulseGen == gen
}

func (t *TrayManager) isVoiceListening() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.voiceListening
}

// SetVoiceListening switches the tray and dock icons into or out of the active
// remote voice listening state without stealing focus.
func (t *TrayManager) SetVoiceListening(listening bool) {
	t.mu.Lock()
	changed := t.voiceListening != listening
	t.voiceListening = listening
	t.pulseGen++
	gen := t.pulseGen
	t.pulsing = listening
	tr := t.tray
	item := t.statusItem
	t.mu.Unlock()

	if !changed && !listening {
		return
	}
	if item != nil {
		item.SetLabel(t.statusLabel())
	}
	if listening {
		if t.app != nil {
			installDockIcons(dockListeningNRGBA(t.appearanceDark()))
		}
		go t.playListeningPulse(gen)
		return
	}
	if tr != nil && len(trayIcon) > 0 {
		_ = tr.SetIcon(trayIcon, true)
	}
	t.pushDockIcon()
}

func (t *TrayManager) playListeningPulse(gen int) {
	n := len(trayFrames)
	if n == 0 {
		return
	}
	for {
		for i := 0; i < n; i++ {
			if !t.pulseLive(gen) || !t.isVoiceListening() {
				return
			}
			frames, _ := currentDockIcons()
			if i < len(frames) {
				_ = mygo.App.Dock.SetIcon(frames[i])
			}
			t.mu.Lock()
			tr := t.tray
			t.mu.Unlock()
			if tr != nil {
				_ = tr.SetIcon(trayFrames[i], true)
			}
			time.Sleep(attentionFrameDelay)
		}
	}
}
