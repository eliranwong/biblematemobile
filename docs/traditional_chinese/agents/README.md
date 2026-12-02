# BibleMate 代理（行動版）

**BibleMate 代理**讓您在 Android 與 iOS 上使用完整的 AI 研經工作區，而且**不需要額外申請 API 金鑰**。

---

## 手機上的兩種運作方式

### 1. 即時離線 `/` 查詢（隨時可用，不需伺服器）
輸入以下 `/` 開頭的指令，會直接查詢手機本地的 SQLite 資料庫，即使在飛航模式下也能秒回：

| 指令 | 範例 | 功能 |
|---|---|---|
| `/bible` | `/bible NET John 3:16` | 查詢指定譯本經文 |
| `/commentary` | `/commentary AIC John 3:16` | 查詢註釋書內容 |
| `/lexicon` | `/lexicon BDB H430` | 查詢原文詞典 |
| `/search` | `/search NET love` | 搜尋聖經經文 |
| `/summary` | `/summary John 3` | 讀取章節摘要 |
| `/analysis` | `/analysis John` | 讀取書卷分析 |
| `/testimony` | `/testimony faith` | 列出或搜尋本地見證筆記 |

---

### 2. 透過遠端代理伺服器使用完整 AI CLI
由於 Android 與 iOS 系統的沙盒安全限制，手機 App 無法直接在手機本機執行桌面版 CLI 工具（`agy`、`claude`、`grok`、`codex`）。

因此，**BibleMate Mobile** 可透過網路安全連線到您架設在 **Mac、Linux 電腦或 Google Cloud 虛擬機** 上的 **遠端代理伺服器**：
- 完整支援 **Antigravity (`agy`)**、**Claude Code (`claude`)**、**Grok Build (`grok`)** 與 **Codex (`codex`)**。
- 即時串流顯示 **思考過程（Thinking）**、**工具執行（Tool Execution）**、**系統日誌** 與 **可點擊經文連結的回覆**。
- 直接使用伺服器上 `~/biblemate/` 內的 **Persona（角色）**、**Skill（技能）** 與 **Saved studies**。

👉 **請依詳細步驟教學設定：** [遠端代理伺服器設定指南](remote_agent_server.md)
