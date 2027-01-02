---
title: Development
description: Set up the development environment and contribute.
order: 3
---

## Prerequisites

- [mise](https://mise.run) — tool version manager
- Git

`mise` installs the pinned versions of Go, Node.js, gum, Swift/XcodeGen (macOS), greenlight, and codex automatically.

## Setup

```bash
git clone https://github.com/yuler/airvoice.git
cd airvoice
mise trust
mise install
mise run setup
```

## Project Structure

```text
airvoice/
├── cli/              # Go CLI, daemon, E2E relay client, history, & paste backends
├── desktop/          # Desktop app (MyGo Native UI)
├── plugins/omarchy/  # Native Omarchy Shell (Quickshell) bar-widget plugin
├── relay/            # Zero-knowledge WebSocket relay server & /stats /admin
├── cmd/              # Standalone binaries (cmd/airvoice-relay)
├── deploy/           # Docker Compose + Caddy configs for self-hosting the relay
├── android/          # Android Kotlin/Compose app
├── ios/              # iOS SwiftUI app
├── website/          # Documentation & download site (Astro + React)
├── intro-video/      # Remotion intro video composition
├── prototypes/       # Throwaway UI/interaction prototypes
├── docs/             # Architecture, background, specs, and plans
├── scripts/          # Build, XcodeGen, dev-switch, and deploy scripts
├── mise.toml         # Task runner + pinned tool versions
└── go.mod
```

## Common Tasks

| Task                         | Command                     |
| :--------------------------- | :-------------------------- |
| Setup tools & deps           | `mise run setup`            |
| Build CLI                    | `mise run cli:build`        |
| Run CLI server               | `mise run cli:dev`          |
| Run CLI tests                | `mise run cli:test`         |
| Run Desktop GUI (dev)        | `mise run desktop:dev`      |
| Build Desktop GUI            | `mise run desktop:build`    |
| Run Desktop tests            | `mise run desktop:test`     |
| Check paste permissions      | `mise run doctor`           |
| Build Android (debug APK)    | `mise run android:build`    |
| Install Android (USB)        | `mise run android:install`  |
| Build iOS (simulator)        | `mise run ios:dev`          |
| Build iOS (device)           | `mise run ios:build`        |
| Install iOS (USB)            | `mise run ios:device`       |
| Docs dev server              | `mise run website:dev`      |
| Build docs                   | `mise run website:build`    |
| Preview intro video          | `mise run intro:studio`     |
| Switch to local dev (Linux)  | `mise run dev:local`        |
| Restore prod build (Linux)   | `mise run dev:prod`         |
| Check dev/prod status        | `mise run dev:status`       |
| Check Omarchy plugin         | `mise run omarchy:check`    |
| Deploy official relay        | `mise run relay:deploy`     |
| Bump version tag             | `mise bump`                 |

## Android Development

Requires JDK (Android Studio JBR works). Build a debug APK:

```bash
mise run android:build
```

The APK is at `android/app/build/outputs/apk/debug/app-debug.apk`. Release builds are published on [GitHub Releases](https://github.com/yuler/airvoice/releases/latest) as `airvoice-android-*.apk`.

## iOS Development

Open the project in Xcode:

```bash
open ios/Airvoice.xcodeproj
```

The project uses [XcodeGen](https://github.com/yonaskolb/XcodeGen) to generate `Airvoice.xcodeproj` from `ios/project.yml`. If you modify project settings, edit `ios/project.yml` and regenerate with `./scripts/ios-xcodegen.sh` (exports `APP_VERSION` / `APP_BUILD` from `AIRVOICE_VERSION` or the latest `v*` Git tag). Do not run `xcodegen` alone.

```bash
./scripts/ios-xcodegen.sh
```

### Signing

For device builds, create your signing config:

```bash
cp ios/Signing.xcconfig.example ios/Signing.xcconfig
```

Edit `ios/Signing.xcconfig` and set `DEVELOPMENT_TEAM` to your Apple Team ID (find it in Xcode → Settings → Accounts).

## Version & Releases

Git tags (`vX.Y.Z`) are the canonical source of truth for product versions. Apps and CI resolve the version at build time via `AIRVOICE_VERSION` or the latest `v*` tag — do not copy it into `package.json` or source files.

Merges/pushes to `main` automatically cut a new release tag after CI passes: `patch` by default, `[minor]` or `[major]` in a commit message / PR title to bump higher, or `[skip release]` in the `HEAD` commit subject to skip. You can also dispatch the `Release` workflow manually or run `mise bump` locally to create and push a tag.

iOS `CFBundleVersion` and Android `versionCode` are derived as `major * 1000000 + minor * 1000 + patch`.
