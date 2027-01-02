---
title: Quick Start
description: Install Airvoice and get it running.
order: 2
---

Airvoice has two parts: a **desktop host** (Desktop GUI, CLI, or Omarchy Shell plugin) and a **mobile client** (Android or iOS). By default both connect directly over the same Wi‑Fi; if they are on different networks, you can opt into end-to-end encrypted [Relay Mode](/en/docs/relay-mode/).

## 1. Install on your PC

Choose the **Desktop GUI app** or the **CLI**:

### Desktop GUI (macOS / Linux / Windows)

On macOS and Linux, run the one-line installer (verifies signature, avoids macOS Gatekeeper quarantine, and enables in-app updates):

```bash
curl -fsSL https://github.com/yuler/airvoice/releases/latest/download/install.sh | sh
```

Or download `.dmg`, Windows `.exe`, or Linux `.deb` / `.rpm` / `.tar.gz` from [GitHub Releases](https://github.com/yuler/airvoice/releases/latest).

### CLI (macOS / Linux / Windows)

On macOS and Linux:

```bash
curl -fsSL https://airvoice.yuler.cc/install.sh | sh
```

The script downloads the latest release into `~/.local/bin` (`/usr/local/bin` when run as root) and prints the version. On **Omarchy Linux** (when `omarchy-shell` is detected), it also installs the native Omarchy Shell bar widget, app launcher, and `systemd --user` background daemon (`airvoice daemon`) automatically (set `AIRVOICE_NO_OMARCHY=1` to skip).

If you previously installed Airvoice with Homebrew, run `brew uninstall airvoice` first, then reinstall with the curl script above. The Homebrew formula is no longer updated, and `airvoice upgrade` may overwrite the binary in the Cellar.

On Windows, download `airvoice-cli-windows-amd64.exe` from [GitHub Releases](https://github.com/yuler/airvoice/releases/latest), rename it to `airvoice.exe`, and add it to `PATH`.

## 2. Start the Server

- **Desktop GUI / Omarchy Shell:** Open the Airvoice app (or click the Omarchy bar icon) to show your pairing QR code and copyable link.
- **CLI:** Run:

```bash
airvoice
```

A QR code appears in your terminal. Keep it running. (For cross-network use, add `--relay` or `--relay-url <wss-url>`; run `airvoice trigger` to trigger phone dictation from your PC.)

## 3. Install the mobile app

Choose your phone platform:

### Android {#android}

1. Download `airvoice-android-*.apk` from [GitHub Releases](https://github.com/yuler/airvoice/releases/latest).
2. Install the APK (allow installation from unknown sources if Android prompts you).
3. Open Airvoice and scan the QR code (or paste the `airvoice://pair?...` link).

### iOS {#ios}

Install the beta from [TestFlight](https://testflight.apple.com/join/BUEW184x), then open Airvoice and scan the QR code (or paste the pairing link). The app is **not on the App Store**.

Seats in the beta are limited. If it is full, build from source with your Mac instead. It's free — just a regular Apple ID.

**What you need to build from source:**

- Mac with **Xcode 15+** (free from Mac App Store)
- Apple ID signed into Xcode
- iPhone with **iOS 17+**
- USB cable

#### Step 1 — Enable Developer Mode on iPhone

On your iPhone: **Settings → Privacy & Security → Developer Mode** → turn it ON → restart when prompted.

> Don't see it? Connect your iPhone to your Mac with Xcode open first.

#### Step 2 — Get the Source Code

```bash
git clone https://github.com/yuler/airvoice.git
cd airvoice
```

#### Step 3 — Open in Xcode

```bash
open ios/Airvoice.xcodeproj
```

#### Step 4 — Configure Signing

In Xcode:

1. Select the **Airvoice** project → **Airvoice** target
2. Under **Signing & Capabilities**: check **Automatically manage signing**
3. Set **Team** to your Apple ID (sign in if prompted)

#### Step 5 — Build and Install

1. Connect iPhone via USB, unlock it, tap **Trust This Computer**
2. Select your iPhone from the device dropdown in Xcode
3. Press `Cmd + R` to build and install

#### Step 6 — Trust the Developer Certificate

First time only on iPhone: **Settings → General → VPN & Device Management** → find your Apple ID → tap **Trust**.

#### Step 7 — Connect

1. Make sure iPhone and desktop are on the same Wi‑Fi (or enable [Relay Mode](/en/docs/relay-mode/))
2. Open Airvoice on iPhone
3. Scan the QR code from your PC

Done. Speak on your phone — text appears at your cursor on the desktop.
