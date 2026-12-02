//go:build darwin

package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo"
)

const accessibilitySettingsURL = "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility"

var (
	axOnce        sync.Once
	axTrustedFunc func() bool
)

func accessibilitySupported() bool {
	return true
}

// checkAccessibilityTrusted queries macOS AXIsProcessTrusted() via purego
// without requiring cgo.
func checkAccessibilityTrusted() bool {
	axOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&axTrustedFunc, lib, "AXIsProcessTrusted")
	})
	if axTrustedFunc == nil {
		// If ApplicationServices failed to load, avoid trapping the user in a guide.
		return true
	}
	return axTrustedFunc()
}

// accessibilityBundlePath resolves the .app bundle path to drag into macOS
// System Settings → Privacy & Security → Accessibility.
func accessibilityBundlePath() string {
	if exe, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		if bundle := findEnclosingAppBundle(exe); bundle != "" {
			return bundle
		}
		for _, candidate := range defaultAppBundleCandidates() {
			if info, err := os.Stat(candidate); err == nil && info.IsDir() {
				return candidate
			}
		}
		return exe
	}
	for _, candidate := range defaultAppBundleCandidates() {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return ""
}

func findEnclosingAppBundle(path string) string {
	idx := strings.Index(path, ".app/")
	if idx >= 0 {
		return path[:idx+4]
	}
	if strings.HasSuffix(path, ".app") {
		return path
	}
	return ""
}

func defaultAppBundleCandidates() []string {
	out := []string{"/Applications/Airvoice.app"}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		out = append(out, filepath.Join(home, "Applications", "Airvoice.app"))
	}
	return out
}

func openAccessibilitySettings() error {
	return mygo.Shell.OpenExternal(accessibilitySettingsURL)
}
