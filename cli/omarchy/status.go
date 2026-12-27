package omarchy

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// StatusReport summarizes the current Omarchy integration state.
type StatusReport struct {
	OmarchyShellFound bool   `json:"omarchy_shell_found"`
	PluginMode        string `json:"plugin_mode"` // "managed" | "symlink" | "unmanaged" | "not_installed"
	PluginPath        string `json:"plugin_path"`
	PluginTarget      string `json:"plugin_target,omitempty"`
	PluginVersion     string `json:"plugin_version,omitempty"`
	BarEnabled        bool   `json:"bar_enabled"`
	DesktopInstalled  bool   `json:"desktop_installed"`
	IconInstalled     bool   `json:"icon_installed"`
	SystemdInstalled  bool   `json:"systemd_installed"`
	SystemdState      string `json:"systemd_state,omitempty"`
}

// Status inspects the Omarchy plugin, bar config, desktop launcher, and systemd unit.
func Status(ctx context.Context, paths Paths, runner Runner) *StatusReport {
	if runner == nil {
		runner = ExecRunner{}
	}
	rep := &StatusReport{
		PluginMode: "not_installed",
		PluginPath: paths.PluginDir(),
	}

	if _, err := runner.LookPath("omarchy-shell"); err == nil {
		rep.OmarchyShellFound = true
	}

	if info, err := os.Lstat(paths.PluginDir()); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			rep.PluginMode = "symlink"
			if target, err := os.Readlink(paths.PluginDir()); err == nil {
				rep.PluginTarget = target
			}
		} else if managed, ver := IsManagedInstall(paths); managed {
			rep.PluginMode = "managed"
			rep.PluginVersion = ver
		} else {
			rep.PluginMode = "unmanaged"
		}
	}

	rep.BarEnabled = isBarWidgetEnabled(paths.ShellConfigPath(), PluginID)

	if _, err := os.Stat(paths.DesktopFilePath()); err == nil {
		rep.DesktopInstalled = true
	}
	if _, err := os.Stat(paths.IconPath()); err == nil {
		rep.IconInstalled = true
	}
	if _, err := os.Stat(paths.SystemdUnitPath()); err == nil {
		rep.SystemdInstalled = true
		if _, err := runner.LookPath("systemctl"); err == nil {
			out, _ := runner.Run(ctx, "systemctl", "--user", "is-active", ServiceName)
			if out != "" {
				rep.SystemdState = out
			}
		}
	}

	return rep
}

// Format renders a human-readable summary of the status report.
func (r *StatusReport) Format() string {
	var b strings.Builder
	shellStr := "not found"
	if r.OmarchyShellFound {
		shellStr = "found"
	}
	fmt.Fprintf(&b, "Omarchy Shell: %s\n", shellStr)

	switch r.PluginMode {
	case "managed":
		ver := r.PluginVersion
		if ver == "" {
			ver = "unknown"
		}
		fmt.Fprintf(&b, "Plugin:        installed (managed, v%s) at %s\n", ver, r.PluginPath)
	case "symlink":
		fmt.Fprintf(&b, "Plugin:        linked (dev) %s -> %s\n", r.PluginPath, r.PluginTarget)
	case "unmanaged":
		fmt.Fprintf(&b, "Plugin:        present (unmanaged) at %s\n", r.PluginPath)
	default:
		fmt.Fprintf(&b, "Plugin:        not installed\n")
	}

	fmt.Fprintf(&b, "Bar widget:    %s\n", yesNo(r.BarEnabled, "enabled", "not enabled"))
	fmt.Fprintf(&b, "App launcher:  %s\n", yesNo(r.DesktopInstalled && r.IconInstalled, "installed", "not installed"))

	if r.SystemdInstalled {
		state := r.SystemdState
		if state == "" {
			state = "installed"
		}
		fmt.Fprintf(&b, "Systemd unit:  %s (%s)\n", ServiceName, state)
	} else {
		fmt.Fprintf(&b, "Systemd unit:  not installed\n")
	}
	return b.String()
}

func yesNo(ok bool, yes, no string) string {
	if ok {
		return yes
	}
	return no
}

func isBarWidgetEnabled(shellConfigPath, pluginID string) bool {
	raw, err := os.ReadFile(shellConfigPath)
	if err != nil {
		return false
	}
	var cfg struct {
		Bar struct {
			Layout map[string][]struct {
				ID string `json:"id"`
			} `json:"layout"`
		} `json:"bar"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return false
	}
	for _, entries := range cfg.Bar.Layout {
		for _, e := range entries {
			if e.ID == pluginID {
				return true
			}
		}
	}
	return false
}
