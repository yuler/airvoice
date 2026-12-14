---
title: Architecture
description: System design, repository structure, and wire protocol.
order: 4
---

## System overview

```text
┌────────────────────────────────────────────────────────────┐
│  Mobile clients                                            │
│  Android (Compose) / iOS (SwiftUI)                         │
│  Onboarding → QR Scanner → Home (TextEditor + voice IME) │
│       │                                                    │
│       │  WebSocket / JSON (LAN)                            │
└───────┼────────────────────────────────────────────────────┘
        ▼
┌────────────────────────────────────────────────────────────┐
│  airvoice CLI (Go)                                         │
│  QR pairing │ WS server │ token auth │ paste injection     │
└────────────────────────────────────────────────────────────┘
        ▼
   Focused app on macOS / Linux / Windows (any text field)
```

**Data path:** IME writes into `TextEditor` → mobile auto-send → `{type:"text"}` → Go CLI → clipboard + synthetic Cmd/Ctrl+V → cursor.

## Go packages

| Package | Responsibility |
|---------|----------------|
| `cli` (`main`) | Entry: default server, `settings`, `token refresh`, `version`; wires pairing + server + paste |
| `cli/config` | `~/.airvoice/settings.json` load/save, persistent pairing token |
| `cli/protocol` | Inbound/outbound JSON message types |
| `cli/pairing` | LAN IP, QR payload marshal, terminal QR render |
| `cli/server` | `/health`, `/ws`, token auth, hello/text/ping handlers, single-client hub |
| `cli/paste` | Platform paste: clipboard + synthetic paste key |

## Paste backends

| OS | Detection | Clipboard | Keystroke | Deps |
|----|-----------|-----------|-----------|------|
| macOS | `GOOS=darwin` | `pbcopy` | `osascript` Cmd+V | Accessibility permission |
| Linux X11 | not wayland | `xclip` | `xdotool ctrl+v` | `xclip`, `xdotool` |
| Linux Wayland | `XDG_SESSION_TYPE=wayland` or `WAYLAND_DISPLAY` | `wl-copy` | `ydotool` Ctrl+V scancodes | `wl-clipboard`, `ydotool`, `ydotoold` |
| Windows | `GOOS=windows` | PowerShell `Set-Clipboard` | `WScript.Shell` Ctrl+V | Windows PowerShell 5.x |

## Wire protocol

Transport: **WebSocket**, JSON text frames — direct over LAN by default, or wrapped in an **HKDF-SHA256 + AES-256-GCM** `e2e` envelope over an optional zero-knowledge Relay (see [Relay Mode](/en/docs/relay-mode/)).

### Pairing QR payload

**LAN-only (`v: 1`):**

```json
{ "v": 1, "ws": "ws://192.168.1.42:7654/ws", "token": "uuid" }
```

**Hybrid LAN + Relay (`v: 2`, also encoded as `airvoice://pair?...`):**

```json
{
  "v": 2,
  "mode": "relay",
  "ws": "wss://relay-airvoice.yuler.cc/ws",
  "key": "<43-char base64url 32-byte relayKey>",
  "lanWs": "ws://192.168.1.42:7654/ws",
  "token": "uuid"
}
```

### Client → server

```json
{ "type": "hello", "device": "iPhone", "app": "0.1.0" }
{ "type": "text", "id": "uuid", "content": "你好\n世界", "ts": 1710000000 }
{ "type": "ping" }
```

### Server → client

```json
{ "type": "hello", "host": "my-mac", "version": "0.1.0" }
{ "type": "ack", "id": "uuid", "ok": true }
{ "type": "ack", "id": "uuid", "ok": false, "message": "paste failed: ..." }
{ "type": "pong" }
```

## Dependencies

**Go:** `github.com/gorilla/websocket`, `github.com/google/uuid`, `github.com/mdp/qrterminal/v3`

**Android:** Kotlin, Jetpack Compose, OkHttp, CameraX + ML Kit (QR scan).

**iOS:** SwiftUI, VisionKit (iOS 17+), no third-party WS library.
