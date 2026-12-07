# Original-Language Modes (`ORB`, `OIB`, `OPB`, `ODB`, `OLB`)

BibleMate AI Desktop offers **five distinct original-language Bible modes** built on the **BHS5** (Biblia Hebraica Stuttgartensia) Hebrew Old Testament and **OGNT** (OpenGNT) Greek New Testament, backed by sub-2ms in-memory morphology and lexicon lookups.

---

## Choosing the Right Mode for Your Study

| Code | Name | Best For |
|---|---|---|
| **`ORB`** | **Original Reader Bible** | Fluent or intermediate reading of unencumbered Hebrew (`RTL`) and Greek (`LTR`) text with instant hover help |
| **`OIB`** | **Original Interlinear Bible** | Word-by-word beginners' and exegetical study showing manuscript form, lexeme, Strong's link, and gloss |
| **`OPB`** | **Original Parallel Bible** | Comparing original clauses directly against 2 OT + 2 NT English/Chinese translations side by side |
| **`ODB`** | **Original Discourse Bible** | Tracing syntax, main verbs, and embedded speech/quotations in discourse analysis |
| **`OLB`** | **Original Linguistic Bible** | Interactive clause-level (`c1` / `°°`) highlighting for grammatical and structural diagramming |
| **`LXX` / `LXX-a`** | **Septuagint (Greek OT + Apocrypha)** | Left-to-right reading of the Greek Septuagint (main and alternate editions) with `wl` word tooltips and audio |
| **`LXX-int` / `LXX-int-a`** | **Septuagint Interlinear** | Word-by-word Greek-English Septuagint interlinear aligned with `MorphologyLXX` |
| **`ABT-LXX` / `ABT-LXX-a`** | **English LXX Translation** | English translation aligned with `wl` tags for mutual highlighting and verse audio |

---

## Detailed Mode Breakdown

### 1. `ORB` — Original Reader Bible
- Displays clean **BHS5 Hebrew** (Right-to-Left) and **OGNT Greek** (Left-to-Right) without interlinear clutter.
- Ideal when you want to read the biblical languages naturally while keeping hover tooltips and audio one mouse-over away.

### 2. `OIB` — Original Interlinear Bible
- Aligns every Hebrew or Greek word with its **lexeme**, **Strong's number link**, and **interlinear gloss**.
- **Study impact**: Lets readers with zero or partial Hebrew/Greek training trace exact word choices, repeated roots, and word order differences behind English/Chinese translations.

### 3. `OPB` — Original Parallel Bible
- Displays the original clause alongside **two Old Testament** (`opb_ot_trans1`, `opb_ot_trans2`, default `KJV` & `NET`) and **two New Testament** (`opb_nt_trans1`, `opb_nt_trans2`, default `KJV` & `NET`) translations configurable in Settings.
- **Study impact**: Reveals immediately how different translation philosophies (e.g. formal vs. functional equivalence) render the exact same Hebrew/Greek clause.

### 4. `ODB` — Original Discourse Bible
- Performs **dynamic clause injection** alongside 1 OT (`odb_ot_trans`) and 1 NT (`odb_nt_trans`) translation.
- Visually distinguishes **main verbs** (underlined) and **direct speech / quotations**.
- **Study impact**: Helps preachers and exegetes identify the primary grammatical action of a long Pauline sentence or Hebrew narrative versus subordinate clauses.

### 5. `OLB` — Original Linguistic Bible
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
