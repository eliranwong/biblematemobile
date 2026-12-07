# 深層連結（`biblemate://`）與本地 HTTP API

將 BibleMate AI Desktop 與外部筆記軟體（Obsidian、Notion、Logseq）、自動化腳本、Alfred/Raycast 工作流或您自己的工具整合。

---

## 深層連結（`biblemate://`）

BibleMate AI Desktop 註冊了 `biblemate://` URL 協定，並使用**單實例鎖定（Single-Instance Lock）**（`com.eliranwong.biblematedesktop`），點擊深層連結時會直接導向目前執行中的視窗。

### 支援的參數
深層連結參數與 BibleMate AI Web 相容：

| 參數 | 意義 | 範例 |
|---|---|---|
| `bbt` | 主聖經譯本 | `bbt=NET` |
| `bb`、`bc`、`bv` | 書卷編號、章、節 | `bb=43&bc=3&bv=16`（約翰福音 3:16） |
| `tbt`、`tb`、`tc`、`tv` | 工具聖經與經文位置 | `tbt=KJV&tb=43&tc=3&tv=16` |
| `tool` | 要開啟的工具 ID | `tool=Commentary` |
| `tq` | 工具查詢內容 | `tq=barnes:::John+3:16` |
| `l` | 版面配置（`1`=聖經、`2`=雙窗格、`3`=工具） | `l=2` |
| `lang` | 介面語言（`eng`、`tc`、`sc`） | `lang=tc` |
| `d` | 深色模式（`true`/`false`） | `d=true` |
| `s` | 同步（`true`/`false`） | `s=true` |
| `fs` | 字型大小百分比 | `fs=110` |
| `pc`、`sc`、`nc` | 主色、輔助色、強調色 | — |

範例：
```text
biblemate://?bbt=NET&bb=43&bc=3&bv=16&tool=Commentary&tq=barnes:::John+3:16&l=2
```

---

## 本地 HTTP API（`127.0.0.1:33355`）

您可選擇性啟用僅限本機（`127.0.0.1`）的 REST API，供腳本、AI 工具或本地自動化程式呼叫。

### 啟用步驟
1. 開啟**設定 → 整合／API**（或編輯 `~/biblemate/biblematedesktop.json`）。
2. 將 `enable_local_http_api` 設為 `true`（預設連接埠 `33355`，可透過 `http_port` 修改）。
3. 重新啟動 BibleMate AI Desktop。

### 端點說明

- **`GET /api/data?query=...&language=...`**（亦支援 `q=...`）
  回傳 JSON：
  ```json
  {
    "query": "verses:::NET:::John 3:16",
    "custom": false,
    "content": "..."
  }
  ```
- **`GET /api?q=...&language=...`**（亦支援 `query=...`）
  回傳純文字（`text/plain; charset=utf-8`）。

### 支援的查詢引擎關鍵字
查詢引擎（`internal/api/query_engine.go`）支援三冒號查詢（`keyword:::options:::query`），包含：
- `.help` — 列出支援的指令
- `.resources` — 列出已偵測的資源代碼
- `chapter`、`comparechapter`、`verses` / `bible`
- `literal`、`regex`、`search`、`semantic`
- `morphology`、`commentary`、`xrefs` / `crossreference`、`treasury` / `tske`
- `promises`、`parallels`、`lexicons` / `lexicon`、`chronology`
- `topics`、`locations`、`characters`、`names`、`dictionaries`、`encyclopedias`
