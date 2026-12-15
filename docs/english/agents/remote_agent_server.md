# Remote Agent Server Setup Guide (Step-by-Step)

This guide explains **step by step** how to set up a **BibleMate Remote Agent Server** on a **Mac, Linux computer, or Google Cloud VM** so your Android or iOS phone can use **Antigravity (`agy`)**, **Claude Code (`claude`)**, **Grok Build (`grok`)**, and **Codex (`codex`)** from anywhere.

> **Who is this for?** Anyone—even if you are not a developer. Follow the steps in order.

---

## Part 1: What You Need on the Server Computer (Dependencies)

Your server computer (Mac, Linux PC, or cloud VM) needs **3 things**:

### 1. Go (Programming Language Runtime)
Used to build and run the lightweight `biblemate-server` program.

- **macOS** (with Homebrew):
  ```bash
  brew install go
  ```
  *(Or download the macOS installer from [go.dev/dl](https://go.dev/dl/).)*
- **Ubuntu / Debian Linux / Google Cloud VM**:
  ```bash
  sudo apt update && sudo apt install -y golang-go git
  ```
  *(If `apt` installs an older Go than 1.23, download the latest Linux tarball from [go.dev/dl](https://go.dev/dl/) and extract it to `/usr/local/go`.)*
- **Verify it works**:
  ```bash
  go version
  ```
  You should see `go version go1.23...` or newer.

### 2. BibleMate Data & Agent Workspace (`~/biblemate/`)
If you already use **BibleMate AI Desktop** or **BibleMate AI Web** on that computer, you already have `~/biblemate/`.
If it's a fresh Linux/Cloud machine, create the folder and copy or initialize your `~/biblemate/` data—including **both** your `data/` directory (Bible translations, commentaries, lexicons) **and** the CLI agent folders (`.agents/`, `.claude/`, `.grok/`, `.codex/` containing `agents.md`, `skills/`, `commands/`, etc.).
> **Why on the server?** Agentic skill files, personas, and Bible data used by agent tools are all read and executed **on the server side**, not sent from your phone. See [Part 4: How It Works](#part-4-how-it-works-architecture-skills-bible-data--streaming) for full details.

### 3. At Least One Signed-In AI CLI
Install and sign in to **at least one** of the following CLI tools on the server computer:

| CLI | Download / Official Guide | How to Sign In |
|---|---|---|
| **Antigravity (`agy`)** | [antigravity.google/download](https://antigravity.google/download) *(look for the CLI download)* | Run `agy` in Terminal and complete sign-in |
| **Claude Code (`claude`)** | [code.claude.com/docs/en/quickstart](https://code.claude.com/docs/en/quickstart) | Run `claude` in Terminal and complete sign-in |
| **Grok Build (`grok`)** | [grok.com/news/grok-build-cli](https://grok.com/news/grok-build-cli) | Run `grok` in Terminal and complete sign-in |
| **Codex (`codex`)** | [learn.chatgpt.com/docs/codex/cli#getting-started](https://learn.chatgpt.com/docs/codex/cli#getting-started) | Run `codex` in Terminal and complete sign-in |

**Quick check**: Run `which agy claude grok codex` in your terminal. Any installed CLI will print its file path.

---

## Part 2: Download, Build & Start the Server

Open **Terminal** on your server computer and run these commands one by one:

### Step 1: Download the repository
```bash
git clone https://github.com/eliranwong/biblematemobile.git
cd biblematemobile/go
```
*(If you already have `/Users/admin/dev/biblematemobile`, just run `cd /Users/admin/dev/biblematemobile/go`.)*

### Step 2: Build the server program
```bash
go build -o biblemate-server ./cmd/server
```
This creates a single executable file named `biblemate-server`.

### Step 3: Start the server with a secret password (Token)
Pick a secret password (replace `my-secret-password` with your own) and run:
```bash
BIBLEMATE_SERVER_TOKEN="my-secret-password" ./biblemate-server --addr 0.0.0.0:33356
```
You should see:
```text
BibleMate Mobile Go server listening on http://[::]:33356
```
**Keep this terminal window open** (or run it as a background service—see Part 4 for Linux `systemd`).

> **macOS Firewall Prompt**: If macOS asks *"Do you want the application 'biblemate-server' to accept incoming network connections?"*, click **Allow**.

### Step 4: Verify the server is alive
Open a second terminal (or browser) on that same computer and visit:
```text
http://127.0.0.1:33356/health
```
You should see JSON output with `"ok": true`.

---

## Part 3: Connect Your Phone to the Server

Choose the connection method that matches how you want to use it:

### Option A: Same Home/Office Wi-Fi (No Internet Setup Needed)
1. Make sure your **phone** and **server computer** are on the **same Wi-Fi network** (avoid "Guest" Wi-Fi, which often blocks devices from talking to each other).
2. Find your server computer's **local Wi-Fi IP address**:
   - **macOS**: Open **System Settings → Wi-Fi → Details…** and look at **IP Address** (or run `ipconfig getifaddr en0` in Terminal). Example: `192.168.1.50`.
   - **Linux**: Run `hostname -I | awk '{print $1}'` in Terminal.
3. On your phone, open **BibleMate AI → Settings (gear icon) → Remote Agent Server**:
   - **Remote Agent Server URL**: `http://192.168.1.50:33356` *(use your computer's IP)*
   - **Remote Agent Token**: `my-secret-password` *(must match `BIBLEMATE_SERVER_TOKEN`)*
4. Tap **Save**, then open the **AI** tab. Your installed CLIs (`Antigravity`, `Claude Code`, etc.) will now be enabled!

---

### Option B: From Anywhere via Tailscale (Recommended for Non-Tech Users)
Want to use your home Mac/Linux server from **mobile data (4G/5G)** or **anywhere in the world** without opening router ports?

1. Install **Tailscale** (free for personal use) on **both** your server computer and your Android/iOS phone from [tailscale.com/download](https://tailscale.com/download) and sign in with the same account.
2. On your server computer, check its Tailscale IP (it always starts with `100.`, e.g., `100.88.12.34`).
3. On your phone, in **BibleMate AI → Settings → Remote Agent Server**:
   - **Remote Agent Server URL**: `http://100.88.12.34:33356`
   - **Remote Agent Token**: `my-secret-password`
4. Tap **Save**. Tailscale encrypts all traffic automatically!

---

### Option C: Linux / Google Cloud VM with 24/7 Service + HTTPS
If you host `biblemate-server` on a **Google Cloud Compute Engine VM** or **Linux VPS**:

1. **Open firewall port** (only `80` and `443` if using Caddy HTTPS, or `33356` if using Tailscale/direct).
2. **Run as a 24/7 `systemd` service** (`/etc/systemd/system/biblemate-agent.service`):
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
   Enable and start it:
   ```bash
   sudo systemctl daemon-reload
   sudo systemctl enable --now biblemate-agent
   ```
3. **Add automatic HTTPS with Caddy** (`/etc/caddy/Caddyfile`):
   ```caddy
   agent.yourdomain.com {
       reverse_proxy 127.0.0.1:33356
   }
   ```
   Then in **BibleMate AI → Settings → Remote Agent Server**, enter `https://agent.yourdomain.com` and your token.

---

### Option D: USB Cable Testing (Android Developers Only)
If your Android phone is plugged into your Mac/Linux PC via USB with **USB Debugging** enabled:
```bash
adb reverse tcp:33356 tcp:33356
```
Then enter `http://127.0.0.1:33356` in **Settings → Remote Agent Server URL**.

---

## Part 4: How It Works (Architecture, Skills, Bible Data & Streaming)

Understanding how **BibleMate Mobile** and `biblemate-server` split responsibilities helps explain why certain files must live on the server and makes troubleshooting much easier.

### 1. What Runs on Your Phone vs. What Runs on the Server

| Responsibility | Where It Runs | Notes |
|---|---|---|
| **App UI & Settings** | **Phone / Tablet** | Stores your Remote Agent Server URL and Token. |
| **Offline `/` Lookups** (`/bible`, `/commentary`, `/lexicon`, `/search`, `/summary`, `/analysis`, `/testimony`) | **Phone / Tablet** | Queries your phone's local SQLite databases directly—works even in Airplane Mode without the server. |
| **Direct API-Key AI Chat** (Gemini / OpenAI / Grok / DeepSeek / Ollama) | **Phone / Tablet** | Calls the AI provider directly from your device if configured. |
| **AI CLI Agents** (`agy`, `claude`, `grok`, `codex`) | **Server** | Mobile OSes sandbox apps and cannot run desktop CLIs; the phone forwards agent requests to `biblemate-server`. |
| **Agent Personas, Skills (`SKILL.md`) & Slash Commands** | **Server** | Discovered and read from `~/biblemate/` on the server's disk. |
| **Agent Bible Data & Python Skill Scripts** | **Server** | Scripts like `bible_retriever.py` query `~/biblemate/data/` on the server. |
| **Saved Study Output & Generated Images** | **Server** | Written by the CLI into `~/biblemate/biblemate/*.md` and `~/biblemate/images/` on the server. |

---

### 2. How Skill Files, Personas, and Bible Data Work on the Server

Because your phone does not have `agy`, `claude`, `grok`, or `codex` installed locally, the mobile Go core delegates agent discovery and execution to the remote server:

1. **Workspace Folder Layout on the Server (`~/biblemate/`)**:
   Each CLI backend reads its own hidden folder inside `~/biblemate/`:
   - **Antigravity (`agy`)** → `~/biblemate/.agents/`
   - **Claude Code (`claude`)** → `~/biblemate/.claude/`
   - **Grok Build (`grok`)** → `~/biblemate/.grok/`
   - **Codex (`codex`)** → `~/biblemate/.codex/`

   Inside each folder, the server expects:
   - `agents.md`: Defines available **Personas** (parsed from `## <Persona Name>` headings).
   - `skills/<skill-name>/SKILL.md`: Defines each **Skill** and any helper scripts (for example, `skills/bible/bible_retriever.py` or `skills/image/image_placer.py`).
   - `commands/` and `workflows/`: Defines Markdown slash commands.
   - `../data/` (`~/biblemate/data/`): Contains the Bible, commentary, and lexicon databases used when the agent retrieves scripture or study data.

2. **Skill & Persona Discovery (`GetAgentCatalog`)**:
   When you open the **AI** tab and pick an agent backend, your phone sends `POST /rpc/GetAgentCatalog` to `biblemate-server`. The server scans `~/biblemate/<agent-folder>/` on its own disk and returns **only the catalog metadata** (persona names/descriptions, skill names, and command names) so your phone can populate the dropdown menus. The actual `SKILL.md` and `agents.md` files are **never** downloaded to the phone.

3. **Prompt Execution (`StreamWorkspacePrompt`)**:
   When you send a message, your phone sends only your prompt text plus the selected `persona` and `skill` names (e.g., `"Auto"` or `"bible"`). On the server:
   - The server builds the agent instructions telling the CLI to follow `<folder>/agents.md`, read `<folder>/skills/<skill>/SKILL.md`, and retrieve scripture via `python3 <folder>/skills/bible/bible_retriever.py` rather than quoting from memory.
   - The server spawns the CLI subprocess with its working directory set to `~/biblemate/`.
   - **Important for fresh Linux / Cloud VMs**: If `~/biblemate/` on the server is empty or missing `data/` and `.agents/` / `.claude/` / `.grok/` / `.codex/`, your phone's offline `/` lookups will still work (using the phone's own data), **but** remote agents will not see your custom skills/personas and `bible_retriever.py` will fail to look up verses on the server.

---

### 3. How Real-Time Streaming Works (WebSocket + HTTP RPC)

`biblemate-server` streams thinking steps, tool logs, and text chunks back to your phone in real time using a **two-channel design**:

```text
Phone (Mobile App)                                   Server (biblemate-server)
──────────────────                                   ─────────────────────────
1. Open WebSocket:  ws(s)://<server>/events   ───▶   Subscribe to App events
2. Send HTTP POST:  /rpc/StreamWorkspacePrompt ──▶   Spawn CLI (agy/claude/grok/codex)
                                                      │ reads stdout/stderr & live steps
3. Receive JSON:    workspace:event frames    ◀───   Emit {id, kind, content} to /events
4. Render live UI   (log / thinking / text)          │
5. Receive "done"   & close stream            ◀───   CLI finishes -> emit kind: "done"
```

Step by step:
1. **Event Stream Channel (`/events`)**: Before starting the prompt, your phone opens a WebSocket connection to `ws://<server>/events` (or `wss://` when using HTTPS). On the server, `/events` subscribes to the Go app's internal event bus.
2. **Trigger Channel (`/rpc/StreamWorkspacePrompt`)**: While a background listener reads from the `/events` WebSocket, your phone sends `POST /rpc/StreamWorkspacePrompt` with a unique `streamID`, the backend ID, your prompt, and the selected persona/skill. This HTTP request has no short timeout and stays open until the CLI finishes.
3. **CLI Output Parsing**: On the server, the CLI subprocess runs inside `~/biblemate/`. As the CLI writes output (stdout/stderr, plus live step updates for Antigravity), the server converts it into structured `workspace:event` payloads containing:
   - `id`: the `streamID` for this request
   - `kind`: event type—such as `log` (system/CLI status), `replace_thinking` (live thinking monologue & tool steps), `text` (assistant reply chunks), or `done` (completion or error)
   - `content`: the text payload
4. **Live UI Rendering**: Every `workspace:event` frame pushed over `/events` is matched by `streamID` on the phone and forwarded immediately to the chat UI (`AiChatView`), so you see thinking steps, tool calls, and reply text appear incrementally as they happen.
5. **Cancellation & Sessions**:
   - Tapping **Stop** cancels the phone's WebSocket listener and sends `POST /rpc/CancelAIChat` to terminate the CLI subprocess on the server.
   - Starting a **New Chat** sends `POST /rpc/ClearAgentSession` so the server clears the stored CLI session ID for that backend and starts fresh on the next message.

> **Reverse Proxy Note (Caddy / Nginx / Cloudflare)**: Because streaming relies on **WebSockets (`/events`)** and a **long-lived HTTP POST (`/rpc/StreamWorkspacePrompt`)**, any reverse proxy in front of `biblemate-server` must allow WebSocket upgrades and avoid aggressive request timeouts. Caddy's `reverse_proxy` handles both automatically out of the box.

---

### 4. Where Workspace Files & Edits Live (BibleMate vs. Standalone Remote Agent Client)

It is helpful to know how **BibleMate Mobile / Desktop** handles files compared to the standalone general-purpose **[Remote Agent Server & Client App](https://github.com/eliranwong/remote-agent-server-client-app)** project:

| Aspect | **BibleMate (`biblematemobile` / `biblematedesktop`)** | **Standalone `remote-agent-server-client-app`** |
|---|---|---|
| **Client Architecture** | Embeds Go (`Mobilecore`) locally on the device for offline Bibles, notes, and study tools. | Pure thin client (no embedded Go). |
| **What Runs on the Remote Server** | When **Remote Agent Server URL** is set in native mobile/desktop, **only AI agent calls** (`GetAgentBackends`, `GetAgentCatalog`, `StreamWorkspacePrompt`, `CancelAIChat`, `ClearAgentSession`) are forwarded to `biblemate-server`. | **Everything** (AI agent execution, catalog discovery, file tree, and all file read/write/rename/delete operations). |
| **Where File Tree & Edits Happen** | **Client-side (`~/biblemate/` on the phone/desktop)** — `ListWorkspaceFiles`, `ReadWorkspaceFile`, `SaveWorkspaceFile`, `DeleteWorkspaceFile`, and `RenameWorkspaceFile` all read and write the **local device's** `UserDir`. *(Exception: when opening `biblemate-server` directly in a web browser, the server's own Go `App` handles those calls on the server.)* | **Server-side** — all files stay on the server; edits in the Reader write directly to the server's disk via `PUT /api/workspaces/:ws/file` (with `409 Conflict` `modTime` protection). |
| **Files Created by a Remote AI Agent** | Written to `~/biblemate/` on the **server**, not automatically synced back to the phone's local `~/biblemate/` file tree. | Written directly to the server workspace and immediately visible in the client's file tree and Reader. |
| **Servers, Workspaces & Tabs** | 1 Remote Agent Server URL, 1 workspace (`~/biblemate/`). | Multiple servers, multiple workspaces per server, and multiple parallel tabs (`workspaceId + tabId`). |

---

## Part 5: Troubleshooting

| Problem | Cause & Fix |
|---|---|
| **Agents still say `(Not installed)`** | Check that `biblemate-server` was started with `--addr 0.0.0.0:33356` (not `127.0.0.1:33356`), and that the URL + Token in Settings match exactly. |
| **Works on computer, fails on phone Wi-Fi** | Your Wi-Fi router may have "AP/Client Isolation" enabled (common on guest/public Wi-Fi), or macOS/Linux firewall is blocking port `33356`. Try **Tailscale** (Option B). |
| **`unauthorized` error** | The `Remote Agent Token` in the app does not match `BIBLEMATE_SERVER_TOKEN` on the server. |
| **`bind: address already in use`** | Another copy of `biblemate-server` is already running on port `33356`. Stop it (`pkill biblemate-server`) or use a different port (`--addr 0.0.0.0:33357`). |
