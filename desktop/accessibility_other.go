//go:build !darwin

package main

func accessibilitySupported() bool {
	return false
}

func checkAccessibilityTrusted() bool {
	return true
}

func accessibilityBundlePath() string {
	return ""
}

func openAccessibilitySettings() error {
	return nil
}
