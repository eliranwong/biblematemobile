# 数据访问、绑定与扩展

---

## SQLite 连接池与内存查询（`internal/db/`）

- `internal/db/pool.go` 管理 `~/biblemate/data/` 与 `~/biblemate/data_custom/` 下 `.bible`、`.commentary`、`.lexicon`、`.book`、`.clause`、`morphology.sqlite`、`images.sqlite` 与 `vectors/*.db` 的并发读取访问。
- `internal/db/tooltips.go` 提供 2 毫秒内的内存查询，支持希伯来文／希腊文形态学与 Strong's 词典。
- `internal/db/vectors.go` 在执行语义搜索时，对本地向量嵌入执行余弦相似度排序。

---

## Wails 绑定（`app.go`）

`app.go`（以及 `app_update.go`、`journey_map.go`、`playlist.go`、`workspace_files.go`）中 `*App` 的每个导出方法都会由 Wails 绑定至前端（`frontend/wailsjs/go/main/App`）。
> [!NOTE]
> `main.go` 调用了 `keepWailsMethods()`，确保 Go 链接器保留通过反射调用的 `App` 方法。

主要方法分组：
- **设置与资源**：`GetSettings`、`SaveSettings`、`GetResources`、`RescanResources`、`GetTranslations`
- **圣经与搜索**：`GetBibleChapterHTML`、`GetBibleChapterVerses`、`CompareVerse`、`SearchBible`、`SearchBibleAll`、`GetTooltipData`
- **研经工具**：`GetCommentary`、`GetCommentarySpan`、`GetMorphology`、`GetXrefs`、`GetTSKE`、`GetChapterIndexes`、`GetBookIndexes` 等
- **笔记与导出**：`GetNote`、`SaveNote`、`GetNotepad`、`SaveNotepad`、`ConnectGoogleDrive`、`SyncNotesNow`、`ExportTXT`、`ExportDOCX`、`ExportXLSX`、`SavePNG`
- **代理**：`GetAgentBackends`、`GetAgentCatalog`、`StreamWorkspacePrompt`、`RunAgentLookup`

---

## 查询引擎（`internal/api/query_engine.go`）

三冒号查询引擎同时驱动**快速搜索框**与可选的**本地 HTTP API**（`/api/data`、`/api`）。它解析 `keyword:::options:::query` 字符串，并分发至与 GUI 相同的 `internal/db` 与 `internal/parser` 函数。

---

## 添加研经工具步骤

1. **后端**：在 `internal/db/` 添加查询函数，并在 `app.go` 暴露 `*App` 方法（视需要在 `internal/api/query_engine.go` 添加对应 `case`）。
2. **前端组件**：在 `frontend/src/components/tools/` 创建 Vue 组件（接收当前标签页属性，并在同步开启时响应 `store.currentBook/Chapter/Verse`）。
3. **注册工具**：将工具 ID 与标签加入 `frontend/src/utils/toolMenu.ts`（`toolOptions`、`toolLabel`），并在 `App.vue` / `MultiTool.vue` 中接线。
4. **多语言翻译**：在 `internal/i18n/translations_data.json` 添加英文、繁体中文（`tc`）与简体中文（`sc`）字符串。
