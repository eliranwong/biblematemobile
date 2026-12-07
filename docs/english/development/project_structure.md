# Project Structure

```text
biblematedesktop/
├── main.go                 # Wails entry, media middleware, optional local HTTP API
├── app.go                  # Bound Go methods exposed to the Vue frontend
├── app_update.go           # In-app update check & binary swap trigger
├── journey_map.go          # OSM tile stitching & PNG map export
├── playlist.go             # Podcast .m3u playlist parser (CR/LF/CRLF/tab)
├── workspace_files.go      # ~/biblemate workspace file browser & editor helpers
├── wails.json              # Wails config (BibleMateAI binary, biblemate:// protocol)
├── internal/
│   ├── ai/                 # Local CLI runners (agy, claude, grok, codex), live transcripts, local lookups
│   ├── api/                # Triple-colon query engine (.help, .resources, verses, search, tools)
│   ├── config/             # UserSettings, highlight palette, resource discovery
│   ├── db/                 # SQLite pool, Bible/tool queries, tooltips, vectors, vocabulary
│   ├── deeplink/           # biblemate:// parser & URL-to-state mapper
│   ├── export/             # Pure-Go .txt, .docx, .xlsx exporters
│   ├── i18n/               # English, Traditional Chinese, Simplified Chinese bundles
│   ├── install/            # GitHub manifest check, download, and unpacker
│   ├── mapimg/             # Map image rendering helpers
│   ├── notes/              # Local Markdown notes, zip archive, Google Drive two-way sync
│   ├── parser/             # Reference parser, chapter Markdown, HTML/study sanitizers, word diff
│   ├── staticdata/         # Embedded chronology, names, locations, CR books
│   └── update/             # Release check, download, and OS-specific binary swap
└── frontend/
    └── src/
        ├── App.vue         # Main two-pane shell, toolbar, splitter, shortcuts
        ├── bridge/         # Wails Go-to-TS bridge wrapper
        ├── stores/         # Pinia store (appStore.ts)
        ├── composables/    # useBibleEvents, useOriginalHighlight, useSyncScroll, useTooltip
        ├── utils/          # toolMenu, bibleOptions, chartImage, textFold, wordDiff
        └── components/     # BibleReaderView, AiChatView, SettingsDialog, tools/, search/
```
