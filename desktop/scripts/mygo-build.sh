#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
CONFIG_FILE="${ROOT_DIR}/desktop/mygo.json"

VERSION="${AIRVOICE_VERSION:-$("${ROOT_DIR}/scripts/resolve-version.sh")}"
VERSION="${VERSION#v}"

BACKUP_FILE="$(mktemp)"
cp "${CONFIG_FILE}" "${BACKUP_FILE}"
cleanup() {
  mv "${BACKUP_FILE}" "${CONFIG_FILE}"
}
trap cleanup EXIT

VERSION="${VERSION}" \
CONFIG_FILE="${CONFIG_FILE}" \
MACOS_SIGNING_IDENTITY="${MACOS_SIGNING_IDENTITY:-}" \
NOTARY_KEYCHAIN_PROFILE="${NOTARY_KEYCHAIN_PROFILE:-}" \
NOTARY_KEYCHAIN="${NOTARY_KEYCHAIN:-}" \
python3 - <<'PY'
import json
import os

path = os.environ["CONFIG_FILE"]
with open(path, "r", encoding="utf-8") as f:
    cfg = json.load(f)

cfg["version"] = os.environ["VERSION"]

signing_identity = os.environ.get("MACOS_SIGNING_IDENTITY", "").strip()
notary_profile = os.environ.get("NOTARY_KEYCHAIN_PROFILE", "").strip()
notary_keychain = os.environ.get("NOTARY_KEYCHAIN", "").strip()

if signing_identity:
    macos = cfg.setdefault("macos", {})
    macos["signingIdentity"] = signing_identity
    if notary_profile:
        notarize = {"keychainProfile": notary_profile}
        if notary_keychain:
            notarize["keychain"] = notary_keychain
        macos["notarize"] = notarize

with open(path, "w", encoding="utf-8") as f:
    json.dump(cfg, f, indent=2, ensure_ascii=False)
    f.write("\n")
PY

cd "${ROOT_DIR}"
go tool mygo build "$@" desktop
