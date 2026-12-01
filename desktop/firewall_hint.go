package main

import (
	"context"
	"fmt"
	"time"

	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/firewall"
)

// FirewallHint is a non-blocking LAN firewall tip for the desktop UI.
type FirewallHint struct {
	Visible      bool   `json:"visible"`
	Port         int    `json:"port"`
	Frontend     string `json:"frontend,omitempty"`
	AllowCommand string `json:"allowCommand,omitempty"`
}

func (a *App) GetFirewallHint() FirewallHint {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.firewallHint
}

func (a *App) clearFirewallHintLocked() {
	a.firewallHint = FirewallHint{}
	a.firewallGen++
}

func (a *App) clearFirewallHint() {
	a.mu.Lock()
	a.clearFirewallHintLocked()
	a.mu.Unlock()
	a.notifyUI()
}

func (a *App) scheduleFirewallCheck(port int) {
	if port <= 0 {
		return
	}
	a.mu.Lock()
	a.firewallGen++
	gen := a.firewallGen
	a.mu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		res := firewall.Check(ctx, port)
		a.applyFirewallResult(gen, port, res, true)
	}()
}

// RecheckFirewall re-runs the LAN firewall probe and updates the tip.
func (a *App) RecheckFirewall() firewall.Result {
	a.mu.RLock()
	mode := config.NormalizeConnectionMode(a.settings.ConnectionMode)
	port := a.port
	if port <= 0 {
		port = a.settings.Port
	}
	a.mu.RUnlock()
	if mode != config.ModeLAN || port <= 0 {
		a.clearFirewallHint()
		return firewall.Result{Port: port}
	}

	a.mu.Lock()
	a.firewallGen++
	gen := a.firewallGen
	a.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	res := firewall.Check(ctx, port)
	a.applyFirewallResult(gen, port, res, false)
	return res
}

func (a *App) applyFirewallResult(gen, port int, res firewall.Result, logOnBlock bool) {
	a.mu.Lock()
	if gen != a.firewallGen {
		a.mu.Unlock()
		return
	}
	mode := config.NormalizeConnectionMode(a.settings.ConnectionMode)
	state := a.status.State
	activePort := a.port
	if mode != config.ModeLAN || (state != "waiting" && state != "connected") || activePort != port {
		a.firewallHint = FirewallHint{}
		a.mu.Unlock()
		a.notifyUI()
		return
	}

	prevVisible := a.firewallHint.Visible
	if res.LikelyBlocked {
		a.firewallHint = FirewallHint{
			Visible:      true,
			Port:         port,
			Frontend:     string(res.Frontend),
			AllowCommand: res.AllowCommand,
		}
	} else {
		a.firewallHint = FirewallHint{}
	}
	shouldLog := logOnBlock && res.LikelyBlocked && !prevVisible
	frontend := res.Frontend
	a.mu.Unlock()

	if shouldLog {
		name := string(frontend)
		if name == "" {
			name = "firewall"
		}
		a.emitLog(fmt.Sprintf("[airvoice] port %d may be blocked by %s", port, name))
	}
	a.notifyUI()
}
