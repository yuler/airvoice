# Architecture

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
- **Phone → PC (text & shortcuts):** Voice IME writes into `TextEditor` → mobile auto-send (or shortcut bar key press) → `{type:"text"}` / `{type:"key"}` (plaintext on LAN, or AES-256-GCM encrypted `e2e` envelope over Relay) → Go Host → clipboard + synthetic Cmd/Ctrl+V (or synthetic keystroke) → cursor, recorded in `~/.airvoice/history.db`.
- **PC → Phone (remote voice trigger):** Global hotkey, `airvoice trigger`, `POST /api/trigger`, or Omarchy bar/panel action → `{type:"voice_trigger"}` → phone activates dictation and replies with `{type:"voice_ack"}`.

## Repository layout

```text
airvoice/
├── README.md
├── AGENTS.md
├── DESIGN.md
├── go.mod
├── mise.toml
├── cli/
│   ├── main.go               # default server (--relay, --relay-url), settings, token, upgrade, history
│   ├── daemon_cmd.go         # `airvoice daemon` entrypoint
│   ├── omarchy_cmd.go        # `airvoice omarchy install|status|uninstall`
│   ├── stats_cmd.go          # `airvoice stats` CLI usage statistics
│   ├── trigger.go            # `airvoice trigger [toggle|start|stop]`
│   ├── version.go            # build version & channel formatting
│   ├── config/               # ~/.airvoice/settings.json (token, relayKey, relayMode, port, language)
│   ├── daemon/               # background daemon, Unix socket HTTP + SSE API, systemd --user unit
│   ├── e2e/                  # HKDF-SHA256 key derivation, AES-256-GCM envelope, SessionGuard
│   ├── firewall/             # Linux UFW / firewalld port accessibility detection
│   ├── history/              # SQLite history.db persistence & aggregated usage_stats
│   ├── instance/             # single-instance lock & active port discovery
│   ├── notify/               # desktop notifications (e.g. voice trigger errors)
│   ├── omarchy/              # embedded Omarchy Shell plugin bundle & installer
│   ├── pairing/              # LAN IP detection, v1/v2 QR payload (with host id/name), airvoice://pair URI
│   ├── paste/                # platform paste & synthetic key backends (macOS, Linux X11/Wayland, Windows)
│   ├── protocol/             # JSON message structs (hello, text, key, voice_trigger, voice_ack, ack, ping, pong)
│   ├── relayclient/          # host outbound E2E WebSocket relay client with backoff reconnect & voice trigger
│   ├── server/               # local LAN HTTP/WS server (/health, /ws, POST /api/trigger), multi-client hub
│   └── upgrade/              # GitHub Release self-updater & daily background update check
├── desktop/                  # MyGo Native UI desktop app (QR, 3-state Relay, global voice hotkey, tray, history, stats)
├── plugins/omarchy/          # Native Omarchy Shell (Quickshell) bar-widget plugin (panel, history, stats, settings)
├── relay/                    # Zero-knowledge relay hub, memory rate/daily limiter, HTTP/WS server & /stats /admin
├── cmd/airvoice-relay/       # Standalone relay server binary entrypoint
├── deploy/relay/             # Dockerfile, docker-compose.yml, Caddyfile for self-hosting
├── ios/                      # SwiftUI iOS client (CryptoKit E2E, NWPathMonitor, VisionKit QR, NativeSpeechController)
├── android/                  # Kotlin + Jetpack Compose Android client (JCA E2E, ConnectivityManager, AccessibilityService)
├── website/                  # Astro + React documentation & download site (zh / en / ja)
├── intro-video/              # Remotion launch/intro video composition (live-played in website hero)
├── scripts/                  # Dev, build, XcodeGen, release, and deploy helper scripts
├── prototypes/               # Throwaway UI/interaction prototypes
└── docs/                     # Architecture, background, ops notes, specs, and implementation plans
```

## Go packages

| Package              | Responsibility                                                                                                  |
| :------------------- | :-------------------------------------------------------------------------------------------------------------- |
| `cli` (`main`)       | Entry: LAN server, `--relay`/`--relay-url` dual mode, `daemon`, `omarchy`, `trigger`, `stats`, `history`, `settings`, `token`, `doctor`, `upgrade` |
| `cli/config`         | `~/.airvoice/settings.json` persistence, 3-state `relayMode`, dual credential rotation & file watcher           |
| `cli/daemon`         | Background service exposing Unix socket HTTP + SSE API (`/status`, `/pairing`, `/history`, `/stats`, `/config`, `/trigger`, `/events`) |
| `cli/e2e`            | HKDF-SHA256 subkey derivation, AES-256-GCM `Envelope` seal/open with AAD, `SessionGuard` anti-replay            |
| `cli/firewall`       | UFW / `firewalld` detection to warn when the LAN port is blocked on Linux                                       |
| `cli/history`        | SQLite (`~/.airvoice/history.db`) dictation log and usage statistics storage                                    |
| `cli/instance`       | Single-instance lock file and running-port discovery for local CLI subcommands (`trigger`, etc.)                |
| `cli/notify`         | Transient desktop notifications for background events and trigger errors                                        |
| `cli/omarchy`        | Embedded `plugins/omarchy/` assets and installer for Omarchy Shell + `systemd --user`                           |
| `cli/pairing`        | LAN IP selection, `v: 1` & hybrid `v: 2` QR payloads (with `id`/`name`), `airvoice://pair?...` URI, terminal QR |
| `cli/paste`          | Cross-platform clipboard paste + synthetic Cmd/Ctrl+V and custom shortcut keystroke injection                   |
| `cli/protocol`       | Application JSON messages (`hello`, `text`, `key`, `voice_trigger`, `voice_ack`, `ack`, `ping`, `pong`)         |
| `cli/relayclient`    | Host outbound WebSocket relay client, header auth, E2E wrap/unwrap, voice trigger dispatch, backoff reconnect   |
| `cli/server`         | Local LAN `/health`, `/ws`, and `POST /api/trigger` server, token auth, multi-client hub (up to 16 clients)     |
| `cli/upgrade`        | Release check and atomic self-upgrade from GitHub Releases                                                      |
| `relay`              | Zero-knowledge room hub (`SHA-256(auth)` slot ownership), in-memory quota limiter, WS server, `/stats` & `/admin` |
| `cmd/airvoice-relay` | Standalone relay server CLI with env/flag configuration and graceful shutdown                                   |

### Paste backends

| OS            | Detection                                       | Clipboard                  | Keystroke                                              | Deps                                 |
| :------------ | :---------------------------------------------- | :------------------------- | :----------------------------------------------------- | :----------------------------------- |
| macOS         | `GOOS=darwin`                                   | `pbcopy`                   | `osascript` / CGEvent Cmd+V & shortcuts                | Accessibility permission             |
| Linux X11     | not Wayland                                     | `xclip`                    | `xdotool`                                              | `xclip`, `xdotool`                   |
| Linux Wayland | `XDG_SESSION_TYPE=wayland` or `WAYLAND_DISPLAY` | `wl-copy`                  | `hyprctl dispatch hl.dsp.send_shortcut` / `ydotool`    | `wl-clipboard`, `ydotool` (non-Hypr) |
| Windows       | `GOOS=windows`                                  | PowerShell `Set-Clipboard` | `WScript.Shell` / Win32 SendInput                      | Windows PowerShell 5.x               |

## Mobile architecture (iOS & Android)

| Component          | iOS (`ios/Airvoice/`)                     | Android (`android/app/`)                       | Responsibility                                                                |
| :----------------- | :---------------------------------------- | :--------------------------------------------- | :---------------------------------------------------------------------------- |
| Pairing & hosts    | `Models/PairingPayload.swift`, `PairedHost.swift`, `PairingStore.swift` | `models/PairingPayload.kt`, `ui/HostSwitcherMenu.kt` | Parse `v: 1`/`v: 2`/`airvoice://pair`, manage multiple paired hosts & switcher |
| E2E crypto         | `Services/RelayCrypto.swift`              | `services/RelayCrypto.kt`                      | `CryptoKit` / `javax.crypto` HKDF-SHA256 + AES-256-GCM + replay guard         |
| Transport manager  | `Services/ConnectionManager.swift`        | `services/ConnectionManager.kt`                | LAN-first connect, Relay fallback, Wi-Fi probe & switch-back                  |
| Credential storage | `Services/KeychainTokenStore.swift`       | `services/StorageManager.kt` (`TokenCipher`)   | Persist paired hosts (LAN + Relay channels & encrypted secrets)               |
| Auto-send          | `Services/AutoSendController.swift`       | `services/AutoSendController.kt`               | 1.5 s idle debounce, keyboard-dismiss send, dedup, in-flight lock             |
| Shortcut bar       | `Models/ShortcutKey.swift`, `Services/ShortcutStore.swift` | `models/ShortcutKey.kt`, `services/ShortcutStore.kt` | Customizable keyboard accessory bar sending `{type:"key"}` combos & Split Send |
| Remote voice       | `ViewModels/HomeViewModel+RemoteVoice.swift`, `Services/NativeSpeechController.swift` | `services/RemoteVoiceController.kt`, `AirvoiceAccessibilityService.kt`, `VoiceCalibrationStore.kt` | Handle PC-initiated `voice_trigger` and return `voice_ack`                    |
| Usage stats        | `Services/UsageStatsStore.swift`          | `services/UsageStatsStore.kt`                  | Track local dictation history counts and trends                               |
| App updates        | App Store / TestFlight                    | `services/AppUpdate.kt`                        | In-app release check and APK update flow on Android                           |

## Wire protocol

### Pairing payloads & deep links

**LAN-only (`v: 1`):**

```json
{ "v": 1, "ws": "ws://192.168.1.42:7654/ws", "token": "uuid", "id": "host-id", "name": "my-mac" }
```

**Hybrid LAN + Relay (`v: 2`):**

```json
{
  "v": 2,
  "mode": "relay",
  "ws": "wss://relay-airvoice.yuler.cc/ws",
  "key": "<43-char base64url raw 32-byte relayKey>",
  "auth": "<optional self-hosted relay auth key>",
  "lanWs": "ws://192.168.1.42:7654/ws",
  "token": "<optional LAN pairing token>",
  "id": "host-id",
  "name": "my-mac"
}
```

`id` and `name` are optional host-identity metadata used by mobile clients for multi-host pairing and deduplication.

**Copyable / Deep Link URI:**

```text
airvoice://pair?v=2&mode=relay&ws=wss%3A%2F%2Frelay-airvoice.yuler.cc%2Fws&key=<base64url>[&auth=<urlencoded>][&lanWs=<urlencoded>&token=<urlencoded>][&id=<hostId>&name=<urlencoded>]
```

Mobile clients accept QR codes, clipboard paste, and `airvoice://pair?...` OS deep links. When both LAN and Relay channels are present, mobile attempts LAN first (~1.5–2s timeout) and falls back to Relay automatically. While connected over Relay, returning to Wi-Fi triggers a background LAN probe when idle and switches back to LAN seamlessly.

### Application messages

Sent as plaintext JSON over LAN, or wrapped inside an encrypted `e2e` envelope over Relay:

```json
// Client -> Host
{ "type": "hello", "device": "iPhone", "app": "0.6.42", "capabilities": ["key", "voice_trigger"], "ts": 1710000000 }
{ "type": "text", "id": "uuid", "content": "你好\n世界", "ts": 1710000000 }
{ "type": "key", "id": "uuid", "key": "enter", "modifiers": ["cmd"], "ts": 1710000000 }
{ "type": "voice_ack", "id": "uuid", "ok": true, "state": "listening" }
{ "type": "voice_ack", "id": "uuid", "ok": false, "code": "app_not_in_foreground", "message": "..." }
{ "type": "ping" }

// Host -> Client
{ "type": "hello", "host": "my-mac", "version": "0.6.42", "os": "darwin", "capabilities": ["key", "voice_trigger"], "ts": 1710000000 }
{ "type": "voice_trigger", "id": "uuid", "action": "toggle", "ts": 1710000000 }
{ "type": "ack", "id": "uuid", "ok": true }
{ "type": "ack", "id": "uuid", "ok": false, "code": "accessibility_permission", "message": "paste failed: ..." }
{ "type": "pong" }
```

- `voice_trigger.action` accepts `"toggle"` (default), `"start"`, or `"stop"`; `voice_ack.state` reports `"listening"` or `"stopped"`.
- Structured `ack.code` values: `accessibility_permission`, `queue_full`, `paster_unavailable`, `invalid_key`.
- Structured `voice_ack.code` values: `app_not_in_foreground`, `accessibility_disabled`, `not_calibrated`, `permission_denied`, `speech_unavailable`, `unsupported`, `no_capable_device`, `timeout`.

### Relay HTTP endpoints & control frames

- `GET /health` → `200 ok`
- `GET /stats` → coarse anonymous in-memory counters (disable with `AIRVOICE_RELAY_PUBLIC_STATS=false`)
- `GET /admin` and `GET /admin/stats` → built-in observability dashboard & JSON metrics (enabled when `AIRVOICE_RELAY_ADMIN_TOKEN` is set)
- `GET /ws` → WebSocket upgrade with header-only auth (never query strings, preventing log leaks):
  - `X-Airvoice-Room`: derived `roomId` (22-char base64url)
  - `X-Airvoice-Role`: `host` or `client`
  - `X-Airvoice-Auth`: derived `hostAuth` or `clientAuth`
  - `Authorization`: `Bearer <relayAuthKey>` (when server enables `--auth-key`)
- Relay emits only `{"type":"peer_status","online":true|false}` and `{"type":"error","code":"...","message":"..."}` (`peer_offline`, `message_too_large`, `rate_limited`, `quota_exceeded`, `room_limit_reached`), forwarding all `e2e` frames verbatim without inspection.

## Security model

### LAN mode

- Pairing `token` is persisted in `~/.airvoice/settings.json` (`0600`); rotating it disconnects active clients.
- Local hub supports multiple paired mobile devices concurrently (default cap: 16 connections) with zero outbound internet traffic.

### E2E Relay mode

Relay mode uses a 32-byte random master secret (`relayKey`) with **HKDF-SHA256** (RFC 5869, `salt = nil`) and **AES-256-GCM** using only platform-native crypto (`crypto/hkdf` + `crypto/aes` in Go, `CryptoKit` on iOS, `javax.crypto` on Android):

| Derived Value | `info` String                 | Length | Sent to Relay? | Purpose                                 |
| :------------ | :---------------------------- | :----- | :------------- | :-------------------------------------- |
| `roomId`      | `airvoice-relay-room-v1`      | 16 B   | Yes (b64url)   | Opaque room routing identifier          |
| `hostAuth`    | `airvoice-relay-host-auth-v1` | 32 B   | Yes (b64url)   | Binds Host slot (`SHA-256(auth)`)       |
| `clientAuth`  | `airvoice-relay-client-v1`    | 32 B   | Yes (b64url)   | Binds Client slot (`SHA-256(auth)`)     |
| `keyC2H`      | `airvoice-e2e-c2h-v1`         | 32 B   | **Never**      | AES-256-GCM key for Phone → Host frames |
| `keyH2C`      | `airvoice-e2e-h2c-v1`         | 32 B   | **Never**      | AES-256-GCM key for Host → Phone frames |

- **Wire envelope**: `{"type":"e2e","v":1,"sid":"<8B b64url>","seq":1,"iv":"<12B b64url>","ct":"<ciphertext||tag>"}` with AAD `airvoice-e2e-v1|<dir>|<roomId>|<sid>|<seq>`.
- **Replay protection**: Each connection mints a fresh `sid` starting at `seq = 1`, which MUST carry a valid `hello` with `ts` within ±5 minutes before any `text` or `key` frame is accepted. Subsequent frames enforce strictly monotonic `seq`; retired `sid`s are rejected via a bounded ring of 256 entries.
- **Transport validation**: Public relay hosts require `wss://`; `ws://` is only permitted on local/private/Tailscale hosts while still enforcing mandatory E2E encryption.
- **Credential rotation**: `airvoice token refresh` (or Desktop / Omarchy Refresh) rotates both `token` and `relayKey` simultaneously and disconnects active sessions.
