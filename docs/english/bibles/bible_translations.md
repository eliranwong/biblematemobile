# Bible Translations & Reader Features

BibleMate AI Desktop renders standard and tagged Bible translations with typographic care while connecting every verse number and word to the entire study library.

---

## How It Impacts Bible Study

Good typography and instant contextual actions remove friction from reading:
- **Prose paragraphs and poetry indentation** help you see narrative flow and Hebrew parallelism rather than isolated verse fragments.
- **One-click verse menus** let you jump straight from reading into commentaries, cross-references, morphology, notes, or AI agents without typing a single reference.
- **Color-coded verse highlights** let you mark key verses, promises, doctrines, and prayers locally across sessions.

---

## Reader Formatting & Text Features

- **Paragraphs & Section Headings**: Continuous prose paragraphs with clear pericope/section headings where supported by the translation.
- **Poetry & Red-Letter Text**: Poetic sections (Psalms, Proverbs, Prophets) preserve line indentation; words of Jesus appear in red-letter styling when tagged in the translation.
- **Inline Footnotes & Cross-References**: Clickable footnote markers and cross-reference links open directly without losing your place.
- **Compact Passage Selector & 3-Section Bible Menu**: Each Bible and Parallel Bible tab displays a compact icon button (`ASV · Jer 32:9`) between the previous/next chapter arrows. Clicking it opens the Bible Selection dialog, which dynamically adapts to the chosen module across **Old Testament**, **New Testament**, and **Apocrypha** sections—hiding empty sections and loading the exact books, chapters, and verses present in that Bible (including `LXX` and `*-a` editions).
- **Note Indicators**: Verses with saved personal Markdown notes display a clickable note badge; the **Book Tools** (`collections_bookmark`) and **Chapter Tools** (`list_alt`) header icons also highlight in the secondary accent color when a Book Note or Chapter Note is saved.

---

## Verse Context Menu & Highlighting

Click any **verse number** (or right-click a verse) to open the **Verse Context Menu**:
- **Open in Tools**: Jump straight to *Commentary*, *Cross-references*, *Treasury (TSKe)*, *Morphology*, *Verse Indexes*, *Verse Comparison*, or *Notes* for that exact verse.
- **Quote in BibleMate Agents**: Send the verse text and reference directly to the **BibleMate Agents** prompt box.
- **Highlight Verse**: Apply or clear one of four semantic highlight colors (saved in `~/biblemate/biblematedesktop.json`):
  - **Yellow**: Key Verse
  - **Green**: Promise
  - **Blue**: Doctrine
  - **Pink**: Prayer
- **Copy Verse / Reference**: Copy formatted text with citation.

---

## Chapter & Book Menus & Native Exports

From the Bible pane header and tool menus:
- **Open Parallel Bible in Tool Area**: Opens your **Primary Bible** in the Tool Area (or your **Secondary Bible** if the Primary Bible is already active in the Bible Area).
- **Swap Bible Versions** (`swap_horiz` icon in Tool Area Bible tabs): Swaps the Bible versions currently displayed in the Bible Area and Tool Area without changing the active layout.
- **Left Drawer → Bible Translation**: Opens your **Primary Bible** in the selected target area (**Bible Area** or **Tool Area**), unless the **Primary Bible** is already open in the active Bible tab of the opposite area—in which case it opens your **Secondary Bible**.
- **Book Tools** (`collections_bookmark` icon): Open *Bible Timelines*, *Introduction* (when available), *Book Analysis* sections, *Book Study*, *Book Indexes*, or *Book Note* for the current book.
- **Chapter Tools** (`list_alt` icon): Open *Copy Chapter*, *Bookmark Chapter*, *Bible Audio*, *Bible Podcast*, *Chapter Comparison*, *Chapter Summary*, *Chapter Map*, *Chapter Journey*, *Chapter Study*, *Chapter Indexes*, *Chapter Note*, or *Add to Notepad*.
- **Verse Tools** (`format_list_bulleted` icon) & **Native Exports**: Open the Verse Context Menu or export the current chapter as **`.txt`** or **`.docx`**.
