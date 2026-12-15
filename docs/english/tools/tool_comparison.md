# Chapter & Verse Comparison

Comparing multiple translations side by side—with automatic word-level diff highlighting—helps you see where translators agree and where wording diverges.

---

## How It Impacts Bible Study

Every translation involves interpretive choices. Comparing versions:
- **Exposes Ambiguities**: Where two translations differ sharply, you immediately know there is an underlying Hebrew/Greek nuance worth checking in **Morphology** or **Lexicons**.
- **Saves Time**: **Word-Diff Highlighting** (supporting both **English** and **Chinese** text) visually marks added, removed, or rephrased words so differences jump off the screen.

---

## Chapter Comparison (`CompareChapter`)

Compare an entire chapter across multiple Bible translations simultaneously:
- **Two Display Modes**:
  - **Verse-by-Verse**: Groups all selected translations under each verse number with optional **Word-Diff Highlighting** against the primary translation.
  - **Side-by-Side**: Displays translations in parallel columns with **sticky headers** so column names stay visible as you scroll.
- **Custom Translation Set**: Choose which translations to include (saved in `chapter_comparison_bibles` in Settings).
- **Area Placement**: Opens in the **Tool Area** by default, or in the **Bible Area** when **Bible Compare** (`compare_chapter_in_bible_area`) is enabled in Settings.
- **Exports**: Export the comparison table as **`.txt`**, **`.docx`**, or **`.xlsx`**.
- With **Mapped words** on, side-by-side chapter comparison writes the mapped Hebrew or Septuagint word beside each word, and marks a word that has no partner with a dotted underline.

---

## Verse Comparison (`VerseComparison`)

Compare a single verse across **up to 6 translations** at once:
- Open from the Left Drawer, Tool Tab `+`, or any verse's **Context Menu**.
- Configure your default comparison translations (`verse_comparison_bibles`) in Settings, or toggle translations on the fly.
- Includes word-diff highlighting and one-click copy/export.
- When one Bible is a Hebrew text or a Hebrew-based Old Testament and another is the Septuagint (`LXX` or `ABT-LXX`), the comparison also draws each Hebrew word beside the Greek word it translates, in order. One Hebrew word may stand beside more than one Greek word. A word with no partner is shown as a gap. The verse follows Septuagint numbering when the two differ, such as Psalm 10:1 beside Septuagint Psalm 9:22, and Jeremiah 9:1 beside Septuagint Jeremiah 8:23. How close a pair must be is **Septuagint pairing** in Settings (default 50). An edition whose name ends in `-a` uses the alternate Septuagint map.
