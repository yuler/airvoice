# Multi-Host Pairing & Compact Settings UI Design

## Overview

This spec covers two improvements across Airvoice (CLI/Desktop, iOS, and Android):

1. **Multi-desktop pairing storage, switching, and management**: Clients currently persist only a single `PairedHost`. We upgrade storage to hold multiple paired PCs, surface each PC's channel capability (LAN-only / Relay-only / LAN + Relay), let users switch PCs directly from the home status bar, and manage (rename / delete) saved PCs in Settings.
2. **Compact Settings UI**: Move the 4 segmented button groups (`Theme`, `Language`, `Pause delay`, `Send timeout`) inline onto the same horizontal row as their labels with smaller button sizing and compact `Auto / 自动` labels.

---

## 1. Pairing Payload Identity (CLI & Desktop)

### Persistent Host Identity

- Add `HostID string` (`json:"hostId,omitempty"`) to `cli/config.Settings` (`~/.airvoice/settings.json`).
- `config.EnsureToken` / `config.Save` lazily mints a UUID `HostID` if absent and preserves it across saves and `RotateToken`.

### Pairing Payload Fields

Both v1 JSON (`Payload`), v2 JSON (`PayloadV2`), and `airvoice://pair?...` URIs gain two optional, backward-compatible fields:

| Field  | Type   | Description                                       |
| :----- | :----- | :------------------------------------------------ |
| `id`   | string | Persistent UUID identifying the desktop host.     |
| `name` | string | Default display name (`os.Hostname()`).           |

Older clients ignore unknown JSON/query fields; new clients handle payloads without `id`/`name` gracefully.

---

## 2. Mobile Multi-Host Storage & Merge Rules

### Data Model

Each saved desktop continues to use `PairedHost`:

- `id: String` — stable identifier (from payload `id`, or generated UUID for legacy/unidentified QR codes).
- `name: String?` — user-visible label (populated from payload `name`, handshake `hostName`, or user rename).
- `lan: LANChannel?` — optional LAN WebSocket URL + token.
- `relay: RelayChannel?` — optional Relay WebSocket URL + E2E relayKey + optional authKey.
- Capability helpers: `hasLAN`, `hasRelay`, `supportsRelay` (`hasRelay`), and channel badge label (`LAN`, `Relay`, `LAN · Relay`).

Persisted collection state:

- `hosts: [PairedHost]` (ordered list, most recently paired/used or insertion order).
- `activeHostId: String?` (currently selected host ID).

### Storage & Migration

- **iOS (`PairingStore`)**:
  - Store `SavedHostRegistry` (`hosts: [SavedHostMetadata]`, `activeHostId: String?`) in `UserDefaults` under `savedPairedHostsV2`.
  - Store per-host secrets in Keychain scoped by host ID:
    - LAN token: `lanToken.<hostId>`
    - Relay key: `relayKey.<hostId>`
    - Relay auth key: `relayAuthKey.<hostId>`
  - On load, migrate legacy single-host `savedPairingMetadata` / `savedPairingPayload` (and legacy Keychain accounts `token`, `relayKey`, `relayAuthKey`) into a 1-element `hosts` array and set `activeHostId`, then clean up legacy keys.
- **Android (`StorageManager`)**:
  - Store encrypted JSON of `PairedHostRegistry(hosts: List<PairedHost>, activeHostId: String?)` in DataStore under `paired_hosts_enc`.
  - On load, migrate legacy `paired_host_enc` / `ws_url`+`token_enc` into a 1-element `hosts` list and set `activeHostId`.

### Deduplication & Merge on Pair

When pairing a new payload (`ValidatedPairing`):

1. Find an existing host by:
   - Exact `id` match (if payload provides a non-empty `id`), else
   - Matching `relay.relayKey` (if present), else
   - Matching `lan.ws` host+port (if present).
2. If matched:
   - Preserve the existing `id` and any user-customized `name` (only fill `name` if empty).
   - Update channels from the new payload (e.g., upgrading a LAN-only host to LAN+Relay, or refreshing rotated credentials).
   - Set `activeHostId` to this host and reconnect.
3. If not matched:
   - Append a new `PairedHost` (using payload `id` or a fresh UUID, and payload `name` if present).
   - Set `activeHostId` to the new host and connect.
4. When a WebSocket handshake reports `hostName`, if the active host currently has no `name`, persist `hostName` as its display name.

---

## 3. Home Screen Top-Left Device Switcher

- The top-left status bar pill (`[dot] <status / host name> [transport badge] [chevron-down]`) becomes a tappable menu trigger (SwiftUI `Menu` on iOS, Compose `DropdownMenu` on Android).
- Menu contents:
  - Each saved host row displays:
    - Display name (fallback to host/IP extracted from `primaryAddress`).
    - Channel capability summary (`LAN + Relay` / `Relay` / `LAN`).
    - Checkmark on the currently active host.
  - Selecting a different host disconnects the current socket, updates `activeHostId`, persists it, and connects to the chosen host.
  - Divider + **"Scan new device" / "扫码添加新设备"** action that opens the QR scanner.

---

## 4. Settings Device Management & Compact Inline Controls

### Connection Section (Saved Devices)

- Keep active transport row when connected.
- Show the list of saved hosts (or "Not paired" empty state):
  - Each row shows:
    - Active indicator dot + device name + channel capability badge (`LAN`, `Relay`, or `LAN · Relay`).
    - Primary address in monospace secondary text.
    - Inline actions: **Rename** (opens rename dialog) and **Delete** (opens delete confirmation dialog).
  - Tapping a non-active host switches to it immediately.
  - Deleting the active host disconnects and clears `activeHostId` (preserving remaining saved hosts).
- Keep **Reset to defaults** action (preserves all saved hosts).

### Compact Inline Segmented Controls

Change `SettingsLabelledControl` on both iOS and Android from a vertical stack (`VStack` / `Column`) to a single horizontal row (`HStack` / `Row`):

- Left: setting label (`14sp` / `.subheadline`, single line).
- Right: compact `SettingsSegmentedControl` / `SegmentedSelector`:
  - Smaller font (`12sp` / `12pt`), tighter padding (`vertical: 5`, `horizontal: 8-10`), `cornerRadius: 8` container with `6` inner pill.
  - Intrinsic width (hugging content instead of `fillMaxWidth`) so label and control sit cleanly on one line.
- Shorten "Follow system" / "跟随系统" option text on Theme and Language to **"Auto" / "自动"** to guarantee comfortable fit on narrow screens (e.g. 375pt iPhone SE) alongside `0.8s / 1.5s / 2.5s / 4.0s` and `3s / 5s / 10s`.
