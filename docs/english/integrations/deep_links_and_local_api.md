# Deep Links (`biblemate://`) & Local HTTP API

Integrate BibleMate AI Desktop with external note-taking apps (Obsidian, Notion, Logseq), scripts, Alfred/Raycast workflows, or your own tools.

---

## Deep Links (`biblemate://`)

BibleMate AI Desktop registers the `biblemate://` URL scheme and uses a **single-instance lock** (`com.eliranwong.biblematedesktop`) so clicking a deep link routes directly into your running window.

### Supported Parameters
Deep link parameters mirror BibleMate AI Web:

| Parameter | Meaning | Example |
|---|---|---|
| `bbt` | Primary Bible translation | `bbt=NET` |
| `bb`, `bc`, `bv` | Book number, Chapter, Verse | `bb=43&bc=3&bv=16` (John 3:16) |
| `tbt`, `tb`, `tc`, `tv` | Tool Bible & passage | `tbt=KJV&tb=43&tc=3&tv=16` |
| `tool` | Tool ID to open | `tool=Commentary` |
| `tq` | Tool query | `tq=barnes:::John+3:16` |
| `l` | Layout (`1`=Bible, `2`=Both, `3`=Tools) | `l=2` |
| `lang` | UI language (`eng`, `tc`, `sc`) | `lang=tc` |
| `d` | Dark mode (`true`/`false`) | `d=true` |
| `s` | Sync (`true`/`false`) | `s=true` |
| `fs` | Font size percentage | `fs=110` |
| `pc`, `sc`, `nc` | Primary, Secondary, Negative colors | — |

Example:
```text
biblemate://?bbt=NET&bb=43&bc=3&bv=16&tool=Commentary&tq=barnes:::John+3:16&l=2
```

---

## Local HTTP API (`127.0.0.1:33355`)

You can optionally expose a local-only REST API bound to `127.0.0.1` for scripts, AI tools, or local automations.

### Enable It
1. Open **Settings → Integrations / API** (or edit `~/biblemate/biblematedesktop.json`).
2. Set `enable_local_http_api` to `true` (default port `33355`, configurable via `http_port`).
3. Restart BibleMate AI Desktop.

### Endpoints

- **`GET /api/data?query=...&language=...`** (also accepts `q=...`)
  Returns JSON:
  ```json
  {
    "query": "verses:::NET:::John 3:16",
    "custom": false,
    "content": "..."
  }
  ```
- **`GET /api?q=...&language=...`** (also accepts `query=...`)
  Returns plain text (`text/plain; charset=utf-8`).

### Supported Query Engine Keywords
The query engine (`internal/api/query_engine.go`) supports triple-colon queries (`keyword:::options:::query`), including:
- `.help` — List supported commands
- `.resources` — List discovered resource codes
- `chapter`, `comparechapter`, `verses` / `bible`
- `literal`, `regex`, `search`, `semantic`
- `morphology`, `commentary`, `xrefs` / `crossreference`, `treasury` / `tske`
- `promises`, `parallels`, `lexicons` / `lexicon`, `chronology`
- `topics`, `locations`, `characters`, `names`, `dictionaries`, `encyclopedias`
