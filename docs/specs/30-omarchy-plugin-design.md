# 30 — Omarchy Linux Plugin & CLI Daemon Design

## Summary

Provide a native [Omarchy](https://omarchy.org/) Shell (Quickshell) plugin for Airvoice whose entire runtime core lives in the `airvoice` Go CLI (`airvoice daemon`), following the architecture and UI conventions established by `airclipboard/plugins/omarchy`.

## Goals

- Keep all protocol, networking (LAN + E2E Relay), pasting, pairing, firewall detection, and history persistence inside the Go CLI (`airvoice daemon`).
- Build an Omarchy-native `bar-widget` UI in Quickshell QML that tracks active Omarchy theme colors, corner radii, fonts, spacing, and locale live.
- Share `~/.airvoice/settings.json`, `~/.airvoice/instance.lock`, and `~/.airvoice/history.db` cleanly across `airvoice daemon`, foreground `airvoice`, and `desktop`.
- Ship the plugin embedded inside Linux CLI releases (`go:embed`) with `airvoice omarchy install|uninstall|status`, `systemd --user` integration, `airvoice upgrade` auto-refresh, and `website/public/install.sh` auto-setup.

## Non-Goals

- Full-screen Omarchy overlay (`overlay` plugin kind).
- Desktop notifications on incoming text or peer connect.
- Automatic modification of the user's Hyprland config file (`hyprland.conf`).

## Architecture

```
+-------------------------------------------------------------+
|  Omarchy Shell (Quickshell)                                 |
|  plugins/omarchy/                                           |
|   ├── BarWidget.qml (Bar icon + middle-click + IpcHandler)  |
|   ├── Panel.qml (Smart Main / Pair / Settings + Hotkeys)    |
|   ├── DaemonClient.qml + SystemServiceHelper.qml            |
|   └── daemon_bridge.py (stdlib Unix socket HTTP + SSE)      |
+-----------------------------+-------------------------------+
                              | Unix Domain Socket
                              | $XDG_STATE_HOME/airvoice/daemon.sock
+-----------------------------v-------------------------------+
|  airvoice daemon (systemd --user)                           |
|   ├── Local HTTP JSON + SSE control API                     |
|   ├── LAN WebSocket server (/health, /ws, /api/trigger)     |
|   ├── E2E Relay client (off / official / custom)            |
|   ├── Shared SQLite history (~/.airvoice/history.db)        |
|   ├── Native Linux firewall check (UFW / firewalld)         |
|   └── Single-instance lock (~/.airvoice/instance.lock)      |
+-------------------------------------------------------------+
```

## CLI Components

### 1. Shared History Store (`cli/history`)

Move `HistoryStore` from `desktop/history.go` into `cli/history` so `desktop`, `airvoice daemon`, and foreground `airvoice` all share `~/.airvoice/history.db` (`history(id, content, device, created_at)`).

- `desktop/history.go` becomes a thin type-alias wrapper around `cli/history`.
- Incoming text received via LAN or Relay is persisted asynchronously/safely into `history.db` and broadcasts a `history_changed` SSE event in `daemon`.

### 2. Daemon Core (`cli/daemon`)

`airvoice daemon` runs headless as a `systemd --user` service:

- Acquires `~/.airvoice/instance.lock` (`KindDaemon`) to stay mutually exclusive with foreground `airvoice` and `desktop`.
- Loads `~/.airvoice/settings.json` via `config.EnsureToken` (and `config.EnsureRelayKey` when relay mode is active).
- Runs LAN server (default port `7654`, fallback enabled unless explicitly configured) and optional E2E Relay client (`off`, `official`, `custom`) simultaneously, mirroring `desktop/transport.go` device deduplication and `voiceTarget` resolution.
- Watches `~/.airvoice/settings.json` for external token/relayKey rotations (`airvoice token refresh`).
- Listens on `$XDG_STATE_HOME/airvoice/daemon.sock` (fallback `~/.local/state/airvoice/daemon.sock`, override `AIRVOICE_SOCKET`) with `0600` permissions.

#### Unix Socket Control API

| Method & Path         | Purpose                                                                     |
| --------------------- | --------------------------------------------------------------------------- |
| `GET /status`         | Live snapshot: state, mode, port, devices, voice state, settings, firewall  |
| `GET /pairing`        | Pairing QR payload (JSON v1 or v2), copyable URI/link, LAN addr, relay info |
| `GET /history`        | Recent received texts (`?limit=20`, default 20, max 100)                    |
| `DELETE /history`     | Clear all entries in `~/.airvoice/history.db`                               |
| `POST /config`        | Hot-update `port`, `relayMode`, `relayUrl`, `relayAuthKey`, `voiceDevice`   |
| `POST /token/rotate`  | Rotate LAN token + E2E relay key, disconnect clients, reload transports     |
| `POST /trigger`       | Trigger remote mobile voice input (`action`: toggle/start/stop, `device`)   |
| `POST /relay/test`    | Probe a candidate Relay URL + optional AuthKey and return latency/error     |
| `GET /events`         | SSE stream (`status_changed`, `history_changed`, `voice_changed`)           |

#### `airvoice trigger` Integration

`airvoice trigger` checks the local daemon Unix socket first (`POST /trigger`, enabling remote voice trigger even in Relay-only mode without a LAN listener), then falls back to `http://127.0.0.1:<port>/api/trigger`.

### 3. Omarchy CLI Subcommand (`cli/omarchy` & `cli/omarchy_cmd.go`)

- `cli/omarchy/gen_bundle.go` (`//go:generate`) deterministically packs `plugins/omarchy/` (excluding `README.md` and `systemd/`) plus the 256×256 app icon into `cli/omarchy/bundle.zip`.
- `cli/omarchy/assets_linux.go` embeds `bundle.zip` via `//go:embed bundle.zip` (`Supported = true`); `assets_other.go` stubs it out on macOS/Windows (`Supported = false`).
- Subcommands:
  - `airvoice omarchy install [--link <dir>] [--no-bar] [--no-desktop] [--no-systemd]`
  - `airvoice omarchy uninstall`
  - `airvoice omarchy status [--json]`
- Managed install writes `.airvoice-managed` marker JSON (`{"version": "..."}`) so `airvoice upgrade` automatically refreshes CLI-managed installs (and restarts `airvoice.service` via `try-restart`) without touching `--link` dev symlinks.
- `website/public/install.sh` automatically runs `airvoice omarchy install` on Linux when `omarchy-shell` is present and `AIRVOICE_NO_OMARCHY` is unset.

## Omarchy Shell Plugin (`plugins/omarchy/`)

- **Manifest**: `schemaVersion: 1`, `id: "airvoice"`, `kinds: ["bar-widget"]`, `keepLoaded: true`, `entryPoints.barWidget: "BarWidget.qml"`.
- **Bar Widget (`BarWidget.qml` + `AirvoiceIcon.qml`)**:
  - Reflects daemon offline, waiting/unpaired, connected, voice-listening (`Commons.Color.accent`), and error (`Commons.Color.urgent`) states.
  - Left-click toggles Panel; middle-click triggers remote mobile voice (`toggle`).
  - `IpcHandler` (`target: "airvoice"`) exposes `open`, `close`, `show`, `hide`, `toggle`, `trigger`, `startVoice`, `stopVoice`.
- **Panel (`Panel.qml`)**:
  - Follows Omarchy native styling (`Commons.Color.*`, `Style.*`), flat layout, keyboard shortcuts + `?` hotkey tip bar, and bottom `DevStatusBar` (dev branch/commit + Reload button in dev; subtle version in prod).
  - **Smart Main View (`MainView.qml`)**:
    - When daemon is offline: shows offline prompt + Start Daemon button.
    - When no device is connected: renders pairing QR inline (in-process `QRCode.js`) + firewall warning card + recent history (if any) so scanning works with zero extra clicks.
    - When connected: shows connected device cards (LAN/Relay badge, Voice Target badge/switch), one-click Voice Trigger button, firewall warning card, and recent 20 received texts (click to `wl-copy` with copied flash, confirmed Clear action).
  - **Pair View (`PairView.qml`)**: Full pairing QR, LAN/Relay endpoint summary, copy link button, confirmed Rotate Credentials action.
  - **Settings View (`SettingsView.qml`)**:
    - **General tab (`SettingsGeneralTab.qml`)**: `systemd --user` autostart toggle, Restart/Start daemon button, preferred Voice Device selector, copyable Hyprland Lua keybind snippet (`o.bind(...)`), confirmed Clear History button.
    - **Network tab (`SettingsNetworkTab.qml`)**: LAN Port field + Apply, 3-state Relay mode selector (`Off` / `Official` / `Custom`), Custom Relay URL & AuthKey inputs, Relay connectivity Test button, Save action.
- **i18n**: `i18n/en.json` and `i18n/zh-CN.json` via `Commons.Translations`, tracking Omarchy Shell's active language automatically.

## Dev Workflow & CI

- `scripts/omarchy-plugin.sh`: `install`, `install-prod`, `reload [--restart]`, `check` (validates `manifest.json`, `i18n/*.json`, `daemon_bridge.py` AST, plus optional `omarchy-plugin-validate` and `qmllint`).
- `scripts/dev-switch.sh`: `local`, `prod`, `status`, `cli-link`, `cli-prod` mirroring `airclipboard`.
- `mise.toml`: `omarchy:install`, `omarchy:install:prod`, `omarchy:reload`, `omarchy:check`, `dev:local`, `dev:prod`, `dev:status`, `cli:link`, `cli:prod`.
- CI (`.github/workflows/ci.yml`, `.github/workflows/cli-release.yml`, `.github/scripts/detect-ci-changes.mjs`):
  - Track `plugins/omarchy/` changes under `cli` scope.
  - Run `./scripts/omarchy-plugin.sh check`, verify `go generate ./cli/omarchy` produces no diff against committed `bundle.zip`, and run `go test ./cli/...` + Linux cross-compile check.
