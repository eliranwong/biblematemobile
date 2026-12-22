package db

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unicode"
)

// StudyTitlesPath returns the path to study_titles.sqlite if present,
// otherwise falling back to the legacy vectors/<legacyFile> path so existing
// installations keep working seamlessly during migration.
func StudyTitlesPath(dataDir, legacyFile string) string {
	if dataDir == "" {
		return ""
	}
	unified := filepath.Join(dataDir, "study_titles.sqlite")
	if info, err := os.Stat(unified); err == nil && !info.IsDir() {
		return unified
	}
	if legacyFile != "" {
		return filepath.Join(dataDir, "vectors", legacyFile)
	}
	return unified
}

type cachedTitleEntry struct {
	path     string
	title    string
	norm     string
	words    []string
	phonetic []string
	trigrams map[string]struct{}
}

const fuzzyTitlesMax = 6

var (
	fuzzyTitlesMu    sync.RWMutex
	fuzzyTitlesCache = map[string][]cachedTitleEntry{}
	fuzzyTitlesOrder []string
)

// ClearFuzzyTitleCaches releases cached study title indexes.
func ClearFuzzyTitleCaches() {
	fuzzyTitlesMu.Lock()
	fuzzyTitlesCache = map[string][]cachedTitleEntry{}
	fuzzyTitlesOrder = nil
	fuzzyTitlesMu.Unlock()
}

func touchFuzzyOrderLocked(key string) {
	for i, k := range fuzzyTitlesOrder {
		if k == key {
			fuzzyTitlesOrder = append(fuzzyTitlesOrder[:i], fuzzyTitlesOrder[i+1:]...)
			break
		}
	}
	fuzzyTitlesOrder = append(fuzzyTitlesOrder, key)
	for len(fuzzyTitlesOrder) > fuzzyTitlesMax {
		evict := fuzzyTitlesOrder[0]
		fuzzyTitlesOrder = fuzzyTitlesOrder[1:]
		delete(fuzzyTitlesCache, evict)
	}
}

func safeFuzzyTable(table string) bool {
	if safeStudyTable(table) {
		return true
	}
	switch table {
	case "PARALLEL", "PROMISES":
		return true
	default:
		return false
	}
}

func loadFuzzyTitles(dbPath, table string) []cachedTitleEntry {
	if dbPath == "" || !safeFuzzyTable(table) {
		return nil
	}
	key := dbPath + "|" + table
	fuzzyTitlesMu.RLock()
	if cached, ok := fuzzyTitlesCache[key]; ok {
		fuzzyTitlesMu.RUnlock()
		return cached
	}
	fuzzyTitlesMu.RUnlock()

	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil
	}
	rows, err := conn.Query(fmt.Sprintf(`SELECT path, COALESCE(entry, '') FROM "%s" WHERE path IS NOT NULL AND path != ''`, table))
	if err != nil {
		return nil
	}
	defer rows.Close()

	var out []cachedTitleEntry
	for rows.Next() {
		var p, e string
		if rows.Scan(&p, &e) != nil || p == "" {
			continue
		}
		title := strings.TrimSpace(unescapeTitle(e))
		if title == "" {
			title = p
		}
		norm := normalizeFuzzyText(title)
		words := studyTitleWords(norm)
		phon := make([]string, len(words))
		for i, w := range words {
			phon[i] = biblicalPhonetic(w)
		}
		out = append(out, cachedTitleEntry{
			path:     p,
			title:    title,
			norm:     norm,
			words:    words,
			phonetic: phon,
			trigrams: charTrigrams(norm),
		})
	}

	fuzzyTitlesMu.Lock()
	fuzzyTitlesCache[key] = out
	touchFuzzyOrderLocked(key)
	fuzzyTitlesMu.Unlock()
	return out
}

func normalizeFuzzyText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := true
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		r = foldLatinDiacritic(r)
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

func foldLatinDiacritic(r rune) rune {
	switch r {
	case 'á', 'à', 'â', 'ä', 'ã', 'å', 'ā', 'ă', 'ą':
		return 'a'
	case 'é', 'è', 'ê', 'ë', 'ē', 'ĕ', 'ė', 'ę':
		return 'e'
	case 'í', 'ì', 'î', 'ï', 'ī', 'ĭ', 'į':
		return 'i'
	case 'ó', 'ò', 'ô', 'ö', 'õ', 'ø', 'ō', 'ŏ', 'ő':
		return 'o'
	case 'ú', 'ù', 'û', 'ü', 'ū', 'ŭ', 'ů', 'ű':
		return 'u'
	case 'ý', 'ÿ':
		return 'y'
	case 'ñ':
		return 'n'
	case 'ç', 'ć', 'č':
		return 'c'
	case 'š', 'ś', 'ş':
		return 's'
	case 'ž', 'ź', 'ż':
		return 'z'
	case 'ḥ':
		return 'h'
	case 'ṭ':
		return 't'
	case 'ṣ':
		return 's'
	default:
		return r
	}
}

// biblicalPhonetic normalizes common English/Hebrew/Greek transliteration
// variants (e.g. Melchisedek/Melchizedek, Caesarea/Cesarea, Saviour/Savior).
func biblicalPhonetic(word string) string {
	w := strings.ToLower(strings.TrimSpace(word))
	if w == "" {
		return ""
	}
	// Only apply Latin phonetic rules to ASCII words.
	for _, r := range w {
		if r > 127 {
			return w
		}
	}
	replacer := strings.NewReplacer(
		"ph", "f",
		"ch", "k",
		"ck", "k",
		"qu", "k",
		"ae", "e",
		"oe", "e",
		"ou", "u",
		"oo", "u",
		"ee", "i",
		"ie", "i",
		"ei", "i",
		"c", "k",
		"z", "s",
		"y", "i",
		"j", "y",
		"w", "v",
	)
	w = replacer.Replace(w)
	// Collapse adjacent duplicate letters (e.g. nebukadnessar -> nebukadnesar).
	var b strings.Builder
	var prev byte
	for i := 0; i < len(w); i++ {
		if w[i] != prev {
			b.WriteByte(w[i])
			prev = w[i]
		}
	}
	out := b.String()
	// Trim silent trailing 'h' or 'e' on longer words (e.g. Elijah/Eliya).
	if len(out) > 4 && (strings.HasSuffix(out, "h") || strings.HasSuffix(out, "e")) {
		out = out[:len(out)-1]
	}
	return out
}

func charTrigrams(s string) map[string]struct{} {
	runes := []rune(s)
	m := make(map[string]struct{}, len(runes)+2)
	if len(runes) == 0 {
		return m
	}
	if len(runes) < 3 {
		m[s] = struct{}{}
		return m
	}
	padded := make([]rune, 0, len(runes)+2)
	padded = append(padded, ' ')
	padded = append(padded, runes...)
	padded = append(padded, ' ')
	for i := 0; i+3 <= len(padded); i++ {
		m[string(padded[i:i+3])] = struct{}{}
	}
	return m
}

func trigramJaccard(a, b map[string]struct{}) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := 0
	if len(a) <= len(b) {
		for k := range a {
			if _, ok := b[k]; ok {
				inter++
			}
		}
	} else {
		for k := range b {
			if _, ok := a[k]; ok {
				inter++
			}
		}
	}
	union := len(a) + len(b) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

// damerauLevenshtein computes the optimal string alignment distance (handles
// insertions, deletions, substitutions, and adjacent transpositions like Abarham -> Abraham).
func damerauLevenshtein(a, b string) int {
	ra := []rune(a)
	rb := []rune(b)
	la, lb := len(ra), len(rb)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}
	// Quick length-difference bound
	diff := la - lb
	if diff < 0 {
		diff = -diff
	}
	if diff > 6 {
		return diff
	}

	d := make([][]int, la+1)
	for i := range d {
		d[i] = make([]int, lb+1)
		d[i][0] = i
	}
	for j := 0; j <= lb; j++ {
		d[0][j] = j
	}
	for i := 1; i <= la; i++ {
		for j := 1; j <= lb; j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			del := d[i-1][j] + 1
			ins := d[i][j-1] + 1
			sub := d[i-1][j-1] + cost
			m := del
			if ins < m {
				m = ins
			}
			if sub < m {
				m = sub
			}
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				if trans := d[i-2][j-2] + 1; trans < m {
					m = trans
				}
			}
			d[i][j] = m
		}
	}
	return d[la][lb]
}

func editSimilarity(a, b string) float64 {
	if a == "" || b == "" {
		return 0
	}
	if a == b {
		return 1
	}
	ra, rb := len([]rune(a)), len([]rune(b))
	maxLen := ra
	if rb > maxLen {
		maxLen = rb
	}
	if maxLen == 0 {
		return 0
	}
	diff := ra - rb
	if diff < 0 {
		diff = -diff
	}
	if float64(diff)/float64(maxLen) > 0.5 {
		return 0
	}
	dist := damerauLevenshtein(a, b)
	sim := 1.0 - float64(dist)/float64(maxLen)
	if sim < 0 {
		return 0
	}
	return sim
}

// ExpandEnglishTerms uses english.sqlite (WordNet morph_exc + synsets + bible_names)
// to expand an English word into its base lemmas and close synonyms.
func ExpandEnglishTerms(englishDBPath string, words []string) (lemmas map[string]struct{}, synonyms map[string]struct{}) {
	lemmas = map[string]struct{}{}
	synonyms = map[string]struct{}{}
	if englishDBPath == "" || len(words) == 0 {
		return lemmas, synonyms
	}
	if _, err := os.Stat(englishDBPath); err != nil {
		return lemmas, synonyms
	}
	conn, err := OpenReadOnly(englishDBPath)
	if err != nil {
		return lemmas, synonyms
	}

	for _, w := range words {
		low := strings.ToLower(strings.TrimSpace(w))
		if len(low) < 2 {
			continue
		}
		cands := []string{low}
		add := func(lem, _ string) {
			lem = strings.ToLower(strings.TrimSpace(lem))
			if lem != "" {
				cands = append(cands, lem)
			}
		}
		if rows, qErr := conn.Query(`SELECT lemma FROM morph_exc WHERE inflected = ? LIMIT 4`, low); qErr == nil {
			for rows.Next() {
				var l string
				if rows.Scan(&l) == nil && l != "" {
					cands = append(cands, strings.ToLower(l))
				}
			}
			rows.Close()
		}
		appendArchaicCandidates(low, add)
		appendMorphyCandidates(low, add)

		seen := map[string]bool{}
		for _, c := range cands {
			if seen[c] {
				continue
			}
			seen[c] = true
			var entryID int64
			if err := conn.QueryRow(`SELECT id FROM entries WHERE lemma_lower = ? LIMIT 1`, c).Scan(&entryID); err != nil {
				continue
			}
			lemmas[c] = struct{}{}
			sRows, sErr := conn.Query(`
				SELECT sy.synonyms
				FROM senses se
				JOIN synsets sy ON sy.id = se.synset_id
				WHERE se.entry_id = ?
				ORDER BY se.sense_order
				LIMIT 3
			`, entryID)
			if sErr != nil {
				continue
			}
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
							synonyms[sLow] = struct{}{}
						}
					}
				}
			}
			sRows.Close()
		}
	}
	return lemmas, synonyms
}

// SearchStudyFuzzy performs fast, offline, pure-Go fuzzy + phonetic + WordNet
// lemma/synonym search over a study title table (Dictionaries, Encyclopedias,
// Topics, People, Places, Promises, Parallels).
func SearchStudyFuzzy(dbPath, table, englishDBPath, query string, topK int) []StudyHit {
	query = strings.TrimSpace(query)
	if query == "" || dbPath == "" || !safeFuzzyTable(table) {
		return nil
	}
	if topK <= 0 {
		topK = 8
	}
	entries := loadFuzzyTitles(dbPath, table)
	if len(entries) == 0 {
		return nil
	}

	normQ := normalizeFuzzyText(query)
	if normQ == "" {
		return nil
	}
	qWords := studyTitleWords(normQ)
	qPhon := make([]string, len(qWords))
	for i, w := range qWords {
		qPhon[i] = biblicalPhonetic(w)
	}
	qTrigrams := charTrigrams(normQ)

	// Expand English lemmas + synonyms from english.sqlite (and TC/SC Bible names for Chinese).
	lemmas, synonyms := ExpandEnglishTerms(englishDBPath, qWords)
	altQueries := []string{}
	if hasHanRune(query) && englishDBPath != "" {
		for _, bn := range LookupBibleNamesByChinese(englishDBPath, query) {
			for _, alt := range []string{bn.NameTC, bn.NameSC, bn.NameEN} {
				alt = normalizeFuzzyText(alt)
				if alt != "" && alt != normQ {
					altQueries = append(altQueries, alt)
				}
			}
		}
	}

	type scored struct {
		hit   StudyHit
		score float64
	}
	var results []scored

	for i := range entries {
		e := &entries[i]
		if e.norm == "" {
			continue
		}
		var best float64

		// 1. Exact or alternate-script match
		if e.norm == normQ {
			best = 1.0
		} else {
			for _, alt := range altQueries {
				if e.norm == alt || strings.Contains(e.norm, alt) {
					if 0.95 > best {
						best = 0.95
					}
				}
			}
		}

		// 2. Full-string Damerau-Levenshtein & trigram similarity
		if best < 0.95 {
			if sim := editSimilarity(normQ, e.norm); sim > best {
				best = sim
			}
			if tri := trigramJaccard(qTrigrams, e.trigrams); tri*0.92 > best {
				best = tri * 0.92
			}
		}

		// 3. Per-word exact, phonetic, fuzzy, lemma, and synonym scoring
		if len(qWords) > 0 && len(e.words) > 0 {
			var sumWord float64
			for qi, qw := range qWords {
				qp := qPhon[qi]
				var wBest float64
				for wi, ew := range e.words {
					if ew == qw {
						wBest = 1.0
						break
					}
					if qp != "" && e.phonetic[wi] == qp && len(qw) >= 3 {
						if 0.92 > wBest {
							wBest = 0.92
						}
					}
					if strings.HasPrefix(ew, qw) && len(qw) >= 3 {
						if 0.86 > wBest {
							wBest = 0.86
						}
					}
					if sim := editSimilarity(qw, ew); sim*0.90 > wBest {
						wBest = sim * 0.90
					}
					if qp != "" && e.phonetic[wi] != "" && len(qw) >= 4 {
						if psim := editSimilarity(qp, e.phonetic[wi]); psim*0.84 > wBest {
							wBest = psim * 0.84
						}
					}
				}
				// Check WordNet lemmas & synonyms against title words
				if wBest < 0.85 {
					for _, ew := range e.words {
						if _, ok := lemmas[ew]; ok {
							if 0.84 > wBest {
								wBest = 0.84
							}
						} else if _, ok := synonyms[ew]; ok {
							if 0.72 > wBest {
								wBest = 0.72
							}
						}
					}
				}
				sumWord += wBest
			}
			avg := sumWord / float64(len(qWords))
			// Slight preference for concise titles when multiple words match equally
			if len(e.words) == len(qWords) && avg > 0.7 {
				avg += 0.04
			}
			if avg > best {
				best = avg
			}
		}

		if best >= 0.52 {
			results = append(results, scored{
				hit:   StudyHit{Path: e.path, Title: e.title},
				score: best,
			})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].score != results[j].score {
			return results[i].score > results[j].score
		}
		if len(results[i].hit.Title) != len(results[j].hit.Title) {
			return len(results[i].hit.Title) < len(results[j].hit.Title)
		}
		return results[i].hit.Title < results[j].hit.Title
	})

	if len(results) > topK {
		results = results[:topK]
	}
	out := make([]StudyHit, len(results))
	for i, r := range results {
		out[i] = r.hit
	}
	return out
}

func hasHanRune(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

// SearchStudyContentFallback searches article bodies in dictionary.data,
// encyclopedia.data, or exlb3.data when title + fuzzy search yields no matches
// (e.g. conceptual phrases like "armor of God").
func SearchStudyContentFallback(dataDir, titlesDB, table, query string, limit int) []StudyHit {
	if dataDir == "" || !safeStudyTable(table) {
		return nil
	}
	words := studyTitleWords(normalizeFuzzyText(query))
	if len(words) == 0 {
		return nil
	}
	if len(words) > 4 {
		words = words[:4]
	}
	if limit <= 0 {
		limit = 8
	}

	var dataFile string
	switch table {
	case "Dictionary":
		dataFile = "dictionary.data"
	case "DAC", "DCG", "HAS", "ISB", "KIT", "MSC":
		dataFile = "encyclopedia.data"
	default:
		dataFile = "exlb3.data"
	}
	contentDB := filepath.Join(dataDir, "data", dataFile)
	if _, err := os.Stat(contentDB); err != nil {
		return nil
	}
	conn, err := OpenReadOnly(contentDB)
	if err != nil {
		return nil
	}

	clauses := make([]string, len(words))
	args := make([]any, 0, len(words)+1)
	for i, w := range words {
		clauses[i] = `content LIKE ? ESCAPE '\'`
		args = append(args, "%"+likeEscape(w)+"%")
	}
	args = append(args, limit)

	sqlStr := fmt.Sprintf(
		`SELECT path FROM "%s" WHERE %s LIMIT ?`,
		table,
		strings.Join(clauses, " AND "),
	)
	rows, err := conn.Query(sqlStr, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()

	// Build path->title map from cached study titles if available
	titleByPath := map[string]string{}
	for _, e := range loadFuzzyTitles(titlesDB, table) {
		titleByPath[e.path] = e.title
	}

	var out []StudyHit
	for rows.Next() {
		var p string
		if rows.Scan(&p) != nil || p == "" {
			continue
		}
		t := titleByPath[p]
		if t == "" {
			t = p
		}
		out = append(out, StudyHit{Path: p, Title: t})
	}
	return out
}
