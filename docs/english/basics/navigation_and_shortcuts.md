# Navigation, Quick Search & Shortcuts

Efficient navigation lets you move effortlessly between passages, compare cross-references, and return to earlier studies without losing your train of thought.

---

## Top Toolbar

The top toolbar gives you single-click access to core controls:

- **Left Drawer Toggle**: Opens/closes the slide-out navigation menu containing all Study Tools, Search categories, and Settings.
- **Bible Selector & Reference Picker**: Choose the active translation and jump to any Book, Chapter, and Verse via the **Bible Selection Dialog**.
- **Quick Search Box**: Jump directly to any verse, tool, search, or query syntax (`Ctrl+F` / `Cmd+F`).
- **Back / Forward Buttons**: Step backward or forward through your reading history (`Alt+Left` / `Alt+Right`).
- **Bookmarks & History**: Save favorite passages and revisit recently read chapters.
- **Layout Toggle**: Switch between **Bible Area Only**, **Bible + Tool Areas**, and **Tools Only**.
- **Fullscreen Toggle**: Expand the window to fill the screen, or click again to exit fullscreen.
- **Sync Toggle**: Enable or disable synchronized navigation between the Bible pane and Tool pane.
- **BibleMate Agents (Robot Icon)**: Open the unified AI workspace directly.
- **Share / QR Code**: Copy a `biblemate://` deep link or display a scannable QR code for the current passage and active tool.
- **Settings (Gear Icon)**: Open preferences (including Dark Mode, Font Size, Keep Audio, Fullscreen, Semantic Searches, Cloud Notes Sync, Study Resources), library updates, audio downloads, and app updates.

---

## Quick Search Box

The **Quick Search** box in the top toolbar is a universal command bar. Type any of the following and press `Enter`:

| Input | Action |
|---|---|
| `John 3:16` or `創 1:1` | Jumps to that verse in the active Bible pane (supports English & Chinese abbreviations) |
| `Rom 8:28; 1 Cor 13:4` | Opens multiple passages |
| `NET:::John 3:16` | Opens `John 3:16` specifically in the `NET` translation |
| `barnes:::John 3:16` | Opens Barnes' Commentary on `John 3:16` in the Tool pane |
| `xrefs:::Rom 8:28` | Opens Cross-References for `Rom 8:28` |
| `.help` | Lists supported triple-colon (`:::`) query commands |
| `.resources` | Lists all discovered Bible, commentary, lexicon, and reference codes |
| `.shortcuts` / `.keys` | Opens the Keyboard Shortcuts cheatsheet dialog |
| `.print` | Prints the active Bible/Tool content for the current layout |

---

## Bookmarks & Reading History

- **Bookmarks**: Click the bookmark icon in the toolbar to bookmark the current passage or jump to any saved bookmark. Bookmarks are persisted in `~/biblemate/biblematedesktop.json`.
- **Reading History**: Every passage jump is recorded in your reading history. Use the **Back** and **Forward** buttons (or `Alt+Left` / `Alt+Right`) to retrace your steps—ideal when following a chain of cross-references and returning to your main text.

---

## Share Link & QR Code

Click the **Share** button in the toolbar to:
- Copy a `biblemate://` deep link capturing your current Bible translation, book/chapter/verse, active tool, tool query, and layout.
- Display a **QR Code** (generated locally in pure Go) so you can scan and open the exact same passage in **BibleMate AI Web** or another device.

---

## Printing

BibleMate Desktop prints active Bible passages, study tool results, notes, charts, and BibleMate Agents conversations using a clean, light-paper print layout—even when Dark Mode is enabled.

### Ways to Print

- **Keyboard Shortcut (`Ctrl+P` / `Cmd+P`)**:
  - In **Bible Area Only** layout, prints the active Bible tab directly.
  - In **Tool Area Only** layout, prints the active Tool tab directly.
  - In **Bible + Tool Areas** layout, opens the **Print** dialog so you can choose **Bible Area Only**, **Tool Area Only**, or **Bible + Tool Areas**.
- **Left Drawer Menu**: Open the **Print** section (below **Bookmarks**) to directly print **Bible Area Only**, **Tool Area Only**, or **Bible + Tool Areas**.
- **Tab Menu (`⋮`)**:
  - Bible Area `⋮` menu → **Print Bible Tab** (prints only the active Bible tab).
  - Tool Area `⋮` menu → **Print Tool Tab** (prints only the active Tool tab).
- **Tool Toolbars**: **Notes / Notepad** and **BibleMate Agents** each include a dedicated **Print** button in their toolbar.
- **Quick Search**: Type `.print` and press `Enter`.

### Print Formatting Details

- **Clean Paper Output**: Toolbars, buttons, input fields, and tab bars are stripped automatically, and Dark Mode colors are converted to dark text on a white background.
- **Full Multi-Page Pagination**: Scrollable chapters, search results, commentaries, and long AI chats are expanded so content flows naturally across pages without clipping.
- **Charts & Notes**: Canvas charts are snapshotted as images for printing, and Notes in Edit mode are printed as readable text even before switching to Read mode.

---

## Keyboard Shortcuts

Press `Ctrl+/` / `Cmd+/` (or `?` outside text inputs), type `.shortcuts` / `.keys` in Quick Search, or click **Keyboard Shortcuts** in the Left Drawer to view all shortcuts. Global shortcuts can be customized in **Settings → Keyboard Shortcuts**.

| Shortcut | Context | Action |
|---|---|---|
| `Alt + Left` | Global | Navigate Back in reading history |
| `Alt + Right` | Global | Navigate Forward in reading history |
| `Ctrl + F` / `Cmd + F` | Global | Focus and select the Quick Search box |
| `Ctrl + B` / `Cmd + B` | Global | Switch layout to **Bible Area Only** |
| `Ctrl + T` / `Cmd + T` | Global | Switch layout to **Tool Area Only** |
| `Ctrl + Y` / `Cmd + Y` | Global | Switch layout to **Bible + Tool Areas** |
| `Ctrl + W` / `Cmd + W` | Global | Toggle **Fullscreen** / Exit Fullscreen |
| `Ctrl + D` / `Cmd + D` | Global | Toggle **Left Menu Drawer** open/close |
| `Ctrl + M` / `Cmd + M` | Global | Open **Multi-Tool Workspace** |
| `Ctrl + G` / `Cmd + G` | Global | Open **BibleMate Agents** |
| `Ctrl + P` / `Cmd + P` | Global | **Print** active Bible/Tool content |
| `Ctrl + /` / `Cmd + /` or `?` | Global | Open **Keyboard Shortcuts** dialog (`?` outside inputs) |
| `Ctrl + S` / `Cmd + S` | Notes / Notepad / Agents Edit Mode | Save current note |
| `Ctrl + S` / `Cmd + S` | BibleMate Agents Chat | Send prompt |
| `Ctrl + Enter` / `Cmd + Enter` | BibleMate Agents Chat | Send prompt |
| `Arrow Up` / `Arrow Down` | Agents `/` Menu | Navigate slash-command suggestions |
| `Tab` / `Enter` | Agents `/` Menu | Insert selected slash command |
| `Arrow Up` | Tool Input Boxes | Restore previous search/reference query |
