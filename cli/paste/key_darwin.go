//go:build darwin

package paste

func (d *darwinPaster) SendKey(combo KeyCombo) error {
	script, err := buildDarwinKeyScript(combo)
	if err != nil {
		return err
	}
	if err := runCommand("osascript", "", "-e", script); err != nil {
		return formatDarwinKeystrokeError(err)
	}
	return nil
}
