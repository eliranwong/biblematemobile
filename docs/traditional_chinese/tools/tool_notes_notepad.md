# 筆記、筆記本與 Google Drive 同步

**BibleMate AI Mobile** 採用**本地優先（Local-First）**設計儲存您的研經筆記：每則筆記皆以標準 **Markdown（`.md`）** 檔案儲存在裝置本機（Android 為 `Documents/biblemate/notes/`；iOS 為 Apple **「檔案」** App 中的 **我的 iPhone / iPad → BibleMate AI → notes/**），並支援選用的 Google Drive 雙向同步與 `.zip` 備份封存。

---

## 經文筆記（`Notes`）與主題筆記（`Notepad`）

### 單節、整章與書卷筆記（`Notes`）
- **三種層級**：可在當前經文的**單節**（`<b>_<c>_<v>.md`）、**整章**（`<b>_<c>_0.md`）與**書卷**（`<b>_0_0.md`）筆記之間流暢切換。
- **經文註記**：已有儲存筆記的經節與書卷會在聖經閱讀區顯示註記圖示。
- **搜索所有筆記**：跨所有單節、整章、書卷、筆記本與主題筆記檔案進行搜索，並直接跳轉至對應經文。
- **即時經文連結**：預覽模式中的可點擊經文連結可直接在聖經區開啟該段經文。

### 全域筆記本與多主題筆記（`Notepad`）
- **預設筆記本（`notepad.md`）**：常駐的通用 Markdown 草稿本（`notes/notepad.md`），適合記錄靈感或貼上來自 BibleMate 代理與聖經閱讀區的引文。
- **多主題筆記（`notes/topics/*.md`）**：點擊筆記本工具列的**新增筆記**（`note_add`），即可在 `notes/topics/` 建立獨立的主題 Markdown 檔案（例如 `faith.md` 或 `prayer.md`）。
- **主題抽屜**：點擊 **Topics** 瀏覽、篩選並切換 `Notepad` 與所有已儲存的主題筆記。

---

## Google Drive 雙向同步

可選用您自己的 Google Drive OAuth 憑證在手機與桌面裝置間同步筆記。Google 需要 OAuth 2.0 **Client ID** 與 **Client Secret**，讓 BibleMate AI Mobile 登入您的 Google 帳號並將筆記私密儲存在 Google Drive 應用程式資料夾（`drive.appdata`）中。

### 如何建立 Google Client ID 與 Client Secret

1. **建立 Google Cloud 專案**
   - 開啟 [Google Cloud Console](https://console.cloud.google.com/) 並登入 Google 帳號。
   - 點擊頁面上方的專案選取器，選擇 **New Project**（例如命名為 `BibleMate Notes`）。
2. **啟用 Google Drive API**
   - 開啟 **APIs & Services → Library**，搜索 **Google Drive API** 並點擊 **Enable**。
3. **設定 OAuth 同意畫面**
   - 開啟 **APIs & Services → OAuth consent screen**（或 **Google Auth Platform**），選擇 **External**、填寫 **App name**（例如 `BibleMate Notes`），並在 **Test users** 加入您的 Google 電子郵件。
4. **建立並複製 Client ID 與 Client Secret**
   - 開啟 **APIs & Services → Credentials**（或 **Google Auth Platform → Clients**）。
   - 點擊 **+ Create Credentials → OAuth client ID**，將 **Application type** 設為 **Desktop app**（或 **Web application** 並將重新導向 URI 設為 `http://127.0.0.1:33355/auth`），點擊 **Create** 後複製 **Client ID** 與 **Client secret**。

### 在 BibleMate AI Mobile 連線與同步

1. 在 BibleMate AI Mobile 開啟**設定**，將憑證貼入 **Google 用戶端 ID** 與 **Google 用戶端密鑰**並儲存。
2. 在**筆記**或**筆記本**中點擊 **Google Drive** 雲端按鈕，依瀏覽器畫面登入 Google 並授予權限。
3. 隨時點擊 **Google Drive** 雲端按鈕即可立即同步；儲存後、啟動時與背景亦會自動同步。

---

## `.zip` 備份與匯入

- **匯出筆記 Zip**：將整個 `notes/` 資料夾打包為 `.zip` 封存檔以便分享或備份。
- **匯入筆記封存檔**：從 `.zip` 備份檔還原或合併筆記。
