# 远程代理服务器设置指南（超详细逐步教程）

本指南以**非技术人员也能看懂并完成**的方式，逐步说明如何在 **Mac、Linux 电脑或 Google Cloud 虚拟机** 架设 **BibleMate 远程代理服务器**，让您的 Android 或 iOS 手机从任何地方使用 **Antigravity (`agy`)**、**Claude Code (`claude`)**、**Grok Build (`grok`)** 与 **Codex (`codex`)**。

---

## 第一部分：服务器电脑需要安装的依赖环境

服务器电脑（Mac、Linux 或云主机）只需要准备 **3 样东西**：

### 1. Go（程序运行环境）
用来编译并运行轻量级的 `biblemate-server`。

- **macOS**（通过 Homebrew）：
  ```bash
  brew install go
  ```
  *（或至 [go.dev/dl](https://go.dev/dl/) 下载 macOS 安装包。）*
- **Ubuntu / Debian Linux / Google Cloud 虚拟机**：
  ```bash
  sudo apt update && sudo apt install -y golang-go git
  ```
  *（若 `apt` 安装的 Go 版本低于 1.23，请至 [go.dev/dl](https://go.dev/dl/) 下载新版 Linux 压缩包解压至 `/usr/local/go`。）*
- **检查是否安装成功**：
  ```bash
  go version
  ```
  画面应显示 `go version go1.23...` 或更新版本。

### 2. BibleMate 数据与代理工作区（`~/biblemate/`）
若该电脑已安装过 **BibleMate AI Desktop** 或 **BibleMate AI Web**，则 `~/biblemate/` 已经存在。若为全新主机，请创建并复制您的 `~/biblemate/` 文件夹。

### 3. 至少一个已登录的 AI CLI 工具
在服务器电脑上安装并登录以下**任一** CLI 工具：

| CLI | 下载与官方教程 | 登录方式 |
|---|---|---|
| **Antigravity (`agy`)** | [antigravity.google/download](https://antigravity.google/download) *（请找 **CLI** 下载项）* | 在终端运行 `agy` 并完成登录 |
| **Claude Code (`claude`)** | [code.claude.com/docs/en/quickstart](https://code.claude.com/docs/en/quickstart) | 在终端运行 `claude` 并完成登录 |
| **Grok Build (`grok`)** | [grok.com/news/grok-build-cli](https://grok.com/news/grok-build-cli) | 在终端运行 `grok` 并完成登录 |
| **Codex (`codex`)** | [learn.chatgpt.com/docs/codex/cli#getting-started](https://learn.chatgpt.com/docs/codex/cli#getting-started) | 在终端运行 `codex` 并完成登录 |

**快速检查**：运行 `which agy claude grok codex`，已安装的工具会显示路径。

---

## 第二部分：下载、编译并启动服务器

在服务器电脑打开 **终端（Terminal）**，依序执行：

### 步骤 1：下载项目
```bash
git clone https://github.com/eliranwong/biblematemobile.git
cd biblematemobile/go
```

### 步骤 2：编译服务器程序
```bash
go build -o biblemate-server ./cmd/server
```

### 步骤 3：设置连接密码（Token）并启动服务器
将 `my-secret-password` 换成您自己设置的密码：
```bash
BIBLEMATE_SERVER_TOKEN="my-secret-password" ./biblemate-server --addr 0.0.0.0:33356
```
看到以下信息即代表启动成功：
```text
BibleMate Mobile Go server listening on http://[::]:33356
```
**请保持此终端窗口开启**（Linux 服务器可设为后台服务，见下方选项 C）。

> **macOS 防火墙提示**：若弹出“是否允许 `biblemate-server` 接受传入的网络连接？”，请点击 **允许（Allow）**。

### 步骤 4：确认服务器正常运行
在同一台电脑的浏览器打开 `http://127.0.0.1:33356/health`，看到 `"ok": true` 即表示成功。

---

## 第三部分：将手机连接到服务器

### 选项 A：同一组家用／办公室 Wi-Fi
1. 确认 **手机** 与 **服务器电脑** 连上**同一个 Wi-Fi**（请勿使用“访客 Wi-Fi”，访客网络通常会阻挡设备互通）。
2. 查看电脑的 **局域网 IP**：
   - **macOS**：**系统设置 → Wi-Fi → 详细信息…** 查看 IP 地址（或在终端运行 `ipconfig getifaddr en0`），例如 `192.168.1.50`。
   - **Linux**：在终端运行 `hostname -I | awk '{print $1}'`。
3. 在手机打开 **BibleMate AI → 设置（齿轮图标）→ Remote Agent Server**：
   - **Remote Agent Server URL**：填入 `http://192.168.1.50:33356` *（换成您电脑的 IP）*
   - **Remote Agent Token**：填入 `my-secret-password`
4. 点击 **Save（保存）**，切换到 **AI** 标签页即可开始使用！

### 选项 B：通过 Tailscale 从任何地方连接（最推荐给非技术人员）
想在外出使用 **4G/5G 移动网络** 或其他 Wi-Fi 时也能连回家里／云服务器，且不想配置路由器：
1. 在 **服务器电脑** 与 **手机** 都安装免费的 **Tailscale**（[tailscale.com/download](https://tailscale.com/download)）并登录同一个账号。
2. 查看服务器电脑的 Tailscale IP（开头固定为 `100.`，例如 `100.88.12.34`）。
3. 在手机 **Settings → Remote Agent Server** 填入 `http://100.88.12.34:33356` 与您的 Token，点击 **Save** 即可（流量自动加密）。

### 选项 C：Linux / Google Cloud 虚拟机 24 小时常驻 + HTTPS
1. 配置 `systemd` 服务 `/etc/systemd/system/biblemate-agent.service`：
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
   启用服务：`sudo systemctl daemon-reload && sudo systemctl enable --now biblemate-agent`
2. 使用 **Caddy** 自动申请免费 HTTPS 证书（`/etc/caddy/Caddyfile`）：
   ```caddy
   agent.yourdomain.com {
       reverse_proxy 127.0.0.1:33356
   }
   ```
   手机端填入 `https://agent.yourdomain.com` 与 Token 即可。

### 选项 D：USB 数据线测试（仅限 Android 开发测试）
若手机以 USB 连接电脑并开启调试模式：
```bash
adb reverse tcp:33356 tcp:33356
```
手机端 **Remote Agent Server URL** 填入 `http://127.0.0.1:33356`。

---

## 第四部分：常见问题排查

| 问题 | 原因与解决方法 |
|---|---|
| **列表仍显示 `(Not installed)`** | 确认服务器启动参数为 `--addr 0.0.0.0:33356`（非 `127.0.0.1`），且网址与 Token 完全一致。 |
| **电脑本机正常，手机 Wi-Fi 连不上** | 路由器可能开启了“客户端隔离（AP Isolation）”，或电脑防火墙挡住 `33356` 端口；改用 **Tailscale（选项 B）** 最省事。 |
| **显示 `unauthorized`** | 手机设置的 `Remote Agent Token` 与服务器的 `BIBLEMATE_SERVER_TOKEN` 不符。 |
| **显示 `address already in use`** | 已有另一个 `biblemate-server` 正在运行，请先 `pkill biblemate-server` 后重启。 |
