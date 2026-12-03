# 將 Android 應用程式發佈至 Google Play 商店

本文件逐步說明如何為 **BibleMate AI**（`ai.biblemate.mobile`）完成簽署、打包與發佈至 **Google Play 商店**。

> **前置條件：** 請先完成[編譯、依賴環境與測試](building_and_testing.md)中的 Android 環境設定，確保能正常編譯 `biblemate.aar`、Vue/Quasar 前端與 Android Gradle 專案。

---

## 1. 註冊 Google Play 開發者帳號

1. 前往 [Google Play Console](https://play.google.com/console)，使用將持有此應用程式的 Google 帳號登入。
2. 完成開發者註冊並支付一次性 **25 美元** 註冊費。
3. 完成身分驗證（若以組織／公司身分發佈，須完成組織與 D-U-N-S 編號驗證）。

---

## 2. 建立上傳金鑰庫（僅需設定一次）

Google Play 採用 **Play 應用程式簽署（Play App Signing）**，由 Google 託管最終發佈金鑰，您只需使用**上傳金鑰（Upload Key）**簽署 `.aab` 並上傳。

產生發佈版上傳金鑰庫（請將檔案儲存在 git 儲存庫**之外**，或確認 `frontend/android/.gitignore` 已忽略 `*.jks` / `*.keystore`）：

```bash
mkdir -p ~/.android-keystores
keytool -genkeypair -v \
  -keystore ~/.android-keystores/biblemate-upload.jks \
  -alias biblemate-upload \
  -keyalg RSA \
  -keysize 2048 \
  -validity 10000
```

請將 `~/.android-keystores/biblemate-upload.jks` 與密碼妥善備份至安全的密碼管理工具。若遺失金鑰庫，必須向 Google Play Console 支援申請重設上傳金鑰。

---

## 3. 在 Gradle 中設定發佈簽署

建立 `frontend/android/keystore.properties`（切勿提交至 git）：

```properties
storeFile=/Users/<your-user>/.android-keystores/biblemate-upload.jks
storePassword=YOUR_KEYSTORE_PASSWORD
keyAlias=biblemate-upload
keyPassword=YOUR_KEY_PASSWORD
```

將 `keystore.properties` 及 `*.jks` / `*.keystore` 加入 `frontend/android/.gitignore`：

```gitignore
keystore.properties
*.jks
*.keystore
```

在 `frontend/android/app/build.gradle` 中載入 `keystore.properties`，並將 `signingConfigs.release` 套用至 `buildTypes.release`：

```groovy
def keystorePropertiesFile = rootProject.file("keystore.properties")
def keystoreProperties = new Properties()
if (keystorePropertiesFile.exists()) {
    keystoreProperties.load(new FileInputStream(keystorePropertiesFile))
}

android {
    ...
    signingConfigs {
        release {
            if (keystorePropertiesFile.exists()) {
                storeFile file(keystoreProperties['storeFile'])
                storePassword keystoreProperties['storePassword']
                keyAlias keystoreProperties['keyAlias']
                keyPassword keystoreProperties['keyPassword']
            }
        }
    }
    buildTypes {
        release {
            signingConfig signingConfigs.release
            minifyEnabled false
            proguardFiles getDefaultProguardFile('proguard-android.txt'), 'proguard-rules.pro'
        }
    }
}
```

---

## 4. 更新版本號並檢查資訊清單／設定

每次上傳新版本前：

1. **在 `frontend/android/app/build.gradle` 中遞增 `versionCode` 並更新 `versionName`**：
   ```groovy
   defaultConfig {
       applicationId "ai.biblemate.mobile"
       minSdkVersion rootProject.ext.minSdkVersion
       targetSdkVersion rootProject.ext.targetSdkVersion
       versionCode 1        // 必須嚴格大於 Play 商店先前上傳的版本號
       versionName "1.0"    // 顯示給使用者的版本名稱
   }
   ```
2. **確認 SDK 版本**：檢查 `frontend/android/variables.gradle`（`minSdkVersion = 26`、`compileSdkVersion = 36`、`targetSdkVersion = 36`）是否符合 Google Play 目前的目標 API 級別要求。
3. **檢視受限權限**：檢查 `frontend/android/app/src/main/AndroidManifest.xml`：
   - 目前宣告了 `MANAGE_EXTERNAL_STORAGE`。Google Play 嚴格管制此權限，除非您在 Play Console 提交有效的**所有檔案存取權**聲明，否則審核將會遭到拒絕（若僅透過 `@capacitor/filesystem` 存取應用程式專屬目錄，建議移除該權限）。
   - `frontend/capacitor.config.ts` 中設定了 `androidScheme: 'http'` 與 `cleartext: true`。若 Play Console 或安全掃描發出明文流量警告，請確認發佈版是否可改為 `https`，或說明其僅用於本機內部通訊。

---

## 5. 編譯已簽署的 Android App Bundle（`.aab`）

Google Play 規定新應用程式須使用 **Android App Bundle（`.aab`）** 格式而非 APK。

### 5.1 編譯 16 KB 頁面大小對齊的 Go 核心 AAR
Google Play 規定 Android 15+ 裝置上的原生程式庫須符合 16 KB ELF 頁面大小對齊。編譯腳本已內建 `-Wl,-z,max-page-size=16384`：

```bash
./scripts/build_go_mobile.sh android
```

此指令會產生 `frontend/android/app/libs/biblemate.aar`。

### 5.2 編譯前端並同步 Capacitor
```bash
cd frontend
npm install
npm run build
npx cap sync android
```

### 5.3 產生發佈版 `.aab`
```bash
cd frontend/android
./gradlew bundleRelease
```

已簽署的 `.aab` 檔案會產生於：
```text
frontend/android/app/build/outputs/bundle/release/app-release.aab
```

### 5.4（選用）於本機驗證 `.aab`
可使用 `bundletool`（`brew install bundletool`）在實機上測試安裝 `.aab`：

```bash
bundletool build-apks \
  --bundle=frontend/android/app/build/outputs/bundle/release/app-release.aab \
  --output=app-release.apks \
  --ks="$HOME/.android-keystores/biblemate-upload.jks" \
  --ks-key-alias=biblemate-upload

bundletool install-apks --apks=app-release.apks
```

---

## 6. 在 Google Play Console 建立與設定應用程式

1. 開啟 [Google Play Console](https://play.google.com/console) → **所有應用程式** → **建立應用程式**。
2. 填寫基本資料：
   - **應用程式名稱：** `BibleMate AI`
   - **預設語言**
   - **應用程式或遊戲：** 應用程式
   - **免費或付費：** 免費（或付費）
   - 同意《開發人員計畫政策》與美國出口法規。
3. 在**設定應用程式**（主控台／政策檢查清單）中完成所有必填項目：
   - **隱私權政策：** 填寫已託管的隱私權政策網址。
   - **應用程式存取權：** 說明是否需要登入或 API 金鑰（如有需要，請提供測試帳號或操作說明）。
   - **廣告：** 聲明應用程式是否包含廣告。
   - **內容分級：** 完成 IARC 問卷。
   - **目標對象：** 選擇適用年齡層。
   - **新聞應用程式 / COVID-19 / 金融功能 / 健康：** 依實際情況聲明（通常選「否」）。
   - **資料安全性：** 聲明收集／分享的使用者資料類型（例如本機聖經筆記與選用的 AI API 請求）以及傳輸加密方式。
   - **政府應用程式：** 選擇「否」。

---

## 7. 準備商店資訊

前往**拓展使用者群** → **商店存在感** → **主要商店資訊**，提供以下內容：

- **應用程式名稱：** `BibleMate AI`（最多 30 個字元）
- **簡短說明**（最多 80 個字元）
- **完整說明**（最多 4,000 個字元）
- **應用程式圖示：** `512 × 512` 像素 PNG（32 位元，無透明通道）
- **置頂圖片：** `1024 × 500` 像素 PNG 或 JPEG
- **手機螢幕擷取畫面：** 至少 2 張（16:9 或 9:16，最小邊 320 px，最大邊 3840 px）
- **平板電腦螢幕擷取畫面**（7 吋與 10 吋，建議提供）
- **應用程式類別**（例如 *圖書與參考資源*）及**聯絡資訊**（支援電子郵件、選填網站）

---

## 8. 透過內部測試／封閉測試軌道測試（建議）

在發佈至正式版之前（注意：新註冊的個人開發者帳號**必須**先通過封閉測試並滿足測試人數與天數要求，才能解鎖正式版發佈權限）：

1. 在 Play Console 前往**測試** → **內部測試**（或**封閉測試**）。
2. 點選**建立新版本**。
3. 若系統提示啟用 **Play 應用程式簽署**，接受預設值即可（由 Google 託管應用程式簽署金鑰）。
4. 上傳 `frontend/android/app/build/outputs/bundle/release/app-release.aab`。
5. 輸入**版本名稱**（例如 `1.0 (1)`）與**版本資訊**。
6. 透過電子郵件清單新增測試人員並分享加入連結。
7. 點選**下一步** → **儲存** → **開始推出至內部／封閉測試**。

---

## 9. 推出至正式版（Production）

1. 測試驗證完成且所有政策／商店資訊項目均顯示綠色勾號後，前往**發佈** → **正式版**。
2. 點選**建立新版本**（或從測試軌道**升級版本**，確保直接使用已驗證的 `.aab`）。
3. 在**正式版** → **國家／地區**中選擇發佈的國家／地區。
4. 檢視並排除任何警告或錯誤（例如缺少聲明或受限權限）。
5. 點選**下一步** → **開始推出至正式版**（建議首次採用階段式推出，例如先發佈 `10%` 或 `20%`，確認穩定後再調升至 `100%`）。
6. 等待 Google Play 審核（首次發佈通常需要數小時至數天）。

---

## 10. 後續更新檢查清單

每次發佈更新時：
1. 在 `frontend/android/app/build.gradle` 中遞增 `versionCode`（至少 `+1`）並更新 `versionName`。
2. 重新編譯 Go 核心（`./scripts/build_go_mobile.sh android`）、前端（`npm run build && npx cap sync android`）以及 `.aab`（`./gradlew bundleRelease`）。
3. 將新的 `app-release.aab` 上傳至 Google Play Console 的**測試**或**正式版**軌道並發佈。
