//go:build windows

package main

import "syscall"

const (
	mbOK           = 0x00000000
	mbIconHand     = 0x00000010
	mbIconAsterisk = 0x00000040
)

var (
	voiceUser32DLL  = syscall.NewLazyDLL("user32.dll")
	procMessageBeep = voiceUser32DLL.NewProc("MessageBeep")
)

func playPlatformVoiceChime(kind voiceChimeKind) {
	uType := uintptr(mbIconAsterisk)
	switch kind {
	case voiceChimeStop:
		uType = uintptr(mbOK)
	case voiceChimeError:
		uType = uintptr(mbIconHand)
	}
	_, _, _ = procMessageBeep.Call(uType)
}
