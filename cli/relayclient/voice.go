package relayclient

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yuler/airvoice/cli/protocol"
	"github.com/yuler/airvoice/cli/server"
)

func (c *Client) setPeerWriteOutbound(fn func(protocol.Outbound) error) {
	c.mu.Lock()
	c.peerWriteOutbound = fn
	c.mu.Unlock()
}

func (c *Client) setPeerHello(device, app string, capabilities []string) {
	now := c.cfg.Now()
	c.mu.Lock()
	c.peerOnline = true
	if trimmed := strings.TrimSpace(device); trimmed != "" {
		c.peerDevice = trimmed
	}
	if trimmedApp := strings.TrimSpace(app); trimmedApp != "" {
		c.peerApp = trimmedApp
	}
	if len(capabilities) > 0 {
		caps := make([]string, 0, len(capabilities))
		for _, cap := range capabilities {
			if t := strings.TrimSpace(cap); t != "" {
				caps = append(caps, t)
			}
		}
		c.peerCapabilities = caps
	} else {
		c.peerCapabilities = nil
	}
	c.peerLastActive = now
	c.mu.Unlock()
}

func (c *Client) touchPeerActivity() {
	now := c.cfg.Now()
	c.mu.Lock()
	if c.peerOnline {
		c.peerLastActive = now
	}
	c.mu.Unlock()
}

func (c *Client) clearPeerVoiceState() {
	c.mu.Lock()
	c.peerOnline = false
	c.peerDevice = ""
	c.peerApp = ""
	c.peerCapabilities = nil
	c.peerLastActive = time.Time{}
	c.peerWriteOutbound = nil
	c.mu.Unlock()
	if c.voiceTracker != nil {
		c.voiceTracker.CloseAll()
	}
}

func hasVoiceTriggerCap(caps []string) bool {
	for _, cap := range caps {
		if cap == protocol.CapabilityVoiceTrigger {
			return true
		}
	}
	return false
}

// PeerVoiceInfo reports the connected relay peer's voice-trigger capability and
// last activity timestamp for multi-transport routing.
func (c *Client) PeerVoiceInfo() (online bool, device string, capable bool, lastActive time.Time) {
	if c == nil {
		return false, "", false, time.Time{}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.peerOnline && c.peerWriteOutbound != nil, c.peerDevice, hasVoiceTriggerCap(c.peerCapabilities), c.peerLastActive
}

// TriggerVoice sends a voice command over the E2E-encrypted relay session and
// awaits the peer's voice_ack response.
func (c *Client) TriggerVoice(ctx context.Context, action string) server.VoiceTriggerResult {
	normAction, err := protocol.NormalizeVoiceAction(action)
	if err != nil {
		return server.VoiceTriggerResult{
			OK:      false,
			Code:    protocol.ErrCodeUnsupported,
			Message: err.Error(),
		}
	}

	c.mu.Lock()
	online := c.peerOnline
	device := c.peerDevice
	capable := hasVoiceTriggerCap(c.peerCapabilities)
	writeFn := c.peerWriteOutbound
	c.mu.Unlock()

	if !online || !capable || writeFn == nil {
		return server.VoiceTriggerResult{
			OK:      false,
			Code:    protocol.ErrCodeNoCapableDevice,
			Message: "No connected phone supports remote voice trigger",
		}
	}

	id := uuid.NewString()
	ch := c.voiceTracker.Register(id)
	defer c.voiceTracker.Cancel(id)

	cmd := protocol.Outbound{
		Type:   "voice",
		ID:     id,
		Action: normAction,
		TS:     c.cfg.Now().Unix(),
	}
	if err := writeFn(cmd); err != nil {
		return server.VoiceTriggerResult{
			OK:      false,
			Code:    protocol.ErrCodeNoCapableDevice,
			Message: "Failed to send voice command over relay",
			Device:  device,
		}
	}

	timeout := c.cfg.VoiceTriggerTimeout
	if timeout <= 0 {
		timeout = server.DefaultVoiceTriggerTimeout
	}
	return server.WaitVoiceAck(ctx, ch, timeout, device)
}

// ResolveVoiceTargetWithPreference returns the device name and transport mode
// ("lan" or "relay") that RouteVoiceTriggerWithPreference would target right now.
func ResolveVoiceTargetWithPreference(lan *server.Server, relay *Client, preferredDevice string) (device string, mode string, ok bool) {
	if pref := strings.TrimSpace(preferredDevice); pref != "" {
		if dev, m, found := ResolveVoiceTarget(lan, relay, pref); found {
			return dev, m, true
		}
	}
	return ResolveVoiceTarget(lan, relay, "")
}

// ResolveVoiceTarget selects the most recently active client advertising
// "voice_trigger" across LAN and Relay (optionally filtered by device name).
func ResolveVoiceTarget(lan *server.Server, relay *Client, deviceFilter string) (device string, mode string, ok bool) {
	filter := strings.TrimSpace(deviceFilter)

	var (
		lanInfo server.ClientInfo
		lanOK   bool
	)
	if lan != nil {
		lanInfo, lanOK = lan.BestVoiceTarget(filter)
	}

	var (
		relayDevice string
		relayOK     bool
		relayLast   time.Time
	)
	if relay != nil {
		online, dev, capable, lastActive := relay.PeerVoiceInfo()
		if online && capable && (filter == "" || strings.EqualFold(strings.TrimSpace(dev), filter)) {
			relayDevice = dev
			relayOK = true
			relayLast = lastActive
		}
	}

	switch {
	case lanOK && relayOK:
		if relayLast.After(lanInfo.LastActiveAt) {
			return relayDevice, "relay", true
		}
		return lanInfo.DeviceName, "lan", true
	case lanOK:
		return lanInfo.DeviceName, "lan", true
	case relayOK:
		return relayDevice, "relay", true
	default:
		return "", "", false
	}
}

// RouteVoiceTriggerWithPreference dispatches a voice command across LAN and
// Relay transports. When explicitDevice is non-empty, only that device is
// matched (strict). Otherwise, when preferredDevice is non-empty and currently
// online with "voice_trigger", it is prioritized; if offline, routing falls
// back to the most recently active voice-capable device.
func RouteVoiceTriggerWithPreference(ctx context.Context, lan *server.Server, relay *Client, action, explicitDevice, preferredDevice string) server.VoiceTriggerResult {
	if strings.TrimSpace(explicitDevice) != "" {
		return RouteVoiceTrigger(ctx, lan, relay, action, explicitDevice)
	}
	if pref := strings.TrimSpace(preferredDevice); pref != "" {
		if hasVoiceTarget(lan, relay, pref) {
			return RouteVoiceTrigger(ctx, lan, relay, action, pref)
		}
	}
	return RouteVoiceTrigger(ctx, lan, relay, action, "")
}

func hasVoiceTarget(lan *server.Server, relay *Client, deviceFilter string) bool {
	filter := strings.TrimSpace(deviceFilter)
	if lan != nil {
		if _, ok := lan.BestVoiceTarget(filter); ok {
			return true
		}
	}
	if relay != nil {
		online, device, capable, _ := relay.PeerVoiceInfo()
		if online && capable && (filter == "" || strings.EqualFold(strings.TrimSpace(device), filter)) {
			return true
		}
	}
	return false
}

// RouteVoiceTrigger dispatches a voice command across LAN and Relay transports,
// selecting the most recently active client advertising "voice_trigger"
// (optionally filtered by device name).
func RouteVoiceTrigger(ctx context.Context, lan *server.Server, relay *Client, action, deviceFilter string) server.VoiceTriggerResult {
	normAction, err := protocol.NormalizeVoiceAction(action)
	if err != nil {
		return server.VoiceTriggerResult{
			OK:      false,
			Code:    protocol.ErrCodeUnsupported,
			Message: err.Error(),
		}
	}

	filter := strings.TrimSpace(deviceFilter)

	var (
		lanInfo server.ClientInfo
		lanOK   bool
	)
	if lan != nil {
		lanInfo, lanOK = lan.BestVoiceTarget(filter)
	}

	var (
		relayOK   bool
		relayLast time.Time
	)
	if relay != nil {
		online, device, capable, lastActive := relay.PeerVoiceInfo()
		if online && capable && (filter == "" || strings.EqualFold(strings.TrimSpace(device), filter)) {
			relayOK = true
			relayLast = lastActive
		}
	}

	switch {
	case lanOK && relayOK:
		if relayLast.After(lanInfo.LastActiveAt) {
			return relay.TriggerVoice(ctx, normAction)
		}
		return lan.TriggerVoice(ctx, normAction, filter)
	case lanOK:
		return lan.TriggerVoice(ctx, normAction, filter)
	case relayOK:
		return relay.TriggerVoice(ctx, normAction)
	default:
		msg := "No connected phone supports remote voice trigger"
		if filter != "" {
			msg = "Target device not connected or does not support remote voice trigger"
		}
		return server.VoiceTriggerResult{
			OK:      false,
			Code:    protocol.ErrCodeNoCapableDevice,
			Message: msg,
		}
	}
}
