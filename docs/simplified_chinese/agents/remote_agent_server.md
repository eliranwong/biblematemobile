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
若该电脑已安装过 **BibleMate AI Desktop** 或 **BibleMate AI Web**，则 `~/biblemate/` 已经存在。若为全新的 Linux／云主机，请创建该文件夹并复制您的 `~/biblemate/` 数据——需同时包含 **`data/`**（圣经译本、注释书、原文字典等数据库）以及各 CLI 代理文件夹（`.agents/`、`.claude/`、`.grok/`、`.codex/`，内含 `agents.md`、`skills/`、`commands/` 等）。
> **为什么必须放在服务器上？** 代理技能文件（Skills）、角色设定（Personas）以及代理工具查询经文所需的圣经数据，全部都是**在服务器端读取与执行**，而非由手机端传送。完整工作原理请见下方 [第四部分：工作原理](#第四部分工作原理架构技能圣经数据与实时流式传输)。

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

## 第四部分：工作原理（架构、技能、圣经数据与实时流式传输）

了解 **BibleMate Mobile** 与 `biblemate-server` 如何分工，能帮助您明白为何特定文件必须放在服务器上，也能让后续排查问题更加容易。

### 1. 手机端与服务器端的分工

| 项目 | 运行位置 | 说明 |
|---|---|---|
| **App 界面与设置** | **手机／平板** | 保存 Remote Agent Server URL 与 Token。 |
| **离线 `/` 命令查询**（`/bible`、`/commentary`、`/lexicon`、`/search`、`/summary`、`/analysis`、`/testimony`） | **手机／平板** | 直接查询手机本地的 SQLite 数据库——即使开启飞行模式、不连服务器也能使用。 |
| **直连 API Key AI 对话**（Gemini / OpenAI / Grok / DeepSeek / Ollama） | **手机／平板** | 若配置了 API Key，由手机直接向 AI 服务商发送请求。 |
| **AI CLI 代理**（`agy`、`claude`、`grok`、`codex`） | **服务器** | 手机操作系统的沙盒限制无法直接运行桌面版 CLI，因此手机会将代理请求转发给 `biblemate-server`。 |
| **代理角色、技能（`SKILL.md`）与斜线命令** | **服务器** | 从服务器磁盘上的 `~/biblemate/` 扫描并读取。 |
| **代理查询用圣经数据与 Python 脚本** | **服务器** | 如 `bible_retriever.py` 等脚本会查询服务器上的 `~/biblemate/data/`。 |
| **保存的研经笔记与生成图片** | **服务器** | 由 CLI 写入服务器上的 `~/biblemate/biblemate/*.md` 与 `~/biblemate/images/`。 |

---

### 2. 技能文件、角色设定与圣经数据如何在服务器端工作

由于手机上没有安装 `agy`、`claude`、`grok` 或 `codex`，手机端的 Go 核心会将代理的发现与执行工作委派给远程服务器：

1. **服务器上的工作区文件夹结构（`~/biblemate/`）**：
   每个 CLI 后端会读取 `~/biblemate/` 内各自对应的隐藏文件夹：
   - **Antigravity (`agy`)** → `~/biblemate/.agents/`
   - **Claude Code (`claude`)** → `~/biblemate/.claude/`
   - **Grok Build (`grok`)** → `~/biblemate/.grok/`
   - **Codex (`codex`)** → `~/biblemate/.codex/`

   每个文件夹内包含：
   - `agents.md`：定义可用的 **Personas（角色）**（解析 `## <角色名称>` 标题）。
   - `skills/<skill-name>/SKILL.md`：定义各个 **Skill（技能）** 与辅助脚本（例如 `skills/bible/bible_retriever.py` 或 `skills/image/image_placer.py`）。
   - `commands/` 与 `workflows/`：定义 Markdown 斜线命令。
   - `../data/`（`~/biblemate/data/`）：存放代理查询经文、注释或原文字典时所需的数据库。

2. **技能与角色发现（`GetAgentCatalog`）**：
   当您在手机打开 **AI** 标签页并选择代理后端时，手机会向 `biblemate-server` 发送 `POST /rpc/GetAgentCatalog`。服务器会扫描自己磁盘上的 `~/biblemate/<agent-folder>/`，并**只返回目录元数据**（角色名称与简介、技能名称、命令名称）给手机以下拉菜单显示。实际的 `SKILL.md` 与 `agents.md` 文件**不会**被下载到手机端。

3. **提示词执行（`StreamWorkspacePrompt`）**：
   当您发送消息时，手机只会传送提示词文本以及所选的 `persona` 与 `skill` 名称（例如 `"Auto"` 或 `"bible"`）。在服务器端：
   - 服务器会组合系统指令，要求 CLI 遵循 `<folder>/agents.md`、读取 `<folder>/skills/<skill>/SKILL.md`，并通过 `python3 <folder>/skills/bible/bible_retriever.py` 检索经文，而非凭记忆背诵。
   - 服务器会将工作目录设为 `~/biblemate/` 并启动 CLI 子进程。
   - **全新 Linux／云主机注意事项**：若服务器上的 `~/biblemate/` 是空的，或缺少 `data/` 与 `.agents/`／`.claude/`／`.grok/`／`.codex/`，手机本地的离线 `/` 查询依然能正常使用（读取手机自己的数据），**但**远程代理将看不到您的技能与角色，且 `bible_retriever.py` 在服务器上也会因找不到数据而失败。

---

### 3. 实时流式传输（Streaming）工作原理（WebSocket + HTTP RPC）

`biblemate-server` 采用**双通道设计**，将思考过程、工具执行日志与回复文本实时流式传回手机：

```text
手机端（Mobile App）                                 服务器端（biblemate-server）
──────────────────                                 ─────────────────────────
1. 建立 WebSocket： ws(s)://<server>/events   ───▶  订阅 App 内部事件总线
2. 发送 HTTP POST：/rpc/StreamWorkspacePrompt ──▶  启动 CLI（agy/claude/grok/codex）
                                                     │ 实时读取 stdout/stderr 与步骤
3. 接收 JSON：     workspace:event 消息帧     ◀───  通过 /events 推送 {id, kind, content}
4. 实时更新界面    （log / thinking / text）         │
5. 收到 "done"     结束本次流式传输           ◀───  CLI 完成 -> 推送 kind: "done"
```

详细步骤如下：
1. **事件流通道（`/events`）**：在发送提示词之前，手机会先连接至 `ws://<server>/events`（HTTPS 环境则为 `wss://`）。服务器上的 `/events` 会订阅 Go 应用程序的内部事件总线。
2. **触发执行通道（`/rpc/StreamWorkspacePrompt`）**：当后台监听器持续读取 `/events` WebSocket 时，手机会发送 `POST /rpc/StreamWorkspacePrompt`（附带唯一的 `streamID`、后端 ID、提示词与所选的角色／技能）。此 HTTP 请求不设短超时，会一直保持连接直到 CLI 执行结束。
3. **CLI 输出解析**：在服务器上，CLI 子进程于 `~/biblemate/` 内运行。当 CLI 输出内容（标准输出／错误输出，以及 Antigravity 的实时步骤文件）时，服务器会将其转换为结构化的 `workspace:event` 数据：
   - `id`：本次请求的 `streamID`
   - `kind`：事件类型——例如 `log`（系统／CLI 状态）、`replace_thinking`（实时思考过程与工具执行步骤）、`text`（助理回复文本片段）、或 `done`（完成或错误）
   - `content`：文本内容
4. **手机端实时渲染**：手机收到 `/events` 传来的每一条 `workspace:event` 后，会按 `streamID` 过滤并立即转交给聊天界面（`AiChatView`），让您实时看到思考步骤、工具调用与文本回复逐段出现。
5. **中断与会话管理**：
   - 点击 **Stop（停止）** 时，手机会中断本地 WebSocket 监听，并发送 `POST /rpc/CancelAIChat` 通知服务器终止 CLI 子进程。
   - 开启 **新对话（New Chat）** 时，会发送 `POST /rpc/ClearAgentSession`，让服务器清除该后端保存的 CLI Session ID，下次提问即从头开始。

> **反向代理注意事项（Caddy / Nginx / Cloudflare）**：由于流式传输同时依赖 **WebSocket（`/events`）** 与**长连接 HTTP POST（`/rpc/StreamWorkspacePrompt`）**，若在 `biblemate-server` 前方架设反向代理，必须允许 WebSocket 升级（Upgrade）并避免过短的请求超时设置。Caddy 的 `reverse_proxy` 默认已自动支持这两项需求。

---

## 第五部分：常见问题排查

| 问题 | 原因与解决方法 |
|---|---|
| **列表仍显示 `(Not installed)`** | 确认服务器启动参数为 `--addr 0.0.0.0:33356`（非 `127.0.0.1`），且网址与 Token 完全一致。 |
| **电脑本机正常，手机 Wi-Fi 连不上** | 路由器可能开启了“客户端隔离（AP Isolation）”，或电脑防火墙挡住 `33356` 端口；改用 **Tailscale（选项 B）** 最省事。 |
| **显示 `unauthorized`** | 手机设置的 `Remote Agent Token` 与服务器的 `BIBLEMATE_SERVER_TOKEN` 不符。 |
| **显示 `address already in use`** | 已有另一个 `biblemate-server` 正在运行，请先 `pkill biblemate-server` 后重启。 |
