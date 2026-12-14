---
title: 開発
description: 開発環境のセットアップとコントリビュート。
order: 3
---

## 前提条件

- [mise](https://mise.run) — ツールのバージョン管理
- Git

`mise` が Go や Node などの適切なバージョンを自動でインストールします。

## セットアップ

```bash
git clone https://github.com/yuler/airvoice.git
cd airvoice
mise trust
mise install
```

## プロジェクト構成

```
airvoice/
├── cli/          # Go CLI — WebSocket サーバー + キー入力の注入
├── desktop/      # デスクトップアプリ（MyGo Native UI）
├── android/      # Android Kotlin/Compose アプリ
├── ios/          # iOS SwiftUI アプリ
├── website/          # ドキュメントサイト（Astro）
├── scripts/      # ビルド・開発用スクリプト
├── mise.toml     # タスクランナー + ツールバージョン
└── go.mod
```

## よく使うタスク

| タスク | コマンド |
|--------|----------|
| CLI をビルド | `mise run cli:build` |
| サーバーを起動 | `mise run cli:dev` |
| テストを実行 | `mise run cli:test` |
| Android をビルド（debug APK） | `mise run android:build` |
| Android にインストール（USB） | `mise run android:install` |
| iOS をビルド（シミュレータ） | `mise run ios:dev` |
| iOS をビルド（実機） | `mise run ios:build` |
| ドキュメントの開発サーバー | `mise run website:dev` |
| ドキュメントをビルド | `mise run website:build` |
| バージョンを上げる | `mise bump` |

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

このプロジェクトは [XcodeGen](https://github.com/yonaskolb/XcodeGen) を使って `project.yml` から生成しています。プロジェクト設定を変更する場合は `ios/project.yml` を編集し、`./scripts/ios-xcodegen.sh` で再生成してください（`AIRVOICE_VERSION` または最新の `v*` Git タグから `APP_VERSION` / `APP_BUILD` をエクスポートします）。`xcodegen` を単体で実行しないでください。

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
