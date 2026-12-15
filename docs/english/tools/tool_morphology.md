# Word Morphology

The **Word Morphology** tool displays detailed grammatical parsing for every Hebrew and Greek word in a verse, backed by `morphology.sqlite` in memory for instant results. When the Bible on screen is a Septuagint edition, the same tool reads `morphologyLXX.sqlite`. An edition whose name ends in `-a` uses the alternate text.

---

## How It Impacts Bible Study

Translations often smooth over grammatical nuances that carry real theological weight:
- **Greek Verb Tense, Voice & Mood**: Distinguish an aorist snapshot from a present continuous command, or a passive ("being filled with the Spirit") from an active verb.
- **Hebrew Stems (Binyanim)**: See whether a Hebrew verb is *Qal* (simple), *Piel* (intensive), *Hiphil* (causative), or *Niphal* (passive/reflexive).
- **Pronouns, Cases & Number**: Verify whether "you" is singular or plural, or how nouns relate in genitive and dative constructions.

---

## How to Use It

1. **Open**: Select **Morphology** from the Left Drawer, Tool Tab `+`, or a verse's **Context Menu**.
2. **Select a Verse**: Enter any verse reference (e.g. `John 1:1` or `Genesis 1:1`), or enable **Sync** to follow your active Bible verse.
3. **Filter by Grammatical Tag**: Use the tag filter to isolate specific parts of speech (e.g., Verbs, Nouns, Participles, Imperatives) or search for a specific lexical root. A morphology search highlights each matching word in a tagged Bible, using its `wh`, `wl`, or `w` id.
4. **Open Lexicon & Concordance**: Each word card provides quick buttons (with hover tooltips):
   - **Forms**: Open word forms & morphology in the `Morphology` lexicon.
   - **By Form**: Open a concordance grouped by morphological form (`ConcordanceMorphology`).
   - **By Book**: Open a concordance grouped by Bible book (`ConcordanceBook`).
   - **Lexicon**: Open the full Strong's dictionary entry in **Lexicons**.
5. **Play Audio**: Listen to BHS5 / OGNT word or lexeme pronunciation directly.
6. **Export**: Export the verse's morphology table as **`.txt`**, **`.docx`**, or **`.xlsx`**.

## Septuagint

Open a Septuagint Bible, such as `LXX` or `ABT-LXX`, and turn on **Sync**. Morphology then lists the Greek words of that verse. Each word keeps its `wl` number, so the tooltip still names the Hebrew partner. **Forms** opens the `MorphologyLXX` lexicon. **Lexicon** opens the Strong's number, such as `G2316`. The search buttons are the Septuagint editions you have installed, and the hits follow Septuagint verse numbers. A search such as `L706192|Noun,%` uses the same file, and the breakdown chart includes these `L` searches. `LXX-a` and `ABT-LXX-a` read the alternate edition.
