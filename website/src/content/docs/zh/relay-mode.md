---
title: 中继模式
description: 跨局域网端到端加密（E2E）中继连接、官方演示中继与一键自建指南。
order: 3
---

Airvoice 默认使用 **仅局域网（LAN）** 连接，不产生任何外网流量。当手机与电脑不在同一网络（例如手机使用 4G/5G 蜂窝网络、公司/校园 Wi-Fi 开启客户端隔离，或远程连接电脑）时，可以按需开启 **中继模式（Relay Mode）**。

开启中继后，电脑端会同时保持本地局域网服务与中继连接（**双模并行**）。手机端始终优先尝试局域网直连（约 1.5–2 秒超时），不通时自动无缝回退到加密中继；回到同一 Wi-Fi 后，会在空闲时后台探测并自动切回局域网。

**推荐自建中继。** 官方公共中继（`relay-airvoice.yuler.cc`）只为演示和临时方便提供，**不保证可用性或稳定性**；日常或对可靠性有要求时，请使用下文的一键自建。

## CLI 使用方式

直接运行 `airvoice` 始终只启动局域网模式。需要跨网连接时，显式传入 `--relay` 或 `--relay-url`：

```bash
# 局域网 + 官方演示中继 (wss://relay-airvoice.yuler.cc/ws) — 仅试用
airvoice --relay

# 局域网 + 自建中继（推荐，可选认证密钥）
airvoice --relay-url wss://relay.example.com/ws --relay-auth-key <secret>
```

启动后终端会输出混合 `v: 2` 配对二维码以及可复制的 `airvoice://pair?...` 配对链接。手机端支持扫码、粘贴配对链接，或直接点击链接通过系统 Deep Link 完成配对。

## 桌面端 GUI 设置

在桌面端 **设置** 面板中，局域网端口始终可用，中继提供三态选项：

| 模式     | 说明                                                                            |
| :------- | :------------------------------------------------------------------------------ |
| 关闭     | 默认选项。仅局域网，零外网通信。                                                |
| 官方中继 | 连接演示中继 `wss://relay-airvoice.yuler.cc/ws`（临时方便，不保证可靠性）。     |
| 自建中继 | **推荐。** 填写自定义中继 `wss://` 地址与可选认证密钥，并提供一键复制自建命令。 |

主窗口状态栏会实时显示当前通道（`LAN` 或 `Relay · E2E`），并支持点击快捷跳转中继设置；二维码卡片会同步提供「复制配对链接」按钮。在 **Omarchy Linux** 上，Omarchy 插件的 **设置 → 网络** 同样提供中继开关、官方/自建服务器切换与连通性探测。

## 隐私与端到端加密（E2E）

中继服务器采用 **零知识转发** 设计，不记录任何消息日志，也无需注册账号：

- **密钥派生与加密**：使用本地生成的 32 字节 `relayKey`，通过 **HKDF-SHA256** 派生独立房间 ID、角色鉴权凭证与双向 **AES-256-GCM** 加密密钥（`keyC2H` / `keyH2C`）。加密密钥永远不会发送给中继服务器。
- **防重放保护**：每次连接生成全新会话 ID（`sid`）与严格递增序号（`seq`），并在首帧验证 `hello` 时间戳（±5 分钟）。
- **随时轮换凭证**：运行 `airvoice token refresh` 或点击桌面端刷新按钮，会同时轮换局域网 `token` 与 `relayKey` 并立即断开旧连接。
- **自定义域名确认**：连接官方中继 `relay-airvoice.yuler.cc` 直接生效；首次连接自定义自建中继域名时，手机端会弹出一次性域名确认提示。

## 官方演示中继（不保证可靠性）

官方地址 `wss://relay-airvoice.yuler.cc/ws` 面向试用与演示，免费、无需账号，**不承诺 SLA / 持续可用**。限额仅在内存中统计：

| 限制项         | 官方默认值               |
| :------------- | :----------------------- |
| 单帧最大长度   | 16 KiB                   |
| 发送速率限制   | 30 条/分钟（突发 10）    |
| 每日消息上限   | 1,000 条/天（按房间与 IP） |
| 单 IP 房间数   | 5 个                     |
| 单端等待超时   | 15 分钟                  |
| 会话空闲超时   | 2 小时                   |

## 一键自建中继（推荐）

需要稳定跨网或更高配额时，请使用仓库中的 `deploy/relay/` 模板通过 Docker Compose 一键部署：

```bash
git clone https://github.com/yuler/airvoice.git && cd airvoice/deploy/relay
docker compose up -d
```

若需要内置 Caddy 自动申请 HTTPS 证书：

```bash
RELAY_DOMAIN=relay.example.com \
AIRVOICE_RELAY_AUTH_KEY=your-secret \
docker compose --profile caddy up -d
```

也可以直接从 [GitHub Releases](https://github.com/yuler/airvoice/releases/latest) 下载预编译的静态 Linux 二进制文件 `airvoice-relay-linux-amd64` 或 `airvoice-relay-linux-arm64` 运行。

### 常用环境变量

| 环境变量                              | 默认值  | 说明                                           |
| :------------------------------------ | :------ | :--------------------------------------------- |
| `AIRVOICE_RELAY_ADDR`                 | `:8787` | 监听地址（反代后建议绑定 `127.0.0.1:8787`）    |
| `AIRVOICE_RELAY_AUTH_KEY`             | 空      | 设置后启用 `Bearer` 认证，仅允许持有密钥者连接 |
| `AIRVOICE_RELAY_MAX_MESSAGE_BYTES`    | `16384` | 单帧最大字节数                                 |
| `AIRVOICE_RELAY_RATE_PER_MINUTE`      | `30`    | 每分钟速率限制（`0` 表示关闭）                 |
| `AIRVOICE_RELAY_RATE_BURST`           | `10`    | 每分钟限流的突发桶容量                         |
| `AIRVOICE_RELAY_DAILY_MESSAGE_LIMIT`  | `1000`  | 每日消息上限（`0` 表示关闭）                   |
| `AIRVOICE_RELAY_MAX_ROOMS_PER_IP`     | `5`     | 单客户端 IP 最大活跃房间数（`0` 表示关闭）     |
| `AIRVOICE_RELAY_MAX_GLOBAL_ROOMS`     | `500`   | 全局最大活跃房间数（`0` 表示关闭）             |
| `AIRVOICE_RELAY_ORPHAN_IDLE_TIMEOUT`  | `15m`   | 单端孤立房间空闲清理超时                       |
| `AIRVOICE_RELAY_SESSION_IDLE_TIMEOUT` | `2h`    | 已配对会话空闲清理超时                         |
| `AIRVOICE_RELAY_TRUST_PROXY`          | `false` | 位于 Caddy / Nginx 反代后请设为 `true`         |
| `AIRVOICE_RELAY_PUBLIC_STATS`         | `true`  | 是否暴露公开 `GET /stats`                      |
| `AIRVOICE_RELAY_ADMIN_TOKEN`          | 空      | 设置后启用 `/admin` 与 `/admin/stats`          |
