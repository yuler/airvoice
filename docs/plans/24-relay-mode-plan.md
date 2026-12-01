# 24-relay-mode-plan

**Spec:** [`docs/specs/24-relay-mode-design.md`](../specs/24-relay-mode-design.md)

**Goal:** Deliver end-to-end encrypted cross-LAN Relay Mode (official quota-limited relay on Aliyun `ssh 99` + self-hostable Docker/binary) across four incremental, reviewable Pull Requests.

**Tech Stack:** Go 1.25 (`crypto/hkdf`, `crypto/aes`, `gorilla/websocket`), MyGo Native UI (Desktop), SwiftUI + CryptoKit (iOS 17+), Kotlin + Jetpack Compose + JCA (Android API 26+), Docker + Caddy / OpenResty.

---

## Phase Overview

| Phase | Status              | Scope                                                                    | Target PR Deliverables                                                                |
| :---- | :------------------ | :----------------------------------------------------------------------- | :------------------------------------------------------------------------------------ |
| 1     | Done (PR #32)       | Shared E2E Crypto + Relay Server + Deployment Templates                  | `cli/e2e/`, `relay/`, `cmd/airvoice-relay/`, `deploy/relay/`; `ssh 99` HTTPS proxy    |
| 2     | Done (PR #34)       | Initial Host Support (CLI `--relay` + Desktop Relay Mode)                | `cli/config/`, `cli/pairing/`, `cli/relayclient/`, `cli/main.go`, `desktop/`          |
| 2b    | Done (PR #49, #50)  | Host Dual-Mode Upgrade (LAN + Relay concurrent, `Off/Official/Custom`)   | Hybrid `v: 2` payload, concurrent LAN + Relay, Desktop 3-state UX + status-strip pill |
| 3     | Done (PR #51, #52)  | Mobile Clients (iOS & Android Hybrid Pairing, Deep Link, Fallback, E2E)  | `ios/Airvoice/`, `android/app/` with shared cross-platform E2E test vectors           |
| 4     | Done                | Docs, Website & Release Automation                                       | `README.md`, `docs/architecture.md`, `www/`, `.github/workflows/release.yml`          |

---

## Phase 1: E2E Core, Relay Server & Aliyun 99 Deployment

**Objective:** Build and verify the zero-knowledge relay server, shared Go E2E crypto package, deterministic cross-platform test vectors, and self-hosting / official deployment templates, then deploy and smoke-test on Aliyun `ssh 99`.

### Files

| Path                                  | Responsibility                                                                                 |
| :------------------------------------ | :--------------------------------------------------------------------------------------------- |
| `cli/e2e/keys.go`                     | `GenerateKey`, HKDF-SHA256 derivation (`roomId`, `hostAuth`, `clientAuth`, `keyC2H`, `keyH2C`) |
| `cli/e2e/codec.go`                    | AES-256-GCM `Envelope` seal/open, AAD formatting, `SessionGuard` replay check                  |
| `cli/e2e/e2e_test.go`                 | Unit tests + deterministic test vectors (`cli/e2e/testdata/vectors.json`)                      |
| `relay/config.go`                     | Flag/env config for limits, timeouts, optional `AUTH_KEY`, `TRUST_PROXY`                       |
| `relay/limiter.go`                    | In-memory per-room token bucket, per-room/IP daily quota, per-IP room counter                  |
| `relay/hub.go`                        | Room map, `host`/`client` slot ownership (`SHA-256(auth)`), `peer_status`                      |
| `relay/server.go`                     | `/health`, `/ws` upgrade, frame size guard, ping/pong, idle eviction loop                      |
| `relay/server_test.go`                | End-to-end WebSocket tests covering auth, forwarding, limits, and timeouts                     |
| `cmd/airvoice-relay/main.go`          | Standalone server entrypoint with graceful SIGINT/SIGTERM shutdown                             |
| `deploy/relay/Dockerfile`             | Multi-stage static Linux binary image                                                          |
| `deploy/relay/docker-compose.yml`     | Local-bound relay container + optional Caddy profile                                           |
| `deploy/relay/Caddyfile`              | Auto-TLS reverse proxy config for `relay-airvoice.yuler.cc`                                    |

### Tasks

- [x] **1.1 E2E crypto package (`cli/e2e`)**: Implement HKDF-SHA256 derivation, AES-256-GCM `Envelope` seal/open with AAD, and `SessionGuard` (requiring each new `sid` to open with a valid `seq == 1` `hello` whose `ts` is within ±5 min before accepting `text`/app frames, plus strictly monotonic `seq` and retired `sid` ring). Export deterministic test vectors to `cli/e2e/testdata/vectors.json` for Phase 3 iOS/Android parity tests, including negative tests for unauthenticated-`sid` `text` replay and stale `hello.ts`.
- [x] **1.2 Relay hub & slot security (`relay/hub.go`)**: Implement 1-host + 1-client rooms keyed by `roomId`, binding `SHA-256(auth)` per role so matching auth cleanly replaces stale sockets (`4001`) and mismatched auth receives `403`. Emit `peer_status` on join/leave.
- [x] **1.3 Multi-dimensional memory limiter (`relay/limiter.go`)**: Implement per-IP active room cap (`5`), global room cap (`500`), max frame size (`16 KiB`), per-room rate bucket (`30/min`, burst `10`), and daily counter (`1,000/day` per room and per IP, UTC rollover + periodic GC).
- [x] **1.4 Relay HTTP/WS server & CLI (`relay/server.go`, `cmd/airvoice-relay`)**: Wire `/health`, `/ws` with header-only auth (`X-Airvoice-Room`/`Role`/`Auth` + optional `Authorization: Bearer`, no query-string auth), trusted proxy IP extraction, 30s/90s ping/pong, 15m orphan idle timeout, 2h session idle timeout, and graceful shutdown.
- [x] **1.5 Deployment templates (`deploy/relay/`)**: Write `Dockerfile`, `docker-compose.yml`, and `Caddyfile`.
- [x] **1.6 Finish `ssh 99` HTTPS reverse proxy**: `airvoice-relay` container is already running on `127.0.0.1:8787` (`/health` returns `ok`). Configure 1Panel OpenResty HTTPS + WebSocket reverse proxy for `relay-airvoice.yuler.cc` → `127.0.0.1:8787` and run live E2E smoke test.

---

## Phase 2 & 2b: Host Support (Dual-Mode LAN + Relay for CLI & Desktop)

**Objective:** Upgrade the Phase 2 Host implementation (PR #34, migrated to MyGo Native UI in PR #36) from mutually exclusive LAN/Relay switching to **LAN always on + optional Relay dual-mode**, hybrid `v: 2` QR/links, and the 3-state Desktop Relay UX (`Off / Official / Custom`).

### Phase 2b Tasks

- [x] **2b.1 Config 3-state RelayMode (`cli/config`)**: Add `relayMode` (`"off" | "official" | "custom"`) with automatic migration from legacy `connectionMode: "relay"`. Keep dual rotation of `token` and `relayKey` on refresh.
- [x] **2b.2 Hybrid `v: 2` Pairing Payload & URI (`cli/pairing`)**: Extend `PayloadV2` and `BuildPairingURI` with optional `lanWs` and `token` fields so a single QR/link carries both LAN and Relay endpoints when dual-mode is active.
- [x] **2b.3 Concurrent LAN + Relay in CLI (`cli/main.go`)**: Keep bare `airvoice` as LAN-only; make `airvoice --relay` / `--relay-url` start both local LAN WS server and outbound Relay client concurrently (degrading gracefully to relay-only QR if LAN IP is unavailable).
- [x] **2b.4 Concurrent LAN + Relay + New UX in Desktop (`desktop/`)**:
  - Keep local LAN server always running; start/stop the Relay client independently based on `relayMode` (`off / official / custom`).
  - Settings panel: always show Port; replace `LAN / Relay` with 3-state `Off / Official / Custom` control (`Custom` expands URL, optional Auth Key, and one-click copy self-host deploy command / docs link).
  - Status strip: show active transport (`LAN` vs `Relay · E2E`) and a clickable Relay status pill to quickly toggle or jump to Relay settings.
  - QR card: render hybrid `v: 2` QR + "Copy Pairing Link" when Relay is enabled.
- [x] **2b.5 Verify**: Run `go test -race ./cli/... ./desktop/...` and verify LAN + Relay concurrent operation.

---

## Phase 3: Mobile Clients (iOS & Android)

**Objective:** Add hybrid `v: 2` (LAN + Relay) support, E2E crypto parity, paste & system deep link pairing, LAN-first fast fallback + Wi-Fi switch-back, official vs custom relay confirmation, and `waitingForHost` UX across both iOS and Android.

### Files

| Platform | Paths                                                                                                                                                                                                                                                                                                                 |
| :------- | :-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| iOS      | `ios/Airvoice/Models/PairingPayload.swift`, `ios/Airvoice/Services/RelayCrypto.swift`, `ConnectionManager.swift`, `KeychainTokenStore.swift`, `Views/QRScannerView.swift`, `Views/HomeView.swift`, `Views/SettingsSheetView.swift`, `Utilities/AppStrings.swift`, `ios/AirvoiceTests/*`                               |
| Android  | `android/app/src/main/java/cc/yuler/airvoice/models/PairingPayload.kt`, `services/RelayCrypto.kt`, `services/ConnectionManager.kt`, `services/StorageManager.kt`, `ui/screens/QRScannerScreen.kt`, `ui/screens/HomeScreen.kt`, `ui/screens/SettingsBottomSheet.kt`, `ui/i18n/AppStrings.kt`, `android/app/src/test/*` |

### Tasks

- [x] **3.1 Cross-platform E2E crypto (`RelayCrypto.swift` & `RelayCrypto.kt`)**: Implement HKDF-SHA256 derivation, AES-256-GCM seal/open with AAD, and `SessionGuard` replay + `seq == 1` `hello` (`ts` ±5 min) gating. Copy `vectors.json` test cases into both XCTest and JUnit suites and assert byte-for-byte parity with Go.
- [x] **3.2 Hybrid Pairing v2, `PairedHost` Model & Deep Links**: Extend `PairingPayload` to parse `v: 1` (LAN), hybrid `v: 2` (LAN + Relay JSON), and `airvoice://pair?...` URIs. Persist a `PairedHost` record (LAN + Relay channels, secrets in Keychain / `TokenCipher`) structured for future multi-pair switching. Register `airvoice://` URL Scheme (iOS `Info.plist` / Android `AndroidManifest.xml`).
- [x] **3.3 Paste Pairing Link UI**: Add a bottom "Paste Pairing Link" button on both QR scanner screens (auto-reads clipboard; falls back to a paste dialog if clipboard is empty or invalid).
- [x] **3.4 LAN-First Fallback, Wi-Fi Switch-Back & Relay Transport**:
  - When both LAN and Relay channels exist, try LAN first (~1.5–2s timeout); fall back immediately to Relay on failure/timeout.
  - Monitor Wi-Fi restoration (`NWPathMonitor` / `ConnectivityManager`); when connected via Relay and idle, probe LAN in the background and seamlessly switch back if reachable.
  - Relay handshake headers (`X-Airvoice-Room`, `X-Airvoice-Role: client`, `X-Airvoice-Auth`, optional `Authorization: Bearer`), `peer_status` → `waitingForHost`, E2E `hello`/`text`/`ping`, and localized toasts for `rate_limited`, `quota_exceeded`, `message_too_large`.
- [x] **3.5 Confirmation & Settings UI**: Connect directly to `relay-airvoice.yuler.cc` with `Relay · E2E` badge; show one-time lightweight domain confirmation for custom relay hosts. Display active transport (`LAN` or `Relay · E2E: <host>`) in Settings sheet.
- [x] **3.6 Verify**:
  - Android: `cd android && ./gradlew testDebugUnitTest assembleDebug`
  - iOS: run `./scripts/ios-xcodegen.sh` and verify via GitHub Actions `ios-test` (or `xcodebuild test` on macOS).
  - Manual E2E test: phone on Wi-Fi → LAN, switch to 4G/5G → Relay, return to Wi-Fi → auto-switch back to LAN.

---

## Phase 4: Documentation, Website & Release Automation

**Objective:** Document Relay Mode and self-hosting for users, and automate `airvoice-relay` release artifacts.

### Files

| Path                            | Responsibility                                                       |
| :------------------------------ | :------------------------------------------------------------------- |
| `docs/architecture.md`          | Update system diagram, wire protocol v2, and E2E security section    |
| `README.md`                     | Add cross-LAN Relay quick start and self-hosting summary             |
| `www/src/content/docs/*`        | Add Relay Mode & Self-Hosting guide (`zh`, `en`, `ja`)               |
| `.github/workflows/release.yml` | Build and attach `airvoice-relay-linux-{amd64,arm64}` release assets |

### Tasks

- [x] **4.1 Docs & Website**: Document `--relay` / `--relay-url`, Desktop mode toggle, official free relay quotas, privacy/E2E guarantees, and one-command Docker self-hosting (`deploy/relay/`).
- [x] **4.2 Release CI**: Add `airvoice-relay` build targets (`linux/amd64`, `linux/arm64`) to `.github/workflows/release.yml` using existing tag-based version resolution (`scripts/resolve-version.sh`).
- [x] **4.3 Verify**: Run `cd www && npm run build` and validate workflow YAML syntax.
