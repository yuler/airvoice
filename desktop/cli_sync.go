package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/yuler/airvoice/cli/upgrade"
)

const (
	cliVersionProbeTimeout = 3 * time.Second
	cliAutoSyncTimeout     = 60 * time.Second
)

type cliSyncStatus string

const (
	cliSyncSkipped  cliSyncStatus = "skipped"
	cliSyncUpToDate cliSyncStatus = "up_to_date"
	cliSyncUpdated  cliSyncStatus = "updated"
	cliSyncFailed   cliSyncStatus = "failed"
)

type cliSyncResult struct {
	Status      cliSyncStatus
	CLIPath     string
	FromVersion string
	ToVersion   string
	Reason      string
	Err         error
}

type cliSyncDeps struct {
	goos        string
	homeDir     func() (string, error)
	getenv      func(string) string
	selfPath    func() (string, error)
	lookPath    func(string) (string, error)
	stat        func(string) (os.FileInfo, error)
	readVersion func(ctx context.Context, cliPath string) (string, error)
	runUpgrade  func(ctx context.Context, opts upgrade.Options) error
	logf        func(string)
}

func (d cliSyncDeps) withDefaults() cliSyncDeps {
	if d.goos == "" {
		d.goos = runtime.GOOS
	}
	if d.homeDir == nil {
		d.homeDir = os.UserHomeDir
	}
	if d.getenv == nil {
		d.getenv = os.Getenv
	}
	if d.selfPath == nil {
		d.selfPath = os.Executable
	}
	if d.lookPath == nil {
		d.lookPath = exec.LookPath
	}
	if d.stat == nil {
		d.stat = os.Stat
	}
	if d.readVersion == nil {
		d.readVersion = probeCLIVersion
	}
	if d.runUpgrade == nil {
		d.runUpgrade = upgrade.Run
	}
	return d
}

// syncInstalledCLIForDesktop checks whether an installed `airvoice` CLI is
// older than the running Desktop release and upgrades it in the background so
// CLI commands (such as `airvoice trigger`) stay in sync after Desktop updates.
func syncInstalledCLIForDesktop(parent context.Context, appVersion string, emitLog func(string)) {
	ctx, cancel := context.WithTimeout(parent, cliAutoSyncTimeout)
	defer cancel()

	res := syncInstalledCLI(ctx, appVersion, cliSyncDeps{logf: emitLog})
	switch res.Status {
	case cliSyncUpdated:
		msg := fmt.Sprintf("[airvoice] Auto-updated CLI: v%s -> v%s (%s)", res.FromVersion, res.ToVersion, res.CLIPath)
		log.Print(msg)
		if emitLog != nil {
			emitLog(msg)
		}
	case cliSyncFailed:
		msg := fmt.Sprintf("[airvoice] CLI auto-update failed (%s): %v", res.CLIPath, res.Err)
		log.Print(msg)
		if emitLog != nil {
			emitLog(msg)
		}
	}
}

func syncInstalledCLI(ctx context.Context, appVersion string, deps cliSyncDeps) cliSyncResult {
	deps = deps.withDefaults()

	targetVersion, ok := isSyncableReleaseVersion(appVersion)
	if !ok {
		return cliSyncResult{Status: cliSyncSkipped, Reason: "non-release desktop version"}
	}

	cliPath := findInstalledCLI(deps)
	if cliPath == "" {
		return cliSyncResult{Status: cliSyncSkipped, Reason: "cli not installed"}
	}

	rawVersion, err := deps.readVersion(ctx, cliPath)
	if err != nil {
		return cliSyncResult{
			Status:  cliSyncSkipped,
			CLIPath: cliPath,
			Reason:  "failed to probe cli version",
			Err:     err,
		}
	}

	cliVersion := parseCLIVersionOutput(rawVersion)
	if _, ok := isSyncableReleaseVersion(cliVersion); !ok {
		return cliSyncResult{
			Status:      cliSyncSkipped,
			CLIPath:     cliPath,
			FromVersion: cliVersion,
			ToVersion:   targetVersion,
			Reason:      "non-release cli version",
		}
	}

	if !upgrade.IsNewer(cliVersion, targetVersion) {
		return cliSyncResult{
			Status:      cliSyncUpToDate,
			CLIPath:     cliPath,
			FromVersion: cliVersion,
			ToVersion:   targetVersion,
		}
	}

	var out bytes.Buffer
	err = deps.runUpgrade(ctx, upgrade.Options{
		CurrentVersion: cliVersion,
		TargetVersion:  targetVersion,
		ExecPath:       cliPath,
		Out:            &out,
	})
	if err != nil {
		return cliSyncResult{
			Status:      cliSyncFailed,
			CLIPath:     cliPath,
			FromVersion: cliVersion,
			ToVersion:   targetVersion,
			Err:         err,
		}
	}

	return cliSyncResult{
		Status:      cliSyncUpdated,
		CLIPath:     cliPath,
		FromVersion: cliVersion,
		ToVersion:   targetVersion,
	}
}

func isSyncableReleaseVersion(raw string) (string, bool) {
	v, err := upgrade.Parse(raw)
	if err != nil || v == (upgrade.Semver{}) {
		return "", false
	}
	return upgrade.Normalize(raw), true
}

func parseCLIVersionOutput(out string) string {
	line := strings.TrimSpace(out)
	if idx := strings.IndexAny(line, "\r\n"); idx >= 0 {
		line = strings.TrimSpace(line[:idx])
	}
	if len(line) >= len("airvoice ") && strings.EqualFold(line[:len("airvoice ")], "airvoice ") {
		line = strings.TrimSpace(line[len("airvoice "):])
	}
	return upgrade.Normalize(line)
}

func findInstalledCLI(deps cliSyncDeps) string {
	binName := "airvoice"
	if deps.goos == "windows" {
		binName = "airvoice.exe"
	}

	selfExec := ""
	if deps.selfPath != nil {
		if p, err := deps.selfPath(); err == nil {
			selfExec = p
		}
	}

	candidates := make([]string, 0, 5)
	addCandidate := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" {
			return
		}
		cleaned := filepath.Clean(p)
		for _, existing := range candidates {
			if existing == cleaned {
				return
			}
		}
		candidates = append(candidates, cleaned)
	}

	if found, err := deps.lookPath(binName); err == nil {
		addCandidate(found)
	}

	home, _ := deps.homeDir()
	if deps.goos == "windows" {
		if localAppData := strings.TrimSpace(deps.getenv("LOCALAPPDATA")); localAppData != "" {
			addCandidate(filepath.Join(localAppData, "airvoice", binName))
		}
		if home != "" {
			addCandidate(filepath.Join(home, ".local", "bin", binName))
		}
	} else {
		if home != "" {
			addCandidate(filepath.Join(home, ".local", "bin", binName))
		}
		addCandidate("/usr/local/bin/" + binName)
		if deps.goos == "darwin" {
			addCandidate("/opt/homebrew/bin/" + binName)
		}
	}

	for _, candidate := range candidates {
		info, err := deps.stat(candidate)
		if err != nil || info.IsDir() {
			continue
		}
		if deps.goos != "windows" && info.Mode()&0111 == 0 {
			continue
		}
		if sameExecutable(candidate, selfExec, deps.stat) {
			continue
		}
		return candidate
	}
	return ""
}

func sameExecutable(a, b string, statFn func(string) (os.FileInfo, error)) bool {
	if a == "" || b == "" {
		return false
	}
	if filepath.Clean(a) == filepath.Clean(b) {
		return true
	}
	infoA, errA := statFn(a)
	infoB, errB := statFn(b)
	if errA == nil && errB == nil && os.SameFile(infoA, infoB) {
		return true
	}
	return false
}

func probeCLIVersion(ctx context.Context, cliPath string) (string, error) {
	probeCtx, cancel := context.WithTimeout(ctx, cliVersionProbeTimeout)
	defer cancel()
	out, err := exec.CommandContext(probeCtx, cliPath, "version").Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}
