---
title: Architecture
description: System design, repository structure, and wire protocol.
order: 4
---

## System overview

Airvoice supports two transport modes: **LAN-only** (default, zero outbound internet traffic) and **Dual-Mode (LAN + E2E Relay)** for cross-LAN, cellular, or isolated Wi-Fi networks.

```text
┌─────────────────────────────────────────────────────────────────────────┐
│  Mobile Clients: Android (Compose) / iOS (SwiftUI)                      │
│  QR / Link / Deep Link -> Multi-Host Home (TextEditor + Shortcut Bar)   │
│  Voice IME + PC-Triggered Remote Voice | LAN-first -> Relay fallback    │
└───────────────┬─────────────────────────────────────────┬───────────────┘
                │                                         │
                │ Direct WS / JSON (LAN)                  │ WSS + E2E ciphertext
                │                                         ▼
                │                          ┌──────────────────────────────┐
                │                          │ airvoice-relay (zero-know.)  │
                │                          │ forwards opaque e2e frames   │
                │                          │ enforces quotas & slot auth  │
                │                          └──────────────┬───────────────┘
                │                                         │ WSS + E2E ciphertext
                ▼                                         ▼
┌─────────────────────────────────────────────────────────────────────────┐
│  Host: airvoice CLI / daemon (Go)  |  Desktop GUI (MyGo Native UI)      │
│  Local WS server (multi-client) + Optional outbound E2E Relay client    │
│  Omarchy Shell plugin (Unix socket + SSE) | SQLite history & stats      │
│  Token / relayKey auth | QR & airvoice://pair link | Paste & Key inject │
└────────────────────────────────────┬────────────────────────────────────┘
                                     ▼
            Focused app on macOS / Linux / Windows (any text field)
```

**Data path:**
- **Phone → PC:** Voice IME writes into `TextEditor` → mobile auto-send (or shortcut bar key press) → `{type:"text"}` / `{type:"key"}` → Go Host → clipboard + synthetic Cmd/Ctrl+V (or synthetic keystroke) → cursor, logged to `~/.airvoice/history.db`.
- **PC → Phone:** Global hotkey, `airvoice trigger`, `POST /api/trigger`, or Omarchy bar/panel action → `{type:"voice_trigger"}` → phone activates dictation and replies with `{type:"voice_ack"}`.

## Go packages

| Package              | Responsibility                                                                                                  |
| :------------------- | :-------------------------------------------------------------------------------------------------------------- |
| `cli` (`main`)       | Entry: LAN server, `--relay`/`--relay-url` dual mode, `daemon`, `omarchy`, `trigger`, `stats`, `history`, `settings`, `token`, `doctor`, `upgrade` |
| `cli/config`         | `~/.airvoice/settings.json` persistence, 3-state `relayMode`, dual credential rotation & file watcher           |
| `cli/daemon`         | Background daemon exposing Unix socket HTTP + SSE API (`/status`, `/pairing`, `/history`, `/stats`, `/config`, `/trigger`, `/events`) |
| `cli/e2e`            | HKDF-SHA256 subkey derivation, AES-256-GCM `Envelope` seal/open with AAD, `SessionGuard` anti-replay            |
| `cli/firewall`       | Linux UFW / `firewalld` detection to warn when the LAN port is blocked                                          |
| `cli/history`        | SQLite (`~/.airvoice/history.db`) dictation log and usage statistics storage                                    |
| `cli/instance`       | Single-instance lock and active port discovery for local CLI subcommands                                        |
| `cli/notify`         | Transient desktop notifications for background events and trigger errors                                        |
| `cli/omarchy`        | Embedded `plugins/omarchy/` bundle and installer for Omarchy Shell + `systemd --user`                           |
| `cli/pairing`        | LAN IP detection, `v: 1` & hybrid `v: 2` QR payloads (with `id`/`name`), `airvoice://pair?...` URI, terminal QR |
| `cli/paste`          | Platform paste & synthetic shortcut key backends (macOS, Linux X11/Wayland, Windows)                            |
| `cli/protocol`       | Application JSON messages (`hello`, `text`, `key`, `voice_trigger`, `voice_ack`, `ack`, `ping`, `pong`)         |
| `cli/relayclient`    | Host outbound E2E WebSocket relay client with voice trigger dispatch and backoff reconnect                      |
| `cli/server`         | Local `/health`, `/ws`, and `POST /api/trigger` server, token auth, multi-client hub (up to 16 clients)         |
| `cli/upgrade`        | GitHub Releases self-updater and daily background update check                                                  |
| `relay`              | Zero-knowledge room hub (`SHA-256(auth)` slot ownership), in-memory quota limiter, `/stats` & `/admin`          |
| `cmd/airvoice-relay` | Standalone relay server binary entrypoint                                                                       |

## Paste backends

| OS            | Detection                                       | Clipboard                  | Keystroke                                           | Deps                                 |
| :------------ | :---------------------------------------------- | :------------------------- | :-------------------------------------------------- | :----------------------------------- |
| macOS         | `GOOS=darwin`                                   | `pbcopy`                   | `osascript` / CGEvent Cmd+V & shortcuts             | Accessibility permission             |
| Linux X11     | not Wayland                                     | `xclip`                    | `xdotool`                                           | `xclip`, `xdotool`                   |
| Linux Wayland | `XDG_SESSION_TYPE=wayland` or `WAYLAND_DISPLAY` | `wl-copy`                  | `hyprctl dispatch hl.dsp.send_shortcut` / `ydotool` | `wl-clipboard`, `ydotool` (non-Hypr) |
| Windows       | `GOOS=windows`                                  | PowerShell `Set-Clipboard` | `WScript.Shell` / Win32 SendInput                   | Windows PowerShell 5.x               |

## Wire protocol

Transport: **WebSocket**, JSON text frames — direct over LAN by default, or wrapped in an **HKDF-SHA256 + AES-256-GCM** `e2e` envelope over an optional zero-knowledge Relay (see [Relay Mode](/en/docs/relay-mode/)).

### Pairing QR payload

**LAN-only (`v: 1`):**

```json
{ "v": 1, "ws": "ws://192.168.1.42:7654/ws", "token": "uuid", "id": "host-id", "name": "my-mac" }
```

**Hybrid LAN + Relay (`v: 2`, also encoded as `airvoice://pair?...`):**

```json
{
  "v": 2,
  "mode": "relay",
  "ws": "wss://relay-airvoice.yuler.cc/ws",
  "key": "<43-char base64url 32-byte relayKey>",
  "auth": "<optional self-hosted relay auth key>",
  "lanWs": "ws://192.168.1.42:7654/ws",
  "token": "uuid",
  "id": "host-id",
  "name": "my-mac"
}
```

### Client → server

```json
{ "type": "hello", "device": "iPhone", "app": "0.6.42", "capabilities": ["key", "voice_trigger"], "ts": 1710000000 }
{ "type": "text", "id": "uuid", "content": "你好\n世界", "ts": 1710000000 }
{ "type": "key", "id": "uuid", "key": "enter", "modifiers": ["cmd"], "ts": 1710000000 }
{ "type": "voice_ack", "id": "uuid", "ok": true, "state": "listening" }
{ "type": "ping" }
```

### Server → client

```json
{ "type": "hello", "host": "my-mac", "version": "0.6.42", "os": "darwin", "capabilities": ["key", "voice_trigger"], "ts": 1710000000 }
{ "type": "voice_trigger", "id": "uuid", "action": "toggle", "ts": 1710000000 }
{ "type": "ack", "id": "uuid", "ok": true }
{ "type": "ack", "id": "uuid", "ok": false, "code": "accessibility_permission", "message": "paste failed: ..." }
{ "type": "pong" }
```

## Dependencies

**Go:** `github.com/gorilla/websocket`, `github.com/google/uuid`, `github.com/mdp/qrterminal/v3`, `github.com/egoist/mygo`, `github.com/ebitengine/purego`, `modernc.org/sqlite`, `rsc.io/qr`.

**Android:** Kotlin, Jetpack Compose, OkHttp, CameraX + ML Kit (QR scan), JCA (`javax.crypto`), AccessibilityService (remote voice).

**iOS:** SwiftUI, CryptoKit, VisionKit (iOS 17+), NWPathMonitor, no third-party WS library.
