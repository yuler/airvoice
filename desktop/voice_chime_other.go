//go:build !darwin && !windows

package main

import (
	"os"
	"os/exec"
)

func playPlatformVoiceChime(kind voiceChimeKind) {
	paplay, err := exec.LookPath("paplay")
	if err != nil {
		return
	}
	sound := "/usr/share/sounds/freedesktop/stereo/message.oga"
	switch kind {
	case voiceChimeStop:
		sound = "/usr/share/sounds/freedesktop/stereo/complete.oga"
	case voiceChimeError:
		sound = "/usr/share/sounds/freedesktop/stereo/dialog-error.oga"
	}
	if _, err := os.Stat(sound); err != nil {
		return
	}
	_ = exec.Command(paplay, sound).Run()
}
