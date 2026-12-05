# 遠端代理伺服器設定指南（超詳細逐步教學）

本指南以**非技術人員也能看懂並完成**的方式，逐步說明如何在 **Mac、Linux 電腦或 Google Cloud 虛擬機** 架設 **BibleMate 遠端代理伺服器**，讓您的 Android 或 iOS 手機從任何地方使用 **Antigravity (`agy`)**、**Claude Code (`claude`)**、**Grok Build (`grok`)** 與 **Codex (`codex`)**。

---

## 第一部分：伺服器電腦需要安裝的依賴環境

伺服器電腦（Mac、Linux 或雲端主機）只需要準備 **3 樣東西**：

### 1. Go（程式執行環境）
用來編譯並執行輕量級的 `biblemate-server`。

- **macOS**（透過 Homebrew）：
  ```bash
  brew install go
  ```
  *（或至 [go.dev/dl](https://go.dev/dl/) 下載 macOS 安裝檔。）*
- **Ubuntu / Debian Linux / Google Cloud 虛擬機**：
  ```bash
  sudo apt update && sudo apt install -y golang-go git
  ```
  *（若 `apt` 安裝的 Go 版本低於 1.23，請至 [go.dev/dl](https://go.dev/dl/) 下載新版 Linux 壓縮檔解壓至 `/usr/local/go`。）*
- **檢查是否安裝成功**：
  ```bash
  go version
  ```
  畫面應顯示 `go version go1.23...` 或更新版本。

### 2. BibleMate 資料與代理工作區（`~/biblemate/`）
若該電腦已安裝過 **BibleMate AI Desktop** 或 **BibleMate AI Web**，則 `~/biblemate/` 已經存在。若為全新的 Linux／雲端主機，請建立該資料夾並複製您的 `~/biblemate/` 資料——需同時包含 **`data/`**（聖經譯本、註釋書、原文字典等資料庫）以及各 CLI 代理資料夾（`.agents/`、`.claude/`、`.grok/`、`.codex/`，內含 `agents.md`、`skills/`、`commands/` 等）。
> **為什麼必須放在伺服器上？** 代理技能檔（Skills）、角色設定（Personas）以及代理工具查詢經文所需的聖經資料，全部都是**在伺服器端讀取與執行**，而非由手機端傳送。完整運作原理請見下方 [第四部分：運作原理](#第四部分運作原理架構技能聖經資料與即時串流)。

### 3. 至少一個已登入的 AI CLI 工具
在伺服器電腦上安裝並登入以下**任一** CLI 工具：

| CLI | 下載與官方教學 | 登入方式 |
|---|---|---|
| **Antigravity (`agy`)** | [antigravity.google/download](https://antigravity.google/download) *（請找 **CLI** 下載項目）* | 在終端機執行 `agy` 並完成登入 |
| **Claude Code (`claude`)** | [code.claude.com/docs/en/quickstart](https://code.claude.com/docs/en/quickstart) | 在終端機執行 `claude` 並完成登入 |
| **Grok Build (`grok`)** | [grok.com/news/grok-build-cli](https://grok.com/news/grok-build-cli) | 在終端機執行 `grok` 並完成登入 |
| **Codex (`codex`)** | [learn.chatgpt.com/docs/codex/cli#getting-started](https://learn.chatgpt.com/docs/codex/cli#getting-started) | 在終端機執行 `codex` 並完成登入 |

**快速檢查**：執行 `which agy claude grok codex`，已安裝的工具會顯示路徑。

---

## 第二部分：下載、編譯並啟動伺服器

在伺服器電腦打開 **終端機（Terminal）**，依序執行：

### 步驟 1：下載專案
```bash
git clone https://github.com/eliranwong/biblematemobile.git
cd biblematemobile/go
```

### 步驟 2：編譯伺服器程式
```bash
go build -o biblemate-server ./cmd/server
```

### 步驟 3：設定連線密碼（Token）並啟動伺服器
將 `my-secret-password` 換成您自己設定的密碼：
```bash
BIBLEMATE_SERVER_TOKEN="my-secret-password" ./biblemate-server --addr 0.0.0.0:33356
```
看到以下訊息即代表啟動成功：
```text
BibleMate Mobile Go server listening on http://[::]:33356
```
**請保持此終端機視窗開啟**（Linux 伺服器可設定為背景服務，見下方選項 C）。

> **macOS 防火牆提示**：若跳出「是否允許 `biblemate-server` 接受傳入的網路連線？」，請點選 **允許（Allow）**。

### 步驟 4：確認伺服器正常運作
在同一台電腦的瀏覽器打開 `http://127.0.0.1:33356/health`，看到 `"ok": true` 即表示成功。

---

## 第三部分：將手機連線到伺服器

### 選項 A：同一組家用／辦公室 Wi-Fi
1. 確認 **手機** 與 **伺服器電腦** 連上**同一個 Wi-Fi**（請勿使用「訪客 Wi-Fi」，訪客網路通常會阻擋裝置互通）。
2. 查看電腦的 **區域網路 IP**：
   - **macOS**：**系統設定 → Wi-Fi → 詳細資料…** 查看 IP 位址（或在終端機執行 `ipconfig getifaddr en0`），例如 `192.168.1.50`。
   - **Linux**：在終端機執行 `hostname -I | awk '{print $1}'`。
3. 在手機打開 **BibleMate AI → 設定（齒輪圖示）→ Remote Agent Server**：
   - **Remote Agent Server URL**：填入 `http://192.168.1.50:33356` *（換成您電腦的 IP）*
   - **Remote Agent Token**：填入 `my-secret-password`
4. 點擊 **Save（儲存）**，切換到 **AI** 分頁即可開始使用！

### 選項 B：透過 Tailscale 從任何地方連線（最推薦給非技術人員）
想在外出使用 **4G/5G 行動網路** 或其他 Wi-Fi 時也能連回家裡／雲端伺服器，且不想設定路由器：
1. 在 **伺服器電腦** 與 **手機** 都安裝免費的 **Tailscale**（[tailscale.com/download](https://tailscale.com/download)）並登入同一個帳號。
2. 查看伺服器電腦的 Tailscale IP（開頭固定為 `100.`，例如 `100.88.12.34`）。
3. 在手機 **Settings → Remote Agent Server** 填入 `http://100.88.12.34:33356` 與您的 Token，點擊 **Save** 即可（流量自動加密）。

### 選項 C：Linux / Google Cloud 虛擬機 24 小時常駐 + HTTPS
1. 設定 `systemd` 服務 `/etc/systemd/system/biblemate-agent.service`：
   ```ini
   [Unit]
   Description=BibleMate Remote Agent Server
   After=network.target

   [Service]
   User=youruser
   WorkingDirectory=/home/youruser/biblematemobile/go
   Environment="BIBLEMATE_SERVER_TOKEN=your-strong-random-token"
   Environment="HOME=/home/youruser"
   ExecStart=/home/youruser/biblematemobile/go/biblemate-server --addr 127.0.0.1:33356
   Restart=always
   RestartSec=3

   [Install]
   WantedBy=multi-user.target
   ```
   啟用服務：`sudo systemctl daemon-reload && sudo systemctl enable --now biblemate-agent`
2. 使用 **Caddy** 自動申請免費 HTTPS 憑證（`/etc/caddy/Caddyfile`）：
   ```caddy
   agent.yourdomain.com {
       reverse_proxy 127.0.0.1:33356
   }
   ```
   手機端填入 `https://agent.yourdomain.com` 與 Token 即可。

### 選項 D：USB 連接線測試（僅限 Android 開發測試）
若手機以 USB 連接電腦並開啟偵錯模式：
```bash
adb reverse tcp:33356 tcp:33356
```
手機端 **Remote Agent Server URL** 填入 `http://127.0.0.1:33356`。

---

## 第四部分：運作原理（架構、技能、聖經資料與即時串流）

了解 **BibleMate Mobile** 與 `biblemate-server` 如何分工，能幫助您明白為何特定檔案必須放在伺服器上，也能讓後續排查問題更加容易。

### 1. 手機端與伺服器端的分工

| 項目 | 執行位置 | 說明 |
|---|---|---|
| **App 介面與設定** | **手機／平板** | 儲存 Remote Agent Server URL 與 Token。 |
| **離線 `/` 指令查詢**（`/bible`、`/commentary`、`/lexicon`、`/search`、`/summary`、`/analysis`、`/testimony`） | **手機／平板** | 直接查詢手機本機的 SQLite 資料庫——即使開啟飛航模式、不連伺服器也能使用。 |
| **直連 API Key AI 對話**（Gemini / OpenAI / Grok / DeepSeek / Ollama） | **手機／平板** | 若有設定 API Key，由手機直接向 AI 服務商發送請求。 |
| **AI CLI 代理**（`agy`、`claude`、`grok`、`codex`） | **伺服器** | 手機作業系統的沙盒限制無法直接執行桌面版 CLI，因此手機會將代理請求轉發給 `biblemate-server`。 |
| **代理角色、技能（`SKILL.md`）與斜線指令** | **伺服器** | 從伺服器磁碟上的 `~/biblemate/` 掃描並讀取。 |
| **代理查詢用聖經資料與 Python 腳本** | **伺服器** | 如 `bible_retriever.py` 等腳本會查詢伺服器上的 `~/biblemate/data/`。 |
| **儲存的研經筆記與生成圖片** | **伺服器** | 由 CLI 寫入伺服器上的 `~/biblemate/biblemate/*.md` 與 `~/biblemate/images/`。 |

---

### 2. 技能檔、角色設定與聖經資料如何在伺服器端運作

由於手機上沒有安裝 `agy`、`claude`、`grok` 或 `codex`，手機端的 Go 核心會將代理的探索與執行工作委派給遠端伺服器：

1. **伺服器上的工作區資料夾結構（`~/biblemate/`）**：
   每個 CLI 後端會讀取 `~/biblemate/` 內各自對應的隱藏資料夾：
   - **Antigravity (`agy`)** → `~/biblemate/.agents/`
   - **Claude Code (`claude`)** → `~/biblemate/.claude/`
   - **Grok Build (`grok`)** → `~/biblemate/.grok/`
   - **Codex (`codex`)** → `~/biblemate/.codex/`

   每個資料夾內包含：
   - `agents.md`：定義可用的 **Personas（角色）**（解析 `## <角色名稱>` 標題）。
   - `skills/<skill-name>/SKILL.md`：定義各個 **Skill（技能）** 與輔助腳本（例如 `skills/bible/bible_retriever.py` 或 `skills/image/image_placer.py`）。
   - `commands/` 與 `workflows/`：定義 Markdown 斜線指令。
   - `../data/`（`~/biblemate/data/`）：存放代理查詢經文、註釋或原文字典時所需的資料庫。

2. **技能與角色探索（`GetAgentCatalog`）**：
   當您在手機打開 **AI** 分頁並選擇代理後端時，手機會向 `biblemate-server` 發送 `POST /rpc/GetAgentCatalog`。伺服器會掃描自己磁碟上的 `~/biblemate/<agent-folder>/`，並**只回傳目錄中繼資料**（角色名稱與簡介、技能名稱、指令名稱）給手機以下拉選單顯示。實際的 `SKILL.md` 與 `agents.md` 檔案**不會**被下載到手機端。

3. **提示詞執行（`StreamWorkspacePrompt`）**：
   當您送出訊息時，手機只會傳送提示詞文字以及所選的 `persona` 與 `skill` 名稱（例如 `"Auto"` 或 `"bible"`）。在伺服器端：
   - 伺服器會組合系統指示，要求 CLI 遵循 `<folder>/agents.md`、讀取 `<folder>/skills/<skill>/SKILL.md`，並透過 `python3 <folder>/skills/bible/bible_retriever.py` 檢索經文，而非憑記憶背誦。
   - 伺服器會將工作目錄設為 `~/biblemate/` 並啟動 CLI 子行程。
   - **全新 Linux／雲端主機注意事項**：若伺服器上的 `~/biblemate/` 是空的，或缺少 `data/` 與 `.agents/`／`.claude/`／`.grok/`／`.codex/`，手機本機的離線 `/` 查詢依然能正常使用（讀手機自己的資料），**但**遠端代理將看不到您的技能與角色，且 `bible_retriever.py` 在伺服器上也會因找不到資料而失敗。

---

### 3. 即時串流（Streaming）運作原理（WebSocket + HTTP RPC）

`biblemate-server` 採用**雙通道設計**，將思考過程、工具執行紀錄與回覆文字即時串流回手機：

```text
手機端（Mobile App）                                 伺服器端（biblemate-server）
──────────────────                                 ─────────────────────────
1. 建立 WebSocket： ws(s)://<server>/events   ───▶  訂閱 App 內部事件匯流排
2. 發送 HTTP POST：/rpc/StreamWorkspacePrompt ──▶  啟動 CLI（agy/claude/grok/codex）
                                                     │ 即時讀取 stdout/stderr 與步驟
3. 接收 JSON：     workspace:event 訊息框     ◀───  透過 /events 推送 {id, kind, content}
4. 即時更新介面    （log / thinking / text）         │
5. 收到 "done"     結束本次串流               ◀───  CLI 完成 -> 推送 kind: "done"
```

詳細步驟如下：
1. **事件串流通道（`/events`）**：在送出提示詞之前，手機會先連線至 `ws://<server>/events`（HTTPS 環境則為 `wss://`）。伺服器上的 `/events` 會訂閱 Go 應用程式的內部事件匯流排。
2. **觸發執行通道（`/rpc/StreamWorkspacePrompt`）**：當背景監聽器持續讀取 `/events` WebSocket 時，手機會發送 `POST /rpc/StreamWorkspacePrompt`（附帶唯一的 `streamID`、後端 ID、提示詞與所選的角色／技能）。此 HTTP 請求不設短逾時，會一直保持連線直到 CLI 執行結束。
3. **CLI 輸出解析**：在伺服器上，CLI 子行程於 `~/biblemate/` 內執行。當 CLI 輸出內容（標準輸出／錯誤輸出，以及 Antigravity 的即時步驟檔）時，伺服器會將其轉換為結構化的 `workspace:event` 資料：
   - `id`：本次請求的 `streamID`
   - `kind`：事件類型——例如 `log`（系統／CLI 狀態）、`replace_thinking`（即時思考過程與工具執行步驟）、`text`（助理回覆文字片段）、或 `done`（完成或錯誤）
   - `content`：文字內容
4. **手機端即時渲染**：手機收到 `/events` 傳來的每一筆 `workspace:event` 後，會依 `streamID` 過濾並立即轉交給聊天介面（`AiChatView`），讓您即時看到思考步驟、工具呼叫與文字回覆逐段出現。
5. **中斷與工作階段管理**：
   - 點擊 **Stop（停止）** 時，手機會中斷本地 WebSocket 監聽，並發送 `POST /rpc/CancelAIChat` 通知伺服器終止 CLI 子行程。
   - 開啟 **新對話（New Chat）** 時，會發送 `POST /rpc/ClearAgentSession`，讓伺服器清除該後端儲存的 CLI Session ID，下次提問即從頭開始。

> **反向代理注意事項（Caddy / Nginx / Cloudflare）**：由於串流同時依賴 **WebSocket（`/events`）** 與**長連線 HTTP POST（`/rpc/StreamWorkspacePrompt`）**，若在 `biblemate-server` 前方架設反向代理，必須允許 WebSocket 升級（Upgrade）並避免過短的請求逾時設定。Caddy 的 `reverse_proxy` 預設已自動支援這兩項需求。

---

## 第五部分：常見問題排解

| 問題 | 原因與解決方法 |
|---|---|
| **清單仍顯示 `(Not installed)`** | 確認伺服器啟動參數為 `--addr 0.0.0.0:33356`（非 `127.0.0.1`），且網址與 Token 完全一致。 |
| **電腦本機正常，手機 Wi-Fi 連不到** | 路由器可能開啟了「用戶端隔離（AP Isolation）」，或電腦防火牆擋住 `33356` 埠；改用 **Tailscale（選項 B）** 最省事。 |
| **顯示 `unauthorized`** | 手機設定的 `Remote Agent Token` 與伺服器的 `BIBLEMATE_SERVER_TOKEN` 不符。 |
| **顯示 `address already in use`** | 已有另一個 `biblemate-server` 在執行中，請先 `pkill biblemate-server` 後重啟。 |
