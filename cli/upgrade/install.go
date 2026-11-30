package upgrade

import (
	"fmt"
	"path/filepath"
)

// UpgradeCommand is the recommended command to upgrade an existing CLI install.
const UpgradeCommand = "airvoice upgrade"

// AssetName returns the GitHub Release asset filename for the given platform.
func AssetName(goos, goarch string) (string, error) {
	switch goos {
	case "darwin", "linux":
		switch goarch {
		case "arm64", "amd64":
			return fmt.Sprintf("airvoice-cli-%s-%s", goos, goarch), nil
		}
	case "windows":
		if goarch == "amd64" {
			return "airvoice-cli-windows-amd64.exe", nil
		}
	}
	return "", fmt.Errorf("unsupported platform %s/%s", goos, goarch)
}

// ResolveExecutablePath follows symlinks when possible, falling back to execPath.
func ResolveExecutablePath(execPath string) string {
	if execPath == "" {
		return ""
	}
	resolved, err := filepath.EvalSymlinks(execPath)
	if err != nil {
		return execPath
	}
	return resolved
}
