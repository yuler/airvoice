//go:build windows

package paste

import (
	"fmt"
	"syscall"
	"unsafe"
)

const (
	winInputKeyboard      = 1
	winKeyEventFExtended  = 0x0001
	winKeyEventFKeyUp     = 0x0002
)

// winKeybdInput matches Win32 KEYBDINPUT.
type winKeybdInput struct {
	wVk         uint16
	wScan       uint16
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

// winInputUnion pads KEYBDINPUT to the size of MOUSEINPUT (largest union arm).
type winInputUnion struct {
	ki  winKeybdInput
	pad [8]byte
}

// winInput matches Win32 INPUT (40 bytes on 64-bit, 28 bytes on 32-bit).
type winInput struct {
	inputType uint32
	union     winInputUnion
}

var (
	user32DLL      = syscall.NewLazyDLL("user32.dll")
	procSendInput  = user32DLL.NewProc("SendInput")
	sendWinInputs  = sendWinInputsSyscall
)

func sendWinInputsSyscall(inputs []winInput) error {
	if len(inputs) == 0 {
		return nil
	}
	ret, _, err := procSendInput.Call(
		uintptr(len(inputs)),
		uintptr(unsafe.Pointer(&inputs[0])),
		unsafe.Sizeof(inputs[0]),
	)
	if ret != uintptr(len(inputs)) {
		if err != nil && err != syscall.Errno(0) {
			return fmt.Errorf("SendInput failed (sent %d/%d): %w", ret, len(inputs), err)
		}
		return fmt.Errorf("SendInput failed (sent %d/%d)", ret, len(inputs))
	}
	return nil
}

func (w *windowsPaster) SendKey(combo KeyCombo) error {
	events, err := buildWindowsKeyEvents(combo)
	if err != nil {
		return err
	}
	inputs := make([]winInput, 0, len(events))
	for _, ev := range events {
		var flags uint32
		if ev.Extended {
			flags |= winKeyEventFExtended
		}
		if ev.KeyUp {
			flags |= winKeyEventFKeyUp
		}
		inputs = append(inputs, winInput{
			inputType: winInputKeyboard,
			union: winInputUnion{
				ki: winKeybdInput{
					wVk:     ev.VK,
					dwFlags: flags,
				},
			},
		})
	}
	return sendWinInputs(inputs)
}
