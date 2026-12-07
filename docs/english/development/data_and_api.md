# Data Access, Bindings & Extending

---

## SQLite Pool & In-Memory Lookups (`internal/db/`)

- `internal/db/pool.go` manages concurrent read access to `.bible`, `.commentary`, `.lexicon`, `.book`, `.clause`, `morphology.sqlite`, `images.sqlite`, and `vectors/*.db` under `~/biblemate/data/` and `~/biblemate/data_custom/`.
- `internal/db/tooltips.go` provides sub-2ms in-memory lookups for Hebrew/Greek word morphology and Strong's lexicons.
- `internal/db/vectors.go` performs cosine similarity ranking against local vector embeddings when Semantic Search is used.

---

## Wails Bindings (`app.go`)

Every exported method on `*App` in `app.go` (plus `app_update.go`, `journey_map.go`, `playlist.go`, `workspace_files.go`) is bound to the frontend by Wails (`frontend/wailsjs/go/main/App`).
> [!NOTE]
> `main.go` calls `keepWailsMethods()` so Go's linker retains reflection-called `App` methods.

Key method groups:
- **Settings & Resources**: `GetSettings`, `SaveSettings`, `GetResources`, `RescanResources`, `GetTranslations`
- **Bibles & Search**: `GetBibleChapterHTML`, `GetBibleChapterVerses`, `CompareVerse`, `SearchBible`, `SearchBibleAll`, `GetTooltipData`
- **Study Tools**: `GetCommentary`, `GetCommentarySpan`, `GetMorphology`, `GetXrefs`, `GetTSKE`, `GetChapterIndexes`, `GetBookIndexes`, etc.
- **Notes & Exports**: `GetNote`, `SaveNote`, `GetNotepad`, `SaveNotepad`, `ConnectGoogleDrive`, `SyncNotesNow`, `ExportTXT`, `ExportDOCX`, `ExportXLSX`, `SavePNG`
- **Agents**: `GetAgentBackends`, `GetAgentCatalog`, `StreamWorkspacePrompt`, `RunAgentLookup`

---

## Query Engine (`internal/api/query_engine.go`)

The triple-colon query engine powers both the **Quick Search** bar and the optional **Local HTTP API** (`/api/data`, `/api`). It parses `keyword:::options:::query` strings and dispatches to the same `internal/db` and `internal/parser` functions used by the GUI.

---

## Adding a New Study Tool

1. **Backend**: Add the query function in `internal/db/` and expose an `*App` method in `app.go` (and optionally a `case` in `internal/api/query_engine.go`).
2. **Frontend Component**: Create a Vue component under `frontend/src/components/tools/` (accepting the active tab prop and reacting to `store.currentBook/Chapter/Verse` when synced).
3. **Register Tool**: Add the tool ID and label to `frontend/src/utils/toolMenu.ts` (`toolOptions`, `toolLabel`) and wire it in `App.vue` / `MultiTool.vue`.
4. **Localization**: Add English, Traditional Chinese (`tc`), and Simplified Chinese (`sc`) strings to `internal/i18n/translations_data.json`.
