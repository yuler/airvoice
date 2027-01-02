---
title: アーキテクチャ
description: システム設計、リポジトリ構成、通信プロトコル。
order: 4
---

## システム概要

Airvoice は **LAN のみ**（デフォルト、外部通信ゼロ）と、別ネットワーク・モバイル回線・クライアント分離 Wi-Fi 向けの **デュアルモード（LAN + E2E リレー）** の 2 つの通信モードをサポートしています。

```text
┌─────────────────────────────────────────────────────────────────────────┐
│  モバイルクライアント: Android (Compose) / iOS (SwiftUI)                │
│  QR / リンク / Deep Link -> マルチホスト画面 (TextEditor + ショートカット)│
│  音声 IME + PC からのリモート音声起動 | LAN 優先 -> リレーフォールバック │
└───────────────┬─────────────────────────────────────────┬───────────────┘
                │                                         │
                │ 直接 WS / JSON (LAN)                    │ WSS + E2E 暗号文
                │                                         ▼
                │                          ┌──────────────────────────────┐
                │                          │ airvoice-relay (ゼロ知識)     │
                │                          │ 暗号化 e2e フレームを透過転送 │
                │                          │ クォータ制御・スロット認証    │
                │                          └──────────────┬───────────────┘
                │                                         │ WSS + E2E 暗号文
                ▼                                         ▼
┌─────────────────────────────────────────────────────────────────────────┐
│  ホスト: airvoice CLI / daemon (Go)  |  デスクトップ GUI (MyGo)         │
│  ローカル WS サーバー (複数クライアント) + 任意の E2E リレークライアント│
│  Omarchy Shell プラグイン (Unix Socket + SSE) | SQLite 履歴・統計       │
│  Token / relayKey 認証 | QR & ペアリングリンク | 貼り付け & キー注入    │
└────────────────────────────────────┬────────────────────────────────────┘
                                     ▼
        macOS / Linux / Windows 上でフォーカス中の任意のテキスト入力欄
```

**データの流れ：**
- **スマホ → PC：** 音声 IME が `TextEditor` に書き込む → モバイル側が自動送信（またはショートカットバー操作）→ `{type:"text"}` / `{type:"key"}` → Go ホスト → クリップボード + 合成 Cmd/Ctrl+V（または合成ショートカットキー）→ カーソル位置へ入力され、`~/.airvoice/history.db` に記録されます。
- **PC → スマホ：** グローバルホットキー、`airvoice trigger`、`POST /api/trigger`、または Omarchy パネル操作 → `{type:"voice_trigger"}` → スマホ側で音声入力を起動し `{type:"voice_ack"}` を返します。

## Go パッケージ

| パッケージ           | 役割                                                                                                    |
| :------------------- | :------------------------------------------------------------------------------------------------------ |
| `cli`（`main`）      | エントリポイント：LAN サーバー、`--relay`/`--relay-url`、`daemon`、`omarchy`、`trigger`、`stats`、`history`、`settings`、`token`、`doctor`、`upgrade` |
| `cli/config`         | `~/.airvoice/settings.json` の読み書き、3 段階 `relayMode`、認証情報のローテーションとファイル監視      |
| `cli/daemon`         | Unix Socket HTTP + SSE API（`/status`、`/pairing`、`/history`、`/stats`、`/config`、`/trigger`、`/events`）を提供する常駐デーモン |
| `cli/e2e`            | HKDF-SHA256 鍵導出、AAD 付き AES-256-GCM 暗号化エンベロープ、`SessionGuard` リプレイ対策                |
| `cli/firewall`       | Linux の UFW / `firewalld` を検出し、LAN ポート遮断時に警告                                             |
| `cli/history`        | SQLite（`~/.airvoice/history.db`）への履歴保存と使用統計の集計                                          |
| `cli/instance`       | 単一インスタンスロックとローカル CLI サブコマンド向けの稼働ポート検出                                   |
| `cli/notify`         | バックグラウンドイベントや音声起動エラーのデスクトップ通知                                              |
| `cli/omarchy`        | 埋め込み済み `plugins/omarchy/` バンドルと Omarchy Shell / `systemd --user` インストーラー              |
| `cli/pairing`        | LAN IP 検出、`v: 1` / ハイブリッド `v: 2` ペイロード（`id`/`name` 含む）、`airvoice://pair?...` URI、QR |
| `cli/paste`          | プラットフォーム別の貼り付けおよびカスタムショートカットキー注入バックエンド                            |
| `cli/protocol`       | アプリケーション JSON メッセージ型（`hello`、`text`、`key`、`voice_trigger`、`voice_ack`、`ack`、`ping`、`pong`） |
| `cli/relayclient`    | ホスト側アウトバウンド E2E リレークライアント、音声トリガー転送、指数バックオフ再接続                   |
| `cli/server`         | ローカル `/health`、`/ws`、`POST /api/trigger`、トークン認証、複数クライアントハブ（デフォルト最大 16） |
| `cli/upgrade`        | GitHub Releases からのセルフアップデートと日次バックグラウンド更新確認                                  |
| `relay`              | ゼロ知識ルームハブ（`SHA-256(auth)` スロット所有権）、メモリ内クォータ制御、`/stats` & `/admin`         |
| `cmd/airvoice-relay` | スタンドアロンリレーサーバーのバイナリエントリポイント                                                  |

## 貼り付けバックエンド

| OS            | 判定                                            | クリップボード             | キー入力                                            | 依存                                 |
| :------------ | :---------------------------------------------- | :------------------------- | :-------------------------------------------------- | :----------------------------------- |
| macOS         | `GOOS=darwin`                                   | `pbcopy`                   | `osascript` / CGEvent Cmd+V & ショートカット        | アクセシビリティ権限                 |
| Linux X11     | Wayland 以外                                    | `xclip`                    | `xdotool`                                           | `xclip`、`xdotool`                   |
| Linux Wayland | `XDG_SESSION_TYPE=wayland` または `WAYLAND_DISPLAY` | `wl-copy`              | `hyprctl dispatch hl.dsp.send_shortcut` / `ydotool` | `wl-clipboard`、`ydotool`（非 Hypr） |
| Windows       | `GOOS=windows`                                  | PowerShell `Set-Clipboard` | `WScript.Shell` / Win32 SendInput                   | Windows PowerShell 5.x               |

## 通信プロトコル

トランスポート：**WebSocket**、JSON テキストフレーム。デフォルトでは LAN 内で直接通信し、リレー有効時は **HKDF-SHA256 + AES-256-GCM** の `e2e` 暗号化エンベロープでゼロ知識リレー経由で転送します（詳しくは [リレーモード](/ja/docs/relay-mode/) を参照）。

### ペアリング QR のペイロード

**LAN のみ（`v: 1`）：**

```json
{ "v": 1, "ws": "ws://192.168.1.42:7654/ws", "token": "uuid", "id": "host-id", "name": "my-mac" }
```

**LAN + リレー両対応（`v: 2`、`airvoice://pair?...` リンク形式にも対応）：**

```json
{
  "v": 2,
  "mode": "relay",
  "ws": "wss://relay-airvoice.yuler.cc/ws",
  "key": "<43-char base64url 32-byte relayKey>",
  "auth": "<任意のセルフホストリレー認証キー>",
  "lanWs": "ws://192.168.1.42:7654/ws",
  "token": "uuid",
  "id": "host-id",
  "name": "my-mac"
}
```

### クライアント → サーバー

```json
{ "type": "hello", "device": "iPhone", "app": "0.6.42", "capabilities": ["key", "voice_trigger"], "ts": 1710000000 }
{ "type": "text", "id": "uuid", "content": "你好\n世界", "ts": 1710000000 }
{ "type": "key", "id": "uuid", "key": "enter", "modifiers": ["cmd"], "ts": 1710000000 }
{ "type": "voice_ack", "id": "uuid", "ok": true, "state": "listening" }
{ "type": "ping" }
```

### サーバー → クライアント

```json
{ "type": "hello", "host": "my-mac", "version": "0.6.42", "os": "darwin", "capabilities": ["key", "voice_trigger"], "ts": 1710000000 }
{ "type": "voice_trigger", "id": "uuid", "action": "toggle", "ts": 1710000000 }
{ "type": "ack", "id": "uuid", "ok": true }
{ "type": "ack", "id": "uuid", "ok": false, "code": "accessibility_permission", "message": "paste failed: ..." }
{ "type": "pong" }
```

## 依存関係

**Go：** `github.com/gorilla/websocket`、`github.com/google/uuid`、`github.com/mdp/qrterminal/v3`、`github.com/egoist/mygo`、`github.com/ebitengine/purego`、`modernc.org/sqlite`、`rsc.io/qr`。

**Android：** Kotlin、Jetpack Compose、OkHttp、CameraX + ML Kit（QR スキャン）、JCA（`javax.crypto`）、AccessibilityService（リモート音声起動）。

**iOS：** SwiftUI、CryptoKit、VisionKit（iOS 17+）、NWPathMonitor。サードパーティ製の WebSocket ライブラリは不使用。
