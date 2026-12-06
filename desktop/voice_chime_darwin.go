//go:build darwin

package main

import (
	"os"
	"os/exec"
)

func playPlatformVoiceChime(kind voiceChimeKind) {
	sound := "/System/Library/Sounds/Tink.aiff"
	switch kind {
	case voiceChimeStop:
		sound = "/System/Library/Sounds/Pop.aiff"
	case voiceChimeError:
		sound = "/System/Library/Sounds/Basso.aiff"
	}
	if _, err := os.Stat(sound); err != nil {
		return
	}
	cmd := exec.Command("afplay", "-v", "0.4", sound)
	_ = cmd.Run()
}
