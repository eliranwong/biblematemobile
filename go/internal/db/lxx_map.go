package db

import (
	"database/sql"
	"html"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// LXXPair is one Hebrew word and the Septuagint word it translates.
// The numbers are the wh and wl ids already stored on those words.
type LXXPair struct {
	Hebrew     int    `json:"hebrew"`
	Greek      int    `json:"greek"`
	HebrewWord string `json:"hebrewWord"`
	GreekWord  string `json:"greekWord"`
}

// LXXAlignRow is one step in a verse, in reading order.
// Kind is "pair" when the words translate each other, "hebrew" when the
// Hebrew word has no Septuagint partner, and "greek" when the Septuagint
// word has no Hebrew partner.
type LXXAlignRow struct {
	Kind        string   `json:"kind"`
	HebrewID    int      `json:"hebrewId"`
	Hebrew      string   `json:"hebrew"`
	HebrewGloss string   `json:"hebrewGloss"`
	GreekIDs    []int    `json:"greekIds"`
	Greek       []string `json:"greek"`
	GreekGloss  []string `json:"greekGloss"`
}

// LXXMappedVerse is the verse on the other side of a Hebrew–Septuagint link.
// Chapter 0 means this verse has no mapped partner.
type LXXMappedVerse struct {
	Chapter int `json:"chapter"`
	Verse   int `json:"verse"`
}

// ClampLXXConf keeps a pairing threshold inside the scale the mapping uses.
// An empty setting is 50. A higher number keeps only the closer pairs.
func ClampLXXConf(n int) int {
	if n <= 0 {
		return 50
	}
	if n < 30 {
		return 30
	}
	if n > 97 {
		return 97
	}
	return n
}

func lxxMapPath(dataDir string) string {
	return filepath.Join(dataDir, "mapping_BHSA_LXX.sqlite")
}

// LXXHebrewPairs reads the Hebrew–Septuagint word links for one chapter.
// Main and alternate Septuagint editions are both included. Their Greek
// word ids do not overlap. A pair below minConf is left out, and so is a
// word with no partner.
func LXXHebrewPairs(dataDir string, book, chapter, minConf int) []LXXPair {
	if book < 1 || book > 39 || chapter < 1 {
		return nil
	}
	path := lxxMapPath(dataDir)
	if _, err := os.Stat(path); err != nil {
		return nil
	}
	conn, err := OpenReadOnly(path)
	if err != nil {
		return nil
	}
	minConf = ClampLXXConf(minConf)
	seen := map[[2]int]bool{}
	var out []LXXPair
	// A chapter number on the Hebrew page is not always the chapter number on
	// the Septuagint page, so each side is read from the index that matches it.
	queries := []struct {
		table string
		greek bool
	}{
		{"hebrew_to_greek_main", false},
		{"hebrew_to_greek_alternate", false},
		{"greek_main_to_hebrew", true},
		{"greek_alternate_to_hebrew", true},
	}
	for _, q := range queries {
		where := "HebrewBook=? AND HebrewChapter=?"
		if q.greek {
			where = "GreekBook=? AND GreekChapter=?"
		}
		rows, err := conn.Query(`
			SELECT CAST(HebrewWordID AS INTEGER), HebrewWord, CAST(GreekWordID AS INTEGER), GreekWord
			FROM `+q.table+`
			WHERE `+where+`
			  AND CAST(GreekWordID AS INTEGER) > 0
			  AND CAST(HebrewWordID AS INTEGER) > 0
			  AND CAST(Conf AS INTEGER) >= ?`, book, chapter, minConf)
		if err != nil {
			continue
		}
		for rows.Next() {
			var hebrew, greek int
			var hebrewWord, greekWord string
			if err := rows.Scan(&hebrew, &hebrewWord, &greek, &greekWord); err != nil || hebrew < 1 || greek < 1 {
				continue
			}
			key := [2]int{hebrew, greek}
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, LXXPair{Hebrew: hebrew, Greek: greek, HebrewWord: hebrewWord, GreekWord: greekWord})
		}
		_ = rows.Close()
	}
	return out
}

// MapLXXVerse returns the verse that renders this one on the other grid.
// fromLXX means the open verse is Septuagint and the result is the Hebrew verse.
// alternate prefers the alternate Septuagint edition, then the main edition.
func MapLXXVerse(dataDir string, book, chapter, verse int, fromLXX, alternate bool, minConf int) LXXMappedVerse {
	if book < 1 || book > 39 || chapter < 1 || verse < 1 {
		return LXXMappedVerse{}
	}
	path := lxxMapPath(dataDir)
	if _, err := os.Stat(path); err != nil {
		return LXXMappedVerse{}
	}
	conn, err := OpenReadOnly(path)
	if err != nil {
		return LXXMappedVerse{}
	}
	minConf = ClampLXXConf(minConf)
	tables := []string{"hebrew_to_greek_main"}
	if fromLXX {
		tables = []string{"greek_main_to_hebrew"}
	}
	if alternate {
		if fromLXX {
			tables = []string{"greek_alternate_to_hebrew", "greek_main_to_hebrew"}
		} else {
			tables = []string{"hebrew_to_greek_alternate", "hebrew_to_greek_main"}
		}
	}
	for _, table := range tables {
		got, ok := lxxMappedVerse(conn, table, book, chapter, verse, fromLXX, minConf)
		if ok {
			return got
		}
	}
	return LXXMappedVerse{}
}

func lxxMappedVerse(conn *sql.DB, table string, book, chapter, verse int, fromLXX bool, minConf int) (LXXMappedVerse, bool) {
	var q string
	if fromLXX {
		q = `
			SELECT HebrewChapter, HebrewVerse, COUNT(*) n
			FROM ` + table + `
			WHERE GreekBook=? AND GreekChapter=? AND GreekVerse=?
			  AND CAST(HebrewWordID AS INTEGER) > 0
			  AND CAST(Conf AS INTEGER) >= ?
			GROUP BY HebrewChapter, HebrewVerse
			ORDER BY n DESC
			LIMIT 1`
	} else {
		q = `
			SELECT GreekChapter, GreekVerse, COUNT(*) n
			FROM ` + table + `
			WHERE HebrewBook=? AND HebrewChapter=? AND HebrewVerse=?
			  AND CAST(GreekWordID AS INTEGER) > 0
			  AND CAST(Conf AS INTEGER) >= ?
			GROUP BY GreekChapter, GreekVerse
			ORDER BY n DESC
			LIMIT 1`
	}
	var outChapter, outVerse, n int
	if err := conn.QueryRow(q, book, chapter, verse, minConf).Scan(&outChapter, &outVerse, &n); err != nil || outChapter < 1 || outVerse < 1 {
		return LXXMappedVerse{}, false
	}
	return LXXMappedVerse{Chapter: outChapter, Verse: outVerse}, true
}

// LXXBible reports a Septuagint edition, including the English ones.
func LXXBible(name string) bool {
	n := strings.ToUpper(strings.TrimSpace(name))
	return strings.HasPrefix(n, "ARLXX") || strings.HasPrefix(n, "LXX") || strings.HasPrefix(n, "ABT-LXX")
}

// LXXAlternate reports an alternate Septuagint edition.
// Those names end in -a. LXX2 and its interlinear are the alternate Greek text.
func LXXAlternate(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	return strings.HasSuffix(n, "-a") || n == "lxx2" || n == "lxx2i"
}

// LXXMorphSource is the morphologyLXX Source value for the Bibles in a search.
// Alternate is used only when every Septuagint Bible in the list is an alternate edition.
func LXXMorphSource(bibles []string) string {
	sawAlt := false
	sawMain := false
	for _, name := range bibles {
		if !LXXBible(name) {
			continue
		}
		if LXXAlternate(name) {
			sawAlt = true
		} else {
			sawMain = true
		}
	}
	if sawAlt && !sawMain {
		return "alternate"
	}
	return "main"
}

// LXXPartnerHTML is the tooltip line that names the other language.
// A Hebrew word names its Septuagint partners. A Septuagint word names its Hebrew partners.
// hebrewLabel and greekLabel are already in the reader's language.
// morphDB and morphLXX are the morphology files used to put lexicon links under each partner.
func LXXPartnerHTML(dataDir, word, hebrewLabel, greekLabel string, minConf int, morphDB, morphLXX string, available map[string]bool) string {
	side, words := lxxPartnerWords(dataDir, word, minConf)
	if len(words) == 0 {
		return ""
	}
	label := greekLabel
	tag := "grk"
	morphPath := morphLXX
	hebrew := false
	if side == "hebrew" {
		label = hebrewLabel
		tag = "heb"
		morphPath = morphDB
		hebrew = true
	}
	var b strings.Builder
	b.WriteString(`<br><span class="bm-lxx-tip">`)
	b.WriteString(html.EscapeString(label))
	b.WriteString(": ")
	for i, p := range words {
		if i > 0 {
			b.WriteString("<br>")
		}
		b.WriteString("<")
		b.WriteString(tag)
		b.WriteString(">")
		b.WriteString(html.EscapeString(p.text))
		b.WriteString("</")
		b.WriteString(tag)
		b.WriteString(">")
		if line := morphLexiconLine(morphPath, p.id, hebrew, available); line != "" {
			b.WriteString(`<br><span class="bm-lxx-tip-lex">`)
			b.WriteString(line)
			b.WriteString(`</span>`)
		}
	}
	b.WriteString(`</span>`)
	return b.String()
}

type lxxPartner struct {
	id   int
	text string
}

func lxxPartnerWords(dataDir, word string, minConf int) (string, []lxxPartner) {
	kind, id := lxxWordKind(word)
	if kind == "" || id < 1 {
		return "", nil
	}
	path := lxxMapPath(dataDir)
	if _, err := os.Stat(path); err != nil {
		return "", nil
	}
	conn, err := OpenReadOnly(path)
	if err != nil {
		return "", nil
	}
	minConf = ClampLXXConf(minConf)
	var tables []string
	var side, query string
	if kind == "hebrew" {
		side = "greek"
		tables = []string{"hebrew_to_greek_main", "hebrew_to_greek_alternate"}
		query = `SELECT CAST(GreekWordID AS INTEGER), COALESCE(GreekWord, '') FROM %s WHERE HebrewWordID=? AND CAST(GreekWordID AS INTEGER)>0 AND CAST(Conf AS INTEGER)>=? ORDER BY CAST(GreekWordID AS INTEGER)`
	} else {
		side = "hebrew"
		tables = []string{"greek_main_to_hebrew", "greek_alternate_to_hebrew"}
		query = `SELECT CAST(HebrewWordID AS INTEGER), COALESCE(HebrewWord, '') FROM %s WHERE GreekWordID=? AND CAST(HebrewWordID AS INTEGER)>0 AND CAST(Conf AS INTEGER)>=? ORDER BY CAST(HebrewWordID AS INTEGER)`
	}
	var words []lxxPartner
	seen := map[int]bool{}
	for _, table := range tables {
		rows, err := conn.Query(fmtQuery(query, table), id, minConf)
		if err != nil {
			continue
		}
		for rows.Next() {
			var p lxxPartner
			if err := rows.Scan(&p.id, &p.text); err != nil {
				continue
			}
			p.text = strings.TrimSpace(p.text)
			if p.id < 1 || p.text == "" || seen[p.id] {
				continue
			}
			seen[p.id] = true
			words = append(words, p)
		}
		_ = rows.Close()
	}
	return side, words
}

func fmtQuery(q, table string) string {
	return strings.Replace(q, "%s", table, 1)
}

func lxxWordKind(word string) (string, int) {
	word = strings.TrimSpace(strings.ToLower(word))
	kind := ""
	switch {
	case strings.HasPrefix(word, "wh"):
		kind = "hebrew"
		word = strings.TrimPrefix(word, "wh")
	case strings.HasPrefix(word, "wl"):
		kind = "greek"
		word = strings.TrimPrefix(word, "wl")
	default:
		return "", 0
	}
	id, err := strconv.Atoi(word)
	if err != nil || id < 1 {
		return "", 0
	}
	return kind, id
}

type lxxSlot struct {
	id       int
	text     string
	link     int
	linkText string
	conf     int
}

// LXXVerseAlign lays a Hebrew verse beside the Septuagint verse it renders.
// fromLXX means book/chapter/verse are already the Septuagint numbers.
// alternate prefers the alternate edition, then the main edition.
// A pair below minConf is treated as no partner.
func LXXVerseAlign(dataDir, hebMorph, grkMorph string, book, chapter, verse int, fromLXX, alternate bool, minConf int) []LXXAlignRow {
	if book < 1 || book > 39 || chapter < 1 || verse < 1 {
		return nil
	}
	minConf = ClampLXXConf(minConf)
	mapped := MapLXXVerse(dataDir, book, chapter, verse, fromLXX, alternate, minConf)
	if mapped.Chapter < 1 {
		return nil
	}
	hb, hc, hv := book, chapter, verse
	gb, gc, gv := book, mapped.Chapter, mapped.Verse
	if fromLXX {
		hb, hc, hv = book, mapped.Chapter, mapped.Verse
		gb, gc, gv = book, chapter, verse
	}
	path := lxxMapPath(dataDir)
	conn, err := OpenReadOnly(path)
	if err != nil {
		return nil
	}
	hebTables := []string{"hebrew_to_greek_main"}
	grkTables := []string{"greek_main_to_hebrew"}
	if alternate {
		hebTables = []string{"hebrew_to_greek_alternate", "hebrew_to_greek_main"}
		grkTables = []string{"greek_alternate_to_hebrew", "greek_main_to_hebrew"}
	}
	hebrew := lxxVerseSlots(conn, hebTables, true, hb, hc, hv)
	greek := lxxVerseSlots(conn, grkTables, false, gb, gc, gv)
	if len(hebrew) == 0 && len(greek) == 0 {
		return nil
	}
	rows := mergeLXXAlign(hebrew, greek, minConf)
	fillAlignGloss(rows, hebMorph, grkMorph)
	return rows
}

func lxxVerseSlots(conn *sql.DB, tables []string, hebrewSide bool, book, chapter, verse int) []lxxSlot {
	for i, table := range tables {
		slots := readLXXSlots(conn, table, hebrewSide, book, chapter, verse)
		if len(slots) > 0 || i == len(tables)-1 {
			return slots
		}
	}
	return nil
}

func readLXXSlots(conn *sql.DB, table string, hebrewSide bool, book, chapter, verse int) []lxxSlot {
	var q string
	if hebrewSide {
		q = `SELECT CAST(HebrewWordID AS INTEGER), HebrewWord, COALESCE(CAST(GreekWordID AS INTEGER), 0), GreekWord, COALESCE(CAST(Conf AS INTEGER), 0)
			FROM ` + table + `
			WHERE HebrewBook=? AND HebrewChapter=? AND HebrewVerse=?
			ORDER BY CAST(HebrewWordID AS INTEGER), COALESCE(CAST(GreekWordID AS INTEGER), 0)`
	} else {
		q = `SELECT CAST(GreekWordID AS INTEGER), GreekWord, COALESCE(CAST(HebrewWordID AS INTEGER), 0), HebrewWord, COALESCE(CAST(Conf AS INTEGER), 0)
			FROM ` + table + `
			WHERE GreekBook=? AND GreekChapter=? AND GreekVerse=?
			ORDER BY CAST(GreekWordID AS INTEGER), COALESCE(CAST(HebrewWordID AS INTEGER), 0)`
	}
	rows, err := conn.Query(q, book, chapter, verse)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []lxxSlot
	for rows.Next() {
		var slot lxxSlot
		if err := rows.Scan(&slot.id, &slot.text, &slot.link, &slot.linkText, &slot.conf); err != nil || slot.id < 1 {
			continue
		}
		out = append(out, slot)
	}
	return out
}

type lxxGroup struct {
	id       int
	text     string
	partners []lxxSlot
}

func mergeLXXAlign(hebrew, greek []lxxSlot, minConf int) []LXXAlignRow {
	var groups []lxxGroup
	index := map[int]int{}
	for _, slot := range hebrew {
		i, ok := index[slot.id]
		if !ok {
			index[slot.id] = len(groups)
			groups = append(groups, lxxGroup{id: slot.id, text: strings.TrimSpace(slot.text)})
			i = len(groups) - 1
		}
		if groups[i].text == "" {
			groups[i].text = strings.TrimSpace(slot.text)
		}
		if slot.link > 0 && slot.conf >= minConf {
			groups[i].partners = append(groups[i].partners, slot)
		}
	}
	used := map[int]bool{}
	for _, g := range groups {
		for _, p := range g.partners {
			used[p.link] = true
		}
	}
	var only []lxxSlot
	seenGreek := map[int]bool{}
	for _, slot := range greek {
		if used[slot.id] || seenGreek[slot.id] {
			continue
		}
		if slot.link > 0 && slot.conf >= minConf {
			continue
		}
		seenGreek[slot.id] = true
		only = append(only, slot)
	}
	var rows []LXXAlignRow
	gi := 0
	for _, g := range groups {
		next := 0
		if len(g.partners) > 0 {
			next = g.partners[0].link
		}
		if next > 0 {
			for gi < len(only) && only[gi].id < next {
				rows = append(rows, greekGapRow(only[gi]))
				gi++
			}
		}
		rows = append(rows, hebrewGroupRow(g, greek))
	}
	for ; gi < len(only); gi++ {
		rows = append(rows, greekGapRow(only[gi]))
	}
	return rows
}

func hebrewGroupRow(g lxxGroup, greek []lxxSlot) LXXAlignRow {
	greekText := map[int]string{}
	for _, slot := range greek {
		if strings.TrimSpace(slot.text) != "" {
			greekText[slot.id] = strings.TrimSpace(slot.text)
		}
	}
	if len(g.partners) == 0 {
		return LXXAlignRow{Kind: "hebrew", HebrewID: g.id, Hebrew: g.text, Greek: []string{}, GreekIDs: []int{}, GreekGloss: []string{}}
	}
	row := LXXAlignRow{Kind: "pair", HebrewID: g.id, Hebrew: g.text}
	seen := map[int]bool{}
	for _, p := range g.partners {
		if seen[p.link] {
			continue
		}
		seen[p.link] = true
		text := greekText[p.link]
		if text == "" {
			text = strings.TrimSpace(p.linkText)
		}
		row.GreekIDs = append(row.GreekIDs, p.link)
		row.Greek = append(row.Greek, text)
	}
	return row
}

func greekGapRow(slot lxxSlot) LXXAlignRow {
	return LXXAlignRow{
		Kind:       "greek",
		GreekIDs:   []int{slot.id},
		Greek:      []string{strings.TrimSpace(slot.text)},
		GreekGloss: []string{},
	}
}

func fillAlignGloss(rows []LXXAlignRow, hebMorph, grkMorph string) {
	var hebIDs, grkIDs []int
	for _, row := range rows {
		if row.HebrewID > 0 {
			hebIDs = append(hebIDs, row.HebrewID)
		}
		grkIDs = append(grkIDs, row.GreekIDs...)
	}
	heb := morphGloss(hebMorph, hebIDs, "Translation", true)
	grk := morphGloss(grkMorph, grkIDs, "LiteralTranslation", false)
	for i := range rows {
		if rows[i].HebrewID > 0 {
			rows[i].HebrewGloss = heb[rows[i].HebrewID]
		}
		for _, id := range rows[i].GreekIDs {
			rows[i].GreekGloss = append(rows[i].GreekGloss, grk[id])
		}
	}
}

func morphGloss(path string, ids []int, column string, hebrew bool) map[int]string {
	out := map[int]string{}
	if path == "" || len(ids) == 0 {
		return out
	}
	if _, err := os.Stat(path); err != nil {
		return out
	}
	conn, err := OpenReadOnly(path)
	if err != nil {
		return out
	}
	cond := "WordID=?"
	if hebrew {
		cond = "WordID=? AND Book<40"
	}
	q := "SELECT " + column + " FROM morphology WHERE " + cond + " LIMIT 1"
	fallback := ""
	if !hebrew {
		fallback = "SELECT Interlinear FROM morphology WHERE WordID=? LIMIT 1"
	}
	for _, id := range ids {
		if _, ok := out[id]; ok {
			continue
		}
		var text string
		if err := conn.QueryRow(q, id).Scan(&text); err != nil || strings.TrimSpace(text) == "" {
			if fallback != "" {
				_ = conn.QueryRow(fallback, id).Scan(&text)
			}
		}
		out[id] = strings.TrimSpace(text)
	}
	return out
}
