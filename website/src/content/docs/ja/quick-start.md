---
title: クイックスタート
description: Airvoice をインストールして使い始める。
order: 2
---

Airvoice は**PC 側ホスト**（デスクトップ GUI、CLI、または Omarchy Shell プラグイン）と**モバイルクライアント**（Android または iOS）の 2 つで構成されます。デフォルトでは同じ Wi‑Fi 上で直接接続し、別ネットワーク間ではエンドツーエンド暗号化の [リレーモード](/ja/docs/relay-mode/) を利用できます。

## 1. PC 側をインストール

**デスクトップ GUI アプリ** または **CLI** を選びます：

### デスクトップ GUI（macOS / Linux / Windows）

macOS と Linux ではワンライナーでインストールできます（署名検証、macOS Gatekeeper 隔離の回避、アプリ内自動アップデートに対応）：

```bash
curl -fsSL https://github.com/yuler/airvoice/releases/latest/download/install.sh | sh
```

または [GitHub Releases](https://github.com/yuler/airvoice/releases/latest) から `.dmg`、Windows `.exe`、Linux `.deb` / `.rpm` / `.tar.gz` をダウンロードします。

### CLI（macOS / Linux / Windows）

macOS と Linux：

```bash
curl -fsSL https://airvoice.yuler.cc/install.sh | sh
```

スクリプトは最新リリースを `~/.local/bin`（root で実行した場合は `/usr/local/bin`）にダウンロードし、バージョンを表示します。**Omarchy Linux**（`omarchy-shell` を検出した場合）では、ネイティブ Omarchy Shell バーウィジェット、アプリランチャー、`systemd --user` 常駐デーモン（`airvoice daemon`）も自動でセットアップされます（スキップする場合は `AIRVOICE_NO_OMARCHY=1`）。

以前 Homebrew で Airvoice をインストールしていた場合は、先に `brew uninstall airvoice` を実行してから、上記の curl スクリプトで再インストールしてください。Homebrew の formula は更新されなくなっており、`airvoice upgrade` が Cellar 内のバイナリを上書きする可能性があります。

Windows では [GitHub Releases](https://github.com/yuler/airvoice/releases/latest) から `airvoice-cli-windows-amd64.exe` をダウンロードし、`airvoice.exe` にリネームして `PATH` に追加します。

## 2. サーバーを起動

- **デスクトップ GUI / Omarchy Shell：** Airvoice アプリを開く（または Omarchy バーアイコンをクリックする）と、ペアリング用 QR コードとコピー可能なリンクが表示されます。
- **CLI：** 次を実行します：

```bash
airvoice
```

ターミナルに QR コードが表示されます。起動したままにしてください。（別ネットワークで使う場合は `--relay` または `--relay-url <wss-url>` を付けます。PC からスマホ音声入力を起動するには `airvoice trigger` を実行します。）

## 3. モバイルアプリをインストール

お使いのスマホのプラットフォームを選んでください。

### Android {#android}

1. [GitHub Releases](https://github.com/yuler/airvoice/releases/latest) から `airvoice-android-*.apk` をダウンロードします。
2. APK をインストールします（Android に求められた場合は、提供元不明のアプリのインストールを許可します）。
3. Airvoice を開き、PC の QR コードを読み取ります（または `airvoice://pair?...` リンクを貼り付けます）。

### iOS {#ios}

[TestFlight](https://testflight.apple.com/join/BUEW184x) からベータ版をインストールし、Airvoice を開いて PC の QR コードを読み取ります（またはペアリングリンクを貼り付けます）。アプリは **App Store では公開していません**。

ベータ版には定員があります。満員の場合は、Mac を使ってソースからビルドしてください。無料で、通常の Apple ID があれば十分です。

**ソースからビルドするために必要なもの：**

- **Xcode 15 以降**を入れた Mac（Mac App Store から無料で入手可能）
- Xcode にサインインした Apple ID
- **iOS 17 以降**の iPhone
- USB ケーブル

#### ステップ 1 — iPhone でデベロッパモードを有効にする

iPhone で：**設定 → プライバシーとセキュリティ → デベロッパモード** → オンにする → 求められたら再起動します。

> 項目が見つからない場合は、先に Xcode を開いた Mac に iPhone を接続してください。

#### ステップ 2 — ソースコードを取得する

```bash
git clone https://github.com/yuler/airvoice.git
cd airvoice
```

#### ステップ 3 — Xcode で開く

```bash
open ios/Airvoice.xcodeproj
```

#### ステップ 4 — 署名を設定する

Xcode で：

1. **Airvoice** プロジェクト → **Airvoice** ターゲットを選択します
2. **Signing & Capabilities** で **Automatically manage signing** にチェックを入れます
3. **Team** に自分の Apple ID を設定します（求められたらサインインします）

#### ステップ 5 — ビルドしてインストールする

1. iPhone を USB で接続してロックを解除し、**このコンピュータを信頼**をタップします
2. Xcode のデバイス一覧から自分の iPhone を選択します
3. `Cmd + R` を押してビルドとインストールを行います

#### ステップ 6 — デベロッパ証明書を信頼する

初回のみ iPhone で：**設定 → 一般 → VPN とデバイス管理** → 自分の Apple ID を選択 → **信頼**をタップします。

#### ステップ 7 — 接続する

1. iPhone とデスクトップが同じ Wi‑Fi に接続されていることを確認します（または [リレーモード](/ja/docs/relay-mode/) を有効にします）
2. iPhone で Airvoice を開きます
3. PC の QR コードを読み取ります

これで完了です。スマホで話すと、デスクトップのカーソル位置にテキストが入力されます。
