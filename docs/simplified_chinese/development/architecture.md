# 系统架构

**BibleMate AI Desktop** 将纯 Go 原生后端与内嵌于 Wails v2 原生 WebView 的 Vue 3 + Quasar 单页前端应用程序结合在一起。

```mermaid
flowchart LR
    UI["Vue 3 + Quasar + Pinia (frontend/src)"] <-->|"Wails v2 Bindings"| App["App (app.go)"]
    App --> Config["internal/config (设置与资源)"]
    App --> DB["internal/db (SQLite 连接池与提示)"]
    App --> Parser["internal/parser (出处、HTML、差异)"]
    App --> Export["internal/export (.txt, .docx, .xlsx)"]
    App --> Notes["internal/notes (Markdown 与 GDrive)"]
    App --> AI["internal/ai (CLI 运行器与本地查询)"]
    App --> Update["internal/update (自动更新)"]
    Main["main.go"] --> Media["媒体服务器与资源中间件"]
    Main --> HTTP["可选本地 HTTP API (127.0.0.1:33355)"]
    HTTP --> API["internal/api (查询引擎)"]
    DB --> SQLite[("~/biblemate/data 与 data_custom")]
```

---

## 核心架构支柱

### 1. 纯 Go 后端（无需 CGO）
- **SQLite**：采用 `modernc.org/sqlite`，跨平台编译至 Windows、macOS（`darwin/universal`）与 Linux（`amd64` / `arm64`）均无需 CGO。
- **原生导出器（`internal/export/`）**：直接在 Go 中生成 `.txt`、`.docx` 与 `.xlsx`（`xuri/excelize/v2`），不依赖 `pandoc` 或外部可执行文件。
- **二维码与地图绘制**：使用 `skip2/go-qrcode` 生成二维码，并通过 `journey_map.go` 与 `internal/mapimg/` 在后端拼接 OSM 瓦片并导出 `.png`。

### 2. 本地媒体服务器与 Wails 资源中间件
`main.go` 同时运行资源服务器中间件与本地回环媒体服务器（`127.0.0.1:<ephemeral>`），提供：
- `/bhs5_audio/`、`/ognt_audio/`、`/lxx_audio/` 与 `/lxx_a_audio/` — 希伯来文、希腊文新约与七十士译本（LXX / LXX-a）单词／词根音频
- `/audio/` — 来自 `data/audio` 与 `data_custom/audio` 的章节音频
- `/podcast/` — `.m3u` 播放列表指向的广播 `.mp3` 文件
- `/timelines/` — 交互式时间轴 SVG 资源
- `/bookmedia/` — 参考书籍媒体资源（含路径穿越防护）
- `/dbimage/` — 实时从 `images.sqlite` 提取的图片 Blob

### 3. 单实例锁定与深度链接
`main.go` 配置了 `SingleInstanceLock`（`com.eliranwong.biblematedesktop`）与 macOS `OnUrlOpen`。启动第二个实例或点击 `biblemate://` 链接时，会通过 `AcceptDeepLink` / `AcceptDeepLinkArgs` 将 URL 转发至当前打开的窗口。

### 4. 应用内自动更新（`app_update.go`、`internal/update/`）
比对当前操作系统与架构对应的 GitHub 发布压缩包，下载并安全替换可执行文件（`swap_unix.go` / `swap_windows.go`）后重启。
