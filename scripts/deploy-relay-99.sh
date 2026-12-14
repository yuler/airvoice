#!/usr/bin/env bash
# Build the official relay locally and deploy to ssh 99.
#
# Preferred path (local Docker):
#   docker build --platform linux/amd64 → docker save | gzip → scp → docker load → recreate
#
# Fallback (--binary, no local Docker daemon needed):
#   GOOS=linux GOARCH=amd64 go build → scp binary → thin alpine image on 99 → recreate
#   Relies on alpine already being cached on 99 (avoids pulling golang there).
#
# Usage:
#   mise relay:deploy
#   ./scripts/deploy-relay-99.sh
#   ./scripts/deploy-relay-99.sh --binary
#   ./scripts/deploy-relay-99.sh --skip-build   # reuse local airvoice-relay:latest (image mode)
#
# Env:
#   AIRVOICE_RELAY_SSH           SSH host (default: 99)
#   AIRVOICE_RELAY_REMOTE_DIR    Remote compose dir (default: /opt/airvoice-relay)
#   AIRVOICE_RELAY_ADMIN_TOKEN   Optional; written into remote compose when set
#   AIRVOICE_VERSION             Image / binary version label

set -euo pipefail

source "$(dirname "$0")/lib.sh"
cd "$ROOT"

SSH_HOST="${AIRVOICE_RELAY_SSH:-99}"
REMOTE_DIR="${AIRVOICE_RELAY_REMOTE_DIR:-/opt/airvoice-relay}"
IMAGE="${AIRVOICE_RELAY_IMAGE:-airvoice-relay:latest}"
PLATFORM="${AIRVOICE_RELAY_PLATFORM:-linux/amd64}"
PUBLIC_URL="${AIRVOICE_RELAY_PUBLIC_URL:-https://relay-airvoice.yuler.cc}"
ADMIN_TOKEN="${AIRVOICE_RELAY_ADMIN_TOKEN:-}"
MODE=image # image | binary
SKIP_BUILD=0

for arg in "$@"; do
  case "$arg" in
    --binary) MODE=binary ;;
    --skip-build) SKIP_BUILD=1 ;;
    -h|--help)
      sed -n '2,22p' "$0"
      exit 0
      ;;
    *)
      gum_err "Unknown argument: $arg"
      exit 1
      ;;
  esac
done

require_command ssh
require_command scp

VERSION="${AIRVOICE_VERSION:-$("$ROOT/scripts/resolve-version.sh")}"
WORKDIR="$(mktemp -d "${TMPDIR:-/tmp}/airvoice-relay-deploy.XXXXXX")"
trap 'rm -rf "$WORKDIR"' EXIT

remote_recreate_and_smoke() {
  ssh -o BatchMode=yes -o ConnectTimeout=30 "$SSH_HOST" \
    env IMAGE="$IMAGE" ADMIN_TOKEN="$ADMIN_TOKEN" REMOTE_DIR="$REMOTE_DIR" \
    bash -s <<'REMOTE'
set -euo pipefail
pkill -f 'docker pull golang' 2>/dev/null || true
mkdir -p "$REMOTE_DIR"
cat >"$REMOTE_DIR/docker-compose.yml" <<EOF
services:
  relay:
    image: ${IMAGE}
    container_name: airvoice-relay
    restart: unless-stopped
    ports:
      - "127.0.0.1:8787:8787"
    environment:
      AIRVOICE_RELAY_ADDR: ":8787"
      AIRVOICE_RELAY_AUTH_KEY: ""
      AIRVOICE_RELAY_MAX_MESSAGE_BYTES: "16384"
      AIRVOICE_RELAY_RATE_PER_MINUTE: "30"
      AIRVOICE_RELAY_RATE_BURST: "10"
      AIRVOICE_RELAY_DAILY_MESSAGE_LIMIT: "1000"
      AIRVOICE_RELAY_MAX_ROOMS_PER_IP: "5"
      AIRVOICE_RELAY_MAX_GLOBAL_ROOMS: "500"
      AIRVOICE_RELAY_ORPHAN_IDLE_TIMEOUT: "15m"
      AIRVOICE_RELAY_SESSION_IDLE_TIMEOUT: "2h"
      AIRVOICE_RELAY_TRUST_PROXY: "true"
      AIRVOICE_RELAY_PUBLIC_STATS: "true"
      AIRVOICE_RELAY_ADMIN_TOKEN: "${ADMIN_TOKEN}"
    mem_limit: 256m
    read_only: true
    security_opt:
      - no-new-privileges:true
EOF
cd "$REMOTE_DIR"
docker compose up -d --force-recreate
sleep 2
docker exec airvoice-relay airvoice-relay --version || true
echo -n "health_local="
curl -fsS http://127.0.0.1:8787/health
echo
curl -fsS -o /tmp/airvoice-relay-stats.json -w "stats_local_http=%{http_code}\n" http://127.0.0.1:8787/stats
head -c 200 /tmp/airvoice-relay-stats.json; echo
docker ps --filter name=airvoice-relay --format "{{.Names}} {{.Status}} {{.Image}}"
REMOTE
}

public_smoke() {
  gum_info "Public smoke against ${PUBLIC_URL}..."
  curl -fsS "${PUBLIC_URL}/health"
  echo
  curl -fsS -o /tmp/airvoice-relay-public-stats.json -w "stats_public_http=%{http_code}\n" "${PUBLIC_URL}/stats"
  head -c 240 /tmp/airvoice-relay-public-stats.json; echo
}

gum_header "Deploy relay → ${SSH_HOST} (${MODE})"
gum_info "version=${VERSION} image=${IMAGE}"

gum_info "Checking SSH to ${SSH_HOST}..."
ssh -o BatchMode=yes -o ConnectTimeout=30 "$SSH_HOST" 'echo ok >/dev/null'

if [[ "$MODE" == "binary" ]]; then
  require_command go "Install Go (mise setup)."
  BIN="$WORKDIR/airvoice-relay"
  gum_info "Cross-compiling linux/amd64 binary..."
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -trimpath \
    -ldflags="-s -w -X main.version=${VERSION}" \
    -o "$BIN" \
    ./cmd/airvoice-relay
  gum_info "binary=$(du -h "$BIN" | awk '{print $1}')"

  gum_info "Uploading binary to ${SSH_HOST}:/tmp/airvoice-relay..."
  scp -o BatchMode=yes -o ConnectTimeout=30 "$BIN" "${SSH_HOST}:/tmp/airvoice-relay"

  gum_info "Building thin alpine image on ${SSH_HOST} (no golang pull)..."
  ssh -o BatchMode=yes -o ConnectTimeout=30 "$SSH_HOST" \
    env IMAGE="$IMAGE" \
    bash -s <<'REMOTE'
set -euo pipefail
pkill -f 'docker pull golang' 2>/dev/null || true
cat >/tmp/Dockerfile.airvoice-relay <<'EOF'
FROM alpine:3.21
RUN adduser -S -D -H airvoice
COPY airvoice-relay /usr/local/bin/airvoice-relay
USER airvoice
EXPOSE 8787
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8787/health >/dev/null || exit 1
ENTRYPOINT ["/usr/local/bin/airvoice-relay"]
EOF
cd /tmp
docker build -f Dockerfile.airvoice-relay -t "$IMAGE" .
rm -f /tmp/airvoice-relay /tmp/Dockerfile.airvoice-relay
REMOTE

  remote_recreate_and_smoke
  public_smoke
  gum_info "Deploy complete (binary mode)."
  exit 0
fi

# ── image mode ──
require_command docker "Install / start Docker Desktop, or use --binary."
require_command gzip

ARCHIVE="$WORKDIR/airvoice-relay.tar.gz"
REMOTE_TAR="/tmp/airvoice-relay-${VERSION}.tar.gz"

if [[ "$SKIP_BUILD" -eq 0 ]]; then
  gum_info "Building ${IMAGE} locally (${PLATFORM})..."
  docker build \
    --platform "$PLATFORM" \
    -f "$ROOT/deploy/relay/Dockerfile" \
    --build-arg "VERSION=${VERSION}" \
    -t "$IMAGE" \
    "$ROOT"
else
  gum_info "Skipping build; using existing local image ${IMAGE}"
  docker image inspect "$IMAGE" >/dev/null
fi

gum_info "Saving image archive..."
docker save "$IMAGE" | gzip -1 >"$ARCHIVE"
gum_info "archive=$(du -h "$ARCHIVE" | awk '{print $1}')"

gum_info "Uploading archive to ${SSH_HOST}:${REMOTE_TAR}..."
scp -o BatchMode=yes -o ConnectTimeout=30 "$ARCHIVE" "${SSH_HOST}:${REMOTE_TAR}"

gum_info "Loading image on ${SSH_HOST}..."
ssh -o BatchMode=yes -o ConnectTimeout=30 "$SSH_HOST" \
  env REMOTE_TAR="$REMOTE_TAR" \
  bash -s <<'REMOTE'
set -euo pipefail
pkill -f 'docker pull golang' 2>/dev/null || true
docker load <"$REMOTE_TAR"
rm -f "$REMOTE_TAR"
REMOTE

remote_recreate_and_smoke
public_smoke
gum_info "Deploy complete (image mode)."
