# 在 Android 上側載安裝 BibleMate AI

從 macOS 建置、安裝並排解 **BibleMate AI** 於 Android 手機或平板（包含 Android 16 / 16 KB 分頁大小裝置，例如 Pixel 10 Pro）的完整步驟指南。

---

## 1. 前置需求（一次性設定）

1. **Go 與 Node.js**：確認已安裝 `go`（1.23+）與 `node` / `npm`。
2. **Java 21**（Capacitor 7 與 Android Gradle 所需）：
   ```bash
   brew install openjdk@21
   ```
3. **Android 命令列工具（SDK、NDK、`adb`）** *（或安裝 Android Studio）*：
   ```bash
   brew install --cask android-commandlinetools
   ```
4. **安裝 Android SDK 36、Build-Tools、Platform-Tools 與 NDK**：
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

## 2. 準備您的 Android 裝置

1. 在 Android 裝置開啟 **設定 → 關於手機**，連續點擊**版本號碼** 7 次以啟用**開發人員選項**。
2. 開啟 **設定 → 系統 → 開發人員選項**，啟用 **USB 偵錯**。
3. 透過 USB 連接裝置，並在手機上點選**允許 USB 偵錯**。
4. 確認電腦已偵測到裝置：
   ```bash
   /opt/homebrew/share/android-commandlinetools/platform-tools/adb devices -l
   ```
   裝置應顯示為 `device`（而非 `unauthorized`）。

---

## 3. 建置並側載 APK

在專案根目錄（`/Users/admin/dev/biblematemobile`）執行：

```bash
./scripts/build_android_apk.sh
```

此腳本會自動完成：
1. 建置 `frontend/android/app/libs/biblemate.aar`（透過 `-Wl,-z,max-page-size=16384` 對齊 16 KB 分頁大小）。
2. 建置 Vue 3 + Quasar 前端（`npm run build`）並同步 Capacitor（`npx cap sync`）。
3. 使用 Gradle 編譯 `frontend/android/app/build/outputs/apk/debug/app-debug.apk`。

安裝到已連接的裝置：
```bash
ADB=/opt/homebrew/share/android-commandlinetools/platform-tools/adb
$ADB install -r frontend/android/app/build/outputs/apk/debug/app-debug.apk
```

### 透過檔案管理員加入資料與自訂資源（`Documents/biblemate`）

授予 `MANAGE_EXTERNAL_STORAGE` 權限後，BibleMate AI 會直接讀取 `/storage/emulated/0/Documents/biblemate`：
1. 先透過 `adb`（或於手機 **設定 → 應用程式 → BibleMate AI → 權限／所有檔案存取權**）授予所有檔案存取權限：
   ```bash
   $ADB shell appops set ai.biblemate.mobile MANAGE_EXTERNAL_STORAGE allow
   ```
2. 使用 Android **檔案** App（或透過 USB 檔案傳輸從電腦）將檔案複製到對應資料夾：
   - `Documents/biblemate/data/` *（主要聖經、註釋書、原文字典、語音等）*
   - `Documents/biblemate/data_custom/` *（自訂 `.bible`、`.clause`、`.book`、`tagged_translations.sqlite` 等）*
   - `Documents/biblemate/notes/` *（Markdown 筆記）*
3. 重新啟動 App（或在設定中點擊**重新掃描**）即可載入新增的檔案。

### 啟動或重新載入應用程式

- **在手機上**：從最近使用的應用程式中向上滑掉關閉，再點擊 **BibleMate AI** 圖示重新開啟。
- **從終端機**：
  ```bash
  $ADB shell am force-stop ai.biblemate.mobile
  $ADB shell am start -n ai.biblemate.mobile/.MainActivity
  ```

---

## 4. 疑難排解

| 問題 | 原因 | 解決方法 |
|---|---|---|
| **Android 16 啟動警告**（*「不支援 Android 16 / 16 KB 分頁大小」*） | 原生 `.so`（`libgojni.so`）未對齊 16 KB 或 `targetSdk < 36`。 | 確認 `scripts/build_go_mobile.sh` 帶有 `CGO_LDFLAGS="-Wl,-z,max-page-size=16384"`，且 `frontend/android/variables.gradle` 中 `compileSdkVersion = 36` 與 `targetSdkVersion = 36`。 |
| **Gradle 錯誤：`Cannot find a Java installation ... languageVersion=21`** | Capacitor 7 需要 Java 21。 | 安裝 `openjdk@21` 並設定 `JAVA_HOME=/opt/homebrew/opt/openjdk@21/libexec/openjdk.jdk/Contents/Home`。 |
| **Manifest 合併錯誤：`minSdkVersion 23 cannot be smaller than 26`** | `biblemate.aar` 以 `-androidapi 26` 建置。 | 在 `frontend/android/variables.gradle` 維持 `minSdkVersion = 26`。 |
| **`adb devices` 顯示 `unauthorized` 或空白** | 尚未確認 USB 偵錯授權或僅使用充電線。 | 解鎖手機並接受 RSA 指紋提示，或將 USB 模式切換為**檔案傳輸**。 |
| **App 找不到 `Documents/biblemate` 資料** | Android 分區儲存限制需有 `MANAGE_EXTERNAL_STORAGE` 權限。 | 執行 `adb shell appops set ai.biblemate.mobile MANAGE_EXTERNAL_STORAGE allow`，或在應用程式資訊中允許**所有檔案存取權**。 |
| **查看即時 App／WebView 日誌** | 排解啟動或 JS/Go 問題。 | 執行 `adb logcat -s Capacitor:V BibleMateCore:V AndroidRuntime:E chromium:V`。 |
