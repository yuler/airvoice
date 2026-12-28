#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

PLUGIN_ID="airvoice"
PLUGIN_SRC="$ROOT_DIR/plugins/omarchy"
PLUGIN_DEST="${XDG_CONFIG_HOME:-$HOME/.config}/omarchy/plugins/$PLUGIN_ID"
REPO="yuler/airvoice"

ui_step() { printf '==> %s\n' "$*"; }
ui_ok()   { printf '  ✓ %s\n' "$*"; }
ui_warn() { printf '  ! %s\n' "$*" >&2; }
ui_err()  { printf 'Error: %s\n' "$*" >&2; }

require_linux_omarchy() {
  if [[ "$(uname -s)" != "Linux" ]]; then
    ui_err "Omarchy plugin tasks require Linux."
    exit 1
  fi
  if ! command -v omarchy-shell >/dev/null 2>&1; then
    ui_err "omarchy-shell not found on PATH. Is Omarchy Shell installed?"
    exit 1
  fi
}

parse_restart_flag() {
  local usage="$1"
  shift
  RESTART_SHELL=false
  for arg in "$@"; do
    case "$arg" in
      --restart) RESTART_SHELL=true ;;
      -h|--help)
        echo "Usage: $usage"
        exit 0
        ;;
      *)
        ui_err "Unknown option: $arg"
        exit 1
        ;;
    esac
  done
}

restart_or_rescan_shell() {
  if command -v omarchy-restart-shell >/dev/null 2>&1; then
    ui_step "Reloading Omarchy Shell (omarchy-restart-shell)..."
    omarchy-restart-shell
    ui_ok "Omarchy Shell reloaded"
  else
    ui_step "Rescanning Omarchy Shell plugins..."
    omarchy-shell -q shell rescanPlugins
    ui_ok "Omarchy Shell rescanned plugins"
  fi
}

reload_shell() {
  if [[ "${RESTART_SHELL:-false}" == "true" ]]; then
    if ! command -v omarchy-restart-shell >/dev/null 2>&1; then
      ui_err "omarchy-restart-shell not found on PATH."
      exit 1
    fi
    ui_step "Restarting Omarchy Shell..."
    omarchy-restart-shell
    ui_ok "Omarchy Shell restarted"
  else
    ui_step "Rescanning Omarchy Shell plugins..."
    omarchy-shell -q shell rescanPlugins
    ui_ok "Omarchy Shell rescanned plugins (pass -- --restart for a full shell restart)"
  fi
}

enable_plugin() {
  if command -v omarchy-plugin-enable >/dev/null 2>&1; then
    if omarchy-plugin-enable "$PLUGIN_ID" >/dev/null 2>&1; then
      ui_ok "Enabled '$PLUGIN_ID' in Omarchy bar"
    else
      ui_warn "Could not auto-enable '$PLUGIN_ID' (is Omarchy Shell running?)"
    fi
  else
    ui_warn "omarchy-plugin-enable not found; add {\"id\": \"$PLUGIN_ID\"} to ~/.config/omarchy/shell.json"
  fi
}

cmd_install() {
  require_linux_omarchy

  mkdir -p "$(dirname "$PLUGIN_DEST")"
  if [[ -e "$PLUGIN_DEST" && ! -L "$PLUGIN_DEST" ]]; then
    rm -rf "$PLUGIN_DEST"
  fi
  ln -sfn "$PLUGIN_SRC" "$PLUGIN_DEST"
  ui_ok "Linked $PLUGIN_DEST -> $PLUGIN_SRC"

  enable_plugin
  restart_or_rescan_shell
}

cmd_install_prod() {
  require_linux_omarchy

  if ! command -v curl >/dev/null 2>&1; then
    ui_err "curl is required to fetch the latest production release."
    exit 1
  fi

  local arch
  case "$(uname -m)" in
    x86_64|amd64) arch="amd64" ;;
    aarch64|arm64) arch="arm64" ;;
    *)
      ui_err "Unsupported Linux architecture: $(uname -m)"
      exit 1
      ;;
  esac
  local asset_name="airvoice-cli-linux-${arch}"

  ui_step "Resolving latest Airvoice release tag..."
  local latest_url tag
  latest_url="$(curl -fsSLI --proto '=https' --proto-redir '=https' --tlsv1.2 -o /dev/null -w '%{url_effective}' "https://github.com/${REPO}/releases/latest")"
  tag="${latest_url##*/releases/tag/}"
  tag="${tag%%[/?#]*}"
  if [[ ! "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
    ui_err "Failed to resolve latest release tag (got: $tag)"
    exit 1
  fi

  local base="https://github.com/${REPO}/releases/download/${tag}"
  local tmp_dir
  tmp_dir="$(mktemp -d "${TMPDIR:-/tmp}/airvoice-omarchy-prod.XXXXXX")"
  trap 'rm -rf "${tmp_dir:-}"' RETURN

  ui_step "Downloading Airvoice ${tag} (${asset_name})..."
  curl -fsSL --proto '=https' --proto-redir '=https' --tlsv1.2 -o "$tmp_dir/$asset_name" "${base}/${asset_name}"
  curl -fsSL --proto '=https' --proto-redir '=https' --tlsv1.2 -o "$tmp_dir/checksums-cli.txt" "${base}/checksums-cli.txt"

  if command -v sha256sum >/dev/null 2>&1; then
    (
      cd "$tmp_dir"
      grep "  ${asset_name}\$" checksums-cli.txt | sha256sum -c - >/dev/null
    )
    ui_ok "Verified SHA-256 checksum"
  fi

  chmod +x "$tmp_dir/$asset_name"

  if [[ -L "$PLUGIN_DEST" ]]; then
    rm -f "$PLUGIN_DEST"
  fi

  ui_step "Installing production Omarchy plugin (${tag})..."
  "$tmp_dir/$asset_name" omarchy install --no-systemd --no-desktop
  ui_ok "Installed production Omarchy plugin ${tag}"

  restart_or_rescan_shell
}

cmd_reload() {
  parse_restart_flag "mise run omarchy:reload [-- --restart]" "$@"
  require_linux_omarchy
  reload_shell
}

cmd_check() {
  local failed=false

  if ! command -v python3 >/dev/null 2>&1; then
    ui_err "python3 not found on PATH."
    exit 1
  fi

  ui_step "Checking manifest.json and i18n catalogs..."
  if python3 - "$PLUGIN_SRC" <<'PY'
import glob, json, os, re, sys
root = sys.argv[1]
with open(os.path.join(root, "manifest.json"), "r", encoding="utf-8") as f:
    json.load(f)

# Commons.Translations looks keys up flat ("main.devices"), so nested objects
# render as raw keys. Every catalog must be flat and carry the same keys as
# en.json, and every literal t("...") key in the plugin must exist in en.json.
catalogs = {}
for path in sorted(glob.glob(os.path.join(root, "i18n", "*.json"))):
    with open(path, "r", encoding="utf-8") as f:
        data = json.load(f)
    name = os.path.basename(path)
    nested = [k for k, v in data.items() if not isinstance(v, str)]
    if nested:
        sys.exit(f"{name}: values must be strings (flat keys), got objects for {nested}")
    catalogs[name] = set(data)

en = catalogs.get("en.json")
if en is None:
    sys.exit("i18n/en.json is missing")
for name, keys in catalogs.items():
    if keys != en:
        sys.exit(f"{name}: missing {sorted(en - keys)}, extra {sorted(keys - en)}")

used = set()
pattern = re.compile(r"""\bt[rn]?\(\s*["']([A-Za-z0-9_.]+)["']\s*[,)]""")
for path in glob.glob(os.path.join(root, "*.qml")) + glob.glob(os.path.join(root, "*.js")):
    with open(path, "r", encoding="utf-8") as f:
        used.update(pattern.findall(f.read()))
missing = sorted(used - en)
if missing:
    sys.exit(f"keys used in QML/JS but missing from en.json: {missing}")
PY
  then
    ui_ok "JSON files valid, i18n catalogs flat and complete"
  else
    ui_err "Invalid manifest or i18n catalogs in plugins/omarchy"
    failed=true
  fi

  ui_step "Checking daemon_bridge.py syntax..."
  if python3 - "$PLUGIN_SRC/daemon_bridge.py" <<'PY'
import ast, pathlib, sys
path = pathlib.Path(sys.argv[1])
ast.parse(path.read_text(encoding="utf-8"), filename=str(path))
PY
  then
    ui_ok "daemon_bridge.py syntax valid"
  else
    ui_err "daemon_bridge.py has syntax errors"
    failed=true
  fi

  if command -v omarchy-plugin-validate >/dev/null 2>&1; then
    ui_step "Running omarchy-plugin-validate..."
    if omarchy-plugin-validate "$PLUGIN_SRC"; then
      ui_ok "omarchy-plugin-validate passed"
    else
      ui_err "omarchy-plugin-validate failed"
      failed=true
    fi
  else
    ui_warn "omarchy-plugin-validate not installed; skipping manifest schema check"
  fi

  if command -v qmllint >/dev/null 2>&1; then
    ui_step "Running qmllint on QML files..."
    if qmllint "$PLUGIN_SRC"/*.qml; then
      ui_ok "qmllint passed"
    else
      ui_err "qmllint failed"
      failed=true
    fi
  else
    ui_warn "qmllint not installed; skipping QML lint"
  fi

  if [[ "$failed" == "true" ]]; then
    exit 1
  fi
}

subcommand="${1:-}"
if [[ -z "$subcommand" ]]; then
  ui_err "Usage: $0 <install|install-prod|reload|check> [args...]"
  exit 1
fi
shift

case "$subcommand" in
  install) cmd_install "$@" ;;
  install-prod) cmd_install_prod "$@" ;;
  reload) cmd_reload "$@" ;;
  check) cmd_check "$@" ;;
  *)
    ui_err "Unknown subcommand: $subcommand (expected: install, install-prod, reload, check)"
    exit 1
    ;;
esac
