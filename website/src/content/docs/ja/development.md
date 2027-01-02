---
title: 開発
description: 開発環境のセットアップとコントリビュート。
order: 3
---

## 前提条件

- [mise](https://mise.run) — ツールのバージョン管理
- Git

`mise` が Go、Node.js、gum、Swift/XcodeGen（macOS）、greenlight、codex の固定バージョンを自動でインストールします。

## セットアップ

```bash
git clone https://github.com/yuler/airvoice.git
cd airvoice
mise trust
mise install
mise run setup
```

## プロジェクト構成

```text
airvoice/
├── cli/              # Go CLI、daemon、E2E リレークライアント、履歴統計、貼り付けバックエンド
├── desktop/          # デスクトップアプリ（MyGo Native UI）
├── plugins/omarchy/  # Omarchy Shell（Quickshell）ネイティブバーウィジェットプラグイン
├── relay/            # ゼロ知識 WebSocket リレーサーバー & /stats /admin
├── cmd/              # スタンドアロンバイナリ（cmd/airvoice-relay）
├── deploy/           # リレーセルフホスト用 Docker Compose + Caddy 設定
├── android/          # Android Kotlin/Compose アプリ
├── ios/              # iOS SwiftUI アプリ
├── website/          # ドキュメント＆ダウンロードサイト（Astro + React）
├── intro-video/      # Remotion 紹介動画プロジェクト
├── prototypes/       # 一時的な UI / インタラクションプロトタイプ
├── docs/             # アーキテクチャ、背景、設計仕様、実装計画
├── scripts/          # ビルド、XcodeGen、dev 切替、デプロイ用スクリプト
├── mise.toml         # タスクランナー + ツールバージョン
└── go.mod
```

## よく使うタスク

| タスク                           | コマンド                   |
| :------------------------------- | :------------------------- |
| ツールと依存関係をセットアップ   | `mise run setup`           |
| CLI をビルド                     | `mise run cli:build`       |
| CLI サーバーを起動               | `mise run cli:dev`         |
| CLI テストを実行                 | `mise run cli:test`        |
| デスクトップ GUI を起動（開発）  | `mise run desktop:dev`     |
| デスクトップ GUI をビルド        | `mise run desktop:build`   |
| デスクトップ GUI テストを実行    | `mise run desktop:test`    |
| 貼り付け権限と依存を確認         | `mise run doctor`          |
| Android をビルド（debug APK）    | `mise run android:build`   |
| Android にインストール（USB）    | `mise run android:install` |
| iOS をビルド（シミュレータ）     | `mise run ios:dev`         |
| iOS をビルド（実機）             | `mise run ios:build`       |
| iOS 実機にインストール（USB）    | `mise run ios:device`      |
| ドキュメントの開発サーバー       | `mise run website:dev`     |
| ドキュメントをビルド             | `mise run website:build`   |
| 紹介動画をプレビュー             | `mise run intro:studio`    |
| ローカル開発版へ切替（Linux）    | `mise run dev:local`       |
| 本番ビルドへ復元（Linux）        | `mise run dev:prod`        |
| dev / prod 状態を確認            | `mise run dev:status`      |
| Omarchy プラグインを検証         | `mise run omarchy:check`   |
| 公式リレーをデプロイ             | `mise run relay:deploy`    |
| バージョンタグを作成             | `mise bump`                |

## Android 開発

JDK が必要です（Android Studio の JBR で動作します）。debug APK をビルドします。

```bash
mise run android:build
```

APK は `android/app/build/outputs/apk/debug/app-debug.apk` に出力されます。リリースビルドは [GitHub Releases](https://github.com/yuler/airvoice/releases/latest) で `airvoice-android-*.apk` として公開されます。

## iOS 開発

Xcode でプロジェクトを開きます。

```bash
open ios/Airvoice.xcodeproj
```

このプロジェクトは [XcodeGen](https://github.com/yonaskolb/XcodeGen) を使って `ios/project.yml` から `Airvoice.xcodeproj` を生成しています。プロジェクト設定を変更する場合は `ios/project.yml` を編集し、`./scripts/ios-xcodegen.sh` で再生成してください（`AIRVOICE_VERSION` または最新の `v*` Git タグから `APP_VERSION` / `APP_BUILD` をエクスポートします）。`xcodegen` を単体で実行しないでください。

```bash
./scripts/ios-xcodegen.sh
```

### 署名

実機向けビルドでは、署名設定を作成します。

```bash
cp ios/Signing.xcconfig.example ios/Signing.xcconfig
```

`ios/Signing.xcconfig` を編集し、`DEVELOPMENT_TEAM` に自分の Apple Team ID を設定します（Xcode → Settings → Accounts で確認できます）。

## バージョンとリリース

Git タグ（`vX.Y.Z`）がプロダクトのバージョンの唯一の情報源です。アプリと CI はビルド時に `AIRVOICE_VERSION` または最新の `v*` タグからバージョンを解決します。`package.json` やソースファイルにコピーしないでください。

`main` へのマージや push は、CI が通ったあと自動で新しいリリースタグを作成します。デフォルトは `patch` で、コミットメッセージや PR タイトルに `[minor]` または `[major]` を含めるとより大きく上がり、`HEAD` コミットの件名に `[skip release]` を含めるとスキップされます。`Release` ワークフローを手動で実行するか、ローカルで `mise bump` を実行してタグを作成・push することもできます。

iOS の `CFBundleVersion` と Android の `versionCode` は `major * 1000000 + minor * 1000 + patch` で算出されます。
