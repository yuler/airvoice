package protocol

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Inbound struct {
	Type         string   `json:"type"`
	Device       string   `json:"device,omitempty"`
	App          string   `json:"app,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
	ID           string   `json:"id,omitempty"`
	Content      string   `json:"content,omitempty"`
	Key          string   `json:"key,omitempty"`
	Modifiers    []string `json:"modifiers,omitempty"`
	OK           bool     `json:"ok,omitempty"`
	State        string   `json:"state,omitempty"`
	Code         string   `json:"code,omitempty"`
	Message      string   `json:"message,omitempty"`
	TS           int64    `json:"ts,omitempty"`
}

const (
	CapabilityKey          = "key"
	CapabilityVoiceTrigger = "voice_trigger"

	VoiceActionToggle = "toggle"
	VoiceActionStart  = "start"
	VoiceActionStop   = "stop"

	VoiceStateListening = "listening"
	VoiceStateStopped   = "stopped"
)

const (
	ErrCodeAccessibilityPermission = "accessibility_permission"
	ErrCodeQueueFull               = "queue_full"
	ErrCodePasterUnavailable       = "paster_unavailable"
	ErrCodeInvalidKey              = "invalid_key"

	// Remote voice trigger error codes (mobile -> host and host local errors).
	ErrCodeAppNotInForeground    = "app_not_in_foreground"
	ErrCodeAccessibilityDisabled = "accessibility_disabled"
	ErrCodeNotCalibrated         = "not_calibrated"
	ErrCodePermissionDenied      = "permission_denied"
	ErrCodeSpeechUnavailable     = "speech_unavailable"
	ErrCodeUnsupported           = "unsupported"
	ErrCodeNoCapableDevice       = "no_capable_device"
	ErrCodeTimeout               = "timeout"
)

type Outbound struct {
	Type         string   `json:"type"`
	Host         string   `json:"host,omitempty"`
	Version      string   `json:"version,omitempty"`
	OS           string   `json:"os,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
	ID           string   `json:"id,omitempty"`
	Action       string   `json:"action,omitempty"`
	OK           bool     `json:"ok,omitempty"`
	Code         string   `json:"code,omitempty"`
	Message      string   `json:"message,omitempty"`
	TS           int64    `json:"ts,omitempty"`
}

// NormalizeVoiceAction normalizes a voice trigger action, defaulting empty to
// "toggle" and rejecting unknown actions.
func NormalizeVoiceAction(action string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "", VoiceActionToggle:
		return VoiceActionToggle, nil
	case VoiceActionStart:
		return VoiceActionStart, nil
	case VoiceActionStop:
		return VoiceActionStop, nil
	default:
		return "", fmt.Errorf("unsupported voice action %q (want toggle, start, or stop)", action)
	}
}

func ParseInbound(data []byte) (Inbound, error) {
	var m Inbound
	return m, json.Unmarshal(data, &m)
}

func (o Outbound) Bytes() ([]byte, error) { return json.Marshal(o) }
