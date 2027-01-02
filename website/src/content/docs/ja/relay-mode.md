---
title: リレーモード
description: クロス LAN でのエンドツーエンド暗号化（E2E）リレー接続、公式デモリレー、セルフホスト手順。
order: 3
---

Airvoice はデフォルトで **LAN のみ** で動作し、外部ネットワークへ通信しません。スマホが 4G/5G 回線にある場合や、クライアント分離が有効な社内・ゲスト Wi-Fi、リモート PC など同一 LAN で接続できない環境では、オプトインの **リレーモード（Relay Mode）** を利用できます。

リレーを有効にすると、PC 側はローカル LAN サーバーと暗号化リレー接続を **同時に稼働（デュアルモード）** します。スマホ側は常に LAN を優先して試行し（約 1.5〜2 秒タイムアウト）、接続できない場合のみ自動でリレーへフォールバックします。同じ Wi-Fi に戻ると、待機中にバックグラウンドで LAN を再確認し、シームレスに LAN へ切り戻します。

**セルフホストを推奨します。** 公式の公開リレー（`relay-airvoice.yuler.cc`）はデモおよび一時的な便宜のためのもので、**可用性・安定性は保証されません**。日常利用や信頼性を重視する場合は、下記の手順で自前リレーを立ててください。

## CLI での使い方

引数なしの `airvoice` は常に LAN のみで起動します。デュアルモードを使う場合は `--relay` または `--relay-url` を指定してください：

```bash
# LAN + 公式デモリレー (wss://relay-airvoice.yuler.cc/ws) — 試用のみ
airvoice --relay

# LAN + セルフホストリレー（推奨・任意の認証キー）
airvoice --relay-url wss://relay.example.com/ws --relay-auth-key <secret>
```

起動するとハイブリッド `v: 2` QR コードとコピー可能な `airvoice://pair?...` リンクが表示されます。スマホ側では QR スキャン、ペアリングリンクの貼り付け、または `airvoice://pair?...` ディープリンクでペアリングできます。

## デスクトップアプリの設定

デスクトップアプリの **設定** パネルではローカルポートが常時有効になっており、リレーは 3 段階から選択できます：

| モード   | 動作                                                                                  |
| :------- | :------------------------------------------------------------------------------------ |
| オフ     | デフォルト。LAN のみで外部通信を行いません。                                          |
| 公式     | デモ用 `wss://relay-airvoice.yuler.cc/ws` へ接続（一時的な便宜・信頼性は保証なし）。 |
| カスタム | **推奨。** 独自 `wss://` URL と任意の認証キー、セルフホスト用コマンドのコピー。       |

メイン画面のステータスバーには現在の経路（`LAN` または `Relay · E2E`）が表示され、QR カードからペアリングリンクをコピーできます。**Omarchy Linux** では、Omarchy プラグインの **設定 → ネットワーク** から同様にリレーのオン／オフ、公式／カスタムサーバー選択、接続テストを行えます。

## プライバシーと E2E 暗号化

リレーサーバーは **ゼロ知識転送** で設計されており、アカウント不要・メッセージログ保存なしです：

- **鍵導出と暗号化**：端末内の 32 バイト `relayKey` から **HKDF-SHA256** でルーム ID、認証トークン、方向別 **AES-256-GCM** 鍵（`keyC2H` / `keyH2C`）を導出します。暗号鍵はリレーサーバーへ一切送信されません。
- **リプレイ対策**：接続ごとに新しいセッション ID（`sid`）と単調増加シーケンス（`seq`）を発行し、`seq == 1` の `hello`（±5 分以内）を検証するまでテキストフレームを受け付けません。
- **即時ローテーション**：`airvoice token refresh` またはデスクトップの更新ボタンで `token` と `relayKey` の両方をローテーションし、既存接続を切断します。
- **カスタムドメイン確認**：公式ホスト `relay-airvoice.yuler.cc` は直接接続されますが、カスタムドメイン接続時はスマホ側で初回の確認ダイアログが表示されます。

## 公式デモリレー（信頼性は保証なし）

公式エンドポイント `wss://relay-airvoice.yuler.cc/ws` はデモ／一時試用向けで、アカウント不要・無料です。**SLA や稼働保証はありません。** 制限はすべてメモリ上で管理されます：

| 項目                   | 公式デフォルト                  |
| :--------------------- | :------------------------------ |
| 最大フレームサイズ     | 16 KiB                          |
| レート制限             | 30 件/分（バースト 10）         |
| 1 日のメッセージ上限   | 1,000 件/日（ルーム / IP ごと） |
| 1 IP あたりのルーム数  | 5                               |
| 片側待機タイムアウト   | 15 分                           |
| セッション無通信上限   | 2 時間                          |

## リレーのセルフホスト（推奨）

安定したクロス LAN 利用やより高いクォータが必要な場合は、リポジトリ内の `deploy/relay/` を使い Docker Compose で構築してください：

```bash
git clone https://github.com/yuler/airvoice.git && cd airvoice/deploy/relay
docker compose up -d
```

自動 HTTPS 対応の Caddy リバースプロキシを含めて起動する場合：

```bash
RELAY_DOMAIN=relay.example.com \
AIRVOICE_RELAY_AUTH_KEY=your-secret \
docker compose --profile caddy up -d
```

[GitHub Releases](https://github.com/yuler/airvoice/releases/latest) から静的 Linux バイナリ（`airvoice-relay-linux-amd64` / `airvoice-relay-linux-arm64`）を直接ダウンロードして実行することもできます。

### 主な環境変数

| 環境変数                              | デフォルト | 説明                                                       |
| :------------------------------------ | :--------- | :--------------------------------------------------------- |
| `AIRVOICE_RELAY_ADDR`                 | `:8787`    | リッスンアドレス（プロキシ背後では `127.0.0.1:8787` 推奨） |
| `AIRVOICE_RELAY_AUTH_KEY`             | 空         | 設定すると `Bearer` 認証を有効化                           |
| `AIRVOICE_RELAY_MAX_MESSAGE_BYTES`    | `16384`    | WebSocket フレーム最大バイト数                             |
| `AIRVOICE_RELAY_RATE_PER_MINUTE`      | `30`       | 1 分あたりの送信上限（`0` で無効）                         |
| `AIRVOICE_RELAY_RATE_BURST`           | `10`       | レート制限のバースト許容量                                 |
| `AIRVOICE_RELAY_DAILY_MESSAGE_LIMIT`  | `1000`     | 1 日のメッセージ上限（`0` で無効）                         |
| `AIRVOICE_RELAY_MAX_ROOMS_PER_IP`     | `5`        | 1 IP あたりの最大アクティブルーム数（`0` で無効）          |
| `AIRVOICE_RELAY_MAX_GLOBAL_ROOMS`     | `500`      | 全体の最大アクティブルーム数（`0` で無効）                 |
| `AIRVOICE_RELAY_ORPHAN_IDLE_TIMEOUT`  | `15m`      | 片側待機ルームの自動削除タイムアウト                       |
| `AIRVOICE_RELAY_SESSION_IDLE_TIMEOUT` | `2h`       | ペアリング済みセッションの無通信タイムアウト               |
| `AIRVOICE_RELAY_TRUST_PROXY`          | `false`    | Caddy / Nginx 背後では `true` に設定                       |
| `AIRVOICE_RELAY_PUBLIC_STATS`         | `true`     | 公開 `GET /stats` を有効化                                 |
| `AIRVOICE_RELAY_ADMIN_TOKEN`          | 空         | 設定すると `/admin` と `/admin/stats` を有効化             |
