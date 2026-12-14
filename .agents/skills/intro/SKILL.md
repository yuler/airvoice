---
name: intro
description: Edit the Airvoice intro (Remotion, rebuilt device UIs, synthesized audio, zh/ja/en cloned voice lines) that the website hero plays live with Remotion Player. Use when the user asks to update the intro video, launch video, its localized copy or voiceover, or mise intro:voice / intro:audio / intro:studio.
---

# Intro

The intro is a ~25s launch animation: hook copy, an install card, one persistent `Devices` scene (macOS window + phone) that pairs, dictates, and pastes, then platforms and an outro. It lives in `intro-video/` and is **not rendered to a file**: the website hero (`website/src/components/react/IntroVideo.tsx`) plays the `Intro` composition live with `@remotion/player`, passing `lang` (zh / ja / en) so on-screen copy and the voiceover follow the site language. Spec: `docs/specs/21-intro-video-design.md`.

Every device UI is rebuilt in React. Do not add screen capture: the phone app is native, and iOS Simulator cannot dictate. Text lands on the computer as a paste, because that is what Airvoice does. Do not show third-party keyboard branding.

## Preconditions

- `npm`, `uv` (audio synthesis), `ffmpeg`.
- Only for `intro:voice`: the local tts checkout at `~/macmini-local/tts` (`TTS_DIR` to override); it clones `yuler.sample.wav` through `omni-voice-cli.sh` (see the `local-voice` skill).

## Commands

From the repo root:

```bash
mise run intro:voice    # re-clone every language's spoken line → website/public/voice/{en,zh,ja}.mp3 + voice.json (committed)
mise run intro:audio    # re-synthesize music + SFX → website/public/audio/*.mp3 (committed)
mise run intro:studio   # preview in Remotion Studio (change the `lang` prop in the sidebar)
```

Remotion's public dir is `website/public`, so Studio and the website Player share one copy of the audio, voice clips and `qrcode.svg`. Commit the generated files; the website deploys on push to `main`. There is no `intro.mp4` or poster any more.

## Layout

| Path                                 | Role                                                                    |
| ------------------------------------ | ----------------------------------------------------------------------- |
| `intro-video/src/strings.ts`         | Every on-screen string, accent words and spoken line, per language      |
| `intro-video/src/lang.tsx`           | `LangProvider`, `useCopy()`, `splitText()` (CJK-aware word splitting)   |
| `intro-video/src/voice.ts`           | Clip lengths per language, from `website/public/voice/voice.json`       |
| `intro-video/src/theme.ts`           | `DESIGN.md` colors, fonts, 1920×1080 @ 60fps, `sec()`                   |
| `intro-video/src/scenes/Devices.tsx` | Pair → dictate → paste → LAN only timeline; follows each clip's length  |
| `intro-video/src/devices/`           | `MacWindow`, `TerminalPane`, `EditorPane`, `Phone`                      |
| `intro-video/src/sound.tsx`          | `Music` (ducks under the voice), `Sfx`, `Voice`                         |
| `intro-video/audio/generate.py`      | Synthesizes music + SFX to mp3 in `website/public/audio/`               |
| `intro-video/audio/voice.sh`         | Clones each `spoken:` line, trims silence, writes `voice.json`          |

## Fragile facts

| Pitfall                        | Required approach                                                                 |
| ------------------------------ | --------------------------------------------------------------------------------- |
| Changed a spoken line          | `mise run intro:voice` (regenerates all three and `voice.json`); keep each ≤ 5s   |
| `voice.sh` finds no line       | `spoken:` must stay a single-quoted one-liner per language in `strings.ts`        |
| New language                   | Add it to `LANGS` and `copies`, to `voice.sh`'s loop, and the website locales     |
| Two copies of `remotion`/React | `website/astro.config.mjs` dedupes them; the Player breaks if they split          |
| Tuning a frame                 | `./node_modules/.bin/remotion still src/index.ts Intro /tmp/f.jpg --frame N` in `intro-video/` |
