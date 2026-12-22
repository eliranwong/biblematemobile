package db

import (
	"database/sql"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unicode"

	"BibleMateMobile/internal/parser"
)

type smartVerseDoc struct {
	book    int
	chapter int
	verse   int
	length  int
}

type smartPosting struct {
	docIdx int
	tf     int
}

type smartBibleIndex struct {
	docs      []smartVerseDoc
	postings  map[string][]smartPosting
	avgDocLen float64
}

const smartBibleMax = 3

var (
	smartBibleMu    sync.RWMutex
	smartBibleCache = map[string]*smartBibleIndex{}
	smartBibleOrder []string
)

// ClearSmartSearchCaches releases cached BM25 Bible indexes.
func ClearSmartSearchCaches() {
	smartBibleMu.Lock()
	smartBibleCache = map[string]*smartBibleIndex{}
	smartBibleOrder = nil
	smartBibleMu.Unlock()
}

func touchSmartOrderLocked(key string) {
	for i, k := range smartBibleOrder {
		if k == key {
			smartBibleOrder = append(smartBibleOrder[:i], smartBibleOrder[i+1:]...)
			break
		}
	}
	smartBibleOrder = append(smartBibleOrder, key)
	for len(smartBibleOrder) > smartBibleMax {
		evict := smartBibleOrder[0]
		smartBibleOrder = smartBibleOrder[1:]
		delete(smartBibleCache, evict)
	}
}

var englishStopWords = map[string]bool{
	"a": true, "an": true, "and": true, "are": true, "as": true, "at": true,
	"be": true, "but": true, "by": true, "for": true, "from": true, "had": true,
	"has": true, "have": true, "he": true, "her": true, "him": true, "his": true,
	"i": true, "in": true, "into": true, "is": true, "it": true, "its": true,
	"me": true, "my": true, "not": true, "of": true, "on": true, "or": true,
	"our": true, "she": true, "so": true, "that": true, "the": true, "their": true,
	"them": true, "then": true, "there": true, "these": true, "they": true, "this": true,
	"to": true, "unto": true, "us": true, "was": true, "we": true, "were": true,
	"what": true, "when": true, "which": true, "who": true, "will": true, "with": true,
	"ye": true, "you": true, "your": true,
}

func tokenizeSmartText(s string) []string {
	var tokens []string
	var buf strings.Builder
	var hanRunes []rune

	flushLatin := func() {
		if buf.Len() == 0 {
			return
		}
		tokens = append(tokens, buf.String())
		buf.Reset()
	}
	flushHan := func() {
		if len(hanRunes) == 0 {
			return
		}
		for i, r := range hanRunes {
			tokens = append(tokens, string(r))
			if i+1 < len(hanRunes) {
				tokens = append(tokens, string(hanRunes[i:i+2]))
			}
		}
		hanRunes = hanRunes[:0]
	}

	for _, r := range strings.ToLower(s) {
		if unicode.Is(unicode.Han, r) {
			flushLatin()
			hanRunes = append(hanRunes, r)
			continue
		}
		flushHan()
		r = foldLatinDiacritic(r)
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			buf.WriteRune(r)
		} else {
			flushLatin()
		}
	}
	flushLatin()
	flushHan()
	return tokens
}

func loadSmartBibleIndex(bibleDBPath string) *smartBibleIndex {
	if bibleDBPath == "" {
		return nil
	}
	smartBibleMu.RLock()
	if idx, ok := smartBibleCache[bibleDBPath]; ok {
		smartBibleMu.RUnlock()
		return idx
	}
	smartBibleMu.RUnlock()

	conn, err := OpenReadOnly(bibleDBPath)
	if err != nil {
		return nil
	}
	rows, err := conn.Query(`SELECT Book, Chapter, Verse, Scripture FROM Verses ORDER BY Book, Chapter, Verse`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	idx := &smartBibleIndex{
		postings: make(map[string][]smartPosting, 16384),
	}
	var totalLen int64
	for rows.Next() {
		var b, c, v int
		var raw string
		if rows.Scan(&b, &c, &v, &raw) != nil {
			continue
		}
		plain := parser.StripHTML(raw)
		toks := tokenizeSmartText(plain)
		docIdx := len(idx.docs)
		idx.docs = append(idx.docs, smartVerseDoc{book: b, chapter: c, verse: v, length: len(toks)})
		totalLen += int64(len(toks))

		tfMap := make(map[string]int, len(toks))
		for _, tok := range toks {
			tfMap[tok]++
		}
		for tok, tf := range tfMap {
			idx.postings[tok] = append(idx.postings[tok], smartPosting{docIdx: docIdx, tf: tf})
		}
	}
	if len(idx.docs) > 0 {
		idx.avgDocLen = float64(totalLen) / float64(len(idx.docs))
	}

	smartBibleMu.Lock()
	smartBibleCache[bibleDBPath] = idx
	touchSmartOrderLocked(bibleDBPath)
	smartBibleMu.Unlock()
	return idx
}

type smartTermGroup struct {
	terms map[string]float64 // term -> weight (1.0 exact, 0.85 lemma/inflection, 0.45 synonym)
}

func addRegularInflections(lemma string, add func(string, float64), weight float64) {
	if len(lemma) < 3 {
		return
	}
	// Simple regular plural / verb / comparative inflections
	add(lemma+"s", weight)
	if strings.HasSuffix(lemma, "s") || strings.HasSuffix(lemma, "x") || strings.HasSuffix(lemma, "z") ||
		strings.HasSuffix(lemma, "ch") || strings.HasSuffix(lemma, "sh") {
		add(lemma+"es", weight)
	}
	if strings.HasSuffix(lemma, "y") && len(lemma) > 3 {
		stem := lemma[:len(lemma)-1]
		add(stem+"ies", weight)
		add(stem+"ied", weight)
	}
	if strings.HasSuffix(lemma, "e") {
		add(lemma+"d", weight)
		add(lemma[:len(lemma)-1]+"ing", weight)
		add(lemma+"r", weight)
		add(lemma+"st", weight)
	} else {
		add(lemma+"ed", weight)
		add(lemma+"ing", weight)
		add(lemma+"eth", weight) // KJV
	}
}

func buildSmartQueryGroups(englishDBPath, query string) []smartTermGroup {
	rawToks := tokenizeSmartText(query)
	if len(rawToks) == 0 {
		return nil
	}

	// Keep non-stop-word tokens; if all are stop words, keep them all.
	var kept []string
	for _, t := range rawToks {
		if !englishStopWords[t] {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		kept = rawToks
	}

	// Deduplicate query tokens preserving order.
	seenQ := map[string]bool{}
	var uniqueToks []string
	for _, t := range kept {
		if !seenQ[t] {
			seenQ[t] = true
			uniqueToks = append(uniqueToks, t)
		}
	}

	var connRO *sql.DB
	var zhConnRO *sql.DB
	if englishDBPath != "" {
		if _, err := os.Stat(englishDBPath); err == nil {
			if c, err := OpenReadOnly(englishDBPath); err == nil {
				connRO = c
			}
		}
		zhPath := filepath.Join(filepath.Dir(englishDBPath), "chinese.sqlite")
		if _, err := os.Stat(zhPath); err == nil {
			if c, err := OpenReadOnly(zhPath); err == nil {
				zhConnRO = c
			}
		}
	}

	groups := make([]smartTermGroup, 0, len(uniqueToks))
	for _, tok := range uniqueToks {
		g := smartTermGroup{terms: map[string]float64{tok: 1.0}}
		add := func(term string, w float64) {
			term = strings.ToLower(strings.TrimSpace(term))
			if term == "" || englishStopWords[term] {
				return
			}
			if cur, ok := g.terms[term]; !ok || w > cur {
				g.terms[term] = w
			}
		}

		if hasHanRune(tok) {
			// Include TC/SC biblical name variants when searching Chinese names.
			if englishDBPath != "" && len([]rune(tok)) >= 2 {
				for _, bn := range LookupBibleNamesByChinese(englishDBPath, tok) {
					for _, alt := range []string{bn.NameTC, bn.NameSC} {
						for _, t := range tokenizeSmartText(alt) {
							add(t, 0.90)
						}
					}
				}
			}
			// Bridge Traditional/Simplified variants and expand MOEDict synonyms from chinese.sqlite.
			if zhConnRO != nil && len([]rune(tok)) >= 2 {
				expandChineseMoedictTerms(zhConnRO, tok, add)
			}
			groups = append(groups, g)
			continue
		}

		// Collect candidate base lemmas (archaic + morphy + WordNet morph_exc)
		cands := []string{tok}
		addCand := func(lem, _ string) {
			lem = strings.ToLower(strings.TrimSpace(lem))
			if lem != "" {
				cands = append(cands, lem)
			}
		}
		appendArchaicCandidates(tok, addCand)
		appendMorphyCandidates(tok, addCand)
		if connRO != nil {
			if rows, err := connRO.Query(`SELECT lemma FROM morph_exc WHERE inflected = ? LIMIT 4`, tok); err == nil {
				for rows.Next() {
					var l string
					if rows.Scan(&l) == nil && l != "" {
						cands = append(cands, strings.ToLower(l))
					}
				}
				rows.Close()
			}
		}

		seenC := map[string]bool{}
		for _, c := range cands {
			if seenC[c] {
				continue
			}
			seenC[c] = true
			if c != tok {
				add(c, 0.85)
			}
			addRegularInflections(c, add, 0.82)

			if connRO == nil {
				continue
			}
			// Reverse lookup: irregular inflections of this lemma (e.g. weep -> wept)
			if rows, err := connRO.Query(`SELECT inflected FROM morph_exc WHERE lemma = ? LIMIT 8`, c); err == nil {
				for rows.Next() {
					var inf string
					if rows.Scan(&inf) == nil && inf != "" && !strings.Contains(inf, " ") {
						add(inf, 0.85)
					}
				}
				rows.Close()
			}

			// WordNet synonyms (top 2 senses, single-word synonyms only)
			var entryID int64
			if err := connRO.QueryRow(`SELECT id FROM entries WHERE lemma_lower = ? LIMIT 1`, c).Scan(&entryID); err == nil {
				if sRows, sErr := connRO.Query(`
					SELECT sy.synonyms
					FROM senses se
					JOIN synsets sy ON sy.id = se.synset_id
					WHERE se.entry_id = ?
					ORDER BY se.sense_order
					LIMIT 2
				`, entryID); sErr == nil {
					for sRows.Next() {
						var synJSON string
						if sRows.Scan(&synJSON) != nil || synJSON == "" {
							continue
						}
						var syns []string
						if json.Unmarshal([]byte(synJSON), &syns) == nil {
							for _, syn := range syns {
								sLow := strings.ToLower(strings.TrimSpace(syn))
								if sLow != "" && sLow != c && !strings.Contains(sLow, " ") {
									add(sLow, 0.45)
									addRegularInflections(sLow, add, 0.40)
								}
							}
						}
					}
					sRows.Close()
				}
			}
		}

		groups = append(groups, g)
	}
	return groups
}

func expandChineseMoedictTerms(zhConn *sql.DB, tok string, add func(string, float64)) {
	rows, err := zhConn.Query(
		`SELECT trad, simp, defs FROM moedict WHERE trad = ? OR simp = ? ORDER BY id LIMIT 3`,
		tok, tok,
	)
	if err != nil {
		return
	}
	var synQueue []string
	seenSyn := map[string]bool{}
	for rows.Next() {
		var trad, simp, defsJSON string
		if rows.Scan(&trad, &simp, &defsJSON) != nil {
			continue
		}
		for _, variant := range []string{cleanChineseQuery(trad), cleanChineseQuery(simp)} {
			if variant != "" && variant != tok && len([]rune(variant)) == len([]rune(tok)) {
				add(variant, 0.90)
			}
		}
		var defs []ChineseMoedictDef
		if json.Unmarshal([]byte(defsJSON), &defs) != nil {
			continue
		}
		for _, d := range defs {
			for _, syn := range d.Synonyms {
				s := cleanChineseQuery(syn)
				nr := len([]rune(s))
				if nr < 2 || nr > 4 || s == tok || seenSyn[s] {
					continue
				}
				seenSyn[s] = true
				synQueue = append(synQueue, s)
				if len(synQueue) >= 8 {
					break
				}
			}
			if len(synQueue) >= 8 {
				break
			}
		}
	}
	rows.Close()

	for _, syn := range synQueue {
		addSyn := func(w string) {
			rs := []rune(w)
			if len(rs) == 2 {
				add(w, 0.45)
			} else if len(rs) > 2 {
				for i := 0; i+2 <= len(rs); i++ {
					add(string(rs[i:i+2]), 0.40)
				}
			}
		}
		addSyn(syn)
		// Also map each synonym to its Simplified/Traditional counterpart.
		var t2, s2 string
		if err := zhConn.QueryRow(
			`SELECT trad, simp FROM moedict WHERE trad = ? OR simp = ? ORDER BY id LIMIT 1`,
			syn, syn,
		).Scan(&t2, &s2); err == nil {
			if c := cleanChineseQuery(t2); c != "" && c != syn {
				addSyn(c)
			}
			if c := cleanChineseQuery(s2); c != "" && c != syn {
				addSyn(c)
			}
		}
	}
}

// SmartExpansionGroup reports how a query term was expanded for Smart Search.
type SmartExpansionGroup struct {
	Term       string   `json:"term"`
	Expansions []string `json:"expansions"`
}

// SmartSearchMeta carries highlight terms and expansion groups back to the UI.
type SmartSearchMeta struct {
	ExactTerms    []string              `json:"exact_terms,omitempty"`
	ExpandedTerms []string              `json:"expanded_terms,omitempty"`
	Groups        []SmartExpansionGroup `json:"groups,omitempty"`
}

var commonOriginalTerms = map[string]string{
	"chesed":   "H2617",
	"hesed":    "H2617",
	"shalom":   "H7965",
	"ruach":    "H7307",
	"elohim":   "H430",
	"yhwh":     "H3068",
	"yahweh":   "H3068",
	"torah":    "H8451",
	"berith":   "H1285",
	"kabod":    "H3519",
	"kadosh":   "H6918",
	"tsedeq":   "H6664",
	"agape":    "G26",
	"logos":    "G3056",
	"charis":   "G5485",
	"pistis":   "G4102",
	"pneuma":   "G4151",
	"ekklesia": "G1577",
	"metanoia": "G3341",
	"sozo":     "G4982",
	"soteria":  "G4991",
	"dikaios":  "G1342",
	"euangelion": "G2098",
	"parakletos": "G3875",
	"kyrios":   "G2962",
	"christos": "G5547",
}

func isHebrewOrGreekRune(r rune) bool {
	return unicode.Is(unicode.Hebrew, r) || unicode.Is(unicode.Greek, r)
}

func hasOrigScript(s string) bool {
	for _, r := range s {
		if isHebrewOrGreekRune(r) {
			return true
		}
	}
	return false
}

func isStrongToken(s string) bool {
	if len(s) < 2 || len(s) > 6 {
		return false
	}
	c := s[0]
	if c != 'h' && c != 'g' && c != 'H' && c != 'G' {
		return false
	}
	for i := 1; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func lookupOriginalMorphVerses(englishDBPath, tok string) (label string, coords [][3]int) {
	if englishDBPath == "" {
		return "", nil
	}
	dataDir := filepath.Dir(filepath.Dir(englishDBPath))
	morphDB := filepath.Join(dataDir, "morphology.sqlite")
	if _, err := os.Stat(morphDB); err != nil {
		return "", nil
	}
	low := strings.ToLower(strings.TrimSpace(tok))
	strong := ""
	if code, ok := commonOriginalTerms[low]; ok {
		strong = code
	} else if isStrongToken(low) {
		strong = strings.ToUpper(low)
	}
	isOrig := hasOrigScript(tok)
	if strong == "" && !isOrig {
		return "", nil
	}

	conn, err := OpenReadOnly(morphDB)
	if err != nil {
		return "", nil
	}
	var rows *sql.Rows
	if strong != "" {
		label = strong
		rows, err = conn.Query(
			`SELECT DISTINCT Book, Chapter, Verse FROM morphology WHERE LexicalEntry LIKE ? LIMIT 500`,
			"%"+strong+",%",
		)
	} else {
		label = tok
		rows, err = conn.Query(
			`SELECT DISTINCT Book, Chapter, Verse FROM morphology WHERE Lexeme = ? OR Word = ? LIMIT 500`,
			tok, tok,
		)
	}
	if err != nil {
		return "", nil
	}
	defer rows.Close()
	for rows.Next() {
		var b, c, v int
		if rows.Scan(&b, &c, &v) == nil && b > 0 && c > 0 && v > 0 {
			coords = append(coords, [3]int{b, c, v})
		}
	}
	return label, coords
}

// SearchBibleSmart performs offline BM25 + WordNet/MOEDict lemma/synonym search
// over a Bible SQLite database, returning the top-K most relevant verse references.
func SearchBibleSmart(bibleDBPath, englishDBPath, query string, topK int, bookFilter []int) []parser.VerseRef {
	refs, _ := SearchBibleSmartWithMeta(bibleDBPath, englishDBPath, query, topK, bookFilter)
	return refs
}

// SearchBibleSmartWithMeta performs offline Smart Search and also returns the
// exact/expanded highlight terms and per-term expansion groups (supporting -term exclusions).
func SearchBibleSmartWithMeta(bibleDBPath, englishDBPath, query string, topK int, bookFilter []int) ([]parser.VerseRef, SmartSearchMeta) {
	var meta SmartSearchMeta
	query = strings.TrimSpace(query)
	if query == "" || bibleDBPath == "" {
		return nil, meta
	}
	if topK <= 0 {
		topK = 20
	}
	idx := loadSmartBibleIndex(bibleDBPath)
	if idx == nil || len(idx.docs) == 0 {
		return nil, meta
	}

	// Parse -term exclusions (e.g. "Jesus weep -cry")
	excluded := map[string]bool{}
	var cleanParts []string
	for _, field := range strings.Fields(query) {
		if strings.HasPrefix(field, "-") && len(field) > 1 {
			ex := strings.ToLower(strings.TrimPrefix(field, "-"))
			excluded[ex] = true
		} else {
			cleanParts = append(cleanParts, field)
		}
	}
	cleanQuery := strings.Join(cleanParts, " ")
	if cleanQuery == "" {
		return nil, meta
	}

	groups := buildSmartQueryGroups(englishDBPath, cleanQuery)
	if len(groups) == 0 {
		return nil, meta
	}

	// Build verse coordinate lookup for original-language morphology hits
	coordToDoc := map[[3]int]int{}
	for i, d := range idx.docs {
		coordToDoc[[3]int{d.book, d.chapter, d.verse}] = i
	}

	var allowedBooks map[int]bool
	if len(bookFilter) > 0 {
		allowedBooks = make(map[int]bool, len(bookFilter))
		for _, b := range bookFilter {
			allowedBooks[b] = true
		}
	}

	const k1 = 1.5
	const bParam = 0.75
	N := float64(len(idx.docs))
	avgDL := idx.avgDocLen
	if avgDL <= 0 {
		avgDL = 20
	}

	docScore := make(map[int]float64, 512)
	docConcepts := make(map[int]int, 512)
	seenExact := map[string]bool{}
	seenExp := map[string]bool{}

	for _, g := range groups {
		// Identify original exact token (weight == 1.0)
		exactTok := ""
		for t, w := range g.terms {
			if w >= 1.0 {
				exactTok = t
				if !seenExact[t] {
					seenExact[t] = true
					meta.ExactTerms = append(meta.ExactTerms, t)
				}
				break
			}
		}

		// Record active expansions that exist in this Bible's index
		var expList []string
		for t, w := range g.terms {
			if w >= 1.0 || excluded[t] {
				continue
			}
			if len(idx.postings[t]) > 0 {
				expList = append(expList, t)
			}
		}
		sort.Slice(expList, func(i, j int) bool {
			wi, wj := g.terms[expList[i]], g.terms[expList[j]]
			if wi != wj {
				return wi > wj
			}
			return expList[i] < expList[j]
		})
		if len(expList) > 6 {
			expList = expList[:6]
		}

		// Original-language morphology boost (chesed/agape/H2617/G26/Hebrew/Greek)
		origLabel, origCoords := lookupOriginalMorphVerses(englishDBPath, exactTok)
		if origLabel != "" && len(origCoords) > 0 && !excluded[strings.ToLower(origLabel)] {
			expList = append([]string{origLabel}, expList...)
		}

		if exactTok != "" && len(expList) > 0 {
			meta.Groups = append(meta.Groups, SmartExpansionGroup{Term: exactTok, Expansions: expList})
			for _, e := range expList {
				if !seenExp[e] && !seenExact[e] && !isStrongToken(e) {
					seenExp[e] = true
					meta.ExpandedTerms = append(meta.ExpandedTerms, e)
				}
			}
		}

		// Best BM25 contribution for this concept per verse (avoids synonym inflation).
		groupBest := make(map[int]float64, 128)
		for term, weight := range g.terms {
			if excluded[term] {
				continue
			}
			postings := idx.postings[term]
			if len(postings) == 0 {
				continue
			}
			df := float64(len(postings))
			idf := math.Log((N-df+0.5)/(df+0.5) + 1.0)
			if idf <= 0 {
				continue
			}
			for _, p := range postings {
				doc := idx.docs[p.docIdx]
				if allowedBooks != nil && !allowedBooks[doc.book] {
					continue
				}
				tf := float64(p.tf)
				dl := float64(doc.length)
				bm25 := idf * (tf * (k1 + 1.0)) / (tf + k1*(1.0-bParam+bParam*(dl/avgDL)))
				contrib := bm25 * weight
				if contrib > groupBest[p.docIdx] {
					groupBest[p.docIdx] = contrib
				}
			}
		}

		// Add original-language morphology matches into this concept group
		if len(origCoords) > 0 && !excluded[strings.ToLower(origLabel)] {
			df := float64(len(origCoords))
			idf := math.Log((N-df+0.5)/(df+0.5) + 1.0)
			if idf < 1.5 {
				idf = 1.5
			}
			for _, bcv := range origCoords {
				if allowedBooks != nil && !allowedBooks[bcv[0]] {
					continue
				}
				if docIdx, ok := coordToDoc[bcv]; ok {
					contrib := idf * 1.15
					if contrib > groupBest[docIdx] {
						groupBest[docIdx] = contrib
					}
				}
			}
		}

		for docIdx, score := range groupBest {
			docScore[docIdx] += score
			docConcepts[docIdx]++
		}
	}

	if len(docScore) == 0 {
		return nil, meta
	}

	type scoredDoc struct {
		docIdx int
		score  float64
	}
	ranked := make([]scoredDoc, 0, len(docScore))
	for docIdx, s := range docScore {
		concepts := docConcepts[docIdx]
		if concepts > 1 {
			s *= 1.0 + 0.35*float64(concepts-1)
		}
		ranked = append(ranked, scoredDoc{docIdx: docIdx, score: s})
	}

	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].score != ranked[j].score {
			return ranked[i].score > ranked[j].score
		}
		di, dj := idx.docs[ranked[i].docIdx], idx.docs[ranked[j].docIdx]
		if di.book != dj.book {
			return di.book < dj.book
		}
		if di.chapter != dj.chapter {
			return di.chapter < dj.chapter
		}
		return di.verse < dj.verse
	})

	if len(ranked) > topK {
		ranked = ranked[:topK]
	}
	out := make([]parser.VerseRef, len(ranked))
	for i, r := range ranked {
		d := idx.docs[r.docIdx]
		out[i] = parser.VerseRef{Book: d.book, Chapter: d.chapter, Verse: d.verse}
	}
	return out, meta
}
