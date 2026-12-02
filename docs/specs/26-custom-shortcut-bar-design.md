# Custom Shortcut Bar Design

## Overview

Add a single-row, horizontally scrollable **Custom Shortcut Bar** to the Airvoice mobile apps (iOS & Android) paired with cross-platform keystroke execution on the PC host (macOS, Linux, Windows).

Inspired by Termius / UU Remote, the bar gives users one-tap access to single keys (`Enter`, `Esc`, `Tab`, arrows, etc.) and key combinations (`⌘C`, `Ctrl+D`, `Alt+Tab`, etc.) organized into **three OS-specific groups** (`macOS`, `Linux`, `Windows`). Each group ships with curated defaults and a recommended shortcut catalog, and users can reorder, remove, add from recommendations, or create custom combinations.

## Non-Goals

- Sticky / latched modifier keys (no modifier-hold mode).
- Auto-Enter after sending text (kept out of scope to avoid accidental sends).
- Multi-step macros or text snippets.
- Syncing shortcut configurations across devices or from PC to mobile.

---

## Protocol

### 1. Host Handshake (`hello` Outbound)

Extend the existing `hello` reply from PC (`cli/protocol/messages.go`) with two optional fields (backward-compatible with older clients and hosts):

```json
{
  "type": "hello",
  "host": "MacBook-Pro",
  "version": "1.5.0",
  "os": "darwin",
  "capabilities": ["key"],
  "ts": 1733060000
}
```

| Field          | Type       | Description                                                                   |
| -------------- | ---------- | ----------------------------------------------------------------------------- |
| `os`           | `string`   | `runtime.GOOS` value: `"darwin"`, `"linux"`, or `"windows"`.                  |
| `capabilities` | `[]string` | Advertised host features. Presence of `"key"` indicates `type: "key"` support. |

### 2. Key Event (`key` Inbound)

Add a new inbound message type `"key"`:

```json
{
  "type": "key",
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "key": "c",
  "modifiers": ["cmd"],
  "ts": 1733060000
}
```

| Field       | Type       | Required | Description                                                          |
| ----------- | ---------- | -------- | -------------------------------------------------------------------- |
| `type`      | `string`   | Yes      | `"key"`                                                              |
| `id`        | `string`   | Yes      | Client-generated unique ID for correlating `ack` responses.          |
| `key`       | `string`   | Yes      | Canonical lowercase key identifier (see Key Vocabulary below).       |
| `modifiers` | `[]string` | No       | Optional canonical modifiers: `"cmd"`, `"ctrl"`, `"alt"`, `"shift"`. |
| `ts`        | `int64`    | No       | Client Unix timestamp.                                               |

### 3. Acknowledgement (`ack` Outbound)

Reuses the existing `ack` frame (`type: "ack"`, `id`, `ok`, `code`, `message`).

New error code constant:
- `invalid_key`: unknown key or modifier sent by client.

Existing error codes also apply:
- `accessibility_permission`: macOS Accessibility permission denied.
- `queue_full`: pending action queue is full.
- `paster_unavailable`: key sender / paster not initialized.

### 4. Ordering & Queuing

`key` messages share the exact same bounded FIFO queue (`pasteQueue`) and mutex (`pasteMu`) as `text` messages in `cli/server/processor.go`. This guarantees that sending text followed immediately by tapping `Enter` always pastes the text before pressing `Enter`.

---

## Canonical Key Vocabulary

All platforms map to and from these canonical lowercase names:

| Category | Canonical Values                                                                                                      |
| -------- | --------------------------------------------------------------------------------------------------------------------- |
| Modifier | `cmd` (macOS ⌘ / Win / Super), `ctrl`, `alt` (macOS ⌥ / Alt), `shift`                                                |
| Control  | `enter`, `escape`, `tab`, `backspace`, `delete`, `space`, `up`, `down`, `left`, `right`, `home`, `end`, `pageup`, `pagedown` |
| Letters  | `a` – `z`                                                                                                             |
| Digits   | `0` – `9`                                                                                                             |
| Function | `f1` – `f12`                                                                                                          |
| Symbols  | `-`, `=`, `[`, `]`, `\`, `;`, `'`, `,`, `.`, `/`, `` ` ``                                                             |

---

## PC Execution (`cli/paste`)

Extend `paste.Paster` (or introduce a `KeySender` interface implemented by all platform pasters) with:

```go
type KeyCombo struct {
    Key       string
    Modifiers []string
}

SendKey(combo KeyCombo) error
```

| Platform       | Mechanism                                                                                                               |
| -------------- | ----------------------------------------------------------------------------------------------------------------------- |
| macOS          | `osascript` → `tell application "System Events" to key code <vk> using {<mods>}` (virtual key codes avoid IME issues). |
| Linux (X11)    | `xdotool key --clearmodifiers <mod>+<keysym>` (e.g. `ctrl+c`, `Return`, `Super_L+d`).                                   |
| Linux (Hyprland) | `hyprctl dispatch` `hl.dsp.send_shortcut({ mods = "...", key = "...", window = "activewindow" })`.                    |
| Linux (Wayland) | `ydotool key <evdev_codes>` (press modifiers, press/release key, release modifiers via Linux input event codes).       |
| Windows        | Win32 `user32.dll` `SendInput` via `syscall` (native Go, zero PowerShell startup latency, supports `Win` key & all combos). |

All inputs are validated against the canonical allowlist before constructing any OS command or syscall.

---

## Mobile UX & Data Model (iOS & Android)

### 1. Placement & Visual Design

Follow `DESIGN.md` monochrome + flat surface tokens:
- Placed on `HomeView` / `HomeScreen` directly **between `editorSection` and the Send button**.
- Single-row `ScrollView(.horizontal)` / `LazyRow` with compact pill/rounded-md key chips (`height: 34–36dp/pt`, `rounded.md`, `secondaryBackground` fill, `1px` `border` stroke, `primaryText` label).
- Remains visible whether the software keyboard is open or dismissed.
- Disabled (30% opacity) when disconnected; enabled when connected.
- At the trailing edge of the row, a compact edit icon button (`slider.horizontal.3` / `Edit` icon) opens the Shortcut Editor sheet.
- Settings sheet includes:
  - Toggle: **Show shortcut bar** (default: `true`).
  - Navigation row: **Shortcut keys** → opens the Shortcut Editor sheet.
  - Optional **Default OS group** selector (used when disconnected or when connected to a legacy PC that does not report `os`).

### 2. Rapid Tap & Feedback

- Tapping a shortcut chip immediately sends a `type: "key"` frame over the active LAN/Relay connection without blocking on `autoSend.inFlight` or previous key `ack`s.
- Triggers light haptic feedback on tap.
- Does not modify or clear the text editor draft.
- If the connected host does not advertise `"key"` in `capabilities` (legacy PC), tapping shows a non-intrusive toast informing the user to update Airvoice on PC.
- If the host returns an error `ack` (e.g., `accessibility_permission`), display the error toast just like text send errors.

### 3. OS Groups & Presets

Three independent groups keyed by `ShortcutOS`: `macos`, `linux`, `windows`.

- **Auto-switching**: When `hello` includes `os`, map `"darwin" -> macos`, `"linux" -> linux`, `"windows" -> windows`. Otherwise fall back to the user's configured default OS group (defaults to `macos`).
- **Persistence**: Serialized as JSON in `UserDefaults` (iOS) / `SharedPreferences` (Android), stored per OS group.

#### Default Presets

| OS Group | Default Bar Keys (in order)                                                    |
| -------- | ------------------------------------------------------------------------------ |
| macOS    | `Enter`, `Esc`, `Tab`, `⌘C`, `⌘V`, `⌘Z`, `⌘A`, `⌃C`                           |
| Linux    | `Enter`, `Esc`, `Tab`, `Ctrl+C`, `Ctrl+D`, `Ctrl+V`, `Ctrl+Z`, `Ctrl+L`        |
| Windows  | `Enter`, `Esc`, `Tab`, `Ctrl+C`, `Ctrl+V`, `Ctrl+Z`, `Ctrl+A`, `Alt+Tab`       |

#### Recommended Catalog (One-Tap Add per OS)

| OS Group | Additional Recommended Keys                                                                                             |
| -------- | ----------------------------------------------------------------------------------------------------------------------- |
| macOS    | `⌘D`, `⌘S`, `⌘W`, `⌘⇧Z`, `⌘↵`, `⇧Tab`, `⌃D`, `⌃L`, `⌫`, `Space`, `↑`, `↓`, `←`, `→`                                    |
| Linux    | `Ctrl+A`, `Ctrl+S`, `Ctrl+R`, `Ctrl+Shift+C`, `Ctrl+Shift+V`, `⇧Tab`, `⌫`, `Space`, `↑`, `↓`, `←`, `→`                 |
| Windows  | `Ctrl+S`, `Ctrl+Y`, `Ctrl+W`, `Ctrl+Enter`, `Win+D`, `Win+Tab`, `⇧Tab`, `⌫`, `Space`, `↑`, `↓`, `←`, `→`               |

### 4. Shortcut Editor Sheet

Accessible from the shortcut bar's trailing edit button and from Settings:
- Top segmented picker / tabs: **macOS** | **Linux** | **Windows** (defaults to the currently active OS group).
- **Current Keys list**: drag-to-reorder + delete button / swipe-to-delete.
- **Recommended section**: horizontally/grid chips for recommended keys not yet in the group; tap `+` to append.
- **Add Custom Shortcut**: modal/inline builder with:
  - Multi-select modifier chips (`⌘`/`Win`/`Super`, `Ctrl`, `⌥`/`Alt`, `Shift`) labeled according to the selected OS tab.
  - Primary key picker grouped by category (Control, Letters, Digits, Function, Symbols).
  - Optional custom display label (defaults to formatted combo, e.g. `⌘⇧P` or `Ctrl+Shift+P`).
- **Reset to Defaults**: button with confirmation to restore the active OS group's defaults.
