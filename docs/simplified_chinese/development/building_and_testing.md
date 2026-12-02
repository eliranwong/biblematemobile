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
