package db

import (
	"encoding/json"
	"os"
	"strings"
	"unicode"
)

type ChineseMoedictDef struct {
	POS      string   `json:"pos,omitempty"`
	Def      string   `json:"def"`
	Examples []string `json:"examples,omitempty"`
	Synonyms []string `json:"synonyms,omitempty"`
	Antonyms []string `json:"antonyms,omitempty"`
}

type ChineseMoedictEntry struct {
	Trad     string              `json:"trad"`
	Simp     string              `json:"simp"`
	Pinyin   string              `json:"pinyin,omitempty"`
	Bopomofo string              `json:"bopomofo,omitempty"`
	Defs     []ChineseMoedictDef `json:"defs"`
}

type ChineseCedictEntry struct {
	Trad   string   `json:"trad"`
	Simp   string   `json:"simp"`
	Pinyin string   `json:"pinyin,omitempty"`
	Defs   []string `json:"defs"`
}

type ChineseLookupResult struct {
	Query      string                `json:"query"`
	Cleaned    string                `json:"cleaned"`
	Moedict    []ChineseMoedictEntry `json:"moedict"`
	Cedict     []ChineseCedictEntry  `json:"cedict"`
	BibleNames []BibleNameEntry      `json:"bibleNames,omitempty"`
	Missing    bool                  `json:"missing,omitempty"`
}

func cleanChineseQuery(raw string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		if unicode.Is(unicode.Han, r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// LookupChineseWord looks up a Traditional or Simplified Chinese word/character
// in chinese.sqlite, returning both MOEDict (Chinese-to-Chinese) and CC-CEDICT (Chinese-to-English) results.
func LookupChineseWord(dbPath, rawQuery string) (ChineseLookupResult, error) {
	cleaned := cleanChineseQuery(rawQuery)
	res := ChineseLookupResult{
		Query:   strings.TrimSpace(rawQuery),
		Cleaned: cleaned,
		Moedict: []ChineseMoedictEntry{},
		Cedict:  []ChineseCedictEntry{},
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

	queryTerm := func(term string) ([]ChineseMoedictEntry, []ChineseCedictEntry) {
		var moe []ChineseMoedictEntry
		if rows, qErr := conn.Query(
			`SELECT trad, simp, pinyin, bopomofo, defs FROM moedict WHERE trad = ? OR simp = ? ORDER BY id LIMIT 6`,
			term, term,
		); qErr == nil {
			for rows.Next() {
				var e ChineseMoedictEntry
				var defsJSON string
				if rows.Scan(&e.Trad, &e.Simp, &e.Pinyin, &e.Bopomofo, &defsJSON) == nil {
					_ = json.Unmarshal([]byte(defsJSON), &e.Defs)
					if len(e.Defs) > 0 {
						moe = append(moe, e)
					}
				}
			}
			rows.Close()
		}

		var ce []ChineseCedictEntry
		if rows, qErr := conn.Query(
			`SELECT trad, simp, pinyin, defs FROM cedict WHERE trad = ? OR simp = ? ORDER BY id LIMIT 6`,
			term, term,
		); qErr == nil {
			for rows.Next() {
				var e ChineseCedictEntry
				var defsJSON string
				if rows.Scan(&e.Trad, &e.Simp, &e.Pinyin, &defsJSON) == nil {
					_ = json.Unmarshal([]byte(defsJSON), &e.Defs)
					if len(e.Defs) > 0 {
						ce = append(ce, e)
					}
				}
			}
			rows.Close()
		}
		return moe, ce
	}

	moe, ce := queryTerm(cleaned)
	if len(moe) == 0 && len(ce) == 0 {
		runes := []rune(cleaned)
		for n := len(runes) - 1; n >= 1; n-- {
			sub := string(runes[:n])
			m2, c2 := queryTerm(sub)
			if len(m2) > 0 || len(c2) > 0 {
				moe, ce = m2, c2
				res.Cleaned = sub
				break
			}
		}
	}

	if moe != nil {
		res.Moedict = moe
	}
	if ce != nil {
		res.Cedict = ce
	}
	return res, nil
}
