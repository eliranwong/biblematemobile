# 自定义资源（`~/biblemate/data_custom/`）

BibleMate AI Desktop 会在启动时自动创建并扫描 `~/biblemate/data_custom/`，让您在内置数据库之外轻松添加自定义的圣经译本、注释书、参考书籍、子句数据库与音频文件。

---

## 支持的自定义文件夹

请将自定义文件放入 `~/biblemate/data_custom/` 对应的子文件夹中：

| 子文件夹 | 文件／格式 | 用途 |
|---|---|---|
| `~/biblemate/data_custom/bibles/` | `*.bible`（SQLite） | 自定义圣经译本 |
| `~/biblemate/data_custom/commentaries/` | `*.commentary`（SQLite） | 自定义注释书 |
| `~/biblemate/data_custom/books/` | `*.book`（SQLite）＋媒体 | 自定义参考书籍与 `/bookmedia/` 资源 |
| `~/biblemate/data_custom/clauses/` | `*.clause`（SQLite） | 自定义子句／语篇分析模块 |
| `~/biblemate/data_custom/audio/` | 音频文件夹（`mp3` 等） | 自定义圣经语音录音 |

---

## 检测新资源

将文件复制进 `~/biblemate/data_custom/` 后：
- 点击**设置 → 重新扫描资源**（或重启 BibleMate AI Desktop）。
- 自定义资源会自动出现在圣经、注释、参考书与音频选择器中，也可在快速搜索或本地 HTTP API 中通过 `.resources` 查询。
