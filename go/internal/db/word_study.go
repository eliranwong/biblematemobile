package db

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode"
)

type WordStudyCount struct {
	Label   string  `json:"label"`
	Count   int     `json:"count"`
	Percent float64 `json:"percent"`
}

type WordStudyEquivalent struct {
	Language     string `json:"language"` // "hebrew" or "greek"
	Word         string `json:"word"`
	Lexeme       string `json:"lexeme,omitempty"`
	Gloss        string `json:"gloss,omitempty"`
	LexicalEntry string `json:"lexicalEntry,omitempty"`
	Count        int    `json:"count"`
}

type WordStudyBookCount struct {
	Book  int `json:"book"`
	Count int `json:"count"`
}

type WordStudyReport struct {
	Query           string                `json:"query"`
	Language        string                `json:"language"` // "hebrew" or "greek"
	Lexeme          string                `json:"lexeme"`
	Transliteration string                `json:"transliteration,omitempty"`
	Pronunciation   string                `json:"pronunciation,omitempty"`
	Gloss           string                `json:"gloss,omitempty"`
	ChineseGloss    string                `json:"chineseGloss,omitempty"`
	LexicalIDs      []string              `json:"lexicalIds,omitempty"`
	PrimaryID       string                `json:"primaryId,omitempty"`
	TotalCount      int                   `json:"totalCount"`
	OTCount         int                   `json:"otCount"`
	NTCount         int                   `json:"ntCount"`
	LXXCount        int                   `json:"lxxCount"`
	Translations    []WordStudyCount      `json:"translations"`
	Morphologies    []WordStudyCount      `json:"morphologies"`
	Books           []WordStudyBookCount  `json:"books"`
	Equivalents     []WordStudyEquivalent `json:"equivalents,omitempty"`
	Missing         bool                  `json:"missing,omitempty"`
}

func cleanRendering(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = strings.Trim(s, "‘’“”\"'.,;:!?()[]{}—–-")
	s = strings.TrimSpace(s)
	if s == "" || s == "-" || s == "+" {
		return ""
	}
	// Strip leading/trailing bracketed helper prefixes like "+[your] "
	s = strings.ReplaceAll(s, "+[", "[")
	return strings.TrimSpace(s)
}

func isLexicalCode(s string) bool {
	if len(s) < 2 {
		return false
	}
	c := unicode.ToUpper(rune(s[0]))
	if c != 'H' && c != 'G' && c != 'E' && c != 'L' {
		return false
	}
	for _, r := range s[1:] {
		if !unicode.IsDigit(r) && !unicode.IsLetter(r) {
			return false
		}
	}
	return unicode.IsDigit(rune(s[1]))
}

// GetWordStudy builds a comprehensive original-language Word Study report
// (translation breakdown, book distribution, morphology forms, and MT<->LXX equivalents)
// from morphology.sqlite, morphologyLXX.sqlite, and mapping_BHSA_LXX.sqlite.
func GetWordStudy(morphPath, lxxPath, mapPath, rawQuery string) (WordStudyReport, error) {
	q := strings.TrimSpace(rawQuery)
	rep := WordStudyReport{
		Query:        q,
		Translations: []WordStudyCount{},
		Morphologies: []WordStudyCount{},
		Books:        []WordStudyBookCount{},
		Equivalents:  []WordStudyEquivalent{},
	}
	if q == "" {
		return rep, nil
	}
	if morphPath == "" {
		rep.Missing = true
		return rep, nil
	}
	if _, err := os.Stat(morphPath); err != nil {
		rep.Missing = true
		return rep, nil
	}

	// If the user passed a Hebrew/Greek word instead of a lexical ID, resolve via LookupOriginalWord first.
	targetID := ""
	if isLexicalCode(q) {
		targetID = strings.ToUpper(q)
	} else if DetectOriginalLanguage(q) != "" {
		if orig, err := LookupOriginalWord(morphPath, lxxPath, q); err == nil && len(orig.Entries) > 0 {
			for _, id := range orig.Entries[0].LexicalIDs {
				if strings.HasPrefix(id, "H") || strings.HasPrefix(id, "G") {
					targetID = id
					break
				}
			}
			if targetID == "" && len(orig.Entries[0].LexicalIDs) > 0 {
				targetID = orig.Entries[0].LexicalIDs[0]
			}
			rep.Language = orig.Entries[0].Language
			rep.Lexeme = orig.Entries[0].Lexeme
		}
	}
	if targetID == "" {
		return rep, nil
	}
	rep.PrimaryID = targetID
	if rep.Language == "" {
		if strings.HasPrefix(targetID, "H") || strings.HasPrefix(targetID, "E") {
			rep.Language = "hebrew"
		} else {
			rep.Language = "greek"
		}
	}

	conn, err := OpenReadOnly(morphPath)
	if err != nil {
		return rep, err
	}

	transCounts := map[string]int{}
	morphCounts := map[string]int{}
	bookCounts := map[int]int{}
	lexIDSeen := map[string]bool{}
	var wordIDs []int

	likePat := "%" + targetID + ",%"
	rows, err := conn.Query(
		`SELECT WordID, Book, COALESCE(Lexeme,''), COALESCE(Transliteration,''), COALESCE(Pronunciation,''), COALESCE(Gloss,''), COALESCE(Interlinear,''), COALESCE(Translation,''), COALESCE(Morphology,''), COALESCE(LexicalEntry,'')
		 FROM morphology
		 WHERE LexicalEntry LIKE ? OR LexicalEntry = ?`,
		likePat, targetID,
	)
	if err == nil {
		for rows.Next() {
			var wordID, book int
			var lexeme, translit, pron, gloss, interlinear, trans, morph, lexEntry string
			if err := rows.Scan(&wordID, &book, &lexeme, &translit, &pron, &gloss, &interlinear, &trans, &morph, &lexEntry); err != nil {
				continue
			}
			// Guard against substring false positives like H26 matching H2617.
			ids := parseLexicalIDs(lexEntry)
			matched := false
			for _, id := range ids {
				if strings.EqualFold(id, targetID) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
			rep.TotalCount++
			if book >= 1 && book <= 39 {
				rep.OTCount++
			} else if book >= 40 && book <= 66 {
				rep.NTCount++
			}
			bookCounts[book]++
			if len(wordIDs) < 2000 {
				wordIDs = append(wordIDs, wordID)
			}
			if rep.Lexeme == "" && strings.TrimSpace(lexeme) != "" {
				rep.Lexeme = strings.TrimSpace(lexeme)
			}
			if rep.Transliteration == "" && strings.TrimSpace(translit) != "" {
				rep.Transliteration = strings.TrimSpace(translit)
			}
			if rep.Pronunciation == "" && strings.TrimSpace(pron) != "" {
				rep.Pronunciation = strings.TrimSpace(pron)
			}
			if rep.Gloss == "" && strings.TrimSpace(gloss) != "" {
				rep.Gloss = strings.TrimSpace(gloss)
			}
			for _, id := range ids {
				if !lexIDSeen[id] {
					lexIDSeen[id] = true
					rep.LexicalIDs = append(rep.LexicalIDs, id)
				}
			}
			render := cleanRendering(trans)
			if render == "" {
				render = cleanRendering(interlinear)
			}
			if render == "" {
				render = cleanRendering(gloss)
			}
			if render != "" {
				transCounts[strings.ToLower(render)]++
			}
			if m := cleanMorphText(morph); m != "" {
				morphCounts[m]++
			}
		}
		rows.Close()
	}

	// Also query morphologyLXX.sqlite for Greek lemmas (LXX counts + Chinese gloss + GreekWordIDs).
	var lxxWordIDs []int
	if rep.Language == "greek" && lxxPath != "" {
		if _, err := os.Stat(lxxPath); err == nil {
			if lxxConn, err := OpenReadOnly(lxxPath); err == nil {
				lrows, err := lxxConn.Query(
					`SELECT WordID, COALESCE(Lexeme,''), COALESCE(Transliteration,''), COALESCE(Pronunciation,''), COALESCE(Interlinear,''), COALESCE(LiteralTranslation,''), COALESCE(InterlinearChinese,''), COALESCE(Morphology,''), COALESCE(LexicalEntry,'')
					 FROM morphology
					 WHERE LexicalEntry LIKE ? OR LexicalEntry = ?`,
					likePat, targetID,
				)
				if err == nil {
					for lrows.Next() {
						var wid int
						var lexeme, translit, pron, interlinear, litTrans, zhInter, morph, lexEntry string
						if err := lrows.Scan(&wid, &lexeme, &translit, &pron, &interlinear, &litTrans, &zhInter, &morph, &lexEntry); err != nil {
							continue
						}
						ids := parseLexicalIDs(lexEntry)
						matched := false
						for _, id := range ids {
							if strings.EqualFold(id, targetID) {
								matched = true
								break
							}
						}
						if !matched {
							continue
						}
						rep.LXXCount++
						if len(lxxWordIDs) < 2000 {
							lxxWordIDs = append(lxxWordIDs, wid)
						}
						if rep.Lexeme == "" && strings.TrimSpace(lexeme) != "" {
							rep.Lexeme = strings.TrimSpace(lexeme)
						}
						if rep.Transliteration == "" && strings.TrimSpace(translit) != "" {
							rep.Transliteration = strings.TrimSpace(translit)
						}
						if rep.Pronunciation == "" && strings.TrimSpace(pron) != "" {
							rep.Pronunciation = strings.TrimSpace(pron)
						}
						if rep.Gloss == "" && strings.TrimSpace(interlinear) != "" {
							rep.Gloss = strings.TrimSpace(interlinear)
						}
						if rep.ChineseGloss == "" && strings.TrimSpace(zhInter) != "" {
							rep.ChineseGloss = strings.TrimSpace(zhInter)
						}
						for _, id := range ids {
							if !lexIDSeen[id] {
								lexIDSeen[id] = true
								rep.LexicalIDs = append(rep.LexicalIDs, id)
							}
						}
						if rep.NTCount == 0 {
							render := cleanRendering(litTrans)
							if render == "" {
								render = cleanRendering(interlinear)
							}
							if render != "" {
								transCounts[strings.ToLower(render)]++
							}
							if m := cleanMorphText(morph); m != "" {
								morphCounts[m]++
							}
						}
					}
					lrows.Close()
				}
			}
		}
	}

	// Build sorted Translation Breakdown (top 15)
	totalRender := 0
	for _, c := range transCounts {
		totalRender += c
	}
	rep.Translations = topWordStudyCounts(transCounts, totalRender, 15)

	// Build sorted Morphology Breakdown (top 10)
	totalMorph := 0
	for _, c := range morphCounts {
		totalMorph += c
	}
	rep.Morphologies = topWordStudyCounts(morphCounts, totalMorph, 10)

	// Build sorted Book Distribution
	for b, c := range bookCounts {
		if b > 0 && c > 0 {
			rep.Books = append(rep.Books, WordStudyBookCount{Book: b, Count: c})
		}
	}
	sort.Slice(rep.Books, func(i, j int) bool { return rep.Books[i].Book < rep.Books[j].Book })

	// Compute MT <-> LXX Equivalents via mapping_BHSA_LXX.sqlite
	if mapPath != "" {
		if _, err := os.Stat(mapPath); err == nil {
			if rep.Language == "hebrew" && len(wordIDs) > 0 {
				rep.Equivalents = queryMTToLXXEquivalents(mapPath, lxxPath, wordIDs)
			} else if rep.Language == "greek" && len(lxxWordIDs) > 0 {
				rep.Equivalents = queryLXXToMTEquivalents(mapPath, morphPath, lxxWordIDs)
			}
		}
	}

	return rep, nil
}

func topWordStudyCounts(counts map[string]int, total, limit int) []WordStudyCount {
	out := make([]WordStudyCount, 0, len(counts))
	for k, c := range counts {
		pct := 0.0
		if total > 0 {
			pct = float64(c) * 100.0 / float64(total)
		}
		out = append(out, WordStudyCount{Label: k, Count: c, Percent: pct})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Label < out[j].Label
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

func queryMTToLXXEquivalents(mapPath, lxxPath string, hebWordIDs []int) []WordStudyEquivalent {
	mapConn, err := OpenReadOnly(mapPath)
	if err != nil {
		return nil
	}
	// Query in chunks of 400 IDs
	grkCounts := map[string]int{}
	grkSampleID := map[string]int{}
	for i := 0; i < len(hebWordIDs); i += 400 {
		end := i + 400
		if end > len(hebWordIDs) {
			end = len(hebWordIDs)
		}
		chunk := hebWordIDs[i:end]
		placeholders := strings.Repeat("?,", len(chunk))
		placeholders = placeholders[:len(placeholders)-1]
		args := make([]any, len(chunk))
		for j, id := range chunk {
			args[j] = id
		}
		q := fmt.Sprintf(`SELECT GreekWordID, COALESCE(GreekWord,'') FROM hebrew_to_greek_main WHERE Conf >= 50 AND HebrewWordID IN (%s)`, placeholders)
		rows, err := mapConn.Query(q, args...)
		if err != nil {
			continue
		}
		for rows.Next() {
			var gwid int
			var gw string
			if err := rows.Scan(&gwid, &gw); err != nil {
				continue
			}
			key := NormalizeGreekKey(gw)
			if key == "" {
				continue
			}
			grkCounts[key]++
			if grkSampleID[key] == 0 && gwid > 0 {
				grkSampleID[key] = gwid
			}
		}
		rows.Close()
	}

	type kv struct {
		key   string
		count int
	}
	var pairs []kv
	for k, c := range grkCounts {
		pairs = append(pairs, kv{key: k, count: c})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].count > pairs[j].count })
	if len(pairs) > 12 {
		pairs = pairs[:12]
	}

	// Enrich with Lexeme/Gloss/LexicalEntry from morphologyLXX.sqlite
	lxxConn, _ := OpenReadOnly(lxxPath)
	out := make([]WordStudyEquivalent, 0, len(pairs))
	seenLex := map[string]int{}
	for _, p := range pairs {
		wid := grkSampleID[p.key]
		eq := WordStudyEquivalent{Language: "greek", Word: p.key, Count: p.count}
		if lxxConn != nil && wid > 0 {
			var w, lex, inter, lexEntry string
			if err := lxxConn.QueryRow(`SELECT COALESCE(Word,''), COALESCE(Lexeme,''), COALESCE(Interlinear,''), COALESCE(LexicalEntry,'') FROM morphology WHERE WordID = ? LIMIT 1`, wid).Scan(&w, &lex, &inter, &lexEntry); err == nil {
				if w != "" {
					eq.Word = w
				}
				eq.Lexeme = lex
				eq.Gloss = inter
				for _, id := range parseLexicalIDs(lexEntry) {
					if strings.HasPrefix(id, "G") || strings.HasPrefix(id, "L") {
						eq.LexicalEntry = id
						break
					}
				}
			}
		}
		dedup := NormalizeGreekKey(eq.Lexeme)
		if dedup == "" {
			dedup = p.key
		}
		if idx, exists := seenLex[dedup]; exists {
			out[idx].Count += eq.Count
		} else {
			seenLex[dedup] = len(out)
			out = append(out, eq)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	return out
}

func queryLXXToMTEquivalents(mapPath, morphPath string, grkWordIDs []int) []WordStudyEquivalent {
	mapConn, err := OpenReadOnly(mapPath)
	if err != nil {
		return nil
	}
	hebCounts := map[string]int{}
	hebSampleID := map[string]int{}
	for i := 0; i < len(grkWordIDs); i += 400 {
		end := i + 400
		if end > len(grkWordIDs) {
			end = len(grkWordIDs)
		}
		chunk := grkWordIDs[i:end]
		placeholders := strings.Repeat("?,", len(chunk))
		placeholders = placeholders[:len(placeholders)-1]
		args := make([]any, len(chunk))
		for j, id := range chunk {
			args[j] = id
		}
		q := fmt.Sprintf(`SELECT HebrewWordID, COALESCE(HebrewWord,'') FROM greek_main_to_hebrew WHERE Conf >= 50 AND GreekWordID IN (%s)`, placeholders)
		rows, err := mapConn.Query(q, args...)
		if err != nil {
			continue
		}
		for rows.Next() {
			var hwid int
			var hw string
			if err := rows.Scan(&hwid, &hw); err != nil {
				continue
			}
			key := NormalizeHebrewConsonants(hw)
			if key == "" {
				continue
			}
			hebCounts[key]++
			if hebSampleID[key] == 0 && hwid > 0 {
				hebSampleID[key] = hwid
			}
		}
		rows.Close()
	}

	type kv struct {
		key   string
		count int
	}
	var pairs []kv
	for k, c := range hebCounts {
		pairs = append(pairs, kv{key: k, count: c})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].count > pairs[j].count })
	if len(pairs) > 12 {
		pairs = pairs[:12]
	}

	morphConn, _ := OpenReadOnly(morphPath)
	out := make([]WordStudyEquivalent, 0, len(pairs))
	seenLex := map[string]int{}
	for _, p := range pairs {
		wid := hebSampleID[p.key]
		eq := WordStudyEquivalent{Language: "hebrew", Word: p.key, Count: p.count}
		if morphConn != nil && wid > 0 {
			var w, lex, gloss, lexEntry string
			if err := morphConn.QueryRow(`SELECT COALESCE(Word,''), COALESCE(Lexeme,''), COALESCE(Gloss,''), COALESCE(LexicalEntry,'') FROM morphology WHERE WordID = ? LIMIT 1`, wid).Scan(&w, &lex, &gloss, &lexEntry); err == nil {
				if w != "" {
					eq.Word = StripHebrewCantillation(w)
				}
				eq.Lexeme = lex
				eq.Gloss = gloss
				for _, id := range parseLexicalIDs(lexEntry) {
					if strings.HasPrefix(id, "H") {
						eq.LexicalEntry = id
						break
					}
				}
			}
		}
		dedup := NormalizeHebrewConsonants(eq.Lexeme)
		if dedup == "" {
			dedup = p.key
		}
		if idx, exists := seenLex[dedup]; exists {
			out[idx].Count += eq.Count
		} else {
			seenLex[dedup] = len(out)
			out = append(out, eq)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Count > out[j].Count })
	return out
}
