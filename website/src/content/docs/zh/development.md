---
title: 开发指南
description: 搭建开发环境并参与贡献。
order: 3
---

## 前提条件

- [mise](https://mise.run) — 工具版本管理器
- Git

`mise` 会自动安装固定版本的 Go、Node.js、gum、Swift/XcodeGen（macOS）、greenlight 与 codex。

## 初始化

```bash
git clone https://github.com/yuler/airvoice.git
cd airvoice
mise trust
mise install
mise run setup
```

## 项目结构

```text
airvoice/
├── cli/              # Go CLI、daemon、E2E 中继客户端、历史统计与粘贴后端
├── desktop/          # 桌面应用（MyGo Native UI）
├── plugins/omarchy/  # Omarchy Shell（Quickshell）原生状态栏插件
├── relay/            # 零知识 WebSocket 中继服务器与 /stats /admin
├── cmd/              # 独立二进制入口（cmd/airvoice-relay）
├── deploy/           # 自建中继的 Docker Compose + Caddy 配置
├── android/          # Android Kotlin/Compose 应用
├── ios/              # iOS SwiftUI 应用
├── website/          # 文档与下载站点（Astro + React）
├── intro-video/      # Remotion 片头视频工程
├── prototypes/       # 临时 UI/交互原型
├── docs/             # 架构、背景、设计文档与开发计划
├── scripts/          # 构建、XcodeGen、dev 切换与部署脚本
├── mise.toml         # 任务运行器 + 固定工具版本
└── go.mod
```

## 常用任务

| 任务                        | 命令                       |
| :-------------------------- | :------------------------- |
| 初始化工具与依赖            | `mise run setup`           |
| 构建 CLI                    | `mise run cli:build`       |
| 运行 CLI 服务器             | `mise run cli:dev`         |
| 运行 CLI 测试               | `mise run cli:test`        |
| 运行桌面 GUI（开发模式）    | `mise run desktop:dev`     |
| 构建桌面 GUI                | `mise run desktop:build`   |
| 运行桌面 GUI 测试           | `mise run desktop:test`    |
| 检查粘贴权限与依赖          | `mise run doctor`          |
| 构建 Android（调试 APK）    | `mise run android:build`   |
| 安装 Android（USB）         | `mise run android:install` |
| 构建 iOS（模拟器）          | `mise run ios:dev`         |
| 构建 iOS（真机）            | `mise run ios:build`       |
| 安装 iOS（USB 真机）        | `mise run ios:device`      |
| 文档开发服务器              | `mise run website:dev`     |
| 构建文档站点                | `mise run website:build`   |
| 预览片头视频                | `mise run intro:studio`    |
| 切换本地开发版（Linux）     | `mise run dev:local`       |
| 恢复正式安装版（Linux）     | `mise run dev:prod`        |
| 查看 dev/prod 运行状态      | `mise run dev:status`      |
| 校验 Omarchy 插件           | `mise run omarchy:check`   |
| 部署官方中继                | `mise run relay:deploy`    |
| 手动打版本 Tag              | `mise bump`                |

## Android 开发

需要 JDK（Android Studio 自带的 JBR 即可）。构建调试版 APK：

```bash
mise run android:build
```

APK 输出路径：`android/app/build/outputs/apk/debug/app-debug.apk`。正式版会发布到 [GitHub Releases](https://github.com/yuler/airvoice/releases/latest)，文件名为 `airvoice-android-*.apk`。

## iOS 开发

在 Xcode 中打开项目：

```bash
open ios/Airvoice.xcodeproj
```

项目使用 [XcodeGen](https://github.com/yonaskolb/XcodeGen) 从 `ios/project.yml` 生成 `Airvoice.xcodeproj`。修改项目设置后，编辑 `ios/project.yml`，用 `./scripts/ios-xcodegen.sh` 重新生成（会从 `AIRVOICE_VERSION` 或最新 `v*` Git Tag 导出 `APP_VERSION` / `APP_BUILD`）。不要单独跑 `xcodegen`。

```bash
./scripts/ios-xcodegen.sh
```

### 代码签名

真机构建需要创建签名配置：

```bash
cp ios/Signing.xcconfig.example ios/Signing.xcconfig
```

编辑 `ios/Signing.xcconfig`，将 `DEVELOPMENT_TEAM` 设置为你的 Apple Team ID（在 Xcode → 设置 → 账户中查看）。

## 版本与发布

产品版本以 **Git Tag（`vX.Y.Z`）** 为唯一来源，各端在构建时通过 `AIRVOICE_VERSION` 环境变量或最新 `v*` Tag 自动解析，不要在 `package.json` 或源码里硬编码版本号。

代码推送或 PR 合并到 `main` 且 CI 通过后，GitHub Actions 会自动打新 Tag 并发布：默认升级 `patch`；提交信息或 PR 标题包含 `[minor]` / `[major]` 时对应升级；`HEAD` 提交包含 `[skip release]` 时跳过发版。也可以通过 GitHub Actions 的 `Release` 工作流手动触发，或本地运行 `mise bump` 手动打 Tag。

iOS `CFBundleVersion` 和 Android `versionCode` 由 `major * 1000000 + minor * 1000 + patch` 算出。
