# Getting Started on Android & iOS

**BibleMate AI Mobile** brings the full BibleMate AI Desktop study engine to your phone and tablet with **no feature downgrade**: all 100+ translations, 6 reading modes (`ORB`, `OIB`, `OPB`, `ODB`, `OLB`, standard/tagged), morphology, Strong's tooltips, 30+ commentaries, TSKe, cross-references, maps, family graphs, audio/podcasts, and local Markdown notes work offline.

---

## 1. BibleMate Data Storage

### Android (`Documents/biblemate`)
- On Android, BibleMate Mobile reads directly from your device's **`Documents/biblemate`** folder (containing `data/`, `data_custom/`, and `notes/`), or downloads libraries automatically on first launch if missing.
- When prompted on first launch, grant **"All files access"** (`MANAGE_EXTERNAL_STORAGE`) so the app can read and write `Documents/biblemate` directly without duplicating gigabytes of SQLite files.

### iOS (Files App Container)
- On iOS, the app stores its libraries in its own **Documents** folder, which is visible in the built-in Apple **Files** app (**On My iPhone / iPad → BibleMate AI**).
- You can either let **Library Setup** download the databases automatically on first launch, or copy your `data/`, `data_custom/`, and `notes/` folders into **On My iPhone → BibleMate AI** using the Files app or Finder.

---

## 2. Mobile Navigation & Layout

- **Phones (`< 768px`)**:
  - Opens in **Bible** view by default so Scripture fills the screen.
  - Use the bottom navigation bar to switch between **Bible**, **Tools**, **Split**, **AI**, and **More** (Left Drawer).
  - **Tap** any Hebrew/Greek word or Strong's link to open the **bottom-sheet Tooltip** and highlight matching clauses/words.
  - **Long-press** (or tap the verse menu) to open the **Verse Context Menu** (bookmarks, highlights, notes, commentary, morphology, quote in AI).
- **Tablets & Foldables (`>= 768px`)**:
  - Automatically unlocks the desktop-style **Two-Pane Resizable Split View** and **Multi-Tool Columns**.

---

## 3. Optional: Enable Semantic Search (Ollama)

Semantic search ranks verses and study articles by *meaning* rather than exact keywords using local vector embeddings stored in `data/vectors/*.db`. To enable query embedding on mobile:

1. Install [Ollama](https://ollama.com/download) on a computer on your local network (or locally via Termux on Android) and pull the multilingual embedding model:
   ```bash
   ollama pull paraphrase-multilingual
   ```
2. If running Ollama on another computer on your LAN, start Ollama listening on the network (e.g. `OLLAMA_HOST=0.0.0.0:11434 ollama serve`).
3. Open **Settings → Semantic Searches → Ollama server** in BibleMate AI Mobile and enter your Ollama server URL (for example `http://192.168.1.10:11434`). Leave it blank to use the default `http://127.0.0.1:11434`.
