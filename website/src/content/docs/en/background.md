---
title: Background
description: Why Airvoice exists, how it works, and when to use it.
order: 1
---

## Why This Exists

I work daily with a Linux machine and a Mac mini. Voice input support on Linux is poor, and the Mac mini has no built-in microphone — you need a separate voice input device. I didn't want to buy a dedicated mic for occasional dictation, and Bluetooth headsets are unreliable.

My phone already has an excellent microphone with great noise cancellation. And I already use voice keyboards like 豆包输入法 (Doubao IME) on my phone every day. The question was: **how do I get the text from my phone's voice keyboard into whatever app has focus on my desktop?**

That's all Airvoice does. It's a bridge.

## How It Works

```text
Phone (Android or iPhone, voice keyboard)  →  LAN WebSocket (or optional E2E Relay)  →  Desktop (paste at cursor)
```

1. **Desktop:** Run the **Desktop GUI app**, the **Go CLI** (`airvoice`), or the native **Omarchy Shell plugin** on macOS, Linux, or Windows to start a local WebSocket server and display a pairing QR code / link.
2. **Phone:** The Android or iOS app connects by scanning the QR code (or pasting a pairing link). It provides a clean text field and customizable shortcut bar where you use any voice keyboard (豆包输入法, 微信输入法, etc.) to dictate — and can even be triggered remotely from your PC.
3. **When you dismiss the keyboard** (or after 1.5 seconds of idle), the text is sent directly over LAN — or via an optional zero-knowledge E2E Relay when on different networks — and pasted at your cursor position.

By default, **zero data leaves your local network** — no cloud, no accounts. When you need cross-network access (4G/5G, guest/corporate Wi-Fi), you can opt into end-to-end encrypted [Relay Mode](/en/docs/relay-mode/) (self-hostable). Speech recognition is always handled by the voice keyboard on your phone — Airvoice doesn't include its own STT engine.

## When to Use Airvoice

Airvoice is for a **very specific scenario**:

- Your Mac mini or other desktop has no built-in microphone and needs a separate voice input device
- You want to dictate text into any app (editor, terminal, browser, chat) using your phone
- You care about privacy: LAN-first by default, with optional zero-knowledge E2E Relay when off Wi-Fi
- You're on Linux (including Hyprland / Omarchy) where most commercial voice input tools don't work well

**If this isn't your situation, you probably don't need Airvoice.**

## Alternatives

For most people, these tools are a better fit:

| Tool                         | Description                                                     | Best for                                                      |
| :--------------------------- | :-------------------------------------------------------------- | :------------------------------------------------------------ |
| **[TypeLess](https://typeless.com)** | AI-powered voice-to-text for Mac                        | Mac users who want polished, all-in-one voice typing          |
| **豆包输入法** (Doubao IME)  | Voice keyboard with excellent Chinese & English recognition     | Mobile-first voice input, works great standalone              |
| **微信输入法**               | WeChat's voice keyboard                                         | WeChat ecosystem users                                        |
| **讯飞输入法**               | iFlytek's voice keyboard with strong Chinese STT                | Chinese language heavy users                                  |
| **Whisper-based tools**      | Open-source local STT (e.g., whisper.cpp)                       | Users who want fully local, self-hosted speech recognition    |

## Design Decisions

| Topic        | Decision                                                                               |
| :----------- | :------------------------------------------------------------------------------------- |
| Product name | **Airvoice**                                                                           |
| Mobile       | Android (Kotlin/Compose) + iOS (SwiftUI, iOS 17+), with multi-host switching           |
| Desktop      | Go CLI / daemon (`airvoice`), MyGo native Desktop GUI, and Omarchy Shell plugin        |
| Transport    | LAN WebSocket by default; optional dual-mode E2E Relay (`HKDF-SHA256 + AES-256-GCM`)   |
| Pairing      | QR code, copyable link, or `airvoice://pair` deep link with rotatable secrets          |
| Send mode    | Auto-send when keyboard dismisses or text idle 1.5s, plus customizable shortcut bar    |
| Remote voice | Optional PC-triggered phone voice input (`airvoice trigger`, Desktop hotkey, Omarchy)  |
| Multi-line   | Paste as-is, preserve `\n`                                                             |
| Platforms    | macOS, Linux (X11 + Wayland / Hyprland), and Windows                                   |
| STT          | Third-party IME only — we don't do speech recognition                                  |
