# PC-Triggered Mobile Voice Input Design

## Overview

Allow the user to start and stop mobile voice input directly from their PC without looking down or reaching for the phone. The PC sends a remote voice command over the existing bidirectional WebSocket channel (LAN or E2E Relay), and the connected phone executes voice input using the best strategy available on its mobile OS:

- **Android**: `AccessibilityService` (`dispatchGesture`) taps a user-calibrated coordinate on any third-party IME's voice button (e.g., Doubao IME, WeChat IME, Sogou, Gboard).
- **iOS**: Built-in `SFSpeechRecognizer` streams recognized text directly into Airvoice's editor as a native fallback (since iOS strictly forbids synthetic taps on third-party keyboards).

On the PC side, v1 uses **Toggle** semantics by default (press once to start speaking, pause to let mobile Auto-Send commit, or press again to stop and send immediately), while the wire protocol supports `start`, `stop`, and `toggle` for future Push-to-Talk expansion.

## Feasibility & OS Constraints

| Platform        | Trigger Third-Party IME | Native In-App Speech API   | Key Constraints                                                                                            |
| --------------- | ----------------------- | -------------------------- | ---------------------------------------------------------------------------------------------------------- |
| Android         | Yes (`Accessibility`)   | Yes (`SpeechRecognizer`)   | Requires one-time Accessibility setup (Android 13+ sideload needs "Allow restricted settings") + screen on |
| iOS             | No (OS sandbox)         | Yes (`SFSpeechRecognizer`) | App must stay in foreground (screen awake); mixed CN/EN accuracy trails LLM-backed 3rd-party Chinese IMEs  |
| PC (macOS/Win)  | Native global hotkey    | —                          | macOS reuses existing Accessibility permission; Windows uses `RegisterHotKey`                              |
| PC (Linux/CLI)  | Local CLI/IPC trigger   | —                          | Wayland restricts app-level global hotkeys; `airvoice trigger` integrates cleanly with WM keybindings      |

## Non-Goals

- Streaming raw audio from phone to PC or running a custom cloud/local ASR engine (keeps Airvoice a lightweight bridge).
- Bypassing iOS sandbox restrictions via Bluetooth HID spoofing or jailbreak APIs.
- Triggering voice input while the phone is locked or Airvoice is backgrounded (relies on existing "Keep Screen Awake" mode on desk).
- Push-to-Talk (press-and-hold) UI in v1 (protocol reserves `start`/`stop`, v1 defaults to `toggle`).

---

## Protocol

### 1. Client Capability Advertisement (`hello` Inbound)

Extend the existing client `hello` frame (`cli/protocol/messages.go`) with an optional `capabilities` array so the PC knows whether a connected phone supports remote voice trigger:

```json
{
  "type": "hello",
  "device": "Pixel 9",
  "app": "android",
  "capabilities": ["voice_trigger"],
  "ts": 1733060000
}
```

### 2. Voice Command (`voice` Outbound: PC → Mobile)

```json
{
  "type": "voice",
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "action": "toggle",
  "ts": 1733060000
}
```

| Field    | Type     | Required | Description                                                               |
| -------- | -------- | -------- | ------------------------------------------------------------------------- |
| `type`   | `string` | Yes      | `"voice"`                                                                 |
| `id`     | `string` | Yes      | Host-generated unique ID for correlating `voice_ack` responses.           |
| `action` | `string` | Yes      | `"toggle"` (v1 default), `"start"`, or `"stop"`.                          |
| `ts`     | `int64`  | No       | Host Unix timestamp.                                                      |

### 3. Voice Acknowledgement (`voice_ack` Inbound: Mobile → PC)

Mobile responds immediately upon handling `voice` so the PC can provide instant eyes-free feedback:

```json
{
  "type": "voice_ack",
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "ok": true,
  "state": "listening",
  "ts": 1733060000
}
```

Failure example:

```json
{
  "type": "voice_ack",
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "ok": false,
  "code": "app_not_in_foreground",
  "message": "Open Airvoice on your phone first",
  "ts": 1733060000
}
```

| Field     | Type     | Required | Description                                                                                 |
| --------- | -------- | -------- | ------------------------------------------------------------------------------------------- |
| `type`    | `string` | Yes      | `"voice_ack"`                                                                               |
| `id`      | `string` | Yes      | Echoes the `voice` command `id`.                                                            |
| `ok`      | `bool`   | Yes      | `true` if the action executed; `false` otherwise.                                           |
| `state`   | `string` | When ok  | Resulting mobile voice state: `"listening"` or `"stopped"`.                                 |
| `code`    | `string` | On error | Machine-readable error code (see table below).                                              |
| `message` | `string` | On error | Human-readable localized or fallback error message for PC notification.                     |

#### Error Codes

| Code                     | Meaning                                                         |
| ------------------------ | --------------------------------------------------------------- |
| `app_not_in_foreground`  | Airvoice is backgrounded or phone screen is locked.             |
| `accessibility_disabled` | Android `AccessibilityService` is not enabled.                  |
| `not_calibrated`         | Android IME voice button coordinate has not been calibrated.    |
| `permission_denied`      | iOS microphone or Speech Recognition permission denied.         |
| `speech_unavailable`     | iOS `SFSpeechRecognizer` is unavailable for the active locale.  |
| `unsupported`            | Client does not support `voice` or the requested `action`.      |

---

## PC Host Design (CLI & Desktop)

### 1. Trigger Entry Points

Both entry points invoke the same host-side dispatcher:

1. **Local CLI / IPC Trigger (`airvoice trigger`)**:
   - Subcommand: `airvoice trigger [--action toggle|start|stop] [--device <name>]`.
   - Talks to the running Airvoice instance (CLI or Desktop) over a localhost-only authenticated endpoint (e.g., `POST http://127.0.0.1:<port>/api/trigger` using the persisted local pairing token in `~/.airvoice/settings.json`).
   - Works uniformly on macOS (Raycast / Karabiner), Windows, and Linux Wayland (Hyprland / Omarchy / GNOME / KDE keybindings) without requiring app-level global hotkey capture.
2. **Desktop Native Global Hotkey (macOS & Windows)**:
   - Configurable shortcut in Desktop Settings (disabled or opt-in default such as `Option+Space` / `Alt+Space` with conflict detection).
   - macOS uses `CGEventTap` / Carbon hotkey API; Windows uses `RegisterHotKey`.

### 2. Multi-Device Routing

When multiple phones are connected to the same host (LAN and/or Relay):

- Filter to clients advertising `"voice_trigger"` capability.
- Default target: the **most recently active** connected device (last device that sent text/key or connected most recently).
- Optional override via `--device <name>` (CLI) or target selector in Desktop UI.
- If no capable device is connected, fail fast with a local error chime and notification.

### 3. Eyes-Free Feedback

Never steal focus from the user's active window:

| Event                     | PC Feedback                                                                   |
| ------------------------- | ----------------------------------------------------------------------------- |
| `voice_ack` (`listening`) | Subtle start chime + tray icon enters active listening pulse/color            |
| `voice_ack` (`stopped`)   | Subtle stop chime + tray icon returns to connected idle state                 |
| `voice_ack` (`ok: false`) | Short error tone + non-focus-stealing OS notification with actionable message |
| Timeout (e.g. 2s no ack)  | Short error tone + notification ("Phone did not respond")                     |

---

## Android Design (AccessibilityService + Calibration)

### 1. Setup & Calibration

- New opt-in section in Settings: **Remote Voice Trigger (PC Hotkey)**.
- Guided setup checks:
  1. Accessibility Service enabled (with inline tip for Android 13+ "Allow restricted settings" for sideloaded APKs).
  2. One-tap **Calibration Overlay**: opens the active IME over the editor and displays a lightweight crosshair/prompt asking the user to tap their IME's voice button once.
- **Stored Calibration**:
  - Normalized screen coordinates `(xRatio, yRatio)` keyed by `(imeId, orientation)` so switching keyboards or rotating screen stays accurate.
  - Default uses a **single point** for both start and stop.
  - Optional **"Separate Stop Button"** calibration in Settings for IMEs whose stop/done button appears at a different position during recording.

### 2. Execution Flow

- **`start` (or `toggle` when idle)**:
  1. Verify Airvoice Activity is resumed/foregrounded; otherwise reply `app_not_in_foreground`.
  2. Verify Accessibility Service is running and current IME is calibrated; otherwise reply `accessibility_disabled` or `not_calibrated`.
  3. Request focus on the editor and ensure the soft keyboard is visible (wait briefly up to ~250ms if keyboard was hidden).
  4. Dispatch a single tap gesture (`dispatchGesture`) at the calibrated start coordinate.
  5. Trigger subtle haptic feedback, set local state to `listening`, and reply `voice_ack` (`ok: true, state: "listening"`).
- **`stop` (or `toggle` when listening)**:
  1. Dispatch a single tap gesture at the stop coordinate (defaults to start coordinate).
  2. Wait briefly (~300ms) for the IME to flush final recognized text into the editor.
  3. Immediately send any non-empty editor text via the existing send pipeline (bypassing the Auto-Send countdown).
  4. Reset local state to `idle` and reply `voice_ack` (`ok: true, state: "stopped"`).
- **Auto-Send Interop**:
  - If the user stops speaking and the IME finishes automatically, Airvoice's existing `AutoSendController` sends the text as usual and resets local remote-voice state back to `idle` (sending an unsolicited state update or letting the next `toggle` treat idle as `start`).

---

## iOS Design (`SFSpeechRecognizer` Fallback)

### 1. Permissions & Settings

- Opt-in toggle in Settings: **Remote Voice Trigger (Native Dictation)** with a clear note explaining that iOS uses Apple's built-in Speech Recognition rather than third-party keyboards.
- Requests `NSMicrophoneUsageDescription` and `NSSpeechRecognitionUsageDescription` only when enabled.
- Supports locale selection (defaults to system locale) and enables on-device recognition (`requiresOnDeviceRecognition` when available) + automatic punctuation (`addsPunctuation = true`).

### 2. Execution Flow

- **`start` (or `toggle` when idle)**:
  1. Verify `scenePhase == .active`; otherwise reply `app_not_in_foreground`.
  2. Verify Microphone + Speech Recognition authorization and recognizer availability; otherwise reply `permission_denied` or `speech_unavailable`.
  3. Start `AVAudioEngine` + `SFSpeechAudioBufferRecognitionRequest`, streaming partial transcripts directly into the existing editor text binding (so Auto-Send and live preview work identically to keyboard input).
  4. Trigger light haptic feedback and reply `voice_ack` (`ok: true, state: "listening"`).
- **`stop` (or `toggle` when listening)**:
  1. Stop `AVAudioEngine` and call `endAudio()` on the recognition request.
  2. Wait briefly for the final result (or use latest partial result after ~300ms timeout) and immediately send non-empty text without waiting for Auto-Send countdown.
  3. Reply `voice_ack` (`ok: true, state: "stopped"`).

---

## Rollout & Child Tasks

Recommended implementation order:

1. **Protocol & Host Trigger (`cli` + `desktop`)**: Add `voice` / `voice_ack` frames, `hello.capabilities`, localhost `/api/trigger` endpoint, `airvoice trigger` CLI command, and PC audio/tray feedback.
2. **Android Accessibility Trigger**: Implement `AirvoiceAccessibilityService`, calibration overlay (single point + optional stop point), and start/stop/send state machine.
3. **Desktop Global Hotkeys**: Add native global hotkey registration and settings UI for macOS and Windows.
4. **iOS Native Dictation Trigger**: Add `SFSpeechRecognizer` engine wired to remote `voice` commands and existing editor/Auto-Send pipeline.
