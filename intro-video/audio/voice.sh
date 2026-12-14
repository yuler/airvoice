#!/usr/bin/env bash
# Clone each language's spoken line from src/strings.ts into ../website/public/voice/<lang>.mp3 and
# record the clip lengths in voice.json (needs the local tts checkout, see the local-voice skill).
set -euo pipefail

cd "$(dirname "$0")/.."
TTS_DIR="${TTS_DIR:-$HOME/macmini-local/tts}"
OUT="$PWD/../website/public/voice"
mkdir -p "$OUT"

trim="silenceremove=start_periods=1:start_threshold=-45dB"
json="{"
for lang in en zh ja; do
  text="$(python3 - "$lang" <<'PY'
import re, sys
src = open("src/strings.ts").read()
block = src.split(f"  {sys.argv[1]}: {{")[1]
print(re.search(r"spoken: '(.*)',", block).group(1))
PY
)"
  raw="$(mktemp -d)/voice.wav"
  (cd "$TTS_DIR" && ./omni-voice-cli.sh --text "$text" --output "$raw" --ref-audio ./yuler.sample.wav)
  ffmpeg -y -loglevel error -i "$raw" -af "$trim,areverse,$trim,areverse,loudnorm=I=-16:TP=-1.5:LRA=11" -ar 44100 -b:a 96k "$OUT/$lang.mp3"
  secs="$(ffprobe -v error -show_entries format=duration -of csv=p=0 "$OUT/$lang.mp3")"
  printf '%s: %ss\n' "$lang" "$secs"
  json="$json\"$lang\": $(printf '%.2f' "$secs"),"
done
printf '%s}\n' "${json%,}" > "$OUT/voice.json"
