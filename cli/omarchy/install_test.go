package omarchy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

type fakeRunner struct {
	bins    map[string]bool
	calls   []string
	outputs map[string]string
}

func (f *fakeRunner) LookPath(file string) (string, error) {
	if f.bins[file] {
		return "/usr/bin/" + file, nil
	}
	return "", errors.New("not found")
}

func (f *fakeRunner) Run(_ context.Context, name string, args ...string) (string, error) {
	key := name + " " + strings.Join(args, " ")
	f.calls = append(f.calls, key)
	if out, ok := f.outputs[key]; ok {
		return out, nil
	}
	return "", nil
}

func withFakeOmarchyAssets(t *testing.T) {
	t.Helper()
	origSupported := isSupported
	origFS := pluginFSFn
	origIcon := appIconFn
	isSupported = func() bool { return true }
	pluginFSFn = func() (fs.FS, error) {
		return fstest.MapFS{
			"manifest.json":    {Data: []byte(`{"id":"airvoice"}`)},
			"BarWidget.qml":    {Data: []byte("BarWidget {}")},
			"daemon_bridge.py": {Data: []byte("#!/usr/bin/env python3\n")},
			"i18n/en.json":     {Data: []byte(`{"app":{"name":"Airvoice"}}`)},
		}, nil
	}
	appIconFn = func() []byte { return []byte("fake-png") }
	t.Cleanup(func() {
		isSupported = origSupported
		pluginFSFn = origFS
		appIconFn = origIcon
	})
}

func TestInstallStatusUninstallManaged(t *testing.T) {
	withFakeOmarchyAssets(t)

	root := t.TempDir()
	paths := Paths{
		HomeDir:    root,
		ConfigHome: filepath.Join(root, "config"),
		DataHome:   filepath.Join(root, "share"),
	}
	runner := &fakeRunner{
		bins: map[string]bool{
			"omarchy-shell":         true,
			"omarchy-plugin-enable": true,
			"omarchy-plugin-disable": true,
			"systemctl":             true,
		},
		outputs: map[string]string{
			"systemctl --user is-active airvoice.service": "active",
		},
	}

	var out bytes.Buffer
	err := Install(context.Background(), paths, runner, InstallOptions{
		BinaryPath: "/home/user/.local/bin/airvoice",
		Version:    "1.2.3",
		Out:        &out,
	})
	if err != nil {
		t.Fatalf("Install() error = %v", err)
	}

	managed, ver := IsManagedInstall(paths)
	if !managed || ver != "1.2.3" {
		t.Fatalf("IsManagedInstall() = (%v, %q), want (true, 1.2.3)", managed, ver)
	}

	// Verify daemon_bridge.py got executable permissions.
	info, err := os.Stat(filepath.Join(paths.PluginDir(), "daemon_bridge.py"))
	if err != nil {
		t.Fatalf("stat daemon_bridge.py: %v", err)
	}
	if info.Mode()&0o111 == 0 {
		t.Fatalf("daemon_bridge.py should be executable, mode=%v", info.Mode())
	}

	// Verify desktop launcher & systemd unit.
	desktopBytes, err := os.ReadFile(paths.DesktopFilePath())
	if err != nil || !strings.Contains(string(desktopBytes), "omarchy-shell shell summon airvoice") {
		t.Fatalf("desktop entry invalid: err=%v body=%s", err, desktopBytes)
	}
	unitBytes, err := os.ReadFile(paths.SystemdUnitPath())
	if err != nil || !strings.Contains(string(unitBytes), "ExecStart=/home/user/.local/bin/airvoice daemon") {
		t.Fatalf("systemd unit invalid: err=%v body=%s", err, unitBytes)
	}

	// Seed shell.json bar layout so Status reports BarEnabled=true.
	if err := os.MkdirAll(filepath.Dir(paths.ShellConfigPath()), 0o755); err != nil {
		t.Fatal(err)
	}
	shellCfg, _ := json.Marshal(map[string]any{
		"bar": map[string]any{
			"layout": map[string]any{
				"right": []map[string]string{{"id": PluginID}},
			},
		},
	})
	if err := os.WriteFile(paths.ShellConfigPath(), shellCfg, 0o644); err != nil {
		t.Fatal(err)
	}

	rep := Status(context.Background(), paths, runner)
	if rep.PluginMode != "managed" || rep.PluginVersion != "1.2.3" || !rep.BarEnabled || !rep.DesktopInstalled || !rep.SystemdInstalled || rep.SystemdState != "active" {
		t.Fatalf("unexpected status report: %+v", rep)
	}
	if !strings.Contains(rep.Format(), "installed (managed, v1.2.3)") {
		t.Fatalf("unexpected Format():\n%s", rep.Format())
	}

	// Upgrade should refresh managed install and call try-restart.
	runner.calls = nil
	err = Install(context.Background(), paths, runner, InstallOptions{
		Upgrade:    true,
		BinaryPath: "/home/user/.local/bin/airvoice",
		Version:    "1.2.4",
		Out:        &out,
	})
	if err != nil {
		t.Fatalf("Install(upgrade) error = %v", err)
	}
	if _, ver := IsManagedInstall(paths); ver != "1.2.4" {
		t.Fatalf("version after upgrade = %q, want 1.2.4", ver)
	}
	if !containsCall(runner.calls, "systemctl --user try-restart airvoice.service") {
		t.Fatalf("expected try-restart on upgrade, calls=%v", runner.calls)
	}

	// Uninstall cleans up everything.
	if err := Uninstall(context.Background(), paths, runner, &out); err != nil {
		t.Fatalf("Uninstall() error = %v", err)
	}
	if _, err := os.Lstat(paths.PluginDir()); !os.IsNotExist(err) {
		t.Fatalf("plugin dir still exists after uninstall")
	}
	if _, err := os.Stat(paths.SystemdUnitPath()); !os.IsNotExist(err) {
		t.Fatalf("systemd unit still exists after uninstall")
	}
}

func TestInstallLinkSkipsUpgrade(t *testing.T) {
	withFakeOmarchyAssets(t)

	root := t.TempDir()
	srcDir := filepath.Join(root, "dev-plugin")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "manifest.json"), []byte(`{"id":"airvoice"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	paths := Paths{
		HomeDir:    root,
		ConfigHome: filepath.Join(root, "config"),
		DataHome:   filepath.Join(root, "share"),
	}
	runner := &fakeRunner{bins: map[string]bool{"omarchy-shell": true}}

	if err := Install(context.Background(), paths, runner, InstallOptions{
		LinkDir:   srcDir,
		NoBar:     true,
		NoDesktop: true,
		NoSystemd: true,
	}); err != nil {
		t.Fatalf("Install(--link) error = %v", err)
	}

	rep := Status(context.Background(), paths, runner)
	if rep.PluginMode != "symlink" || rep.PluginTarget != srcDir {
		t.Fatalf("unexpected symlink status: %+v", rep)
	}

	// Upgrade mode must NOT clobber dev symlink.
	runner.calls = nil
	if err := Install(context.Background(), paths, runner, InstallOptions{
		Upgrade: true,
		Version: "2.0.0",
	}); err != nil {
		t.Fatalf("Install(--upgrade on symlink) error = %v", err)
	}
	if len(runner.calls) != 0 {
		t.Fatalf("upgrade should be a no-op for symlinked dev plugin, got calls=%v", runner.calls)
	}
}

func containsCall(calls []string, want string) bool {
	for _, c := range calls {
		if c == want {
			return true
		}
	}
	return false
}

func TestInstallRefusesUnmanaged(t *testing.T) {
	withFakeOmarchyAssets(t)

	root := t.TempDir()
	paths := Paths{
		HomeDir:    root,
		ConfigHome: filepath.Join(root, "config"),
		DataHome:   filepath.Join(root, "share"),
	}
	if err := os.MkdirAll(paths.PluginDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	custom := filepath.Join(paths.PluginDir(), "custom.txt")
	if err := os.WriteFile(custom, []byte("keep-me"), 0o644); err != nil {
		t.Fatal(err)
	}

	runner := &fakeRunner{bins: map[string]bool{"omarchy-shell": true}}
	err := Install(context.Background(), paths, runner, InstallOptions{
		NoBar:     true,
		NoDesktop: true,
		NoSystemd: true,
		Version:   "9.9.9",
	})
	if err == nil {
		t.Fatal("Install() error = nil, want refusal for unmanaged plugin dir")
	}
	if !strings.Contains(err.Error(), "not managed by airvoice") {
		t.Fatalf("Install() error = %v, want unmanaged refusal", err)
	}
	raw, readErr := os.ReadFile(custom)
	if readErr != nil || string(raw) != "keep-me" {
		t.Fatalf("unmanaged plugin contents changed: raw=%q err=%v", raw, readErr)
	}
}
