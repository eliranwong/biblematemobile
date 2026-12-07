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
