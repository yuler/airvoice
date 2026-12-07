package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/yuler/airvoice/cli/upgrade"
)

func TestParseCLIVersionOutput(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"airvoice 0.6.17\n", "0.6.17"},
		{"airvoice v0.6.17\r\n", "0.6.17"},
		{"Airvoice 0.6.14", "0.6.14"},
		{"v0.6.12\n", "0.6.12"},
		{"airvoice dev\n", "dev"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := parseCLIVersionOutput(tc.in); got != tc.want {
			t.Errorf("parseCLIVersionOutput(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestSyncInstalledCLI_SkipsNonReleaseDesktopVersion(t *testing.T) {
	tmpHome := t.TempDir()
	cliPath := filepath.Join(tmpHome, ".local", "bin", "airvoice")
	if err := os.MkdirAll(filepath.Dir(cliPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cliPath, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	called := false
	for _, ver := range []string{"", "0.0.0", "dev", "invalid"} {
		res := syncInstalledCLI(context.Background(), ver, cliSyncDeps{
			goos:     "linux",
			homeDir:  func() (string, error) { return tmpHome, nil },
			selfPath: func() (string, error) { return "/opt/Airvoice.AppImage", nil },
			lookPath: func(string) (string, error) { return cliPath, nil },
			stat:     os.Stat,
			readVersion: func(context.Context, string) (string, error) {
				return "airvoice 0.6.13\n", nil
			},
			runUpgrade: func(context.Context, upgrade.Options) error {
				called = true
				t.Fatal("runUpgrade should not be called for non-release desktop versions")
				return nil
			},
		})
		if res.Status != cliSyncSkipped {
			t.Fatalf("version %q: status = %q, want %q", ver, res.Status, cliSyncSkipped)
		}
		if res.Reason != "non-release desktop version" {
			t.Fatalf("version %q: reason = %q, want %q", ver, res.Reason, "non-release desktop version")
		}
	}
	if called {
		t.Fatal("runUpgrade should not be called for non-release desktop versions")
	}
}

func TestSyncInstalledCLI_SkipsWhenCLINotInstalled(t *testing.T) {
	tmpHome := t.TempDir()
	res := syncInstalledCLI(context.Background(), "0.6.17", cliSyncDeps{
		goos:     "linux",
		homeDir:  func() (string, error) { return tmpHome, nil },
		selfPath: func() (string, error) { return "/opt/airvoice-desktop", nil },
		lookPath: func(string) (string, error) { return "", errors.New("not found") },
		stat:     func(string) (os.FileInfo, error) { return nil, os.ErrNotExist },
		runUpgrade: func(context.Context, upgrade.Options) error {
			t.Fatal("runUpgrade should not be called when CLI is missing")
			return nil
		},
	})
	if res.Status != cliSyncSkipped {
		t.Fatalf("status = %q, want %q", res.Status, cliSyncSkipped)
	}
}

func TestSyncInstalledCLI_UpgradesOlderCLIInHomeLocalBin(t *testing.T) {
	tmpHome := t.TempDir()
	cliPath := filepath.Join(tmpHome, ".local", "bin", "airvoice")
	if err := os.MkdirAll(filepath.Dir(cliPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cliPath, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	var gotOpts upgrade.Options
	res := syncInstalledCLI(context.Background(), "0.6.17", cliSyncDeps{
		goos:     "linux",
		homeDir:  func() (string, error) { return tmpHome, nil },
		selfPath: func() (string, error) { return "/opt/Airvoice.AppImage", nil },
		lookPath: func(string) (string, error) { return "", errors.New("not on GUI PATH") },
		stat:     os.Stat,
		readVersion: func(_ context.Context, path string) (string, error) {
			if path != cliPath {
				t.Fatalf("readVersion path = %q, want %q", path, cliPath)
			}
			return "airvoice 0.6.13\n", nil
		},
		runUpgrade: func(_ context.Context, opts upgrade.Options) error {
			gotOpts = opts
			return nil
		},
	})

	if res.Status != cliSyncUpdated {
		t.Fatalf("status = %q, want %q (err=%v, reason=%s)", res.Status, cliSyncUpdated, res.Err, res.Reason)
	}
	if res.FromVersion != "0.6.13" || res.ToVersion != "0.6.17" || res.CLIPath != cliPath {
		t.Fatalf("unexpected result: %+v", res)
	}
	if gotOpts.CurrentVersion != "0.6.13" || gotOpts.TargetVersion != "0.6.17" || gotOpts.ExecPath != cliPath {
		t.Fatalf("unexpected upgrade options: %+v", gotOpts)
	}
}

func TestSyncInstalledCLI_SkipsUpToDateOrDevCLI(t *testing.T) {
	tmpHome := t.TempDir()
	cliPath := filepath.Join(tmpHome, ".local", "bin", "airvoice")
	if err := os.MkdirAll(filepath.Dir(cliPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cliPath, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name       string
		cliOut     string
		wantStatus cliSyncStatus
	}{
		{"same version", "airvoice 0.6.17\n", cliSyncUpToDate},
		{"newer cli", "airvoice 0.7.0\n", cliSyncUpToDate},
		{"dev cli", "airvoice dev\n", cliSyncSkipped},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := syncInstalledCLI(context.Background(), "0.6.17", cliSyncDeps{
				goos:     "linux",
				homeDir:  func() (string, error) { return tmpHome, nil },
				selfPath: func() (string, error) { return "/opt/Airvoice.AppImage", nil },
				lookPath: func(string) (string, error) { return cliPath, nil },
				stat:     os.Stat,
				readVersion: func(context.Context, string) (string, error) {
					return tc.cliOut, nil
				},
				runUpgrade: func(context.Context, upgrade.Options) error {
					t.Fatal("runUpgrade should not be called")
					return nil
				},
			})
			if res.Status != tc.wantStatus {
				t.Fatalf("status = %q, want %q", res.Status, tc.wantStatus)
			}
		})
	}
}

func TestSyncInstalledCLI_IgnoresSelfBinary(t *testing.T) {
	tmpDir := t.TempDir()
	selfBin := filepath.Join(tmpDir, "airvoice")
	if err := os.WriteFile(selfBin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	res := syncInstalledCLI(context.Background(), "0.6.17", cliSyncDeps{
		goos:     "linux",
		homeDir:  func() (string, error) { return tmpDir, nil },
		selfPath: func() (string, error) { return selfBin, nil },
		lookPath: func(string) (string, error) { return selfBin, nil },
		stat: func(p string) (os.FileInfo, error) {
			if p == selfBin {
				return os.Stat(p)
			}
			return nil, os.ErrNotExist
		},
		runUpgrade: func(context.Context, upgrade.Options) error {
			t.Fatal("runUpgrade must never overwrite the running desktop executable")
			return nil
		},
	})
	if res.Status != cliSyncSkipped {
		t.Fatalf("status = %q, want %q", res.Status, cliSyncSkipped)
	}
}

func TestSyncInstalledCLI_ReturnsFailedOnUpgradeError(t *testing.T) {
	tmpHome := t.TempDir()
	cliPath := filepath.Join(tmpHome, ".local", "bin", "airvoice")
	if err := os.MkdirAll(filepath.Dir(cliPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cliPath, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	wantErr := errors.New("permission denied")
	res := syncInstalledCLI(context.Background(), "0.6.17", cliSyncDeps{
		goos:        "linux",
		homeDir:     func() (string, error) { return tmpHome, nil },
		selfPath:    func() (string, error) { return "/opt/Airvoice.AppImage", nil },
		lookPath:    func(string) (string, error) { return cliPath, nil },
		stat:        os.Stat,
		readVersion: func(context.Context, string) (string, error) { return "airvoice 0.6.13\n", nil },
		runUpgrade:  func(context.Context, upgrade.Options) error { return wantErr },
	})
	if res.Status != cliSyncFailed || !errors.Is(res.Err, wantErr) {
		t.Fatalf("got %+v, want failed with %v", res, wantErr)
	}
}
