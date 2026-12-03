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

---

## 5. 直接分發 APK（不透過 Google Play）

如果希望不經過 Google Play 直接將安裝檔分享給朋友或測試人員：

- **偵錯版 APK：** 在 `frontend/android` 執行 `./gradlew assembleDebug`，會產出 `frontend/android/app/build/outputs/apk/debug/app-debug.apk`。
- **已簽署發佈版 APK：** 設定好 `signingConfigs.release` 後（見[將 Android 應用程式發佈至 Google Play 商店](publishing_android_play_store.md)），執行 `./gradlew assembleRelease` 可產出 `frontend/android/app/build/outputs/apk/release/app-release.apk`。
- **安裝方式：** 接收者在 Android 手機上開啟 `.apk`，依提示允許 **「安裝未知的應用程式」** 後點選**安裝**即可。

### Android 相容性與首次啟動行為
- **支援的系統版本：** `minSdkVersion = 26`（Android 8.0）至 `targetSdkVersion = 36`（Android 16），內含四種架構（`arm64-v8a`、`armeabi-v7a`、`x86`、`x86_64`）。
- **16 KB 頁面大小支援：** `libgojni.so` 已使用 `-Wl,-z,max-page-size=16384` 編譯，同一份 APK 可同時相容舊款 4 KB 頁面大小裝置與 Android 15/16 的 16 KB 頁面大小裝置。
- **首次啟動下載：** 首次啟動時（預設啟用 `check_library_on_launch`），應用程式會呼叫 `PrepareLibrary()` 從 GitHub 自動下載缺少的資料庫（需要連網）。
- **預設儲存路徑：** 在沒有 `Documents/biblemate` 的新裝置上，資料會下載至應用程式私有目錄（`/data/user/0/ai.biblemate.mobile/files/biblemate`，即 `getContext().getFilesDir()/biblemate`）；若 `/storage/emulated/0/Documents/biblemate` 已存在且可讀取，則會優先使用該目錄。
