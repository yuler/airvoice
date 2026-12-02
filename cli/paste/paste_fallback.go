//go:build !darwin && !linux && !windows

package paste

import (
	"fmt"
)

type fallbackPaster struct{}

func New() (Paster, error) {
	return nil, fmt.Errorf("unsupported platform")
}

func (f *fallbackPaster) Paste(text string) error {
	return fmt.Errorf("paste is not supported on this platform")
}

func (f *fallbackPaster) SendKey(combo KeyCombo) error {
	return fmt.Errorf("key input is not supported on this platform")
}

func (f *fallbackPaster) Name() string {
	return "unsupported"
}
