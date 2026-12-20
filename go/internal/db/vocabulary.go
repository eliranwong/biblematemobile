package db

import (
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// ScopeVocabulary is the word list the web chapter and book indexes show:
// frequent and rare original-language lemmas, plus the tagged translation words.
type ScopeVocabulary struct {
	Top             []VocabLemma `json:"top"`
	Rare            []VocabLemma `json:"rare"`
	Version         string       `json:"version"`
	Matched         bool         `json:"matched"`
	TranslationTop  []TransWord  `json:"translation_top"`
	TranslationAll  []TransWord  `json:"translation_all"`
	TranslationRare []TransWord  `json:"translation_rare"`
}

type VocabLemma struct {
	Entry     string `json:"entry"`
	Lexeme    string `json:"lexeme"`
	Gloss     string `json:"gloss"`
	Count     int    `json:"count"`
	RareCount int    `json:"rare_count,omitempty"`
}

type TransWord struct {
	Word      string   `json:"word"`
	Count     int      `json:"count"`
	Verses    []string `json:"verses"`
	Lemmas    []string `json:"lemmas"`
	RareCount int      `json:"rare_count,omitempty"`
	Stopword  bool     `json:"stopword"`
	firstChap int
}

type transAcc struct {
	TransWord
	seenVerse map[string]bool
	seenLemma map[string]bool
	entries   map[string]bool
}

var originalLanguageBibles = map[string]bool{
	"AHGB": true, "AHGB-Int": true, "AHGB-Par": true, "AHGB-Dis": true, "AHGB-Lin": true,
	"ORB": true, "OLB": true, "OPB": true, "OIB": true, "ODB": true,
	"OHGB": true, "OHGBi": true, "LXX": true, "LXX1": true, "LXX1i": true, "LXX2": true, "LXX2i": true,
	"ARLXX": true, "ARLXX-a": true, "ARLXX-Int": true, "ARLXX-Int-a": true, "ARLXX-Par": true, "ARLXX-Par-a": true,
}

var nonTranslationCols = map[string]bool{
	"WordID": true, "ClauseID": true, "Book": true, "Chapter": true, "Verse": true, "Word": true,
	"LexicalEntry": true, "MorphologyCode": true, "Morphology": true, "Lexeme": true,
	"Transliteration": true, "Pronunciation": true, "Interlinear": true, "Translation": true, "Gloss": true,
	"BDBE": true, "BDBEContextSpecific": true, "CHALOT": true, "CHALOTContextSpecific": true,
	"HALOT": true, "HALOTContextSpecific": true, "BDAG": true, "BDAGContextSpecific": true,
	"LSJ": true, "LSJContextSpecific": true, "eStrong": true, "eStrongContextSpecific": true,
}

var commonStopwords = map[string]bool{
	"the": true, "a": true, "an": true, "and": true, "or": true, "but": true, "of": true, "in": true,
	"on": true, "at": true, "to": true, "for": true, "from": true, "by": true, "with": true, "as": true,
	"is": true, "are": true, "was": true, "were": true, "be": true, "been": true, "being": true,
	"he": true, "she": true, "it": true, "they": true, "them": true, "his": true, "her": true, "its": true,
	"their": true, "this": true, "that": true, "these": true, "those": true, "who": true, "whom": true,
	"which": true, "not": true, "no": true, "so": true, "if": true, "then": true, "when": true, "all": true,
	"into": true, "unto": true, "upon": true, "out": true, "up": true, "over": true, "have": true, "has": true,
	"had": true, "do": true, "does": true, "did": true, "will": true, "shall": true, "would": true,
	"should": true, "may": true, "might": true, "can": true, "could": true, "i": true, "you": true,
	"we": true, "us": true, "my": true, "your": true, "our": true, "me": true, "him": true, "there": true,
	"的": true, "了": true, "和": true, "與": true, "在": true, "是": true, "有": true, "也": true, "都": true,
	"就": true, "而": true, "及": true, "以": true, "於": true, "于": true, "為": true, "为": true, "之": true,
	"其": true, "這": true, "这": true, "那": true, "他": true, "她": true, "它": true, "們": true, "们": true,
	"我": true, "你": true, "不": true, "沒": true, "没": true, "把": true, "被": true, "從": true, "从": true,
	"向": true, "對": true, "对": true, "給": true, "给": true, "到": true, "著": true, "着": true,
}

const punctStrip = ".,;:!?'\"()[]{}「」『』《》〈〉、。，；：！？（）【】“”‘’—–- \t\n\r"

// FetchScopeVocabulary loads word lists for one chapter, or a whole book when chapter is 0.
func FetchScopeVocabulary(morphDB, taggedDB, bible, uiLanguage string, book, chapter int, source string) ScopeVocabulary {
	out := ScopeVocabulary{
		Top: []VocabLemma{}, Rare: []VocabLemma{},
		TranslationTop: []TransWord{}, TranslationAll: []TransWord{}, TranslationRare: []TransWord{},
	}
	out.Top, out.Rare = fetchOriginalVocabulary(morphDB, book, chapter, source)
	if originalLanguageBibles[bible] {
		return out
	}
	out.Version, out.Matched, out.TranslationTop, out.TranslationAll, out.TranslationRare =
		fetchTranslationVocabulary(taggedDB, bible, uiLanguage, book, chapter)
	return out
}

func fetchOriginalVocabulary(morphDB string, book, chapter int, source string) (top, rare []VocabLemma) {
	top, rare = []VocabLemma{}, []VocabLemma{}
	conn, err := OpenReadOnly(morphDB)
	if err != nil {
		return top, rare
	}
	cols := morphologyColumns(conn)
	gloss := "''"
	switch {
	case cols["Gloss"]:
		gloss = "COALESCE(Gloss,'')"
	case cols["LiteralTranslation"]:
		gloss = "COALESCE(LiteralTranslation,'')"
	case cols["Interlinear"]:
		gloss = "COALESCE(Interlinear,'')"
	}
	where := "WHERE Book=? AND LexicalEntry != ''"
	args := []any{book}
	limit := 20
	if chapter > 0 {
		where = "WHERE Book=? AND Chapter=? AND LexicalEntry != ''"
		args = []any{book, chapter}
		limit = 15
	}
	if source != "" && cols["Source"] {
		where += " AND Source=?"
		args = append(args, source)
	}
	rows, err := conn.Query(`SELECT LexicalEntry, COALESCE(Lexeme,''), `+gloss+`, COUNT(*) FROM morphology `+where+` GROUP BY LexicalEntry ORDER BY COUNT(*) DESC`, args...)
	if err != nil {
		return top, rare
	}
	var all []VocabLemma
	for rows.Next() {
		var item VocabLemma
		if err := rows.Scan(&item.Entry, &item.Lexeme, &item.Gloss, &item.Count); err != nil {
			continue
		}
		all = append(all, item)
	}
	_ = rows.Close()
	if len(all) == 0 {
		return top, rare
	}
	if len(all) > limit {
		top = append(top, all[:limit]...)
	} else {
		top = append(top, all...)
	}
	entries := make([]string, len(all))
	for i, item := range all {
		entries[i] = item.Entry
	}
	rareMap := rareEntryCounts(conn, entries, source, cols["Source"])
	for _, item := range all {
		if n, ok := rareMap[item.Entry]; ok {
			item.RareCount = n
			rare = append(rare, item)
		}
	}
	return top, rare
}

func fetchTranslationVocabulary(taggedDB, bible, uiLanguage string, book, chapter int) (version string, matched bool, filtered, unfiltered, rare []TransWord) {
	filtered, unfiltered, rare = []TransWord{}, []TransWord{}, []TransWord{}
	conn, err := OpenReadOnly(taggedDB)
	if err != nil {
		return "", false, filtered, unfiltered, rare
	}
	cols := translationColumns(conn)
	fallback := "NET"
	if uiLanguage == "tc" {
		fallback = "CUV"
	} else if uiLanguage == "sc" {
		fallback = "CUVs"
	}
	if cols[bible] {
		version, matched = bible, true
	} else if cols[fallback] {
		version = fallback
	} else {
		return "", false, filtered, unfiltered, rare
	}
	ident, ok := quoteIdent(version)
	if !ok {
		return "", false, filtered, unfiltered, rare
	}

	where := fmt.Sprintf(`WHERE Book=? AND %s != ""`, ident)
	args := []any{book}
	if chapter > 0 {
		where = fmt.Sprintf(`WHERE Book=? AND Chapter=? AND %s != ""`, ident)
		args = []any{book, chapter}
	}
	rows, err := conn.Query(
		fmt.Sprintf(`SELECT Chapter, Verse, COALESCE(LexicalEntry,''), COALESCE(Lexeme,''), COALESCE(Gloss,''), COALESCE(%s,'') FROM morphology %s ORDER BY WordID`, ident, where),
		args...,
	)
	if err != nil {
		return version, matched, filtered, unfiltered, rare
	}
	grouped := map[string]*transAcc{}
	var order []string
	for rows.Next() {
		var chap, verse int
		var entry, lexeme, gloss, raw string
		if err := rows.Scan(&chap, &verse, &entry, &lexeme, &gloss, &raw); err != nil {
			continue
		}
		cleaned := strings.Trim(raw, punctStrip)
		if cleaned == "" {
			continue
		}
		key := cleaned
		if isASCII(cleaned) {
			key = strings.ToLower(cleaned)
		}
		item := grouped[key]
		if item == nil {
			item = &transAcc{
				TransWord: TransWord{Word: cleaned, Stopword: commonStopwords[key], firstChap: chap},
				seenVerse: map[string]bool{},
				seenLemma: map[string]bool{},
				entries:   map[string]bool{},
			}
			grouped[key] = item
			order = append(order, key)
		}
		item.Count++
		ref := fmt.Sprint(verse)
		if chapter <= 0 {
			ref = fmt.Sprintf("%d:%d", chap, verse)
		}
		if !item.seenVerse[ref] {
			item.seenVerse[ref] = true
			item.Verses = append(item.Verses, ref)
		}
		if lexeme != "" {
			label := lexeme
			if gloss != "" {
				label = lexeme + " (" + gloss + ")"
			}
			if !item.seenLemma[label] {
				item.seenLemma[label] = true
				item.Lemmas = append(item.Lemmas, label)
			}
		}
		if entry != "" {
			item.entries[entry] = true
		}
	}
	_ = rows.Close()
	if len(order) == 0 {
		return version, matched, filtered, unfiltered, rare
	}

	var entries []string
	seenEntry := map[string]bool{}
	for _, key := range order {
		for entry := range grouped[key].entries {
			if !seenEntry[entry] {
				seenEntry[entry] = true
				entries = append(entries, entry)
			}
		}
	}
	rareMap := rareEntryCounts(conn, entries, "", false)
	for _, key := range order {
		item := grouped[key]
		for entry := range item.entries {
			n, ok := rareMap[entry]
			if !ok {
				continue
			}
			if item.RareCount == 0 || n < item.RareCount {
				item.RareCount = n
			}
		}
	}

	items := make([]TransWord, 0, len(order))
	for _, key := range order {
		items = append(items, grouped[key].TransWord)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count != items[j].Count {
			return items[i].Count > items[j].Count
		}
		return items[i].firstChap < items[j].firstChap
	})
	for _, item := range items {
		if len(unfiltered) < 20 {
			unfiltered = append(unfiltered, item)
		}
		if !item.Stopword && len(filtered) < 20 {
			filtered = append(filtered, item)
		}
	}
	var rareItems []TransWord
	var rareAny []TransWord
	for _, item := range items {
		if item.RareCount <= 0 {
			continue
		}
		rareAny = append(rareAny, item)
		if !item.Stopword {
			rareItems = append(rareItems, item)
		}
	}
	if len(rareItems) == 0 {
		rareItems = rareAny
	}
	sort.Slice(rareItems, func(i, j int) bool {
		if rareItems[i].RareCount != rareItems[j].RareCount {
			return rareItems[i].RareCount < rareItems[j].RareCount
		}
		if rareItems[i].Count != rareItems[j].Count {
			return rareItems[i].Count > rareItems[j].Count
		}
		return rareItems[i].firstChap < rareItems[j].firstChap
	})
	return version, matched, filtered, unfiltered, rareItems
}

func translationColumns(conn *sql.DB) map[string]bool {
	cols := map[string]bool{}
	info, err := conn.Query(`PRAGMA table_info(morphology)`)
	if err != nil {
		return cols
	}
	defer info.Close()
	for info.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt any
		if err := info.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil && !nonTranslationCols[name] {
			cols[name] = true
		}
	}
	return cols
}

func morphologyColumns(conn *sql.DB) map[string]bool {
	out := map[string]bool{}
	rows, err := conn.Query(`PRAGMA table_info(morphology)`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt any
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil {
			out[name] = true
		}
	}
	return out
}

func rareEntryCounts(conn *sql.DB, entries []string, source string, hasSource bool) map[string]int {
	out := map[string]int{}
	if len(entries) == 0 {
		return out
	}
	args := make([]any, len(entries))
	for i, e := range entries {
		args[i] = e
	}
	where := fmt.Sprintf(`LexicalEntry IN (%s)`, strings.TrimRight(strings.Repeat("?,", len(entries)), ","))
	if source != "" && hasSource {
		where += ` AND Source=?`
		args = append(args, source)
	}
	rows, err := conn.Query(
		fmt.Sprintf(`SELECT LexicalEntry, COUNT(*) FROM morphology WHERE %s GROUP BY LexicalEntry HAVING COUNT(*) <= 3`, where),
		args...,
	)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var entry string
		var n int
		if err := rows.Scan(&entry, &n); err == nil {
			out[entry] = n
		}
	}
	return out
}

func isASCII(s string) bool {
	for _, r := range s {
		if r > unicode.MaxASCII {
			return false
		}
	}
	return true
}

func quoteIdent(name string) (string, bool) {
	if name == "" {
		return "", false
	}
	for _, r := range name {
		if !((r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_') {
			return "", false
		}
	}
	return `"` + name + `"`, true
}
