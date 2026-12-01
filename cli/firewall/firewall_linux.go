//go:build linux

package firewall

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const probeTimeout = 500 * time.Millisecond

var (
	lookPath      = exec.LookPath
	readFile      = os.ReadFile
	commandOutput = func(ctx context.Context, name string, args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, name, args...)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()
		out := strings.TrimSpace(stdout.String())
		if err != nil {
			if msg := strings.TrimSpace(stderr.String()); msg != "" && out == "" {
				out = msg
			}
			return out, err
		}
		return out, nil
	}
	ufwConfPath       = "/etc/ufw/ufw.conf"
	ufwUserRulesPath  = "/etc/ufw/user.rules"
	ufwUser6RulesPath = "/etc/ufw/user6.rules"
)

func checkPlatform(ctx context.Context, port int) Result {
	if res, ok := checkUFW(ctx, port); ok {
		return res
	}
	if res, ok := checkFirewalld(ctx, port); ok {
		return res
	}
	return Result{Port: port}
}

func checkUFW(ctx context.Context, port int) (Result, bool) {
	enabled, err := ufwEnabled(ctx)
	if err != nil || !enabled {
		return Result{}, false
	}

	allowed, err := ufwPortAllowed(port)
	if err != nil {
		return Result{}, false
	}
	if allowed {
		return Result{Port: port, Frontend: FrontendUFW}, true
	}
	return Result{
		LikelyBlocked: true,
		Frontend:      FrontendUFW,
		Port:          port,
		AllowCommand:  AllowCommand(FrontendUFW, port),
	}, true
}

func ufwEnabled(ctx context.Context) (bool, error) {
	data, err := readFile(ufwConfPath)
	if err != nil {
		return false, err
	}
	if !parseKeyYes(data, "ENABLED") {
		return false, nil
	}
	return unitActive(ctx, "ufw")
}

func ufwPortAllowed(port int) (bool, error) {
	for _, path := range []string{ufwUserRulesPath, ufwUser6RulesPath} {
		data, err := readFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return false, err
		}
		if rulesAllowTCPPort(data, port) {
			return true, nil
		}
	}
	// Enabled UFW with no matching accept rule is treated as likely blocked.
	return false, nil
}

func checkFirewalld(ctx context.Context, port int) (Result, bool) {
	if _, err := lookPath("firewall-cmd"); err != nil {
		return Result{}, false
	}
	probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	state, err := commandOutput(probeCtx, "firewall-cmd", "--state")
	if err != nil || !strings.EqualFold(strings.TrimSpace(state), "running") {
		return Result{}, false
	}

	queryCtx, cancelQuery := context.WithTimeout(ctx, probeTimeout)
	defer cancelQuery()
	_, err = commandOutput(queryCtx, "firewall-cmd", fmt.Sprintf("--query-port=%d/tcp", port))
	if err == nil {
		return Result{Port: port, Frontend: FrontendFirewalld}, true
	}

	return Result{
		LikelyBlocked: true,
		Frontend:      FrontendFirewalld,
		Port:          port,
		AllowCommand:  AllowCommand(FrontendFirewalld, port),
	}, true
}

func unitActive(ctx context.Context, unit string) (bool, error) {
	if _, err := lookPath("systemctl"); err != nil {
		// Conf says ENABLED=yes; treat as active when systemctl is unavailable.
		return true, nil
	}
	probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	out, err := commandOutput(probeCtx, "systemctl", "is-active", unit)
	state := strings.TrimSpace(out)
	if state == "active" || state == "activating" {
		return true, nil
	}
	if err != nil {
		return false, nil
	}
	return false, nil
}

func rulesAllowTCPPort(data []byte, port int) bool {
	want := strconv.Itoa(port)
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "### tuple ###") {
			if tupleAllowsTCPPort(line, want) {
				return true
			}
			continue
		}
		if iptablesAllowsTCPPort(line, want) {
			return true
		}
	}
	return false
}

func tupleAllowsTCPPort(line, port string) bool {
	// ### tuple ### allow tcp 7654 0.0.0.0/0 any 0.0.0.0/0 in
	fields := strings.Fields(line)
	if len(fields) < 6 {
		return false
	}
	if fields[3] != "allow" || fields[4] != "tcp" {
		return false
	}
	return portInField(fields[5], port)
}

func iptablesAllowsTCPPort(line, port string) bool {
	if !strings.Contains(line, "-p tcp") || !strings.Contains(line, "-j ACCEPT") {
		return false
	}
	if strings.Contains(line, "--dport "+port) {
		return true
	}
	// multiport --dports 32783:32798 or comma lists
	const marker = "--dports "
	if idx := strings.Index(line, marker); idx >= 0 {
		rest := line[idx+len(marker):]
		end := strings.IndexAny(rest, " \t")
		field := rest
		if end >= 0 {
			field = rest[:end]
		}
		return portInField(field, port)
	}
	return false
}

func portInField(field, port string) bool {
	for _, part := range strings.Split(field, ",") {
		part = strings.TrimSpace(part)
		if part == port {
			return true
		}
		if lo, hi, ok := strings.Cut(part, ":"); ok {
			low, errLow := strconv.Atoi(lo)
			high, errHigh := strconv.Atoi(hi)
			want, errWant := strconv.Atoi(port)
			if errLow == nil && errHigh == nil && errWant == nil && want >= low && want <= high {
				return true
			}
		}
	}
	return false
}

func parseKeyYes(data []byte, key string) bool {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	prefix := key + "="
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, prefix) {
			return strings.EqualFold(strings.TrimSpace(strings.TrimPrefix(line, prefix)), "yes")
		}
	}
	return false
}
