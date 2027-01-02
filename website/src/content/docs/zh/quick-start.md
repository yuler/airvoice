---
title: 快速开始
description: 安装 Airvoice 并开始使用。
order: 2
---

Airvoice 由两部分组成：**电脑端**（桌面 GUI、CLI 或 Omarchy Shell 插件）和 **手机客户端**（Android 或 iOS）。默认在同一 Wi‑Fi 下局域网直连；跨网络时可按需开启端到端加密的 [中继模式](/docs/relay-mode/)。

## 1. 安装电脑端

按需选择 **桌面 GUI 应用** 或 **命令行 CLI**：

### 桌面端 GUI（macOS / Linux / Windows）

macOS 与 Linux 可直接运行一键安装脚本（校验签名、跳过 macOS Gatekeeper 隔离并开启应用内自动更新）：

```bash
curl -fsSL https://github.com/yuler/airvoice/releases/latest/download/install.sh | sh
```

也可以从 [GitHub Releases](https://github.com/yuler/airvoice/releases/latest) 下载 `.dmg`、Windows `.exe` 或 Linux `.deb` / `.rpm` / `.tar.gz` 安装包。

### 命令行 CLI（macOS / Linux / Windows）

macOS 和 Linux：

```bash
curl -fsSL https://airvoice.yuler.cc/install.sh | sh
```

脚本会下载最新的发布版，装到 `~/.local/bin`（root 则是 `/usr/local/bin`），并打印版本号。在 **Omarchy Linux** 上（检测到 `omarchy-shell` 时），还会自动安装原生 Omarchy Shell 状态栏插件、应用启动器与 `systemd --user` 后台服务（`airvoice daemon`；设置 `AIRVOICE_NO_OMARCHY=1` 可跳过）。

如果之前用 Homebrew 安装过，请先运行 `brew uninstall airvoice`，再用上面的 curl 脚本重装。Homebrew 公式已不再更新，直接运行 `airvoice upgrade` 可能覆盖 Cellar 里的二进制。

Windows 从 [GitHub Releases](https://github.com/yuler/airvoice/releases/latest) 下载 `airvoice-cli-windows-amd64.exe`，重命名为 `airvoice.exe` 后加入 `PATH`。

## 2. 启动服务器

- **桌面端 GUI / Omarchy Shell：** 打开 Airvoice 应用（或点击 Omarchy 状态栏图标）即可看到配对二维码与可复制的配对链接。
- **CLI：** 运行：

```bash
airvoice
```

终端会打印一个二维码。保持此进程运行。（跨网使用可加 `--relay` 或 `--relay-url <wss-url>`；使用 `airvoice trigger` 可从电脑远程触发手机语音听写。）

## 3. 安装手机应用

根据你的手机平台选择：

### Android {#android}

1. 从 [GitHub Releases](https://github.com/yuler/airvoice/releases/latest) 下载 `airvoice-android-*.apk`。
2. 安装 APK（如系统提示，请允许安装未知来源应用）。
3. 打开 Airvoice，扫描电脑上的二维码（或粘贴 `airvoice://pair?...` 配对链接）。

### iOS {#ios}

通过 [TestFlight](https://testflight.apple.com/join/BUEW184x) 安装测试版，然后打开 Airvoice，扫描电脑上的二维码（或粘贴配对链接）。应用**未上架 App Store**。

测试名额有限。如果名额已满，可以改用 Mac 从源代码构建。这是免费的 — 只需要一个普通的 Apple ID。

**从源代码构建的前提条件：**

- 安装了 **Xcode 15+** 的 Mac（Mac App Store 免费下载）
- 在 Xcode 中登录了 Apple ID
- 运行 **iOS 17+** 的 iPhone
- USB 数据线

#### 第一步 — 在 iPhone 上开启开发者模式

在 iPhone 上：**设置 → 隐私与安全性 → 开发者模式** → 打开 → 提示时重启。

> 没看到选项？先把 iPhone 连接到打开了 Xcode 的 Mac。

#### 第二步 — 获取源代码

```bash
git clone https://github.com/yuler/airvoice.git
cd airvoice
```

#### 第三步 — 在 Xcode 中打开

```bash
open ios/Airvoice.xcodeproj
```

#### 第四步 — 配置签名

在 Xcode 中：

1. 选择 **Airvoice** 项目 → **Airvoice** Target
2. 在 **Signing & Capabilities** 下：勾选 **Automatically manage signing**
3. **Team** 选择你的 Apple ID（如果没有登录会提示）

#### 第五步 — 构建并安装

1. USB 连接 iPhone，解锁，点击 **信任此电脑**
2. 在 Xcode 顶部选择你的 iPhone
3. 按 `Cmd + R` 构建并安装

#### 第六步 — 信任开发者证书

首次在 iPhone 上：**设置 → 通用 → VPN 与设备管理** → 找到你的 Apple ID → 点击 **信任**。

#### 第七步 — 连接

1. 确保 iPhone 和电脑在同一 Wi‑Fi（或开启 [中继模式](/docs/relay-mode/)）
2. 在 iPhone 上打开 Airvoice
3. 扫描电脑上的二维码

完成。在手机上说话，文字出现在电脑光标处。
