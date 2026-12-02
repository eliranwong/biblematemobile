# BibleMate Remote Agent Server (Docker)

Run the **BibleMate Remote Agent Server** (`biblemate-server` + `agy`, `claude`, `grok`, `codex`) in a single Docker container on Linux, macOS, or a Google Cloud VM.

---

## 1. Quick Start

```bash
cd docker
cp .env.example .env
# Edit .env and set a strong BIBLEMATE_SERVER_TOKEN
docker compose up -d --build
```

Verify it is running:
```bash
curl http://127.0.0.1:33356/health
```

---

## 2. Sign In to Your AI CLIs (One-Time Setup)

Auth credentials are stored in `~/docker-biblemate/...` on the host, so they persist across container restarts and rebuilds.

```bash
# Antigravity
docker exec -it biblemate-agent-server agy

# Claude Code
docker exec -it biblemate-agent-server claude

# Grok Build
docker exec -it biblemate-agent-server grok

# Codex
docker exec -it biblemate-agent-server codex
```

---

## 3. Connect Your Phone

In **BibleMate AI Mobile → Settings → Remote Agent Server**:
- **Remote Agent Server URL**: `http://<server-ip>:33356` (or `https://your-domain.com` behind Caddy/Nginx)
- **Remote Agent Token**: the `BIBLEMATE_SERVER_TOKEN` from `docker/.env`
