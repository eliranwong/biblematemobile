# Getting Started on Android & iOS

**BibleMate AI Mobile** brings the full BibleMate AI Desktop study engine to your phone and tablet with **no feature downgrade**: all 100+ translations, 6 reading modes (`AHGB`, `AHGB-Int`, `AHGB-Par`, `AHGB-Dis`, `AHGB-Lin`, standard/tagged), morphology, Strong's tooltips, 30+ commentaries, TSKe, cross-references, maps, family graphs, audio/podcasts, and local Markdown notes work offline.

---

## 1. BibleMate Data Storage

### Android (`filesDir/biblemate` or `Documents/biblemate`)
- **Fresh install (default):** If `Documents/biblemate` does not exist yet, Android downloads and stores libraries in the app-private directory (`/data/user/0/ai.biblemate.mobile/files/biblemate`, i.e., `filesDir/biblemate`). No extra storage permission is required, and an internet connection is needed on first launch to download the default libraries.
- **Pre-existing `Documents/biblemate`:** If `/storage/emulated/0/Documents/biblemate` already exists and is readable, BibleMate Mobile uses it directly (containing `data/`, `data_custom/`, and `notes/`). On Android 11+, if `Documents/biblemate` exists without **"All files access"** (`MANAGE_EXTERNAL_STORAGE`) granted, the app opens the Android settings prompt so you can grant access (falling back to `filesDir/biblemate` for that launch).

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
