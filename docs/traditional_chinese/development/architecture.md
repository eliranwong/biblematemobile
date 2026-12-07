# 系統架構

**BibleMate AI Desktop** 將純 Go 原生後端與內嵌於 Wails v2 原生 WebView 的 Vue 3 + Quasar 單頁前端應用程式結合在一起。

```mermaid
flowchart LR
    UI["Vue 3 + Quasar + Pinia (frontend/src)"] <-->|"Wails v2 Bindings"| App["App (app.go)"]
    App --> Config["internal/config (設定與資源)"]
    App --> DB["internal/db (SQLite 連線池與提示)"]
    App --> Parser["internal/parser (出處、HTML、差異)"]
    App --> Export["internal/export (.txt, .docx, .xlsx)"]
    App --> Notes["internal/notes (Markdown 與 GDrive)"]
    App --> AI["internal/ai (CLI 執行器與本地查詢)"]
    App --> Update["internal/update (自動更新)"]
    Main["main.go"] --> Media["媒體伺服器與資產中介軟體"]
    Main --> HTTP["選用本地 HTTP API (127.0.0.1:33355)"]
    HTTP --> API["internal/api (查詢引擎)"]
    DB --> SQLite[("~/biblemate/data 與 data_custom")]
```

---

## 核心架構支柱

### 1. 純 Go 後端（無需 CGO）
- **SQLite**：採用 `modernc.org/sqlite`，跨平台編譯至 Windows、macOS（`darwin/universal`）與 Linux（`amd64` / `arm64`）皆無需 CGO。
- **原生匯出器（`internal/export/`）**：直接在 Go 中產生 `.txt`、`.docx` 與 `.xlsx`（`xuri/excelize/v2`），不依賴 `pandoc` 或外部執行檔。
- **QR Code 與地圖繪製**：使用 `skip2/go-qrcode` 產生 QR Code，並透過 `journey_map.go` 與 `internal/mapimg/` 在後端拼接 OSM 圖磚並匯出 `.png`。

### 2. 本地媒體伺服器與 Wails 資產中介軟體
`main.go` 同時執行資產伺服器中介軟體與本地迴環媒體伺服器（`127.0.0.1:<ephemeral>`），提供：
- `/bhs5_audio/`、`/ognt_audio/`、`/lxx_audio/` 與 `/lxx_a_audio/` — 希伯來文、希臘文新約與七十士譯本（LXX / LXX-a）單詞／詞根語音
- `/audio/` — 來自 `data/audio` 與 `data_custom/audio` 的章節語音
- `/podcast/` — `.m3u` 播放清單指向的廣播 `.mp3` 檔案
- `/timelines/` — 互動式時間軸 SVG 資源
- `/bookmedia/` — 參考書籍媒體資源（含路徑穿越防護）
- `/dbimage/` — 即時從 `images.sqlite` 擷取的圖片 Blob

### 3. 單實例鎖定與深層連結
`main.go` 設定了 `SingleInstanceLock`（`com.eliranwong.biblematedesktop`）與 macOS `OnUrlOpen`。啟動第二個實例或點擊 `biblemate://` 連結時，會透過 `AcceptDeepLink` / `AcceptDeepLinkArgs` 將 URL 轉送至目前開啟的視窗。

### 4. 應用程式內自動更新（`app_update.go`、`internal/update/`）
比對目前作業系統與架構對應的 GitHub 發佈壓縮檔，下載並安全替換執行檔（`swap_unix.go` / `swap_windows.go`）後重新啟動。
