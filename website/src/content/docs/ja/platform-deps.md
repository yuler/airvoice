---
title: プラットフォーム依存
description: 各プラットフォームのシステム要件。
order: 5
---

## Android

- **カメラ権限**: ペアリング時の QR コード読み取りに必要です。
- **APK からインストール**: [GitHub Releases](https://github.com/yuler/airvoice/releases/latest) からダウンロードします。求められた場合は、提供元不明のアプリのインストールを許可してください。
- **ユーザー補助サービス（任意）**: PC からのリモート音声起動でサードパーティ IME のマイクボタンを自動タップする場合のみ有効にします。

## Desktop（Linux）

Desktop アプリは MyGo Native UI（GTK 3 のみ — WebKitGTK は**不要**）を使います。ワンライナーでインストールすると、アプリ内の自動アップデートも有効になります：

```bash
curl -fsSL https://github.com/yuler/airvoice/releases/latest/download/install.sh | sh
```

または [GitHub Releases](https://github.com/yuler/airvoice/releases/latest) から `.deb`、`.rpm`、`.tar.gz` をダウンロードしてください。

**Omarchy Linux** では、CLI のインストール時にネイティブ Omarchy Shell バーウィジェット、`.desktop` ランチャー、`systemd --user` 常駐デーモン（`airvoice daemon`）が自動でセットアップされます（`wl-clipboard` と Python 3 標準ライブラリが必要）。

Desktop・CLI・Omarchy デーモンのいずれを使う場合も、クリップボード / 貼り付けの自動化には下記の X11 または Wayland 用ツールが必要です。

### ファイアウォール（LAN）

Desktop / CLI はデフォルトで TCP ポート `7654` を待ち受けます（変更可能）。ホストのファイアウォールが有効な場合、そのポートを許可しないと LAN 上のスマホから接続できません。例:

```bash
# ufw
sudo ufw allow 7654/tcp

# firewalld
sudo firewall-cmd --add-port=7654/tcp --permanent && sudo firewall-cmd --reload
```

`7654` は実際に設定しているポートに置き換えてください。Linux Desktop と Omarchy Shell では、UFW / firewalld がアクティブなポートを遮断していそうなときに画面内でヒントを表示します。

## macOS

- **アクセシビリティ API の許可**: デスクトップ GUI 使用時は **Airvoice** アプリ、CLI 使用時は `airvoice` を実行するターミナルアプリにアクセシビリティの許可が必要です。
  - 開く場所: *システム設定 → プライバシーとセキュリティ → アクセシビリティ*
  - **Airvoice** または使用中のターミナルアプリ（例: Terminal、iTerm2、Ghostty）を追加して有効にします。
  - ターミナルから `airvoice doctor` を実行すると貼り付け権限の状態を確認できます。

## Linux（X11）

クリップボードには `xclip`、キーボード操作には `xdotool` が必要です：

```bash
sudo apt install xclip xdotool
```

## Linux（Wayland）

クリップボードには `wl-clipboard` が必要です。キー入力の注入方法はコンポジタによって異なります：

- **Hyprland:** Hyprland の Lua ディスパッチャ（`hyprctl dispatch hl.dsp.send_shortcut(...)`）を使用します（`ydotool` は不要）。ターミナルには Ctrl+Shift+V を送ります。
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
- **キー入力**: `WScript.Shell` / Win32 SendInput で Ctrl+V やショートカットキーをシミュレート（前面のウィンドウへ送信）

送信前に、対象のテキスト欄にフォーカスがあることを確認してください。キー入力の注入に失敗した場合、テキストはクリップボードに残るので、手動で Ctrl+V を押してください。
