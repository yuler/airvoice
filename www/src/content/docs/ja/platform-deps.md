---
title: プラットフォーム依存
description: 各プラットフォームのシステム要件。
order: 5
---

## Android

- **カメラ権限**: ペアリング時の QR コード読み取りに必要です。
- **APK からインストール**: [GitHub Releases](https://github.com/yuler/airvoice/releases/latest) からダウンロードします。求められた場合は、提供元不明のアプリのインストールを許可してください。

## Desktop（Linux）

Desktop アプリは MyGo Native UI（GTK 3 のみ — WebKitGTK は**不要**）を使います。ワンライナーでインストールすると、アプリ内の自動アップデートも有効になります：

```bash
curl -fsSL https://github.com/yuler/airvoice/releases/latest/download/install.sh | sh
```

または [GitHub Releases](https://github.com/yuler/airvoice/releases/latest) から `.deb`、`.rpm`、`.tar.gz` をダウンロードしてください。

Desktop または CLI を使う場合、クリップボード / 貼り付けの自動化には、下記の X11 または Wayland 用ツールが別途必要です。

### ファイアウォール（LAN）

Desktop / CLI はデフォルトで TCP ポート `7654` を待ち受けます（変更可能）。ホストのファイアウォールが有効な場合、そのポートを許可しないと LAN 上のスマホから接続できません。例:

```bash
# ufw
sudo ufw allow 7654/tcp

# firewalld
sudo firewall-cmd --add-port=7654/tcp --permanent && sudo firewall-cmd --reload
```

`7654` は実際に設定しているポートに置き換えてください。Linux Desktop では、UFW / firewalld がアクティブなポートを遮断していそうなときにアプリ内でヒントを表示します。

## macOS

- **アクセシビリティ API の許可**: バイナリを実行しているターミナルアプリに、アクセシビリティの許可が必要です。
  - 開く場所: *システム設定 → プライバシーとセキュリティ → アクセシビリティ*
  - 使用中のターミナルアプリ（例: Terminal、iTerm2、ghostty）を追加して有効にします。

## Linux（X11）

クリップボードには `xclip`、キーボード操作には `xdotool` が必要です：

```bash
sudo apt install xclip xdotool
```

## Linux（Wayland）

クリップボードには `wl-clipboard` が必要です。キー入力の注入方法はコンポジタによって異なります：

- **Hyprland:** `hyprctl dispatch sendshortcut` を使います（`ydotool` は不要）。ターミナルには Ctrl+Shift+V を送ります。
- **その他の Wayland:** `ydotool` が必要です：

```bash
sudo apt install wl-clipboard ydotool
```

`ydotoold` / `ydotool` のユーザーサービスが有効で起動していることを確認してください：

```bash
systemctl --user enable --now ydotoold
# Arch / Omarchy では多くの場合:
# systemctl --user enable --now ydotool.service
```

## Windows

Windows PowerShell 5.x（組み込みの `powershell`）が必要です：

- **クリップボード**: PowerShell 経由の `Set-Clipboard`
- **キー入力**: `WScript.Shell` の SendKeys で Ctrl+V をシミュレート（前面のウィンドウへ送信）

送信前に、対象のテキスト欄にフォーカスがあることを確認してください。キー入力の注入に失敗した場合、テキストはクリップボードに残るので、手動で Ctrl+V を押してください。

現状: **実験的・未検証**。コントリビューション歓迎です。
