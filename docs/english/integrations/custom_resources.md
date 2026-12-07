# Custom Resources (`~/biblemate/data_custom/`)

BibleMate AI Desktop automatically creates and scans `~/biblemate/data_custom/` on startup so you can add your own Bible translations, commentaries, reference books, clause databases, and audio files alongside the built-in library.

---

## Supported Custom Folders

Place your custom files in the matching subdirectory under `~/biblemate/data_custom/`:

| Subdirectory | File / Format | Purpose |
|---|---|---|
| `~/biblemate/data_custom/bibles/` | `*.bible` (SQLite) | Custom Bible translations |
| `~/biblemate/data_custom/commentaries/` | `*.commentary` (SQLite) | Custom commentaries |
| `~/biblemate/data_custom/books/` | `*.book` (SQLite) + media | Custom reference books and `/bookmedia/` assets |
| `~/biblemate/data_custom/clauses/` | `*.clause` (SQLite) | Custom clause/discourse modules |
| `~/biblemate/data_custom/audio/` | Audio folders (`mp3`, etc.) | Custom Bible audio recordings |

---

## Discovering New Resources

After copying files into `~/biblemate/data_custom/`:
- Click **Settings → Rescan resources** (or restart BibleMate AI Desktop).
- Custom resources appear automatically in the Bible, Commentary, Book, and Audio selectors, and can also be queried via `.resources` in Quick Search or the Local HTTP API.
