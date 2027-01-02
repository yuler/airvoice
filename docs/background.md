# Background

## Problem

Desktop setups often lack a reliable microphone: no mic on a tower PC, flaky Bluetooth headsets, or you want to pace around and dictate while your eyes stay on the monitor. A phone is already a better mic with stronger noise cancellation. The gap is getting recognized **text** into whatever app has focus on macOS, Linux, or Windows.

## Inspiration

This project started from a [Gemini conversation](https://gemini.google.com/share/62257304d6bd) exploring remote voice input: phone as mic, PC as receiver, solving scenarios where wiring a mic into the desktop is awkward.

## Product idea

**Airvoice is a bridge, not a speech engine.**

- **Mobile (iOS & Android):** Minimalist text input and shortcut bar; dictate using the voice keyboard you already trust (e.g., **豆包输入法**, **微信输入法**, or native dictation) without being locked into a proprietary STT engine.
- **Desktop (CLI, Desktop GUI & Omarchy Shell):** Go CLI (`airvoice`), MyGo native Desktop GUI, and native Omarchy Shell bar widget on macOS, Linux, and Windows; receives text over LAN WebSocket (or optional E2E Relay) and pastes at the cursor.
- **No custom STT** — leverage existing mobile IME quality instead of training or hosting speech models.

## Why not existing tools?

| Approach           | Examples                                                                  | Limitation                                            |
| :----------------- | :------------------------------------------------------------------------ | :---------------------------------------------------- |
| Virtual microphone | [WO Mic](https://wolicheng.com), [AudioRelay](https://audiorelay.net)     | Kernel drivers / audio plumbing; not a text bridge    |
| Cross-screen IME   | [讯飞输入法](https://srf.xunfei.cn)                                        | Cloud-only, IME lock-in, poor Linux support           |
| Remote control     | [Unified Remote](https://www.unifiedremote.com)                           | Remote-first, not a focused voice-typing bridge       |

**Airvoice differentiation:** LAN-first with optional zero-knowledge E2E Relay, first-class Linux/macOS/Windows support, no custom STT lock-in — use the keyboard you already trust.

## Core design decisions

| Topic        | Decision                                                                                  |
| :----------- | :---------------------------------------------------------------------------------------- |
| Product name | **Airvoice**                                                                              |
| Mobile       | iOS (SwiftUI) and Android (Kotlin + Jetpack Compose), supporting multi-host pairing       |
| Desktop      | Go CLI / daemon (`airvoice`), MyGo native Desktop GUI, and Omarchy Shell plugin           |
| Transport    | LAN WebSocket by default (zero outbound traffic); opt-in dual-mode E2E Relay (`HKDF+GCM`) |
| Pairing      | QR code, copyable link, or `airvoice://pair` deep link with persisted rotatable secrets   |
| Send mode    | Auto-send when keyboard dismisses or text idle 1.5 s, plus customizable shortcut bar      |
| Remote voice | Optional PC-triggered voice input (`airvoice trigger`, Desktop hotkey, Omarchy IPC)       |
| Multi-line   | Paste as-is, preserve `\n`                                                                |
| Platforms    | macOS, Linux (X11 + Wayland / Hyprland), and Windows                                      |
| STT          | Third-party voice IMEs / system dictation only                                            |

## Interaction model

```text
[PC]    airvoice (CLI / Desktop / Omarchy)  →  QR or airvoice://pair link
[Phone] Scan QR or open link                →  WebSocket connected (LAN-first, Relay fallback)
[PC]    (Optional) Press global hotkey / `airvoice trigger` to start phone dictation
[Phone] Dictate via voice IME               →  confirm on IME
[Phone] Auto-send when idle / keyboard hides (or tap shortcut bar keys)
[PC]    Paste at cursor (or inject key)     →  ack + SQLite history & usage stats
[Phone] Haptic + status feedback, clear field
```

## Risks & mitigations

| Risk                                    | Mitigation                                                                          |
| :-------------------------------------- | :---------------------------------------------------------------------------------- |
| Mobile background / OS mic restrictions | Foreground voice session + explicit `voice_ack` error codes and user guidance       |
| Paste blocked (terminal, secure fields) | Structured `ack` error codes (`accessibility_permission`, etc.) + clipboard fallback |
| Linux Wayland fragmentation             | Native Hyprland Lua shortcut dispatch + `ydotool` fallback + `airvoice doctor`      |
| IME streams partial text                | 1.5 s debounce + dedup + in-flight lock                                             |
| Auto-send while editing                 | Reset debounce on text change / refocus                                             |
| Cross-network / isolated Wi-Fi          | Dual-mode LAN + E2E encrypted Relay with automatic Wi-Fi switch-back                |

## Evolution from MVP

Airvoice started as an iOS-only, LAN-only, macOS/Linux CLI MVP. Since then it has expanded to include:

- **Shipped:** Android client, Windows host support, MyGo native Desktop GUI, Omarchy Shell native plugin + `systemd --user` daemon, zero-knowledge E2E Relay mode (self-hostable + official demo relay), multi-host pairing, custom shortcut bar, PC-triggered remote voice input, and SQLite history & usage statistics.
- **Still intentionally out of scope:** Custom STT model hosting, virtual microphone kernel drivers, and per-character real-time streaming.
