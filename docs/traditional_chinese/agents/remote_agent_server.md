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
若該電腦已安裝過 **BibleMate AI Desktop** 或 **BibleMate AI Web**，則 `~/biblemate/` 已經存在。若為全新主機，請建立並複製您的 `~/biblemate/` 資料夾。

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

## 第四部分：常見問題排解

| 問題 | 原因與解決方法 |
|---|---|
| **清單仍顯示 `(Not installed)`** | 確認伺服器啟動參數為 `--addr 0.0.0.0:33356`（非 `127.0.0.1`），且網址與 Token 完全一致。 |
| **電腦本機正常，手機 Wi-Fi 連不到** | 路由器可能開啟了「用戶端隔離（AP Isolation）」，或電腦防火牆擋住 `33356` 埠；改用 **Tailscale（選項 B）** 最省事。 |
| **顯示 `unauthorized`** | 手機設定的 `Remote Agent Token` 與伺服器的 `BIBLEMATE_SERVER_TOKEN` 不符。 |
| **顯示 `address already in use`** | 已有另一個 `biblemate-server` 在執行中，請先 `pkill biblemate-server` 後重啟。 |
