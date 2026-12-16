# Layout & Workspace

BibleMate AI Desktop is built around a distraction-free, highly flexible **two-pane workspace** that keeps Scripture on one side and your chosen study tools, parallel translations, searches, or AI agents on the other.

---

## Two-Pane Split View & Layout Modes

- **Resizable Splitter**: Drag the vertical divider between the **Bible Pane** (left) and the **Tool Pane** (right) to allocate space as you prefer. Your split ratio is saved automatically in `~/biblemate/biblematedesktop.json`.
- **Three Layout Modes**: Toggle from the top toolbar (**Bible Area Only**, **Bible + Tool Areas**, **Tool Area Only**) or floating layout-swap button:
  1. **Bible Only** (`Layout = 1`): Full-width reading mode for focused devotional or uninterrupted chapter reading.
  2. **Split / Both** (`Layout = 2`, default): Side-by-side Scripture and study tools.
  3. **Tools Only** (`Layout = 3`): Full-width workspace for deep commentary reading, multi-column Multi-Tool grids, maps, or BibleMate Agents.
- **Fullscreen Mode**: Toggle fullscreen from the **Fullscreen** button in the top toolbar (which replaced the former dark/light mode button) or from **Settings → Toggle Features → Fullscreen**.
- **Focus Mode**: Enable **Settings → Toggle Features → Focus Button** to display a draggable floating button (remembers its last position). Clicking it hides the top/bottom bars, area tabs, and internal toolbars to show only the main content area (or both content areas in Split Mode).

---

## Left Drawer

Click the hamburger/drawer icon in the top-left corner to open the **Left Drawer**, which organizes every capability into clear groups:
- **Bibles**: The primary and secondary translations, then the original-language groups left on in Settings. **AHGB Bibles** starts on. **ARLXX Bibles** and **ARLXX-a Bibles** start off. **More Bibles** opens the full list.
- **Study Tools**: Book Indexes, Chapter Indexes, Verse Indexes, Book Analysis, Chapter Summary, Cross-references, Treasury, Commentary, Morphology, Chapter Comparison, Verse Comparison, Bible Timelines, Bible Chronology, Bible Audio, Bible Podcast, Bible Reading Plan, Books, Notes, Notepad, and Multi-Tool Workspace.
- **Search & Reference**: Verses, Parallels, Promises, Topics, Relationships, Characters, Names, Maps, Journey, Locations, Dictionaries, Encyclopedias, and Lexicons.
- **AI**: BibleMate Agents.
- **Settings**: Preferences, library updates, audio downloads, and app updates.

---

## Bible Tabs & Tool Tabs

- **Multiple Tabs**: Open as many **Bible tabs** and **Tool tabs** as you need; your open tabs are saved and restored automatically across sessions.
- **Tab Management**:
  - Click `+` to open a new Bible tab (choosing a translation) or a new Tool tab (choosing any tool or parallel Bible).
  - Drag or reorder tabs, close individual tabs, or **Close Other Tabs** from the tab menu.
  - Toggle **Show Tabs** in Settings if you prefer a minimal single-tab view.
- **Synchronized Navigation & Scrolling**:
  - When **Sync** is active, jumping to a verse in the Bible pane automatically updates synced Tool tabs (such as Commentary, Cross-references, Treasury, Morphology, Indexes, and Notes) and synced parallel Bible tabs.
  - **Synced Scrolling** aligns verse positions smoothly when scrolling parallel chapters.

---

## Multi-Tool Workspace

The **Multi-Tool Workspace** lets you view multiple study tools simultaneously inside a single Tool tab—turning BibleMate AI Desktop into a full exegetical dashboard.

### How It Impacts Bible Study
Instead of switching tabs back and forth between Commentary, Cross-references, Morphology, and Notes while studying a verse, you can see them all side by side and watch them update together as you read through a chapter.

### Features & Controls
- **1–5 Columns**: Choose how many columns (`1` to `5`, default `2`) to arrange your tool panes.
- **Adjustable Pane Heights**: Scale pane heights from `0.5x` to `2.5x` (default `1.0x`) to give more vertical room to commentaries or notes.
- **Built-In Presets**:
  - **Chapter Study**: Ideal for reading a chapter with big-picture context.
  - **Verse Deep Dive**: Combines verse-level exegesis tools (cross-references, morphology, and verse indexes).
  - **Word & Topic Study**: Pairs lexical and thematic tools.
  - **Study & Notes**: Keeps your Markdown notes alongside reference tools.
- **Custom Presets**: Arrange your favorite combination of tools, click **Save Preset**, and reload your custom dashboard anytime.
- **Per-Pane Sync & Pop-Out**: Each pane in the Multi-Tool grid has its own sync toggle and can be popped out or replaced independently.
