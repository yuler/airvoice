package main

import (
	"testing"

	"github.com/yuler/airvoice/cli/config"
	"github.com/yuler/airvoice/cli/firewall"
)

func TestApplyFirewallResultShowsAndClears(t *testing.T) {
	app := &App{
		port: 7654,
		settings: Settings{
			Port:           7654,
			ConnectionMode: config.ModeLAN,
		},
		status: ConnectionStatus{
			State: "waiting",
			Mode:  config.ModeLAN,
			Port:  7654,
		},
		firewallGen: 1,
	}

	app.applyFirewallResult(1, 7654, firewall.Result{
		LikelyBlocked: true,
		Frontend:      firewall.FrontendUFW,
		Port:          7654,
		AllowCommand:  "sudo ufw allow 7654/tcp",
	}, false)

	hint := app.GetFirewallHint()
	if !hint.Visible || hint.Port != 7654 || hint.Frontend != "ufw" {
		t.Fatalf("expected visible ufw hint, got %+v", hint)
	}

	app.applyFirewallResult(1, 7654, firewall.Result{Port: 7654}, false)
	if app.GetFirewallHint().Visible {
		t.Fatal("expected hint cleared when port looks open")
	}
}

func TestApplyFirewallResultIgnoresStaleGeneration(t *testing.T) {
	app := &App{
		port: 7654,
		settings: Settings{
			Port:           7654,
			ConnectionMode: config.ModeLAN,
		},
		status: ConnectionStatus{
			State: "waiting",
			Mode:  config.ModeLAN,
			Port:  7654,
		},
		firewallGen: 2,
	}

	app.applyFirewallResult(1, 7654, firewall.Result{
		LikelyBlocked: true,
		Frontend:      firewall.FrontendUFW,
		Port:          7654,
		AllowCommand:  "sudo ufw allow 7654/tcp",
	}, false)
	if app.GetFirewallHint().Visible {
		t.Fatal("stale generation must not update hint")
	}
}

func TestSetStatusClearsFirewallHintOutsideLANWaiting(t *testing.T) {
	app := &App{
		firewallHint: FirewallHint{Visible: true, Port: 7654, Frontend: "ufw"},
		firewallGen:  1,
	}
	app.setStatus(ConnectionStatus{State: "connecting", Mode: config.ModeRelay})
	if app.GetFirewallHint().Visible {
		t.Fatal("expected hint cleared when leaving LAN waiting/connected")
	}
}
