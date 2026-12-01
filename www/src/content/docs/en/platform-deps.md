---
title: Platform Dependencies
description: System requirements for each platform.
order: 5
---

## Android

- **Camera permission**: Required for QR code scanning during pairing.
- **Install from APK**: Download from [GitHub Releases](https://github.com/yuler/airvoice/releases/latest). Allow installation from unknown sources if prompted.

## Desktop (Linux)

The Desktop app uses MyGo Native UI (GTK 3 only — **no** WebKitGTK required). Install with the one-line script (enables in-app auto-updates):

```bash
curl -fsSL https://github.com/yuler/airvoice/releases/latest/download/install.sh | sh
```

Or download `.deb`, `.rpm`, or `.tar.gz` packages from [GitHub Releases](https://github.com/yuler/airvoice/releases/latest).

Clipboard / paste automation still needs the X11 or Wayland tools below when using Desktop or CLI.

### Firewall (LAN)

Desktop and CLI listen on TCP port `7654` by default (configurable). If a host firewall is enabled, phones on your LAN cannot connect until that port is allowed. Examples:

```bash
# ufw
sudo ufw allow 7654/tcp

# firewalld
sudo firewall-cmd --add-port=7654/tcp --permanent && sudo firewall-cmd --reload
```

Replace `7654` with your configured port. On Linux Desktop, Airvoice shows an in-app tip when UFW or firewalld looks like it is blocking the active port.

## macOS

- **Accessibility API Permission**: The terminal application running the binary requires Accessibility permission.
  - Go to: *System Settings -> Privacy & Security -> Accessibility*.
  - Add and enable your terminal application (e.g., Terminal, iTerm2, ghostty).

## Linux (X11)

Requires `xclip` for clipboard access and `xdotool` for keyboard emulation:

```bash
sudo apt install xclip xdotool
```

## Linux (Wayland)

Requires `wl-clipboard` for clipboard access. Keystroke injection depends on the compositor:

- **Hyprland:** uses `hyprctl dispatch sendshortcut` (no `ydotool`). Terminals get Ctrl+Shift+V.
- **Other Wayland:** needs `ydotool`:

```bash
sudo apt install wl-clipboard ydotool
```

Ensure the `ydotoold` / `ydotool` user service is enabled and running:

```bash
systemctl --user enable --now ydotoold
# Arch / Omarchy often use:
# systemctl --user enable --now ydotool.service
```

## Windows

Requires Windows PowerShell 5.x (built-in `powershell`):

- **Clipboard**: `Set-Clipboard` (via PowerShell)
- **Keystroke**: `WScript.Shell` SendKeys simulates Ctrl+V (sent to the foreground window)

Ensure the target text field has focus before sending. If keystroke injection fails, text remains on the clipboard — press Ctrl+V manually.

Current status: **experimental, untested**. Contributions welcome.
