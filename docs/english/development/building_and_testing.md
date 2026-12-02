# Building, Dependencies & Testing (Android & iOS)

This document lists **every dependency** required on your development machine to build **BibleMate AI Mobile** for **Android** and **iOS**.

---

## 1. Core Dependencies (Required for Both Android & iOS)

| Tool | Minimum Version | Purpose | Install (macOS Homebrew) |
|---|---|---|---|
| **Go** | `1.23+` (tested on `1.26`) | Compiles the pure-Go SQLite Bible/study/notes/AI engine | `brew install go` |
| **gomobile & gobind** | Latest | Packages Go into Android `.aar` and iOS `.xcframework` | `go install golang.org/x/mobile/cmd/gomobile@latest && go install golang.org/x/mobile/cmd/gobind@latest && gomobile init` |
| **Node.js & npm** | `20+` (tested on `24`) | Builds Vue 3 + Quasar frontend & runs Capacitor CLI | `brew install node` |

---

## 2. Android Device & Build Dependencies

| Dependency | Purpose | Install |
|---|---|---|
| **Java Development Kit (JDK 21)** | Required by Capacitor 7 Android Gradle plugins (`@capacitor/filesystem`, etc.) | `brew install openjdk@21` |
| **Android SDK Command-Line Tools** *(or Android Studio)* | Provides `sdkmanager`, `adb`, build tools, and NDK | `brew install --cask android-commandlinetools` |
| **Android Platform & Build Tools** | Compiles APK (`android-35` / `build-tools;35.0.0`) | `sdkmanager "platform-tools" "platforms;android-35" "build-tools;35.0.0"` |
| **Android NDK** | Required by `gomobile` to compile `libgojni.so` for `arm64-v8a` / `armeabi-v7a` / `x86_64` | `sdkmanager "ndk;27.2.12479018"` |
| **USB Debugging on Android Device** | Lets `adb` install and launch debug APKs directly on your phone | On phone: **Settings → About phone → tap Build number 7× → Developer options → USB debugging** |

### Environment Variables (`~/.zshrc` or `~/.bashrc`)
```bash
export JAVA_HOME="/opt/homebrew/opt/openjdk@21/libexec/openjdk.jdk/Contents/Home"
export ANDROID_HOME="$HOME/Library/Android/sdk"
export ANDROID_SDK_ROOT="$ANDROID_HOME"
export PATH="$JAVA_HOME/bin:$ANDROID_HOME/platform-tools:$ANDROID_HOME/cmdline-tools/latest/bin:$PATH"
```

---

## 3. iOS Device & Build Dependencies (macOS Only)

| Dependency | Purpose | Install |
|---|---|---|
| **Xcode** | Compiles iOS Swift/ObjC Capacitor app & signs `.ipa` | Mac App Store (`xcode-select --install` for CLI tools) |
| **CocoaPods** | Manages Capacitor iOS native dependencies | `brew install cocoapods` |
| **Apple Developer Account** | Required for installing on physical iPhone/iPad & App Store distribution | Free Apple ID works for 7-day local device testing in Xcode |

---

## 4. Build Commands

### 1. Build Go Core Libraries
```bash
# Android AAR (16 KB page-size aligned for Android 15+)
./scripts/build_go_mobile.sh android

# iOS XCFramework (macOS with Xcode installed)
./scripts/build_go_mobile.sh ios
```

### 2. Build Frontend & Sync Capacitor
```bash
cd frontend
npm install
npm run build
npx cap sync
```

### 3. Build & Install on Connected Android Device
```bash
cd frontend/android
./gradlew installDebug
```

### 4. Open iOS Project in Xcode
```bash
cd frontend
npx cap open ios
```
Then copy [ios_template/BibleMateCorePlugin.swift](../../../ios_template/BibleMateCorePlugin.swift), merge [ios_template/Info.plist.additions.xml](../../../ios_template/Info.plist.additions.xml), link `Mobilecore.xcframework`, and press **Run** in Xcode.

### 5. Run Go Unit Tests
```bash
cd go
go test ./internal/...
```
