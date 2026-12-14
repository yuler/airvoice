---
title: アーキテクチャ
description: システム設計、リポジトリ構成、通信プロトコル。
order: 4
---

## システム概要

```text
┌────────────────────────────────────────────────────────────┐
│  Mobile clients                                            │
│  Android (Compose) / iOS (SwiftUI)                         │
│  Onboarding → QR Scanner → Home (TextEditor + voice IME) │
│       │                                                    │
│       │  WebSocket / JSON (LAN)                            │
└───────┼────────────────────────────────────────────────────┘
        ▼
┌────────────────────────────────────────────────────────────┐
│  airvoice CLI (Go)                                         │
│  QR pairing │ WS server │ token auth │ paste injection     │
└────────────────────────────────────────────────────────────┘
        ▼
   Focused app on macOS / Linux / Windows (any text field)
```

**データの流れ：** IME が `TextEditor` に書き込む → モバイル側が自動送信 → `{type:"text"}` → Go CLI → クリップボード + 合成した Cmd/Ctrl+V → カーソル位置。

## Go パッケージ

| パッケージ | 役割 |
|------------|------|
| `cli`（`main`） | エントリポイント：デフォルトのサーバー、`settings`、`token refresh`、`version`。ペアリング・サーバー・貼り付けを結線 |
| `cli/config` | `~/.airvoice/settings.json` の読み書き、永続化されたペアリングトークン |
| `cli/protocol` | 受信・送信の JSON メッセージ型 |
| `cli/pairing` | LAN IP、QR ペイロードの生成、ターミナルでの QR 描画 |
| `cli/server` | `/health`、`/ws`、トークン認証、hello/text/ping ハンドラ、単一クライアントのハブ |
| `cli/paste` | プラットフォーム別の貼り付け：クリップボード + 合成した貼り付けキー |

## 貼り付けバックエンド

| OS | 判定 | クリップボード | キー入力 | 依存 |
|----|------|----------------|----------|------|
| macOS | `GOOS=darwin` | `pbcopy` | `osascript` Cmd+V | アクセシビリティ権限 |
| Linux X11 | wayland 以外 | `xclip` | `xdotool ctrl+v` | `xclip`、`xdotool` |
| Linux Wayland | `XDG_SESSION_TYPE=wayland` または `WAYLAND_DISPLAY` | `wl-copy` | `ydotool` Ctrl+V スキャンコード | `wl-clipboard`、`ydotool`、`ydotoold` |
| Windows | `GOOS=windows` | PowerShell `Set-Clipboard` | `WScript.Shell` Ctrl+V | Windows PowerShell 5.x |

## 通信プロトコル

トランスポート：**WebSocket**、JSON テキストフレーム。デフォルトでは LAN 内で直接通信し、リレー有効時は **HKDF-SHA256 + AES-256-GCM** の `e2e` 暗号化エンベロープでゼロ知識リレー経由で転送します（詳しくは [リレーモード](/ja/docs/relay-mode/) を参照）。

### ペアリング QR のペイロード

**LAN のみ（`v: 1`）：**

```json
{ "v": 1, "ws": "ws://192.168.1.42:7654/ws", "token": "uuid" }
```

**LAN + リレー両対応（`v: 2`、`airvoice://pair?...` リンク形式にも対応）：**

```json
{
  "v": 2,
  "mode": "relay",
  "ws": "wss://relay-airvoice.yuler.cc/ws",
  "key": "<43-char base64url 32-byte relayKey>",
  "lanWs": "ws://192.168.1.42:7654/ws",
  "token": "uuid"
}
```

### クライアント → サーバー

```json
{ "type": "hello", "device": "iPhone", "app": "0.1.0" }
{ "type": "text", "id": "uuid", "content": "你好\n世界", "ts": 1710000000 }
{ "type": "ping" }
```

### サーバー → クライアント

```json
{ "type": "hello", "host": "my-mac", "version": "0.1.0" }
{ "type": "ack", "id": "uuid", "ok": true }
{ "type": "ack", "id": "uuid", "ok": false, "message": "paste failed: ..." }
{ "type": "pong" }
```

## 依存関係

**Go：** `github.com/gorilla/websocket`、`github.com/google/uuid`、`github.com/mdp/qrterminal/v3`

**Android：** Kotlin、Jetpack Compose、OkHttp、CameraX + ML Kit（QR スキャン）。

**iOS：** SwiftUI、VisionKit（iOS 17+）。サードパーティ製の WebSocket ライブラリは不使用。
