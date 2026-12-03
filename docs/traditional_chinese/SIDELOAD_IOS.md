# 在 iOS / iPadOS 上側載安裝 BibleMate AI

從 macOS 使用 Xcode 建置、側載並排解 **BibleMate AI** 於 iPhone 或 iPad 的完整步驟指南。

---

## 1. 前置需求（一次性設定）

1. **Xcode**（從 Mac App Store 安裝）— 安裝後請先開啟一次以同意授權條款並安裝 iOS 平台元件。
2. **CocoaPods**：
   ```bash
   brew install cocoapods
   ```
3. **Go Mobile（`gomobile` + `gobind`）**：
   ```bash
   go install golang.org/x/mobile/cmd/gomobile@latest
   go install golang.org/x/mobile/cmd/gobind@latest
   export PATH="$(go env GOPATH)/bin:$PATH"
   gomobile init
   ```
4. **Apple ID**：於 **Xcode → Settings (`⌘,`) → Accounts** 登入您的 Apple ID。

---

## 2. 建置 Go 核心並同步 Capacitor iOS

在 `/Users/admin/dev/biblematemobile` 執行：

1. **建置 `Mobilecore.xcframework`**：
   ```bash
   ./scripts/build_go_mobile.sh ios
   ```
   *（輸出至 `ios_template/Mobilecore.xcframework` — 請確認已連結到 Xcode `App` target 的 **Frameworks, Libraries, and Embedded Content**。）*
2. **建置 Vue 3 + Quasar 介面並同步至 iOS**：
   ```bash
   cd frontend
   npm run cap:sync
   ```
3. **開啟 Xcode 工作區** *（務必開啟 `.xcworkspace`，而非 `.xcodeproj`）*：
   ```bash
   npx cap open ios
   ```

---

## 3. 設定 Xcode 並側載至 iPhone / iPad

1. 用 USB 連接您的 iPhone 或 iPad，並在裝置上點選**信任這部電腦**。
2. 在 iOS/iPadOS 裝置上開啟**開發者模式**（若有提示）：**設定 → 隱私權與安全性 → 開發者模式 → 開啟**（需重新啟動裝置）。
3. 在 Xcode 中：
   - 於左側導覽列點選 **`App`** → **TARGETS → App**。
   - **Signing & Capabilities → Team**：選擇您的 Apple ID / Team。
   - **Bundle Identifier**：保持 `ai.biblemate.mobile`（若個人免費帳號需避開衝突可改用自訂識別碼）。
   - **Background Modes**（在 Signing & Capabilities 下）：**只勾選 `Audio, AirPlay, and Picture in Picture`**（用於聖經語音與廣播背景播放），其餘項目請勿勾選。
4. 從頂部裝置選單選擇您的 iPhone/iPad，點擊 **Run (`▶`)**。

*（註：Xcode 專案與 target 名稱依 Capacitor 慣例為 `App`，但裝置主畫面顯示的名稱為 **`BibleMate AI`**，由 `ios/App/App/Info.plist` 中的 `CFBundleDisplayName` 決定。）*

---

## 4. 在裝置上信任開發者憑證

首次使用開發／個人免費憑證安裝後，點擊圖示會出現 **「不受信任的開發者」** 提示：

1. 在 iPhone/iPad 上開啟 **設定 → 一般 → VPN 與裝置管理**。
2. 在**開發者 App** 下點選您的 Apple ID（`Apple Development: ...`）。
3. 點選**信任 "..."** 並確認**信任** *（初次驗證需連線至網際網路）*。
4. 返回主畫面並開啟 **BibleMate AI**。

---

## 5. 在 iOS / iPadOS 透過檔案管理加入資料與自訂資源

iOS 應用程式採沙盒隔離，會讀取各自容器內的 `Documents/biblemate`，並透過 `UIFileSharingEnabled` 與 `LSSupportsOpeningDocumentsInPlace` 開放給**檔案（Files）** App 存取：
1. 在 iPhone/iPad 開啟**檔案（Files）** App（或連接 Mac 後於 **Finder → 裝置 → 檔案** 中開啟）。
2. 前往 **我的 iPad / 我的 iPhone → BibleMate AI → `biblemate/`**。
3. 將檔案放入對應子資料夾：
   - `biblemate/data/` *（主要聖經、註釋書、原文字典、語音等）*
   - `biblemate/data_custom/` *（自訂 `.bible`、`.clause`、`.book`、`tagged_translations.sqlite` 等）*
   - `biblemate/notes/` *（Markdown 筆記）*
4. 重新啟動 App（或在設定中點擊**重新掃描**）即可載入新增檔案；或於首次啟動時使用內建的 **Library Setup** 下載預設資料庫。

---

## 6. 疑難排解

| 問題 | 原因 | 解決方法 |
|---|---|---|
| **啟動後全黑／空白畫面**（`⚡️ Error: The file "public" couldn't be opened.`） | Capacitor 預設 `Router` 對根網址呼叫 `URL(fileURLWithPath: "")`，在 iPadOS/iOS 上會解析成 `.app` 套件路徑並回傳 `.../public` 而非 `.../public/index.html`。 | 確認 `frontend/ios/App/App/BibleMateViewController.swift` 已覆寫 `router()` 並使用 `BibleMateRouter`（本專案與 `ios_template/` 皆已內建）。 |
| **`Your development team has reached the maximum number of registered iPad/iPhone devices`** | 免費 Apple ID（Personal Team）對註冊裝置數量有嚴格上限，且 Apple 不提供免費帳號刪除舊裝置。 | 於 **Xcode → Settings → Accounts** 新增另一個 Apple ID、使用 Xcode **iPad / iPhone 模擬器**（無裝置數量限制），或使用付費 Apple Developer 帳號。 |
| **點擊 App 時跳出 `Untrusted Developer`** | 裝置尚未信任側載的開發者憑證。 | 前往 **設定 → 一般 → VPN 與裝置管理 → 開發者 App** 信任該憑證。 |
| **CocoaPods 或 `npx cap sync ios` 失敗** | 尚未安裝 `pod`，或誤開了 `.xcodeproj` 而非 `.xcworkspace`。 | 執行 `brew install cocoapods`，再執行 `cd frontend && npm run cap:sync`，並務必開啟 `frontend/ios/App/App.xcworkspace`。 |
| **從 Mac 查看 iOS 裝置即時日誌** | 排解啟動或 WebView 錯誤。 | 執行 `xcrun devicectl list devices`，再執行 `xcrun devicectl device process launch --terminate-existing --console --device <DEVICE_UUID> ai.biblemate.mobile`。 |
