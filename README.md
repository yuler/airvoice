# Airvoice

Speak on your phone, type on your Mac or Linux PC — via LAN, no cloud.

**Airvoice is a bridge, not a speech engine.** Use dictation on your iOS device; the desktop CLI acts as a server that receives and types the recognized text at your cursor.

<p align="center">
  <video src="https://github.com/user-attachments/assets/2c580fe6-aea6-4b26-8b63-633846a8432b" width="800" controls autoplay muted loop playsinline poster="www/public/intro-poster.jpg"></video>
</p>

---

## Documentation

Explore the detailed documentation to understand the project better:

*   **[Background](docs/background.md)**: Project motivation, comparisons, and core decisions.
*   **[Architecture](docs/architecture.md)**: System design, repository structure, and wire protocol.
*   **[MVP Build Plan](docs/plans/00-mvp-plan.md)**: Detailed step-by-step implementation plan.

---

## Installation

### macOS / Linux

```bash
curl -fsSL https://airvoice.yuler.cc/install.sh | sh
```

This installs the latest release binary to `~/.local/bin` and prints its version. To update later, run `airvoice upgrade` (or `airvoice upgrade --check` to check without installing). Set `AIRVOICE_NO_UPDATE_CHECK=1` to disable the daily background update check when running `airvoice`.

If you previously installed Airvoice with Homebrew, run `brew uninstall airvoice` first, then reinstall with the curl script above. The Homebrew formula is no longer updated, and `airvoice upgrade` may overwrite the binary in the Cellar.

### Windows

Download `airvoice-cli-windows-amd64.exe` from [GitHub Releases](https://github.com/yuler/airvoice/releases), rename to `airvoice.exe`, and add to your PATH.

### Manual Download

Download the binary for your platform from [GitHub Releases](https://github.com/yuler/airvoice/releases):

| Platform | File |
|----------|------|
| macOS (Apple Silicon) | `airvoice-cli-darwin-arm64` |
| macOS (Intel) | `airvoice-cli-darwin-amd64` |
| Linux (ARM64) | `airvoice-cli-linux-arm64` |
| Linux (AMD64) | `airvoice-cli-linux-amd64` |
| Windows | `airvoice-cli-windows-amd64.exe` |

---

## Quick Start

```bash
airvoice
```

The terminal prints the version, a QR code, and the WebSocket URL. Keep it running, install the phone app, and scan the code on the same Wi-Fi. See the [quick start](https://airvoice.yuler.cc/docs/quick-start/) for Android and iOS.

## Development

This project uses [mise](https://mise.jdx.dev/) to pin **Go**, **Swift**, and **gum**, and to run common dev tasks.

### 1. Setup

```bash
mise trust            # first time in this repo
mise install          # install pinned tools
mise run setup        # build CLI + check platform deps
```

### 2. Run the Server

```bash
mise run dev
```

This builds `bin/airvoice` and starts the server, printing a QR code in your terminal.

For an interactive menu (build, test, iOS device, etc.):

```bash
mise run menu
```

### 3. Desktop GUI (Optional)

Install the prebuilt Desktop app on macOS or Linux with the MyGo install script (verifies signature, skips macOS Gatekeeper quarantine, and enables in-app updates):

```bash
curl -fsSL https://github.com/yuler/airvoice/releases/latest/download/install.sh | sh
```

Or download platform installers (`.dmg`, Windows `.exe`, Linux `.deb` / `.rpm` / `.tar.gz`) directly from [GitHub Releases](https://github.com/yuler/airvoice/releases/latest).

For a native GUI instead of CLI (dev / from source):

```bash
mise desktop:dev
```

Or build a production binary:

```bash
mise desktop:build
```

### 4. Connect the iOS Client

**Simulator or Xcode:** open `ios/Airvoice.xcodeproj` and run on a device/simulator.

**Physical device (macOS):**

```bash
mise run ios:device   # gum picker → build → install on USB-connected iPhone
```

Then on the same Wi‑Fi:

1. Run `mise run dev` on your Mac.
2. Open Airvoice on the iPhone and scan the terminal QR code.

### mise tasks

| Task | Description |
|------|-------------|
| `mise run setup` | Install tools, check deps, build CLI |
| `mise run dev` | Build + start server (default) |
| `mise run menu` | Interactive gum menu |
| `mise run build` | Build Go CLI |
| `mise run test` | `go test ./cli/...` |
| `mise run serve` | Alias for `dev` |
| `mise run ios:device` | Build & install on physical iOS device (macOS) |
| `mise bump` | Manually create and push a release Git tag (`vX.Y.Z`) |

Scripts live in `scripts/` (gum UI); `mise.toml` wires them as tasks.

---

## Platform Dependencies

The desktop application simulates keyboard input and interacts with the clipboard. Make sure the dependencies for your platform are met:

### macOS
*   **Accessibility API Permission**: The terminal application running the binary (or the compiled binary itself) requires Accessibility permission.
    *   Go to: *System Settings -> Privacy & Security -> Accessibility*.
    *   Add and enable your terminal application (e.g., Terminal, iTerm2, ghostty) or the compiled binary.

### Linux (X11)
Requires `xclip` for clipboard access and `xdotool` for keyboard emulation:
```bash
sudo apt install xclip xdotool
```

### Linux (Wayland)
Requires `wl-clipboard` for clipboard access. Keystroke injection depends on the compositor:
*   **Hyprland:** uses `hyprctl dispatch sendshortcut` (no `ydotool` required). Install Hyprland / `hyprctl` as usual.
*   **Other Wayland:** needs `ydotool`. Install deps (e.g. `sudo apt install wl-clipboard ydotool`, or on Arch `sudo pacman -S wl-clipboard ydotool`), enable the user service (`ydotool.service` on Arch; some distros name it `ydotoold`), and ensure your user can write `/dev/uinput` (usually via the `input` group). See [Q&A](#qa) if paste fails.

---

## Q&A

### Text arrives on the PC but nothing pastes (Linux Wayland)

Airvoice pastes in two steps: `wl-copy` puts text on the clipboard, then a keystroke injector sends Ctrl+V (Ctrl+Shift+V in terminals on Hyprland). If the phone / Desktop shows success for the text but nothing appears at the cursor, clipboard usually worked and **keystroke injection failed**.

**On Hyprland:** confirm `hyprctl` works (`hyprctl activewindow -j`). Paste does not use `ydotool`.

**On other Wayland compositors:**

**1. Is `ydotoold` running?**

```bash
# Arch / Omarchy
systemctl --user enable --now ydotool.service
systemctl --user status ydotool.service

# Debian / Ubuntu (unit name may be ydotoold)
systemctl --user enable --now ydotoold
```

**2. Can your user open `/dev/uinput`?**

You should be in the `input` group, and the device should be `root:input` mode `660`:

```bash
groups                    # expect: input
ls -l /dev/uinput         # expect: crw-rw---- root input

# If permissions are wrong (common: crw------- root root):
sudo chgrp input /dev/uinput
sudo chmod 660 /dev/uinput
sudo udevadm control --reload-rules
sudo udevadm trigger --name-match=uinput
systemctl --user restart ydotool.service   # or ydotoold
```

**3. Quick verify**

```bash
wl-copy "airvoice-test"
# focus a text field, then:
ydotool key CTRL+v
```

If that pastes, send again from the phone. If keystroke injection still fails, text remains on the clipboard — press Ctrl+V (or Super+V on Omarchy) manually.

### First paste times out, second paste works (Linux Wayland / ydotool)

Applies when using `ydotool` (not Hyprland). Often a cold `ydotool` / `ydotoold` start: the first Ctrl+V hangs past the phone’s ack timeout, while a second send succeeds once the daemon is warm. Keep `ydotool.service` enabled so it is already running before you connect.

---

## License

TBD
