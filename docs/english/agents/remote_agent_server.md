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
If it's a fresh Linux/Cloud machine, create the folder and copy or initialize your `~/biblemate/` data (containing `data/`, `.agents/`, `.claude/`, etc.).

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

## Part 4: Troubleshooting

| Problem | Cause & Fix |
|---|---|
| **Agents still say `(Not installed)`** | Check that `biblemate-server` was started with `--addr 0.0.0.0:33356` (not `127.0.0.1:33356`), and that the URL + Token in Settings match exactly. |
| **Works on computer, fails on phone Wi-Fi** | Your Wi-Fi router may have "AP/Client Isolation" enabled (common on guest/public Wi-Fi), or macOS/Linux firewall is blocking port `33356`. Try **Tailscale** (Option B). |
| **`unauthorized` error** | The `Remote Agent Token` in the app does not match `BIBLEMATE_SERVER_TOKEN` on the server. |
| **`bind: address already in use`** | Another copy of `biblemate-server` is already running on port `33356`. Stop it (`pkill biblemate-server`) or use a different port (`--addr 0.0.0.0:33357`). |
