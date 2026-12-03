# 编译、依赖环境与测试（Android & iOS）

本文档列出开发与编译 **BibleMate AI Mobile**（Android 与 iOS）所需的所有电脑与设备依赖环境。

---

## 1. 核心共用依赖（Android 与 iOS 均需安装）

| 工具 | 最低版本 | 用途 | 安装方式（macOS Homebrew） |
|---|---|---|---|
| **Go** | `1.23+`（已测试 `1.26`） | 编译纯 Go SQLite 圣经／研经／笔记／AI 引擎 | `brew install go` |
| **gomobile & gobind** | 最新版 | 将 Go 打包为 Android `.aar` 与 iOS `.xcframework` | `go install golang.org/x/mobile/cmd/gomobile@latest && go install golang.org/x/mobile/cmd/gobind@latest && gomobile init` |
| **Node.js & npm** | `20+`（已测试 `24`） | 编译 Vue 3 + Quasar 前端并运行 Capacitor CLI | `brew install node` |

---

## 2. Android 开发与设备测试依赖

| 依赖项目 | 用途 | 安装方式 |
|---|---|---|
| **JDK 21** | Capacitor 7 Android Gradle 插件必要环境 | `brew install openjdk@21` |
| **Android SDK Command-Line Tools** *(或 Android Studio)* | 提供 `sdkmanager`、`adb`、编译工具与 NDK | `brew install --cask android-commandlinetools` |
| **Android Platform & Build Tools** | 编译 APK（`android-35` / `build-tools;35.0.0`） | `sdkmanager "platform-tools" "platforms;android-35" "build-tools;35.0.0"` |
| **Android NDK** | 供 `gomobile` 编译 `libgojni.so`（`arm64-v8a` 等架构） | `sdkmanager "ndk;27.2.12479018"` |
| **手机端开启 USB 调试** | 让 `adb` 直接安装并启动测试版 APK | 手机：**设置 → 关于手机 → 连续点击版本号 7 次 → 开发者选项 → USB 调试** |

---

## 3. iOS 开发与设备测试依赖（仅限 macOS）

| 依赖项目 | 用途 | 安装方式 |
|---|---|---|
| **Xcode** | 编译 iOS Capacitor 项目与签署 `.ipa` | Mac App Store 安装（并运行 `xcode-select --install`） |
| **CocoaPods** | 管理 Capacitor iOS 原生套件依赖 | `brew install cocoapods` |
| **Apple 开发者账号** | 真机安装测试与 App Store 上架 | 免费 Apple ID 可用于 Xcode 7 天本地真机测试 |

---

## 4. 编译命令

```bash
# 1. 编译 Go 核心库
./scripts/build_go_mobile.sh android   # 生成 16KB 对齐的 biblemate.aar
./scripts/build_go_mobile.sh ios       # 生成 Mobilecore.xcframework

# 2. 编译前端并同步 Capacitor
cd frontend && npm install && npm run build && npx cap sync

# 3. 安装到已连接的 Android 手机
cd frontend/android && ./gradlew installDebug

# 4. 在 Xcode 打开 iOS 项目
cd frontend && npx cap open ios
```

---

## 5. 直接分发 APK（不通过 Google Play）

如果希望不经过 Google Play 直接把安装包分享给朋友或测试人员：

- **调试版 APK：** 在 `frontend/android` 运行 `./gradlew assembleDebug`，生成 `frontend/android/app/build/outputs/apk/debug/app-debug.apk`。
- **签名发布版 APK：** 配置好 `signingConfigs.release` 后（见[将 Android 应用发布到 Google Play 商店](publishing_android_play_store.md)），运行 `./gradlew assembleRelease` 可生成 `frontend/android/app/build/outputs/apk/release/app-release.apk`。
- **安装方式：** 接收者在 Android 手机上打开 `.apk`，按提示允许 **“安装未知应用”** 后点击**安装**即可。

### Android 兼容性与首次启动行为
- **支持的系统版本：** `minSdkVersion = 26`（Android 8.0）至 `targetSdkVersion = 36`（Android 16），内置全部四种架构（`arm64-v8a`、`armeabi-v7a`、`x86`、`x86_64`）。
- **16 KB 页大小支持：** `libgojni.so` 已使用 `-Wl,-z,max-page-size=16384` 编译，同一份 APK 可同时兼容旧款 4 KB 页大小设备以及 Android 15/16 的 16 KB 页大小设备。
- **首次启动下载：** 首次启动时（默认开启 `check_library_on_launch`），应用会调用 `PrepareLibrary()` 从 GitHub 自动下载缺失的数据库（需要联网）。
- **默认存储路径：** 在没有 `Documents/biblemate` 的新设备上，数据会下载至应用私有目录（`/data/user/0/ai.biblemate.mobile/files/biblemate`，即 `getContext().getFilesDir()/biblemate`）；若 `/storage/emulated/0/Documents/biblemate` 已存在且可读，则会优先使用该目录。
