//go:build linux

package firewall

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestCheckUFWBlockedAndAllowed(t *testing.T) {
	dir := t.TempDir()
	conf := filepath.Join(dir, "ufw.conf")
	rules := filepath.Join(dir, "user.rules")
	rules6 := filepath.Join(dir, "user6.rules")
	if err := os.WriteFile(conf, []byte("ENABLED=yes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rules, []byte("### tuple ### allow tcp 22 0.0.0.0/0 any 0.0.0.0/0 in\n-A ufw-user-input -p tcp --dport 22 -j ACCEPT\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rules6, []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}

	origConf, origRules, origRules6 := ufwConfPath, ufwUserRulesPath, ufwUser6RulesPath
	origLookPath, origCommand := lookPath, commandOutput
	t.Cleanup(func() {
		ufwConfPath, ufwUserRulesPath, ufwUser6RulesPath = origConf, origRules, origRules6
		lookPath, commandOutput = origLookPath, origCommand
	})
	ufwConfPath, ufwUserRulesPath, ufwUser6RulesPath = conf, rules, rules6
	lookPath = func(file string) (string, error) {
		if file == "systemctl" {
			return "/bin/systemctl", nil
		}
		return "", errors.New("missing")
	}
	commandOutput = func(_ context.Context, name string, args ...string) (string, error) {
		if name == "systemctl" && len(args) >= 2 && args[0] == "is-active" && args[1] == "ufw" {
			return "active", nil
		}
		return "", fmt.Errorf("unexpected %s %v", name, args)
	}

	blocked := Check(context.Background(), 7654)
	if !blocked.LikelyBlocked || blocked.Frontend != FrontendUFW {
		t.Fatalf("expected ufw blocked, got %+v", blocked)
	}
	if blocked.AllowCommand != "sudo ufw allow 7654/tcp" {
		t.Fatalf("allow command: %q", blocked.AllowCommand)
	}

	if err := os.WriteFile(rules, []byte("### tuple ### allow tcp 7654 0.0.0.0/0 any 0.0.0.0/0 in\n-A ufw-user-input -p tcp --dport 7654 -j ACCEPT\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	allowed := Check(context.Background(), 7654)
	if allowed.LikelyBlocked {
		t.Fatalf("expected allowed, got %+v", allowed)
	}
}

func TestCheckFirewalldBlocked(t *testing.T) {
	dir := t.TempDir()
	conf := filepath.Join(dir, "ufw.conf")
	if err := os.WriteFile(conf, []byte("ENABLED=no\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	origConf := ufwConfPath
	origLookPath, origCommand := lookPath, commandOutput
	t.Cleanup(func() {
		ufwConfPath = origConf
		lookPath, commandOutput = origLookPath, origCommand
	})
	ufwConfPath = conf
	lookPath = func(file string) (string, error) {
		if file == "firewall-cmd" {
			return "/usr/bin/firewall-cmd", nil
		}
		return "", errors.New("missing")
	}
	commandOutput = func(_ context.Context, name string, args ...string) (string, error) {
		if name != "firewall-cmd" {
			return "", fmt.Errorf("unexpected %s", name)
		}
		if len(args) == 1 && args[0] == "--state" {
			return "running", nil
		}
		if len(args) == 1 && args[0] == "--query-port=7654/tcp" {
			return "no", errors.New("exit 1")
		}
		return "", fmt.Errorf("unexpected args %v", args)
	}

	res := Check(context.Background(), 7654)
	if !res.LikelyBlocked || res.Frontend != FrontendFirewalld {
		t.Fatalf("expected firewalld blocked, got %+v", res)
	}
}

func TestRulesAllowTCPPortRange(t *testing.T) {
	data := []byte("-A ufw-user-input -p tcp -m multiport --dports 32783:32798 -j ACCEPT\n")
	if !rulesAllowTCPPort(data, 32790) {
		t.Fatal("expected range match")
	}
	if rulesAllowTCPPort(data, 7654) {
		t.Fatal("did not expect unrelated port")
	}
}
