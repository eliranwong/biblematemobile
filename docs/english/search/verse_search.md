# Bible Verse Search

Search across any Bible translation—or multiple translations simultaneously—using **Literal**, **Regular Expression**, or **Semantic** search modes.

> [!TIP]
> **Search with Selected Text**: Select any word or phrase in the Bible Area or Tool Area, then open **Verses** from the **Left Drawer** or the **`+` Add Tool Tab** menu—the search runs automatically with your selected text (Bible Area selection takes priority if both panes have a selection).

---

## How It Impacts Bible Study

- **Literal Search**: Verify exact wording, repeated phrases, or how a single word is translated across a book or testament.
- **Regular Expression (Regex) Search**: Find grammatical patterns, word-stem variations (e.g. `forgiv(e|es|en|ing)`), or co-occurring words in a single verse.
- **Semantic Search**: Discover verses that express a *concept* (e.g., *"caring for the poor"* or *"peace in anxiety"*) even when those exact words do not appear in the translation.

---

## Three Search Modes

| Mode | Description | Requirements |
|---|---|---|
| **Literal** (`1`) | Fast substring/keyword matching (with optional **Case Sensitivity**) | Works offline out of the box |
| **Regex** (`2`) | Full regular-expression pattern matching | Works offline out of the box |
| **Semantic** (`3`) | Ranks verses by vector similarity using `~/biblemate/data/vectors/*.db` | Local [Ollama](https://ollama.com/download) with `ollama pull paraphrase-multilingual` |

---

## Search Scope, Study IDs & Multi-Translation Comparison

- **Book & Testament Filtering**: Restrict searches to Old Testament, New Testament, Gospels, Pauline Epistles, or any custom selection of books.
- **Scope Prefixes & Study IDs**: Filter by Strong's numbers, morphological tags, or study prefixes.
- **Distribution Bar Chart**: Visualize how many hits occur in each book of the Bible and export the chart as a **`.png`** image.
- **Word-Diff Comparison**: Search across multiple translations at once and highlight wording differences.
- **Send to Agents**: Click **Quote in Agents** on any search hit to ask **BibleMate Agents** to analyze it.
- **Exports**: Export search results cleanly as **`.txt`**, **`.docx`**, or **`.xlsx`**.
