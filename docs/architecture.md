# Architecture

## System overview

Airvoice supports two transport modes: **LAN-only** (default, zero outbound internet traffic) and **Dual-Mode (LAN + E2E Relay)** for cross-LAN, cellular, or isolated Wi-Fi networks.

```text
┌─────────────────────────────────────────────────────────────────────────┐
│  Mobile Clients: Android (Compose) / iOS (SwiftUI)                      │
│  Onboarding -> QR / Link / Deep Link -> Home (TextEditor + Voice IME)   │
│  Transport: LAN-first (~1.5-2s) -> Relay fallback -> Wi-Fi switch-back  │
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
│  Host: airvoice CLI (Go)  |  Desktop GUI (MyGo Native UI)               │
│  Local WS server (always on) + Optional outbound E2E Relay client       │
│  Token / relayKey auth | QR & airvoice://pair link | Paste injection    │
└────────────────────────────────────┬────────────────────────────────────┘
                                     ▼
            Focused app on macOS / Linux / Windows (any text field)
```

**Data path:** Voice IME writes into `TextEditor` → mobile auto-send → `{type:"text"}` (plaintext on LAN, or AES-256-GCM encrypted `e2e` envelope over Relay) → Go Host → clipboard + synthetic Cmd/Ctrl+V → cursor.

## Repository layout

```text
airvoice/
├── README.md
├── AGENTS.md
├── go.mod
├── cli/
│   ├── main.go               # default server (--relay, --relay-url), settings, token, upgrade
│   ├── config/               # ~/.airvoice/settings.json (token, relayKey, relayMode, port)
│   ├── e2e/                  # HKDF-SHA256 key derivation, AES-256-GCM envelope, SessionGuard
│   ├── pairing/              # LAN IP detection, v1/v2 QR payload, airvoice://pair URI
│   ├── paste/                # platform paste backends (macOS, Linux X11/Wayland, Windows)
│   ├── protocol/             # JSON message structs (hello, text, ack, ping, pong)
│   ├── relayclient/          # host outbound E2E WebSocket relay client with backoff reconnect
│   └── server/               # local LAN HTTP/WS server (/health, /ws)
├── desktop/                  # MyGo Native UI desktop app (QR, 3-state Relay settings, tray, history)
├── relay/                    # Zero-knowledge relay hub, memory rate/daily limiter, HTTP/WS server
├── cmd/airvoice-relay/       # Standalone relay server binary entrypoint
├── deploy/relay/             # Dockerfile, docker-compose.yml, Caddyfile for self-hosting
├── ios/                      # SwiftUI iOS client (CryptoKit E2E, NWPathMonitor, VisionKit QR)
├── android/                  # Kotlin + Jetpack Compose Android client (JCA E2E, ConnectivityManager)
├── website/                      # Astro + React documentation & download site (zh / en / ja)
└── docs/                     # Architecture, background, specs, and implementation plans
```

## Go packages

| Package            | Responsibility                                                                                       |
| :----------------- | :--------------------------------------------------------------------------------------------------- |
| `cli` (`main`)     | Entry: LAN server, `--relay` / `--relay-url` dual mode, `settings`, `token refresh`, `upgrade`       |
| `cli/config`       | `~/.airvoice/settings.json` persistence, 3-state `relayMode`, dual credential rotation & watcher     |
| `cli/e2e`          | HKDF-SHA256 subkey derivation, AES-256-GCM `Envelope` seal/open with AAD, `SessionGuard` anti-replay |
| `cli/pairing`      | LAN IP selection, `v: 1` & hybrid `v: 2` QR payloads, `airvoice://pair?...` URI builder, terminal QR |
| `cli/protocol`     | Inbound/outbound application JSON messages (`hello`, `text`, `ack`, `ping`, `pong`)                  |
| `cli/relayclient`  | Host outbound WebSocket relay client, header auth, E2E wrap/unwrap, exponential-backoff reconnect    |
| `cli/server`       | Local LAN `/health` and `/ws` server, token auth, single-client hub                                  |
| `cli/paste`        | Cross-platform paste: clipboard write + synthetic Cmd/Ctrl+V keystroke                               |
| `relay`            | Zero-knowledge room hub (`SHA-256(auth)` slot ownership), in-memory quota limiter, WS server         |
| `cmd/airvoice-relay` | Standalone relay server CLI with env/flag configuration and graceful shutdown                      |

### Paste backends

| OS            | Detection                                        | Clipboard                 | Keystroke                        | Deps                                  |
| :------------ | :----------------------------------------------- | :------------------------ | :------------------------------- | :------------------------------------ |
| macOS         | `GOOS=darwin`                                    | `pbcopy`                  | `osascript` Cmd+V                | Accessibility permission              |
| Linux X11     | not Wayland                                      | `xclip`                   | `xdotool ctrl+v`                 | `xclip`, `xdotool`                    |
| Linux Wayland | `XDG_SESSION_TYPE=wayland` or `WAYLAND_DISPLAY`  | `wl-copy`                 | `hyprctl` (Hyprland) / `ydotool` | `wl-clipboard`, `ydotool` (non-Hypr)  |
| Windows       | `GOOS=windows`                                   | PowerShell `Set-Clipboard` | `WScript.Shell` Ctrl+V          | Windows PowerShell 5.x                |

## Mobile architecture (iOS & Android)

| Component          | iOS (`ios/Airvoice/`)               | Android (`android/app/`)                  | Responsibility                                                     |
| :----------------- | :---------------------------------- | :---------------------------------------- | :----------------------------------------------------------------- |
| Pairing model      | `Models/PairingPayload.swift`       | `models/PairingPayload.kt`                | Parse `v: 1`, hybrid `v: 2`, and `airvoice://pair?...` URIs        |
| E2E crypto         | `Services/RelayCrypto.swift`        | `services/RelayCrypto.kt`                 | `CryptoKit` / `javax.crypto` HKDF-SHA256 + AES-256-GCM + replay    |
| Transport manager  | `Services/ConnectionManager.swift`  | `services/ConnectionManager.kt`           | LAN-first connect, Relay fallback, Wi-Fi probe & switch-back       |
| Credential storage | `Services/KeychainTokenStore.swift` | `services/StorageManager.kt` (`TokenCipher`) | Persist `PairedHost` (LAN + Relay channels & encrypted secrets) |
| Auto-send          | `Services/AutoSendController.swift` | `services/AutoSendController.kt`          | 1.5 s idle debounce, keyboard-dismiss send, dedup, in-flight lock  |

## Wire protocol

### Pairing payloads & deep links

**LAN-only (`v: 1`):**

```json
{ "v": 1, "ws": "ws://192.168.1.42:7654/ws", "token": "uuid" }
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
  "token": "<optional LAN pairing token>"
}
```

**Copyable / Deep Link URI:**

```text
airvoice://pair?v=2&mode=relay&ws=wss%3A%2F%2Frelay-airvoice.yuler.cc%2Fws&key=<base64url>[&auth=<urlencoded>][&lanWs=<urlencoded>&token=<urlencoded>]
```

Mobile clients accept QR codes, clipboard paste, and `airvoice://pair?...` OS deep links. When both LAN and Relay channels are present, mobile attempts LAN first (~1.5–2s timeout) and falls back to Relay automatically. While connected over Relay, returning to Wi-Fi triggers a background LAN probe when idle and switches back to LAN seamlessly.

### Application messages

Sent as plaintext JSON over LAN, or wrapped inside an encrypted `e2e` envelope over Relay:

```json
// Client -> Host
{ "type": "hello", "device": "iPhone", "app": "0.5.0", "ts": 1710000000 }
{ "type": "text", "id": "uuid", "content": "你好\n世界", "ts": 1710000000 }
{ "type": "ping" }

// Host -> Client
{ "type": "hello", "host": "my-mac", "version": "0.5.0", "ts": 1710000000 }
{ "type": "ack", "id": "uuid", "ok": true }
{ "type": "ack", "id": "uuid", "ok": false, "message": "paste failed: ..." }
{ "type": "pong" }
```

### Relay handshake & control frames

- `GET /health` → `200 ok`
- `GET /ws` → WebSocket upgrade with header-only auth (never query strings, preventing log leaks):
  - `X-Airvoice-Room`: derived `roomId` (22-char base64url)
  - `X-Airvoice-Role`: `host` or `client`
  - `X-Airvoice-Auth`: derived `hostAuth` or `clientAuth`
  - `Authorization`: `Bearer <relayAuthKey>` (when server enables `--auth-key`)
- Relay emits only `{"type":"peer_status","online":true|false}` and `{"type":"error","code":"...","message":"..."}` (`peer_offline`, `message_too_large`, `rate_limited`, `quota_exceeded`, `room_limit_reached`), forwarding all `e2e` frames verbatim without inspection.

## Security model

### LAN mode

- Pairing `token` is persisted in `~/.airvoice/settings.json` (`0600`); rotating it disconnects active clients.
- Single active phone connection per host; zero outbound internet traffic.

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
- **Replay protection**: Each connection mints a fresh `sid` starting at `seq = 1`, which MUST carry a valid `hello` with `ts` within ±5 minutes before any `text` frame is accepted. Subsequent frames enforce strictly monotonic `seq`; retired `sid`s are rejected via a bounded ring of 256 entries.
- **Transport validation**: Public relay hosts require `wss://`; `ws://` is only permitted on local/private/Tailscale hosts while still enforcing mandatory E2E encryption.
- **Credential rotation**: `airvoice token refresh` (or Desktop Refresh) rotates both `token` and `relayKey` simultaneously and disconnects active sessions.
