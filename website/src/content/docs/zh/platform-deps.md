---
title: 平台依赖
description: 各平台的系统要求。
order: 5
---

## Android

- **相机权限**：配对扫码时需要相机权限。
- **APK 安装**：从 [GitHub Releases](https://github.com/yuler/airvoice/releases/latest) 下载安装。如系统提示，请允许安装未知来源应用。
- **无障碍服务（可选）**：仅在需要电脑端远程触发手机语音输入并自动点击第三方输入法麦克风按钮时启用。

## Desktop（Linux）

Desktop 版基于 MyGo Native UI（仅依赖 GTK 3，**不需要** WebKitGTK）。可直接运行一键安装脚本（支持应用内自动更新）：

```bash
curl -fsSL https://github.com/yuler/airvoice/releases/latest/download/install.sh | sh
```

也可以从 [GitHub Releases](https://github.com/yuler/airvoice/releases/latest) 下载 `.deb`、`.rpm` 或 `.tar.gz` 安装包。

在 **Omarchy Linux** 上，安装 CLI 时会自动配置原生 Omarchy Shell 状态栏插件、`.desktop` 应用入口以及 `systemd --user` 后台守护进程（`airvoice daemon`），需具备 `wl-clipboard` 与 Python 3（仅标准库）。

使用 Desktop、CLI 或 Omarchy 守护进程时，剪贴板 / 模拟按键仍需要下方 X11 或 Wayland 工具。

### 防火墙（局域网）

Desktop 与 CLI 默认监听 TCP 端口 `7654`（可配置）。若本机防火墙已启用，需要放行该端口后，局域网内的手机才能连接。示例：

```bash
# ufw
sudo ufw allow 7654/tcp

# firewalld
sudo firewall-cmd --add-port=7654/tcp --permanent && sudo firewall-cmd --reload
```

请将 `7654` 换成你实际配置的端口。Linux Desktop 与 Omarchy Shell 在检测到 UFW / firewalld 可能拦截当前端口时，会在界面内给出提示。

## macOS

- **辅助功能权限**：使用桌面端时需授权 **Airvoice** 应用，使用 CLI 时需授权运行 `airvoice` 的终端应用。
  - 前往：*系统设置 → 隐私与安全性 → 辅助功能*。
  - 添加并启用 **Airvoice** 或你的终端应用（如 Terminal、iTerm2、Ghostty）。
  - 可在终端运行 `airvoice doctor` 检查粘贴权限状态。

## Linux（X11）

需要 `xclip` 访问剪贴板，`xdotool` 模拟键盘输入：

```bash
sudo apt install xclip xdotool
```

## Linux（Wayland）

需要 `wl-clipboard` 访问剪贴板。按键注入取决于合成器：

- **Hyprland：** 使用 Hyprland Lua 调度器（`hyprctl dispatch hl.dsp.send_shortcut(...)`，不需要 `ydotool`）。终端窗口会发送 Ctrl+Shift+V。
- **其他 Wayland：** 需要 `ydotool`：

```bash
sudo apt install wl-clipboard ydotool
```

确保 `ydotoold` / `ydotool` 用户服务已启用并运行：

```bash
systemctl --user enable --now ydotoold
# Arch / Omarchy 常见为：
# systemctl --user enable --now ydotool.service
```

## Windows

需要 Windows PowerShell 5.x（系统自带 `powershell`）：

- **剪贴板**：`Set-Clipboard`（通过 PowerShell）
- **按键**：`WScript.Shell` / Win32 SendInput 模拟 Ctrl+V 与快捷键（发送到当前前台窗口）

运行前请确保目标输入框已获得焦点。若按键注入失败，文本仍会写入剪贴板，可手动按 Ctrl+V。
