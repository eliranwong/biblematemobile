package db

import "strconv"

// RevGloss is the original form shown after a tagged translation word.
// ID is the element id already on that word: wh, wl, or w.
type RevGloss struct {
	ID   string `json:"id"`
	Word string `json:"word"`
}

// ReverseInterlinearWords reads FormattedWord for one chapter.
// Hebrew and New Testament words come from morphology.sqlite.
// Septuagint words come from morphologyLXX.sqlite, including both editions,
// because their word ids do not overlap.
func ReverseInterlinearWords(morphDB, morphLXX string, book, chapter int) []RevGloss {
	prefix := "wh"
	if book > 39 {
		prefix = "w"
	}
	out := readFormattedWords(morphDB, book, chapter, prefix)
	out = append(out, readFormattedWords(morphLXX, book, chapter, "wl")...)
	if out == nil {
		return []RevGloss{}
	}
	return out
}

// ReverseInterlinearGlosses reads an English gloss for one original-language chapter.
// AHGB uses Translation from morphology.sqlite. ARLXX and ARLXX-a use
// RefinedTranslation from morphologyLXX.sqlite. prefix is the word id on the
// page: wh, w, or wl. source limits a Septuagint edition; an empty source reads every row.
func ReverseInterlinearGlosses(path string, book, chapter int, prefix, column, source string) []RevGloss {
	if path == "" || (column != "Translation" && column != "RefinedTranslation") {
		return nil
	}
	if source != "" && source != "main" && source != "alternate" {
		return nil
	}
	conn, err := OpenReadOnly(path)
	if err != nil {
		return nil
	}
	q := `SELECT WordID, COALESCE(` + column + `, '') FROM morphology WHERE Book=? AND Chapter=? AND TRIM(COALESCE(` + column + `, '')) != ''`
	args := []any{book, chapter}
	if source != "" {
		q += ` AND Source=?`
		args = append(args, source)
	}
	q += ` ORDER BY WordID`
	rows, err := conn.Query(q, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []RevGloss
	seen := map[string]bool{}
	for rows.Next() {
		var id int
		var word string
		if err := rows.Scan(&id, &word); err != nil || id < 1 {
			continue
		}
		key := prefix + strconv.Itoa(id)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, RevGloss{ID: key, Word: word})
	}
	return out
}

func readFormattedWords(path string, book, chapter int, prefix string) []RevGloss {
	if path == "" {
		return nil
	}
	conn, err := OpenReadOnly(path)
	if err != nil {
		return nil
	}
	rows, err := conn.Query(`SELECT WordID, COALESCE(FormattedWord, '') FROM morphology WHERE Book=? AND Chapter=? AND TRIM(COALESCE(FormattedWord, '')) != '' ORDER BY WordID`, book, chapter)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []RevGloss
	seen := map[string]bool{}
	for rows.Next() {
		var id int
		var word string
		if err := rows.Scan(&id, &word); err != nil || id < 1 {
			continue
		}
		key := prefix + strconv.Itoa(id)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, RevGloss{ID: key, Word: word})
	}
	return out
}
