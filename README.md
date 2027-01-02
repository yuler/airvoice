# Airvoice

Speak on your phone, type on your Mac, Linux, or Windows PC — via LAN by default, with optional end-to-end encrypted cross-LAN Relay.

**Airvoice is a bridge, not a speech engine.** Use dictation on your iOS or Android device; the desktop app or CLI receives and types the recognized text at your cursor.

<p align="center">
  <a href="https://airvoice.yuler.cc">▶ Watch the intro on airvoice.yuler.cc</a>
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

This installs the latest release binary to `~/.local/bin` and prints its version. On **Omarchy Linux** (when `omarchy-shell` is detected), it also installs the native Omarchy Shell bar widget, app launcher, and `systemd --user` background daemon (`airvoice daemon`) automatically (set `AIRVOICE_NO_OMARCHY=1` to skip). To update later, run `airvoice upgrade` (or `airvoice upgrade --check` to check without installing). Set `AIRVOICE_NO_UPDATE_CHECK=1` to disable the daily background update check when running `airvoice`.

### Omarchy Linux Plugin

The native Omarchy Shell (`Quickshell`) bar widget is bundled inside the Linux `airvoice` CLI and runs entirely against `airvoice daemon`:

```bash
airvoice omarchy install     # Install plugin, bar widget, .desktop launcher, and systemd --user daemon
airvoice omarchy status      # Inspect plugin, bar widget, launcher, and daemon status
airvoice omarchy uninstall   # Remove plugin, bar widget, launcher, and systemd service
```

See [plugins/omarchy/README.md](plugins/omarchy/README.md) for local development (`mise run dev:local` / `dev:prod`) and IPC commands.

If you previously installed Airvoice with Homebrew, run `brew uninstall airvoice` first, then reinstall with the curl script above. The Homebrew formula is no longer updated, and `airvoice upgrade` may overwrite the binary in the Cellar.

### Windows

Download `airvoice-cli-windows-amd64.exe` from [GitHub Releases](https://github.com/yuler/airvoice/releases), rename to `airvoice.exe`, and add to your PATH.

### Manual Download

Download the binary for your platform from [GitHub Releases](https://github.com/yuler/airvoice/releases):

| Platform              | File                                                        |
| :-------------------- | :---------------------------------------------------------- |
| macOS (Apple Silicon) | `airvoice-cli-darwin-arm64`                                 |
| macOS (Intel)         | `airvoice-cli-darwin-amd64`                                 |
| Linux (ARM64)         | `airvoice-cli-linux-arm64`                                  |
| Linux (AMD64)         | `airvoice-cli-linux-amd64`                                  |
| Windows               | `airvoice-cli-windows-amd64.exe`                            |
| Relay Server (Linux)  | `airvoice-relay-linux-amd64` / `airvoice-relay-linux-arm64` |

---

## Quick Start

```bash
airvoice
```

The terminal prints the version, a QR code, and the WebSocket URL. Keep it running, install the phone app, and scan the code on the same Wi-Fi. See the [quick start](https://airvoice.yuler.cc/docs/quick-start/) for Android and iOS.

### CLI Commands

| Command                            | Description                                                                   |
| :--------------------------------- | :---------------------------------------------------------------------------- |
| `airvoice [--port N]`              | Start the LAN server (default); add `--relay` or `--relay-url` for dual mode  |
| `airvoice daemon`                  | Run as a background daemon with Unix socket API + SSE (used by Omarchy Shell) |
| `airvoice trigger [toggle\|start\|stop]` | Trigger remote voice input on a connected phone from the PC             |
| `airvoice stats`                   | Print dictation usage statistics from `~/.airvoice/history.db`                |
| `airvoice history [status\|clear]` | Inspect or clear local SQLite dictation history                               |
| `airvoice settings`                | Inspect current settings (`~/.airvoice/settings.json`)                        |
| `airvoice token refresh`           | Rotate LAN `token` and E2E `relayKey`, disconnecting active sessions          |
| `airvoice omarchy <cmd>`           | Manage the Omarchy Shell plugin (`install`, `status`, `uninstall`)            |
| `airvoice doctor`                  | Check platform paste permissions and dependencies                             |
| `airvoice upgrade [--check]`       | Check for or install the latest CLI release                                   |
| `airvoice version`                 | Print the installed version                                                   |

## Cross-LAN Relay Mode

LAN mode is the default and makes **zero outbound internet requests**. When your phone and PC are on different networks (cellular 4G/5G, guest/corporate Wi-Fi with client isolation, or remote hosts), enable opt-in **Relay Mode** for dual-mode LAN + Relay connectivity.

### CLI

```bash
# LAN + Official demo relay (tryouts only; prefer self-hosting)
airvoice --relay

# LAN + Custom self-hosted relay (recommended)
airvoice --relay-url wss://relay.example.com/ws --relay-auth-key <secret>
```

Bare `airvoice` always starts LAN-only. With `--relay` or `--relay-url`, Airvoice runs the local LAN server and outbound E2E relay client concurrently, printing a hybrid `v: 2` QR code and a copyable `airvoice://pair?...` link. Your phone tries LAN first and falls back to Relay automatically, switching back to LAN when you return to the same Wi-Fi.

### Desktop GUI

In Desktop **Settings**, choose between three Relay states:

| Mode       | Behavior                                                                                           |
| :--------- | :------------------------------------------------------------------------------------------------- |
| `Off`      | LAN-only (default). Zero outbound internet traffic.                                                |
| `Official` | Demo relay at `wss://relay-airvoice.yuler.cc/ws` (temporary convenience; no reliability guarantee). |
| `Custom`   | Recommended: your own relay URL with optional Bearer auth key and deploy snippet.                  |

### Official Demo Relay & E2E Privacy

- **Endpoint**: `wss://relay-airvoice.yuler.cc/ws` — demo / temporary convenience only; **no availability or reliability guarantee**. Prefer self-hosting for daily use.
- **Zero-knowledge E2E**: All messages are encrypted end-to-end with **HKDF-SHA256 + AES-256-GCM** using a 32-byte `relayKey` that never leaves your devices. The relay only forwards opaque ciphertext frames and never sees plaintext text or encryption keys.
- **Fair-use quotas** (in-memory, zero message logging): 16 KiB max frame, 30 msg/min (burst 10), 1,000 msg/day per room/IP, 5 rooms/IP, 15m orphan / 2h idle timeout.
- Rotate both `token` and `relayKey` at any time with `airvoice token refresh` (or the Desktop Refresh button).

### Self-Hosting the Relay (Recommended)

Deploy your own zero-knowledge relay in one command with Docker Compose (`deploy/relay/`):

```bash
git clone https://github.com/yuler/airvoice.git && cd airvoice/deploy/relay
docker compose up -d
# Or include built-in Caddy auto-HTTPS:
# RELAY_DOMAIN=relay.example.com docker compose --profile caddy up -d
```

Or run a prebuilt `airvoice-relay-linux-{amd64,arm64}` binary from [GitHub Releases](https://github.com/yuler/airvoice/releases/latest). See the [Relay Mode guide](https://airvoice.yuler.cc/docs/relay-mode/) for full environment variable and auth configuration.

- **Traffic observability (in-memory, zero-knowledge)**: `GET /stats` exposes coarse anonymous counters (`AIRVOICE_RELAY_PUBLIC_STATS=false` to disable); set `AIRVOICE_RELAY_ADMIN_TOKEN` to enable the built-in `/admin` dashboard and `/admin/stats` JSON endpoint.

## Development

This project uses [mise](https://mise.jdx.dev/) to pin **Go**, **Node.js**, **gum**, **Swift** / **XcodeGen** (macOS), **greenlight**, and **codex**, and to run common dev tasks.

### 1. Setup

```bash
mise trust            # first time in this repo
mise install          # install pinned tools
mise run setup        # install tools, check platform deps, generate projects
```

### 2. Run the CLI Server

```bash
mise run cli:dev
```

This builds `bin/airvoice` and starts the server, printing a QR code in your terminal.

### 3. Desktop GUI (Optional)

Install the prebuilt Desktop app on macOS or Linux with the MyGo install script (verifies signature, skips macOS Gatekeeper quarantine, and enables in-app updates):

```bash
curl -fsSL https://github.com/yuler/airvoice/releases/latest/download/install.sh | sh
```

Or download platform installers (`.dmg`, Windows `.exe`, Linux `.deb` / `.rpm` / `.tar.gz`) directly from [GitHub Releases](https://github.com/yuler/airvoice/releases/latest).

For a native GUI instead of CLI (dev / from source):

```bash
mise run desktop:dev
```

Or build a local binary:

```bash
mise run desktop:build
```

### 4. Mobile Clients (iOS & Android)

**iOS (macOS + Xcode):** open `ios/Airvoice.xcodeproj` (generated via `./scripts/ios-xcodegen.sh`), or install directly on a USB-connected iPhone:

```bash
mise run ios:device   # gum picker → build → install on USB-connected iPhone
```

**Android:**

```bash
mise run android:build     # Build debug APK
mise run android:install   # Build and install debug APK on connected device
mise run android:serve     # Serve debug APK over LAN for phone download
```

Then on the same Wi‑Fi:

1. Run `mise run cli:dev` (or `mise run desktop:dev`) on your PC.
2. Open Airvoice on your phone and scan the QR code.

### mise tasks

| Task                        | Description                                                           |
| :-------------------------- | :-------------------------------------------------------------------- |
| `mise run setup`            | Install tools and check platform dependencies                         |
| `mise run cli:dev`          | Build and run `bin/airvoice`                                          |
| `mise run cli:build`        | Build Go CLI to `bin/airvoice`                                        |
| `mise run cli:test`         | Run Go CLI unit tests (`go test ./cli/...`)                           |
| `mise run desktop:dev`      | Run MyGo Desktop GUI with live reload                                 |
| `mise run desktop:build`    | Build MyGo Desktop GUI for current platform                           |
| `mise run desktop:test`     | Run Desktop unit tests (`go test ./desktop/...`)                      |
| `mise run ios:dev`          | Generate Xcode project and build for iOS Simulator                    |
| `mise run ios:device`       | Build & install on physical iOS device (macOS)                        |
| `mise run android:build`    | Build Android debug APK                                               |
| `mise run android:test`     | Run Android unit tests                                                |
| `mise run website:dev`      | Start Astro website dev server                                        |
| `mise run website:build`    | Build static website                                                  |
| `mise run intro:studio`     | Preview the Remotion intro video in Studio                            |
| `mise run dev:local`        | Switch CLI + Omarchy plugin to local dev worktree (Linux)             |
| `mise run dev:prod`         | Restore production CLI + Omarchy plugin (Linux)                       |
| `mise run dev:status`       | Show whether CLI, daemon, and Omarchy plugin are running dev or prod  |
| `mise run doctor`           | Check platform paste permissions                                      |
| `mise bump`                 | Manually create and push a release Git tag (`vX.Y.Z`)                 |

Scripts live in `scripts/`; `mise.toml` wires them as tasks.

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
*   **Hyprland:** uses Hyprland's Lua dispatcher (`hyprctl dispatch hl.dsp.send_shortcut(...)`, no `ydotool` required). Install Hyprland / `hyprctl` as usual.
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
