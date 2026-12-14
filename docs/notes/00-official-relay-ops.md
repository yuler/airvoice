# Notes: Official Relay Ops (`relay-airvoice.yuler.cc`)

## Purpose

The official relay at `wss://relay-airvoice.yuler.cc/ws` is a **demo / temporary convenience** host for cross-LAN tryouts. It is **not** an SLA-backed production service. Prefer self-hosting (`deploy/relay/`) for daily or reliability-sensitive use.

## Where it runs

| Item        | Value                                                                 |
| :---------- | :-------------------------------------------------------------------- |
| Host        | Aliyun ECS `ssh 99`                                                   |
| Path        | `/opt/airvoice-relay` (`docker-compose.yml` only)                     |
| Container   | `airvoice-relay` → `127.0.0.1:8787`                                   |
| Public edge | 1Panel OpenResty HTTPS + WebSocket for `relay-airvoice.yuler.cc`      |
| Env         | `AIRVOICE_RELAY_TRUST_PROXY=true`, `AIRVOICE_RELAY_PUBLIC_STATS=true` |

## Deploy (`mise relay:deploy`)

Official relay updates are **manual** on purpose: a restart drops live WebSocket sessions and clears in-memory stats/quotas. Do **not** auto-deploy on every `main` push, and do **not** `docker build` on 99 (3 Mbps + Go toolchain pulls jam SSH).

Preferred flow — build on the laptop, upload to 99, load + restart (never `docker build` Go on 99):

```bash
# Image mode (needs local Docker Desktop / Engine)
mise relay:deploy
# ./scripts/deploy-relay-99.sh --skip-build   # reuse local airvoice-relay:latest

# Binary mode (no local Docker; thin alpine image on 99 using cached base)
mise relay:deploy:binary
```

Image mode:

1. `docker build --platform linux/amd64` → `airvoice-relay:latest`
2. `docker save | gzip` → scp → remote `docker load`
3. Sync `/opt/airvoice-relay/docker-compose.yml`, `docker compose up -d --force-recreate`
4. Smoke `/health` + `/stats` on 99 and via `https://relay-airvoice.yuler.cc`

Binary mode:

1. `GOOS=linux GOARCH=amd64 go build` locally
2. scp binary → remote `FROM alpine:3.21` thin image (no golang pull)
3. Same compose recreate + smoke as above

Optional env:

| Env                         | Default                     | Notes                                      |
| :-------------------------- | :-------------------------- | :----------------------------------------- |
| `AIRVOICE_RELAY_SSH`        | `99`                        | SSH host alias                             |
| `AIRVOICE_RELAY_REMOTE_DIR` | `/opt/airvoice-relay`       | Compose directory on 99                    |
| `AIRVOICE_RELAY_ADMIN_TOKEN`| empty                       | Enables `/admin` when set                  |
| `AIRVOICE_VERSION`          | `scripts/resolve-version.sh`| Image `-ldflags` version                   |

Leave `AIRVOICE_RELAY_ADMIN_TOKEN` empty unless you intentionally enable `/admin`.

## Endpoints

| Path               | Auth                              | Notes                                   |
| :----------------- | :-------------------------------- | :-------------------------------------- |
| `GET /health`      | none                              | Liveness                                |
| `GET /stats`       | none (rate-limited)               | Coarse public counters; disable via env |
| `GET /admin`       | Bearer admin token                | HTML dashboard; 404 if token unset      |
| `GET /admin/stats` | Bearer admin token                | Full operational JSON                   |
| `GET /ws`          | room/role headers (+ optional Bearer) | E2E ciphertext forward only         |
