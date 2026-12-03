# Notes, Notepad & Google Drive Sync

**BibleMate AI Mobile** takes a **local-first** approach to your personal study notes: every note is stored as a standard **Markdown (`.md`)** file on your device (`Documents/biblemate/notes/` on Android, or **On My iPhone / iPad → BibleMate AI → notes/** in the Apple **Files** app on iOS), with optional two-way Google Drive sync and `.zip` backup archives.

---

## Notes (`Notes`) & Topic Notes (`Notepad`)

### Verse, Chapter & Book Notes (`Notes`)
- **Three Scopes**: Switch seamlessly between **Verse** (`<b>_<c>_<v>.md`), **Chapter** (`<b>_<c>_0.md`), and **Book** (`<b>_0_0.md`) notes for your current passage.
- **Note Markers**: Verses and books with saved notes display a marker icon in the Bible reader.
- **Search All Notes**: Search across every verse, chapter, book, notepad, and topic note file and jump straight to matching passages.
- **Live Reference Linking**: Clickable Bible links in preview mode open passages in the Bible pane.

### Global Notepad & Multiple Topic Notes (`Notepad`)
- **Default Notepad (`notepad.md`)**: A persistent, general-purpose Markdown scratchpad (`notes/notepad.md`) for quick study notes or pasting quotes from BibleMate Agents and the Bible reader.
- **Multiple Topic Notes (`notes/topics/*.md`)**: Tap **Add Note** (`note_add`) in the Notepad toolbar to create separate topical Markdown files (for example `faith.md` or `prayer.md`) inside `notes/topics/`.
- **Topics Drawer**: Tap **Topics** to browse, filter, and switch between `Notepad` and all saved topic notes.

---

## Google Drive Two-Way Sync

Optionally synchronize your notes across mobile and desktop devices using your own Google Drive OAuth credentials. Google requires an OAuth 2.0 **Client ID** and **Client Secret** so BibleMate AI Mobile can sign in to your Google account and store notes privately in your Google Drive app folder (`drive.appdata`).

### How to Create a Google Client ID & Client Secret

1. **Create a Google Cloud Project**
   - Open [Google Cloud Console](https://console.cloud.google.com/) and sign in with your Google account.
   - Click the project selector at the top of the page and choose **New Project** (for example, `BibleMate Notes`).
2. **Enable the Google Drive API**
   - Open **APIs & Services → Library**, search for **Google Drive API**, select it, and click **Enable**.
3. **Set Up the OAuth Consent Screen**
   - Open **APIs & Services → OAuth consent screen** (or **Google Auth Platform**), choose **External**, enter an **App name** (e.g., `BibleMate Notes`), and add your Google email under **Test users**.
4. **Create & Copy the Client ID and Client Secret**
   - Open **APIs & Services → Credentials** (or **Google Auth Platform → Clients**).
   - Click **+ Create Credentials → OAuth client ID**, set **Application type** to **Desktop app** (or **Web application** with redirect URI `http://127.0.0.1:33355/auth`), and click **Create**.
   - Copy the **Client ID** and **Client secret**.

### Connect & Sync in BibleMate AI Mobile

1. Open **Settings** in BibleMate AI Mobile, paste the values into **Google client ID** and **Google client secret**, and save.
2. In **Notes** or **Notepad**, tap the **Google Drive** cloud button to sign in with Google and grant access.
3. Tap the **Google Drive** cloud button anytime to sync immediately, or let auto-sync run after saving, on startup, and in the background.

---

## `.zip` Backup & Import

- **Export Notes Zip**: Package your entire `notes/` folder into a `.zip` archive to share or back up.
- **Import Notes Archive**: Restore or merge notes from a `.zip` backup archive.
