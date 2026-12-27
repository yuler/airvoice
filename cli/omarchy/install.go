package omarchy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Test seams overridden in cross-platform unit tests.
var (
	isSupported = func() bool { return Supported }
	pluginFSFn  = PluginFS
	appIconFn   = AppIconPNG
)

// Runner abstracts external command execution for testing.
type Runner interface {
	LookPath(file string) (string, error)
	Run(ctx context.Context, name string, args ...string) (string, error)
}

// ExecRunner runs real commands via os/exec.
type ExecRunner struct{}

func (ExecRunner) LookPath(file string) (string, error) {
	return exec.LookPath(file)
}

func (ExecRunner) Run(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// InstallOptions controls what Install writes and activates.
type InstallOptions struct {
	LinkDir    string // Dev mode: symlink plugin dir to LinkDir instead of extracting embedded files.
	NoBar      bool   // Skip enabling the widget in Omarchy bar.
	NoDesktop  bool   // Skip installing the .desktop launcher and app icon.
	NoSystemd  bool   // Skip installing and enabling the systemd user service.
	Upgrade    bool   // Only refresh an existing managed install (skips dev symlinks and absent installs).
	BinaryPath string // Path to airvoice binary for systemd ExecStart.
	Version    string // Version stamped into the managed install marker.
	Out        io.Writer
}

type managedMarker struct {
	Version string `json:"version"`
}

// IsManagedInstall reports whether PluginDir is a CLI-managed directory (not a symlink).
func IsManagedInstall(paths Paths) (bool, string) {
	info, err := os.Lstat(paths.PluginDir())
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return false, ""
	}
	raw, err := os.ReadFile(paths.MarkerPath())
	if err != nil {
		return false, ""
	}
	var m managedMarker
	if err := json.Unmarshal(raw, &m); err != nil {
		return true, ""
	}
	return true, m.Version
}

// Install deploys the Omarchy Shell plugin, desktop launcher, and systemd service.
func Install(ctx context.Context, paths Paths, runner Runner, opts InstallOptions) error {
	if !isSupported() {
		return ErrUnsupportedOS
	}
	if runner == nil {
		runner = ExecRunner{}
	}
	out := opts.Out
	if out == nil {
		out = io.Discard
	}

	if opts.Upgrade {
		managed, _ := IsManagedInstall(paths)
		if !managed {
			return nil
		}
	}

	if _, err := runner.LookPath("omarchy-shell"); err != nil {
		return fmt.Errorf("omarchy-shell not found on PATH (is Omarchy installed?)")
	}

	// 1. Plugin files (or dev symlink)
	if opts.LinkDir != "" {
		if err := installPluginSymlink(paths, opts.LinkDir); err != nil {
			return err
		}
		fmt.Fprintf(out, "Linked plugin %s -> %s\n", paths.PluginDir(), opts.LinkDir)
	} else {
		pluginFS, err := pluginFSFn()
		if err != nil {
			return err
		}
		if err := installPluginFiles(paths, pluginFS, opts.Version); err != nil {
			return err
		}
		fmt.Fprintf(out, "Installed Omarchy plugin to %s\n", paths.PluginDir())
	}

	// 2. Desktop entry + app icon
	refreshDesktop := !opts.Upgrade || fileExists(paths.DesktopFilePath()) || fileExists(paths.IconPath())
	if !opts.NoDesktop && refreshDesktop {
		if err := installDesktopEntry(paths, appIconFn()); err != nil {
			return err
		}
		fmt.Fprintf(out, "Installed launcher %s\n", paths.DesktopFilePath())
	}

	// 3. Rescan plugins & enable in Omarchy bar
	if _, err := runner.Run(ctx, "omarchy-shell", "-q", "shell", "rescanPlugins"); err != nil {
		fmt.Fprintf(out, "Warning: could not rescan Omarchy Shell plugins: %v\n", err)
	}
	if !opts.NoBar && !opts.Upgrade {
		if _, err := runner.LookPath("omarchy-plugin-enable"); err == nil {
			if _, err := runner.Run(ctx, "omarchy-plugin-enable", PluginID); err != nil {
				fmt.Fprintf(out, "Warning: could not auto-enable '%s' in Omarchy bar: %v\n", PluginID, err)
			} else {
				fmt.Fprintf(out, "Enabled '%s' in Omarchy bar\n", PluginID)
			}
		} else {
			fmt.Fprintf(out, "Note: omarchy-plugin-enable not found; add {\"id\": %q} to %s\n", PluginID, paths.ShellConfigPath())
		}
	}

	// 4. systemd user service
	refreshSystemd := !opts.Upgrade || fileExists(paths.SystemdUnitPath())
	if !opts.NoSystemd && refreshSystemd {
		if err := installSystemdService(ctx, paths, runner, opts.BinaryPath, opts.Upgrade, out); err != nil {
			return err
		}
	}

	return nil
}

// Uninstall removes the Omarchy Shell plugin, desktop launcher, icon, and systemd service.
func Uninstall(ctx context.Context, paths Paths, runner Runner, out io.Writer) error {
	if !isSupported() {
		return ErrUnsupportedOS
	}
	if runner == nil {
		runner = ExecRunner{}
	}
	if out == nil {
		out = io.Discard
	}

	if _, err := runner.LookPath("omarchy-plugin-disable"); err == nil {
		if _, err := runner.Run(ctx, "omarchy-plugin-disable", PluginID); err == nil {
			fmt.Fprintf(out, "Disabled '%s' in Omarchy bar\n", PluginID)
		}
	}

	pluginDir := paths.PluginDir()
	if info, err := os.Lstat(pluginDir); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			if err := os.Remove(pluginDir); err != nil {
				return fmt.Errorf("remove plugin symlink: %w", err)
			}
			fmt.Fprintf(out, "Removed plugin symlink %s\n", pluginDir)
		} else {
			if err := os.RemoveAll(pluginDir); err != nil {
				return fmt.Errorf("remove plugin directory: %w", err)
			}
			fmt.Fprintf(out, "Removed plugin directory %s\n", pluginDir)
		}
	}

	if _, err := runner.LookPath("omarchy-shell"); err == nil {
		_, _ = runner.Run(ctx, "omarchy-shell", "-q", "shell", "rescanPlugins")
	}

	if err := removeIfExists(paths.DesktopFilePath()); err != nil {
		return fmt.Errorf("remove desktop entry: %w", err)
	}
	fmt.Fprintf(out, "Removed launcher %s\n", paths.DesktopFilePath())
	if err := removeIfExists(paths.IconPath()); err != nil {
		return fmt.Errorf("remove app icon: %w", err)
	}

	unitPath := paths.SystemdUnitPath()
	if _, err := os.Stat(unitPath); err == nil {
		if _, err := runner.LookPath("systemctl"); err == nil {
			_, _ = runner.Run(ctx, "systemctl", "--user", "disable", "--now", ServiceName)
		}
		if err := os.Remove(unitPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove systemd unit: %w", err)
		}
		if _, err := runner.LookPath("systemctl"); err == nil {
			_, _ = runner.Run(ctx, "systemctl", "--user", "daemon-reload")
		}
		fmt.Fprintf(out, "Removed systemd service %s\n", unitPath)
	}

	return nil
}

func installPluginSymlink(paths Paths, linkDir string) error {
	abs, err := filepath.Abs(linkDir)
	if err != nil {
		return fmt.Errorf("resolve link dir: %w", err)
	}
	if _, err := os.Stat(filepath.Join(abs, "manifest.json")); err != nil {
		return fmt.Errorf("link dir %s does not contain manifest.json: %w", abs, err)
	}
	dest := paths.PluginDir()
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	if info, err := os.Lstat(dest); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			if err := os.Remove(dest); err != nil {
				return err
			}
		} else if managed, _ := IsManagedInstall(paths); managed {
			if err := os.RemoveAll(dest); err != nil {
				return err
			}
		} else {
			return fmt.Errorf("%s already exists and is not managed by airvoice; remove or back it up first", dest)
		}
	}
	return os.Symlink(abs, dest)
}

func installPluginFiles(paths Paths, src fs.FS, version string) error {
	dest := paths.PluginDir()
	parent := filepath.Dir(dest)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("create plugins dir: %w", err)
	}

	if info, err := os.Lstat(dest); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			if err := os.Remove(dest); err != nil {
				return fmt.Errorf("remove existing plugin symlink: %w", err)
			}
		} else if managed, _ := IsManagedInstall(paths); managed {
			// Replaced atomically after extracting into tmpDir below.
		} else if info.IsDir() {
			return fmt.Errorf("%s already exists and is not managed by airvoice; remove or back it up first", dest)
		} else {
			return fmt.Errorf("%s already exists and is not a plugin directory", dest)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	tmpDir, err := os.MkdirTemp(parent, ".airvoice.tmp-*")
	if err != nil {
		return fmt.Errorf("create temp plugin dir: %w", err)
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(tmpDir)
		}
	}()

	err = fs.WalkDir(src, ".", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if p == "." {
			return nil
		}
		target := filepath.Join(tmpDir, filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := fs.ReadFile(src, p)
		if err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if strings.HasSuffix(p, ".py") || strings.HasSuffix(p, ".sh") {
			mode = 0o755
		}
		return os.WriteFile(target, data, mode)
	})
	if err != nil {
		return fmt.Errorf("extract embedded plugin: %w", err)
	}

	markerBytes, err := json.Marshal(managedMarker{Version: version})
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmpDir, managedFileName), append(markerBytes, '\n'), 0o644); err != nil {
		return err
	}

	if err := os.RemoveAll(dest); err != nil {
		return fmt.Errorf("replace existing plugin dir: %w", err)
	}
	if err := os.Rename(tmpDir, dest); err != nil {
		return fmt.Errorf("move plugin dir into place: %w", err)
	}
	cleanup = false
	return nil
}
func installDesktopEntry(paths Paths, iconPNG []byte) error {
	iconPath := paths.IconPath()
	if err := os.MkdirAll(filepath.Dir(iconPath), 0o755); err != nil {
		return fmt.Errorf("create icon dir: %w", err)
	}
	if len(iconPNG) > 0 {
		if err := os.WriteFile(iconPath, iconPNG, 0o644); err != nil {
			return fmt.Errorf("write app icon: %w", err)
		}
	}

	desktopPath := paths.DesktopFilePath()
	if err := os.MkdirAll(filepath.Dir(desktopPath), 0o755); err != nil {
		return fmt.Errorf("create applications dir: %w", err)
	}
	desktop := fmt.Sprintf(`[Desktop Entry]
Version=1.0
Type=Application
Name=Airvoice
GenericName=Voice Input Bridge
Comment=Open Airvoice panel
Exec=omarchy-shell shell summon %s
Icon=%s
Terminal=false
Categories=Utility;Network;
Keywords=voice;dictation;input;qr;pair;airvoice;
StartupNotify=false
`, PluginID, iconPath)

	if err := os.WriteFile(desktopPath, []byte(desktop), 0o644); err != nil {
		return fmt.Errorf("write desktop entry: %w", err)
	}
	return nil
}

func installSystemdService(ctx context.Context, paths Paths, runner Runner, binaryPath string, upgrade bool, out io.Writer) error {
	execStart := "%h/.local/bin/airvoice"
	if binaryPath != "" {
		execStart = quoteSystemdArg(binaryPath)
	}

	unit := fmt.Sprintf(`[Unit]
Description=Airvoice mobile-to-PC voice input daemon
After=graphical-session.target network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=%s daemon
Restart=on-failure
RestartSec=3

[Install]
WantedBy=default.target
`, execStart)

	unitPath := paths.SystemdUnitPath()
	if err := os.MkdirAll(filepath.Dir(unitPath), 0o755); err != nil {
		return fmt.Errorf("create systemd user dir: %w", err)
	}
	if err := os.WriteFile(unitPath, []byte(unit), 0o644); err != nil {
		return fmt.Errorf("write systemd unit: %w", err)
	}
	fmt.Fprintf(out, "Installed systemd unit %s\n", unitPath)

	if _, err := runner.LookPath("systemctl"); err != nil {
		fmt.Fprintf(out, "Warning: systemctl not found; skipping service activation\n")
		return nil
	}

	if _, err := runner.Run(ctx, "systemctl", "--user", "daemon-reload"); err != nil {
		fmt.Fprintf(out, "Warning: systemctl --user daemon-reload failed: %v\n", err)
		return nil
	}
	if upgrade {
		if _, err := runner.Run(ctx, "systemctl", "--user", "try-restart", ServiceName); err != nil {
			fmt.Fprintf(out, "Warning: systemctl --user try-restart %s failed: %v\n", ServiceName, err)
		} else {
			fmt.Fprintf(out, "Restarted %s (if active)\n", ServiceName)
		}
		return nil
	}
	if _, err := runner.Run(ctx, "systemctl", "--user", "enable", "--now", ServiceName); err != nil {
		fmt.Fprintf(out, "Warning: systemctl --user enable --now %s failed: %v\n", ServiceName, err)
		return nil
	}
	fmt.Fprintf(out, "Enabled and started %s\n", ServiceName)
	return nil
}

func quoteSystemdArg(s string) string {
	if !strings.ContainsAny(s, " \t\"'\\") {
		return s
	}
	escaped := strings.ReplaceAll(s, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return `"` + escaped + `"`
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func removeIfExists(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
