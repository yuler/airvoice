---
title: Platform Dependencies
description: System requirements for each platform.
order: 5
---

## Android

- **Camera permission**: Required for QR code scanning during pairing.
- **Install from APK**: Download from [GitHub Releases](https://github.com/yuler/airvoice/releases/latest). Allow installation from unknown sources if prompted.
- **Accessibility Service (optional)**: Required only if you want PC-triggered remote voice input to tap your third-party IME microphone button automatically.

## Desktop (Linux)

The Desktop app uses MyGo Native UI (GTK 3 only — **no** WebKitGTK required). Install with the one-line script (enables in-app auto-updates):

```bash
curl -fsSL https://github.com/yuler/airvoice/releases/latest/download/install.sh | sh
```

Or download `.deb`, `.rpm`, or `.tar.gz` packages from [GitHub Releases](https://github.com/yuler/airvoice/releases/latest).

On **Omarchy Linux**, installing the CLI automatically sets up the native Omarchy Shell bar widget, `.desktop` launcher, and `systemd --user` background daemon (`airvoice daemon`), which requires `wl-clipboard` and Python 3 (stdlib only).

Clipboard / paste automation still needs the X11 or Wayland tools below when using Desktop, CLI, or Omarchy daemon.

### Firewall (LAN)

Desktop and CLI listen on TCP port `7654` by default (configurable). If a host firewall is enabled, phones on your LAN cannot connect until that port is allowed. Examples:

```bash
# ufw
sudo ufw allow 7654/tcp

# firewalld
sudo firewall-cmd --add-port=7654/tcp --permanent && sudo firewall-cmd --reload
```

Replace `7654` with your configured port. On Linux Desktop and Omarchy Shell, Airvoice shows an in-app tip when UFW or firewalld looks like it is blocking the active port.

## macOS

- **Accessibility API Permission**: The **Airvoice Desktop app** (if using GUI) or the **terminal application** running `airvoice` (if using CLI) requires Accessibility permission.
  - Go to: *System Settings -> Privacy & Security -> Accessibility*.
  - Add and enable **Airvoice** or your terminal application (e.g., Terminal, iTerm2, Ghostty).
  - Run `airvoice doctor` to verify paste permissions from the CLI.

## Linux (X11)

Requires `xclip` for clipboard access and `xdotool` for keyboard emulation:

```bash
sudo apt install xclip xdotool
```

## Linux (Wayland)

Requires `wl-clipboard` for clipboard access. Keystroke injection depends on the compositor:

- **Hyprland:** uses Hyprland's Lua dispatcher (`hyprctl dispatch hl.dsp.send_shortcut(...)`, no `ydotool` required). Terminals get Ctrl+Shift+V.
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
- **Keystroke**: `WScript.Shell` / Win32 SendInput simulates Ctrl+V and shortcut keys (sent to the foreground window)

Ensure the target text field has focus before sending. If keystroke injection fails, text remains on the clipboard — press Ctrl+V manually.
