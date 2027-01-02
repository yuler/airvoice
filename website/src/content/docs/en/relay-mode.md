---
title: Relay Mode
description: Cross-LAN end-to-end encrypted relay, demo official relay, and one-command self-hosting.
order: 3
---

Airvoice defaults to **LAN-only** mode with zero outbound internet traffic. When your phone and PC cannot reach each other directly — such as cellular 4G/5G, corporate or guest Wi-Fi with client isolation, or remote machines — you can opt into **Relay Mode**.

When Relay Mode is enabled, your PC runs the local LAN server and the outbound E2E relay client **concurrently** (dual-mode). Your phone always tries LAN first (~1.5–2 s timeout) and automatically falls back to Relay if unreachable. When you return to the same Wi-Fi while idle, the phone probes LAN in the background and switches back seamlessly.

**Self-hosting is recommended.** The official public relay (`relay-airvoice.yuler.cc`) exists for demos and temporary convenience only — **availability and reliability are not guaranteed**. For daily or reliability-sensitive use, deploy your own relay below.

## CLI Usage

Bare `airvoice` always starts in LAN-only mode. Pass `--relay` or `--relay-url` to enable dual-mode:

```bash
# LAN + Official demo relay (wss://relay-airvoice.yuler.cc/ws) — tryouts only
airvoice --relay

# LAN + Self-hosted relay (recommended; optional auth key)
airvoice --relay-url wss://relay.example.com/ws --relay-auth-key <secret>
```

The terminal prints a hybrid `v: 2` QR code and a copyable `airvoice://pair?...` link. On your phone, scan the QR code, tap **Paste Pairing Link**, or open the `airvoice://pair?...` deep link directly.

## Desktop GUI Settings

In Desktop **Settings**, the local LAN port is always active, and Relay offers a 3-state selector:

| Mode       | Behavior                                                                                         |
| :--------- | :----------------------------------------------------------------------------------------------- |
| `Off`      | Default. LAN-only with zero outbound network traffic.                                            |
| `Official` | Connects to the demo relay `wss://relay-airvoice.yuler.cc/ws` (convenience only; no reliability). |
| `Custom`   | **Recommended.** Custom `wss://` URL, optional auth key, and one-click self-host command.        |

The main status strip shows the active transport (`LAN` or `Relay · E2E`) with a quick Relay pill, and the QR card includes a **Copy Pairing Link** button. On **Omarchy Linux**, the same Relay toggle, Official/Custom server selector, and connectivity probe are available in the Omarchy plugin under **Settings → Network**.

## Privacy & End-to-End Encryption (E2E)

The relay server is **zero-knowledge** — no accounts, no database, and no message logging:

- **Key derivation & encryption**: A local 32-byte `relayKey` derives separate room IDs, slot auth tokens, and per-direction **AES-256-GCM** keys (`keyC2H` / `keyH2C`) via **HKDF-SHA256**. Encryption keys never leave your devices.
- **Replay protection**: Every connection generates a fresh session ID (`sid`) and strictly monotonic sequence numbers (`seq`), gated by a `hello` frame at `seq == 1` with a ±5 minute timestamp window.
- **Instant rotation**: Running `airvoice token refresh` (or clicking Refresh in Desktop) rotates both `token` and `relayKey` and disconnects active sessions immediately.
- **Custom domain confirmation**: The official host `relay-airvoice.yuler.cc` connects directly; custom self-hosted domains prompt a lightweight one-time confirmation on your phone.

## Official Demo Relay (No Reliability Guarantee)

The official endpoint `wss://relay-airvoice.yuler.cc/ws` is free, account-free, and intended for demos / temporary tryouts. **There is no SLA or uptime commitment.** Limits are enforced in memory only:

| Limit                | Official Default              |
| :------------------- | :---------------------------- |
| Max frame size       | 16 KiB                        |
| Rate limit           | 30 msg/min (burst 10)         |
| Daily message limit  | 1,000 msg/day (per room & IP) |
| Active rooms per IP  | 5                             |
| Orphan idle timeout  | 15 minutes                    |
| Session idle timeout | 2 hours                       |

## Self-Hosting the Relay (Recommended)

For stable cross-LAN use or higher quotas, deploy your own relay with Docker Compose (`deploy/relay/`):

```bash
git clone https://github.com/yuler/airvoice.git && cd airvoice/deploy/relay
docker compose up -d
```

To include the built-in Caddy reverse proxy with automatic HTTPS:

```bash
RELAY_DOMAIN=relay.example.com \
AIRVOICE_RELAY_AUTH_KEY=your-secret \
docker compose --profile caddy up -d
```

Prebuilt static Linux binaries (`airvoice-relay-linux-amd64` and `airvoice-relay-linux-arm64`) are also attached to every [GitHub Release](https://github.com/yuler/airvoice/releases/latest).

### Environment Variables

| Variable                              | Default | Description                                               |
| :------------------------------------ | :------ | :-------------------------------------------------------- |
| `AIRVOICE_RELAY_ADDR`                 | `:8787` | Listen address (bind `127.0.0.1:8787` behind a proxy)     |
| `AIRVOICE_RELAY_AUTH_KEY`             | empty   | Enables `Bearer` auth for private self-hosted deployments |
| `AIRVOICE_RELAY_MAX_MESSAGE_BYTES`    | `16384` | Maximum WebSocket frame size in bytes                     |
| `AIRVOICE_RELAY_RATE_PER_MINUTE`      | `30`    | Per-room messages per minute (`0` disables)               |
| `AIRVOICE_RELAY_RATE_BURST`           | `10`    | Per-room rate limit burst size                            |
| `AIRVOICE_RELAY_DAILY_MESSAGE_LIMIT`  | `1000`  | Daily message cap per room/IP (`0` disables)              |
| `AIRVOICE_RELAY_MAX_ROOMS_PER_IP`     | `5`     | Maximum active rooms per client IP (`0` disables)         |
| `AIRVOICE_RELAY_MAX_GLOBAL_ROOMS`     | `500`   | Maximum active rooms globally (`0` disables)              |
| `AIRVOICE_RELAY_ORPHAN_IDLE_TIMEOUT`  | `15m`   | Evict single-peer orphan rooms after this duration        |
| `AIRVOICE_RELAY_SESSION_IDLE_TIMEOUT` | `2h`    | Evict inactive paired rooms after this duration           |
| `AIRVOICE_RELAY_TRUST_PROXY`          | `false` | Set `true` behind Caddy or Nginx reverse proxies          |
| `AIRVOICE_RELAY_PUBLIC_STATS`         | `true`  | Expose public `GET /stats`                                |
| `AIRVOICE_RELAY_ADMIN_TOKEN`          | empty   | Enables `/admin` and `/admin/stats` when set              |
