# 自訂資源（`~/biblemate/data_custom/`）

BibleMate AI Desktop 會在啟動時自動建立並掃描 `~/biblemate/data_custom/`，讓您在內建資料庫之外輕鬆加入自訂的聖經譯本、註釋書、參考書籍、子句資料庫與語音檔案。

---

## 支援的自訂資料夾

請將自訂檔案放入 `~/biblemate/data_custom/` 對應的子資料夾中：

| 子資料夾 | 檔案／格式 | 用途 |
|---|---|---|
| `~/biblemate/data_custom/bibles/` | `*.bible`（SQLite） | 自訂聖經譯本 |
| `~/biblemate/data_custom/commentaries/` | `*.commentary`（SQLite） | 自訂註釋書 |
| `~/biblemate/data_custom/books/` | `*.book`（SQLite）＋媒體 | 自訂參考書籍與 `/bookmedia/` 資源 |
| `~/biblemate/data_custom/clauses/` | `*.clause`（SQLite） | 自訂子句／語篇分析模組 |
| `~/biblemate/data_custom/audio/` | 語音資料夾（`mp3` 等） | 自訂聖經語音錄音 |

---

## 偵測新資源

將檔案複製進 `~/biblemate/data_custom/` 後：
- 點擊**設定 → 重新掃描資源**（或重新啟動 BibleMate AI Desktop）。
- 自訂資源會自動出現在聖經、註釋、參考書與語音選擇器中，也可在快速搜索或本地 HTTP API 中透過 `.resources` 查詢。
