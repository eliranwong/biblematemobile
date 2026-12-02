# 編譯、依賴環境與測試（Android & iOS）

本文件列出開發與編譯 **BibleMate AI Mobile**（Android 與 iOS）所需的所有電腦與裝置依賴環境。

---

## 1. 核心共用依賴（Android 與 iOS 皆需安裝）

| 工具 | 最低版本 | 用途 | 安裝方式（macOS Homebrew） |
|---|---|---|---|
| **Go** | `1.23+`（已測試 `1.26`） | 編譯純 Go SQLite 聖經／研經／筆記／AI 引擎 | `brew install go` |
| **gomobile & gobind** | 最新版 | 將 Go 打包為 Android `.aar` 與 iOS `.xcframework` | `go install golang.org/x/mobile/cmd/gomobile@latest && go install golang.org/x/mobile/cmd/gobind@latest && gomobile init` |
| **Node.js & npm** | `20+`（已測試 `24`） | 編譯 Vue 3 + Quasar 前端並執行 Capacitor CLI | `brew install node` |

---

## 2. Android 開發與裝置測試依賴

| 依賴項目 | 用途 | 安裝方式 |
|---|---|---|
| **JDK 21** | Capacitor 7 Android Gradle 外掛必要環境 | `brew install openjdk@21` |
| **Android SDK Command-Line Tools** *(或 Android Studio)* | 提供 `sdkmanager`、`adb`、編譯工具與 NDK | `brew install --cask android-commandlinetools` |
| **Android Platform & Build Tools** | 編譯 APK（`android-35` / `build-tools;35.0.0`） | `sdkmanager "platform-tools" "platforms;android-35" "build-tools;35.0.0"` |
| **Android NDK** | 供 `gomobile` 編譯 `libgojni.so`（`arm64-v8a` 等架構） | `sdkmanager "ndk;27.2.12479018"` |
| **手機端開啟 USB 偵錯** | 讓 `adb` 直接安裝並啟動測試版 APK | 手機：**設定 → 關於手機 → 連續點擊版本號碼 7 次 → 開發人員選項 → USB 偵錯** |

---

## 3. iOS 開發與裝置測試依賴（僅限 macOS）

| 依賴項目 | 用途 | 安裝方式 |
|---|---|---|
| **Xcode** | 編譯 iOS Capacitor 專案與簽署 `.ipa` | Mac App Store 安裝（並執行 `xcode-select --install`） |
| **CocoaPods** | 管理 Capacitor iOS 原生套件依賴 | `brew install cocoapods` |
| **Apple 開發者帳號** | 實機安裝測試與 App Store 上架 | 免費 Apple ID 可用於 Xcode 7 天本機實機測試 |

---

## 4. 編譯指令

```bash
# 1. 編譯 Go 核心程式庫
./scripts/build_go_mobile.sh android   # 產出 16KB 對齊的 biblemate.aar
./scripts/build_go_mobile.sh ios       # 產出 Mobilecore.xcframework

# 2. 編譯前端並同步 Capacitor
cd frontend && npm install && npm run build && npx cap sync

# 3. 安裝到已連接的 Android 手機
cd frontend/android && ./gradlew installDebug

# 4. 在 Xcode 開啟 iOS 專案
cd frontend && npx cap open ios
```
