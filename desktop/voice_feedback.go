package main

import (
	"context"
	"sort"
	"strings"

	"github.com/egoist/mygo"
	"github.com/yuler/airvoice/cli/protocol"
	"github.com/yuler/airvoice/cli/relayclient"
	"github.com/yuler/airvoice/cli/server"
)

type voiceChimeKind int

const (
	voiceChimeStart voiceChimeKind = iota + 1
	voiceChimeStop
	voiceChimeError
)

// voiceFeedbackSink lets unit tests observe eyes-free feedback without playing
// audio or invoking native OS notification APIs.
type voiceFeedbackSink interface {
	PlayChime(kind voiceChimeKind)
	SetListening(listening bool)
	NotifyError(message string)
}

type desktopVoiceFeedback struct {
	tray *TrayManager
}

func (f *desktopVoiceFeedback) PlayChime(kind voiceChimeKind) {
	go playPlatformVoiceChime(kind)
}

func (f *desktopVoiceFeedback) SetListening(listening bool) {
	if f.tray != nil {
		f.tray.SetVoiceListening(listening)
	}
}

func (f *desktopVoiceFeedback) NotifyError(message string) {
	msg := strings.TrimSpace(message)
	if msg == "" {
		msg = "Remote voice trigger failed"
	}
	go func() {
		mygo.NewNotification(mygo.NotificationOptions{
			ID:     "airvoice-voice-trigger-error",
			Title:  "Airvoice",
			Body:   msg,
			Silent: true,
		}).Show()
	}()
}

// EnableDesktopVoiceFeedback enables non-focus-stealing chimes, tray pulse,
// and OS notifications for remote voice trigger events.
func (a *App) EnableDesktopVoiceFeedback(tray *TrayManager) {
	a.mu.Lock()
	a.voiceFeedback = &desktopVoiceFeedback{tray: tray}
	a.mu.Unlock()
}

// ConnectedVoiceDevices returns a deduplicated, sorted list of currently
// connected mobile device names that advertise "voice_trigger".
func (a *App) ConnectedVoiceDevices() []string {
	a.mu.RLock()
	srv := a.server
	rc := a.relayClient
	a.mu.RUnlock()

	seen := make(map[string]struct{})
	out := make([]string, 0, 4)
	add := func(name string) {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			return
		}
		key := strings.ToLower(trimmed)
		if _, dup := seen[key]; dup {
			return
		}
		seen[key] = struct{}{}
		out = append(out, trimmed)
	}
	if srv != nil {
		for _, dev := range srv.VoiceCapableDevices() {
			add(dev)
		}
	}
	if rc != nil {
		if online, device, capable, _ := rc.PeerVoiceInfo(); online && capable {
			add(device)
		}
	}
	sort.Strings(out)
	return out
}

// SetPreferredVoiceDevice persists the user's preferred remote-voice target
// device and refreshes the UI.
func (a *App) SetPreferredVoiceDevice(device string) error {
	s := a.GetSettings()
	next := strings.TrimSpace(device)
	if strings.EqualFold(strings.TrimSpace(s.VoiceDevice), next) && s.VoiceDevice == next {
		return nil
	}
	s.VoiceDevice = next
	if err := a.SaveSettings(s); err != nil {
		return err
	}
	a.notifyUI()
	return nil
}

// TriggerVoice routes a voice trigger across both LAN and Relay transports and
// emits eyes-free feedback (chime, tray state, and OS notification on error).
func (a *App) TriggerVoice(ctx context.Context, action, deviceFilter string) server.VoiceTriggerResult {
	a.mu.RLock()
	srv := a.server
	rc := a.relayClient
	fb := a.voiceFeedback
	preferred := a.settings.VoiceDevice
	a.mu.RUnlock()

	res := relayclient.RouteVoiceTriggerWithPreference(ctx, srv, rc, action, deviceFilter, preferred)

	if res.OK {
		if res.State == protocol.VoiceStateListening {
			a.setVoiceListening(true)
			if fb != nil {
				fb.PlayChime(voiceChimeStart)
			}
		} else {
			a.setVoiceListening(false)
			if fb != nil {
				fb.PlayChime(voiceChimeStop)
			}
		}
		return res
	}

	a.setVoiceListening(false)
	if fb != nil {
		fb.PlayChime(voiceChimeError)
		fb.NotifyError(voiceErrorDisplayMessage(res))
	}
	return res
}

func (a *App) setVoiceListening(listening bool) {
	a.mu.Lock()
	changed := a.voiceListening != listening
	a.voiceListening = listening
	fb := a.voiceFeedback
	a.mu.Unlock()
	if fb != nil && (changed || !listening) {
		fb.SetListening(listening)
	}
}

func voiceErrorDisplayMessage(res server.VoiceTriggerResult) string {
	if msg := strings.TrimSpace(res.Message); msg != "" {
		return msg
	}
	switch res.Code {
	case protocol.ErrCodeAppNotInForeground:
		return "Open Airvoice on your phone first"
	case protocol.ErrCodeAccessibilityDisabled:
		return "Enable Accessibility for Airvoice on your phone"
	case protocol.ErrCodeNotCalibrated:
		return "Calibrate your voice button in Airvoice mobile settings"
	case protocol.ErrCodePermissionDenied:
		return "Allow Microphone and Speech permissions on your phone"
	case protocol.ErrCodeSpeechUnavailable:
		return "Speech recognition is unavailable on your phone"
	case protocol.ErrCodeTimeout:
		return "Phone did not respond"
	case protocol.ErrCodeNoCapableDevice:
		return "No connected phone supports remote voice trigger"
	default:
		return "Remote voice trigger failed"
	}
}
