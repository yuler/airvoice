---
title: 架构
description: 系统设计、仓库结构和通信协议。
order: 4
---

## 系统概览

Airvoice 支持两种传输模式：**仅局域网（LAN）**（默认，零外网流量）和 **双模并行（LAN + E2E 中继）**（适用于跨网、蜂窝网络或客户端隔离的 Wi-Fi）。

```text
┌─────────────────────────────────────────────────────────────────────────┐
│  移动端客户端：Android (Compose) / iOS (SwiftUI)                        │
│  扫码 / 链接 / Deep Link -> 多主机主页（TextEditor + 快捷栏）           │
│  语音输入法 + 电脑远程语音触发 | LAN 优先 -> 中继回退                   │
└───────────────┬─────────────────────────────────────────┬───────────────┘
                │                                         │
                │ 直连 WS / JSON (LAN)                    │ WSS + E2E 密文
                │                                         ▼
                │                          ┌──────────────────────────────┐
                │                          │ airvoice-relay（零知识中继）  │
                │                          │ 透明转发 e2e 密文帧          │
                │                          │ 限额控制与槽位鉴权           │
                │                          └──────────────┬───────────────┘
                │                                         │ WSS + E2E 密文
                ▼                                         ▼
┌─────────────────────────────────────────────────────────────────────────┐
│  电脑端：airvoice CLI / daemon (Go)  |  桌面端 GUI (MyGo Native UI)     │
│  本地 WS 服务（多客户端） + 可选 E2E 中继客户端                         │
│  Omarchy Shell 插件（Unix Socket + SSE）| SQLite 历史记录与统计         │
│  Token / relayKey 鉴权 | 二维码与配对链接 | 粘贴与快捷键注入            │
└────────────────────────────────────┬────────────────────────────────────┘
                                     ▼
          macOS / Linux / Windows 上获得焦点的任意文本输入框
```

**数据路径：**
- **手机 → 电脑：** 语音输入法写入 `TextEditor` → 手机端自动发送（或点击快捷栏按键）→ `{type:"text"}` / `{type:"key"}` → Go 主机 → 剪贴板 + 模拟 Cmd/Ctrl+V（或模拟快捷键）→ 光标位置，并写入 `~/.airvoice/history.db`。
- **电脑 → 手机：** 全局快捷键、`airvoice trigger`、`POST /api/trigger` 或 Omarchy 面板操作 → `{type:"voice_trigger"}` → 手机端启动语音听写并回传 `{type:"voice_ack"}`。

## Go 包

| 包                   | 职责                                                                                                 |
| :------------------- | :--------------------------------------------------------------------------------------------------- |
| `cli` (`main`)       | 入口：局域网服务、`--relay`/`--relay-url` 双模、`daemon`、`omarchy`、`trigger`、`stats`、`history`、`settings`、`token`、`doctor`、`upgrade` |
| `cli/config`         | `~/.airvoice/settings.json` 读写、三态 `relayMode`、双凭证轮换与文件监听                             |
| `cli/daemon`         | 后台守护进程，提供 Unix Socket HTTP + SSE API（`/status`、`/pairing`、`/history`、`/stats`、`/config`、`/trigger`、`/events`） |
| `cli/e2e`            | HKDF-SHA256 密钥派生、AES-256-GCM 加密信封与 AAD 校验、`SessionGuard` 防重放                         |
| `cli/firewall`       | Linux UFW / `firewalld` 检测，端口受阻时给出提示                                                     |
| `cli/history`        | SQLite（`~/.airvoice/history.db`）听写历史与使用统计存储                                             |
| `cli/instance`       | 单实例锁与运行中端口发现，供本地 CLI 子命令调用                                                      |
| `cli/notify`         | 桌面临时通知（如后台事件与远程语音触发错误提示）                                                     |
| `cli/omarchy`        | 内嵌 `plugins/omarchy/` 资源包与 Omarchy Shell / `systemd --user` 安装器                             |
| `cli/pairing`        | 局域网 IP 选择、`v: 1` 与混合 `v: 2` 配对载荷（含 `id`/`name`）、`airvoice://pair?...` 链接与终端 QR |
| `cli/paste`          | 跨平台粘贴与自定义快捷键注入后端（macOS、Linux X11/Wayland、Windows）                                |
| `cli/protocol`       | 应用层 JSON 消息定义（`hello`、`text`、`key`、`voice_trigger`、`voice_ack`、`ack`、`ping`、`pong`）  |
| `cli/relayclient`    | 电脑端出站 E2E 中继客户端，支持远程语音转发与指数退避重连                                            |
| `cli/server`         | 本地 `/health`、`/ws` 与 `POST /api/trigger` 服务、token 认证、多客户端 Hub（默认上限 16 个连接）    |
| `cli/upgrade`        | GitHub Releases 自更新与每日后台版本检查                                                             |
| `relay`              | 零知识房间 Hub（`SHA-256(auth)` 槽位归属）、内存限流器、`/stats` 与 `/admin`                         |
| `cmd/airvoice-relay` | 独立中继服务器二进制入口                                                                             |

## 粘贴后端

| 操作系统      | 检测方式                                         | 剪贴板                     | 按键                                                 | 依赖                                |
| :------------ | :----------------------------------------------- | :------------------------- | :--------------------------------------------------- | :---------------------------------- |
| macOS         | `GOOS=darwin`                                    | `pbcopy`                   | `osascript` / CGEvent Cmd+V 与快捷键                 | 辅助功能权限                        |
| Linux X11     | 非 Wayland                                       | `xclip`                    | `xdotool`                                            | `xclip`、`xdotool`                  |
| Linux Wayland | `XDG_SESSION_TYPE=wayland` 或 `WAYLAND_DISPLAY`  | `wl-copy`                  | `hyprctl dispatch hl.dsp.send_shortcut` / `ydotool`  | `wl-clipboard`、`ydotool`（非 Hypr） |
| Windows       | `GOOS=windows`                                   | PowerShell `Set-Clipboard` | `WScript.Shell` / Win32 SendInput                    | Windows PowerShell 5.x              |

## 通信协议

传输：**WebSocket**，JSON 文本帧。默认局域网直连，开启中继后通过 **HKDF-SHA256 + AES-256-GCM** `e2e` 加密信封经由零知识中继转发（详见 [中继模式](/docs/relay-mode/)）。

### 配对 QR payload

**仅局域网（`v: 1`）：**

```json
{ "v": 1, "ws": "ws://192.168.1.42:7654/ws", "token": "uuid", "id": "host-id", "name": "my-mac" }
```

**局域网 + 中继双模（`v: 2`，同时支持 `airvoice://pair?...` 链接）：**

```json
{
  "v": 2,
  "mode": "relay",
  "ws": "wss://relay-airvoice.yuler.cc/ws",
  "key": "<43-char base64url 32-byte relayKey>",
  "auth": "<可选自建中继认证密钥>",
  "lanWs": "ws://192.168.1.42:7654/ws",
  "token": "uuid",
  "id": "host-id",
  "name": "my-mac"
}
```

### 客户端 → 服务器

```json
{ "type": "hello", "device": "iPhone", "app": "0.6.42", "capabilities": ["key", "voice_trigger"], "ts": 1710000000 }
{ "type": "text", "id": "uuid", "content": "你好\n世界", "ts": 1710000000 }
{ "type": "key", "id": "uuid", "key": "enter", "modifiers": ["cmd"], "ts": 1710000000 }
{ "type": "voice_ack", "id": "uuid", "ok": true, "state": "listening" }
{ "type": "ping" }
```

### 服务器 → 客户端

```json
{ "type": "hello", "host": "my-mac", "version": "0.6.42", "os": "darwin", "capabilities": ["key", "voice_trigger"], "ts": 1710000000 }
{ "type": "voice_trigger", "id": "uuid", "action": "toggle", "ts": 1710000000 }
{ "type": "ack", "id": "uuid", "ok": true }
{ "type": "ack", "id": "uuid", "ok": false, "code": "accessibility_permission", "message": "paste failed: ..." }
{ "type": "pong" }
```

## 依赖

**Go：** `github.com/gorilla/websocket`、`github.com/google/uuid`、`github.com/mdp/qrterminal/v3`、`github.com/egoist/mygo`、`github.com/ebitengine/purego`、`modernc.org/sqlite`、`rsc.io/qr`。

**Android：** Kotlin、Jetpack Compose、OkHttp、CameraX + ML Kit（二维码扫描）、JCA（`javax.crypto`）、AccessibilityService（远程语音触发）。

**iOS：** SwiftUI、CryptoKit、VisionKit（iOS 17+）、NWPathMonitor，无第三方 WS 库。
