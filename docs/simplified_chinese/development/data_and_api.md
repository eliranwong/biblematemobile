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

---

## 动态语音目录与自定义数据（`internal/install/`）

- **公开语音目录（`audio_catalog.json`）**：托管于 `eliranwong/biblematedata` 根目录（`audio` 数组包含 `{ label, module, repo, folder }`）。`RefreshPublicAudioCatalog` 会在运行时拉取并缓存至 `data/.audio_catalog.json`（离线时回退到内置 `audioCatalog`），无需重新发布应用即可增改公开语音仓库。
- **私有 `data_custom` 与自定义语音（`custom_catalog.json`）**：托管于 `accordbible/data_custom`，通过可选的只读 GitHub Fine-grained PAT（`developer_data_token`，权限 `Contents: Read-only`）并经由 `install.WithToken(ctx, token)` 作用域传递访问权限。
  - `VerifyDeveloperDataToken`（`VerifyCustomAccess`）负责校验仓库读取权限并做 5 分钟内存缓存；跨域重定向时自动剥离 `Authorization` 请求头。
  - `syncCustomData` 基于 `data_custom/.manifest.json` 执行带可用空间检查的 SHA 增量同步，并将 `custom_catalog.json` 缓存至 `data_custom/.custom_catalog.json`。
  - 下载的私有语音存放于 `data_custom/audio/bibles/<module>/<folder>`，仅在令牌验证通过时合并进 `ListBibleAudio`、`ResolveBibleAudioLabel`、`EstimateBibleAudio` 与 `InstallBibleAudio`。

### 逐步创建 `data_custom` 专用 Fine-grained PAT（开发者指南）

只需创建**一个 Fine-grained Personal Access Token（PAT）**（优于 Classic PAT），即可同时只读访问 `accordbible/data_custom` 以及组织下所有独立的私有语音仓库：

1. 使用已加入 `accordbible` 组织（且具备私有仓库只读权限）的 GitHub 账号登录。
2. 前往 **Settings → Developer settings → Personal access tokens → Fine-grained tokens**（`https://github.com/settings/personal-access-tokens/new`），点击 **Generate new token**。
3. 填写 **Token name**（例如 `BibleMate data_custom read-only`）并选择 **Expiration**（有效期）。
4. 在 **Resource owner** 中选择组织 **`accordbible`**。
5. 在 **Repository access** 中选择 **All repositories**（推荐，以便同一令牌涵盖 `data_custom` 与所有私有语音仓库），或选择 **Only select repositories** 并勾选 `data_custom` 及所需语音仓库。
6. 展开 **Permissions → Repository permissions**，设置：
   - **Contents**：**Read-only**
   - **Metadata**：**Read-only** *（自动勾选）*
7. 点击 **Generate token** 并复制生成的令牌（以 `github_pat_` 开头）。
8. 在 BibleMate 中打开 **设置 → 数据 → 开发者数据令牌**，粘贴该令牌并移出输入框（或保存设置）。应用会自动校验权限；通过后，**检查数据更新**与**更多语音**将自动包含 `data_custom` 及私有语音仓库。

> [!NOTE]
> 组织管理员需在 **Organization Settings → Personal access tokens → Settings** 中允许使用 Fine-grained PAT。将成员移出组织后，其令牌将立即失去后续下载权限。
