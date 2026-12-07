# 深度链接（`biblemate://`）与本地 HTTP API

将 BibleMate AI Desktop 与外部笔记软件（Obsidian、Notion、Logseq）、自动化脚本、Alfred/Raycast 工作流或您自己的工具集成。

---

## 深度链接（`biblemate://`）

BibleMate AI Desktop 注册了 `biblemate://` URL 协议，并使用**单实例锁定（Single-Instance Lock）**（`com.eliranwong.biblematedesktop`），点击深度链接时会直接导向当前运行中的窗口。

### 支持的参数
深度链接参数与 BibleMate AI Web 兼容：

| 参数 | 含义 | 示例 |
|---|---|---|
| `bbt` | 主圣经译本 | `bbt=NET` |
| `bb`、`bc`、`bv` | 书卷编号、章、节 | `bb=43&bc=3&bv=16`（约翰福音 3:16） |
| `tbt`、`tb`、`tc`、`tv` | 工具圣经与经文位置 | `tbt=KJV&tb=43&tc=3&tv=16` |
| `tool` | 要打开的工具 ID | `tool=Commentary` |
| `tq` | 工具查询内容 | `tq=barnes:::John+3:16` |
| `l` | 版面配置（`1`=圣经、`2`=双窗格、`3`=工具） | `l=2` |
| `lang` | 界面语言（`eng`、`tc`、`sc`） | `lang=sc` |
| `d` | 深色模式（`true`/`false`） | `d=true` |
| `s` | 同步（`true`/`false`） | `s=true` |
| `fs` | 字体大小百分比 | `fs=110` |
| `pc`、`sc`、`nc` | 主色、辅助色、强调色 | — |

示例：
```text
biblemate://?bbt=NET&bb=43&bc=3&bv=16&tool=Commentary&tq=barnes:::John+3:16&l=2
```

---

## 本地 HTTP API（`127.0.0.1:33355`）

您可选择性启用仅限本机（`127.0.0.1`）的 REST API，供脚本、AI 工具或本地自动化程序调用。

### 启用步骤
1. 打开**设置 → 集成／API**（或编辑 `~/biblemate/biblematedesktop.json`）。
2. 将 `enable_local_http_api` 设为 `true`（默认端口 `33355`，可通过 `http_port` 修改）。
3. 重启 BibleMate AI Desktop。

### 端点说明

- **`GET /api/data?query=...&language=...`**（亦支持 `q=...`）
  返回 JSON：
  ```json
  {
    "query": "verses:::NET:::John 3:16",
    "custom": false,
    "content": "..."
  }
  ```
- **`GET /api?q=...&language=...`**（亦支持 `query=...`）
  返回纯文本（`text/plain; charset=utf-8`）。

### 支持的查询引擎关键词
查询引擎（`internal/api/query_engine.go`）支持三冒号查询（`keyword:::options:::query`），包含：
- `.help` — 列出支持的命令
- `.resources` — 列出已检测的资源代码
- `chapter`、`comparechapter`、`verses` / `bible`
- `literal`、`regex`、`search`、`semantic`
- `morphology`、`commentary`、`xrefs` / `crossreference`、`treasury` / `tske`
- `promises`、`parallels`、`lexicons` / `lexicon`、`chronology`
- `topics`、`locations`、`characters`、`names`、`dictionaries`、`encyclopedias`
