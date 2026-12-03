# BibleMate AI Mobile (Android & iOS)

Full-featured, local-first, AI-powered Bible study mobile application for **Android** and **iOS**—sharing the complete pure-Go SQLite engine and Vue 3 + Quasar UI from **BibleMate AI Desktop** with zero feature downgrades.

## Architecture

- **`go/`**: Embedded pure-Go BibleMate engine (`modernc.org/sqlite`, `excelize/v2`, `go-qrcode`, parsers, search, notes + Google Drive sync, AI client, pure-Go `.txt`/`.docx`/`.xlsx`/`.png` exports) exposed via:
  - `go/server.go`: Local HTTP + WebSocket RPC (`/rpc/<Method>`, `/events`, `/exports/`, `/bhs5_audio/`, `/ognt_audio/`, `/audio/`, `/podcast/`, `/timelines/`, `/bookmedia/`, `/dbimage/`, `/api/data`).
  - `go/mobilecore/`: `gomobile`-compatible entrypoint (`StartServer(baseDir)`, `StopServer()`, `AcceptDeepLink(url)`).
  - `go/cmd/server/`: Standalone Go server for instant desktop browser / DevTools mobile preview.
- **`frontend/`**: Shared Vue 3 + Quasar + Pinia UI + Capacitor 7 (`@capacitor/app`, `@capacitor/browser`, `@capacitor/filesystem`, `@capacitor/share`, `@capacitor/status-bar`).
  - **Mobile-Adaptive UI**:
    - Phones (`< 768px`): Compact top toolbar, 5-tab bottom navigation bar (**Bible**, **Tools**, **Split**, **AI**, **More**), **Focus Mode** draggable floating button (enabled by default on mobile via **Settings → Focus Button**, remembers its last position, hides all bars/tabs/tool controls to show only the main content), docked bottom-sheet tooltips (`bm-tooltip-sheet`), single-column stacked Multi-Tool cards, safe-area insets, and Android hardware back-button navigation.
    - Tablets / Foldables (`>= 768px`): Full two-pane resizable split view and multi-column Multi-Tool workspace.
  - **`frontend/android/`**: Capacitor Android project wired with `BibleMateCorePlugin.java` (reads `/storage/emulated/0/Documents/biblemate` when present, or app-private `files/biblemate`), `MANAGE_EXTERNAL_STORAGE` / storage permissions, `biblemate://` deep links, and cleartext `127.0.0.1` localhost networking.
- **`ios_template/`**: Ready-to-drop-in Swift `BibleMateCorePlugin.swift` and `Info.plist.additions.xml` (Files app sharing, `biblemate://` URL scheme, local networking, background audio) for `npx cap add ios`.

## Sideloading & Device Guides

- **Android Sideloading & Troubleshooting**: [English](docs/english/SIDELOAD_ANDROID.md) | [繁體中文](docs/traditional_chinese/SIDELOAD_ANDROID.md) | [简体中文](docs/simplified_chinese/SIDELOAD_ANDROID.md)
- **iOS / iPadOS Sideloading & Troubleshooting**: [English](docs/english/SIDELOAD_IOS.md) | [繁體中文](docs/traditional_chinese/SIDELOAD_IOS.md) | [简体中文](docs/simplified_chinese/SIDELOAD_IOS.md)

## Quick Start (Browser Mobile Preview Today)

Run the Go backend + Vite frontend locally and inspect in Chrome/Safari mobile device mode:

```bash
./scripts/dev_desktop_preview.sh ~/biblemate
```

## Building Native Android & iOS

### Prerequisites
- **Android**: Android Studio (or Android SDK + NDK + `adb`) and Java 17+
- **iOS**: Xcode + CocoaPods (`brew install cocoapods`)
- **Go Mobile**: `go install golang.org/x/mobile/cmd/gomobile@latest && gomobile init`

### 1. Build Embedded Go Core
```bash
./scripts/build_go_mobile.sh android   # -> frontend/android/app/libs/biblemate.aar
./scripts/build_go_mobile.sh ios       # -> ios_template/Mobilecore.xcframework
```

### 2. Sync & Run on Android
```bash
cd frontend
npm run cap:sync
npx cap open android   # or build APK via Gradle and install with adb
```

### 3. Add & Sync iOS (once CocoaPods + Xcode are installed)
```bash
cd frontend
npx cap add ios
cp ../ios_template/BibleMateCorePlugin.swift ios/App/App/
# Add Mobilecore.xcframework and merge ios_template/Info.plist.additions.xml into ios/App/App/Info.plist
npx cap sync ios
npx cap open ios
```


---

## Documentation

Read the structured documentation in **English**, **繁體中文 (Traditional Chinese)**, and **简体中文 (Simplified Chinese)** at [docs/README.md](docs/README.md):

| Section | English | 繁體中文 | 简体中文 |
|---|---|---|---|
| **Documentation Home** | [English](docs/english/README.md) | [繁體中文](docs/traditional_chinese/README.md) | [简体中文](docs/simplified_chinese/README.md) |
| **Getting Started** | [Getting Started](docs/english/basics/getting_started.md) | [快速入門](docs/traditional_chinese/basics/getting_started.md) | [快速入门](docs/simplified_chinese/basics/getting_started.md) |
| **BibleMate Agents** | [BibleMate Agents](docs/english/agents/README.md) | [BibleMate 代理](docs/traditional_chinese/agents/README.md) | [BibleMate 代理](docs/simplified_chinese/agents/README.md) |
| **Remote Agent Server Setup** | [Remote Agent Server](docs/english/agents/remote_agent_server.md) | [遠端代理伺服器設定指南](docs/traditional_chinese/agents/remote_agent_server.md) | [远程代理服务器设置指南](docs/simplified_chinese/agents/remote_agent_server.md) |
| **Building & Dependencies** | [Building & Dependencies](docs/english/development/building_and_testing.md) | [編譯、依賴環境與測試](docs/traditional_chinese/development/building_and_testing.md) | [编译、依赖环境与测试](docs/simplified_chinese/development/building_and_testing.md) |
