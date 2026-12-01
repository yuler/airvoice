# 24-relay-mode-design

## Overview

Add an optional, end-to-end encrypted (E2E) **Relay Mode** to Airvoice so phones and computers can connect across LANs, cellular networks, or isolated corporate Wi-Fi — using either a free, quota-limited official relay hosted at `wss://relay-airvoice.yuler.cc/ws` or any self-hosted instance.

LAN mode remains the default with zero external network traffic. Relay mode is explicitly opt-in, zero-knowledge (the relay never sees plaintext or encryption keys), and requires no user accounts.

---

## Design Decisions

| Area                 | Decision                                                                                                                                              |
| :------------------- | :---------------------------------------------------------------------------------------------------------------------------------------------------- |
| Connection Modes     | LAN always on; Relay is opt-in (`Off / Official / Custom` in Desktop Settings + status-strip toggle; CLI bare = LAN, `--relay` = LAN + Relay)         |
| Room & Device Model  | 1 room = 1 Host + at most 1 active Phone (new phone replaces old); mobile stores 1 `PairedHost` with LAN + Relay channels (ready for multi-pair)      |
| Pairing Entry        | Hybrid `v: 2` QR + `airvoice://pair?...` link carrying LAN (`lanWs`, `token`) & Relay (`ws`, `key`, optional `auth`); QR, paste, and deep link        |
| Mobile Transport     | LAN-first (~1.5–2s timeout → fallback to Relay); on Wi-Fi return while idle, background-probe LAN and switch back seamlessly                          |
| E2E Encryption       | 32-byte PSK (`relayKey`) + HKDF-SHA256 subkeys + AES-256-GCM (0-RTT, per-direction keys, replay guard, zero 3rd-party crypto libs)                    |
| Server Packaging     | Standalone Go binary (`relay/`, `cmd/airvoice-relay`) + Docker/Caddy templates (`deploy/relay/`); Desktop `Custom` shows deploy command/docs link     |
| Official Relay Host  | `wss://relay-airvoice.yuler.cc/ws` on Aliyun 99 ECS (2C2G / 3 Mbps), reverse-proxied behind existing OpenResty (1Panel)                               |
| Official Free Quotas | No accounts; in-memory quotas (16 KiB frame, 30 msg/min, 1,000 msg/day, 5 rooms/IP, 500 global rooms, 15m orphan timeout); all tunable                |
| Self-Host Auth       | Optional `--auth-key` enables `Bearer` access control; included optionally in `v: 2` QR/link so phones need no manual entry                             |
| Host Config Behavior | Bare `airvoice` always starts LAN-only; `airvoice --relay` starts LAN + Relay using `relayMode`/`relayUrl`/`relayAuthKey` in `settings.json`          |
| Mobile Confirmation  | Official `relay-airvoice.yuler.cc` connects directly (`Relay · E2E` badge); custom domains prompt a lightweight one-time confirmation dialog          |
| Host Offline State   | Relay retains room up to 15m orphan timeout and emits `peer_status(online: false)`; phone shows "Waiting for PC" and auto-resumes on host reconnect   |
| Backwards Compat     | LAN-only `v: 1` payload/transport unchanged; hybrid Relay uses `v: 2` so older mobile builds cleanly reject with `unsupportedVersion`                 |

---

## System Architecture

```text
Mobile (iOS / Android)  <--- WSS + E2E ciphertext --->  airvoice-relay (zero-knowledge)  <--- WSS + E2E ciphertext --->  Host (CLI / Desktop)
  holds: relayKey (32B)                                   sees: roomId, role, auth                                         holds: relayKey (32B)
  encrypts/decrypts JSON                                  forwards opaque e2e frames & enforces quotas                     decrypts -> Paste()
```

- **LAN-only mode** (`v: 1`, Relay = `off`): direct WebSocket from Phone → Host on local port (`7654` default, auto-increment fallback). Zero outbound internet traffic.
- **Dual mode** (`v: 2`, Relay = `official` or `custom`): Host listens on its local LAN port **and** maintains an outbound E2E WebSocket to the relay concurrently. Both transports feed the same paste processor; LAN stays usable even if the relay is temporarily unreachable. If no local LAN IP is available, Host gracefully emits a relay-only `v: 2` payload.

---

## Pairing Payload v2 & Pairing Link

### Hybrid QR JSON Payload (`v: 2`)

```json
{
  "v": 2,
  "mode": "relay",
  "ws": "wss://relay-airvoice.yuler.cc/ws",
  "key": "<43-char base64url raw 32-byte relayKey>",
  "auth": "<optional self-hosted relay auth key>",
  "lanWs": "ws://192.168.1.5:7654/ws",
  "token": "<optional LAN pairing token>"
}
```

- `v: 1` remains strictly for LAN-only (`{v, ws, token}`).
- `v: 2` requires `mode == "relay"`, non-empty `ws`, and valid 32-byte base64url-nopad `key`. `auth`, `lanWs`, and `token` are omitted when empty (`lanWs` and `token` are both present when LAN is active alongside Relay).

### Copyable Pairing Link & Deep Link

```text
airvoice://pair?v=2&mode=relay&ws=wss%3A%2F%2Frelay-airvoice.yuler.cc%2Fws&key=<base64url>[&auth=<urlencoded>][&lanWs=<urlencoded>&token=<urlencoded>]
```

Mobile accepts `airvoice://pair?...` via system URL Scheme deep linking, clipboard paste, or raw JSON (`v: 1` / `v: 2`).

### Transport Security Validation

Reuse the existing `isLocalHost` rule across iOS and Android:

- Public hosts MUST use `wss://` (TLS + E2E defense in depth).
- Private/local hosts (`localhost`, RFC 1918, `.local`, Tailscale `100.64.0.0/10` / `fc00::/7`) permit `ws://` for private self-hosted deployments while still enforcing mandatory E2E encryption.

---

## End-to-End Encryption (E2E) Specification

### Master Secret & Rotation

`~/.airvoice/settings.json` adds `relayKey` (32 random bytes from `crypto/rand`, encoded as unpadded base64url).

- Existing `token` (UUID) is preserved so LAN pairings never break on upgrade.
- `relayKey` is lazily generated the first time Relay mode is used.
- `airvoice token refresh` and the Desktop Refresh button rotate **both** `token` and `relayKey`, disconnecting active LAN or Relay sessions immediately.

### Key Derivation (HKDF-SHA256)

Using RFC 5869 HKDF-SHA256 with `ikm = raw 32-byte relayKey`, `salt = nil` (32 zero bytes), and distinct `info` strings:

| Derived Value | `info` String                 | Length | Sent to Relay? | Purpose                                        |
| :------------ | :---------------------------- | :----- | :------------- | :--------------------------------------------- |
| `roomId`      | `airvoice-relay-room-v1`      | 16 B   | Yes (b64url)   | Opaque room routing identifier (22 chars)      |
| `hostAuth`    | `airvoice-relay-host-auth-v1` | 32 B   | Yes (b64url)   | Proves Host ownership of room slot             |
| `clientAuth`  | `airvoice-relay-client-v1`    | 32 B   | Yes (b64url)   | Proves Client ownership of room slot           |
| `keyC2H`      | `airvoice-e2e-c2h-v1`         | 32 B   | **Never**      | AES-256-GCM key for Phone → Host frames        |
| `keyH2C`      | `airvoice-e2e-h2c-v1`         | 32 B   | **Never**      | AES-256-GCM key for Host → Phone frames        |

**Zero third-party crypto dependencies:**

- **Go 1.25**: `crypto/hkdf`, `crypto/aes`, `crypto/cipher`, `crypto/sha256`
- **iOS 17+**: `CryptoKit` (`HKDF<SHA256>`, `AES.GCM`)
- **Android (`minSdk 26`)**: `javax.crypto` (`HmacSHA256` for 25-line RFC 5869 HKDF, `AES/GCM/NoPadding`)

### Encrypted Wire Envelope & Replay Protection

Every application message (`hello`, `text`, `ack`, `ping`, `pong`) is JSON-encoded as plaintext and wrapped in an `e2e` envelope:

```json
{
  "type": "e2e",
  "v": 1,
  "sid": "<11-char base64url 8-byte connection session ID>",
  "seq": 1,
  "iv": "<16-char base64url 12-byte random GCM nonce>",
  "ct": "<base64url AES-256-GCM ciphertext || 16-byte auth tag>"
}
```

- **AAD**: UTF-8 bytes of `airvoice-e2e-v1|<dir>|<roomId>|<sid>|<seq>` where `<dir>` is `c2h` (Phone → Host) or `h2c` (Host → Phone).
- **Per-connection session (`sid` + `seq`)**: Each peer generates a fresh random 8-byte `sid` on connect or `peer_status(online: true)`, starting `seq = 1` and incrementing by 1 per frame.
- **Anti-replay & `hello` gating**: Every new `sid` MUST start with a valid `hello` at `seq == 1` carrying `ts` (Unix seconds) within ±5 minutes (both Phone `hello` and Host `hello` reply). Any `text` or other app frame arriving for a `sid` before its `hello` (`seq == 1`) is validated MUST be rejected; subsequent frames require `seq > lastSeq`. Retired `sid`s are rejected for the process lifetime (bounded ring of 256 `sid`s).
- **Failure handling**: Any AEAD auth failure, unauthenticated-`sid` frame, or replay violation drops the frame and closes/resets the session cleanly; no plaintext leaks on error.

---

## Relay Server Protocol & Lifecycle

### Endpoints & Connection Handshake

- `GET /health` → `200 ok`
- `GET /ws` → WebSocket upgrade. **Header-only** authentication (no query-string fallback, preventing credentials from leaking into Caddy/Nginx access logs; Go, iOS `URLSessionWebSocketTask`, and Android `OkHttp` all send custom upgrade headers). The relay must never log `X-Airvoice-Auth` or `Authorization`.

| Header            | Required        | Description                                |
| :---------------- | :-------------- | :----------------------------------------- |
| `X-Airvoice-Room` | Yes             | Derived `roomId` (22-char base64url)       |
| `X-Airvoice-Role` | Yes             | `host` or `client`                         |
| `X-Airvoice-Auth` | Yes             | Derived `hostAuth` or `clientAuth`         |
| `Authorization`   | If `--auth-key` | `Bearer <relayAuthKey>` for private relays |

### Room Ownership & Replacement Rules

- A room holds at most two slots: `host` and `client`.
- The first valid connection for a role stores `SHA-256(auth)` on that slot for the room's lifetime.
- A subsequent connection for the same role with the **same** `SHA-256(auth)` replaces the previous socket (closing the old socket with code `4001 Replaced`).
- A subsequent connection for the same role with a **different** `SHA-256(auth)` is rejected with HTTP `403 Forbidden`, preventing slot hijacking even if `roomId` were exposed.

### Relay Control Frames

The relay emits only two plaintext JSON control types and forwards all `type: "e2e"` text frames verbatim without inspection:

```json
{ "type": "peer_status", "online": true }
{ "type": "peer_status", "online": false }
{ "type": "error", "code": "rate_limited", "message": "too many messages; try again shortly" }
```

| Error Code           | Trigger                                                              |
| :------------------- | :------------------------------------------------------------------- |
| `peer_offline`       | Endpoint sent an `e2e` frame while the opposite peer is not online   |
| `message_too_large`  | Frame exceeded `MAX_MESSAGE_BYTES` (default 16 KiB)                  |
| `rate_limited`       | Room exceeded per-minute token bucket (default 30/min, burst 10)     |
| `quota_exceeded`     | Room or IP exceeded daily message limit (default 1,000/day)          |
| `room_limit_reached` | Handshake rejected (`503` / `429`) when per-IP or global cap is full |

### Keepalive & Idle Eviction

- Relay sends WebSocket `Ping` every `30s`, expects `Pong` within `90s`.
- **Orphan idle timeout** (`15m` default): if only one peer is connected for 15 minutes, the relay closes the connection with code `4002 Idle Timeout` and deletes the room.
- **Session idle timeout** (`2h` default): if neither peer sends any `e2e` frame for 2 hours, the relay closes both sockets and reclaims the room.

---

## Official Free Relay Quotas & Deployment

### Configurable Limits (`cmd/airvoice-relay`)

All limits live in memory (zero database, zero message logging) and are configurable via CLI flags or `AIRVOICE_RELAY_*` environment variables:

| Env Var / Flag                         | Official Default | Self-Host Guidance        |
| :------------------------------------- | :--------------- | :------------------------ |
| `AIRVOICE_RELAY_ADDR`                  | `:8787`          | Bind `127.0.0.1:8787`     |
| `AIRVOICE_RELAY_AUTH_KEY`              | `""` (open)      | Set secret for private    |
| `AIRVOICE_RELAY_MAX_MESSAGE_BYTES`     | `16384` (16 KiB) | Raise if needed           |
| `AIRVOICE_RELAY_RATE_PER_MINUTE`       | `30`             | `0` disables rate limit   |
| `AIRVOICE_RELAY_RATE_BURST`            | `10`             | Token bucket burst        |
| `AIRVOICE_RELAY_DAILY_MESSAGE_LIMIT`   | `1000`           | `0` disables daily cap    |
| `AIRVOICE_RELAY_MAX_ROOMS_PER_IP`      | `5`              | Per client IP cap         |
| `AIRVOICE_RELAY_MAX_GLOBAL_ROOMS`      | `500`            | Memory/FD ceiling         |
| `AIRVOICE_RELAY_ORPHAN_IDLE_TIMEOUT`   | `15m`            | Single-peer wait limit    |
| `AIRVOICE_RELAY_SESSION_IDLE_TIMEOUT`  | `2h`             | Inactive room eviction    |
| `AIRVOICE_RELAY_TRUST_PROXY`           | `false`          | `true` behind Caddy/Nginx |

### Deployment Layout

- `cli/e2e/`: shared HKDF-SHA256 + AES-256-GCM envelope & replay guard.
- `cli/relayclient/`: host outbound WebSocket relay transport.
- `relay/` & `cmd/airvoice-relay/`: standalone zero-knowledge relay server.
- `deploy/relay/`: `Dockerfile`, `docker-compose.yml`, and `Caddyfile`.
- On Aliyun `ssh 99`: run `airvoice-relay` on `127.0.0.1:8787` (`AIRVOICE_RELAY_TRUST_PROXY=true`) behind the existing 1Panel OpenResty HTTPS/WebSocket reverse proxy for `relay-airvoice.yuler.cc`.
- GitHub Releases builds `airvoice-relay-linux-{amd64,arm64}`.

---

## Client & UX Specification

### Shared Settings Schema (`~/.airvoice/settings.json`)

```json
{
  "token": "<uuid>",
  "relayKey": "<43-char base64url>",
  "port": 7654,
  "autoStart": false,
  "language": "zh-CN",
  "relayMode": "off",
  "relayUrl": "",
  "relayAuthKey": ""
}
```

- `relayMode` is `"off"` (default), `"official"`, or `"custom"`. Legacy `"connectionMode": "relay"` auto-migrates to `"custom"` when `relayUrl` is a non-default URL, or `"official"` otherwise.

### CLI (`cli/`)

```text
airvoice [--port 7654]
airvoice --relay [--relay-url wss://...] [--relay-auth-key <key>]
airvoice --relay-url wss://... [--relay-auth-key <key>]
airvoice token refresh
airvoice settings
```

- Bare `airvoice` always starts LAN-only (never unexpectedly connects to the internet even if Desktop has Relay enabled).
- `--relay` (bool) or `--relay-url <url>` starts **LAN + Relay dual mode**: binds the local LAN port (with auto-increment fallback) and connects to the relay concurrently, printing a hybrid `v: 2` QR code + copyable `airvoice://pair?...` link. If LAN IP detection fails, it degrades gracefully to a relay-only `v: 2` QR.
- URL precedence: `--relay-url` → `settings.json` `relayUrl` (when `relayMode == "custom"` or non-empty) → `wss://relay-airvoice.yuler.cc/ws`. Auth key precedence: `--relay-auth-key` → `settings.json` `relayAuthKey`.
- Automatic exponential-backoff reconnect to the relay (2s → 30s) when network blips occur; stops on `401`/`403` auth errors without interrupting the LAN server.

### Desktop GUI (`desktop/`)

- **Settings panel**:
  - Local Port input is always available (LAN is always on).
  - Relay 3-state segmented control: **关闭 / 官方中继 / 自建中继** (`Off / Official / Custom`).
    - `Off`: zero outbound network traffic.
    - `Official`: zero configuration, connects to `wss://relay-airvoice.yuler.cc/ws` with a brief E2E + free quota hint.
    - `Custom`: reveals Relay URL input, optional Relay Auth Key input, and a one-click copy self-host deploy command / docs link.
- **Status strip (main window)**: shows active connection (`Waiting`, `Connected · <Device> (LAN)`, `Connected · <Device> (Relay · E2E)`), plus a compact clickable Relay status pill (`LAN` / `Relay · E2E` / `Relay 重连中`) for quick visibility and toggling/jumping to Relay settings.
- **QR card**: when Relay is enabled, renders the hybrid `v: 2` QR (LAN + Relay) and shows the "Copy Pairing Link" button next to Refresh.

### Mobile (iOS & Android)

- **Pairing & Data Model**:
  - `PairingPayload` parses `v: 1` (LAN-only), hybrid `v: 2` (LAN + Relay), and `airvoice://pair?...` URIs.
  - Persists a single `PairedHost` record holding both optional LAN (`ws`, `token`) and optional Relay (`ws`, `relayKey`, `authKey`) channels (secrets in iOS Keychain / Android `TokenCipher`), structured cleanly for future multi-pair switching.
  - Entry points: QR Scanner, bottom **"Paste Pairing Link"** button (reads clipboard or opens paste dialog), and OS **URL Scheme deep linking** (`airvoice://pair?...`).
- **Confirmation**:
  - Official host `relay-airvoice.yuler.cc` connects directly with `Relay · E2E` badge.
  - Custom self-hosted relay hosts display a concise one-time confirmation: *"Connect via custom relay `<host>` (end-to-end encrypted)?"*
- **LAN-First Fallback & Wi-Fi Switch-Back**:
  - When a paired host has both LAN and Relay channels, try LAN first with a short connect timeout (~1.5–2s). If LAN fails or times out, immediately connect via Relay.
  - When connected via Relay and the OS reports returning to Wi-Fi (`NWPathMonitor` on iOS / `ConnectivityManager` on Android) while no dictation is actively in flight, perform a lightweight background LAN probe; if reachable, seamlessly switch back to LAN and close the Relay socket.
- **Runtime States & Errors**:
  - Connected to relay, `peer_status(online: false)` → state `waitingForHost` (`等待电脑上线` / `Waiting for PC`), send button disabled, no error toast spam.
  - `peer_status(online: true)` → phone resets its E2E `sid`/`seq`, sends encrypted `hello`, and transitions to `connected` (`已连接 · E2E`) upon receiving encrypted `hello` reply.
  - Relay `error` frames (`rate_limited`, `quota_exceeded`, `message_too_large`) surface clear localized toasts without wiping saved pairing credentials.
  - Settings sheet displays active transport (`LAN` or `Relay · E2E: <host>`).

---

## Security Properties & Limitations

- **Confidentiality & Integrity**: All voice text, hostnames, device names, and acks are AES-256-GCM encrypted end-to-end; the relay only observes connection timing, room IDs, and ciphertext length.
- **Known Trade-off (Static PSK)**: By design (for 0-RTT simplicity and zero extra handshake states), Relay mode uses a static pairing PSK without per-session forward secrecy. Users can rotate `relayKey` at any time via `airvoice token refresh` or Desktop Refresh.
- **Quota Abuse Resistance**: Because daily limits are counted per room and per IP in memory with a strict 16 KiB frame cap, the free official relay cannot be exploited as a bulk file tunnel or high-bandwidth proxy on the 3 Mbps Aliyun ECS.

---

## Verification Plan

1. **Cross-platform E2E vectors**: Shared `vectors.json` verified in Go, Swift (`XCTest`), and Kotlin (`JUnit`) for HKDF, AAD, AES-GCM, and replay rejection.
2. **Relay tests**: Room slot auth, `peer_status`, rate/daily limits, 16 KiB cap, idle timeouts, optional `--auth-key`.
3. **Host tests**: `relayMode` migration, dual rotation, concurrent LAN + Relay lifecycle, hybrid `v: 2` QR/URI, Desktop 3-state UI.
4. **Mobile tests**: `PairingPayload` v1/v2/URI, `PairedHost` storage, LAN-first fallback & Wi-Fi probe, custom domain confirmation, `waitingForHost`, encrypted round-trip.
5. **Live smoke test**: `wss://relay-airvoice.yuler.cc/ws` on `ssh 99` with Wi-Fi → 4G/5G → Wi-Fi dictation.
