package db

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	personRefRe = regexp.MustCompile(`^BP(\d+)$`)
	placeRefRe  = regexp.MustCompile(`^BL(\d+)$`)
	moduleRefRe = regexp.MustCompile(`^([A-Z]{3,4})(\d+)$`)
)

var topicPrefixes = map[string]bool{
	"HIT": true, "NAV": true, "TCR": true, "TOR": true, "TOP": true,
}

var dictionaryPrefixes = map[string]bool{
	"AMT": true, "BBD": true, "BMC": true, "BUC": true, "CBA": true, "DRE": true,
	"EAS": true, "FAU": true, "FOS": true, "HBN": true, "MOR": true, "PMD": true,
	"SBD": true, "USS": true, "VNT": true,
}

var encyclopediaPrefixes = map[string]bool{
	"DAC": true, "DCG": true, "HAS": true, "ISB": true, "ISBE": true, "KIT": true, "MSC": true,
}

// IndexEntryRefs resolves a study id such as BP994, BL636, or AMT232 to verse coordinates.
// ok is false when the query is not one of those ids.
func IndexEntryRefs(peopleDB, indexDB, query, lang string, limit int) (refs [][3]int, ok bool, limited bool) {
	query = strings.TrimSpace(query)
	var (
		path  string
		table string
		args  []any
		where string
	)
	switch {
	case personRefRe.MatchString(query):
		path = peopleDB
		table = peopleTable(lang)
		where = "PersonID=?"
		args = []any{personRefRe.FindStringSubmatch(query)[1]}
		ok = true
	case placeRefRe.MatchString(query):
		path = indexDB
		table = localizedIndexTable("exlbl", lang)
		where = "Information LIKE ?"
		args = []any{"%'" + query + "'%"}
		ok = true
	default:
		m := moduleRefRe.FindStringSubmatch(query)
		if m == nil {
			return nil, false, false
		}
		prefix := m[1]
		if prefix == "ISBE" {
			prefix = "ISBE"
		}
		switch {
		case prefix == "ISBE" || encyclopediaPrefixes[prefix]:
			table = "encyclopedia"
		case topicPrefixes[prefix]:
			table = localizedIndexTable("exlbt", lang)
		case dictionaryPrefixes[prefix]:
			table = "dictionaries"
		default:
			return nil, false, false
		}
		path = indexDB
		where = "Information LIKE ?"
		args = []any{"%'" + query + "'%"}
		ok = true
	}
	conn, err := OpenReadOnly(path)
	if err != nil {
		return [][3]int{}, true, false
	}
	q := fmt.Sprintf("SELECT DISTINCT Book, Chapter, Verse FROM %s WHERE %s ORDER BY Book, Chapter, Verse", table, where)
	if limit > 0 {
		q += " LIMIT ?"
		args = append(args, limit+1)
	}
	rows, err := conn.Query(q, args...)
	if err != nil {
		return [][3]int{}, true, false
	}
	defer rows.Close()
	for rows.Next() {
		var b, c, v int
		if err := rows.Scan(&b, &c, &v); err == nil && b > 0 && c > 0 && v > 0 {
			refs = append(refs, [3]int{b, c, v})
		}
	}
	if refs == nil {
		refs = [][3]int{}
	}
	if limit > 0 && len(refs) > limit {
		refs = refs[:limit]
		limited = true
	}
	return refs, true, limited
}

func peopleTable(lang string) string {
	switch lang {
	case "tc":
		return "PEOPLE_TC"
	case "sc":
		return "PEOPLE_SC"
	default:
		return "PEOPLE"
	}
}

func localizedIndexTable(base, lang string) string {
	if lang == "tc" || lang == "sc" {
		return base + "_" + lang
	}
	return base
}
