//go:build linux

package paste

func (x *x11Paster) SendKey(combo KeyCombo) error {
	arg, err := buildXdotoolKeyArg(combo)
	if err != nil {
		return err
	}
	return runCommand("xdotool", "", "key", "--clearmodifiers", arg)
}

func (w *waylandPaster) SendKey(combo KeyCombo) error {
	if isHyprland() {
		luaExpr, err := buildHyprlandKeyLua(combo)
		if err != nil {
			return err
		}
		return runCommand("hyprctl", "", "dispatch", luaExpr)
	}

	args, err := buildYdotoolKeyArgs(combo)
	if err != nil {
		return err
	}
	var extraEnv []string
	if sock := resolveYdotoolSocket(); sock != "" {
		extraEnv = []string{"YDOTOOL_SOCKET=" + sock}
	}
	return runCommandWithEnv(extraEnv, "ydotool", "", args...)
}
