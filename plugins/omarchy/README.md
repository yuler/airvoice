# Airvoice Omarchy Shell Plugin

Native [Omarchy](https://omarchy.org/) Shell (Quickshell) `bar-widget` plugin for `airvoice`. All transport, E2E relay, pasting, firewall detection, and SQLite history logic run inside the `airvoice daemon` CLI process.

## Prerequisites

- `airvoice` CLI installed on `PATH` (e.g. `~/.local/bin/airvoice`)
- `wl-clipboard` (`wl-copy`)
- Python 3 (standard library only, used by `daemon_bridge.py` for Unix socket HTTP + SSE)

## Install

### Recommended (via `airvoice` CLI)

Installing `airvoice` on Omarchy Linux via `curl -fsSL https://airvoice.yuler.cc/install.sh | sh` automatically installs the Omarchy plugin, bar widget, `.desktop` app launcher, and `systemd --user` daemon (set `AIRVOICE_NO_OMARCHY=1` to skip).

Manage the integration at any time:

```bash
airvoice omarchy install     # Install plugin, enable bar widget, add .desktop launcher, enable systemd daemon
airvoice omarchy status      # Inspect plugin, bar widget, launcher, and daemon status
airvoice omarchy uninstall   # Remove plugin, bar widget, launcher, and systemd service
```

Open the Airvoice panel from the bar icon, from the **Apps** launcher (`Super + Space` → `Airvoice`), or via `omarchy-shell shell summon airvoice`.

### Local development

```bash
mise run dev:local    # Build dev CLI + link local plugin, restart systemd daemon, rescan Omarchy Shell
mise run dev:status   # Show whether CLI, daemon, and plugin are running dev or prod
mise run dev:prod     # Restore production CLI + install latest production plugin, restart daemon, rescan
```

Individual tasks:

- CLI only: `mise run cli:link` / `mise run cli:prod`
- Plugin only: `mise run omarchy:install` / `mise run omarchy:install:prod` / `mise run omarchy:reload` / `mise run omarchy:check`

## Features

- **Bar icon**: Reflects live connection state (connected, waiting, voice listening, error, offline). Left-click toggles the panel; middle-click triggers remote phone voice input (`airvoice trigger`).
- **Smart main panel**: Displays pairing QR inline when no phone is connected; switches to connected devices (with voice target selector), one-click remote voice trigger, UFW/firewalld warning banner, and recent 20 shared dictation items (click to `wl-copy`).
- **Pair QR**: In-process QR rendering (`QRCode.js`), copyable pairing link, and confirmed token/relay-key rotation.
- **Settings**: General (`systemd --user` autostart, daemon control, preferred voice device, copyable Hyprland keybind snippet, clear history) and Network (LAN port, Off/Official/Custom E2E Relay, connectivity probe).
- **IPC**: `omarchy-shell -q airvoice <toggle|open|close|trigger|startVoice|stopVoice>`.
