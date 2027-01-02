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

- **Bar icon**: The Airvoice waveform logo (same geometry as the macOS tray icon). The logo dot shows live state (accent when connected or listening, urgent on error, dim when waiting/offline), the bars pulse when a text arrives and loop while listening. Left-click toggles the panel; middle-click triggers remote phone voice input (`airvoice trigger`).
- **Smart main panel**: Displays pairing QR inline when no phone is connected; switches to connected devices (with voice target selector), one-click remote voice trigger, UFW/firewalld warning banner, and the 5 most recent dictation items (click to `wl-copy`).
- **History window**: Centered overlay (`h` in the panel, or **View all**) with up to 100 items. Keyboard: `↑`/`↓` (or `j`/`k`) select, `Enter` copies and closes, `d`/`Delete` deletes, `/` searches, `Esc` clears the search or closes. Click to copy; confirmed clear-all.
- **Usage statistics**: Dedicated stats sub-screen (`StatsView` / `StatsCharts`) showing 7-day and 30-day dictation trends, hourly distribution, per-device breakdown, and confirmed reset.
- **Pair QR**: In-process QR rendering (`QRCode.js`), copyable pairing link, and confirmed token/relay-key rotation.
- **Settings**: General (language, `systemd --user` autostart, daemon control, preferred voice device, copyable Hyprland keybind snippet, clear history) and Network (LAN port, E2E Relay on/off switch with Official/Custom server, connectivity probe).
- **Language**: follows the Omarchy language by default; pin English or 简体中文 in Settings → General. Stored as `language` in `~/.airvoice/settings.json`.
- **Error notifications**: Failed voice triggers (hotkey, IPC, middle-click, panel) show a transient notification that is not kept in notification history.
- **IPC**: `omarchy-shell -q airvoice <toggle|open|show|close|hide|trigger|startVoice|stopVoice|history>`.
