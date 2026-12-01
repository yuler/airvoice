// Package firewall probes host firewall frontends without requiring root.
// On Linux it can detect a likely-blocked LAN TCP port for ufw or firewalld.
// Other platforms always report that the port does not look blocked.
package firewall

import (
	"context"
	"fmt"
)

// Frontend identifies which firewall manager produced a likely-blocked result.
type Frontend string

const (
	FrontendNone      Frontend = ""
	FrontendUFW       Frontend = "ufw"
	FrontendFirewalld Frontend = "firewalld"
)

// Result is a best-effort LAN port reachability hint for the host firewall.
type Result struct {
	LikelyBlocked bool
	Frontend      Frontend
	Port          int
	AllowCommand  string
}

// Check reports whether port looks blocked by a known host firewall frontend.
func Check(ctx context.Context, port int) Result {
	if port <= 0 || port > 65535 {
		return Result{Port: port}
	}
	return checkPlatform(ctx, port)
}

// AllowCommand returns the shortest copyable allow command for frontend/port.
func AllowCommand(frontend Frontend, port int) string {
	if port <= 0 || port > 65535 {
		return ""
	}
	switch frontend {
	case FrontendUFW:
		return fmt.Sprintf("sudo ufw allow %d/tcp", port)
	case FrontendFirewalld:
		return fmt.Sprintf("sudo firewall-cmd --add-port=%d/tcp --permanent && sudo firewall-cmd --reload", port)
	default:
		return ""
	}
}
