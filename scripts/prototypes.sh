#!/usr/bin/env bash
# Pick an HTML prototype under prototypes/ and open it in the browser.
# Usage: ./scripts/prototypes.sh [name]

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PROTOTYPES_DIR="$ROOT/prototypes"

usage() {
  cat <<'EOF'
Usage: scripts/prototypes.sh [name]

Select an HTML prototype under prototypes/ and open it in the browser.
If [name] is omitted, opens directly when only one prototype exists,
otherwise shows an interactive gum picker.
EOF
}

if [[ "${1:-}" == "-h" || "${1:-}" == "--help" ]]; then
  usage
  exit 0
fi

if [[ ! -d "$PROTOTYPES_DIR" ]]; then
  echo "Prototypes directory not found: $PROTOTYPES_DIR" >&2
  exit 1
fi

entries=()
while IFS= read -r entry; do
  entries+=("$entry")
done < <(
  {
    for html in "$PROTOTYPES_DIR"/*/index.html; do
      [[ -f "$html" ]] || continue
      basename "$(dirname "$html")"
    done
    for html in "$PROTOTYPES_DIR"/*.html; do
      [[ -f "$html" ]] || continue
      basename "$html"
    done
    for html in "$PROTOTYPES_DIR"/*/*.html; do
      [[ -f "$html" ]] || continue
      [[ "$(basename "$html")" == "index.html" ]] && continue
      dir="$(basename "$(dirname "$html")")"
      file="$(basename "$html")"
      printf '%s/%s\n' "$dir" "$file"
    done
  } | sort -u
)

if [[ ${#entries[@]} -eq 0 ]]; then
  echo "No HTML prototypes found in $PROTOTYPES_DIR" >&2
  exit 1
fi

if [[ $# -gt 0 ]]; then
  selected="${1#prototypes/}"
  selected="${selected%/}"
elif [[ ${#entries[@]} -eq 1 ]]; then
  selected="${entries[0]}"
else
  if ! command -v gum >/dev/null 2>&1; then
    echo "gum is required for interactive selection. Run 'mise install' or pass a prototype name." >&2
    exit 1
  fi
  selected="$(gum choose --header "Select a prototype to open:" "${entries[@]}")" || exit 0
  [[ -n "$selected" ]] || exit 0
fi

if [[ -f "$PROTOTYPES_DIR/$selected/index.html" ]]; then
  target="$PROTOTYPES_DIR/$selected/index.html"
elif [[ -f "$PROTOTYPES_DIR/$selected" && "$selected" == *.html ]]; then
  target="$PROTOTYPES_DIR/$selected"
elif [[ -f "$PROTOTYPES_DIR/$selected.html" ]]; then
  target="$PROTOTYPES_DIR/$selected.html"
else
  echo "Prototype not found: $selected" >&2
  echo "Available prototypes:" >&2
  printf '  %s\n' "${entries[@]}" >&2
  exit 1
fi

if command -v open >/dev/null 2>&1; then
  open "$target"
elif command -v xdg-open >/dev/null 2>&1; then
  if command -v setsid >/dev/null 2>&1; then
    setsid xdg-open "$target" </dev/null >/dev/null 2>&1 &
  else
    nohup xdg-open "$target" </dev/null >/dev/null 2>&1 &
  fi
  disown 2>/dev/null || true
else
  echo "No browser opener found (expected 'open' or 'xdg-open'). Open manually: $target" >&2
  exit 1
fi
