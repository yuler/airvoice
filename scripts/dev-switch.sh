#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

BIN_DEST="${AIRVOICE_BIN_DEST:-$HOME/.local/bin/airvoice}"
LOCAL_BIN="$ROOT_DIR/bin/airvoice"
PLUGIN_DEST="${XDG_CONFIG_HOME:-$HOME/.config}/omarchy/plugins/airvoice"
BACKUP_DIR="${AIRVOICE_PROD_BACKUP_DIR:-${XDG_STATE_HOME:-$HOME/.local/state}/airvoice/prod-backup}"
BACKUP_BIN="$BACKUP_DIR/airvoice"
SERVICE_NAME="airvoice.service"

ui_header() { printf '\n=== %s ===\n' "$*"; }
ui_step()   { printf '==> %s\n' "$*"; }
ui_ok()     { printf '  ✓ %s\n' "$*"; }
ui_warn()   { printf '  ! %s\n' "$*" >&2; }
ui_err()    { printf 'Error: %s\n' "$*" >&2; }

git_dev_version() {
  local branch commit dirty=""
  branch="$(git -C "$ROOT_DIR" rev-parse --abbrev-ref HEAD 2>/dev/null || echo "unknown")"
  commit="$(git -C "$ROOT_DIR" rev-parse --short HEAD 2>/dev/null || echo "unknown")"
  if [[ -n "$(git -C "$ROOT_DIR" status --porcelain 2>/dev/null || true)" ]]; then
    dirty="-dirty"
  fi
  printf 'dev+%s@%s%s\n' "$branch" "$commit" "$dirty"
}

restart_daemon_service() {
  if [[ "$(uname -s)" != "Linux" ]] || ! command -v systemctl >/dev/null 2>&1; then
    return 0
  fi
  if systemctl --user cat "$SERVICE_NAME" >/dev/null 2>&1; then
    ui_step "Restarting $SERVICE_NAME..."
    if systemctl --user restart "$SERVICE_NAME"; then
      ui_ok "Restarted $SERVICE_NAME"
    else
      ui_warn "Failed to restart $SERVICE_NAME (check: systemctl --user status $SERVICE_NAME)"
    fi
  else
    ui_warn "$SERVICE_NAME is not installed; skipping daemon restart."
  fi
}

build_local_cli() {
  local version
  version="$(git_dev_version)"
  ui_step "Building local CLI ($version)..."
  (
    cd "$ROOT_DIR"
    if [[ "$(uname -s)" == "Linux" ]]; then
      go generate ./cli/omarchy
    fi
    mkdir -p bin
    go build \
      -ldflags "-s -w -X main.version=${version} -X main.channel=dev" \
      -o bin/airvoice \
      ./cli
  )
  ui_ok "Built $LOCAL_BIN ($version)"
}

cmd_cli_link() {
  build_local_cli
  mkdir -p "$(dirname "$BIN_DEST")"

  if [[ -e "$BIN_DEST" && ! -L "$BIN_DEST" ]]; then
    mkdir -p "$BACKUP_DIR"
    mv "$BIN_DEST" "$BACKUP_BIN"
    ui_ok "Backed up production CLI to $BACKUP_BIN"
  fi

  ln -sfn "$LOCAL_BIN" "$BIN_DEST"
  ui_ok "Linked $BIN_DEST -> $LOCAL_BIN"

  restart_daemon_service
}

cmd_cli_prod() {
  mkdir -p "$(dirname "$BIN_DEST")"

  if [[ -e "$BIN_DEST" && ! -L "$BIN_DEST" ]]; then
    ui_ok "CLI is already using production binary: $BIN_DEST"
    return 0
  fi

  if [[ -f "$BACKUP_BIN" ]]; then
    if [[ -L "$BIN_DEST" ]]; then
      rm -f "$BIN_DEST"
    fi
    mv "$BACKUP_BIN" "$BIN_DEST"
    chmod +x "$BIN_DEST"
    ui_ok "Restored production CLI to $BIN_DEST"
    restart_daemon_service
  else
    ui_err "No production CLI backup found at $BACKUP_BIN."
    ui_warn "Reinstall the latest release or run 'airvoice upgrade' to restore production."
    return 1
  fi
}

cmd_local() {
  ui_header "Switch to Local Dev"
  cmd_cli_link

  if [[ "$(uname -s)" == "Linux" ]] && command -v omarchy-shell >/dev/null 2>&1; then
    "$ROOT_DIR/scripts/omarchy-plugin.sh" install
  else
    ui_warn "omarchy-shell not detected; skipped Omarchy plugin install."
  fi

  echo ""
  cmd_status
}

cmd_prod() {
  ui_header "Switch Back to Production"
  local cli_rc=0
  cmd_cli_prod || cli_rc=$?

  if [[ "$(uname -s)" == "Linux" ]] && command -v omarchy-shell >/dev/null 2>&1; then
    "$ROOT_DIR/scripts/omarchy-plugin.sh" install-prod
  else
    ui_warn "omarchy-shell not detected; skipped Omarchy plugin restore."
  fi

  echo ""
  cmd_status
  return "$cli_rc"
}

describe_git_dir() {
  local dir="$1"
  if ! git -C "$dir" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    return 0
  fi
  local branch commit dirty=""
  branch="$(git -C "$dir" rev-parse --abbrev-ref HEAD 2>/dev/null || echo "?")"
  commit="$(git -C "$dir" rev-parse --short HEAD 2>/dev/null || echo "?")"
  if [[ -n "$(git -C "$dir" status --porcelain 2>/dev/null || true)" ]]; then
    dirty="*"
  fi
  printf '%s@%s%s' "$branch" "$commit" "$dirty"
}

cmd_status() {
  ui_header "Airvoice Dev / Prod Status"

  if [[ -L "$BIN_DEST" ]]; then
    local target ver=""
    target="$(readlink -f "$BIN_DEST" 2>/dev/null || readlink "$BIN_DEST")"
    if [[ -x "$BIN_DEST" ]]; then
      ver="$("$BIN_DEST" version 2>/dev/null | head -n 1 || true)"
    fi
    printf 'CLI binary : DEV  (%s -> %s)\n' "$BIN_DEST" "$target"
    [[ -n "$ver" ]] && printf '             %s\n' "$ver"
  elif [[ -x "$BIN_DEST" ]]; then
    local ver=""
    ver="$("$BIN_DEST" version 2>/dev/null | head -n 1 || true)"
    printf 'CLI binary : PROD (%s)\n' "$BIN_DEST"
    [[ -n "$ver" ]] && printf '             %s\n' "$ver"
  else
    printf 'CLI binary : MISSING (%s)\n' "$BIN_DEST"
  fi

  if [[ "$(uname -s)" == "Linux" ]] && command -v systemctl >/dev/null 2>&1; then
    local state="not-installed"
    if systemctl --user cat "$SERVICE_NAME" >/dev/null 2>&1; then
      state="$(systemctl --user is-active "$SERVICE_NAME" 2>/dev/null || true)"
    fi
    local running_ver=""
    if command -v python3 >/dev/null 2>&1; then
      running_ver="$(python3 - <<'PY' 2>/dev/null || true
import http.client, json, os, socket
sock = os.environ.get("AIRVOICE_SOCKET", "").strip()
if not sock:
    sock = os.path.join(os.environ.get("XDG_STATE_HOME") or os.path.join(os.path.expanduser("~"), ".local", "state"), "airvoice", "daemon.sock")
if not os.path.exists(sock):
    raise SystemExit(0)
class U(http.client.HTTPConnection):
    def connect(self):
        s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        s.settimeout(1.5)
        s.connect(sock)
        self.sock = s
c = U("localhost", timeout=1.5)
c.request("GET", "/status")
r = c.getresponse()
if r.status == 200:
    print(json.loads(r.read().decode()).get("daemon_version", ""))
PY
)"
    fi
    if [[ -n "$running_ver" ]]; then
      printf 'Daemon     : %s (running: %s)\n' "$state" "$running_ver"
    else
      printf 'Daemon     : %s\n' "$state"
    fi
  fi

  if [[ -L "$PLUGIN_DEST" ]]; then
    local ptarget git_info
    ptarget="$(readlink -f "$PLUGIN_DEST" 2>/dev/null || readlink "$PLUGIN_DEST")"
    git_info="$(describe_git_dir "$ptarget")"
    if [[ -n "$git_info" ]]; then
      printf 'Plugin     : DEV  (%s -> %s [%s])\n' "$PLUGIN_DEST" "$ptarget" "$git_info"
    else
      printf 'Plugin     : DEV  (%s -> %s)\n' "$PLUGIN_DEST" "$ptarget"
    fi
  elif [[ -d "$PLUGIN_DEST" ]]; then
    local marker_ver=""
    if [[ -f "$PLUGIN_DEST/.airvoice-managed" ]] && command -v python3 >/dev/null 2>&1; then
      marker_ver="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1])).get("version",""))' "$PLUGIN_DEST/.airvoice-managed" 2>/dev/null || true)"
    fi
    if [[ -n "$marker_ver" ]]; then
      printf 'Plugin     : PROD (%s, managed %s)\n' "$PLUGIN_DEST" "$marker_ver"
    else
      printf 'Plugin     : PROD (%s)\n' "$PLUGIN_DEST"
    fi
  else
    printf 'Plugin     : NOT INSTALLED (%s)\n' "$PLUGIN_DEST"
  fi

  if [[ -f "$BACKUP_BIN" ]]; then
    printf 'Prod backup: %s (cli)\n' "$BACKUP_DIR"
  else
    printf 'Prod backup: none\n'
  fi
}

subcommand="${1:-}"
if [[ -z "$subcommand" ]]; then
  ui_err "Usage: $0 <local|prod|status|cli-link|cli-prod>"
  exit 1
fi
shift

case "$subcommand" in
  local) cmd_local "$@" ;;
  prod) cmd_prod "$@" ;;
  status) cmd_status "$@" ;;
  cli-link) cmd_cli_link "$@" ;;
  cli-prod) cmd_cli_prod "$@" ;;
  *)
    ui_err "Unknown subcommand: $subcommand (expected: local, prod, status, cli-link, cli-prod)"
    exit 1
    ;;
esac
