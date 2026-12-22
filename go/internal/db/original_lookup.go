package db

import (
	"os"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// OriginalPrefix represents a peeled Hebrew inseparable prefix (e.g. בְּ, וְ, הַ).
type OriginalPrefix struct {
	Word            string `json:"word"`
	Lexeme          string `json:"lexeme,omitempty"`
	Transliteration string `json:"transliteration,omitempty"`
	Gloss           string `json:"gloss,omitempty"`
	Morphology      string `json:"morphology,omitempty"`
	LexicalEntry    string `json:"lexicalEntry,omitempty"`
}

// OriginalWordEntry represents a deduplicated Hebrew or Greek lexical entry
// aggregated from morphology.sqlite and morphologyLXX.sqlite.
type OriginalWordEntry struct {
	Language        string   `json:"language"` // "hebrew" or "greek"
	Word            string   `json:"word"`
	Lexeme          string   `json:"lexeme"`
	Transliteration string   `json:"transliteration,omitempty"`
	Pronunciation   string   `json:"pronunciation,omitempty"`
	Gloss           string   `json:"gloss,omitempty"`
	Interlinear     string   `json:"interlinear,omitempty"`
	ChineseGloss    string   `json:"chineseGloss,omitempty"`
	LexicalIDs      []string `json:"lexicalIds,omitempty"`
	Morphologies    []string `json:"morphologies,omitempty"`
	Sources         []string `json:"sources,omitempty"` // "MT", "NT", "LXX"
	OccCount        int      `json:"occCount"`
	MatchedAs       string   `json:"matchedAs,omitempty"` // "exact", "normalized", "lexeme", "stem"
}

// OriginalLookupResult is returned by LookupOriginalWord for Hebrew/Greek queries.
type OriginalLookupResult struct {
	Query    string              `json:"query"`
	Cleaned  string              `json:"cleaned"`
	Language string              `json:"language"` // "hebrew" or "greek"
	Prefixes []OriginalPrefix    `json:"prefixes,omitempty"`
	Entries  []OriginalWordEntry `json:"entries"`
	Missing  bool                `json:"missing,omitempty"`
}

// IsHebrewText reports whether s contains any Hebrew script rune.
func IsHebrewText(s string) bool {
	for _, r := range s {
		if r >= 0x0590 && r <= 0x05FF {
			return true
		}
	}
	return false
}

// IsGreekText reports whether s contains any Greek script rune.
func IsGreekText(s string) bool {
	for _, r := range s {
		if (r >= 0x0370 && r <= 0x03FF) || (r >= 0x1F00 && r <= 0x1FFF) {
			return true
		}
	}
	return false
}

// DetectOriginalLanguage returns "hebrew", "greek", or "" based on script runes.
func DetectOriginalLanguage(s string) string {
	if IsHebrewText(s) {
		return "hebrew"
	}
	if IsGreekText(s) {
		return "greek"
	}
	return ""
}

// NormalizeGreekKey strips all polytonic diacritics, lowercases, and folds final sigma (ς -> σ).
func NormalizeGreekKey(s string) string {
	decomp := norm.NFD.String(s)
	var b strings.Builder
	b.Grow(len(decomp))
	for _, r := range decomp {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		r = unicode.ToLower(r)
		if r == 'ς' {
			r = 'σ'
		}
		if (r >= 0x0370 && r <= 0x03FF) || (r >= 0x1F00 && r <= 0x1FFF) {
			if unicode.IsLetter(r) {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

// StripHebrewCantillation removes cantillation marks (te'amim) while keeping Hebrew letters and niqqud.
func StripHebrewCantillation(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r >= 0x0591 && r <= 0x05AF {
			continue
		}
		if r == 0x05C0 || r == 0x05C3 || r == 0x05C6 { // paseq, sof pasuq, nun hafukha
			continue
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

// NormalizeHebrewConsonants extracts only Hebrew consonant letters (U+05D0–U+05EA).
func NormalizeHebrewConsonants(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r >= 0x05D0 && r <= 0x05EA {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func cleanOriginalQuery(raw, lang string) string {
	s := strings.TrimSpace(raw)
	if lang == "hebrew" {
		// Trim non-Hebrew punctuation around the word (keeping letters + niqqud + cantillation).
		s = strings.TrimFunc(s, func(r rune) bool {
			return r < 0x0591 || r > 0x05EA || r == 0x05BE || r == 0x05C0 || r == 0x05C3
		})
	} else {
		s = strings.TrimFunc(s, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.Is(unicode.Mn, r)
		})
	}
	// If multiple space-separated words were highlighted, keep the first token.
	if fields := strings.Fields(s); len(fields) > 0 {
		return fields[0]
	}
	return s
}

func parseLexicalIDs(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == ' '
	})
	out := make([]string, 0, len(parts))
	seen := make(map[string]bool, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out
}

func cleanMorphText(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimRight(s, ",")
	return strings.TrimSpace(s)
}

type origAgg struct {
	lang          string
	word          string // representative surface form (cantillation stripped for Hebrew)
	wordNoCant    string
	lexeme        string
	normWord      string
	normLexeme    string
	translit      string
	pron          string
	gloss         string
	interlinear   string
	chineseGloss  string
	lexicalIDs    []string
	lexicalSeen   map[string]bool
	morphCounts   map[string]int
	sourceSet     map[string]bool
	occCount      int
}

func (a *origAgg) toEntry(matchedAs string) OriginalWordEntry {
	type mc struct {
		m string
		c int
	}
	var mlist []mc
	for m, c := range a.morphCounts {
		mlist = append(mlist, mc{m: m, c: c})
	}
	sort.Slice(mlist, func(i, j int) bool {
		if mlist[i].c != mlist[j].c {
			return mlist[i].c > mlist[j].c
		}
		return mlist[i].m < mlist[j].m
	})
	morphs := make([]string, 0, minInt(len(mlist), 6))
	for i := 0; i < len(mlist) && i < 6; i++ {
		morphs = append(morphs, mlist[i].m)
	}

	sources := make([]string, 0, len(a.sourceSet))
	for _, src := range []string{"MT", "NT", "LXX"} {
		if a.sourceSet[src] {
			sources = append(sources, src)
		}
	}

	return OriginalWordEntry{
		Language:        a.lang,
		Word:            a.word,
		Lexeme:          a.lexeme,
		Transliteration: a.translit,
		Pronunciation:   a.pron,
		Gloss:           a.gloss,
		Interlinear:     a.interlinear,
		ChineseGloss:    a.chineseGloss,
		LexicalIDs:      append([]string(nil), a.lexicalIDs...),
		Morphologies:    morphs,
		Sources:         sources,
		OccCount:        a.occCount,
		MatchedAs:       matchedAs,
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

type originalIndex struct {
	morphPath string
	morphMod  time.Time
	lxxPath   string
	lxxMod    time.Time

	hebByWord   map[string][]*origAgg
	hebByLexeme map[string][]*origAgg
	grkByWord   map[string][]*origAgg
	grkByLexeme map[string][]*origAgg
}

var (
	origIndexMu sync.Mutex
	origIndex   *originalIndex
)

func fileModTime(p string) time.Time {
	if p == "" {
		return time.Time{}
	}
	if st, err := os.Stat(p); err == nil {
		return st.ModTime()
	}
	return time.Time{}
}

func getOriginalIndex(morphPath, lxxPath string) (*originalIndex, error) {
	morphMod := fileModTime(morphPath)
	lxxMod := fileModTime(lxxPath)

	origIndexMu.Lock()
	if origIndex != nil &&
		origIndex.morphPath == morphPath && origIndex.morphMod.Equal(morphMod) &&
		origIndex.lxxPath == lxxPath && origIndex.lxxMod.Equal(lxxMod) {
		idx := origIndex
		origIndexMu.Unlock()
		return idx, nil
	}
	origIndexMu.Unlock()

	idx, err := buildOriginalIndex(morphPath, lxxPath, morphMod, lxxMod)
	if err != nil {
		return nil, err
	}

	origIndexMu.Lock()
	origIndex = idx
	origIndexMu.Unlock()
	return idx, nil
}

func buildOriginalIndex(morphPath, lxxPath string, morphMod, lxxMod time.Time) (*originalIndex, error) {
	idx := &originalIndex{
		morphPath:   morphPath,
		morphMod:    morphMod,
		lxxPath:     lxxPath,
		lxxMod:      lxxMod,
		hebByWord:   make(map[string][]*origAgg, 32000),
		hebByLexeme: make(map[string][]*origAgg, 12000),
		grkByWord:   make(map[string][]*origAgg, 48000),
		grkByLexeme: make(map[string][]*origAgg, 20000),
	}

	type aggKey struct {
		lang       string
		normWord   string
		normLexeme string
	}
	records := make(map[aggKey]*origAgg, 80000)

	addRow := func(lang, src, word, lexeme, translit, pron, gloss, interlinear, chineseGloss, morph, lexicalEntry string) {
		var normW, normL, cleanW string
		if lang == "hebrew" {
			cleanW = StripHebrewCantillation(word)
			normW = NormalizeHebrewConsonants(cleanW)
			normL = NormalizeHebrewConsonants(lexeme)
		} else {
			cleanW = strings.TrimSpace(word)
			normW = NormalizeGreekKey(cleanW)
			normL = NormalizeGreekKey(lexeme)
		}
		if normW == "" && normL == "" {
			return
		}
		if normW == "" {
			normW = normL
		}
		if normL == "" {
			normL = normW
		}
		if cleanW == "" {
			cleanW = strings.TrimSpace(lexeme)
		}

		k := aggKey{lang: lang, normWord: normW, normLexeme: normL}
		rec, ok := records[k]
		if !ok {
			rec = &origAgg{
				lang:        lang,
				word:        cleanW,
				wordNoCant:  cleanW,
				lexeme:      strings.TrimSpace(lexeme),
				normWord:    normW,
				normLexeme:  normL,
				lexicalSeen: make(map[string]bool, 4),
				morphCounts: make(map[string]int, 4),
				sourceSet:   make(map[string]bool, 2),
			}
			records[k] = rec
		}
		rec.occCount++
		rec.sourceSet[src] = true
		if rec.lexeme == "" && strings.TrimSpace(lexeme) != "" {
			rec.lexeme = strings.TrimSpace(lexeme)
		}
		if rec.translit == "" && strings.TrimSpace(translit) != "" {
			rec.translit = strings.TrimSpace(translit)
		}
		if rec.pron == "" && strings.TrimSpace(pron) != "" {
			rec.pron = strings.TrimSpace(pron)
		}
		if rec.gloss == "" && strings.TrimSpace(gloss) != "" {
			rec.gloss = strings.TrimSpace(gloss)
		}
		if rec.interlinear == "" && strings.TrimSpace(interlinear) != "" {
			rec.interlinear = strings.TrimSpace(interlinear)
		}
		if rec.chineseGloss == "" && strings.TrimSpace(chineseGloss) != "" {
			rec.chineseGloss = strings.TrimSpace(chineseGloss)
		}
		for _, id := range parseLexicalIDs(lexicalEntry) {
			if !rec.lexicalSeen[id] {
				rec.lexicalSeen[id] = true
				rec.lexicalIDs = append(rec.lexicalIDs, id)
			}
		}
		if m := cleanMorphText(morph); m != "" {
			rec.morphCounts[m]++
		}
	}

	if morphPath != "" {
		if conn, err := OpenReadOnly(morphPath); err == nil {
			rows, err := conn.Query(`SELECT Book, COALESCE(Word,''), COALESCE(Lexeme,''), COALESCE(Transliteration,''), COALESCE(Pronunciation,''), COALESCE(Gloss,''), COALESCE(Interlinear,''), COALESCE(Morphology,''), COALESCE(LexicalEntry,'') FROM morphology`)
			if err == nil {
				for rows.Next() {
					var book int
					var word, lexeme, translit, pron, gloss, interlinear, morph, lexicalEntry string
					if err := rows.Scan(&book, &word, &lexeme, &translit, &pron, &gloss, &interlinear, &morph, &lexicalEntry); err != nil {
						continue
					}
					if book <= 39 {
						addRow("hebrew", "MT", word, lexeme, translit, pron, gloss, interlinear, "", morph, lexicalEntry)
					} else {
						addRow("greek", "NT", word, lexeme, translit, pron, gloss, interlinear, "", morph, lexicalEntry)
					}
				}
				rows.Close()
			}
		}
	}

	if lxxPath != "" {
		if conn, err := OpenReadOnly(lxxPath); err == nil {
			rows, err := conn.Query(`SELECT COALESCE(Word,''), COALESCE(Lexeme,''), COALESCE(Transliteration,''), COALESCE(Pronunciation,''), COALESCE(Interlinear,''), COALESCE(LiteralTranslation,''), COALESCE(InterlinearChinese,''), COALESCE(Morphology,''), COALESCE(LexicalEntry,'') FROM morphology`)
			if err == nil {
				for rows.Next() {
					var word, lexeme, translit, pron, interlinear, litTrans, zhInter, morph, lexicalEntry string
					if err := rows.Scan(&word, &lexeme, &translit, &pron, &interlinear, &litTrans, &zhInter, &morph, &lexicalEntry); err != nil {
						continue
					}
					gloss := strings.TrimSpace(interlinear)
					if gloss == "" {
						gloss = strings.TrimSpace(litTrans)
					}
					addRow("greek", "LXX", word, lexeme, translit, pron, gloss, interlinear, zhInter, morph, lexicalEntry)
				}
				rows.Close()
			}
		}
	}

	for _, rec := range records {
		if rec.lang == "hebrew" {
			idx.hebByWord[rec.normWord] = append(idx.hebByWord[rec.normWord], rec)
			idx.hebByLexeme[rec.normLexeme] = append(idx.hebByLexeme[rec.normLexeme], rec)
		} else {
			idx.grkByWord[rec.normWord] = append(idx.grkByWord[rec.normWord], rec)
			idx.grkByLexeme[rec.normLexeme] = append(idx.grkByLexeme[rec.normLexeme], rec)
		}
	}

	sortBuckets := func(m map[string][]*origAgg) {
		for _, list := range m {
			if len(list) > 1 {
				sort.Slice(list, func(i, j int) bool {
					return list[i].occCount > list[j].occCount
				})
			}
		}
	}
	sortBuckets(idx.hebByWord)
	sortBuckets(idx.hebByLexeme)
	sortBuckets(idx.grkByWord)
	sortBuckets(idx.grkByLexeme)

	return idx, nil
}

// Common Hebrew inseparable prefixes (single consonant -> grammatical info).
var hebrewPrefixes = map[rune]OriginalPrefix{
	'ו': {Word: "וְ", Lexeme: "וְ", Transliteration: "wə", Gloss: "and", Morphology: "conjunction", LexicalEntry: "H9002"},
	'ה': {Word: "הַ", Lexeme: "הַ", Transliteration: "ha", Gloss: "the", Morphology: "article", LexicalEntry: "H9009"},
	'ב': {Word: "בְּ", Lexeme: "בְּ", Transliteration: "bə", Gloss: "in, with, by", Morphology: "preposition", LexicalEntry: "H9003"},
	'ל': {Word: "לְ", Lexeme: "לְ", Transliteration: "lə", Gloss: "to, for", Morphology: "preposition", LexicalEntry: "H9005"},
	'כ': {Word: "כְּ", Lexeme: "כְּ", Transliteration: "kə", Gloss: "like, as", Morphology: "preposition", LexicalEntry: "H9004"},
	'מ': {Word: "מִ", Lexeme: "מִן", Transliteration: "min", Gloss: "from, out of", Morphology: "preposition", LexicalEntry: "H4480"},
	'ש': {Word: "שֶׁ", Lexeme: "שֶׁ", Transliteration: "še", Gloss: "that, which, who", Morphology: "relative", LexicalEntry: "H7945"},
}

func collectEntries(byWord, byLexeme map[string][]*origAgg, key, exactClean, matchedWordLabel string, maxEntries int) []OriginalWordEntry {
	var out []OriginalWordEntry
	seenLex := make(map[string]bool)

	wordHits := byWord[key]
	if len(wordHits) > 0 {
		// Sort copies so exact diacritic match ranks ahead of normalized matches.
		ordered := append([]*origAgg(nil), wordHits...)
		sort.SliceStable(ordered, func(i, j int) bool {
			ei := exactClean != "" && ordered[i].word == exactClean
			ej := exactClean != "" && ordered[j].word == exactClean
			if ei != ej {
				return ei
			}
			return ordered[i].occCount > ordered[j].occCount
		})
		for _, rec := range ordered {
			if seenLex[rec.normLexeme] {
				continue
			}
			seenLex[rec.normLexeme] = true
			label := matchedWordLabel
			if label == "" {
				if exactClean != "" && rec.word == exactClean {
					label = "exact"
				} else {
					label = "normalized"
				}
			}
			out = append(out, rec.toEntry(label))
			if len(out) >= maxEntries {
				return out
			}
		}
	}

	// Also check lexeme bucket (aggregate all inflected forms sharing this lexeme into one summary if not yet added).
	lexHits := byLexeme[key]
	if len(lexHits) > 0 {
		// Group by normLexeme (usually all share key) and pick the highest-frequency representative.
		bestByLex := make(map[string]*origAgg)
		totalByLex := make(map[string]int)
		for _, rec := range lexHits {
			totalByLex[rec.normLexeme] += rec.occCount
			cur, ok := bestByLex[rec.normLexeme]
			if !ok || rec.occCount > cur.occCount {
				bestByLex[rec.normLexeme] = rec
			}
		}
		for nl, rec := range bestByLex {
			if seenLex[nl] {
				continue
			}
			seenLex[nl] = true
			entry := rec.toEntry("lexeme")
			entry.OccCount = totalByLex[nl]
			out = append(out, entry)
			if len(out) >= maxEntries {
				return out
			}
		}
	}
	return out
}

// WarmOriginalIndex builds the Hebrew/Greek lookup index in the background if not yet cached.
func WarmOriginalIndex(morphPath, lxxPath string) {
	if morphPath == "" && lxxPath == "" {
		return
	}
	go func() {
		_, _ = getOriginalIndex(morphPath, lxxPath)
	}()
}

// LookupOriginalWord resolves a Hebrew or Greek word against morphology.sqlite and morphologyLXX.sqlite.
func LookupOriginalWord(morphPath, lxxPath, rawQuery string) (OriginalLookupResult, error) {
	lang := DetectOriginalLanguage(rawQuery)
	cleaned := cleanOriginalQuery(rawQuery, lang)
	res := OriginalLookupResult{
		Query:    strings.TrimSpace(rawQuery),
		Cleaned:  cleaned,
		Language: lang,
		Entries:  []OriginalWordEntry{},
	}
	if lang == "" || cleaned == "" {
		return res, nil
	}

	hasMorph := morphPath != "" && !fileModTime(morphPath).IsZero()
	hasLXX := lxxPath != "" && !fileModTime(lxxPath).IsZero()
	if !hasMorph && !hasLXX {
		res.Missing = true
		return res, nil
	}

	idx, err := getOriginalIndex(morphPath, lxxPath)
	if err != nil {
		return res, err
	}

	if lang == "greek" {
		key := NormalizeGreekKey(cleaned)
		if key == "" {
			return res, nil
		}
		res.Entries = collectEntries(idx.grkByWord, idx.grkByLexeme, key, cleaned, "", 8)
		return res, nil
	}

	// Hebrew lookup
	exactClean := StripHebrewCantillation(cleaned)
	key := NormalizeHebrewConsonants(exactClean)
	if key == "" {
		return res, nil
	}

	// 1. Direct match (inflected word or lexeme)
	res.Entries = collectEntries(idx.hebByWord, idx.hebByLexeme, key, exactClean, "", 8)
	if len(res.Entries) > 0 {
		return res, nil
	}

	// 2. Peel 1 Hebrew inseparable prefix (e.g., בְּאֵידְכֶם -> בְּ + אֵידְכֶם)
	runes := []rune(key)
	if len(runes) >= 3 {
		if pref, ok := hebrewPrefixes[runes[0]]; ok {
			stem := string(runes[1:])
			entries := collectEntries(idx.hebByWord, idx.hebByLexeme, stem, "", "stem", 8)
			if len(entries) > 0 {
				res.Prefixes = []OriginalPrefix{pref}
				res.Entries = entries
				return res, nil
			}
		}
	}

	// 3. Peel 2 Hebrew inseparable prefixes (e.g., וּבְאֵידְכֶם -> וְ + בְּ + אֵידְכֶם)
	if len(runes) >= 4 {
		p1, ok1 := hebrewPrefixes[runes[0]]
		p2, ok2 := hebrewPrefixes[runes[1]]
		if ok1 && ok2 {
			stem := string(runes[2:])
			entries := collectEntries(idx.hebByWord, idx.hebByLexeme, stem, "", "stem", 8)
			if len(entries) > 0 {
				res.Prefixes = []OriginalPrefix{p1, p2}
				res.Entries = entries
				return res, nil
			}
		}
	}

	return res, nil
}
