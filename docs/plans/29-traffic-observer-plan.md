# Traffic Observer Plan

Spec: [29-traffic-observer-design.md](../specs/29-traffic-observer-design.md). Implements issue #57.

Each task is test-first and ships as its own commit. Work in a worktree from `origin/main`.

## Task 1 — Relay stats collector (`relay/stats.go`)

- `Stats` struct: atomic lifetime counters (messages, bytes, total rooms, rate_limited, quota_exceeded, message_too_large, auth_failures).
- 24h ring buffer of per-minute buckets (msgs, bytes), driven by `cfg.Now`. Guard the ring with a small mutex; the counters stay atomic.
- Per-room recent activity: a short sliding window (about 10s) of message counts keyed by roomID. Export only anonymous indices.
- Unit tests: bucket rollover, 24h expiry, window decay.

## Task 2 — Hook into relay

- Server holds `*Stats`; call sites in `server.go`/`hub.go`/`limiter.go`: forward success, each rejection type, auth failure, room created.
- Active rooms comes from `Hub.RoomCount()`.
- Tests via the existing `server_test.go` harness: counters change after traffic and rejections.

## Task 3 — Public `GET /stats`

- Config: `AIRVOICE_RELAY_PUBLIC_STATS` (default on; off returns 404).
- Response: `online_rooms`, `messages_24h`, `per_minute[]` (last 30), `active[]` (anonymous index → msgs in window).
- CORS `*`, 1s response cache, per-IP rate limit through the existing limiter.
- Tests: no roomID/IP/bytes in the JSON, CORS headers, disabled flag, rate limit, cache.

## Task 4 — Private `/admin`, `/admin/stats`

- Config: `AIRVOICE_RELAY_ADMIN_TOKEN`. Empty means 404 for both paths. Compare the Bearer token in constant time.
- `/admin/stats`: all counters plus per-minute msgs/bytes for 24h.
- `/admin`: `go:embed` single HTML (`relay/admin.html`) with no external deps. Polls every 2s, token entered in a prompt and held in memory or sessionStorage. Shows active rooms, msgs/bytes line charts, rejection counters. Styling follows `DESIGN.md`.
- Tests: 404 without a configured token, 401 with a bad token, 200 with a good token.

## Task 5 — www Live block

- `www` is being refactored into `website`, so keep this task self-contained to avoid merge conflicts:
  - Add only new files: one component (`LiveTraffic.tsx` plus its CSS and i18n strings kept inside or beside it). Do not edit `LandingPage.astro`, `global.css`, or the shared i18n files.
  - Props: `statsUrl`, optional `labels`. No imports from other www modules beyond React.
  - Mounting it on the landing page is a one-line follow-up the user does after the refactor lands.
- Astro/React island, e.g. `www/src/components/react/LiveTraffic.tsx`.
- Relay URL via `PUBLIC_RELAY_STATS_URL`. Polls every 2.5s. Canvas or SVG: node pairs = `online_rooms` (cap 12), a pulse per message in `active[]`.
- Counters: messages 24h, conversations online.
- Failure or timeout: slow demo animation with a visible "Demo" label and no numbers. Honors `prefers-reduced-motion`.
- Strings are passed in via `labels` props (default English), so no shared i18n file changes.

## Task 6 — Docs and verification

- Document the new env vars in the relay docs and README.
- Run `go test ./relay/...`, the www build, and a manual check against a local relay.

## Open details (settle in implementation)

- Rounding of small online counts.
- Node cap and chart styling.
