# 資料存取、綁定與擴充

---

## SQLite 連線池與記憶體查詢（`internal/db/`）

- `internal/db/pool.go` 管理 `~/biblemate/data/` 與 `~/biblemate/data_custom/` 下 `.bible`、`.commentary`、`.lexicon`、`.book`、`.clause`、`morphology.sqlite`、`images.sqlite` 與 `vectors/*.db` 的並行讀取存取。
- `internal/db/tooltips.go` 提供 2 毫秒內的記憶體查詢，支援希伯來文／希臘文形態學與 Strong's 詞典。
- `internal/db/vectors.go` 在執行語義搜索時，對本地向量嵌入執行餘弦相似度排序。

---

## Wails 綁定（`app.go`）

`app.go`（以及 `app_update.go`、`journey_map.go`、`playlist.go`、`workspace_files.go`）中 `*App` 的每個匯出方法都會由 Wails 綁定至前端（`frontend/wailsjs/go/main/App`）。
> [!NOTE]
> `main.go` 呼叫了 `keepWailsMethods()`，確保 Go 連結器保留透過反射呼叫的 `App` 方法。

主要方法群組：
- **設定與資源**：`GetSettings`、`SaveSettings`、`GetResources`、`RescanResources`、`GetTranslations`
- **聖經與搜索**：`GetBibleChapterHTML`、`GetBibleChapterVerses`、`CompareVerse`、`SearchBible`、`SearchBibleAll`、`GetTooltipData`
- **研經工具**：`GetCommentary`、`GetCommentarySpan`、`GetMorphology`、`GetXrefs`、`GetTSKE`、`GetChapterIndexes`、`GetBookIndexes` 等
- **筆記與匯出**：`GetNote`、`SaveNote`、`GetNotepad`、`SaveNotepad`、`ConnectGoogleDrive`、`SyncNotesNow`、`ExportTXT`、`ExportDOCX`、`ExportXLSX`、`SavePNG`
- **代理**：`GetAgentBackends`、`GetAgentCatalog`、`StreamWorkspacePrompt`、`RunAgentLookup`

---

## 查詢引擎（`internal/api/query_engine.go`）

三冒號查詢引擎同時驅動**快速搜索欄**與選用的**本地 HTTP API**（`/api/data`、`/api`）。它解析 `keyword:::options:::query` 字串，並分派至與 GUI 相同的 `internal/db` 與 `internal/parser` 函式。

---

## 新增研經工具步驟

1. **後端**：在 `internal/db/` 加入查詢函式，並在 `app.go` 暴露 `*App` 方法（視需要於 `internal/api/query_engine.go` 加入對應 `case`）。
2. **前端元件**：在 `frontend/src/components/tools/` 建立 Vue 元件（接收作用中標籤頁屬性，並在同步開啟時響應 `store.currentBook/Chapter/Verse`）。
3. **註冊工具**：將工具 ID 與標籤加入 `frontend/src/utils/toolMenu.ts`（`toolOptions`、`toolLabel`），並在 `App.vue` / `MultiTool.vue` 中接線。
4. **多語系翻譯**：在 `internal/i18n/translations_data.json` 加入英文、繁體中文（`tc`）與簡體中文（`sc`）字串。

---

## 動態語音目錄與自訂資料（`internal/install/`）

- **公開語音目錄（`audio_catalog.json`）**：託管於 `eliranwong/biblematedata` 根目錄（`audio` 陣列包含 `{ label, module, repo, folder }`）。`RefreshPublicAudioCatalog` 會在執行期擷取並快取至 `data/.audio_catalog.json`（離線時回退至內建 `audioCatalog`），無需重新發佈應用程式即可增改公開語音倉庫。
- **私有 `data_custom` 與自訂語音（`custom_catalog.json`）**：託管於 `accordbible/data_custom`，透過選用的唯讀 GitHub Fine-grained PAT（`developer_data_token`，權限 `Contents: Read-only`）並經由 `install.WithToken(ctx, token)` 作用域傳遞存取權限。
  - `VerifyDeveloperDataToken`（`VerifyCustomAccess`）負責驗證倉庫讀取權限並進行 5 分鐘記憶體快取；跨網域重新導向時自動移除 `Authorization` 標頭。
  - `syncCustomData` 依據 `data_custom/.manifest.json` 執行含可用空間檢查的 SHA 增量同步，並將 `custom_catalog.json` 快取至 `data_custom/.custom_catalog.json`。
  - 下載的私有語音存放於 `data_custom/audio/bibles/<module>/<folder>`，僅在權杖驗證通過時合併進 `ListBibleAudio`、`ResolveBibleAudioLabel`、`EstimateBibleAudio` 與 `InstallBibleAudio`。

### 逐步建立 `data_custom` 專用 Fine-grained PAT（開發者指南）

只需建立**一個 Fine-grained Personal Access Token（PAT）**（優於 Classic PAT），即可同時唯讀存取 `accordbible/data_custom` 以及組織下所有獨立的私有語音倉庫：

1. 使用已加入 `accordbible` 組織（且具備私有倉庫唯讀權限）的 GitHub 帳號登入。
2. 前往 **Settings → Developer settings → Personal access tokens → Fine-grained tokens**（`https://github.com/settings/personal-access-tokens/new`），點擊 **Generate new token**。
3. 填寫 **Token name**（例如 `BibleMate data_custom read-only`）並選擇 **Expiration**（有效期限）。
4. 在 **Resource owner** 中選擇組織 **`accordbible`**。
5. 在 **Repository access** 中選擇 **All repositories**（建議，讓同一權杖涵蓋 `data_custom` 與所有私有語音倉庫），或選擇 **Only select repositories** 並勾選 `data_custom` 及所需語音倉庫。
6. 展開 **Permissions → Repository permissions**，設定：
   - **Contents**：**Read-only**
   - **Metadata**：**Read-only** *（自動勾選）*
7. 點擊 **Generate token** 並複製產生的權杖（以 `github_pat_` 開頭）。
8. 在 BibleMate 中開啟 **設定 → 資料 → 開發者資料權杖**，貼上該權杖並移出輸入框（或儲存設定）。應用程式會自動驗證權限；通過後，**檢查資料更新**與**更多語音**將自動包含 `data_custom` 及私有語音倉庫。

> [!NOTE]
> 組織管理員需於 **Organization Settings → Personal access tokens → Settings** 中允許使用 Fine-grained PAT。將成員移出組織後，其權杖將立即失去後續下載權限。
