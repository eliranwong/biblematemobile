# Original-Language Modes (`AHGB`, `AHGB-Int`, `AHGB-Par`, `AHGB-Dis`, `AHGB-Lin`)

BibleMate AI Desktop offers **five distinct original-language Bible modes** built on the **BHS5** (Biblia Hebraica Stuttgartensia) Hebrew Old Testament and **OGNT** (OpenGNT) Greek New Testament, backed by sub-2ms in-memory morphology and lexicon lookups.

---

## Choosing the Right Mode for Your Study

| Code | Name | Best For |
|---|---|---|
| **`AHGB`** | **Original Reader Bible** | Fluent or intermediate reading of unencumbered Hebrew (`RTL`) and Greek (`LTR`) text with instant hover help |
| **`AHGB-Int`** | **Original Interlinear Bible** | Word-by-word beginners' and exegetical study showing manuscript form, lexeme, Strong's link, and gloss |
| **`AHGB-Par`** | **Original Parallel Bible** | Comparing original clauses directly against 2 OT + 2 NT English/Chinese translations side by side |
| **`AHGB-Dis`** | **Original Discourse Bible** | Tracing syntax, main verbs, and embedded speech/quotations in discourse analysis |
| **`AHGB-Lin`** | **Original Linguistic Bible** | Interactive clause-level (`c1` / `°°`) highlighting for grammatical and structural diagramming |
| **`ARLXX` / `ARLXX-a`** | **Accord Rahlfs Septuagint** | Left-to-right Greek Septuagint, main and alternate. Older names `LXX` and `LXX-a` still open these files. Verse audio still uses the `LXX` and `LXX-a` libraries. |
| **`ARLXX-Int` / `ARLXX-Int-a`** | **Septuagint Interlinear** | Word-by-word Greek Septuagint interlinear. Older names `LXX-int` and `LXX-int-a` still open these files. |
| **`ARLXX-Par` / `ARLXX-Par-a`** | **Septuagint Parallel** | Each clause can show two translations from `~/biblemate/data/clauses_lxx`. The defaults are `ABT-LXX-L` with `ABT-LXX`, and `ABT-LXX-L-a` with `ABT-LXX-a`. |
| **`ABT-LXX` / `ABT-LXX-a`** | **English LXX Translation** | English translation aligned with `wl` tags for mutual highlighting and verse audio |

---

## Detailed Mode Breakdown

### 1. `AHGB` — Original Reader Bible
- Displays clean **BHS5 Hebrew** (Right-to-Left) and **OGNT Greek** (Left-to-Right) without interlinear clutter.
- Ideal when you want to read the biblical languages naturally while keeping hover tooltips and audio one mouse-over away.

### 2. `AHGB-Int` — Original Interlinear Bible
- Aligns every Hebrew or Greek word with its **lexeme**, **Strong's number link**, and **interlinear gloss**.
- **Study impact**: Lets readers with zero or partial Hebrew/Greek training trace exact word choices, repeated roots, and word order differences behind English/Chinese translations.

### 3. `AHGB-Par` — Original Parallel Bible
- Displays the original clause alongside **two Old Testament** (`opb_ot_trans1`, `opb_ot_trans2`, default `KJV` & `NET`) and **two New Testament** (`opb_nt_trans1`, `opb_nt_trans2`, default `KJV` & `NET`) translations configurable in Settings.
- **Study impact**: Reveals immediately how different translation philosophies (e.g. formal vs. functional equivalence) render the exact same Hebrew/Greek clause.

### 4. `AHGB-Dis` — Original Discourse Bible
- Performs **dynamic clause injection** alongside 1 OT (`odb_ot_trans`) and 1 NT (`odb_nt_trans`) translation.
- Visually distinguishes **main verbs** (underlined) and **direct speech / quotations**.
- **Study impact**: Helps preachers and exegetes identify the primary grammatical action of a long Pauline sentence or Hebrew narrative versus subordinate clauses.

### 5. `AHGB-Lin` — Original Linguistic Bible
- Provides interactive **`c1` / `°°` clause markers** and clause-level highlighting.
- **Study impact**: Helps you isolate individual clauses and see how modifiers, conjunctions, and relative clauses group together.

---

## Interactive Hover Tooltips, Audio & Mutual Highlighting

Across all five original-language modes:

1. **Instant Hover Tooltips** (toggleable in Settings):
   - Hover over (or click) any Hebrew or Greek word (`wh`, `w`, or `wl` in LXX/ABT-LXX) to see:
     - **Manuscript form** with transliteration and pronunciation
     - **Lexical / lemma form** and Strong's / `MorphologyLXX` (`L70...`) number
     - **Full morphological parsing** (part of speech, tense/voice/mood, case/number/gender, Hebrew stem/binyan, etc.)
     - **Interlinear gloss** and concise lexicon definition
   - Click the manuscript word or lemma inside the tooltip to open full entries in **Lexicons** (`Morphology` or `MorphologyLXX`) or **Word Morphology** search.

2. **Word & Lexeme Audio**:
   - Play **BHS5** (Hebrew), **OGNT** (Greek NT), and **LXX / LXX-a** (Greek Septuagint) pronunciation audio directly from the tooltip for both the inflected manuscript form and the dictionary lemma form.

3. **Mutual Highlighting**:
   - Hovering over a word in an original-language pane highlights:
     - The **clause** it belongs to,
     - **Matching Strong's / `L70...` lexical occurrences** across parallel panes (including `LXX`, `LXX-int`, and `ABT-LXX`), and
     - The **focal word** itself—making it effortless to spot repeated vocabulary and parallel structures across a chapter.

4. **Hebrew and Septuagint pairs**:
   - Rest the pointer on a Hebrew word (`wh`) or a Septuagint word (`wl`). An English word in `ABT-LXX` that carries the same `wl` number highlights with it. When the other Bible is open on that chapter, the partner is highlighted too. In Genesis 1, בָּרָא highlights ἐποίησεν, and the English “made”.
   - The chapter on screen is the one that is searched, including a verse whose number differs. With **Sync** on, opening Psalm 10 beside the Septuagint moves the Septuagint pane to Psalm 9. Opening Jeremiah 9 beside the Septuagint moves it to Jeremiah 8. After you move the second pane yourself, it stays where you put it.
   - An edition whose name ends in `-a`, such as `LXX-a` or `ABT-LXX-a`, uses the alternate Septuagint map.
   - The tooltip names the partner even when the other Bible is closed. In Genesis 1, בָּרָא names ἐποίησεν. A click on the word in the tooltip still opens the lexicon.
   - Turn on **Mapped words** in Settings to write that partner beside the word. A word with no partner at your pairing score, such as אֵת or the Greek ὁ in Genesis 1:1, is marked with a dotted underline.
   - **Verse Comparison** draws the pairs in order, including one Hebrew word that translates into more than one Greek word. It follows the mapped verse, so Psalm 10:1 is set beside Septuagint Psalm 9:22, and Jeremiah 9:1 beside Septuagint Jeremiah 8:23.
   - How close a pair must be is **Septuagint pairing** in Settings. The range is 30–97 and the default is 50. A higher number keeps only the closer pairs. The same number is used for highlighting, the tooltip, the word written beside a word, and verse comparison.

## Left menu

**AHGB Bibles** starts on and lists AHGB, AHGB-Int, AHGB-Par, AHGB-Dis, and AHGB-Lin. **ARLXX Bibles** and **ARLXX-a Bibles** start off. Turn one on and save to list ARLXX, ARLXX-Int, and ARLXX-Par, or ARLXX-a, ARLXX-Int-a, and ARLXX-Par-a. **More Bibles** still opens every installed reader.

## Reverse Interlinear on these readers

With **Reverse Interlinear** on, AHGB shows the `Translation` gloss from `morphology.sqlite` after each Hebrew or Greek word. ARLXX and ARLXX-a show `RefinedTranslation` from `morphologyLXX.sqlite`. The gloss is a superscript. **Larger Interlinear** makes it the same size as the original word, after a space. A word whose gloss is empty, such as אֵת or ὁ, stays plain. AHGB-Int, AHGB-Par, AHGB-Dis, AHGB-Lin, and the Septuagint interlinear and parallel editions are not changed by this switch.

In ARLXX-Par and ARLXX-Par-a, a word marked `cl` and the clause panel with the same number highlight together.
