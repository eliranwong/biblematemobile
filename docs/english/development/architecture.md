# Architecture

**BibleMate AI Desktop** combines a pure-Go native backend with a Vue 3 + Quasar single-page frontend hosted inside a Wails v2 native WebView.

```mermaid
flowchart LR
    UI["Vue 3 + Quasar + Pinia (frontend/src)"] <-->|"Wails v2 Bindings"| App["App (app.go)"]
    App --> Config["internal/config (Settings & Resources)"]
    App --> DB["internal/db (SQLite Pool & Tooltips)"]
    App --> Parser["internal/parser (Ref, HTML, Diff)"]
    App --> Export["internal/export (.txt, .docx, .xlsx)"]
    App --> Notes["internal/notes (Markdown & GDrive)"]
    App --> AI["internal/ai (CLI Runners & Lookups)"]
    App --> Update["internal/update (Self-Updater)"]
    Main["main.go"] --> Media["Media Server & Asset Middleware"]
    Main --> HTTP["Optional Local HTTP API (127.0.0.1:33355)"]
    HTTP --> API["internal/api (Query Engine)"]
    DB --> SQLite[("~/biblemate/data & data_custom")]
```

---

## Core Architectural Pillars

### 1. Pure-Go Backend (No CGO Required)
- **SQLite**: Uses `modernc.org/sqlite` so cross-compilation to Windows, macOS (`darwin/universal`), and Linux (`amd64` / `arm64`) works without CGO.
- **Native Exporters (`internal/export/`)**: Generates `.txt`, `.docx`, and `.xlsx` (`xuri/excelize/v2`) directly in Go—no `pandoc` or external binaries required.
- **QR & Map Rendering**: Uses `skip2/go-qrcode` for QR generation and `journey_map.go` + `internal/mapimg/` for server-side OSM tile stitching and `.png` export.

### 2. Local Media Server & Wails Asset Middleware
`main.go` runs both an asset-server middleware and a local loopback media server (`127.0.0.1:<ephemeral>`), serving:
- `/bhs5_audio/`, `/ognt_audio/`, `/lxx_audio/`, and `/lxx_a_audio/` — Hebrew, Greek NT, and Septuagint (LXX / LXX-a) word/lexeme audio
- `/audio/` — Chapter audio from `data/audio` and `data_custom/audio`
- `/podcast/` — Podcast `.mp3` files referenced by `.m3u` playlists
- `/timelines/` — Interactive timeline SVG assets
- `/bookmedia/` — Reference book media assets (with path-traversal guards)
- `/dbimage/` — Image blobs extracted on demand from `images.sqlite`

### 3. Single-Instance Lock & Deep Links
`main.go` configures `SingleInstanceLock` (`com.eliranwong.biblematedesktop`) and macOS `OnUrlOpen`. Launching a second instance or clicking a `biblemate://` link forwards the URL to the active window via `AcceptDeepLink` / `AcceptDeepLinkArgs`.

### 4. In-App Auto-Updater (`app_update.go`, `internal/update/`)
Checks the published GitHub release zip for the current OS/architecture, downloads it, and swaps the binary safely (`swap_unix.go` / `swap_windows.go`) before restarting.
