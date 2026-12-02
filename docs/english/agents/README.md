# BibleMate Agents (Mobile)

**BibleMate Agents** gives you the full AI workspace on Android and iOS—without requiring separate API keys.

---

## Two Ways It Works on Mobile

### 1. Instant Offline `/` Lookups (Works Always, No Server Needed)
Any message starting with one of these commands queries your phone's local SQLite databases immediately—even in Airplane Mode:

| Command | Example | Action |
|---|---|---|
| `/bible` | `/bible NET John 3:16` | Load Bible verse(s) |
| `/commentary` | `/commentary AIC John 3:16` | Load commentary entry |
| `/lexicon` | `/lexicon BDB H430` | Load lexicon entry |
| `/search` | `/search NET love` | Search Bible verses |
| `/summary` | `/summary John 3` | Load chapter summary |
| `/analysis` | `/analysis John` | Load book analysis |
| `/testimony` | `/testimony faith` | List or search local testimonies |

---

### 2. Full AI Agents via Remote Agent Server
Mobile operating systems (Android and iOS) sandbox apps and do not allow them to run desktop CLI tools (`agy`, `claude`, `grok`, `codex`) directly on the phone.

Instead, **BibleMate Mobile** connects securely to a **Remote Agent Server** running on your **Mac, Linux PC, or Google Cloud VM**:
- Supports **Antigravity (`agy`)**, **Claude Code (`claude`)**, **Grok Build (`grok`)**, and **Codex (`codex`)**.
- Streams live **Thinking Monologue**, **Tool Execution**, **System Logs**, and **Scripture-linked replies** back to your phone in real time.
- Uses your server's `~/biblemate/` **Personas**, **Skills**, and **Saved studies** workspace.

👉 **Follow the step-by-step setup guide:** [Remote Agent Server Setup](remote_agent_server.md)
