package db

import (
	"database/sql"
	"encoding/json"
	"os"
	"strings"
	"unicode"
)

type BibleNameAlias struct {
	NameEN string `json:"nameEn"`
	NameTC string `json:"nameTc,omitempty"`
	NameSC string `json:"nameSc,omitempty"`
	Note   string `json:"note,omitempty"`
}

type BibleNameEntry struct {
	LexicalEntry    string           `json:"lexicalEntry,omitempty"`
	Testament       string           `json:"testament"`
	Lexeme          string           `json:"lexeme"`
	Script          string           `json:"script,omitempty"`
	Transliteration string           `json:"transliteration,omitempty"`
	NameEN          string           `json:"nameEn"`
	NameTC          string           `json:"nameTc,omitempty"`
	NameSC          string           `json:"nameSc,omitempty"`
	Category        string           `json:"category,omitempty"`
	MeaningEN       string           `json:"meaningEn,omitempty"`
	MeaningTC       string           `json:"meaningTc,omitempty"`
	MeaningSC       string           `json:"meaningSc,omitempty"`
	Confidence      string           `json:"confidence,omitempty"`
	FirstBookNo     int              `json:"firstBookNo,omitempty"`
	FirstBook       string           `json:"firstBook,omitempty"`
	FirstChapter    int              `json:"firstChapter,omitempty"`
	FirstVerse      int              `json:"firstVerse,omitempty"`
	FirstReference  string           `json:"firstReference,omitempty"`
	OccCount        int              `json:"occCount,omitempty"`
	ExlbpIDs        []string         `json:"exlbpIds,omitempty"`
	ExlblIDs        []string         `json:"exlblIds,omitempty"`
	Aliases         []BibleNameAlias `json:"aliases,omitempty"`
}

type WordNetSense struct {
	Definition string   `json:"definition"`
	Examples   []string `json:"examples,omitempty"`
	Synonyms   []string `json:"synonyms,omitempty"`
}

type WordNetEntry struct {
	Lemma  string         `json:"lemma"`
	POS    string         `json:"pos"`
	Pron   string         `json:"pron,omitempty"`
	Senses []WordNetSense `json:"senses"`
}

type WordNetLookupResult struct {
	Query      string           `json:"query"`
	Cleaned    string           `json:"cleaned"`
	Entries    []WordNetEntry   `json:"entries"`
	BibleNames []BibleNameEntry `json:"bibleNames,omitempty"`
	Missing    bool             `json:"missing,omitempty"`
}

var archaicEnglishMap = map[string][]string{
	"art":      {"be"},
	"begat":    {"beget"},
	"brake":    {"break"},
	"brethren": {"brother"},
	"canst":    {"can"},
	"clave":    {"cleave"},
	"couldst":  {"can"},
	"didst":    {"do"},
	"doeth":    {"do"},
	"dost":     {"do"},
	"doth":     {"do"},
	"drave":    {"drive"},
	"gat":      {"get"},
	"hadst":    {"have"},
	"hast":     {"have"},
	"hath":     {"have"},
	"hither":   {"here"},
	"kine":     {"cow"},
	"mayst":    {"may"},
	"mightest": {"may"},
	"nay":      {"no"},
	"saith":    {"say"},
	"shalt":    {"shall"},
	"shew":     {"show"},
	"shewed":   {"show"},
	"sheweth":  {"show"},
	"shouldst": {"shall"},
	"slew":     {"slay"},
	"smote":    {"smite"},
	"spake":    {"speak"},
	"strove":   {"strive"},
	"sware":    {"swear"},
	"tare":     {"tear"},
	"thee":     {"you"},
	"thine":    {"yours", "your"},
	"thither":  {"there"},
	"thou":     {"you"},
	"thy":      {"your"},
	"trode":    {"tread"},
	"unto":     {"to"},
	"verily":   {"truly"},
	"wast":     {"be"},
	"wert":     {"be"},
	"whence":   {"where"},
	"wherefore": {"why"},
	"whither":  {"where"},
	"wilt":     {"will"},
	"wist":     {"know"},
	"wot":      {"know"},
	"wouldst":  {"will"},
	"ye":       {"you"},
	"yea":      {"yes"},
}

type morphRule struct {
	suffix string
	add    string
	pos    string
}

var morphyRules = []morphRule{
	// Noun rules
	{"ses", "s", "n"},
	{"xes", "x", "n"},
	{"zes", "z", "n"},
	{"ches", "ch", "n"},
	{"shes", "sh", "n"},
	{"men", "man", "n"},
	{"ies", "y", "n"},
	{"ves", "f", "n"},
	{"ves", "fe", "n"},
	{"es", "", "n"},
	{"s", "", "n"},
	// Verb rules
	{"ies", "y", "v"},
	{"es", "e", "v"},
	{"es", "", "v"},
	{"s", "", "v"},
	{"ied", "y", "v"},
	{"ed", "e", "v"},
	{"ed", "", "v"},
	{"ing", "e", "v"},
	{"ing", "", "v"},
	// Adjective rules
	{"ier", "y", "a"},
	{"iest", "y", "a"},
	{"er", "e", "a"},
	{"er", "", "a"},
	{"est", "e", "a"},
	{"est", "", "a"},
}

func cleanEnglishQuery(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.ReplaceAll(s, "\u2019", "'")
	s = strings.ReplaceAll(s, "\u2018", "'")
	s = strings.ReplaceAll(s, "\u201C", "\"")
	s = strings.ReplaceAll(s, "\u201D", "\"")
	s = strings.TrimFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	fields := strings.Fields(s)
	return strings.Join(fields, " ")
}

type lemmaCandidate struct {
	lemma string
	pos   string // optional POS filter; empty means any POS
}

func appendArchaicCandidates(word string, add func(string, string)) {
	if mapped, ok := archaicEnglishMap[word]; ok {
		for _, m := range mapped {
			add(m, "")
		}
	}
	if len(word) > 4 && strings.HasSuffix(word, "edst") {
		base := strings.TrimSuffix(word, "edst")
		add(base, "v")
		add(base+"e", "v")
	}
	if len(word) > 4 && strings.HasSuffix(word, "ieth") {
		add(strings.TrimSuffix(word, "ieth")+"y", "v")
	}
	if len(word) > 4 && strings.HasSuffix(word, "eth") {
		base := strings.TrimSuffix(word, "eth")
		add(base, "v")
		add(base+"e", "v")
		if len(base) >= 2 && base[len(base)-1] == base[len(base)-2] {
			add(base[:len(base)-1], "v")
		}
	}
	if len(word) > 4 && strings.HasSuffix(word, "iest") {
		add(strings.TrimSuffix(word, "iest")+"y", "v")
		add(strings.TrimSuffix(word, "iest")+"y", "a")
	}
	if len(word) > 4 && strings.HasSuffix(word, "est") {
		base := strings.TrimSuffix(word, "est")
		add(base, "v")
		add(base+"e", "v")
		if len(base) >= 2 && base[len(base)-1] == base[len(base)-2] {
			add(base[:len(base)-1], "v")
		}
	}
}

func appendMorphyCandidates(word string, add func(string, string)) {
	for _, r := range morphyRules {
		if len(word) > len(r.suffix)+1 && strings.HasSuffix(word, r.suffix) {
			stem := word[:len(word)-len(r.suffix)]
			cand := stem + r.add
			if len(cand) >= 2 {
				add(cand, r.pos)
			}
			// Handle doubled final consonant (running -> run, stopped -> stop, bigger -> big)
			if r.add == "" && len(stem) >= 3 && stem[len(stem)-1] == stem[len(stem)-2] {
				add(stem[:len(stem)-1], r.pos)
			}
		}
	}
}

// LookupEnglishWord looks up an English word or short phrase in english.sqlite,
// resolving biblical names as well as irregular, regular, possessive, and archaic KJV WordNet forms.
func LookupEnglishWord(dbPath, rawQuery string) (WordNetLookupResult, error) {
	cleaned := cleanEnglishQuery(rawQuery)
	res := WordNetLookupResult{
		Query:   strings.TrimSpace(rawQuery),
		Cleaned: cleaned,
		Entries: []WordNetEntry{},
	}
	if dbPath == "" {
		res.Missing = true
		return res, nil
	}
	if _, err := os.Stat(dbPath); err != nil {
		res.Missing = true
		return res, nil
	}
	if cleaned == "" {
		return res, nil
	}

	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return res, err
	}

	seenCand := map[string]bool{}
	var candidates []lemmaCandidate
	addCand := func(lemma, pos string) {
		lemma = strings.ToLower(strings.TrimSpace(lemma))
		if lemma == "" {
			return
		}
		key := lemma + "|" + pos
		if seenCand[key] {
			return
		}
		seenCand[key] = true
		candidates = append(candidates, lemmaCandidate{lemma: lemma, pos: pos})
	}

	addForTerm := func(term string) {
		low := strings.ToLower(strings.TrimSpace(term))
		if low == "" {
			return
		}
		addCand(low, "")
		if strings.HasSuffix(low, "'s") && len(low) > 2 {
			base := strings.TrimSuffix(low, "'s")
			addCand(base, "")
			low = base
		} else if strings.HasSuffix(low, "s'") && len(low) > 2 {
			base := strings.TrimSuffix(low, "'")
			addCand(base, "")
			low = base
		}

		// Irregular morphology exceptions from WordNet
		if rows, qErr := conn.Query(`SELECT lemma, pos FROM morph_exc WHERE inflected = ?`, low); qErr == nil {
			for rows.Next() {
				var lem, pos string
				if rows.Scan(&lem, &pos) == nil {
					addCand(lem, pos)
				}
			}
			rows.Close()
		}

		// Archaic / KJV English forms
		appendArchaicCandidates(low, addCand)

		// Standard WordNet Morphy suffix rules
		appendMorphyCandidates(low, addCand)
	}

	addForTerm(cleaned)

	// Query candidates in priority order
	seenEntry := map[string]bool{}
	fetchEntries := func(cands []lemmaCandidate) {
		for _, c := range cands {
			var q string
			var args []any
			if c.pos != "" {
				q = `SELECT id, lemma, pos, pron FROM entries WHERE lemma_lower = ? AND pos = ? ORDER BY id LIMIT 4`
				args = []any{c.lemma, c.pos}
			} else {
				q = `SELECT id, lemma, pos, pron FROM entries WHERE lemma_lower = ? ORDER BY CASE pos WHEN 'n' THEN 1 WHEN 'v' THEN 2 WHEN 'a' THEN 3 WHEN 'r' THEN 4 ELSE 5 END, id LIMIT 8`
				args = []any{c.lemma}
			}
			rows, qErr := conn.Query(q, args...)
			if qErr != nil {
				continue
			}
			type entryRow struct {
				id    int64
				lemma string
				pos   string
				pron  string
			}
			var found []entryRow
			for rows.Next() {
				var er entryRow
				if rows.Scan(&er.id, &er.lemma, &er.pos, &er.pron) == nil {
					found = append(found, er)
				}
			}
			rows.Close()

			for _, er := range found {
				ekey := strings.ToLower(er.lemma) + "|" + er.pos
				if seenEntry[ekey] {
					continue
				}
				seenEntry[ekey] = true

				sRows, sErr := conn.Query(`
					SELECT sy.definition, sy.examples, sy.synonyms
					FROM senses se
					JOIN synsets sy ON sy.id = se.synset_id
					WHERE se.entry_id = ?
					ORDER BY se.sense_order
					LIMIT 6
				`, er.id)
				if sErr != nil {
					continue
				}
				var senses []WordNetSense
				for sRows.Next() {
					var def, exJSON, synJSON string
					if sRows.Scan(&def, &exJSON, &synJSON) != nil {
						continue
					}
					var exs []string
					if exJSON != "" {
						_ = json.Unmarshal([]byte(exJSON), &exs)
					}
					var rawSyns, syns []string
					if synJSON != "" {
						_ = json.Unmarshal([]byte(synJSON), &rawSyns)
						for _, syn := range rawSyns {
							if strings.EqualFold(syn, er.lemma) {
								continue
							}
							syns = append(syns, syn)
							if len(syns) >= 6 {
								break
							}
						}
					}
					senses = append(senses, WordNetSense{
						Definition: def,
						Examples:   exs,
						Synonyms:   syns,
					})
				}
				sRows.Close()
				if len(senses) > 0 {
					res.Entries = append(res.Entries, WordNetEntry{
						Lemma:  er.lemma,
						POS:    er.pos,
						Pron:   er.pron,
						Senses: senses,
					})
				}
			}
		}
	}

	fetchEntries(candidates)
	res.BibleNames = queryBibleNamesByEnglish(conn, cleaned)

	// If a multi-word selection found nothing as a phrase, fall back to the first word.
	if len(res.Entries) == 0 && len(res.BibleNames) == 0 && strings.Contains(cleaned, " ") {
		parts := strings.Fields(cleaned)
		if len(parts) > 0 {
			first := cleanEnglishQuery(parts[0])
			if first != "" && !strings.EqualFold(first, cleaned) {
				candidates = nil
				seenCand = map[string]bool{}
				addForTerm(first)
				fetchEntries(candidates)
				res.BibleNames = queryBibleNamesByEnglish(conn, first)
				if len(res.Entries) > 0 || len(res.BibleNames) > 0 {
					res.Cleaned = first
				}
			}
		}
	}

	return res, nil
}

func splitSemicolonIDs(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(raw, ";") {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func scanBibleNameRows(conn *sql.DB, rows *sql.Rows) []BibleNameEntry {
	type item struct {
		id    int64
		entry BibleNameEntry
	}
	var items []item
	for rows.Next() {
		var id int64
		var e BibleNameEntry
		var bpRaw, blRaw string
		if rows.Scan(
			&id, &e.LexicalEntry, &e.Testament, &e.Lexeme, &e.Script, &e.Transliteration,
			&e.NameEN, &e.NameTC, &e.NameSC, &e.Category,
			&e.MeaningEN, &e.MeaningTC, &e.MeaningSC, &e.Confidence,
			&e.FirstBookNo, &e.FirstBook, &e.FirstChapter, &e.FirstVerse, &e.FirstReference,
			&e.OccCount, &bpRaw, &blRaw,
		) == nil {
			e.ExlbpIDs = splitSemicolonIDs(bpRaw)
			e.ExlblIDs = splitSemicolonIDs(blRaw)
			items = append(items, item{id: id, entry: e})
		}
	}
	rows.Close()

	if len(items) == 0 {
		return nil
	}

	out := make([]BibleNameEntry, 0, len(items))
	for _, it := range items {
		aRows, err := conn.Query(`
			SELECT b.abt_en, b.abt_tc, b.abt_sc, a1.note
			FROM bible_name_aliases a1
			JOIN bible_name_aliases a2 ON a2.alias_group = a1.alias_group AND a2.name_id != a1.name_id
			JOIN bible_names b ON b.id = a2.name_id
			WHERE a1.name_id = ?
			ORDER BY b.occ_count DESC, b.id ASC
		`, it.id)
		if err == nil {
			seen := map[string]bool{}
			for aRows.Next() {
				var al BibleNameAlias
				if aRows.Scan(&al.NameEN, &al.NameTC, &al.NameSC, &al.Note) == nil {
					k := strings.ToLower(al.NameEN) + "|" + al.NameTC
					if !seen[k] {
						seen[k] = true
						it.entry.Aliases = append(it.entry.Aliases, al)
					}
				}
			}
			aRows.Close()
		}
		out = append(out, it.entry)
	}
	return out
}

const bibleNameSelectCols = `
	SELECT id, lexical_entry, testament, lexeme, script, transliteration,
	       abt_en, abt_tc, abt_sc, category,
	       meaning_en, meaning_tc, meaning_sc, confidence,
	       first_book_no, first_book, first_chapter, first_verse, first_reference,
	       occ_count, exlbp_ids, exlbl_ids
	FROM bible_names
`

func queryBibleNamesByEnglish(conn *sql.DB, cleaned string) []BibleNameEntry {
	low := strings.ToLower(strings.TrimSpace(cleaned))
	if low == "" {
		return nil
	}
	terms := []string{low}
	if strings.HasSuffix(low, "'s") && len(low) > 2 {
		terms = append(terms, strings.TrimSuffix(low, "'s"))
	} else if strings.HasSuffix(low, "s'") && len(low) > 2 {
		terms = append(terms, strings.TrimSuffix(low, "'"))
	}
	for _, t := range terms {
		rows, err := conn.Query(
			bibleNameSelectCols+`WHERE abt_en_lower = ? OR lexeme = ? ORDER BY occ_count DESC, id ASC LIMIT 6`,
			t, cleaned,
		)
		if err != nil {
			return nil
		}
		if res := scanBibleNameRows(conn, rows); len(res) > 0 {
			return res
		}
	}
	return nil
}

// LookupBibleNamesByChinese queries the bible_names table inside english.sqlite
// matching either Traditional Chinese (abt_tc) or Simplified Chinese (abt_sc).
func LookupBibleNamesByChinese(englishDBPath, rawQuery string) []BibleNameEntry {
	if englishDBPath == "" {
		return nil
	}
	if _, err := os.Stat(englishDBPath); err != nil {
		return nil
	}
	cleaned := cleanChineseQuery(rawQuery)
	if cleaned == "" {
		return nil
	}
	conn, err := OpenReadOnly(englishDBPath)
	if err != nil {
		return nil
	}
	rows, qErr := conn.Query(
		bibleNameSelectCols+`WHERE abt_tc = ? OR abt_sc = ? ORDER BY occ_count DESC, id ASC LIMIT 6`,
		cleaned, cleaned,
	)
	if qErr != nil {
		return nil
	}
	return scanBibleNameRows(conn, rows)
}
