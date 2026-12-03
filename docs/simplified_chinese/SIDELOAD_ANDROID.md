# 在 Android 上侧载安装 BibleMate AI

从 macOS 构建、安装并排查 **BibleMate AI** 于 Android 手机或平板（含 Android 16 / 16 KB 分页大小设备，如 Pixel 10 Pro）的完整步骤指南。

---

## 1. 前置需求（一次性配置）

1. **Go 与 Node.js**：确认已安装 `go`（1.23+）与 `node` / `npm`。
2. **Java 21**（Capacitor 7 与 Android Gradle 所需）：
   ```bash
   brew install openjdk@21
   ```
3. **Android 命令行工具（SDK、NDK、`adb`）** *（或安装 Android Studio）*：
   ```bash
   brew install --cask android-commandlinetools
   ```
4. **安装 Android SDK 36、Build-Tools、Platform-Tools 与 NDK**：
   ```bash
   export JAVA_HOME=/opt/homebrew/opt/openjdk@21/libexec/openjdk.jdk/Contents/Home
   export ANDROID_HOME=/opt/homebrew/share/android-commandlinetools
   export PATH="$JAVA_HOME/bin:$ANDROID_HOME/platform-tools:$PATH"

   yes | sdkmanager --sdk_root="$ANDROID_HOME" --licenses
   sdkmanager --sdk_root="$ANDROID_HOME" \
     "platform-tools" \
     "platforms;android-36" \
     "build-tools;36.0.0" \
     "ndk;27.3.13750724"
   ```
5. **Go Mobile（`gomobile` + `gobind`）**：
   ```bash
   go install golang.org/x/mobile/cmd/gomobile@latest
   go install golang.org/x/mobile/cmd/gobind@latest
   export PATH="$(go env GOPATH)/bin:$PATH"
   gomobile init
   ```

---

## 2. 准备您的 Android 设备

1. 在 Android 设备打开 **设置 → 关于手机**，连续点击**版本号** 7 次以启用**开发者选项**。
2. 打开 **设置 → 系统 → 开发者选项**，启用 **USB 调试**。
3. 通过 USB 连接设备，并在手机上点击**允许 USB 调试**。
4. 确认电脑已识别设备：
   ```bash
   /opt/homebrew/share/android-commandlinetools/platform-tools/adb devices -l
   ```
   设备应显示为 `device`（而非 `unauthorized`）。

---

## 3. 构建并侧载 APK

在项目根目录（`/Users/admin/dev/biblematemobile`）运行：

```bash
./scripts/build_android_apk.sh
```

该脚本会自动完成：
1. 构建 `frontend/android/app/libs/biblemate.aar`（通过 `-Wl,-z,max-page-size=16384` 对齐 16 KB 分页大小）。
2. 构建 Vue 3 + Quasar 前端（`npm run build`）并同步 Capacitor（`npx cap sync`）。
3. 使用 Gradle 编译 `frontend/android/app/build/outputs/apk/debug/app-debug.apk`。

安装到已连接的设备：
```bash
ADB=/opt/homebrew/share/android-commandlinetools/platform-tools/adb
$ADB install -r frontend/android/app/build/outputs/apk/debug/app-debug.apk
```

### 通过文件管理器添加数据与自定义资源（`Documents/biblemate`）

授予 `MANAGE_EXTERNAL_STORAGE` 权限后，BibleMate AI 会直接读取 `/storage/emulated/0/Documents/biblemate`：
1. 先通过 `adb`（或在手机 **设置 → 应用 → BibleMate AI → 权限／所有文件访问权限**）授予所有文件访问权限：
   ```bash
   $ADB shell appops set ai.biblemate.mobile MANAGE_EXTERNAL_STORAGE allow
   ```
2. 使用 Android **文件** App（或通过 USB 文件传输从电脑）将文件复制到对应文件夹：
   - `Documents/biblemate/data/` *（主要圣经、注释书、原文字典、语音等）*
   - `Documents/biblemate/data_custom/` *（自定义 `.bible`、`.clause`、`.book`、`tagged_translations.sqlite` 等）*
   - `Documents/biblemate/notes/` *（Markdown 笔记）*
3. 重启 App（或在设置中点击**重新扫描**）即可加载新增的文件。

### 启动或重新加载应用

- **在手机上**：从最近任务中上滑关闭，再点击 **BibleMate AI** 图标重新打开。
- **从终端**：
  ```bash
  $ADB shell am force-stop ai.biblemate.mobile
  $ADB shell am start -n ai.biblemate.mobile/.MainActivity
  ```

---

## 4. 故障排查

| 问题 | 原因 | 解决方法 |
|---|---|---|
| **Android 16 启动警告**（*“不支持 Android 16 / 16 KB 分页大小”*） | 原生 `.so`（`libgojni.so`）未对齐 16 KB 或 `targetSdk < 36`。 | 确认 `scripts/build_go_mobile.sh` 包含 `CGO_LDFLAGS="-Wl,-z,max-page-size=16384"`，且 `frontend/android/variables.gradle` 中 `compileSdkVersion = 36` 与 `targetSdkVersion = 36`。 |
| **Gradle 错误：`Cannot find a Java installation ... languageVersion=21`** | Capacitor 7 需要 Java 21。 | 安装 `openjdk@21` 并设置 `JAVA_HOME=/opt/homebrew/opt/openjdk@21/libexec/openjdk.jdk/Contents/Home`。 |
| **Manifest 合并错误：`minSdkVersion 23 cannot be smaller than 26`** | `biblemate.aar` 使用 `-androidapi 26` 构建。 | 在 `frontend/android/variables.gradle` 保持 `minSdkVersion = 26`。 |
| **`adb devices` 显示 `unauthorized` 或为空** | 尚未确认 USB 调试授权或使用了仅充电线。 | 解锁手机并接受 RSA 指纹弹窗，或将 USB 模式切换为**文件传输**。 |
| **App 找不到 `Documents/biblemate` 数据** | Android 分区存储限制需要 `MANAGE_EXTERNAL_STORAGE` 权限。 | 运行 `adb shell appops set ai.biblemate.mobile MANAGE_EXTERNAL_STORAGE allow`，或在应用信息中允许**所有文件访问权限**。 |
| **查看实时 App／WebView 日志** | 排查启动或 JS/Go 问题。 | 运行 `adb logcat -s Capacitor:V BibleMateCore:V AndroidRuntime:E chromium:V`。 |
