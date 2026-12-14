# Traffic Observer Design

Extends issue #57 ("simple traffic observability endpoint").

## Goals

- Website (www): a "Live" section on the landing page with an animation of 1:1 conversations and counters.
- Relay: a real-time admin dashboard with detailed stats.
- Relay stays zero-knowledge: no roomID, IP, or content is ever exposed.

## Decisions

| Topic       | Decision                                                                                                   |
| ----------- | ---------------------------------------------------------------------------------------------------------- |
| Exposure    | Two layers: public coarse `/stats` + token-protected `/admin`                                              |
| Storage     | In-memory only; 24h ring buffer of per-minute buckets + process-lifetime counters; reset on restart        |
| "Today"     | Rolling 24h, not calendar day                                                                              |
| Counters    | `sync/atomic`, no locks on the hot path                                                                    |
| Realtime    | Client polling every 2–3s (no SSE/WS)                                                                      |
| Relay board | `go:embed` single HTML page at `/admin`, polls `/admin/stats`; Bearer token; disabled if no token is set |
| www         | Live block on the landing page; on failure falls back to a slow labelled "demo" animation, never fake numbers |

## Relay

### Counters

messages forwarded, bytes forwarded, active rooms, total rooms, `rate_limited`, `quota_exceeded`, `message_too_large`, auth failures.

### `GET /stats` (public)

- CORS enabled; response cached 1s; per-IP rate limited; can be disabled in config for self-hosted relays.
- Returns only: active room count (anonymous), messages in rolling 24h, last-few-seconds message counts per anonymous room index, per-minute message series (last N minutes).
- No roomID, IP, bytes, or rejection counters.

### `GET /admin`, `GET /admin/stats` (private)

- `Authorization: Bearer <token>` from new config (e.g. `AIRVOICE_RELAY_ADMIN_TOKEN`); endpoints 404 when unset.
- Full counters incl. bytes, per-minute msgs/bytes series, rejection counts, auth failures.
- Dashboard: active rooms, msgs/bytes line charts, rejection counters.

## www Live block

- Polls `/stats` every 2–3s.
- Draws N node pairs (N = active rooms, capped); each message in the window triggers a pulse flying between the pair; room indices are anonymous.
- Counters: messages in last 24h, conversations online.
- Relay unreachable → slow demo animation labelled "demo".

## Out of scope

Persistence, history beyond 24h, billing/byte-based limits, SSE streaming.

## Open details for the plan

Privacy rounding of small online counts, exact config names, N cap, chart styling per `DESIGN.md`.
