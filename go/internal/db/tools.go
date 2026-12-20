package db

import (
	"database/sql"
	"fmt"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"BibleMateMobile/internal/parser"
	"golang.org/x/text/unicode/norm"
)

type MorphWord struct {
	WordID          int    `json:"word_id"`
	ClauseID        int    `json:"clause_id"`
	Book            int    `json:"b"`
	Chapter         int    `json:"c"`
	Verse           int    `json:"v"`
	Word            string `json:"word"`
	LexicalEntry    string `json:"lexical_entry"`
	MorphologyCode  string `json:"morphology_code"`
	Morphology      string `json:"morphology"`
	Lexeme          string `json:"lexeme"`
	Transliteration string `json:"transliteration"`
	Pronunciation   string `json:"pronunciation"`
	Interlinear     string `json:"interlinear"`
	Translation     string `json:"translation"`
	Gloss           string `json:"gloss"`
}

func FetchCommentary(dbPath string, b, c, v int, lang string) string {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return ""
	}
	cols := tableColumns(conn, "Commentary")
	if cols["Scripture"] {
		var scripture string
		if err := conn.QueryRow("SELECT Scripture FROM Commentary WHERE Book=? AND Chapter=? LIMIT 1", b, c).Scan(&scripture); err != nil || scripture == "" {
			return ""
		}
		scripture = commentarySectionsForVerses(scripture, b, c, []int{v})
		return prepareVerseCommentary(dbPath, scripture, lang, b, c)
	}
	if v > 0 && cols["Verse"] && cols["Content"] {
		var content string
		if err := conn.QueryRow("SELECT Content FROM Commentary WHERE Book=? AND Chapter=? AND Verse=? LIMIT 1", b, c, v).Scan(&content); err == nil && content != "" {
			return prepareVerseCommentary(dbPath, content, lang, b, c)
		}
	}
	if !cols["Verse"] || !cols["Content"] {
		return ""
	}
	rows, err := conn.Query("SELECT Verse, Content FROM Commentary WHERE Book=? AND Chapter=? ORDER BY Verse", b, c)
	if err != nil {
		return ""
	}
	defer rows.Close()
	var sb strings.Builder
	for rows.Next() {
		var vs int
		var txt string
		if err := rows.Scan(&vs, &txt); err != nil || txt == "" {
			continue
		}
		sb.WriteString(fmt.Sprintf(`<div class="q-mb-sm"><vid id="v%d.%d.%d">%d</vid> %s</div>`, b, c, vs, vs, prepareVerseCommentary(dbPath, txt, lang, b, c)))
	}
	return sb.String()
}

func tableColumns(conn *sql.DB, table string) map[string]bool {
	cols := map[string]bool{}
	rows, err := conn.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return cols
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt any
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil {
			cols[name] = true
		}
	}
	return cols
}

var (
	commentaryHRRe    = regexp.MustCompile(`(?i)<hr\s*/?>`)
	commentaryVidHRRe = regexp.MustCompile(`(?i)(<vid\b[^>]*>\s*</vid>)\s*<hr\s*/?>`)
)

func commentarySectionsForVerse(scripture string, b, c, v int) string {
	return commentarySectionsForVerses(scripture, b, c, []int{v})
}

// commentarySectionsForVerses keeps each note that cites any of the verses.
// A note that lists several verse markers is returned once, which is how a
// range such as John 3:1-2 reads in the Biblical Illustrator.
func commentarySectionsForVerses(scripture string, b, c int, verses []int) string {
	needles := map[string]struct{}{}
	for _, v := range verses {
		if v <= 0 {
			return scripture
		}
		needles[fmt.Sprintf(`id="v%d.%d.%d"`, b, c, v)] = struct{}{}
	}
	if len(needles) == 0 {
		return scripture
	}
	scripture = commentaryVidHRRe.ReplaceAllString(scripture, "<hr>$1")
	type commentaryPiece struct {
		text string
		keep bool
	}
	var pieces []commentaryPiece
	seen := map[string]struct{}{}
	for _, part := range commentaryHRRe.Split(scripture, -1) {
		if strings.TrimSpace(part) == "" {
			continue
		}
		if _, ok := seen[part]; ok {
			continue
		}
		seen[part] = struct{}{}
		keep := false
		for needle := range needles {
			if strings.Contains(part, needle) {
				keep = true
				break
			}
		}
		pieces = append(pieces, commentaryPiece{text: part, keep: keep})
	}
	// Calvin, Lange, and the Expositor’s Greek Testament put the footnote after
	// the next divider. The verse section only holds the number. Keep the
	// section that the number points at, and leave the other verses out.
	targets := map[string]struct{}{}
	for _, piece := range pieces {
		if !piece.keep {
			continue
		}
		for _, id := range commentaryHashTargets(piece.text) {
			targets[id] = struct{}{}
		}
	}
	if len(targets) > 0 {
		for i := range pieces {
			if pieces[i].keep {
				continue
			}
			if commentaryHasAnchor(pieces[i].text, targets) {
				pieces[i].keep = true
			}
		}
	}
	var kept []string
	for _, piece := range pieces {
		if piece.keep {
			kept = append(kept, piece.text)
		}
	}
	return strings.Join(kept, "<hr>")
}

var commentaryHashRe = regexp.MustCompile(`(?i)\bhref\s*=\s*["']#([^"'#\s][^"']{0,80})["']`)

func commentaryHashTargets(part string) []string {
	if !strings.Contains(part, `href="#`) && !strings.Contains(part, `href='#`) {
		return nil
	}
	matches := commentaryHashRe.FindAllStringSubmatch(part, -1)
	if len(matches) == 0 {
		return nil
	}
	out := make([]string, 0, len(matches))
	seen := map[string]struct{}{}
	for _, match := range matches {
		id := match[1]
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func commentaryHasAnchor(part string, ids map[string]struct{}) bool {
	if !strings.Contains(part, "name=") && !strings.Contains(part, "id=") && !strings.Contains(part, "NAME=") && !strings.Contains(part, "ID=") {
		return false
	}
	for id := range ids {
		if strings.Contains(part, `name="`+id+`"`) || strings.Contains(part, `name='`+id+`'`) || strings.Contains(part, `id="`+id+`"`) || strings.Contains(part, `id='`+id+`'`) {
			return true
		}
	}
	return false
}

// FetchCommentarySpan loads one chapter and keeps the notes for the given verses.
// A stored note that names more than one of those verses is included once.
func FetchCommentarySpan(dbPath string, b, c int, verses []int, lang string) string {
	positive := make([]int, 0, len(verses))
	for _, v := range verses {
		if v > 0 {
			positive = append(positive, v)
		}
	}
	if len(positive) == 0 {
		return FetchCommentary(dbPath, b, c, 0, lang)
	}
	if len(positive) == 1 {
		return FetchCommentary(dbPath, b, c, positive[0], lang)
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return ""
	}
	cols := tableColumns(conn, "Commentary")
	if cols["Scripture"] {
		var scripture string
		if err := conn.QueryRow("SELECT Scripture FROM Commentary WHERE Book=? AND Chapter=? LIMIT 1", b, c).Scan(&scripture); err != nil || scripture == "" {
			return ""
		}
		scripture = commentarySectionsForVerses(scripture, b, c, positive)
		return prepareVerseCommentary(dbPath, scripture, lang, b, c)
	}
	if !cols["Verse"] || !cols["Content"] {
		return ""
	}
	var parts []string
	for _, v := range positive {
		var content string
		if err := conn.QueryRow("SELECT Content FROM Commentary WHERE Book=? AND Chapter=? AND Verse=? LIMIT 1", b, c, v).Scan(&content); err != nil || content == "" {
			continue
		}
		parts = append(parts, prepareVerseCommentary(dbPath, content, lang, b, c))
	}
	return strings.Join(parts, "\n\n<hr>\n\n")
}

var aiFollowUpRes = []*regexp.Regexp{
	regexp.MustCompile(`(?s)\n---\s*\n\s*(?:[✅📌📜💡]\s*)?If you(?:[’']d| would| want| like| wish).*$`),
	regexp.MustCompile(`(?s)\n{2,}(?:[✅📌📜💡]\s*)?If you(?:[’']d| would| want| like| wish).*$`),
	regexp.MustCompile(`(?s)\s*Would you like me to.*$`),
	regexp.MustCompile(`(?s)\s*你(?:要|需要)我.{0,160}$`),
	regexp.MustCompile(`(?s)\n---\s*\n\s*(?:[✅📌📜💡]\s*)?如果[你您]願意.*$`),
	regexp.MustCompile(`(?s)\n---\s*\n\s*(?:[✅📌📜💡]\s*)?如果[你您]愿意.*$`),
	regexp.MustCompile(`(?s)\n---\s*\n\s*(?:[✅📌📜💡]\s*)?如果[你您]需要.*$`),
	regexp.MustCompile(`(?s)\n---\s*\n\s*(?:[✅📌📜💡]\s*)?若[你您]願意.*$`),
	regexp.MustCompile(`(?s)\n---\s*\n\s*(?:[✅📌📜💡]\s*)?若[你您]愿意.*$`),
	regexp.MustCompile(`(?s)\n---\s*\n\s*是否希望我.*$`),
}

// aiLeadRe drops the model's opening offer under the commentary title.
var aiLeadRe = regexp.MustCompile(`(?s)^((?:#)[^\n]*\n+)\s*(?:Alright|Certainly|Let us|Let’s|Let me|Let's|Here is a detailed|以下是|好的).*?\n---\s*\n+`)

// summaryLeadRes drops the model's opening offer and keeps the first heading mark.
var summaryLeadRes = []*regexp.Regexp{
	regexp.MustCompile(`(?s)^Alright\s*.*?(#)`),
	regexp.MustCompile(`(?s)^好的，我[將會]為[你您]?\s*.*?(#)`),
	regexp.MustCompile(`(?s)^好的，我[将会]为[你您]?\s*.*?(#)`),
	regexp.MustCompile(`(?s)^(?:Certainly|Below is)\s*.*?(#)`),
	regexp.MustCompile(`(?s)^以下是.*?\n---\s*\n+(#)`),
}

func cleanChapterSummary(content string) string {
	if strings.TrimSpace(content) == "[NO_CONTENT]" {
		return ""
	}
	for _, re := range summaryLeadRes {
		if re.MatchString(content) {
			content = re.ReplaceAllString(content, "$1")
			break
		}
	}
	for _, re := range aiFollowUpRes {
		content = re.ReplaceAllString(content, "")
	}
	return strings.TrimSpace(content)
}

// zachStoredRe matches Zach. 12:10 stored as a link to the commentary's own book.
// The label is only the verse, so the book is Zechariah. Job 2:5 beside the name stays.
var zachStoredRe = regexp.MustCompile(`(?i)(Zach\.\s*<ref\b[^>]*onclick=["']bcv\()\d+,\s*(\d+),\s*(\d+)(\)["'][^>]*>)(\d{1,3}:\d{1,3}(?:[-–]\d{1,3})?)(</ref>)`)

func repairZachariahStoredLinks(s string) string {
	if !strings.Contains(s, "Zach.") {
		return s
	}
	return zachStoredRe.ReplaceAllStringFunc(s, func(m string) string {
		p := zachStoredRe.FindStringSubmatch(m)
		if len(p) != 7 {
			return m
		}
		chapter, _ := strconv.Atoi(p[2])
		verse, _ := strconv.Atoi(p[3])
		if !verseInBook(38, chapter, verse) {
			return m
		}
		return p[1] + "38," + p[2] + "," + p[3] + p[4] + p[5] + p[6]
	})
}

// namedStoredRe matches a book name whose verse was stored under the commentary's
// own book, as in 2 Macc. 2:8 opening Acts 2:8. The label is only the verse.
var namedStoredRe = regexp.MustCompile(`(?i)(^|[^A-Za-z0-9])((?:[1-4]\s*[A-Za-z]{1,12})|[A-Za-z]{3,14})\.?\s*(<ref\b[^>]*onclick=["']bcv\()(\d+),\s*(\d+),\s*(\d+)(\)["'][^>]*>)(\d{1,3}:\d{1,3}(?:[-–]\d{1,3})?)(</ref>)`)

func storedNameBook(name string) (int, bool) {
	name = strings.TrimSpace(name)
	if n, ok := parser.LookupBook(name); ok {
		return n, true
	}
	if compact := strings.ReplaceAll(name, " ", ""); compact != name {
		if n, ok := parser.LookupBook(compact); ok {
			return n, true
		}
	}
	fields := strings.Fields(name)
	if len(fields) == 2 && len(fields[0]) == 1 && fields[0][0] >= '1' && fields[0][0] <= '4' {
		n := int(fields[0][0] - '0')
		switch strings.ToLower(fields[1]) {
		case "macc", "mac", "maccab":
			return 80 + n, true
		case "p":
			if n == 1 {
				return 60, true
			}
			if n == 2 {
				return 61, true
			}
		case "c":
			if n == 1 {
				return 46, true
			}
			if n == 2 {
				return 47, true
			}
		case "esd", "esdr":
			switch n {
			case 1, 3:
				return 76, true
			case 2, 4:
				return 77, true
			}
		}
	}
	if strings.EqualFold(name, "Zach") {
		return 38, true
	}
	return 0, false
}

// storedVerseBook reads Ecc as Sirach in these stored notes, and Jud as Jude,
// Judith, or Judges. A Testament of Judah stays unresolved.
func storedVerseBook(s string, at int, name string, chapter, verse int) (int, bool) {
	switch strings.ToLower(name) {
	case "ecc", "eccl", "eccles":
		if verseInBook(87, chapter, verse) {
			return 87, true
		}
		return 0, false
	case "jud":
		if storedJudClassical(s, at) {
			return 0, false
		}
		if chapter <= 1 && verseInBook(65, chapter, verse) {
			return 65, true
		}
		if chapter > 16 && verseInBook(7, chapter, verse) {
			return 7, true
		}
		if chapter >= 2 && verseInBook(80, chapter, verse) {
			return 80, true
		}
		return 0, false
	}
	return storedNameBook(name)
}

// psSolStoredRe is Ps. Sol. 9:9 stored under the commentary's own book.
var psSolStoredRe = regexp.MustCompile(`(?i)(\bPs{1,2}\.?\s+Sol\.?\s*)(<ref\b[^>]*onclick=["']bcv\()(\d+)(,\s*\d+,\s*\d+)(\)["'][^>]*>)(\d{1,3}:\d{1,3}(?:[-–]\d{1,3})?)(</ref>)`)

func repairPsalmsOfSolomonStored(s string) string {
	if !strings.Contains(strings.ToLower(s), "sol") {
		return s
	}
	return psSolStoredRe.ReplaceAllStringFunc(s, func(m string) string {
		p := psSolStoredRe.FindStringSubmatch(m)
		if len(p) != 8 {
			return m
		}
		chapter, verse := 0, 0
		fmt.Sscanf(strings.Trim(p[4], " ,)"), "%d,%d", &chapter, &verse)
		if !psalmsSolomonVerseOK(chapter, verse) {
			return p[1] + p[6]
		}
		return p[1] + p[2] + "90" + p[4] + p[5] + p[6] + p[7]
	})
}

// ibidRe is "ib. 21:2" after Revelation 19:7, stored as the commentary's own book.
var ibidRe = regexp.MustCompile(`(?i)(^|[^A-Za-z])(ib(?:id)?\.\s*<ref\b[^>]*onclick=["']bcv\()(\d+)(,\s*\d+,\s*\d+\))`)
var prevBcvRe = regexp.MustCompile(`bcv\((\d+)\s*,`)

func repairIbidLinks(s string) string {
	low := strings.ToLower(s)
	if !strings.Contains(low, "ib.") && !strings.Contains(low, "ibid.") {
		return s
	}
	matches := ibidRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || len(m) < 10 {
			continue
		}
		stored, _ := strconv.Atoi(s[m[6]:m[7]])
		chapter, verse := 0, 0
		fmt.Sscanf(strings.Trim(s[m[8]:m[9]], " ,)"), "%d,%d", &chapter, &verse)
		prev := previousBcvBook(s[:m[4]])
		if prev == 0 || prev == stored || !verseInBook(prev, chapter, verse) {
			continue
		}
		b.WriteString(s[last:m[6]])
		b.WriteString(strconv.Itoa(prev))
		last = m[7]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

func previousBcvBook(s string) int {
	matches := prevBcvRe.FindAllStringSubmatch(s, -1)
	if len(matches) == 0 {
		return 0
	}
	n, _ := strconv.Atoi(matches[len(matches)-1][1])
	return n
}

// gospRe is "Gosp. 1:1" in the notes on 1 John, stored as the epistle.
var gospRe = regexp.MustCompile(`(?i)(Gosp\.?\s*<ref\b[^>]*onclick=["']bcv\()\d+(,\s*\d+,\s*\d+\))`)

func repairGospelAbbreviation(s string, book int) string {
	if book < 62 || book > 64 || !strings.Contains(s, "Gosp") {
		return s
	}
	return gospRe.ReplaceAllStringFunc(s, func(m string) string {
		p := gospRe.FindStringSubmatch(m)
		if len(p) != 3 {
			return m
		}
		chapter, verse := 0, 0
		fmt.Sscanf(strings.Trim(p[2], " ,)"), "%d,%d", &chapter, &verse)
		if !verseInBook(43, chapter, verse) {
			return m
		}
		return p[1] + "43" + p[2]
	})
}

// classicalLocusRe matches a church father or a classical book whose section was
// stored as a Bible verse, such as Horace, Epistles 1.16 opening Matthew 1:16.
var classicalLocusRes = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(Tertull(?:ian)?\.?\s+c\.\s*)<ref\b[^>]*>([^<]*)</ref>`),
	regexp.MustCompile(`(?i)(Pausanias,\s+v\.\s*)<ref\b[^>]*>([^<]*)</ref>(\s*,\s*)<ref\b[^>]*>([^<]*)</ref>`),
	regexp.MustCompile(`(?i)(Cicero,\s*<i>[^<]*</i>,\s*v\.\s*)<ref\b[^>]*>([^<]*)</ref>`),
	regexp.MustCompile(`(?i)(Hor\.\s+Epist\.\s*)<ref\b[^>]*>([^<]*)</ref>`),
	regexp.MustCompile(`(?i)(Euseb\.?\s+Hist\.\s*Ecc\.?\s*)<ref\b[^>]*>([^<]*)</ref>`),
}

func repairClassicalLoci(s string) string {
	if !strings.Contains(s, "<ref") {
		return s
	}
	for i, re := range classicalLocusRes {
		if !re.MatchString(s) {
			continue
		}
		if i == 1 {
			s = re.ReplaceAllString(s, "$1$2$3$4")
			continue
		}
		s = re.ReplaceAllString(s, "$1$2")
	}
	return s
}

// josephusLocusRe matches Josephus, War or Antiquities, whose section was stored
// as a Bible verse. Jos. B. J. v. 6 was opening Luke 19:6.
var josephusLocusRe = regexp.MustCompile(`(?i)(Jos(?:ephus|eph)?\.?,?\s*\(?\s*(?:B\.\s*J\.|Antt?\.),?\s*(?:v\.\s*)?|Jos(?:ephus|eph)?\.?,?\s*<i>\s*Ant\.\s*</i>,?\s*[ivxlcdm]+\.,?\s*v\.\s*)<ref\b[^>]*>([^<]*)</ref>((?:\s*[.,]\s*<ref\b[^>]*>(\d+)</ref>)?)`)

func repairJosephusLoci(s string) string {
	if !strings.Contains(s, "Jos") && !strings.Contains(s, "jos") {
		return s
	}
	return josephusLocusRe.ReplaceAllStringFunc(s, func(m string) string {
		p := josephusLocusRe.FindStringSubmatch(m)
		if len(p) != 5 {
			return m
		}
		out := p[1] + p[2]
		if p[4] != "" {
			sep := p[3]
			if i := strings.Index(sep, "<"); i >= 0 {
				sep = sep[:i]
			}
			out += sep + p[4]
		}
		return out
	})
}

// volumeLocusRe matches a classical book number, as in Herodotus v. 21 or
// Xenophon, Anabasis v. 6, stored as the commentary's own verse.
var volumeLocusRe = regexp.MustCompile(`(?i)((?:Herod|Plin|Polyb|Thuc|Hal)\.[,]?|Strom[.,]|Herodian,?|Nat\.\s*Hist\.|Xen\.\s+(?:Cyr|Anab|Hell)\.|H\.\s*E\.|Pliny,|Barnab?\.?,?|Aboth,|Enoch|Ptolem\.|Ptol\.|Ptolemy,|Diod\.?\s*Sic\.|Polit\.|Pyth\.)\s+v\.\s*<ref\b[^>]*>([^<]*)</ref>((?:\s*[.,]\s*<ref\b[^>]*>(\d+)</ref>)?)`)

func repairVolumeLoci(s string) string {
	if !strings.Contains(s, "v.") && !strings.Contains(s, "V.") {
		return s
	}
	return volumeLocusRe.ReplaceAllStringFunc(s, func(m string) string {
		p := volumeLocusRe.FindStringSubmatch(m)
		if len(p) != 5 {
			return m
		}
		out := p[1] + " v. " + p[2]
		if p[4] != "" {
			sep := p[3]
			if i := strings.Index(sep, "<"); i >= 0 {
				sep = sep[:i]
			}
			out += sep + p[4]
		}
		return out
	})
}

// judeVerseRe matches "Jude v. 24" stored as the commentary's own chapter.
var judeVerseRe = regexp.MustCompile(`(?i)(Jude\s+v\.\s*<ref\b[^>]*onclick=["']bcv\()\d+,\s*\d+,\s*(\d+)(\))`)

func repairJudeVerses(s string) string {
	if !strings.Contains(s, "Jude") && !strings.Contains(s, "jude") {
		return s
	}
	return judeVerseRe.ReplaceAllStringFunc(s, func(m string) string {
		p := judeVerseRe.FindStringSubmatch(m)
		if len(p) != 4 {
			return m
		}
		verse, _ := strconv.Atoi(p[2])
		if !verseInBook(65, 1, verse) {
			return m
		}
		return p[1] + "65,1," + p[2] + p[3]
	})
}

// uninstalledBookRe matches Jubilees or 1 Enoch stored as the commentary's own
// verse. Those books are not installed. Jub. 5:6 was opening 1 Peter 5:6.
var uninstalledBookRe = regexp.MustCompile(`(?i)((?:^|[^A-Za-z])(?:1\s+)?(?:Apoc\.?\s*Bar|Jub|Enoch)\.?,?\s*(?:v\.\s*)?)<ref\b[^>]*onclick="bcv\(\d+,\d+,\d+\)"[^>]*>(\d{1,3}(?::\d{1,3}(?:[-–]\d{1,3})?)?)</ref>`)

func repairUninstalledBookCites(s string) string {
	if !strings.Contains(s, "Jub") && !strings.Contains(s, "Enoch") && !strings.Contains(s, "jub") && !strings.Contains(s, "enoch") && !strings.Contains(s, "Apoc") && !strings.Contains(s, "apoc") {
		return s
	}
	return uninstalledBookRe.ReplaceAllString(s, "$1$2")
}

func storedJudClassical(s string, at int) bool {
	from := at - 48
	if from < 0 {
		from = 0
	}
	pre := strings.ToLower(s[from:at])
	return strings.Contains(pre, "test") || strings.Contains(pre, "patr") || strings.Contains(pre, "judith") || strings.Contains(pre, "bell")
}

func repairNamedVerseLinks(s string) string {
	if !strings.Contains(s, "bcv(") {
		return s
	}
	matches := namedStoredRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || len(m) < 20 {
			continue
		}
		name := strings.TrimSpace(s[m[4]:m[5]])
		if strings.EqualFold(name, "jud") && storedJudClassical(s, m[4]) {
			b.WriteString(s[last:m[6]])
			b.WriteString(s[m[16]:m[17]])
			last = m[19]
			continue
		}
		book, _ := strconv.Atoi(s[m[8]:m[9]])
		chapter, _ := strconv.Atoi(s[m[10]:m[11]])
		verse, _ := strconv.Atoi(s[m[12]:m[13]])
		want, ok := storedVerseBook(s, m[4], name, chapter, verse)
		if ok && want != book && verseInBook(want, chapter, verse) {
			b.WriteString(s[last:m[8]])
			b.WriteString(strconv.Itoa(want))
			last = m[9]
			continue
		}
		if ok && want != book {
			b.WriteString(s[last:m[6]])
			b.WriteString(s[m[16]:m[17]])
			last = m[19]
		}
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

func prepareVerseCommentary(dbPath, content, lang string, b, c int) string {
	base := strings.TrimSuffix(filepath.Base(dbPath), ".commentary")
	base = strings.TrimPrefix(base, "c")
	content = parser.KeepWordSpaces(content)
	content = rewriteSelfDictLinks(content, siblingLexicon(dbPath, "TBESG"), siblingLexicon(dbPath, "BDB"))
	content = repairManIe(content)
	content = repairIeAbbreviation(content)
	content = repairShortWordsStoredAsBooks(content)
	content = repairDoubleEntities(content)
	content = repairBrokenCommentaryAnchors(content, lang)
	content = repairZachariahStoredLinks(content)
	content = repairNamedVerseLinks(content)
	content = repairPsalmsOfSolomonStored(content)
	content = repairIbidLinks(content)
	content = repairGospelAbbreviation(content, b)
	content = linkColonHyphenCitations(content, lang)
	content = linkBareCommentaryRefs(content, lang)
	content = introMarkerRe.ReplaceAllString(content, `$1></vid>`)
	content = linkSameChapterVerses(content, b, c)
	content = linkParentVerseMarks(content, b, c)
	content = linkCommaVerseMarks(content, b, c)
	content = linkSameBookChapters(content, b)
	content = linkSameBookRomanChapters(content, b)
	content = linkRomanBookChapters(content, b)
	content = repairLanguageMarkers(content)
	content = closeLanguageSpans(content)
	if base == "AIC" || base == "AICTC" || base == "AICSC" {
		content = aiLeadRe.ReplaceAllString(content, "$1")
		for _, re := range aiFollowUpRes {
			content = re.ReplaceAllString(content, "")
		}
		content = linkAIVerseMarkers(content, b, c)
		content = linkSummaryVerseRefs(content, b)
		return linkCitationContinuations(strings.TrimSpace(finishCommentaryLinks(content)))
	}
	vp := parser.NewVerseParser(lang)
	vp.HebrewPsalms = hebrewPsalmCommentary(base)
	content = linkCitationContinuations(vp.ParseText(finishCommentaryLinks(content)))
	// "Cf. 6:51, 10:11" and "at 17:5" name another verse of the book being read.
	content = linkAISameBookRefs(content, b)
	return linkCitationContinuations(content)
}

// hebrewPsalmCommentary is a commentary that numbers a psalm the way the Hebrew
// text does, counting the title. Keil and Delitzsch, Lange, and the Pulpit
// Commentary do. Gill, Barnes, and Henry keep the English verse numbers.
func hebrewPsalmCommentary(base string) bool {
	switch base {
	case "KD", "Lange", "Pulpit":
		return true
	}
	return false
}

var selfDictRe = regexp.MustCompile(`(?is)<a\s+href=['"]dict://SELF\.([^'"]*)['"]\s*>(.*?)</a>`)
var greekHeadRe = regexp.MustCompile(`<grk>([^<]*)</grk>`)
var plainStrongRe = regexp.MustCompile(`^G\d+$`)

func siblingLexicon(commentaryPath, name string) string {
	if commentaryPath == "" || name == "" {
		return ""
	}
	path := filepath.Join(filepath.Dir(filepath.Dir(commentaryPath)), "lexicons", name+".lexicon")
	if _, err := os.Stat(path); err != nil {
		return ""
	}
	return path
}

func foldLetters(s string) string {
	s = norm.NFD.String(s)
	var b strings.Builder
	space := false
	for _, r := range s {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if unicode.IsLetter(r) {
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			space = false
			b.WriteRune(unicode.ToLower(r))
			continue
		}
		if unicode.IsSpace(r) || r == '-' {
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}

func hasHebrew(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Hebrew, r) {
			return true
		}
	}
	return false
}

var greekHeadCache struct {
	sync.Mutex
	path  string
	heads map[string][]string
}

func greekHeadsFor(path string) map[string][]string {
	greekHeadCache.Lock()
	defer greekHeadCache.Unlock()
	if greekHeadCache.path == path && greekHeadCache.heads != nil {
		return greekHeadCache.heads
	}
	greekHeadCache.path = path
	greekHeadCache.heads = loadGreekHeadwords(path)
	return greekHeadCache.heads
}

func loadGreekHeadwords(path string) map[string][]string {
	out := map[string][]string{}
	conn, err := OpenReadOnly(path)
	if err != nil {
		return out
	}
	rows, err := conn.Query("SELECT Topic, Definition FROM Lexicon")
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var topic, def string
		if err := rows.Scan(&topic, &def); err != nil {
			continue
		}
		m := greekHeadRe.FindStringSubmatch(def)
		if len(m) != 2 {
			continue
		}
		key := foldLetters(m[1])
		if key == "" {
			continue
		}
		out[key] = append(out[key], topic)
	}
	return out
}

func preferStrong(topics []string) string {
	best := ""
	for _, topic := range topics {
		if !plainStrongRe.MatchString(topic) {
			continue
		}
		if best == "" || len(topic) < len(best) {
			best = topic
		}
	}
	return best
}

func strongForGreekWord(path, word string) string {
	if path == "" {
		return ""
	}
	heads := greekHeadsFor(path)
	key := foldLetters(word)
	if key == "" {
		return ""
	}
	if id := preferStrong(heads[key]); id != "" {
		return id
	}
	if i := strings.IndexByte(key, ' '); i > 0 {
		return preferStrong(heads[key[:i]])
	}
	return ""
}

// rewriteSelfDictLinks opens a Biblical Illustrator dictionary word in the lexicon.
// παραβολή opens G3850. A pointed Hebrew word such as שֶׁבֶר searches Brown-Driver-Briggs.
// A single letter stays as text, and the dict:// address is not left for the window to open.
func rewriteSelfDictLinks(content, greekPath, hebrewPath string) string {
	if content == "" || !strings.Contains(strings.ToLower(content), "dict://self") {
		return content
	}
	return selfDictRe.ReplaceAllStringFunc(content, func(m string) string {
		parts := selfDictRe.FindStringSubmatch(m)
		if len(parts) != 3 {
			return m
		}
		word := strings.TrimSpace(html.UnescapeString(parts[1]))
		inner := parts[2]
		if word == "" || strings.ContainsAny(word, `'<>`) {
			return inner
		}
		if hasHebrew(word) {
			if utf8.RuneCountInString(foldLetters(word)) < 2 || hebrewPath == "" {
				return inner
			}
			return `<ref onclick="emitEvent('lex', ['` + bookJSString("BDB:::"+word) + `']); return false;">` + inner + `</ref>`
		}
		if id := strongForGreekWord(greekPath, word); id != "" {
			return `<ref onclick="emitEvent('lex', ['` + id + `']); return false;">` + inner + `</ref>`
		}
		return inner
	})
}

// repairImageDataTags puts back a drawing whose base64 was wrapped in Strong's
// tags. Lange stored <num> around H1. Bridgeway and Constable stored a whole
// lexicon link, and the quote inside that link ended the picture, so the rest
// of the code spilled onto the page.
func repairImageDataTags(s string) string {
	if !strings.Contains(s, "data:image") || !strings.Contains(strings.ToLower(s), "<num>") {
		return s
	}
	low := strings.ToLower(s)
	var b strings.Builder
	i := 0
	for {
		j := strings.Index(low[i:], "data:image/")
		if j < 0 {
			b.WriteString(s[i:])
			break
		}
		j += i
		k := strings.Index(low[j:], ";base64,")
		if k < 0 || k > 40 {
			b.WriteString(s[i : j+10])
			i = j + 10
			continue
		}
		dataStart := j + k + len(";base64,")
		cleaned, end, ok := cleanImagePayload(s, dataStart)
		b.WriteString(s[i:dataStart])
		if !ok {
			i = dataStart
			continue
		}
		b.WriteString(cleaned)
		i = end
	}
	return b.String()
}

// cleanImagePayload drops Strong's tags inside picture data and keeps the
// letters those tags wrapped, which are part of the image. The closing quote
// of the address is left in place.
func cleanImagePayload(s string, start int) (string, int, bool) {
	var b strings.Builder
	j := start
	for j < len(s) {
		c := s[j]
		if c == '<' {
			next, ok := skipImageStrongTag(s, j)
			if !ok {
				return "", start, false
			}
			j = next
			continue
		}
		if c == '"' || c == '\'' {
			return b.String(), j, true
		}
		b.WriteByte(c)
		j++
	}
	return "", start, false
}

func skipImageStrongTag(s string, i int) (int, bool) {
	if i >= len(s) || s[i] != '<' {
		return i, false
	}
	var quote byte
	for j := i + 1; j < len(s); j++ {
		c := s[j]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			continue
		}
		if c == '>' {
			if imageTagName(s[i+1:j]) == "num" || imageTagName(s[i+1:j]) == "ref" {
				return j + 1, true
			}
			return i, false
		}
	}
	return i, false
}

func imageTagName(body string) string {
	if body == "" {
		return ""
	}
	if body[0] == '/' {
		body = body[1:]
	}
	n := 0
	for n < len(body) {
		c := body[n]
		if (c < 'A' || c > 'Z') && (c < 'a' || c > 'z') {
			break
		}
		n++
	}
	return strings.ToLower(body[:n])
}

// markTranslationQuotes italicizes a foreign translation. Calvin stores the
// French line in <tl>, in the same type as the English that follows it.
func markTranslationQuotes(s string) string {
	if !strings.Contains(s, "<tl>") && !strings.Contains(s, "</tl>") {
		return s
	}
	s = strings.ReplaceAll(s, "<tl>", "<i>")
	return strings.ReplaceAll(s, "</tl>", "</i>")
}

// brokenFileImgRe matches a picture path that was cut off, so the next tag
// was stored inside the address. Acts 7:4 in the Popular New Testament was
// hidden that way.
var brokenFileImgRe = regexp.MustCompile(`(?i)<img\b[^>]*\bsrc="file://[^"<]*<`)

func repairBrokenFileImages(s string) string {
	if !strings.Contains(s, `src="file://`) {
		return s
	}
	return brokenFileImgRe.ReplaceAllString(s, "<")
}

// doubledItalicRe matches an italic whose closing tag was stored as another
// opening tag. Calvin wrote (<i>yatsar,<i>) and a book title the same way, so
// the English after it was italic too. A second italic that starts a word, as
// in kat', stays open.
var doubledItalicRe = regexp.MustCompile(`(?i)<i>([^<]{1,160})<i>([^A-Za-z])`)

// doubledItalicAroundTagRe matches the same missed closer when one Greek word
// or one verse link sits between the two opening tags. Calvin wrote
// Septuagint-<gu>…</gu><i>; and Quaest. in Num 20:1<i>. A second italic that
// starts a word stays open, and so does an italic that already closes.
var doubledItalicAroundTagRe = regexp.MustCompile(`(?i)<i>([^<]{0,80})<([a-z0-9]+)\b([^>]*)>([^<]{0,160})</([a-z0-9]+)><i>([^A-Za-z])`)

var hebItalicEnglishRe = regexp.MustCompile(`(?i)</heb></i>\s*<i>`)

// closeItalicAfterHebrew ends the italic that Keil opened again after a Hebrew
// word. The gloss stays italic. The explanation after it is upright.
func closeItalicAfterHebrew(s string) string {
	if !strings.Contains(strings.ToLower(s), "</heb>") {
		return s
	}
	matches := hebItalicEnglishRe.FindAllStringIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	for i := len(matches) - 1; i >= 0; i-- {
		start := matches[i][1]
		end := start + 500
		if end > len(s) {
			end = len(s)
		}
		window := s[start:end]
		closeAt := strings.Index(strings.ToLower(window), "</i>")
		insert := boldAfterHebrewClose(window, closeAt)
		if insert < 0 {
			continue
		}
		s = s[:start+insert] + "</i>" + s[start+insert:]
	}
	return s
}

func repairDoubledItalics(s string) string {
	if !strings.Contains(strings.ToLower(s), "<i>") {
		return s
	}
	s = closeItalicAfterHebrew(s)
	s = dropUnclosedItalicBeforeRule(s)
	s = italicBracketRe.ReplaceAllString(s, "$1$2")
	s = doubledItalicRe.ReplaceAllString(s, "<i>$1</i>$2")
	s = doubledItalicAroundTagRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := doubledItalicAroundTagRe.FindStringSubmatch(m)
		if len(sub) != 7 || !strings.EqualFold(sub[2], sub[5]) {
			return m
		}
		return "<i>" + sub[1] + "<" + sub[2] + sub[3] + ">" + sub[4] + "</" + sub[5] + "></i>" + sub[6]
	})
	s = italicClosedAsAnchorRe.ReplaceAllString(s, "<i>$1</i>")
	s = italicAfterRefRe.ReplaceAllString(s, "<i>$1</i><i>$2")
	s = closeItalicBeforeNextItalic(s)
	return closeUnclosedItalicBeforeParagraph(s)
}

// italicBracketRe matches a verse note that opened italic on the closing
// bracket, as in Calvin’s “<i>] In the chapter”. The bracket ends a quotation
// and the sentence is in the body type. A bracket that is itself italic, as in
// “<i>]</i>”, stays.
var italicBracketRe = regexp.MustCompile(`(?i)<i>(\])(\s*[A-Za-z])`)

// italicClosedAsAnchorRe matches an italic title closed with an anchor, as in
// the Cambridge Greek Testament’s “<i>Der 1</a>”. The title ends, and the next
// italic word stays italic.
var italicClosedAsAnchorRe = regexp.MustCompile(`(?i)<i>([^<>]{1,40})</a>`)

// italicAfterRefRe matches an italic that opens on a verse link and never
// closes before the next italic word. The Cambridge Greek Testament does this
// with Philippians 4 and with 1 Timothy. The link stays italic, and the next
// word stays italic. A footnote that merely cites a verse on its way to an
// editor’s initial is not this shape, and stays as it is.
var italicAfterRefRe = regexp.MustCompile(`(?i)<i>(<ref\b[^>]*>[^<]*</ref>[^<]{0,240})<i>([A-Za-z])`)

// italicBeforeNextItalicRe matches an italic that never closes before the next
// italic word, as in de Fuga in Pers. 2; adv. Marc. The second word stays italic.
var italicBeforeNextItalicRe = regexp.MustCompile(`(?i)<i>([^<]{1,400})<i>([A-Za-z])`)

func closeItalicBeforeNextItalic(s string) string {
	for i := 0; i < 6; i++ {
		next := italicBeforeNextItalicRe.ReplaceAllString(s, "<i>$1</i><i>$2")
		if next == s {
			return s
		}
		s = next
	}
	return s
}

// italicBeforeParagraphRe matches a short italic that runs into the end of the
// paragraph and never closes, so the next paragraph stays italic. An italic
// that closes in the next paragraph stays open across the break.
var italicBeforeParagraphRe = regexp.MustCompile(`(?i)<i>([^<]{1,160})</p>`)

func closeUnclosedItalicBeforeParagraph(s string) string {
	matches := italicBeforeParagraphRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	changed := false
	for _, m := range matches {
		if m[0] < last || !nextItalicIsOpen(s[m[1]:]) {
			continue
		}
		b.WriteString(s[last:m[3]])
		b.WriteString("</i>")
		b.WriteString(s[m[3]:m[1]])
		last = m[1]
		changed = true
	}
	if !changed {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// italicBeforeRuleRe matches an italic mark stored immediately before the line
// that separates verses. Keil and Delitzsch, the Bible Knowledge Commentary, and
// the IVP Bible Background Commentary put it on the verse marker or on the rule.
// The mark never closes, so the rest of the section stays italic. An italic line
// that does close after the rule stays.
var italicBeforeRuleRe = regexp.MustCompile(`(?i)<i>\s*((?:<vid\b[^>]*>\s*(?:</vid>\s*)?)*<hr\b[^>]*>)`)

func dropUnclosedItalicBeforeRule(s string) string {
	if !strings.Contains(strings.ToLower(s), "<i") || !strings.Contains(strings.ToLower(s), "<hr") {
		return s
	}
	matches := italicBeforeRuleRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		b.WriteString(s[last:m[0]])
		if nextItalicIsOpen(s[m[1]:]) {
			b.WriteString(s[m[2]:m[3]])
		} else {
			b.WriteString(s[m[0]:m[1]])
		}
		last = m[1]
	}
	b.WriteString(s[last:])
	return b.String()
}

func nextItalicIsOpen(rest string) bool {
	open := italicOpenRe.FindStringIndex(rest)
	close := italicCloseRe.FindStringIndex(rest)
	return close == nil || (open != nil && open[0] < close[0])
}

var (
	italicOpenRe  = regexp.MustCompile(`(?i)<i(?:\s|>)`)
	italicCloseRe = regexp.MustCompile(`(?i)</i>`)
)

// A Whedon heading opens bold and the next paragraph opens bold again, so the
// first mark never closes and the rest of the chapter stays bold. A lead-in
// such as "Fell to" closes before the next bold mark and stays as it is.
var (
	strayEmptyBoldRe          = regexp.MustCompile(`(?i)<b>(\s*</(?:p|div)>)`)
	strayTitleBoldRe          = regexp.MustCompile(`(?i)<b>([^<]{1,160})</p>`)
	strayTitleNextParagraphRe = regexp.MustCompile(`(?i)<b>([^<]{1,160})(<p\b)`)
	doubledBoldRe             = regexp.MustCompile(`(?i)<b>([^<]{0,80})<b>`)
	boldOpenRe                = regexp.MustCompile(`(?i)<b(?:\s|>)`)
	boldCloseRe               = regexp.MustCompile(`(?i)</b>`)
)

func nextBoldIsOpen(rest string) bool {
	open := boldOpenRe.FindStringIndex(rest)
	close := boldCloseRe.FindStringIndex(rest)
	return close == nil || (open != nil && open[0] < close[0])
}

// closeBoldAtCrossedItalic ends a bold heading at a stray italic close.
// Jamieson, Fausset, and Brown store "Verse 26" in bold and then close an
// italic that began before the heading, after a verse link has been added.
// The heading now ends there. A bold phrase that contains its own italic,
// or that already closes, stays.
func closeBoldAtCrossedItalic(s string) string {
	if !strings.Contains(strings.ToLower(s), "<b") || !strings.Contains(strings.ToLower(s), "</i>") {
		return s
	}
	opens := boldOpenRe.FindAllStringIndex(s, -1)
	if len(opens) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	changed := false
	for _, m := range opens {
		if m[0] < last {
			continue
		}
		rest := s[m[1]:]
		window := rest
		if len(window) > 400 {
			window = window[:400]
		}
		italicClose := italicCloseRe.FindStringIndex(window)
		if italicClose == nil {
			continue
		}
		if boldClose := boldCloseRe.FindStringIndex(window); boldClose != nil && boldClose[0] < italicClose[0] {
			continue
		}
		if italicOpen := italicOpenRe.FindStringIndex(window); italicOpen != nil && italicOpen[0] < italicClose[0] {
			continue
		}
		b.WriteString(s[last : m[1]+italicClose[0]])
		b.WriteString("</b>")
		last = m[1] + italicClose[0]
		changed = true
	}
	if !changed {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// styledSpanRe matches a span that carries a style, such as the small capitals
// on an International Critical Commentary byline. The span was never closed,
// so the rest of the chapter kept that style. It now ends at the paragraph.
var (
	styledSpanRe   = regexp.MustCompile(`(?i)<span\b[^>]*\bstyle\s*=[^>]*>`)
	spanBlockEndRe = regexp.MustCompile(`(?i)</(?:p|td|div)>`)
	spanCloseRe    = regexp.MustCompile(`(?i)</span>`)
)

// fileListNoiseRe matches a conversion directory listing that was stored in
// place of manuscript symbols. It begins 001-splitFiles.sh and runs through
// file0, file1, and the rest. The names are left out.
var fileListNoiseRe = regexp.MustCompile(`001-splitFiles\.sh\s+002-rename[A-Z]*Chapters\.sh\s+003-remove-trailer\.sh\s+convertCommentaryToMarvelBible\.py\s+file\.csv\s+file\.json(?:\s+file\d+)+`)

// The asterisks that bracketed a file list are left once the names are gone.
// fileListStarParagraphRe is a paragraph whose only text is those asterisks,
// including one wrapped in italic. fileListStarBreakRe is the same pair
// between empty paragraph breaks. fileListStarHeadingRe is the pair in a
// centered heading whose tags were stored out of order. fileListStarItalicRe
// is the pair after an italic that closed in the next paragraph.
// fileListStarRuleRe is the pair between section breaks.
var (
	fileListStarParagraphRe = regexp.MustCompile(`(?i)<p\b[^>]*>(?:\s*<i>)?\s*\*\s+\*\s*(?:</i>)?\s*</p>`)
	fileListStarBreakRe     = regexp.MustCompile(`<p/>\s*\*\s+\*\s*<p/>`)
	fileListStarHeadingRe   = regexp.MustCompile(`(?i)<p\b[^>]*>\s*<div\b[^>]*>\s*<b>\s*\*\s+\*\s*</p>\s*<p>\s*</b>\s*</div>`)
	fileListStarItalicRe    = regexp.MustCompile(`(?i)<p>\s*</i>\s*\*\s+\*\s*</p>`)
	fileListStarRuleRe      = regexp.MustCompile(`(?i)<br\s*/?>\s*<br\s*/?>\s*\*\s+\*\s*<br\s*/?>\s*<br\s*/?>`)
)

func repairFileListNoise(s string) string {
	if !strings.Contains(s, "001-splitFiles.sh") {
		return s
	}
	s = fileListNoiseRe.ReplaceAllString(s, "")
	s = fileListStarParagraphRe.ReplaceAllString(s, "")
	s = fileListStarBreakRe.ReplaceAllString(s, "<p/>")
	s = fileListStarHeadingRe.ReplaceAllString(s, "")
	s = fileListStarItalicRe.ReplaceAllString(s, "")
	return fileListStarRuleRe.ReplaceAllString(s, "<br><br>")
}

func repairUnclosedStyledSpans(s string) string {
	if !strings.Contains(strings.ToLower(s), "<span") || !strings.Contains(strings.ToLower(s), "style") {
		return s
	}
	matches := styledSpanRe.FindAllStringIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	closes := map[int]int{}
	for _, m := range matches {
		rest := s[m[1]:]
		boundary := spanBlockEndRe.FindStringIndex(rest)
		if boundary == nil {
			continue
		}
		if close := spanCloseRe.FindStringIndex(rest); close != nil && close[0] < boundary[0] {
			continue
		}
		closes[m[1]+boundary[0]]++
	}
	if len(closes) == 0 {
		return s
	}
	positions := make([]int, 0, len(closes))
	for pos := range closes {
		positions = append(positions, pos)
	}
	sort.Ints(positions)
	var b strings.Builder
	last := 0
	for _, pos := range positions {
		b.WriteString(s[last:pos])
		for i := 0; i < closes[pos]; i++ {
			b.WriteString("</span>")
		}
		last = pos
	}
	b.WriteString(s[last:])
	return b.String()
}

// underlineOpenRe matches an underline that Barnes put on a green summary and
// never closed, so the rest of the chapter stayed underlined. It now ends at
// the paragraph, with the summary.
var (
	underlineOpenRe  = regexp.MustCompile(`(?i)<u\b[^>]*>`)
	underlineCloseRe = regexp.MustCompile(`(?i)</u>`)
)

// A chain-reference note opens a variant in a smaller size, then the verse
// rule was stored inside that note and the note never closes. The rest of
// the chapter stayed small. The note now ends when the next verse begins.
// A note that already closes, including one that closes after the rule, stays.
var (
	smallOpenRe     = regexp.MustCompile(`(?i)<small(?:\s|>)`)
	smallCloseRe    = regexp.MustCompile(`(?i)</small>`)
	verseRuleMarkRe = regexp.MustCompile(`(?i)<vid\b[^>]*>|<hr\b`)
)

func nextSmallIsOpen(rest string) bool {
	open := smallOpenRe.FindStringIndex(rest)
	close := smallCloseRe.FindStringIndex(rest)
	return close == nil || (open != nil && open[0] < close[0])
}

func closeUnclosedSmallBeforeRule(s string) string {
	if !strings.Contains(strings.ToLower(s), "<small") {
		return s
	}
	opens := smallOpenRe.FindAllStringIndex(s, -1)
	if len(opens) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	changed := false
	for _, m := range opens {
		if m[0] < last {
			continue
		}
		rest := s[m[1]:]
		rule := verseRuleMarkRe.FindStringIndex(rest)
		if rule == nil {
			continue
		}
		closed := smallCloseRe.FindStringIndex(rest)
		if closed != nil && closed[0] < rule[0] {
			continue
		}
		if !nextSmallIsOpen(rest[rule[1]:]) {
			continue
		}
		b.WriteString(s[last:m[1]])
		b.WriteString(rest[:rule[0]])
		b.WriteString("</small>")
		last = m[1] + rule[0]
		changed = true
	}
	if !changed {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// duplicateUnderlineRe matches an underline whose closer was stored as another
// opening tag, as in <u>耶穌<u>又. A nested name such as <u>给<u>亚伦</u> stays.
var duplicateUnderlineRe = regexp.MustCompile(`(?i)<u>([^<]{1,40})<u>`)

func closeDuplicateUnderline(s string) string {
	if !strings.Contains(strings.ToLower(s), "<u>") {
		return s
	}
	matches := duplicateUnderlineRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	changed := false
	for _, m := range matches {
		if m[0] < last {
			continue
		}
		rest := s[m[1]:]
		window := rest
		if len(window) > 40 {
			window = window[:40]
		}
		closed := underlineCloseRe.FindStringIndex(window)
		opened := underlineOpenRe.FindStringIndex(rest)
		if closed != nil && (opened == nil || closed[0] < opened[0]) {
			continue
		}
		b.WriteString(s[last : m[1]-len("<u>")])
		b.WriteString("</u>")
		last = m[1]
		changed = true
	}
	if !changed {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

func nextUnderlineIsOpen(rest string) bool {
	open := underlineOpenRe.FindStringIndex(rest)
	close := underlineCloseRe.FindStringIndex(rest)
	return close == nil || (open != nil && open[0] < close[0])
}

// closeUnclosedUnderlineBeforeRule ends an underline that runs into the line
// between verses, as in the Sigao note on Tobit 14. The name closes, and the
// next verse’s heading stays underlined. An underline that already meets a
// paragraph end is left for that closer. One that closes after the line stays.
func closeUnclosedUnderlineBeforeRule(s string) string {
	if !strings.Contains(strings.ToLower(s), "<u") {
		return s
	}
	if !strings.Contains(strings.ToLower(s), "<vid") && !strings.Contains(strings.ToLower(s), "<hr") {
		return s
	}
	matches := underlineOpenRe.FindAllStringIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	changed := false
	for _, m := range matches {
		if m[0] < last {
			continue
		}
		rest := s[m[1]:]
		rule := verseRuleMarkRe.FindStringIndex(rest)
		if rule == nil {
			continue
		}
		if closed := underlineCloseRe.FindStringIndex(rest); closed != nil && closed[0] < rule[0] {
			continue
		}
		if boundary := spanBlockEndRe.FindStringIndex(rest); boundary != nil && boundary[0] < rule[0] {
			continue
		}
		if !nextUnderlineIsOpen(rest[rule[0]:]) {
			continue
		}
		b.WriteString(s[last : m[1]+rule[0]])
		b.WriteString("</u>")
		last = m[1] + rule[0]
		changed = true
	}
	if !changed {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

func repairUnclosedUnderlines(s string) string {
	s = closeDuplicateUnderline(s)
	s = closeUnclosedUnderlineBeforeRule(s)
	if !strings.Contains(strings.ToLower(s), "<u") {
		return s
	}
	matches := underlineOpenRe.FindAllStringIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	closes := map[int]int{}
	for _, m := range matches {
		rest := s[m[1]:]
		boundary := spanBlockEndRe.FindStringIndex(rest)
		if boundary == nil {
			continue
		}
		if close := underlineCloseRe.FindStringIndex(rest); close != nil && close[0] < boundary[0] {
			continue
		}
		closes[m[1]+boundary[0]]++
	}
	if len(closes) == 0 {
		return s
	}
	positions := make([]int, 0, len(closes))
	for pos := range closes {
		positions = append(positions, pos)
	}
	sort.Ints(positions)
	var b strings.Builder
	last := 0
	for _, pos := range positions {
		b.WriteString(s[last:pos])
		for i := 0; i < closes[pos]; i++ {
			b.WriteString("</u>")
		}
		last = pos
	}
	b.WriteString(s[last:])
	return b.String()
}

// boldBeforeRuleRe matches a bold mark stored immediately before the line that
// separates verses. Keil and Delitzsch put the mark on the rule. The Bible
// Knowledge Commentary puts it on the verse marker in front of that rule. The
// mark never closes, so the rest of the section stays bold. A bold line that
// does close after the rule stays.
var boldBeforeRuleRe = regexp.MustCompile(`(?i)<b>\s*((?:<vid\b[^>]*>\s*(?:</vid>\s*)?)*<hr\b[^>]*>)`)

func dropUnclosedBoldBeforeRule(s string) string {
	if !strings.Contains(strings.ToLower(s), "<b") || !strings.Contains(strings.ToLower(s), "<hr") {
		return s
	}
	matches := boldBeforeRuleRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		b.WriteString(s[last:m[0]])
		if nextBoldIsOpen(s[m[1]:]) {
			b.WriteString(s[m[2]:m[3]])
		} else {
			b.WriteString(s[m[0]:m[1]])
		}
		last = m[1]
	}
	b.WriteString(s[last:])
	return b.String()
}

// bareBoldCloseRe matches a bold closer that lost its opening bracket.
// The Expositor’s Greek Testament introduction to 2 Peter ends “PETER/b>”,
// so the rest of the introduction stayed bold.
var bareBoldCloseRe = regexp.MustCompile(`([A-Za-z])/([bB])>`)

// cellEndRe matches the end of a table cell. An outline row in the IVP New
// Testament Commentary opened bold on the reference and never closed it, so the
// bibliography stayed bold.
var cellEndRe = regexp.MustCompile(`(?i)</td>`)

func closeUnclosedBoldBeforeCell(s string) string {
	if !strings.Contains(strings.ToLower(s), "<b") || !strings.Contains(strings.ToLower(s), "</td>") {
		return s
	}
	matches := boldOpenRe.FindAllStringIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	changed := false
	for _, m := range matches {
		if m[0] < last {
			continue
		}
		rest := s[m[1]:]
		cell := cellEndRe.FindStringIndex(rest)
		if cell == nil {
			continue
		}
		if closed := boldCloseRe.FindStringIndex(rest); closed != nil && closed[0] < cell[0] {
			continue
		}
		if !nextBoldIsOpen(rest[cell[1]:]) {
			continue
		}
		b.WriteString(s[last : m[1]+cell[0]])
		b.WriteString("</b>")
		last = m[1] + cell[0]
		changed = true
	}
	if !changed {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

func repairBareBoldClose(s string) string {
	if !strings.Contains(s, "/b>") && !strings.Contains(s, "/B>") {
		return s
	}
	return bareBoldCloseRe.ReplaceAllString(s, "$1</$2>")
}

var hebBoldEnglishRe = regexp.MustCompile(`(?i)</heb></b>\s*<b>`)

// closeBoldAfterHebrew ends the bold that Keil opened again after a Hebrew
// word. The rendering or a short note stays bold. The explanation after it
// is in the body type.
func closeBoldAfterHebrew(s string) string {
	if !strings.Contains(strings.ToLower(s), "</heb>") {
		return s
	}
	matches := hebBoldEnglishRe.FindAllStringIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	for i := len(matches) - 1; i >= 0; i-- {
		start := matches[i][1]
		end := start + 500
		if end > len(s) {
			end = len(s)
		}
		window := s[start:end]
		closeAt := strings.Index(strings.ToLower(window), "</b>")
		insert := boldAfterHebrewClose(window, closeAt)
		if insert < 0 {
			continue
		}
		s = s[:start+insert] + "</b>" + s[start+insert:]
	}
	return s
}

func boldAfterHebrewClose(window string, closeAt int) int {
	q1 := strings.Index(window, "&#147;")
	q2 := strings.Index(window, "&#148;")
	if q1 >= 0 && q1 < 40 && q2 > q1 && (closeAt < 0 || closeAt > q2+len("&#148;")) {
		return q2 + len("&#148;")
	}
	if window != "" && (window[0] == ',' || window[0] == ';') {
		if p := parenOutsideTags(window, 60); p > 0 && (closeAt < 0 || closeAt > p+8) {
			return p + 1
		}
	}
	if closeAt < 0 || closeAt > 120 {
		if dot := periodOutsideTags(window); dot >= 0 && (closeAt < 0 || dot+1 < closeAt-20) {
			return dot + 1
		}
	}
	return -1
}

func parenOutsideTags(s string, limit int) int {
	if limit > len(s) {
		limit = len(s)
	}
	depth := 0
	for i := 0; i < limit; i++ {
		switch s[i] {
		case '<':
			depth++
		case '>':
			if depth > 0 {
				depth--
			}
		case ')':
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func periodOutsideTags(s string) int {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '<':
			depth++
		case '>':
			if depth > 0 {
				depth--
			}
		case '.':
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func repairStrayBold(s string) string {
	if !strings.Contains(strings.ToLower(s), "<b") {
		return s
	}
	s = closeBoldAfterHebrew(s)
	s = repairBareBoldClose(s)
	s = closeUnclosedBoldBeforeCell(s)
	s = dropUnclosedBoldBeforeRule(s)
	s = dropUnclosedBoldBeforeBreak(s)
	s = closeBoldTitleBeforeParagraph(s)
	s = closeBoldTitleBeforeNextParagraph(s)
	return doubledBoldRe.ReplaceAllString(s, "<b>$1")
}

func dropUnclosedBoldBeforeBreak(s string) string {
	matches := strayEmptyBoldRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	changed := false
	for _, m := range matches {
		if !nextBoldIsOpen(s[m[1]:]) {
			continue
		}
		b.WriteString(s[last:m[0]])
		b.WriteString(s[m[2]:m[3]])
		last = m[1]
		changed = true
	}
	if !changed {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

func closeBoldTitleBeforeParagraph(s string) string {
	matches := strayTitleBoldRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	changed := false
	for _, m := range matches {
		if !nextBoldIsOpen(s[m[1]:]) {
			continue
		}
		b.WriteString(s[last:m[3]])
		b.WriteString("</b>")
		b.WriteString(s[m[3]:m[1]])
		last = m[1]
		changed = true
	}
	if !changed {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// closeBoldTitleBeforeNextParagraph ends a heading that was stored bold and
// then opened the next paragraph without a closer, as in Whedon’s “COMMENTARY
// ON THE NEW TESTAMENT.” A heading that already closes stays as it is.
func closeBoldTitleBeforeNextParagraph(s string) string {
	matches := strayTitleNextParagraphRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	changed := false
	for _, m := range matches {
		if !nextBoldIsOpen(s[m[1]:]) {
			continue
		}
		b.WriteString(s[last:m[3]])
		b.WriteString("</b>")
		b.WriteString(s[m[4]:m[1]])
		last = m[1]
		changed = true
	}
	if !changed {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// okOutlineRe matches an outline marker such as <OK2.10.1.1.1.1> in front of
// the paragraph it labels. Butler stores A. and 1. that way, with no indent.
var okOutlineRe = regexp.MustCompile(`(?i)<OK([2-9])(?:\.[0-9]+)*>(\s*(?:<font\b[^>]*>\s*)?<p\b)`)
var okTagRe = regexp.MustCompile(`(?i)<OK\d(?:\.[0-9]+)*>`)

func markOutlineLevels(s string) string {
	if !strings.Contains(s, "<OK") && !strings.Contains(s, "<ok") {
		return s
	}
	s = okOutlineRe.ReplaceAllString(s, `$2 class="bm-ok-$1"`)
	return okTagRe.ReplaceAllString(s, "")
}

// wrappedStrongRe removes a num tag that was written into a Strong's number.
// Daily Study Bible stored lex("<num>G976") and <num>G976</num>, so biblos
// never opened the lexicon. Bridgeway and Constable use the same wrap.
var wrappedStrongRe = regexp.MustCompile(`(?i)</?num>`)
var bareStrongSupRe = regexp.MustCompile(`<sup>([GH]\d+)</sup>`)

func repairWrappedStrongNumbers(s string) string {
	if !strings.Contains(strings.ToLower(s), "<num>") {
		return s
	}
	s = wrappedStrongRe.ReplaceAllString(s, "")
	return bareStrongSupRe.ReplaceAllString(s, `<sup><ref onclick='lex("$1")'>$1</ref></sup>`)
}

// langMarkerRe matches a Greek or Hebrew font tag that never closes.
// The Daily Study Bible opens every paragraph with <grk>, so the English
// was drawn in the large Greek type. Bengel's Gnomon uses the same tag
// in front of a Greek letter, and that letter keeps the Greek type.
var langMarkerRe = regexp.MustCompile(`(?i)<(?:grk|heb)\b[^>]*>`)

func repairLanguageMarkers(s string) string {
	lower := strings.ToLower(s)
	if !strings.Contains(lower, "<grk") && !strings.Contains(lower, "<heb") {
		return s
	}
	if strings.Contains(lower, "</grk>") || strings.Contains(lower, "</heb>") {
		return s
	}
	matches := langMarkerRe.FindAllStringIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	last := 0
	for _, m := range matches {
		b.WriteString(s[last:m[0]])
		if languageMarkerWrapsScript(s[m[1]:]) {
			b.WriteString(s[m[0]:m[1]])
		}
		last = m[1]
	}
	b.WriteString(s[last:])
	return b.String()
}

func languageMarkerWrapsScript(rest string) bool {
	i := 0
	for i < len(rest) {
		r, size := utf8.DecodeRuneInString(rest[i:])
		if r == ' ' || r == '\n' || r == '\t' || r == '\r' {
			i += size
			continue
		}
		if r == '&' {
			end := strings.IndexByte(rest[i:], ';')
			if end <= 0 || end > 16 {
				return false
			}
			decoded := html.UnescapeString(rest[i : i+end+1])
			if decoded == "" || decoded == rest[i:i+end+1] {
				return false
			}
			r, _ = utf8.DecodeRuneInString(decoded)
		}
		return r >= 0x0370 && r <= 0x03FF || r >= 0x1F00 && r <= 0x1FFF || r >= 0x0590 && r <= 0x05FF
	}
	return false
}

// imageJPGRe matches a picture stored as image/jpg. The window draws image/jpeg
// and leaves image/jpg blank. Nelson's headings and the Bible atlases use it.
var imageJPGRe = regexp.MustCompile(`(?i)data:image/jpg`)

func repairImageMIME(s string) string {
	if !strings.Contains(strings.ToLower(s), "data:image/jpg") {
		return s
	}
	return imageJPGRe.ReplaceAllString(s, "data:image/jpeg")
}

// sectionHeadRe matches a section title stored as <h>, such as 未來的君王 in the
// Chinese chain-reference notes. The title sat in the middle of the verse.
var sectionHeadRe = regexp.MustCompile(`(?i)<h>([^<]{1,80})</h>`)

// thirdDictionaryLinkRe matches a Dictionary of Bible Themes number. The theme
// articles are not installed, so the click called a missing dictionary.
var thirdDictionaryLinkRe = regexp.MustCompile(`(?i)<a href='javascript:void\(0\)' onclick='searchThirdDictionary\("([A-Za-z0-9]+)", "(\d+)-([^"]*)"\)'>([^<]*)</a>`)

func repairThirdDictionaryLinks(s string) string {
	if !strings.Contains(s, "searchThirdDictionary") {
		return s
	}
	return thirdDictionaryLinkRe.ReplaceAllStringFunc(s, func(m string) string {
		p := thirdDictionaryLinkRe.FindStringSubmatch(m)
		if len(p) != 5 {
			return m
		}
		name := strings.TrimSpace(p[3])
		title := strings.TrimSpace(p[2])
		if name != "" {
			title += ". " + name
		}
		if title == "" {
			return p[4]
		}
		return `<span title="` + html.EscapeString(title) + `">` + p[4] + `</span>`
	})
}

// hr1Re matches a section line stored as <hr1>. Lange’s introduction to Isaiah
// uses it under the Introduction link, and the browser draws nothing.
// brHrRe matches a break that swallowed the following rule, as at the end of
// Revelation 22 in the Cambridge Greek Testament. The rule is <br hr>, so it
// never draws.
var (
	hr1Re  = regexp.MustCompile(`(?i)<hr1>`)
	brHrRe = regexp.MustCompile(`(?i)<br<hr>`)
)

func repairHorizontalRules(s string) string {
	low := strings.ToLower(s)
	if strings.Contains(low, "<hr1>") {
		s = hr1Re.ReplaceAllString(s, "<hr>")
	}
	if strings.Contains(low, "<br<hr>") {
		s = brHrRe.ReplaceAllString(s, "<br><hr>")
	}
	return s
}

func markSectionHeadings(s string) string {
	if !strings.Contains(s, "<h>") && !strings.Contains(s, "<H>") {
		return s
	}
	return sectionHeadRe.ReplaceAllString(s, `<p class="bm-section">$1</p>`)
}

// repairDoubledTagSlashes closes a Barnes transliteration stored as <//sup>.
// The superscript inside the word is already closed, and the extra slash left
// the Latin tag open, so the rest of the note stayed italic.
func repairDoubledTagSlashes(s string) string {
	if !strings.Contains(s, "<//") {
		return s
	}
	s = strings.ReplaceAll(s, "<//i>", "</i>")
	for {
		i := strings.Index(s, "<//sup>")
		if i < 0 {
			return s
		}
		repl := "</sup>"
		prevLat := strings.LastIndex(s[:i], "<lat>")
		if prevLat >= 0 && prevLat > strings.LastIndex(s[:i], "</lat>") {
			repl = "</lat>"
		}
		s = s[:i] + repl + s[i+len("<//sup>"):]
	}
}

// latBeforeRuleRe matches a transliteration mark stored on the line between
// verses. Keil and Delitzsch did that in Deuteronomy 20, so the siege section
// stayed italic. latEnglishHeadingRe matches the heading stored the same way.
var (
	latBeforeRuleRe     = regexp.MustCompile(`(?i)<lat>\s*(<hr\b)`)
	latEnglishHeadingRe = regexp.MustCompile(`<lat>([A-Z][a-z]+(?:\s+[A-Z][a-z]+){1,6}\.)`)
)

func dropStrayLatinOpenings(s string) string {
	if !strings.Contains(strings.ToLower(s), "<lat>") {
		return s
	}
	s = latBeforeRuleRe.ReplaceAllString(s, "$1")
	return latEnglishHeadingRe.ReplaceAllString(s, "$1")
}

var emptyHuInsideHebRe = regexp.MustCompile(`(?i)<heb><hu></heb>`)

// dropEmptyHebrewMarkers removes an empty Hebrew marker that was closed with
// the wrong tag. The marker stayed open, so the rest of the note used the
// Hebrew type. The English after it is in the body type again.
func dropEmptyHebrewMarkers(s string) string {
	if !strings.Contains(strings.ToLower(s), "<hu>") {
		return s
	}
	return emptyHuInsideHebRe.ReplaceAllString(s, "")
}

func finishCommentaryLinks(content string) string {
	content = dropEmptyHebrewMarkers(content)
	content = dropStrayLatinOpenings(content)
	content = repairDoubledTagSlashes(content)
	content = repairImageDataTags(content)
	content = repairClassicalLoci(content)
	content = repairJosephusLoci(content)
	content = repairVolumeLoci(content)
	content = repairJudeVerses(content)
	content = repairUninstalledBookCites(content)
	content = repairSplitBookNumbers(content)
	content = repairNumberedEsdras(content)
	content = repairNumberedEzra(content)
	content = repairPhilemonVerses(content)
	content = repairThreeJohnVerses(content)
	content = repairEnglishIsNotIsaiah(content)
	content = linkLXXKingdoms(content)
	content = linkPlainMaccabees(content)
	content = linkPlainDeuterocanon(content)
	content = linkAbbreviatedDeuterocanon(content)
	content = repairRomanOneBooks(content)
	content = repairShortOneLetterBooks(content)
	content = repairBaruchSix(content)
	content = repairSongOfTheThree(content)
	content = repairAdditionsToEsther(content)
	content = repairBelAndTheDragon(content)
	content = repairSusanna(content)
	content = repairPrayerOfManasses(content)
	content = linkPsalmsOfSolomon(content)
	content = linkPlainCanonicalCitations(content)
	content = repairEsdrasReadAsEsther(content)
	content = repairFirstKingdomReadAsKings(content)
	content = repairCommentaryCitations(content)
	content = repairThirdDictionaryLinks(content)
	content = repairImageMIME(content)
	content = markSectionHeadings(content)
	content = repairHorizontalRules(content)
	content = markOutlineLevels(content)
	content = repairWrappedStrongNumbers(content)
	content = repairLanguageMarkers(content)
	content = repairBrokenFileImages(content)
	content = repairDoubledItalics(content)
	content = repairStrayBold(content)
	content = repairUnclosedStyledSpans(content)
	content = repairUnclosedUnderlines(content)
	content = closeUnclosedSmallBeforeRule(content)
	content = repairFileListNoise(content)
	content = markTranslationQuotes(content)
	content = repairWindowsPunctuation(content)
	content = repairBracketBookLinks(content)
	content = repairSplitBibleLinks(content)
	content = dropRepeatedVerseTails(content)
	content = repairCommentarySplitVerses(content)
	content = repairChapterVerseTails(content)
	content = repairOpenChapterSpans(content)
	content = repairInheritedBookVerses(content)
	content = repairAdjacentVerseRanges(content)
	content = repairSplitVerseDigits(content)
	content = repairStoredVerseAddresses(content)
	content = repairFileFootnotes(content)
	content = repairMisnumberedFootnotes(content)
	content = repairBookIntroLinks(content)
	content = repairBookBeforeVerseLink(content)
	content = repairBookNameOverWrongLabel(content)
	content = repairDeuterocanonContinuation(content)
	content = repairEcclesiasticusChapters(content)
	content = repairEcclesiasticusInside(content)
	content = repairSplitThessalonians(content)
	content = repairJudCitations(content)
	content = repairRepeatedVerseLinks(content)
	content = repairNamedVerseBeforeLink(content)
	return repairMislabeledVerseLinks(rewriteLinkEvents(rewriteBibleAttributeLinks(repairImpossibleVerseLinks(repairCrossedEmphasis(applyLegacyFontColors(content))))))
}

// impossibleVerseRe matches a stored verse link so a missing verse can be left as text.
var impossibleVerseRe = regexp.MustCompile(`(?is)<ref\b[^>]*onclick="bcv\((\d+),(\d+),(\d+)\)"[^>]*>(.*?)</ref>`)

// judeOverChapterRe matches a Jude link whose printed text is only a chapter and verse.
// In the Expositor’s Greek Testament, "P." is 2 Peter and "1 P." is 1 Peter.
var judeOverChapterRe = regexp.MustCompile(`(?i)<ref\b[^>]*onclick="bcv\(65,\s*(\d+)\s*,\s*(\d+)\s*\)"[^>]*>([^<]*)</ref>`)

var peterOneBeforeRe = regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9])1\s+P\.\s*(?:\[[^\]]{0,48}\]\s*)?\(?\s*$`)

var peterTwoBeforeRe = regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9])P\.\s*(?:\[[^\]]{0,48}\]\s*)?\(?\s*$`)

var peterLabelRe = regexp.MustCompile(`^\s*(\d+):(\d+)`)

func repairPeterAbbreviations(s string) string {
	if !strings.Contains(s, "bcv(65,") {
		return s
	}
	matches := judeOverChapterRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		b.WriteString(s[last:m[0]])
		last = m[1]
		ch, _ := strconv.Atoi(s[m[2]:m[3]])
		vs, _ := strconv.Atoi(s[m[4]:m[5]])
		label := peterLabelRe.FindStringSubmatch(s[m[6]:m[7]])
		if label == nil || label[1] != s[m[2]:m[3]] || label[2] != s[m[4]:m[5]] {
			b.WriteString(s[m[0]:m[1]])
			continue
		}
		start := m[0] - 180
		if start < 0 {
			start = 0
		}
		plain := tagStripRe.ReplaceAllString(s[start:m[0]], "")
		book := 0
		if peterOneBeforeRe.MatchString(plain) {
			book = 60
		} else if peterTwoBeforeRe.MatchString(plain) {
			book = 61
		}
		if book == 0 || !verseInBook(book, ch, vs) {
			b.WriteString(s[m[0]:m[1]])
			continue
		}
		b.WriteString(strings.Replace(s[m[0]:m[1]], "bcv(65,", fmt.Sprintf("bcv(%d,", book), 1))
	}
	b.WriteString(s[last:])
	return b.String()
}

func repairImpossibleVerseLinks(s string) string {
	s = repairJudgesFromJude(s)
	s = repairPeterAbbreviations(s)
	s = repairShuStolenFromBook(s)
	if !strings.Contains(s, `onclick="bcv(`) {
		return s
	}
	return impossibleVerseRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := impossibleVerseRe.FindStringSubmatch(m)
		if len(parts) != 5 {
			return m
		}
		b, _ := strconv.Atoi(parts[1])
		c, _ := strconv.Atoi(parts[2])
		v, _ := strconv.Atoi(parts[3])
		if c < 1 || v < 1 {
			return parts[4]
		}
		if n := parser.GetChaptersCount(b); n > 0 && c > n {
			if labelNamesRealVerse(parts[4]) {
				return m
			}
			return parts[4]
		}
		if n := parser.GetVersesCount(b, c); n > 0 && v > n {
			if labelNamesRealVerse(parts[4]) {
				return m
			}
			return parts[4]
		}
		return m
	})
}

// labelNamesRealVerse reports whether the printed citation is a real verse.
// Isaiah 52:7 was stored as a chapter of 1 Samuel. The name is the verse that
// opens. A bare number, or Genesis 84:14, is not. 3Jo 2 stays as stored,
// because the 2 begins "2 Peter".
func labelNamesRealVerse(label string) bool {
	if !strings.ContainsFunc(label, unicode.IsLetter) {
		return false
	}
	refs := parser.NewVerseParser("eng").ExtractAllReferences(strings.TrimSpace(label), false)
	if len(refs) == 0 || refs[0].Book <= 0 || refs[0].Chapter < 1 || refs[0].Verse < 1 {
		return false
	}
	r := refs[0]
	if parser.GetChaptersCount(r.Book) < r.Chapter {
		return false
	}
	return verseInBook(r.Book, r.Chapter, r.Verse)
}

// introMarkerRe matches a commentary introduction stored as verse 0.
// The marker is a visible "0" in front of the opening sentence.
var introMarkerRe = regexp.MustCompile(`(?i)(<vid\b[^>]*\bid="v\d+\.\d+\.0"[^>]*)>0</vid>`)

// sameChapterVerseRe matches "verse 22", "Ver. 12", "vv. 1-20", and "verses 8-18".
var sameChapterVerseRe = regexp.MustCompile(`(?i)\b(verses|verse|vers|vv|ver|vs)(?:\.\s*|\s+)(\d{1,3})(?:\s*(?:[-–]|&ndash;|&mdash;)\s*(\d{1,3}))?`)

// sameChapterFollowRe matches the next number in "verses 35, 36" or "verses 6 and 16".
var sameChapterFollowRe = regexp.MustCompile(`(?i)^(\s*(?:,|and)\s*)(\d{1,3})`)

// sameBookChapterRe matches "chap. 7", "chap. 13:26", and "chapters 10 and 17".
var sameBookChapterRe = regexp.MustCompile(`(?i)\b(chapters|chapter|chaps|chap|ch)(?:\.\s*|\s+)(\d{1,3})(?::(\d{1,3}))?(?:\s*[-–]\s*(\d{1,3})(?::(\d{1,3}))?)?`)

// sameBookRomanChapterRe matches "ch. xlii. 17" in the book being read.
// A single letter such as v. stays text, because that is also the word verse.
var sameBookRomanChapterRe = regexp.MustCompile(`(?i)\b(chap|ch)\.\s+([ivxlcdm]{2,8})\.\s*(\d{1,3})\b`)

// sameBookChapterFollowRe matches the next number in "chaps. 15., 16." or "ch. 6 and 7".
var sameBookChapterFollowRe = regexp.MustCompile(`(?i)^(\s*\.?\s*(?:,|and)\s*)(\d{1,3})`)

// bareCommentaryRefRe matches a Vincent word-study reference such as
// <ref>Joh 19:39</ref>. The tag is styled as a link, but it has no destination.
var bareCommentaryRefRe = regexp.MustCompile(`(?i)<ref>([^<]{1,80})</ref>`)

// bareRefTagRe is an opening <ref> with no destination. A closed pair is linked
// above. One that never closes used to paint the rest of the note as a link.
var bareRefTagRe = regexp.MustCompile(`(?i)<ref>`)

// manIeRe is "man, i.e." stored as a verse. Jamieson, Fausset, and Brown wrote
// the abbreviation that way, as in "the son of man, i.e., mortal man".
var manIeRe = regexp.MustCompile(`\?Man 1:-1 :e\.|Man 1:-1 :e\.`)

func repairManIe(s string) string {
	if !strings.Contains(s, "Man 1:-1") {
		return s
	}
	return manIeRe.ReplaceAllString(s, "man, i.e.")
}

// ieAbbrevRe is the abbreviation i.e. stored with a colon. Jamieson, Fausset,
// and Brown use it in almost every gloss, as in "i:e., blood-guiltiness".
var ieAbbrevRe = regexp.MustCompile(`i:e(\.|,| )`)

// shortWordAsBookRe places a question that Lange stored under a book name.
// "his son?" was stored as "his ?Song of Solomon 7". The surrounding words
// identify the question, because the same book name stands for more than one word.
var shortWordsStoredAsBooks = [][2]string{
	{"his ?Song of Solomon 7 as I have served", "his son? as I have served"},
	{"to do ?Song of Solomon 6 And Esther said", "to do so? And Esther said"},
	{"And where is ?Hebrews 4 why", "And where is he? why"},
	{"and not ?Judges 1. Because their sins", "and not Judas? 1. Because their sins"},
	{"before the ?Judges 1. He speaks", "before the judges? 1. He speaks"},
	{"that I ?Amos 1. A question", "that I am? 1. A question"},
	{"Is this your ?Song of Solomon 2. Was he born", "Is this your son? 2. Was he born"},
	{"thoudeclarest], ?Isaiah 20 For thou", "thoudeclarest], is? For thou"},
	{">?Esther 3</span>.", ">it?</span>"},
	{"them that do ?Song of Solomon 2. The grace", "them that do so? 2. The grace"},
	{"(?Song of Solomon 2 B. D.", "(so 2 B. D."},
	{"What it ?Isaiah 2. What are", "What it is? 2. What are"},
	{"in this ?Acts 1 st,", "in this act? 1st,"},
	{"Son of man ?Isaiah 14 And they", "Son of man is? 14 And they"},
	{"thy mighty ?Acts 25 Let me", "thy mighty acts? 25 Let me"},
	{"reject the ?Song of Solomon 8.", "reject the Son? 8."},
	{"joy, and ?Song of Solomon 3.", "joy, and song? 3."},
	{"gave of His ?Song of Solomon 2.", "gave of His Son? 2."},
	{"rejoice the ?Song of Solomon 3.", "rejoice the Son? 3."},
	{"enemies of the ?Hebrews 3.", "enemies of the Hebrews? 3."},
}

// doubledNumericEntityRe matches a character number that was escaped twice,
// so the page shows the code &#181; instead of the character.
var doubledNumericEntityRe = regexp.MustCompile(`&amp;#([0-9]+|x[0-9A-Fa-f]+);`)

func repairDoubleEntities(s string) string {
	if !strings.Contains(s, "&amp;") {
		return s
	}
	s = strings.ReplaceAll(s, "&amp;amp;", "&amp;")
	s = strings.ReplaceAll(s, "&amp;lt;", "&lt;")
	s = strings.ReplaceAll(s, "&amp;gt;", "&gt;")
	s = strings.ReplaceAll(s, "&amp;quot;", "&quot;")
	// A stored "&amp;c;" is the abbreviation "&c;", not a character code.
	s = strings.ReplaceAll(s, "&amp;nbsp;", "&nbsp;")
	s = strings.ReplaceAll(s, "&amp;frac15;", "&frac15;")
	s = strings.ReplaceAll(s, "&amp;frac23;", "&frac23;")
	s = strings.ReplaceAll(s, "&amp;Aelig;", "&AElig;")
	s = strings.ReplaceAll(s, "&amp;aelig;", "&aelig;")
	s = strings.ReplaceAll(s, "&amp;LDQUO;", "&ldquo;")
	s = strings.ReplaceAll(s, "&amp;RDQUO;", "&rdquo;")
	return doubledNumericEntityRe.ReplaceAllString(s, "&#$1;")
}

func repairShortWordsStoredAsBooks(s string) string {
	if !strings.Contains(s, "?") {
		return s
	}
	for _, pair := range shortWordsStoredAsBooks {
		if strings.Contains(s, pair[0]) {
			s = strings.ReplaceAll(s, pair[0], pair[1])
		}
	}
	return s
}

func repairIeAbbreviation(s string) string {
	if !strings.Contains(s, "i:e") {
		return s
	}
	return ieAbbrevRe.ReplaceAllStringFunc(s, func(m string) string {
		switch m[3] {
		case '.':
			return "i.e."
		case ',':
			return "i.e.,"
		default:
			return "i.e. "
		}
	})
}

// classbAnchorRe is a Cambridge Greek link whose opening tag was split, as in
// Romans 2:3. missingAngleAnchorRe is the same break with the bracket lost,
// as in 1 John 5.
var classbAnchorRe = regexp.MustCompile(`(?i)<a classb>' href='[^']*'>([^<]*)</a>`)
var missingAngleAnchorRe = regexp.MustCompile(`(?i)(^|[^<\w])a href='[^']*'>([^<]*)</a>`)

func repairBrokenCommentaryAnchors(s, lang string) string {
	if !strings.Contains(s, "href=") {
		return s
	}
	p := parser.NewVerseParser(lang)
	s = classbAnchorRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := classbAnchorRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		return commentaryCiteLink(p, parts[1])
	})
	return missingAngleAnchorRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := missingAngleAnchorRe.FindStringSubmatch(m)
		if len(parts) != 3 {
			return m
		}
		return parts[1] + commentaryCiteLink(p, parts[2])
	})
}

func commentaryCiteLink(p *parser.VerseParser, label string) string {
	label = strings.TrimSpace(label)
	refs := p.ExtractAllReferences(label, false)
	if len(refs) == 0 || refs[0].Book <= 0 || refs[0].Chapter <= 0 {
		return label
	}
	verse := refs[0].Verse
	if verse <= 0 {
		verse = 1
	}
	return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s</ref>`, refs[0].Book, refs[0].Chapter, verse, label)
}

// colonHyphenCiteRe matches a citation whose range marker is ":-".
// Exodus 20:-23 is chapters 20 through 23. Acts 26:-7 is verse 7.
var colonHyphenCiteRe = regexp.MustCompile(`(?i)\b((?:[1-3]\s*)?[A-Za-z]{2,16})\s+(\d{1,3}):-(\d{1,3})`)

func linkColonHyphenCitations(s, lang string) string {
	if !strings.Contains(s, ":-") {
		return s
	}
	matches := colonHyphenCiteRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	p := parser.NewVerseParser(lang)
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideBareLinkedTag(s, m[0]) {
			continue
		}
		chapter, _ := strconv.Atoi(s[m[4]:m[5]])
		end, _ := strconv.Atoi(s[m[6]:m[7]])
		refs := p.ExtractAllReferences(fmt.Sprintf("%s %d:1", s[m[2]:m[3]], chapter), false)
		if len(refs) == 0 || refs[0].Book <= 0 || refs[0].Chapter != chapter {
			continue
		}
		verse := colonHyphenTarget(refs[0].Book, chapter, end)
		if verse == 0 {
			continue
		}
		start, stop := m[0], m[1]
		if a, b, ok := bareCitationTag(s, m[0], m[1]); ok {
			start, stop = a, b
		}
		if start < last {
			continue
		}
		buf.WriteString(s[last:start])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, refs[0].Book, chapter, verse, s[m[0]:m[1]])
		last = stop
	}
	if last == 0 {
		return s
	}
	buf.WriteString(s[last:])
	return buf.String()
}

// colonHyphenTarget reads the number after ":-". A number past the chapter is
// the last chapter of a span. A smaller number is the verse.
func colonHyphenTarget(book, chapter, end int) int {
	if chapter < 1 || end < 1 {
		return 0
	}
	if end > chapter && end <= parser.GetChaptersCount(book) {
		return 1
	}
	n := parser.GetVersesCount(book, chapter)
	if n > 0 && end > n {
		return 0
	}
	if end > 176 {
		return 0
	}
	return end
}

func insideBareLinkedTag(s string, at int) bool {
	head := strings.ToLower(s[:at])
	for _, name := range []string{"ref", "a"} {
		open := strings.LastIndex(head, "<"+name)
		if open < 0 || open < strings.LastIndex(head, "</"+name) {
			continue
		}
		gt := strings.Index(s[open:], ">")
		if gt < 0 || open+gt > at {
			continue
		}
		if strings.Contains(strings.ToLower(s[open:open+gt]), "onclick") {
			return true
		}
	}
	return false
}

// bareCitationTag returns the anchor or ref that holds only this citation.
func bareCitationTag(s string, from, to int) (start, end int, ok bool) {
	head := strings.ToLower(s[:from])
	openA := strings.LastIndex(head, "<a")
	openR := strings.LastIndex(head, "<ref")
	open := openA
	name := "a"
	if openR > open {
		open = openR
		name = "ref"
	}
	if open < 0 {
		return 0, 0, false
	}
	gt := strings.Index(s[open:], ">")
	if gt < 0 {
		return 0, 0, false
	}
	openEnd := open + gt
	if from < openEnd || strings.Contains(strings.ToLower(s[open:openEnd]), "onclick") {
		return 0, 0, false
	}
	if strings.TrimSpace(s[openEnd+1:from]) != "" {
		return 0, 0, false
	}
	closeRel := strings.Index(strings.ToLower(s[to:]), "</"+name)
	if closeRel < 0 {
		return 0, 0, false
	}
	closeAt := to + closeRel
	if strings.TrimSpace(s[to:closeAt]) != "" {
		return 0, 0, false
	}
	return open, closeAt + len("</"+name+">"), true
}

func linkBareCommentaryRefs(content, lang string) string {
	if !strings.Contains(strings.ToLower(content), "<ref>") {
		return content
	}
	p := parser.NewVerseParser(lang)
	linked := bareCommentaryRefRe.ReplaceAllStringFunc(content, func(m string) string {
		parts := bareCommentaryRefRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		inner := parts[1]
		refs := p.ExtractAllReferences(strings.TrimSpace(inner), false)
		if len(refs) == 0 || refs[0].Book <= 0 || refs[0].Chapter <= 0 {
			return inner
		}
		verse := refs[0].Verse
		if verse <= 0 {
			verse = 1
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s</ref>`, refs[0].Book, refs[0].Chapter, verse, inner)
	})
	return bareRefTagRe.ReplaceAllString(linked, "")
}

// linkSameChapterVerses opens "verse 22" and "Ver. 12" in the chapter being read.
// A classical citation such as "Il. vii., ver. 305" stays plain text.
// parentVerseRe matches Henry's outline marks, such as "(v. 1-20)".
var parentVerseRe = regexp.MustCompile(`\(v\.\s+(\d{1,3})(?:\s*[-–]\s*(\d{1,3}))?\)`)

// linkParentVerseMarks opens "(v. 1-20)" at the first of those verses in the
// chapter being read. A line number in Curtius or Herodotus stays text.
func linkParentVerseMarks(content string, b, c int) string {
	if b < 1 || c < 1 || !strings.Contains(content, "(v.") {
		return content
	}
	matches := parentVerseRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last {
			continue
		}
		lt := strings.LastIndex(content[:m[0]], "<")
		if lt >= 0 && lt > strings.LastIndex(content[:m[0]], ">") {
			continue
		}
		if open := strings.LastIndex(content[:m[0]], "<ref"); open >= 0 && open > strings.LastIndex(content[:m[0]], "</ref>") {
			continue
		}
		verse, _ := strconv.Atoi(content[m[2]:m[3]])
		if m[4] >= 0 {
			end, _ := strconv.Atoi(content[m[4]:m[5]])
			if end < verse || !verseInBook(b, c, end) {
				continue
			}
		}
		if !verseInBook(b, c, verse) || foreignVerseMark(content, m[0], b) {
			continue
		}
		buf.WriteString(content[last : m[0]+1])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, b, c, verse, content[m[0]+1:m[1]-1])
		last = m[1] - 1
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func foreignVerseMark(content string, pos, host int) bool {
	start := pos - 80
	if start < 0 {
		start = 0
	}
	prev := strings.ToLower(content[start:pos])
	for _, name := range []string{"curtius", "herodotus", "tacitus", "pliny", "homer", "horace", "virgil", "ovid", "xenophon"} {
		if strings.Contains(prev, name) {
			return true
		}
	}
	word := wordBefore(content, pos)
	if word == "" {
		return false
	}
	book, ok := parser.LookupBook(word)
	return ok && book > 0 && book != host
}

func wordBefore(content string, pos int) string {
	i := pos
	for i > 0 {
		r := content[i-1]
		if r == ' ' || r == '\n' || r == '\t' || r == '\r' {
			i--
			continue
		}
		break
	}
	if i > 0 && content[i-1] == '>' {
		if lt := strings.LastIndex(content[:i], "<"); lt >= 0 {
			i = lt
			for i > 0 {
				r := content[i-1]
				if r == ' ' || r == '\n' || r == '\t' || r == '\r' {
					i--
					continue
				}
				break
			}
		}
	}
	end := i
	for i > 0 {
		r := content[i-1]
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') {
			i--
			continue
		}
		break
	}
	return content[i:end]
}

// commaVerseRe matches "his father, v. 7" in the chapter being read.
var commaVerseRe = regexp.MustCompile(`,\s+v\.\s+(\d{1,3})(?:\s*[-–]\s*(\d{1,3}))?`)

// linkCommaVerseMarks opens the verse after a comma in Henry and Clarke.
// "Tiberius, v. 27" and "Aristophan vespae, v. 9" stay text.
func linkCommaVerseMarks(content string, b, c int) string {
	if b < 1 || c < 1 || !strings.Contains(content, ", v.") {
		return content
	}
	matches := commaVerseRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last {
			continue
		}
		lt := strings.LastIndex(content[:m[0]], "<")
		if lt >= 0 && lt > strings.LastIndex(content[:m[0]], ">") {
			continue
		}
		if open := strings.LastIndex(content[:m[0]], "<ref"); open >= 0 && open > strings.LastIndex(content[:m[0]], "</ref>") {
			continue
		}
		verse, _ := strconv.Atoi(content[m[2]:m[3]])
		if m[4] >= 0 {
			end, _ := strconv.Atoi(content[m[4]:m[5]])
			if end < verse || !verseInBook(b, c, end) {
				continue
			}
		}
		if !verseInBook(b, c, verse) || commaVerseStaysText(content, m[0]) {
			continue
		}
		label := strings.Index(content[m[0]:m[1]], "v.")
		if label < 0 {
			continue
		}
		label += m[0]
		buf.WriteString(content[last:label])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, b, c, verse, content[label:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func commaVerseStaysText(content string, comma int) bool {
	word := wordBefore(content, comma)
	if word == "" || word[0] >= 'A' && word[0] <= 'Z' {
		return true
	}
	start := comma - 80
	if start < 0 {
		start = 0
	}
	prev := strings.ToLower(content[start:comma])
	for _, name := range []string{"curtius", "herodotus", "tacitus", "pliny", "homer", "horace", "virgil", "ovid", "xenophon", "iliad", "idyll", "phaenomena", "plaut", "othello", "celsus", "lucret", "horat", "arati", "aristophan"} {
		if strings.Contains(prev, name) {
			return true
		}
	}
	return false
}

func linkSameChapterVerses(content string, b, c int) string {
	lower := strings.ToLower(content)
	if b < 1 || c < 1 || (!strings.Contains(lower, "ver") && !strings.Contains(lower, "vv")) {
		return content
	}
	matches := sameChapterVerseRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || skipSameChapterVerse(content, m) {
			continue
		}
		verse, _ := strconv.Atoi(content[m[4]:m[5]])
		if verse < 1 || verse > 176 {
			continue
		}
		buf.WriteString(content[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, b, c, verse, content[m[0]:m[1]])
		last = consumeFollowingVerses(&buf, content, m[1], b, c)
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

// aiVerseRe matches the AI commentary's short form "v. 3" and "v. 14-15".
// aiZhVerseRe matches the Chinese form "第3節".
var aiVerseRe = regexp.MustCompile(`(?i)\bv\.\s*(\d{1,3})(?:\s*[-–]\s*(\d{1,3}))?`)
var aiZhVerseRe = regexp.MustCompile(`第(\d{1,3})(?:(?:\s*[-–~～]\s*|至)第?(\d{1,3}))?[節节]`)

func linkAIVerseMarkers(content string, b, c int) string {
	if b < 1 || c < 1 {
		return content
	}
	if strings.Contains(strings.ToLower(content), "v.") {
		content = applyAIVerseRe(content, b, c, aiVerseRe, false)
	}
	if strings.Contains(content, "第") && (strings.Contains(content, "節") || strings.Contains(content, "节")) {
		content = applyAIVerseRe(content, b, c, aiZhVerseRe, true)
	}
	return linkAIBookTitles(linkAISameBookRefs(content, b))
}

// aiSameBookRe matches "in 1:1", "Cf. 6:51", "at 17:5", and "on 3:16" in the book being read.
var aiSameBookRe = regexp.MustCompile(`(?i)\b(?:and|with|in|of|see|cf\.?|at|on)\s+(\d{1,3}):(\d{1,3})(?:\s*[-–]\s*(\d{1,3}))?`)

func linkAISameBookRefs(content string, b int) string {
	if b < 1 || !aiSameBookRe.MatchString(content) {
		return content
	}
	chapters := parser.GetChaptersCount(b)
	matches := aiSameBookRe.FindAllStringSubmatchIndex(content, -1)
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideLinkOrTag(content, m[2]) {
			continue
		}
		chapter, _ := strconv.Atoi(content[m[2]:m[3]])
		verse, _ := strconv.Atoi(content[m[4]:m[5]])
		if chapter < 1 || (chapters > 0 && chapter > chapters) || !verseInBook(b, chapter, verse) {
			continue
		}
		buf.WriteString(content[last:m[2]])
		fmt.Fprintf(&buf, `<ref onclick="emitEvent('bcv', [%d,%d,%d]); return false;">%s</ref>`, b, chapter, verse, content[m[2]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

// aiBookTitleRe matches a Chinese title such as 《創世記》1:2 or 《創世記》1:1–2:3.
var aiBookTitleRe = regexp.MustCompile(`《([^》]{1,12})》\s*(\d{1,3}):(\d{1,3})(?:\s*[-–]\s*(?:\d{1,3}:)?\d{1,3})?`)

var aiBookTitleAlias = map[string]int{
	"列王記上": 11, "列王記下": 12,
	"哀歌": 25, "斯帖記": 17, "撒母耳下": 10,
	"約壹": 62, "所羅門之歌": 22,
	"腓立比": 50, "腓利比": 50,
	"希":  58,
	"1林": 46, "2林": 47,
	"1 林": 46, "2 林": 47,
	"1撒": 9, "2撒": 10,
	"1 撒": 9, "2 撒": 10,
	"1彼": 60, "2彼": 61,
	"1 帖": 52, "2 帖": 53,
	"1列": 11, "2列": 12,
	"1列王": 11, "2列王": 12,
	"1歷": 13, "2歷": 14,
	"1 歷": 13, "2 歷": 14,
	"1历": 13, "2历": 14,
	"1 历": 13, "2 历": 14,
	"但以理": 27,
	"瑪拉基": 39, "马拉基": 39,
	"羅馬": 45, "罗马": 45,
	"雅各": 59,
	"士師": 7, "士师": 7,
	"1王": 11, "2王": 12,
	"1 王": 11, "2 王": 12,
	"拿鴻書": 34, "拿鸿书": 34,
	"米迦書": 33, "米迦书": 33,
	"哥羅西書": 51, "哥罗西书": 51,
	"賽書": 23, "赛书": 23,
	"以賽書": 23, "以赛书": 23,
	"馬拉基書": 39, "马拉基书": 39,
	"亞摩司書": 30, "亚摩司书": 30,
	"約翰": 43, "约翰": 43,
	"何西阿": 28,
	"彌迦":  33, "弥迦": 33,
	"耶利米": 24,
	"出埃及": 2,
	"哈巴谷": 35,
	"伯記":  18, "伯记": 18,
	"歷下": 14, "历下": 14,
	"歷上": 13, "历上": 13,
	"列王记上": 11, "列王记下": 12,
	"列上": 11, "列下": 12,
	"约壹":  62,
	"斯帖记": 17, "以斯帖": 17,
	"阿摩司": 30,
	"尼希米": 16,
	"哥前":  46, "哥後": 47, "哥后": 47,
	"以弗所":  49,
	"撒母耳上": 9,
	"徒行":   44,
	"瑪太福音": 40, "玛太福音": 40,
	"智慧篇": 89,
	"默示錄": 66, "默示录": 66,
}

// LinkPlainBookTitles opens a book name written in a note, such as 約翰 12:40.
func LinkPlainBookTitles(content string) string {
	return linkAIBookTitles(content)
}

// LinkNoteText opens verse references in a note, including the next verse in
// "John 3:16, 17" and the next chapter in "and 4:1".
func LinkNoteText(lang, html string) string {
	if strings.TrimSpace(html) == "" {
		return ""
	}
	if lang == "" {
		lang = "eng"
	}
	return linkCitationContinuations(LinkPlainBookTitles(parser.NewVerseParser(lang).ParseText(html)))
}

func linkAIBookTitles(content string) string {
	if strings.Contains(content, "《") {
		content = linkBracketAIBookTitles(content)
	}
	return linkPlainENBookTitles(linkPlainAIBookTitles(content))
}

func linkBracketAIBookTitles(content string) string {
	matches := aiBookTitleRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideLinkOrTag(content, m[0]) {
			continue
		}
		name := content[m[2]:m[3]]
		book, ok := parser.LookupBook(name)
		if !ok {
			book, ok = aiBookTitleAlias[name]
		}
		if !ok {
			continue
		}
		chapter, _ := strconv.Atoi(content[m[4]:m[5]])
		verse, _ := strconv.Atoi(content[m[6]:m[7]])
		if !verseInBook(book, chapter, verse) {
			continue
		}
		buf.WriteString(content[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, content[m[0]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

var (
	aiZhPlainBookOnce sync.Once
	aiZhPlainBookRe   *regexp.Regexp
)

func plainZhBookRe() *regexp.Regexp {
	aiZhPlainBookOnce.Do(func() {
		seen := map[string]struct{}{}
		var names []string
		add := func(name string) {
			name = strings.TrimSpace(name)
			if name == "" {
				return
			}
			if _, ok := seen[name]; ok {
				return
			}
			seen[name] = struct{}{}
			names = append(names, name)
		}
		for b := 1; b <= 66; b++ {
			for _, lang := range []string{"tc", "sc"} {
				add(parser.GetBookName(b, lang, false))
				add(parser.GetBookName(b, lang, true))
			}
		}
		for name := range aiBookTitleAlias {
			add(name)
		}
		sort.Slice(names, func(i, j int) bool {
			return utf8.RuneCountInString(names[i]) > utf8.RuneCountInString(names[j])
		})
		parts := make([]string, len(names))
		for i, name := range names {
			parts[i] = regexp.QuoteMeta(name)
		}
		aiZhPlainBookRe = regexp.MustCompile(`(` + strings.Join(parts, "|") + `)\s*(\d{1,3}):(\d{1,3})(?:\s*[-–]\s*(?:\d{1,3}:)?\d{1,3})?`)
	})
	return aiZhPlainBookRe
}

func prevRuneIsHan(s string, i int) bool {
	if i <= 0 {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(s[:i])
	return unicode.Is(unicode.Han, r)
}

// citationIntroducer is a word such as 參 or 與 that can stand immediately
// before a one-character book name. 再創 is not one of these.
func citationIntroducer(r rune) bool {
	switch r {
	case '參', '参', '見', '见', '與', '与', '在', '如', '從', '从', '及', '和':
		return true
	default:
		return false
	}
}

func hanBookAfterWord(s string, i int) bool {
	if i <= 0 {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(s[:i])
	return unicode.Is(unicode.Han, r) && !citationIntroducer(r)
}

// linkPlainAIBookTitles links a Chinese name written without brackets, such as
// 詩篇 33:6 or 創 1:28. A one-character abbreviation is left alone when it
// continues a word, so 再創 1:1 stays plain text. 參希10:24 still opens Hebrews.
func linkPlainAIBookTitles(content string) string {
	if !strings.ContainsFunc(content, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
		return content
	}
	matches := plainZhBookRe().FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideLinkOrTag(content, m[0]) {
			continue
		}
		name := content[m[2]:m[3]]
		if utf8.RuneCountInString(name) == 1 && hanBookAfterWord(content, m[0]) {
			continue
		}
		book, ok := parser.LookupBook(name)
		if !ok {
			book, ok = aiBookTitleAlias[name]
		}
		if !ok {
			continue
		}
		chapter, _ := strconv.Atoi(content[m[4]:m[5]])
		verse, _ := strconv.Atoi(content[m[6]:m[7]])
		chapters := parser.GetChaptersCount(book)
		if chapter < 1 || (chapters > 0 && chapter > chapters) || !verseInBook(book, chapter, verse) {
			continue
		}
		buf.WriteString(content[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, content[m[0]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

const aiBookGap = `[\t \x{00a0}\x{2009}\x{202f}]`

var (
	aiEnBookOnce sync.Once
	aiEnBookRe   *regexp.Regexp
)

func plainENBookRe() *regexp.Regexp {
	aiEnBookOnce.Do(func() {
		seen := map[string]struct{}{}
		var names []string
		add := func(name string) {
			name = strings.TrimSpace(name)
			if name == "" {
				return
			}
			if _, ok := seen[name]; ok {
				return
			}
			seen[name] = struct{}{}
			names = append(names, name)
		}
		for b := 1; b <= 66; b++ {
			short := parser.GetBookName(b, "eng", false)
			add(short)
			add(parser.GetBookName(b, "eng", true))
			if len(short) >= 2 && short[0] >= '1' && short[0] <= '3' && short[1] != ' ' {
				add(short[:1] + " " + short[1:])
			}
		}
		add("Psalm")
		sort.Slice(names, func(i, j int) bool {
			return utf8.RuneCountInString(names[i]) > utf8.RuneCountInString(names[j])
		})
		parts := make([]string, len(names))
		for i, name := range names {
			bits := strings.Fields(name)
			for j, bit := range bits {
				bits[j] = regexp.QuoteMeta(bit)
			}
			parts[i] = strings.Join(bits, aiBookGap+`+`)
		}
		aiEnBookRe = regexp.MustCompile(`(?i)\b(` + strings.Join(parts, "|") + `)` + aiBookGap + `+(\d{1,3}):(\d{1,3})(?:` + aiBookGap + `*[-–]` + aiBookGap + `*(?:\d{1,3}:)?\d{1,3})?`)
	})
	return aiEnBookRe
}

func lookupAIEnglishBook(name string) (int, bool) {
	name = strings.Map(func(r rune) rune {
		switch r {
		case '\u00a0', '\u2009', '\u202f', '\t':
			return ' '
		default:
			return r
		}
	}, name)
	name = strings.Join(strings.Fields(name), " ")
	if book, ok := parser.LookupBook(name); ok {
		return book, true
	}
	if book, ok := parser.LookupBook(strings.ReplaceAll(name, " ", "")); ok {
		return book, true
	}
	return 0, false
}

// linkPlainENBookTitles opens an English name such as the note title "John 3:16"
// or a later "Psalm 68:18", including a thin space between the name and the numbers.
func linkPlainENBookTitles(content string) string {
	if !strings.Contains(content, ":") {
		return content
	}
	matches := plainENBookRe().FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideLinkOrTag(content, m[0]) {
			continue
		}
		book, ok := lookupAIEnglishBook(content[m[2]:m[3]])
		if !ok {
			continue
		}
		chapter, _ := strconv.Atoi(content[m[4]:m[5]])
		verse, _ := strconv.Atoi(content[m[6]:m[7]])
		chapters := parser.GetChaptersCount(book)
		if chapter < 1 || (chapters > 0 && chapter > chapters) || !verseInBook(book, chapter, verse) {
			continue
		}
		buf.WriteString(content[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, content[m[0]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func applyAIVerseRe(content string, b, c int, re *regexp.Regexp, skipAfterChapter bool) string {
	matches := re.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideLinkOrTag(content, m[0]) {
			continue
		}
		if skipAfterChapter && strings.HasSuffix(content[:m[0]], "章") {
			continue
		}
		verse, _ := strconv.Atoi(content[m[2]:m[3]])
		if !verseInBook(b, c, verse) {
			continue
		}
		buf.WriteString(content[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, b, c, verse, content[m[0]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func insideLinkOrTag(s string, start int) bool {
	lt := strings.LastIndex(s[:start], "<")
	if lt >= 0 && lt > strings.LastIndex(s[:start], ">") {
		return true
	}
	if open := strings.LastIndex(s[:start], "<ref"); open >= 0 && open > strings.LastIndex(s[:start], "</ref>") {
		return true
	}
	if open := strings.LastIndex(s[:start], "<a "); open >= 0 && open > strings.LastIndex(s[:start], "</a>") {
		return true
	}
	return false
}

func consumeFollowingVerses(buf *strings.Builder, content string, pos, b, c int) int {
	for pos < len(content) {
		m := sameChapterFollowRe.FindStringSubmatchIndex(content[pos:])
		if m == nil {
			return pos
		}
		if pos+m[1] < len(content) && content[pos+m[1]] == ':' {
			return pos
		}
		verse, _ := strconv.Atoi(content[pos+m[4] : pos+m[5]])
		if verse < 1 || verse > 176 {
			return pos
		}
		buf.WriteString(content[pos+m[2] : pos+m[3]])
		fmt.Fprintf(buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, b, c, verse, content[pos+m[4]:pos+m[5]])
		pos += m[1]
	}
	return pos
}

func skipSameChapterVerse(s string, m []int) bool {
	start := m[0]
	if start > 0 {
		j := start - 1
		for j >= 0 && (s[j] == ' ' || s[j] == '\t' || s[j] == '\n' || s[j] == '\r') {
			j--
		}
		if j >= 0 {
			prev := s[j]
			word := strings.ToLower(s[m[2]:m[3]])
			if word == "ver" || word == "vers" || word == "vv" || word == "vs" {
				if prev >= '0' && prev <= '9' {
					return true
				}
				if prev == '.' && classicalAbbrevBefore(s, j) {
					return true
				}
				if (word == "ver" || word == "vers") && prev == ',' {
					return true
				}
			}
			if (word == "verse" || word == "verses") && prev >= '0' && prev <= '9' {
				return true
			}
		}
	}
	lt := strings.LastIndex(s[:start], "<")
	if lt >= 0 && lt > strings.LastIndex(s[:start], ">") {
		return true
	}
	if open := strings.LastIndex(s[:start], "<ref"); open >= 0 && open > strings.LastIndex(s[:start], "</ref>") {
		return true
	}
	if open := strings.LastIndex(s[:start], "<a "); open >= 0 && open > strings.LastIndex(s[:start], "</a>") {
		return true
	}
	return false
}

// classicalAbbrevBefore reports a short title before "ver.", as in "Act. v. ver. 51".
// A sentence that ends and then says "Ver. 26" is a verse in this chapter.
func classicalAbbrevBefore(s string, dot int) bool {
	k := dot - 1
	for k >= 0 && s[k] == ' ' {
		k--
	}
	if k < 0 {
		return false
	}
	end := k
	for k >= 0 && ((s[k] >= 'A' && s[k] <= 'Z') || (s[k] >= 'a' && s[k] <= 'z')) {
		k--
	}
	token := s[k+1 : end+1]
	if token == "" {
		return false
	}
	if len(token) <= 4 {
		return true
	}
	_, book := parser.LookupBook(token)
	return book
}

// romanChapRe matches "chap. viii" and "chap. xxiii, 1". The chapter is a
// roman numeral, which the digit form does not see.
var romanChapRe = regexp.MustCompile(`(?i)\bchap\.\s+([ivxlcdm]{1,8})(?:\s*,\s*(\d{1,3}))?`)

// linkRomanBookChapters opens "chap. viii" in the book being read, and
// "chap. xxiii, 1" at that verse. "Ezekiel, (chap. xli)" opens Ezekiel.
// "Phoenicia, chap. vi" and "Aristotle (i, chap. ix)" stay text.
func linkRomanBookChapters(content string, b int) string {
	if b < 1 || !strings.Contains(strings.ToLower(content), "chap.") {
		return content
	}
	matches := romanChapRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideLinkOrTag(content, m[0]) {
			continue
		}
		chapter := romanNumeral(content[m[2]:m[3]])
		if chapter < 1 {
			continue
		}
		book, ok := romanChapterBook(content, m[0], b)
		if !ok {
			continue
		}
		chapters := parser.GetChaptersCount(book)
		if chapters > 0 && chapter > chapters {
			continue
		}
		verse := 1
		labelEnd := m[3]
		if m[4] >= 0 {
			verse, _ = strconv.Atoi(content[m[4]:m[5]])
			if !verseInBook(book, chapter, verse) {
				continue
			}
			labelEnd = m[5]
		}
		buf.WriteString(content[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, content[m[0]:labelEnd])
		last = labelEnd
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func romanChapterBook(content string, start, current int) (int, bool) {
	from := start - 80
	if from < 0 {
		from = 0
	}
	plain := htmlTagRe.ReplaceAllString(content[from:start], " ")
	word, brk := previousWord(plain, len(plain))
	if id, ok := lookupLongBook(word); ok {
		return id, true
	}
	if prevWordIsWork(word) {
		return 0, false
	}
	if brk == ',' {
		before := strings.TrimRight(plain, " \t")
		if comma := strings.LastIndexByte(before, ','); comma >= 0 {
			ahead := strings.TrimSpace(before[:comma])
			if sp := strings.LastIndexAny(ahead, " \t"); sp >= 0 {
				ahead = strings.TrimSpace(ahead[sp+1:])
			}
			ahead = strings.Trim(ahead, ".,;:()")
			if id, ok := lookupLongBook(ahead); ok {
				return id, true
			}
			if !strings.EqualFold(ahead, "note") {
				return 0, false
			}
		}
	}
	if id := lastLongBook(plain); id > 0 && word == "" {
		return id, true
	}
	return current, true
}

func lookupLongBook(word string) (int, bool) {
	word = strings.Trim(strings.ToLower(word), ".,;:()")
	if len(word) < 4 {
		return 0, false
	}
	id, ok := parser.LookupBook(word)
	return id, ok && id > 0 && id <= 66
}

func lastLongBook(plain string) int {
	fields := strings.Fields(plain)
	for i := len(fields) - 1; i >= 0; i-- {
		if id, ok := lookupLongBook(fields[i]); ok {
			return id
		}
	}
	return 0
}

func romanNumeral(s string) int {
	s = strings.ToLower(s)
	vals := map[byte]int{'i': 1, 'v': 5, 'x': 10, 'l': 50, 'c': 100, 'd': 500, 'm': 1000}
	n := 0
	for i := 0; i < len(s); i++ {
		cur, ok := vals[s[i]]
		if !ok {
			return 0
		}
		if i+1 < len(s) {
			next := vals[s[i+1]]
			if next > cur {
				switch s[i : i+2] {
				case "iv", "ix", "xl", "xc", "cd", "cm":
					n += next - cur
					i++
					continue
				default:
					return 0
				}
			}
		}
		n += cur
	}
	if n < 1 || n > 150 || canonicalRoman(n) != s {
		return 0
	}
	return n
}

func canonicalRoman(n int) string {
	parts := []struct {
		val int
		sym string
	}{
		{100, "c"}, {90, "xc"}, {50, "l"}, {40, "xl"}, {10, "x"}, {9, "ix"}, {5, "v"}, {4, "iv"}, {1, "i"},
	}
	var b strings.Builder
	for _, p := range parts {
		for n >= p.val {
			b.WriteString(p.sym)
			n -= p.val
		}
	}
	return b.String()
}

// linkSameBookRomanChapters opens ch. xlii. 17 in the book being read.
// ch. iii. 131 stays text when that verse is not in the chapter.
func linkSameBookRomanChapters(content string, b int) string {
	if b < 1 || !strings.Contains(strings.ToLower(content), "ch") {
		return content
	}
	matches := sameBookRomanChapterRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last {
			continue
		}
		lt := strings.LastIndex(content[:m[0]], "<")
		if lt >= 0 && lt > strings.LastIndex(content[:m[0]], ">") {
			continue
		}
		if open := strings.LastIndex(content[:m[0]], "<ref"); open >= 0 && open > strings.LastIndex(content[:m[0]], "</ref>") {
			continue
		}
		chapter := romanChapterNumber(content[m[4]:m[5]])
		verse, _ := strconv.Atoi(content[m[6]:m[7]])
		if chapter < 1 || !verseInBook(b, chapter, verse) {
			continue
		}
		buf.WriteString(content[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, b, chapter, verse, content[m[0]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

// linkSameBookChapters opens "chap. 7" and "chapters 10 and 17" in the book being read.
// "chap. 13:26" opens that verse. A section heading "Chapter 8" and a citation of another
// work, such as Josephus, stay plain text.
func linkSameBookChapters(content string, b int) string {
	if b < 1 || !strings.Contains(strings.ToLower(content), "ch") {
		return content
	}
	chapters := parser.GetChaptersCount(b)
	if chapters < 1 {
		return content
	}
	matches := sameBookChapterRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || skipSameBookChapter(content, m) {
			continue
		}
		chapter, _ := strconv.Atoi(content[m[4]:m[5]])
		if chapter < 1 || chapter > chapters {
			continue
		}
		verse := 1
		hasVerse := m[6] >= 0
		if hasVerse {
			verse, _ = strconv.Atoi(content[m[6]:m[7]])
			if !verseInBook(b, chapter, verse) {
				continue
			}
		}
		buf.WriteString(content[last:m[0]])
		labelEnd := m[5]
		if hasVerse {
			labelEnd = m[7]
		}
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, b, chapter, verse, content[m[0]:labelEnd])
		pos := labelEnd
		if len(m) > 11 && m[10] >= 0 {
			endChapter, _ := strconv.Atoi(content[m[8]:m[9]])
			endVerse, _ := strconv.Atoi(content[m[10]:m[11]])
			if endChapter >= 1 && endChapter <= chapters && verseInBook(b, endChapter, endVerse) {
				buf.WriteString(content[labelEnd:m[8]])
				fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, b, endChapter, endVerse, content[m[8]:m[11]])
				pos = m[11]
			}
		} else if m[8] >= 0 {
			endNum, _ := strconv.Atoi(content[m[8]:m[9]])
			if hasVerse && verseInBook(b, chapter, endNum) {
				buf.WriteString(content[labelEnd:m[8]])
				fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, b, chapter, endNum, content[m[8]:m[9]])
				pos = m[9]
			} else if !hasVerse && endNum >= 1 && endNum <= chapters {
				buf.WriteString(content[labelEnd:m[8]])
				fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,1)">%s</ref>`, b, endNum, content[m[8]:m[9]])
				pos = m[9]
			}
		}
		last = consumeFollowingChapters(&buf, content, pos, b, chapter, hasVerse, chapters)
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func verseInBook(b, c, v int) bool {
	if parser.TextlessBook(b) || v < 1 || v > 176 {
		return false
	}
	max := parser.GetVersesCount(b, c)
	return max < 1 || v <= max
}

// regBeyondSamuel reads 2 Reg. iv. 16 as 2 Kings. Gill cites that verse from
// Romans 9:9, and 2 Samuel 4 ends at verse 12. 1 Reg. 17:39 stays 1 Samuel.
func regBeyondSamuel(name string, book, chapter, verse int) int {
	if book != 9 && book != 10 {
		return book
	}
	if !strings.EqualFold(strings.Trim(strings.TrimSpace(name), "."), "Reg") {
		return book
	}
	if citationFits(book, chapter, verse) {
		return book
	}
	kings := book + 2
	if citationFits(kings, chapter, verse) {
		return kings
	}
	return book
}

// judgesBeyondJude reads Jud. v. 19 as Judges. Gill cites that verse from
// Matthew 6, and Jude has only one chapter. Jud. 1:13 stays Jude. A Josephus
// line such as De Bell. Jud. iii. 10 stays text.
func judgesBeyondJude(content string, at int, name string, book, chapter, verse int) int {
	if book != 65 || chapter < 2 {
		return book
	}
	if !strings.EqualFold(strings.Trim(strings.TrimSpace(name), "."), "Jud") {
		return book
	}
	if judClassicalContext(content, at) {
		return book
	}
	if citationFits(7, chapter, verse) {
		return 7
	}
	return book
}

func judClassicalContext(content string, at int) bool {
	from := at - 48
	if from < 0 {
		from = 0
	}
	pre := strings.ToLower(content[from:at])
	return strings.Contains(pre, "test") || strings.Contains(pre, "patr") || strings.Contains(pre, "judith") || strings.Contains(pre, "bell")
}

func citationFits(book, chapter, verse int) bool {
	if chapter < 1 || verse < 1 {
		return false
	}
	if n := parser.GetChaptersCount(book); n > 0 && chapter > n {
		return false
	}
	n := parser.GetVersesCount(book, chapter)
	return n > 0 && verse <= n
}

// bcvElemRe matches a verse link through its closing tag. citeContRe matches
// the same book continued as "to 7:28", "and 14:21", or ", 26:28". citeGapRe
// matches the same book after a short note, such as "ff., 44:1". citeSpanRe
// keeps a range such as "-26" or "-5:1" inside that link.
var bcvElemRe = regexp.MustCompile(`(?is)<(?:a|ref)\b[^>]*\bonclick="(?:bcv\(|emitEvent\('bcv', \[)(\d+)\s*,\s*(\d+)\s*,\s*(\d+)[^"]*"[^>]*>.*?</(?:a|ref)>`)
var citeContRe = regexp.MustCompile(`(?i)^(\s*(?:ff\.\s*)?(?:[,;，；、]\s*)?(?:to|and)\s+|\s*[,;，；、]\s*|\s*[\(,;.]?\s*(?:cf\.?|see|comp\.?)\s+)(\d{1,3}):(\d{1,3})`)
var citeBareVerseRe = regexp.MustCompile(`(?i)^(\s*(?:(?:,\s*)?and\s+|[,;，；、]\s*))(\d{1,3})\b`)
var chapterHyphenRe = regexp.MustCompile(`^(\s*[-–—]\s*)(\d{1,3})\b`)
var citeGapRe = regexp.MustCompile(`^([^<]{1,70}?,\s*)(\d{1,3}):(\d{1,3})`)
var citeSpanRe = regexp.MustCompile(`^(\s*[-–]\s*)(\d{1,3})(?::(\d{1,3}))?`)

// romanContRe continues the book just linked, as in "Matt. i. 17. and xxiii. 36"
// and "Gen. x. 21. &amp; xiv. 13". The roman numeral stays lowercase. A comma
// or semicolon is left as printed, because those also separate a volume and a page.
var romanContRe = regexp.MustCompile(`^(\s*\.?\s*(?:&amp;|&|(?i:and))\s+)([ivxlcdm]{2,8})\.\s*(\d{1,3})\b`)

// splitBookNumberRe matches a leading number that was linked as the verse under
// discussion, leaving the book name behind: "1</ref> Thess. 5:23".
var splitBookNumberRe = regexp.MustCompile(`(?i)<ref\b[^>]*onclick="bcv\(\d+,\d+,\d+\)">\s*([1-4])\s*</ref>\s*([A-Za-z]{2,12})\.?\s*(\d{1,3}):(\d{1,3})`)

// splitMaccRe matches "2</ref> Macc <ref>2:27</ref>", where the book number and
// the verse were linked separately to the chapter under discussion.
var splitMaccRe = regexp.MustCompile(`(?i)<ref\b[^>]*onclick="bcv\(\d+,\d+,\d+\)">\s*([1-4])\s*</ref>\s*(Maccab|Macc|Mac|Esdras|Esdr|Esd|Kings)\.?\s*<ref\b[^>]*onclick="bcv\(\d+,\d+,\d+\)">\(?(\d{1,3}):(\d{1,3})(?:[-–]\d{1,3}(?::\d{1,3})?)?\)?</ref>`)

// plainMacRe matches "4 Mac <ref>(17:10)</ref>".
var plainMacRe = regexp.MustCompile(`(?i)(^|[^A-Za-z0-9>]|</?(?:p|br|div|li|h[1-6]|em|strong|span|sup|sub|font|heb|grk|lat|gk|gu|u|i|b)\b[^>]*>|</a>)([1-4])\s+(Mac|Macc)\s*<ref\b[^>]*onclick="bcv\(\d+,\d+,\d+\)">\(?(\d{1,3}):(\d{1,3})\)?</ref>`)

func repairSplitMaccabees(s string) string {
	if !strings.Contains(s, "Mac") && !strings.Contains(s, "Esd") && !strings.Contains(s, "Kings") {
		return s
	}
	s = splitMaccRe.ReplaceAllStringFunc(s, func(m string) string {
		p := splitMaccRe.FindStringSubmatch(m)
		if len(p) != 5 {
			return m
		}
		if link := maccabeesLink(p[1], p[2], p[3], p[4]); link != "" {
			return link
		}
		return m
	})
	return plainMacRe.ReplaceAllStringFunc(s, func(m string) string {
		p := plainMacRe.FindStringSubmatch(m)
		if len(p) != 6 {
			return m
		}
		if link := maccabeesLink(p[2], p[3], p[4], p[5]); link != "" {
			return p[1] + link
		}
		return m
	})
}

func maccabeesLink(number, name, chapter, verse string) string {
	n, _ := strconv.Atoi(number)
	book := numberedSplitBook(name, n)
	ch, _ := strconv.Atoi(chapter)
	vs, _ := strconv.Atoi(verse)
	if book == 0 || !lxxVerseOK(book, ch, vs) {
		return ""
	}
	return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s %s. %d:%d</ref>`, book, ch, vs, number, name, ch, vs)
}

// numberedSplitBook reads a leading number that belongs to the book name.
// 3 Kings and 4 Kings are the older names of 1 Kings and 2 Kings.
func numberedSplitBook(name string, number int) int {
	switch strings.ToLower(name) {
	case "kings":
		switch number {
		case 1, 3:
			return 11
		case 2, 4:
			return 12
		}
		return 0
	case "maccab":
		name = "macc"
	case "esdras":
		name = "esdr"
	}
	return splitBookNumber(name, number)
}

func repairSplitBookNumbers(s string) string {
	if !strings.Contains(s, "</ref>") {
		return s
	}
	s = repairSplitMaccabees(s)
	return splitBookNumberRe.ReplaceAllStringFunc(s, func(m string) string {
		p := splitBookNumberRe.FindStringSubmatch(m)
		if len(p) != 5 {
			return m
		}
		number, _ := strconv.Atoi(p[1])
		book := numberedSplitBook(p[2], number)
		chapter, _ := strconv.Atoi(p[3])
		verse, _ := strconv.Atoi(p[4])
		if !lxxVerseOK(book, chapter, verse) {
			return m
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s %s. %d:%d</ref>`, book, chapter, verse, p[1], p[2], chapter, verse)
	})
}

func splitBookNumber(name string, number int) int {
	switch strings.ToLower(name) {
	case "thess":
		if number == 1 || number == 2 {
			return 51 + number
		}
	case "jn", "jo":
		if number >= 1 && number <= 3 {
			return 61 + number
		}
	case "ma", "mac", "macc":
		if number >= 1 && number <= 4 {
			return 80 + number
		}
	case "chron":
		if number == 1 || number == 2 {
			return 12 + number
		}
	case "esd", "esdr":
		if number == 1 || number == 2 {
			return 75 + number
		}
	case "sam", "saml":
		if number == 1 || number == 2 {
			return 8 + number
		}
	case "kg", "kgs":
		if number == 1 || number == 2 {
			return 10 + number
		}
	case "reg":
		return kingdomsBook(number)
	}
	return 0
}

// numberedEsdrasRefRe matches "2 Es 7:35" stored as Esther. The book number is
// either plain text or a one-digit link to the chapter under discussion.
var numberedEsdrasRefRe = regexp.MustCompile(`(?i)(?:<ref\b[^>]*>\s*([1-4])\s*</ref>|(^|[^0-9A-Za-z])([1-4]))\s*<ref\b[^>]*onclick="bcv\(\d+,\d+,\d+\)"[^>]*>Es\s+(\d{1,3}):(\d{1,3})</ref>`)

func repairNumberedEsdras(s string) string {
	if !strings.Contains(s, ">Es ") && !strings.Contains(s, ">ES ") && !strings.Contains(s, ">es ") {
		return s
	}
	return numberedEsdrasRefRe.ReplaceAllStringFunc(s, func(m string) string {
		p := numberedEsdrasRefRe.FindStringSubmatch(m)
		if len(p) != 6 {
			return m
		}
		number := p[1]
		prefix := ""
		if number == "" {
			prefix = p[2]
			number = p[3]
		}
		chapter, _ := strconv.Atoi(p[4])
		verse, _ := strconv.Atoi(p[5])
		n, _ := strconv.Atoi(number)
		book := 0
		switch n {
		case 1, 3:
			if chapter >= 1 && chapter <= 9 {
				book = 76
			}
		case 2, 4:
			if chapter >= 1 && chapter <= 16 {
				book = 77
			}
		}
		if book == 0 || !lxxVerseOK(book, chapter, verse) {
			return m
		}
		return prefix + fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s Es. %d:%d</ref>`, book, chapter, verse, number, chapter, verse)
	})
}

// numberedEzraRefRe matches "4 Ezra 7:28" and "1 Ezra 3:3" stored as canonical Ezra.
// 4 Ezra is the apocalypse. 1 Ezra, in this LXX numbering, is the Greek book.
// 2 Ezra is canonical Ezra and stays.
var numberedEzraRefRe = regexp.MustCompile(`(?i)(?:<ref\b[^>]*>\s*([1-4])\s*</ref>|(^|[^0-9A-Za-z])([1-4]))\s*<ref\b[^>]*onclick="bcv\(\d+,\d+,\d+\)"[^>]*>(Ezra?)\.?\s+(\d{1,3}):(\d{1,3})</ref>`)

func repairNumberedEzra(s string) string {
	low := strings.ToLower(s)
	if !strings.Contains(low, ">ezra ") && !strings.Contains(low, ">ezr ") {
		return s
	}
	return numberedEzraRefRe.ReplaceAllStringFunc(s, func(m string) string {
		p := numberedEzraRefRe.FindStringSubmatch(m)
		if len(p) != 7 {
			return m
		}
		number := p[1]
		prefix := ""
		if number == "" {
			prefix = p[2]
			number = p[3]
		}
		name := p[4]
		chapter, _ := strconv.Atoi(p[5])
		verse, _ := strconv.Atoi(p[6])
		n, _ := strconv.Atoi(number)
		book := 0
		switch n {
		case 1:
			if chapter >= 1 && chapter <= 9 {
				book = 76
			}
		case 4:
			if chapter >= 1 && chapter <= 16 {
				book = 77
			}
		}
		if book == 0 || !lxxVerseOK(book, chapter, verse) {
			return m
		}
		return prefix + fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s %s. %d:%d</ref>`, book, chapter, verse, number, name, chapter, verse)
	})
}

// philemonVerseRe matches "Philem. 12", "Phile. 24", "Philemon 16", and "Philem. 10-12".
// Philemon has one chapter, so the number is the verse. A range opens the first verse and the last.
var philemonVerseRe = regexp.MustCompile(`(?i)<ref\b[^>]*onclick="bcv\(\d+,\d+,\d+\)"[^>]*>(Philemon|Philem\.|Philem|Phile\.|Phile)\s+(\d{1,3})(?:\s*([-–])\s*(\d{1,3}))?</ref>`)

func repairPhilemonVerses(s string) string {
	if !strings.Contains(s, "Phile") {
		return s
	}
	return philemonVerseRe.ReplaceAllStringFunc(s, func(m string) string {
		p := philemonVerseRe.FindStringSubmatch(m)
		if len(p) != 5 {
			return m
		}
		verse, _ := strconv.Atoi(p[2])
		if verse < 1 || !verseInBook(57, 1, verse) {
			return m
		}
		out := fmt.Sprintf(`<ref onclick="bcv(57,1,%d)">%s %d</ref>`, verse, p[1], verse)
		if p[4] == "" {
			return out
		}
		end, _ := strconv.Atoi(p[4])
		if end == verse || !verseInBook(57, 1, end) {
			return m
		}
		return out + p[3] + fmt.Sprintf(`<ref onclick="bcv(57,1,%d)">%d</ref>`, end, end)
	})
}

// threeJohnVerseRe matches "3Jo 15" stored as chapter 15. 3 John has one chapter.
var threeJohnVerseRe = regexp.MustCompile(`(?i)<ref\b[^>]*onclick="bcv\(64,\s*(\d+)\s*,\s*(\d+)\s*\)"[^>]*>(3\s*Jo)\s+(\d{1,3})</ref>`)

func repairThreeJohnVerses(s string) string {
	if !strings.Contains(strings.ToLower(s), "3jo") {
		return s
	}
	matches := threeJohnVerseRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		b.WriteString(s[last:m[0]])
		last = m[1]
		verse, _ := strconv.Atoi(s[m[8]:m[9]])
		storedChapter, _ := strconv.Atoi(s[m[2]:m[3]])
		storedVerse, _ := strconv.Atoi(s[m[4]:m[5]])
		if verse < 1 || !verseInBook(64, 1, verse) || (storedChapter == 1 && storedVerse == verse) {
			b.WriteString(s[m[0]:m[1]])
			continue
		}
		next := m[1]
		for next < len(s) && (s[next] == ' ' || s[next] == '\t' || s[next] == '\n' || s[next] == '\r') {
			next++
		}
		if next < len(s) && ((s[next] >= 'A' && s[next] <= 'Z') || (s[next] >= 'a' && s[next] <= 'z')) {
			b.WriteString(s[m[0]:m[1]])
			continue
		}
		fmt.Fprintf(&b, `<ref onclick="bcv(64,1,%d)">%s %d</ref>`, verse, s[m[6]:m[7]], verse)
	}
	b.WriteString(s[last:])
	return b.String()
}

// markIsVerseRe matches "in Mk. is 1:35". The word is English. The verse is Mark.
var markIsVerseRe = regexp.MustCompile(`(^|[^A-Za-z])(Mk)\.?\s*<ref\b[^>]*onclick="bcv\(\d+,\d+,\d+\)"[^>]*>is\s+(\d{1,3}):(\d{1,3})([^<]*)</ref>`)

// englishIsIsaiahRe matches the English word "is" stored as Isaiah, as in "the sequel is 7:25".
var englishIsIsaiahRe = regexp.MustCompile(`<ref\b[^>]*onclick="bcv\(23,\d+,\d+\)"[^>]*>(is\s+\d{1,3}:\d{1,3}[^<]*)</ref>`)

func repairEnglishIsNotIsaiah(s string) string {
	if !strings.Contains(s, ">is ") {
		return s
	}
	s = markIsVerseRe.ReplaceAllStringFunc(s, func(m string) string {
		p := markIsVerseRe.FindStringSubmatch(m)
		if len(p) != 6 {
			return m
		}
		chapter, _ := strconv.Atoi(p[3])
		verse, _ := strconv.Atoi(p[4])
		if !lxxVerseOK(41, chapter, verse) {
			return m
		}
		return p[1] + fmt.Sprintf(`<ref onclick="bcv(41,%d,%d)">Mk. %d:%d%s</ref>`, chapter, verse, chapter, verse, p[5])
	})
	return englishIsIsaiahRe.ReplaceAllString(s, "$1")
}

// kingdomsBook reads the Septuagint numbering 1–4 Kingdoms, which this commentary
// stores as Reg. 1 and 2 are Samuel. 3 and 4 are 1 and 2 Kings.
func kingdomsBook(number int) int {
	switch number {
	case 1:
		return 9
	case 2:
		return 10
	case 3:
		return 11
	case 4:
		return 12
	}
	return 0
}

// bookBeforeVerseRe matches a book name left outside a verse link, as in
// Sir. <ref onclick="bcv(40,13,17)">13:17</ref>. The link opens the chapter
// under discussion instead of the book that is written beside it.
var bookBeforeVerseRe = regexp.MustCompile(`(?i)((?:[1-4](?:th)?\s+)?[A-Za-z]{2,16})\.?\s*<ref\b([^>]*onclick="bcv\()\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*(\)"[^>]*>)(\d{1,3}):(\d{1,3})((?:[-–]\d{1,3}(?::\d{1,3})?)?)</ref>`)

func repairBookBeforeVerseLink(s string) string {
	if !strings.Contains(s, "</ref>") {
		return s
	}
	matches := bookBeforeVerseRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || len(m) < 20 {
			continue
		}
		name := s[m[2]:m[3]]
		chapter, _ := strconv.Atoi(s[m[14]:m[15]])
		verse, _ := strconv.Atoi(s[m[16]:m[17]])
		// 2:12</ref>Gal <ref>2:12 stays for the repeated-verse repair.
		// Gen <ref>28:16 stays for the repair that changes only the book number.
		if sameVerseJustClosed(s[:m[2]], chapter, verse) || namedVerseKeepsItsPlace(name) {
			continue
		}
		book := deuterocanonBook(name)
		if book == 0 {
			book = esdrasBook(name, chapter)
		}
		if book == 0 && sirachOnlyAbbrev(name, chapter) {
			book = 87
		}
		if book == 0 {
			book = plainCanonicalBook(name)
		}
		if book == 0 {
			continue
		}
		have, _ := strconv.Atoi(s[m[6]:m[7]])
		storedChapter, _ := strconv.Atoi(s[m[8]:m[9]])
		storedVerse, _ := strconv.Atoi(s[m[10]:m[11]])
		if chapter != storedChapter || verse != storedVerse || book == have || !lxxVerseOK(book, chapter, verse) {
			continue
		}
		tail := ""
		if m[18] >= 0 {
			tail = s[m[18]:m[19]]
		}
		b.WriteString(s[last:m[0]])
		fmt.Fprintf(&b, `<ref onclick="bcv(%d,%d,%d)">%s. %d:%d%s</ref>`, book, chapter, verse, strings.TrimSpace(name), chapter, verse, tail)
		last = m[1]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// sameVerseJustClosed reports that the previous link already names this chapter and verse.
func sameVerseJustClosed(prefix string, chapter, verse int) bool {
	end := len(prefix)
	for end > 0 && (prefix[end-1] == ' ' || prefix[end-1] == '\t') {
		end--
	}
	if !strings.HasSuffix(prefix[:end], "</ref>") {
		return false
	}
	open := strings.LastIndex(prefix[:end], "<ref")
	if open < 0 {
		return false
	}
	closeTag := end - len("</ref>")
	if closeTag <= open {
		return false
	}
	labelAt := strings.LastIndex(prefix[open:closeTag], ">")
	if labelAt < 0 {
		return false
	}
	label := prefix[open+labelAt+1 : closeTag]
	if strings.ContainsFunc(label, unicode.IsLetter) {
		return false
	}
	found := closedVerseRe.FindAllStringSubmatch(prefix[open:end], -1)
	if len(found) == 0 {
		return false
	}
	last := found[len(found)-1]
	gotChapter, _ := strconv.Atoi(last[1])
	gotVerse, _ := strconv.Atoi(last[2])
	return gotChapter == chapter && gotVerse == verse
}

var closedVerseRe = regexp.MustCompile(`bcv\(\d+,(\d+),(\d+)\)`)

// namedVerseKeepsItsPlace leaves Gen, Exodus, and the other books whose
// repair changes only the stored book number. The printed word stays where it is.
func namedVerseKeepsItsPlace(name string) bool {
	switch strings.ToLower(strings.TrimSpace(strings.TrimSuffix(name, "."))) {
	case "gen", "exod", "exo", "lev", "num", "deut", "deu", "josh":
		return true
	}
	return false
}

// sirachOnlyAbbrev reads Ecc. when the chapter cannot be Ecclesiastes.
// Ecclesiastes has 12 chapters. Sirach has 51. Chapters 1–12 stay plain.
func sirachOnlyAbbrev(name string, chapter int) bool {
	switch strings.ToLower(strings.TrimSpace(strings.TrimSuffix(name, "."))) {
	case "ecc", "eccl", "eccles":
		return chapter >= 13 && chapter <= 51
	}
	return false
}

// numberedEzraPlain reads a printed "4Ezr. 7:26" or "1 Ezra 3:3".
// 2 Ezra stays the canonical book. 4 Ezra is the apocalypse, and 1 Ezra is the Greek book.
func numberedEzraPlain(name string, chapter int) int {
	n := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(name, ".")))
	num, word := "", n
	if fields := strings.Fields(n); len(fields) == 2 {
		num, word = fields[0], fields[1]
	} else if len(n) > 1 && n[0] >= '1' && n[0] <= '4' {
		num, word = n[:1], n[1:]
	}
	word = strings.TrimSuffix(word, ".")
	if word != "ezra" && word != "ezr" && word != "esr" && word != "esra" {
		return 0
	}
	switch num {
	case "1":
		if chapter >= 1 && chapter <= 9 {
			return 76
		}
	case "4":
		if chapter >= 1 && chapter <= 16 {
			return 77
		}
	}
	return 0
}

// bookNameOverLabelRe matches a book written in front of a link that names a
// different book, as in 1 Macc. <ref onclick="bcv(27,1,44)">Dan 1:44-54</ref>.
var bookNameOverLabelRe = regexp.MustCompile(`(?i)([A-Za-z]{3,16}\s+)?((?:[1-4]\s+)?[A-Za-z]{2,16})\.?\s*<ref\b[^>]*onclick=["']bcv\(\d+,\s*\d+,\s*\d+\)["'][^>]*>([A-Za-z]{2,12})\s+(\d{1,3}):(\d{1,3})((?:[-–]\d{1,3}(?::\d{1,3})?)?)</ref>`)

func bookWordBefore(word string) bool {
	switch strings.ToLower(strings.TrimSpace(word)) {
	case "maccabees", "macc", "mac", "esdras", "esdr", "esd", "sirach", "tobit", "wisdom", "wisd":
		return true
	}
	return false
}

func citationNameIsBook(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	n = strings.TrimSuffix(n, ".")
	fields := strings.Fields(n)
	if len(fields) == 2 {
		number := fields[0]
		if number == "4th" {
			number = "4"
		}
		if len(number) == 1 && number[0] >= '1' && number[0] <= '4' {
			if esdrasWord(fields[1]) || fields[1] == "macc" || fields[1] == "mac" || fields[1] == "maccabees" {
				return true
			}
		}
	}
	switch n {
	case "wisd", "ecclus", "ecclesiasticus", "sirach", "tobit":
		return true
	}
	return false
}

func labelRangeExists(book, chapter, verse int, tail string) bool {
	if n := parser.GetChaptersCount(book); n > 0 && chapter > n {
		return false
	}
	if !verseInBook(book, chapter, verse) {
		return false
	}
	endChapter, endVerse, ranged := rangeEnd(chapter, tail)
	if !ranged {
		return true
	}
	if n := parser.GetChaptersCount(book); n > 0 && endChapter > n {
		return false
	}
	return verseInBook(book, endChapter, endVerse)
}

func namedRangeOK(book, chapter, verse int, tail string) bool {
	if !lxxVerseOK(book, chapter, verse) {
		return false
	}
	endChapter, endVerse, ranged := rangeEnd(chapter, tail)
	if !ranged {
		return true
	}
	return lxxVerseOK(book, endChapter, endVerse)
}

// normalizeRangeDash turns a Windows or HTML dash in a printed range into an en dash
// so the end verse can be checked. &#150; is the dash Barnes stored in Cant. 1:2&#150;5:1.
func normalizeRangeDash(tail string) string {
	if tail == "" {
		return tail
	}
	tail = strings.NewReplacer("&ndash;", "–", "&mdash;", "–", "—", "–").Replace(tail)
	if strings.Contains(tail, "&#") {
		tail = strings.ReplaceAll(repairWindowsPunctuation(tail), "—", "–")
	}
	return tail
}

func rangeEnd(chapter int, tail string) (int, int, bool) {
	tail = strings.TrimSpace(tail)
	if tail == "" {
		return chapter, 0, false
	}
	tail = strings.TrimLeft(tail, "-– ")
	endChapter, endVerse := chapter, 0
	if i := strings.IndexByte(tail, ':'); i >= 0 {
		endChapter, _ = strconv.Atoi(tail[:i])
		endVerse, _ = strconv.Atoi(tail[i+1:])
	} else {
		endVerse, _ = strconv.Atoi(tail)
	}
	return endChapter, endVerse, endVerse > 0
}

func repairBookNameOverWrongLabel(s string) string {
	if !strings.Contains(s, "<ref") {
		return s
	}
	return bookNameOverLabelRe.ReplaceAllStringFunc(s, func(m string) string {
		p := bookNameOverLabelRe.FindStringSubmatch(m)
		if len(p) != 7 || bookWordBefore(p[1]) || !citationNameIsBook(p[2]) {
			return m
		}
		chapter, _ := strconv.Atoi(p[4])
		verse, _ := strconv.Atoi(p[5])
		book := deuterocanonBook(p[2])
		if book == 0 {
			book = esdrasBook(p[2], chapter)
		}
		if book == 0 || !namedRangeOK(book, chapter, verse, p[6]) {
			return m
		}
		labelBook, ok := parser.LookupBook(p[3])
		if !ok || labelBook == book {
			return m
		}
		return p[1] + fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s. %d:%d%s</ref>`, book, chapter, verse, strings.TrimSpace(p[2]), chapter, verse, p[6])
	})
}

// deutContRe matches the next verse of a deuterocanon citation when that next
// verse was labeled with a book that does not contain it, as in
// 1 Macc. 1:20-24, Dan 8:41-50. Daniel 8 has no verse 41.
var deutContRe = regexp.MustCompile(`(?i)(<ref\b[^>]*onclick="bcv\()(\d+),(\d+),(\d+)(\)"[^>]*>[^<]*</ref>)(\s*[,;]\s*)<ref\b[^>]*onclick=["']bcv\(\d+,\s*\d+,\s*\d+\)["'][^>]*>([A-Za-z]{2,12})\s+(\d{1,3}):(\d{1,3})((?:[-–]\d{1,3}(?::\d{1,3})?)?)</ref>`)

func repairDeuterocanonContinuation(s string) string {
	if !strings.Contains(s, "</ref>") {
		return s
	}
	s = repairDeuterocanonList(s)
	for i := 0; i < 4; i++ {
		next := deutContRe.ReplaceAllStringFunc(s, func(m string) string {
			p := deutContRe.FindStringSubmatch(m)
			if len(p) != 11 {
				return m
			}
			book, _ := strconv.Atoi(p[2])
			if book < 70 {
				return m
			}
			chapter, _ := strconv.Atoi(p[3])
			labelChapter, _ := strconv.Atoi(p[8])
			verse, _ := strconv.Atoi(p[9])
			labelBook, ok := parser.LookupBook(p[7])
			if !ok || labelBook == book || labelRangeExists(labelBook, labelChapter, verse, p[10]) || !namedRangeOK(book, chapter, verse, p[10]) {
				return m
			}
			return p[1] + p[2] + "," + p[3] + "," + p[4] + p[5] + p[6] + fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%d:%d%s</ref>`, book, chapter, verse, chapter, verse, p[10])
		})
		if next == s {
			break
		}
		s = next
	}
	return s
}

// deutListRe matches two or more following citations that repeat one book name,
// as in 2 Mac. 5:25, Mat 5:26; Mat 6:11; Mat 15:1. One different book, such as
// Esther 5:10, stays.
var deutListRe = regexp.MustCompile(`(?i)(<ref\b[^>]*onclick="bcv\()(\d+),(\d+),(\d+)(\)"[^>]*>[^<]*</ref>)((?:\s*[,;]\s*<ref\b[^>]*onclick=["']bcv\(\d+,\s*\d+,\s*\d+\)["'][^>]*>[A-Za-z]{2,12}\s+\d{1,3}:\d{1,3}(?:[-–]\d{1,3}(?::\d{1,3})?)?</ref>){2,})`)
var deutListItemRe = regexp.MustCompile(`(?i)(\s*[,;]\s*)<ref\b[^>]*onclick=["']bcv\(\d+,\s*\d+,\s*\d+\)["'][^>]*>([A-Za-z]{2,12})\s+(\d{1,3}):(\d{1,3})((?:[-–]\d{1,3}(?::\d{1,3})?)?)</ref>`)

func repairDeuterocanonList(s string) string {
	return deutListRe.ReplaceAllStringFunc(s, func(m string) string {
		p := deutListRe.FindStringSubmatch(m)
		if len(p) != 7 {
			return m
		}
		book, _ := strconv.Atoi(p[2])
		if book < 70 {
			return m
		}
		items := deutListItemRe.FindAllStringSubmatch(p[6], -1)
		if len(items) < 2 {
			return m
		}
		name := strings.ToLower(items[0][2])
		var b strings.Builder
		b.WriteString(p[1] + p[2] + "," + p[3] + "," + p[4] + p[5])
		for _, item := range items {
			if strings.ToLower(item[2]) != name {
				return m
			}
			chapter, _ := strconv.Atoi(item[3])
			verse, _ := strconv.Atoi(item[4])
			if !namedRangeOK(book, chapter, verse, item[5]) {
				return m
			}
			fmt.Fprintf(&b, `%s<ref onclick="bcv(%d,%d,%d)">%d:%d%s</ref>`, item[1], book, chapter, verse, chapter, verse, item[5])
		}
		return b.String()
	})
}

// plainMacCiteRe matches an unlinked citation such as 1 Mac. 2:32-38.
var plainMacCiteRe = regexp.MustCompile(`(?i)(^|[^A-Za-z0-9>]|</?(?:p|br|div|li|h[1-6]|em|strong|span|sup|sub|font|heb|grk|lat|gk|gu|u|i|b)\b[^>]*>|</a>)([1-4])\s+Mac\.?\s+(\d{1,3}):(\d{1,3})((?:[-–]\d{1,3})?)`)

// plainMaccabeesCiteRe matches an unlinked citation such as 1 Maccabees 4:52-59.
var plainMaccabeesCiteRe = regexp.MustCompile(`(?i)(^|[^A-Za-z0-9>]|</?(?:p|br|div|li|h[1-6]|em|strong|span|sup|sub|font|heb|grk|lat|gk|gu|u|i|b)\b[^>]*>|</a>)([1-4])\s+Maccabees\s+(\d{1,3}):(\d{1,3})((?:[-–]\d{1,3}(?::\d{1,3})?)?)`)

func linkPlainMaccabees(s string) string {
	if !strings.Contains(s, "Mac") && !strings.Contains(s, "mac") {
		return s
	}
	s = applyPlainMac(s, plainMacCiteRe, "Mac.", false)
	return applyPlainMac(s, plainMaccabeesCiteRe, "Maccabees", true)
}

func applyPlainMac(s string, re *regexp.Regexp, label string, knownChapters bool) string {
	matches := re.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || lxxInsideRef(s, m[4]) {
			continue
		}
		number, _ := strconv.Atoi(s[m[4]:m[5]])
		chapter, _ := strconv.Atoi(s[m[6]:m[7]])
		verse, _ := strconv.Atoi(s[m[8]:m[9]])
		book := 80 + number
		if knownChapters {
			n := parser.GetChaptersCount(book)
			if n < 1 || chapter > n || !verseInBook(book, chapter, verse) {
				continue
			}
		} else if !lxxVerseOK(book, chapter, verse) {
			continue
		}
		prefix := ""
		if m[2] >= 0 {
			prefix = s[m[2]:m[3]]
		}
		tail := ""
		if m[10] >= 0 {
			tail = s[m[10]:m[11]]
		}
		b.WriteString(s[last:m[0]])
		fmt.Fprintf(&b, `%s<ref onclick="bcv(%d,%d,%d)">%d %s %d:%d%s</ref>`, prefix, book, chapter, verse, number, label, chapter, verse, tail)
		last = m[1]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// plainDeuterocanonRe matches an unlinked citation such as Tobit 1:6-8.
var plainDeuterocanonRe = regexp.MustCompile(`(?i)(^|[^A-Za-z0-9>]|</?(?:p|br|div|li|h[1-6]|em|strong|span|sup|sub|font|heb|grk|lat|gk|gu|u|i|b)\b[^>]*>|</a>)(Wisdom of Solomon|4th Esdras|1 Esdras|2 Esdras|3 Esdras|4 Esdras|Ecclesiasticus|Sirach|Tobit|Judith|Baruch)(?:\s+|\s*,\s*)(\d{1,3}):(\d{1,3})((?:[-–]\d{1,3}(?::\d{1,3})?)?)`)

func plainDeuterocanonBook(name string) int {
	switch strings.ToLower(name) {
	case "sirach", "ecclesiasticus":
		return 87
	case "tobit":
		return 88
	case "judith":
		return 80
	case "baruch":
		return 70
	case "wisdom of solomon":
		return 89
	case "1 esdras":
		return 76
	case "2 esdras":
		return 77
	}
	return 0
}

func linkPlainDeuterocanon(s string) string {
	if !strings.Contains(s, "irach") && !strings.Contains(s, "cclesiasticus") && !strings.Contains(s, "obit") && !strings.Contains(s, "udith") && !strings.Contains(s, "sdras") && !strings.Contains(s, "aruch") && !strings.Contains(s, "isdom") {
		return s
	}
	matches := plainDeuterocanonRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || lxxInsideRef(s, m[4]) {
			continue
		}
		name := s[m[4]:m[5]]
		book := plainDeuterocanonBook(name)
		chapter, _ := strconv.Atoi(s[m[6]:m[7]])
		verse, _ := strconv.Atoi(s[m[8]:m[9]])
		if book == 0 {
			book = esdrasBook(name, chapter)
		}
		if n := parser.GetChaptersCount(book); book < 1 || n < 1 || chapter > n || !verseInBook(book, chapter, verse) {
			continue
		}
		prefix := ""
		if m[2] >= 0 {
			prefix = s[m[2]:m[3]]
		}
		b.WriteString(s[last:m[0]])
		fmt.Fprintf(&b, `%s<ref onclick="bcv(%d,%d,%d)">%s</ref>`, prefix, book, chapter, verse, s[m[4]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// abbrevNumberedDeutRe matches 1 Macc. 13:51 and 2 Esd. 12:33.
var abbrevNumberedDeutRe = regexp.MustCompile(`(?i)(^|[^A-Za-z0-9>]|</?(?:p|br|div|li|h[1-6]|em|strong|span|sup|sub|font|heb|grk|lat|gk|gu|u|i|b)\b[^>]*>|</a>)([1-4])\s+(Macc|Esd)\.\s*(\d{1,3}):(\d{1,3})((?:[-–]\d{1,3}(?::\d{1,3})?)?)`)

// abbrevNamedDeutRe matches Sir. 28:2, Ecclus. 48:1, and Sap. 16:13.
var abbrevNamedDeutRe = regexp.MustCompile(`(?i)(^|[^A-Za-z0-9>]|</?(?:p|br|div|li|h[1-6]|em|strong|span|sup|sub|font|heb|grk|lat|gk|gu|u|i|b)\b[^>]*>|</a>)(Ecclus|Sap|Wis|Sir|Tob|Bar|Jdt)(?:\.\s*,?\s*|,\s*)(\d{1,3}):(\d{1,3})((?:[-–]\d{1,3}(?::\d{1,3})?)?)`)

func abbreviatedDeuterocanonBook(number int, word string, chapter int) int {
	switch strings.ToLower(word) {
	case "macc":
		if number >= 1 && number <= 4 {
			return 80 + number
		}
	case "esd":
		return esdrasBook(strconv.Itoa(number)+" esd", chapter)
	case "ecclus", "sir":
		return 87
	case "sap", "wis":
		return 89
	case "tob":
		return 88
	case "bar":
		return 70
	case "jdt":
		return 80
	}
	return 0
}

func applyAbbreviatedDeuterocanon(s string, re *regexp.Regexp, numbered bool) string {
	matches := re.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || lxxInsideRef(s, m[4]) {
			continue
		}
		number := 0
		wordStart, chapterStart := 4, 6
		if numbered {
			number, _ = strconv.Atoi(s[m[4]:m[5]])
			wordStart, chapterStart = 6, 8
		}
		word := s[m[wordStart]:m[wordStart+1]]
		if strings.EqualFold(word, "bar") {
			from := m[wordStart] - 16
			if from < 0 {
				from = 0
			}
			if strings.Contains(strings.ToLower(s[from:m[wordStart]]), "apoc") {
				continue
			}
		}
		chapter, _ := strconv.Atoi(s[m[chapterStart]:m[chapterStart+1]])
		verse, _ := strconv.Atoi(s[m[chapterStart+2]:m[chapterStart+3]])
		book := abbreviatedDeuterocanonBook(number, word, chapter)
		if !lxxVerseOK(book, chapter, verse) {
			continue
		}
		prefix := ""
		if m[2] >= 0 {
			prefix = s[m[2]:m[3]]
		}
		b.WriteString(s[last:m[0]])
		fmt.Fprintf(&b, `%s<ref onclick="bcv(%d,%d,%d)">%s</ref>`, prefix, book, chapter, verse, s[m[4]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

func linkAbbreviatedDeuterocanon(s string) string {
	low := strings.ToLower(s)
	if !strings.Contains(low, "macc.") && !strings.Contains(low, "esd.") && !strings.Contains(low, "ecclus.") && !strings.Contains(low, "sap.") && !strings.Contains(low, "wis.") && !strings.Contains(low, "sir.") && !strings.Contains(low, "tob.") && !strings.Contains(low, "bar.") && !strings.Contains(low, "jdt.") {
		return s
	}
	s = applyAbbreviatedDeuterocanon(s, abbrevNumberedDeutRe, true)
	return applyAbbreviatedDeuterocanon(s, abbrevNamedDeutRe, false)
}

// plainCanonicalCiteRe matches a book left as words, such as Rev. 2:26 or Mat 19:4.
var plainCanonicalCiteRe = regexp.MustCompile(`(?i)(^|[^A-Za-z0-9>]|</?(?:p|br|div|li|h[1-6]|em|strong|span|sup|sub|font|heb|grk|lat|gk|gu|u|i|b)\b[^>]*>|</a>)((?:[1-4]\s*)?[A-Za-z]{2,16})\.?\s+(\d{1,3}):(\d{1,3})((?:(?:[-–]|&ndash;|&mdash;|&#0*150;|&#0*151;)\d{1,3}(?::\d{1,3})?)?)`)

// twoLetterBook names a book in two letters. Words such as "is", "am", and "he"
// stay out, and "jn" needs the period handled by the caller.
func twoLetterBook(word string) bool {
	switch word {
	case "ps", "le", "lv", "jg", "ex", "ge", "gn", "mt", "mk", "lk", "ro", "rm", "ga", "ac", "pr", "nu", "nm", "jb", "dt":
		return true
	}
	return false
}

func plainCanonicalBook(name string) int {
	n := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(name, ".")))
	switch n {
	case "jud", "son", "ch", "chap", "man", "sus", "ecc", "eccl", "eccles":
		return 0
	}
	fields := strings.Fields(n)
	word := n
	if len(fields) == 2 {
		word = fields[1]
	} else if len(word) < 3 && !twoLetterBook(word) {
		return 0
	}
	// The Maccabees linker already accepted the books whose chapters are known.
	// 3 Maccabees has no chapter count, so 16:3 must stay plain.
	if word == "maccabees" {
		return 0
	}
	book, ok := parser.LookupBook(n)
	if !ok {
		return 0
	}
	return book
}

// romanOneBookRe matches "I Cor. 7:19". The capital I is the Roman numeral for the first book.
var romanOneBookRe = regexp.MustCompile(`(^|[^A-Za-z])I\s+(Cor|Thess|Pet|Sam|Ki|Tim|Mac)\.\s+(\d{1,3}):(\d{1,3})`)

func romanOneBook(name string) int {
	switch strings.ToLower(name) {
	case "cor":
		return 46
	case "thess":
		return 52
	case "pet":
		return 60
	case "sam":
		return 9
	case "ki":
		return 11
	case "tim":
		return 54
	case "mac":
		return 81
	}
	return 0
}

func repairRomanOneBooks(s string) string {
	if !strings.Contains(s, "I ") {
		return s
	}
	return romanOneBookRe.ReplaceAllStringFunc(s, func(m string) string {
		p := romanOneBookRe.FindStringSubmatch(m)
		if len(p) != 5 {
			return m
		}
		book := romanOneBook(p[2])
		chapter, _ := strconv.Atoi(p[3])
		verse, _ := strconv.Atoi(p[4])
		if book == 0 || !lxxVerseOK(book, chapter, verse) {
			return m
		}
		return p[1] + fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">I %s. %d:%d</ref>`, book, chapter, verse, p[2], chapter, verse)
	})
}

// shortOneLetterRe matches "1 P 1:7", "1 S 23:21", and "2 T 1:14".
// One letter is not enough for a book until the number in front of it is known.
var shortOneLetterRe = regexp.MustCompile(`(?i)(^|[^A-Za-z0-9>])([12])\s+([PST])\.?\s+(\d{1,3}):(\d{1,3})((?:(?:[-–]|&ndash;|&mdash;|&#0*150;|&#0*151;)\d{1,3}(?::\d{1,3})?)?)`)

func shortOneLetterBook(number int, letter string, chapter, verse int) int {
	switch strings.ToLower(letter) {
	case "p":
		if number == 1 {
			return 60
		}
		return 61
	case "s":
		if number == 1 {
			return 9
		}
		return 10
	case "t":
		tim, thess := 55, 53
		if number == 1 {
			tim, thess = 54, 52
		}
		okTim := lxxVerseOK(tim, chapter, verse)
		okThess := lxxVerseOK(thess, chapter, verse)
		if okTim && !okThess {
			return tim
		}
		if okThess && !okTim {
			return thess
		}
	}
	return 0
}

func repairShortOneLetterBooks(s string) string {
	if !strings.Contains(s, ":") {
		return s
	}
	matches := shortOneLetterRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || lxxInsideRef(s, m[4]) {
			continue
		}
		number, _ := strconv.Atoi(s[m[4]:m[5]])
		chapter, _ := strconv.Atoi(s[m[8]:m[9]])
		verse, _ := strconv.Atoi(s[m[10]:m[11]])
		book := shortOneLetterBook(number, s[m[6]:m[7]], chapter, verse)
		if book == 0 || !lxxVerseOK(book, chapter, verse) {
			continue
		}
		end := m[1]
		if m[12] >= 0 && m[13] > m[12] {
			tail := s[m[12]:m[13]]
			if !namedRangeOK(book, chapter, verse, normalizeRangeDash(tail)) {
				coded := strings.Contains(tail, "&#") || strings.Contains(tail, "&ndash;") || strings.Contains(tail, "&mdash;")
				if !coded {
					continue
				}
				end = m[11]
			}
		}
		prefix := ""
		if m[2] >= 0 {
			prefix = s[m[2]:m[3]]
		}
		b.WriteString(s[last:m[0]])
		fmt.Fprintf(&b, `%s<ref onclick="bcv(%d,%d,%d)">%s</ref>`, prefix, book, chapter, verse, s[m[4]:end])
		last = end
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// baruchSixBrokenRe matches a stored link whose book is the word Bar, not a book number.
var baruchSixBrokenRe = regexp.MustCompile(`onclick="bcv\((?:『Bar』|'Bar'),6,(\d+)\)"`)

// baruchSixPlainRe matches "Bar. 6:61" and "Baruch 6:8". Baruch has five chapters.
// Chapter 6 is the Epistle of Jeremiah.
var baruchSixPlainRe = regexp.MustCompile(`(?i)(^|[^A-Za-z0-9>])((?:Baruch|Bar)\.?\s+6:(\d{1,3}))`)

var epistleJerRe = regexp.MustCompile(`(?i)(<i>\s*Ep\.?\s+Jer(?:em)?\.?\s*</i>\s+)(\d{1,3})`)

func repairBaruchSix(s string) string {
	if strings.Contains(s, "『Bar』") || strings.Contains(s, "'Bar'") {
		s = baruchSixBrokenRe.ReplaceAllStringFunc(s, func(m string) string {
			p := baruchSixBrokenRe.FindStringSubmatch(m)
			if len(p) != 2 {
				return m
			}
			verse, _ := strconv.Atoi(p[1])
			if !verseInBook(79, 1, verse) {
				return m
			}
			return fmt.Sprintf(`onclick="bcv(79,1,%d)"`, verse)
		})
	}
	if strings.Contains(strings.ToLower(s), "bar") {
		s = linkPlainBaruchSix(s)
	}
	if strings.Contains(strings.ToLower(s), "ep") && strings.Contains(strings.ToLower(s), "jer") {
		s = epistleJerRe.ReplaceAllStringFunc(s, func(m string) string {
			p := epistleJerRe.FindStringSubmatch(m)
			if len(p) != 3 {
				return m
			}
			verse, _ := strconv.Atoi(p[2])
			if !verseInBook(79, 1, verse) {
				return m
			}
			return p[1] + fmt.Sprintf(`<ref onclick="bcv(79,1,%d)">%d</ref>`, verse, verse)
		})
	}
	return s
}

func linkPlainBaruchSix(s string) string {
	matches := baruchSixPlainRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || lxxInsideRef(s, m[4]) {
			continue
		}
		verse, _ := strconv.Atoi(s[m[6]:m[7]])
		if !verseInBook(79, 1, verse) {
			continue
		}
		prefix := ""
		if m[2] >= 0 {
			prefix = s[m[2]:m[3]]
		}
		b.WriteString(s[last:m[0]])
		fmt.Fprintf(&b, `%s<ref onclick="bcv(79,1,%d)">%s</ref>`, prefix, verse, s[m[4]:m[5]])
		last = m[1]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// additEstherRefRe matches "Addit. Esther, 11:6" stored as the commentary page's book.
// Esther has ten chapters, so chapter 11 is the Greek addition and must not open that page.
var additEstherRefRe = regexp.MustCompile(`(?i)(Addit\.?\s+Esther</i>,\s*)<ref\b[^>]*onclick="bcv\(\d+,(\d+),\d+\)"[^>]*>([^<]*)</ref>`)

func repairAdditionsToEsther(s string) string {
	if !strings.Contains(strings.ToLower(s), "addit") {
		return s
	}
	return additEstherRefRe.ReplaceAllStringFunc(s, func(m string) string {
		p := additEstherRefRe.FindStringSubmatch(m)
		if len(p) != 4 {
			return m
		}
		chapter, _ := strconv.Atoi(p[2])
		if chapter <= 10 {
			return m
		}
		return p[1] + p[3]
	})
}

// belDragonVerRe matches "Bel and the Dragon, ver. 42" stored as the commentary page's book.
var belDragonVerRe = regexp.MustCompile(`(?i)(Bel and the Dragon,?\s*(?:ver\.?|v\.)\s*<ref\b[^>]*onclick="bcv\()\d+,\d+,(\d+)(\)"[^>]*>)(\d+)(</ref>)`)

var belDragonPlainRe = regexp.MustCompile(`(?i)(^|[^A-Za-z])(Bel and the Dragon),?\s+(\d{1,3})`)

func repairBelAndTheDragon(s string) string {
	if !strings.Contains(s, "Dragon") {
		return s
	}
	s = belDragonVerRe.ReplaceAllStringFunc(s, func(m string) string {
		p := belDragonVerRe.FindStringSubmatch(m)
		if len(p) != 6 || p[2] != p[4] {
			return m
		}
		verse, _ := strconv.Atoi(p[4])
		if !lxxVerseOK(73, 1, verse) {
			return m
		}
		return p[1] + fmt.Sprintf("73,1,%d", verse) + p[3] + p[4] + p[5]
	})
	matches := belDragonPlainRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || lxxInsideRef(s, m[4]) || (m[1] < len(s) && s[m[1]] == ':') {
			continue
		}
		verse, _ := strconv.Atoi(s[m[6]:m[7]])
		if !lxxVerseOK(73, 1, verse) {
			continue
		}
		prefix := ""
		if m[2] >= 0 {
			prefix = s[m[2]:m[3]]
		}
		b.WriteString(s[last:m[0]])
		fmt.Fprintf(&b, `%s<ref onclick="bcv(73,1,%d)">%s</ref>`, prefix, verse, s[m[4]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// susannaVerRe matches "Susannah, ver. 39" stored as the commentary page's book.
var susannaVerRe = regexp.MustCompile(`(?i)(Susannah?,?\s*ver\.?\s*<ref\b[^>]*onclick="bcv\()\d+,\d+,(\d+)(\)"[^>]*>)(\d+)(</ref>)`)

var susAbbrevRe = regexp.MustCompile(`(?i)(Sus\.\s*v\.\s*<ref\b[^>]*onclick="bcv\()\d+,\d+,(\d+)(\)"[^>]*>)(\d+)(</ref>)`)

var susannaPlainRe = regexp.MustCompile(`(?i)(^|[^A-Za-z])(Susannah?),?\s+(\d{1,3})`)

func repairSusanna(s string) string {
	if !strings.Contains(strings.ToLower(s), "susan") && !strings.Contains(s, "Sus.") {
		return s
	}
	s = susAbbrevRe.ReplaceAllStringFunc(s, func(m string) string {
		p := susAbbrevRe.FindStringSubmatch(m)
		if len(p) != 6 || p[2] != p[4] {
			return m
		}
		verse, _ := strconv.Atoi(p[4])
		if !lxxVerseOK(75, 1, verse) {
			return m
		}
		return p[1] + fmt.Sprintf("75,1,%d", verse) + p[3] + p[4] + p[5]
	})
	s = susannaVerRe.ReplaceAllStringFunc(s, func(m string) string {
		p := susannaVerRe.FindStringSubmatch(m)
		if len(p) != 6 || p[2] != p[4] {
			return m
		}
		verse, _ := strconv.Atoi(p[4])
		if !lxxVerseOK(75, 1, verse) {
			return m
		}
		return p[1] + fmt.Sprintf("75,1,%d", verse) + p[3] + p[4] + p[5]
	})
	matches := susannaPlainRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || lxxInsideRef(s, m[4]) || (m[1] < len(s) && s[m[1]] == ':') {
			continue
		}
		verse, _ := strconv.Atoi(s[m[6]:m[7]])
		if !lxxVerseOK(75, 1, verse) {
			continue
		}
		prefix := ""
		if m[2] >= 0 {
			prefix = s[m[2]:m[3]]
		}
		b.WriteString(s[last:m[0]])
		fmt.Fprintf(&b, `%s<ref onclick="bcv(75,1,%d)">%s</ref>`, prefix, verse, s[m[4]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// manassesVerRe matches "Prayer of Manasses, ver. 7" stored as the commentary page's book.
var manassesVerRe = regexp.MustCompile(`(?i)(Prayer of Manass(?:es|eh),?\s*ver\.?\s*<ref\b[^>]*onclick="bcv\()\d+,\d+,(\d+)(\)"[^>]*>)(\d+)(</ref>)`)

func repairPrayerOfManasses(s string) string {
	if !strings.Contains(s, "Manass") && !strings.Contains(s, "manass") {
		return s
	}
	return manassesVerRe.ReplaceAllStringFunc(s, func(m string) string {
		p := manassesVerRe.FindStringSubmatch(m)
		if len(p) != 6 || p[2] != p[4] {
			return m
		}
		verse, _ := strconv.Atoi(p[4])
		if verse < 1 || verse > 15 {
			return m
		}
		return p[1] + fmt.Sprintf("85,1,%d", verse) + p[3] + p[4] + p[5]
	})
}

// psalmsSolomonVerses is the last verse of each chapter in the installed Septuagint.
// Ps. Sol. 9:19 is a longer edition, so that verse stays text.
var psalmsSolomonVerses = [...]int{8, 37, 12, 25, 19, 6, 10, 34, 11, 8, 9, 6, 12, 10, 13, 15, 46, 12}

var psalmsSolomonRe = regexp.MustCompile(`(?i)(^|[^A-Za-z0-9>]|</?(?:p|br|div|li|h[1-6]|em|strong|span|sup|sub|font|heb|grk|lat|gk|gu|u|i|b)\b[^>]*>|</a>)((?:Pss|Ps)\.?\s*[-–]?\s*Sol\.?|Psalms of Solomon)\s+(\d{1,3}):(\d{1,3})((?:[-–]\d{1,3}(?::\d{1,3})?)?)`)

func psalmsSolomonVerseOK(chapter, verse int) bool {
	if chapter < 1 || chapter > len(psalmsSolomonVerses) || verse < 1 {
		return false
	}
	return verse <= psalmsSolomonVerses[chapter-1]
}

func linkPsalmsOfSolomon(s string) string {
	if !strings.Contains(s, "Sol") && !strings.Contains(s, "sol.") {
		return s
	}
	matches := psalmsSolomonRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || lxxInsideRef(s, m[4]) {
			continue
		}
		chapter, _ := strconv.Atoi(s[m[6]:m[7]])
		verse, _ := strconv.Atoi(s[m[8]:m[9]])
		if !psalmsSolomonVerseOK(chapter, verse) {
			continue
		}
		prefix := ""
		if m[2] >= 0 {
			prefix = s[m[2]:m[3]]
		}
		b.WriteString(s[last:m[0]])
		fmt.Fprintf(&b, `%s<ref onclick="bcv(90,%d,%d)">%s</ref>`, prefix, chapter, verse, s[m[4]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// songThreeVerRe matches "Song of the Three Children, ver. 26" stored as the commentary page's book.
var songThreeVerRe = regexp.MustCompile(`(?i)(Song of the Three Children, ver\. <ref\b[^>]*onclick="bcv\()\d+,\d+,(\d+)(\)"[^>]*>)(\d+)(</ref>)`)

var songThreePlainRe = regexp.MustCompile(`(?i)(^|[^A-Za-z])(Song of (?:the )?Three Child(?:ren)?\.?)\s*,?\s+(\d{1,3})`)

var songThreeHolyRe = regexp.MustCompile(`(?i)(^|[^A-Za-z])(Song of the Three Holy Children)\s+(\d{1,3}):(\d{1,3})`)

func repairSongOfTheThree(s string) string {
	if !strings.Contains(s, "Three") {
		return s
	}
	s = songThreeVerRe.ReplaceAllStringFunc(s, func(m string) string {
		p := songThreeVerRe.FindStringSubmatch(m)
		if len(p) != 6 || p[2] != p[4] {
			return m
		}
		verse, _ := strconv.Atoi(p[4])
		if !lxxVerseOK(72, 1, verse) {
			return m
		}
		return p[1] + fmt.Sprintf("72,1,%d", verse) + p[3] + p[4] + p[5]
	})
	s = linkSongThreePlain(s, songThreePlainRe, true)
	return linkSongThreePlain(s, songThreeHolyRe, false)
}

func linkSongThreePlain(s string, re *regexp.Regexp, verseOnly bool) string {
	matches := re.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || lxxInsideRef(s, m[4]) || (verseOnly && m[1] < len(s) && s[m[1]] == ':') {
			continue
		}
		chapter, verse := 1, 0
		if verseOnly {
			verse, _ = strconv.Atoi(s[m[6]:m[7]])
		} else {
			chapter, _ = strconv.Atoi(s[m[6]:m[7]])
			verse, _ = strconv.Atoi(s[m[8]:m[9]])
		}
		if !lxxVerseOK(72, chapter, verse) {
			continue
		}
		prefix := ""
		if m[2] >= 0 {
			prefix = s[m[2]:m[3]]
		}
		b.WriteString(s[last:m[0]])
		fmt.Fprintf(&b, `%s<ref onclick="bcv(72,%d,%d)">%s</ref>`, prefix, chapter, verse, s[m[4]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

func linkPlainCanonicalCitations(s string) string {
	if !strings.Contains(s, ":") {
		return s
	}
	matches := plainCanonicalCiteRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || lxxInsideRef(s, m[4]) {
			continue
		}
		name := s[m[4]:m[5]]
		book := plainCanonicalBook(name)
		if book == 0 && m[5] < len(s) && s[m[5]] == '.' {
			switch strings.ToLower(name) {
			case "he":
				book = 58
			case "jn":
				book = 43
			}
		}
		chapter, _ := strconv.Atoi(s[m[6]:m[7]])
		verse, _ := strconv.Atoi(s[m[8]:m[9]])
		if book == 0 {
			switch strings.ToLower(name) {
			case "ph":
				book = 50
			case "ca":
				book = 22
			case "neb":
				book = 16
			}
		}
		if book == 0 && sirachOnlyAbbrev(name, chapter) {
			book = 87
		}
		if book == 0 {
			book = numberedEzraPlain(name, chapter)
		}
		tail := ""
		if m[10] >= 0 {
			tail = s[m[10]:m[11]]
		}
		if book == 0 || !lxxVerseOK(book, chapter, verse) {
			continue
		}
		if book == 70 {
			from := m[4] - 16
			if from < 0 {
				from = 0
			}
			if strings.Contains(strings.ToLower(s[from:m[4]]), "apoc") {
				continue
			}
		}
		end := m[1]
		if tail != "" && !namedRangeOK(book, chapter, verse, normalizeRangeDash(tail)) {
			coded := strings.Contains(tail, "&#") || strings.Contains(tail, "&ndash;") || strings.Contains(tail, "&mdash;")
			if !coded {
				continue
			}
			end = m[9]
		}
		prefix := ""
		if m[2] >= 0 {
			prefix = s[m[2]:m[3]]
		}
		b.WriteString(s[last:m[0]])
		fmt.Fprintf(&b, `%s<ref onclick="bcv(%d,%d,%d)">%s</ref>`, prefix, book, chapter, verse, s[m[4]:end])
		last = end
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// repeatedVerseRe matches a named verse that is printed twice. The second copy
// points at the chapter under discussion: Exod 16:35</ref>Exo <ref>16:35</ref>.
// The name can also sit only on that second copy: 2:12</ref>Gal <ref>2:12</ref>.
var repeatedVerseRe = regexp.MustCompile(`(?i)(<ref\b[^>]*onclick="bcv\()(\d+),(\d+),(\d+)(\)"[^>]*>)([^<]*)(</ref>)([A-Za-z]{2,12}) <ref\b[^>]*onclick="bcv\(\d+,(\d+),(\d+)\)"[^>]*>[^<]*</ref>`)

func repeatedNameAgrees(label, abbrev string, book int) bool {
	abbrev = strings.TrimSpace(abbrev)
	if len(abbrev) < 2 || book <= 0 {
		return false
	}
	low := strings.ToLower(abbrev)
	label = strings.TrimSpace(label)
	if label != "" {
		first := label[0]
		if ((first >= 'A' && first <= 'Z') || (first >= 'a' && first <= 'z')) && strings.HasPrefix(strings.ToLower(label), low) {
			return true
		}
	}
	// A two-letter word such as "He" is also a book abbreviation. Require the
	// longer name, or a book already written in the first link.
	if len(abbrev) >= 3 {
		if n, ok := parser.LookupBook(abbrev); ok && n == book {
			return true
		}
	}
	for _, word := range strings.Fields(label) {
		word = strings.Trim(word, ".,;:()[]")
		if word == "" {
			continue
		}
		n, ok := parser.LookupBook(word)
		if !ok || n != book {
			continue
		}
		bare := word
		if len(bare) > 1 && bare[0] >= '1' && bare[0] <= '4' {
			bare = strings.TrimSpace(bare[1:])
		}
		if strings.HasPrefix(strings.ToLower(bare), low) {
			return true
		}
	}
	return false
}

func labelNamesBook(label string, book int) bool {
	for _, word := range strings.Fields(label) {
		word = strings.Trim(word, ".,;:()[]")
		if n, ok := parser.LookupBook(word); ok && n == book {
			return true
		}
	}
	return false
}

func repairRepeatedVerseLinks(s string) string {
	if !strings.Contains(s, "</ref>") {
		return s
	}
	for n := 0; n < 4; n++ {
		next := repeatedVerseRe.ReplaceAllStringFunc(s, func(m string) string {
			p := repeatedVerseRe.FindStringSubmatch(m)
			if len(p) != 11 || p[3] != p[9] || p[4] != p[10] {
				return m
			}
			book, _ := strconv.Atoi(p[2])
			if !repeatedNameAgrees(p[6], p[8], book) {
				return m
			}
			label := p[6]
			if !labelNamesBook(label, book) {
				label = strings.TrimSpace(p[8] + " " + strings.TrimSpace(label))
			}
			return p[1] + p[2] + "," + p[3] + "," + p[4] + p[5] + label + p[7]
		})
		if next == s {
			break
		}
		s = next
	}
	return s
}

// namedVerseBeforeRe matches a book name left outside a verse link whose label
// is only the chapter and verse, as in Gen <ref onclick="bcv(40,28,16)">28:16-30</ref>.
var namedVerseBeforeRe = regexp.MustCompile(`(?i)\b(Gen|Exod|Exo|Lev|Num|Deut|Deu|Josh)\s+<ref\b[^>]*onclick="bcv\((\d+),(\d+),(\d+)\)"[^>]*>(\d{1,3}):(\d{1,3})`)

func repairNamedVerseBeforeLink(s string) string {
	if !strings.Contains(s, "<ref") {
		return s
	}
	matches := namedVerseBeforeRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last {
			continue
		}
		name := s[m[2]:m[3]]
		have, _ := strconv.Atoi(s[m[4]:m[5]])
		storedChapter, _ := strconv.Atoi(s[m[6]:m[7]])
		storedVerse, _ := strconv.Atoi(s[m[8]:m[9]])
		chapter, _ := strconv.Atoi(s[m[10]:m[11]])
		verse, _ := strconv.Atoi(s[m[12]:m[13]])
		if storedChapter != chapter || storedVerse != verse {
			continue
		}
		book, ok := parser.LookupBook(name)
		if !ok || book == have || !lxxVerseOK(book, chapter, verse) {
			continue
		}
		b.WriteString(s[last:m[4]])
		b.WriteString(strconv.Itoa(book))
		last = m[5]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// judCiteRe matches "Jud" with no period before a verse link, as in
// Jud <ref onclick="bcv(40,13,10)">13:10</ref>. Chapter 1 is Jude.
// Chapters 2–16 are Judith. Josephus ("Bell. Jud") and Tertullian ("Adv. Jud")
// are not Bible books.
var judCiteRe = regexp.MustCompile(`(?i)Jud\s*<ref\b([^>]*onclick="bcv\()\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*(\)"[^>]*>)(\d{1,3}):(\d{1,3})</ref>`)
var judClassicalRe = regexp.MustCompile(`(?i)(?:Bell|Adv|Adversus)\.\s*$`)
var judTestamentRe = regexp.MustCompile(`(?i)Patriarchs,\s*$`)

func repairJudCitations(s string) string {
	if !strings.Contains(s, "Jud <ref") && !strings.Contains(s, "Jud<ref") {
		return s
	}
	matches := judCiteRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last {
			continue
		}
		prefixStart := m[0] - 24
		if prefixStart < 0 {
			prefixStart = 0
		}
		if judClassicalRe.MatchString(s[prefixStart:m[0]]) {
			continue
		}
		have, _ := strconv.Atoi(s[m[4]:m[5]])
		storedChapter, _ := strconv.Atoi(s[m[6]:m[7]])
		storedVerse, _ := strconv.Atoi(s[m[8]:m[9]])
		chapter, _ := strconv.Atoi(s[m[12]:m[13]])
		verse, _ := strconv.Atoi(s[m[14]:m[15]])
		if chapter != storedChapter || verse != storedVerse {
			continue
		}
		book := 0
		if chapter == 1 {
			book = 65
		} else if chapter >= 2 && chapter <= 16 {
			wider := m[0] - 48
			if wider < 0 {
				wider = 0
			}
			if judTestamentRe.MatchString(s[wider:m[0]]) {
				continue
			}
			book = 80
		}
		if book == 0 || book == have || !lxxVerseOK(book, chapter, verse) {
			continue
		}
		b.WriteString(s[last:m[0]])
		fmt.Fprintf(&b, `<ref onclick="bcv(%d,%d,%d)">Jud %d:%d</ref>`, book, chapter, verse, chapter, verse)
		last = m[1]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// eccChapterRe matches Ecc or Eccl before a verse link. Ecclesiastes has 12
// chapters, so a higher chapter is Ecclesiasticus (Sirach). "Hist. Ecc 5:16"
// stays, and the full word Ecclesiastes is not this abbreviation.
var eccChapterRe = regexp.MustCompile(`(?i)(^|[^A-Za-z])(Ecc|Eccl)\.?([^A-Za-z])\s*<ref\b([^>]*onclick="bcv\()\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*(\)"[^>]*>)(\d{1,3}):(\d{1,3})</ref>`)

func repairEcclesiasticusChapters(s string) string {
	if !strings.Contains(s, "Ecc") && !strings.Contains(s, "ecc") {
		return s
	}
	return eccChapterRe.ReplaceAllStringFunc(s, func(m string) string {
		p := eccChapterRe.FindStringSubmatch(m)
		if len(p) != 11 {
			return m
		}
		have, _ := strconv.Atoi(p[5])
		storedChapter, _ := strconv.Atoi(p[6])
		storedVerse, _ := strconv.Atoi(p[7])
		chapter, _ := strconv.Atoi(p[9])
		verse, _ := strconv.Atoi(p[10])
		if chapter != storedChapter || verse != storedVerse || chapter <= 12 || chapter > 51 || have == 87 {
			return m
		}
		if !lxxVerseOK(87, chapter, verse) {
			return m
		}
		return p[1] + fmt.Sprintf(`<ref onclick="bcv(87,%d,%d)">%s. %d:%d</ref>`, chapter, verse, p[2], chapter, verse)
	})
}

// eccInsideRe matches "Ecc 35:23" when the abbreviation is inside the link.
// Ecclesiastes has 12 chapters, so a higher chapter is Sirach.
var eccInsideRe = regexp.MustCompile(`(?i)<ref\b[^>]*onclick="bcv\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*\)"[^>]*>((?:Ecc|Eccl)\.?)\s+(\d{1,3}):(\d{1,3})</ref>`)

func repairEcclesiasticusInside(s string) string {
	if !strings.Contains(s, "Ecc") && !strings.Contains(s, "ecc") {
		return s
	}
	return eccInsideRe.ReplaceAllStringFunc(s, func(m string) string {
		p := eccInsideRe.FindStringSubmatch(m)
		if len(p) != 7 {
			return m
		}
		have, _ := strconv.Atoi(p[1])
		storedChapter, _ := strconv.Atoi(p[2])
		storedVerse, _ := strconv.Atoi(p[3])
		chapter, _ := strconv.Atoi(p[5])
		verse, _ := strconv.Atoi(p[6])
		if have == 87 || chapter != storedChapter || verse != storedVerse || chapter <= 12 || chapter > 51 {
			return m
		}
		if !lxxVerseOK(87, chapter, verse) {
			return m
		}
		return fmt.Sprintf(`<ref onclick="bcv(87,%d,%d)">%s %d:%d</ref>`, chapter, verse, p[4], chapter, verse)
	})
}

// splitThessRe matches a book number that was linked as N:N, as in
// 2:2</ref>Th <ref>1:7</ref> for 2 Thessalonians 1:7.
var splitThessRe = regexp.MustCompile(`(?i)<ref\b[^>]*onclick="bcv\(\d+,(\d+),(\d+)\)">(\d+):(\d+)</ref>\s*(Th|Thess)\.?\s*<ref\b[^>]*onclick="bcv\(\d+,(\d+),(\d+)\)">(\d+):(\d+)</ref>`)

func repairSplitThessalonians(s string) string {
	if !strings.Contains(s, "Th") && !strings.Contains(s, "th") {
		return s
	}
	return splitThessRe.ReplaceAllStringFunc(s, func(m string) string {
		p := splitThessRe.FindStringSubmatch(m)
		if len(p) != 10 {
			return m
		}
		storedChapter, _ := strconv.Atoi(p[1])
		storedVerse, _ := strconv.Atoi(p[2])
		labelChapter, _ := strconv.Atoi(p[3])
		labelVerse, _ := strconv.Atoi(p[4])
		if storedChapter != labelChapter || storedVerse != labelVerse || labelChapter != labelVerse || labelChapter < 1 || labelChapter > 2 {
			return m
		}
		chapter, _ := strconv.Atoi(p[6])
		verse, _ := strconv.Atoi(p[7])
		labelChapter2, _ := strconv.Atoi(p[8])
		labelVerse2, _ := strconv.Atoi(p[9])
		if chapter != labelChapter2 || verse != labelVerse2 {
			return m
		}
		book := 51 + labelChapter
		if !lxxVerseOK(book, chapter, verse) {
			return m
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%d %s. %d:%d</ref>`, book, chapter, verse, labelChapter, p[5], chapter, verse)
	})
}

// deuterocanonBook accepts the printed names of Sirach, Wisdom, Tobit, Baruch,
// Esdras, and the Maccabees. A classical title such as Josephus or Isaeus is
// not in that set, and a chapter Baruch does not contain stays unchanged.
// esdrasBook reads the scholarly numbers. 1 Esdras and 3 Esdras are the Greek
// book. 2 Esdras and 4 Esdras are the apocalypse. A bare Esd. in chapters 1–9
// stays plain, because that can be Ezra. Chapters 11–16 can only be 2 Esdras.
func esdrasWord(word string) bool {
	switch word {
	case "esd", "esdr", "esdras":
		return true
	}
	return false
}

func esdrasBook(name string, chapter int) int {
	n := strings.ToLower(strings.TrimSpace(name))
	n = strings.TrimSuffix(n, ".")
	n = strings.ReplaceAll(n, "4th", "4")
	fields := strings.Fields(n)
	if len(fields) == 1 && esdrasWord(fields[0]) {
		if chapter >= 11 && chapter <= 16 {
			return 77
		}
		return 0
	}
	if len(fields) != 2 || !esdrasWord(fields[1]) {
		return 0
	}
	number, err := strconv.Atoi(fields[0])
	if err != nil {
		return 0
	}
	switch number {
	case 1, 3:
		if chapter >= 1 && chapter <= 9 {
			return 76
		}
	case 2, 4:
		if chapter >= 1 && chapter <= 16 {
			return 77
		}
	}
	return 0
}

func deuterocanonBook(name string) int {
	book, ok := parser.LookupBook(strings.TrimSpace(name))
	if !ok {
		return 0
	}
	switch book {
	case 70, 76, 77, 81, 82, 83, 84, 87, 88, 89:
		return book
	}
	return 0
}

// kingdomsCiteRe matches a plain citation such as 3 Reg. 13:33.
var kingdomsCiteRe = regexp.MustCompile(`(?i)(^|[^A-Za-z0-9>]|</?(?:p|br|div|li|h[1-6]|em|strong|span|sup|sub|font|heb|grk|lat|gk|gu|u|i|b)\b[^>]*>|</a>)([1-4])\s+Reg\.\s*(\d{1,3}):(\d{1,3})`)

func linkLXXKingdoms(s string) string {
	if !strings.Contains(strings.ToLower(s), "reg.") {
		return s
	}
	matches := kingdomsCiteRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || lxxInsideRef(s, m[4]) {
			continue
		}
		number, _ := strconv.Atoi(s[m[4]:m[5]])
		book := kingdomsBook(number)
		chapter, _ := strconv.Atoi(s[m[6]:m[7]])
		verse, _ := strconv.Atoi(s[m[8]:m[9]])
		if !lxxVerseOK(book, chapter, verse) {
			continue
		}
		prefix := ""
		if m[2] >= 0 {
			prefix = s[m[2]:m[3]]
		}
		b.WriteString(s[last:m[0]])
		fmt.Fprintf(&b, `%s<ref onclick="bcv(%d,%d,%d)">%d Reg. %d:%d</ref>`, prefix, book, chapter, verse, number, chapter, verse)
		last = m[1]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// linkCitationContinuations opens the second verse of "Dan 2:4 to 7:28" and
// "1Sa 13:7 and 14:21". The book comes from the link that was just closed.
func linkCitationContinuations(s string) string {
	var buf strings.Builder
	pos := 0
	for pos < len(s) {
		loc := bcvElemRe.FindStringSubmatchIndex(s[pos:])
		if loc == nil {
			buf.WriteString(s[pos:])
			break
		}
		end := pos + loc[1]
		buf.WriteString(s[pos:end])
		book, _ := strconv.Atoi(s[pos+loc[2] : pos+loc[3]])
		chap, _ := strconv.Atoi(s[pos+loc[4] : pos+loc[5]])
		chapterOnly := citationLabelHasNoVerse(s[pos+loc[0] : end])
		dottedChapter := citationIsDottedChapter(s[pos+loc[0] : end])
		pos = end
		for {
			cm := citeContRe.FindStringSubmatchIndex(s[pos:])
			if cm == nil {
				gm := citeGapRe.FindStringSubmatchIndex(s[pos:])
				if gm == nil || strings.ContainsAny(s[pos+gm[2]:pos+gm[3]], "0123456789") {
					if chapterOnly {
						if andLeadsToAnotherBook(s, pos) {
							break
						}
						if chapterHyphenContinuation(&buf, s, &pos, book) {
							dottedChapter = false
							continue
						}
						if chapterNumberContinuation(&buf, s, &pos, book, chap, dottedChapter) {
							dottedChapter = false
							continue
						}
						if bareVerseContinuation(&buf, s, &pos, book, chap) {
							continue
						}
					} else if bareVerseContinuation(&buf, s, &pos, book, chap) {
						continue
					}
					if romanChapterContinuation(&buf, s, &pos, book, &chap) {
						continue
					}
					break
				}
				chapter, _ := strconv.Atoi(s[pos+gm[4] : pos+gm[5]])
				verse, _ := strconv.Atoi(s[pos+gm[6] : pos+gm[7]])
				if parser.GetChaptersCount(book) < chapter || chapter < 1 || !verseInBook(book, chapter, verse) {
					break
				}
				span := 0
				if sm := citeSpanRe.FindStringSubmatchIndex(s[pos+gm[1]:]); sm != nil && sm[0] == 0 {
					span = sm[1]
				}
				buf.WriteString(s[pos+gm[2] : pos+gm[3]])
				label := s[pos+gm[4] : pos+gm[1]+span]
				fmt.Fprintf(&buf, `<ref onclick="emitEvent('bcv', [%d,%d,%d]); return false;">%s</ref>`, book, chapter, verse, html.EscapeString(label))
				chap = chapter
				pos += gm[1] + span
				continue
			}
			chapter, _ := strconv.Atoi(s[pos+cm[4] : pos+cm[5]])
			verse, _ := strconv.Atoi(s[pos+cm[6] : pos+cm[7]])
			if parser.GetChaptersCount(book) < chapter || chapter < 1 || !verseInBook(book, chapter, verse) {
				break
			}
			span := 0
			if sm := citeSpanRe.FindStringSubmatchIndex(s[pos+cm[1]:]); sm != nil && sm[0] == 0 {
				span = sm[1]
			}
			raw := s[pos+cm[0] : pos+cm[1]+span]
			lead := 0
			for lead < len(raw) && (raw[lead] == ' ' || raw[lead] == '\t' || raw[lead] == '\n' || raw[lead] == '\r') {
				lead++
			}
			label := raw[lead:]
			if label != "" && strings.ContainsRune(",;.(，；、", rune(label[0])) {
				lead++
				for lead < len(raw) && (raw[lead] == ' ' || raw[lead] == '\t') {
					lead++
				}
				label = raw[lead:]
			}
			buf.WriteString(raw[:lead])
			fmt.Fprintf(&buf, `<ref onclick="emitEvent('bcv', [%d,%d,%d]); return false;">%s</ref>`, book, chapter, verse, html.EscapeString(label))
			chap = chapter
			pos += cm[1] + span
		}
	}
	if buf.Len() == 0 {
		return s
	}
	return buf.String()
}

func citationLabel(elem string) string {
	i := strings.Index(elem, ">")
	if i < 0 || i+1 >= len(elem) {
		return ""
	}
	label := elem[i+1:]
	if cut := strings.Index(label, "</"); cut >= 0 {
		label = label[:cut]
	}
	return label
}

func citationLabelHasNoVerse(elem string) bool {
	label := citationLabel(elem)
	return label != "" && !strings.Contains(label, ":") && !strings.Contains(label, "：")
}

func citationIsDottedChapter(elem string) bool {
	label := citationLabel(elem)
	return strings.Contains(label, ".") && !strings.Contains(label, ":") && !strings.Contains(label, "：")
}

// anotherBookFollows reports that the number belongs to the next citation,
// as in "Psalms 18 and 2 Samuel 22" and "Romans 5 and 1 Corinthians 15".
func anotherBookFollows(s string, at int) bool {
	for at < len(s) && (s[at] == ' ' || s[at] == '\t') {
		at++
	}
	if at >= len(s) || s[at] < 'A' || s[at] > 'Z' {
		return false
	}
	end := at
	for end < len(s) && ((s[end] >= 'A' && s[end] <= 'Z') || (s[end] >= 'a' && s[end] <= 'z')) {
		end++
	}
	word := s[at:end]
	if _, ok := parser.LookupBook(word); ok {
		return true
	}
	if _, ok := parser.LookupBook("1 " + word); ok {
		return true
	}
	_, ok := parser.LookupBook("2 " + word)
	return ok
}

func andLeadsToAnotherBook(s string, pos int) bool {
	m := citeBareVerseRe.FindStringSubmatchIndex(s[pos:])
	if m == nil || !strings.Contains(strings.ToLower(s[pos+m[2]:pos+m[3]]), "and") {
		return false
	}
	return anotherBookFollows(s, pos+m[1])
}

func chapterListContinues(s string, at int) bool {
	return citeBareVerseRe.FindStringSubmatchIndex(s[at:]) != nil || chapterHyphenRe.FindStringSubmatchIndex(s[at:]) != nil
}

// chapterHyphenContinuation opens the second chapter of "Isaiah 40-66".
func chapterHyphenContinuation(buf *strings.Builder, s string, pos *int, book int) bool {
	m := chapterHyphenRe.FindStringSubmatchIndex(s[*pos:])
	if m == nil {
		return false
	}
	chapter, _ := strconv.Atoi(s[*pos+m[4] : *pos+m[5]])
	after := *pos + m[1]
	if after < len(s) && (s[after] == ':' || (s[after] == '.' && after+1 < len(s) && s[after+1] >= '0' && s[after+1] <= '9')) {
		return false
	}
	if chapter < 1 || parser.GetChaptersCount(book) < chapter {
		return false
	}
	buf.WriteString(s[*pos+m[2] : *pos+m[3]])
	fmt.Fprintf(buf, `<ref onclick="emitEvent('bcv', [%d,%d,1]); return false;">%s</ref>`, book, chapter, s[*pos+m[4]:*pos+m[5]])
	*pos += m[1]
	return true
}

// chapterNumberContinuation opens the next number in "Gen 1, 3, 4" and
// "Isa 36 and 37". The citation named a chapter, so the next number is another
// chapter. "Gen. 20, 16" is one verse, and that number stays a verse.
func chapterNumberContinuation(buf *strings.Builder, s string, pos *int, book, chap int, dotted bool) bool {
	m := citeBareVerseRe.FindStringSubmatchIndex(s[*pos:])
	if m == nil {
		return false
	}
	chapter, _ := strconv.Atoi(s[*pos+m[4] : *pos+m[5]])
	after := *pos + m[1]
	if after < len(s) && (s[after] == ':' || (s[after] == '.' && after+1 < len(s) && s[after+1] >= '0' && s[after+1] <= '9')) {
		return false
	}
	if chapter < 1 || parser.GetChaptersCount(book) < chapter {
		return false
	}
	sep := strings.ToLower(s[*pos+m[2] : *pos+m[3]])
	if dotted && !strings.Contains(sep, "and") && verseInBook(book, chap, chapter) && !chapterListContinues(s, after) {
		return false
	}
	buf.WriteString(s[*pos+m[2] : *pos+m[3]])
	fmt.Fprintf(buf, `<ref onclick="emitEvent('bcv', [%d,%d,1]); return false;">%s</ref>`, book, chapter, s[*pos+m[4]:*pos+m[5]])
	*pos += m[1]
	return true
}

// bareVerseContinuation opens the next number in "Isaiah 1:17, 18", "Gal. 3:24, 25",
// and "Ezekiel 20:11, 13, and 21". The number is another verse of the chapter just
// linked. ", 4:2" stays a chapter reference.
func bareVerseContinuation(buf *strings.Builder, s string, pos *int, book, chapter int) bool {
	m := citeBareVerseRe.FindStringSubmatchIndex(s[*pos:])
	if m == nil {
		return false
	}
	verse, _ := strconv.Atoi(s[*pos+m[4] : *pos+m[5]])
	after := *pos + m[1]
	if after < len(s) && (s[after] == ':' || (s[after] == '.' && after+1 < len(s) && s[after+1] >= '0' && s[after+1] <= '9')) {
		return false
	}
	if !verseInBook(book, chapter, verse) {
		return false
	}
	buf.WriteString(s[*pos+m[2] : *pos+m[3]])
	fmt.Fprintf(buf, `<ref onclick="emitEvent('bcv', [%d,%d,%d]); return false;">%s</ref>`, book, chapter, verse, s[*pos+m[4]:*pos+m[5]])
	*pos += m[1]
	return true
}

func romanChapterContinuation(buf *strings.Builder, s string, pos *int, book int, chap *int) bool {
	m := romanContRe.FindStringSubmatchIndex(s[*pos:])
	if m == nil {
		return false
	}
	chapter := romanChapterNumber(s[*pos+m[4] : *pos+m[5]])
	verse, _ := strconv.Atoi(s[*pos+m[6] : *pos+m[7]])
	if parser.GetChaptersCount(book) < chapter || chapter < 1 || !verseInBook(book, chapter, verse) {
		return false
	}
	buf.WriteString(s[*pos+m[2] : *pos+m[3]])
	fmt.Fprintf(buf, `<ref onclick="emitEvent('bcv', [%d,%d,%d]); return false;">%s</ref>`, book, chapter, verse, s[*pos+m[4]:*pos+m[7]])
	*pos += m[1]
	*chap = chapter
	return true
}

func consumeFollowingChapters(buf *strings.Builder, content string, pos, b, chapter int, verses bool, chapters int) int {
	for pos < len(content) {
		m := sameBookChapterFollowRe.FindStringSubmatchIndex(content[pos:])
		if m == nil || (pos+m[1] < len(content) && content[pos+m[1]] == ':') {
			return pos
		}
		num, _ := strconv.Atoi(content[pos+m[4] : pos+m[5]])
		if verses {
			if !verseInBook(b, chapter, num) {
				return pos
			}
			buf.WriteString(content[pos+m[2] : pos+m[3]])
			fmt.Fprintf(buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, b, chapter, num, content[pos+m[4]:pos+m[5]])
		} else {
			if num < 1 || num > chapters {
				return pos
			}
			buf.WriteString(content[pos+m[2] : pos+m[3]])
			fmt.Fprintf(buf, `<ref onclick="bcv(%d,%d,1)">%s</ref>`, b, num, content[pos+m[4]:pos+m[5]])
		}
		pos += m[1]
	}
	return pos
}

func skipSameBookChapter(s string, m []int) bool {
	start := m[0]
	lt := strings.LastIndex(s[:start], "<")
	if lt >= 0 && lt > strings.LastIndex(s[:start], ">") {
		return true
	}
	if open := strings.LastIndex(s[:start], "<ref"); open >= 0 && open > strings.LastIndex(s[:start], "</ref>") {
		return true
	}
	if open := strings.LastIndex(s[:start], "<a "); open >= 0 && open > strings.LastIndex(s[:start], "</a>") {
		return true
	}
	word := strings.ToLower(s[m[2]:m[3]])
	prevWord, prevBreak := previousWord(s, start)
	if prevBreak == ',' || prevBreak == ':' {
		return true
	}
	if prevWordIsWork(prevWord) {
		return true
	}
	if word == "chapter" || word == "chapters" {
		switch prevWord {
		case "in", "of", "see", "cf", "comp", "compare", "between", "through", "after", "before", "from", "and", "to", "into", "throughout", "within", "across":
			return false
		default:
			return true
		}
	}
	return false
}

func previousWord(s string, start int) (word string, brk byte) {
	j := start - 1
	for j >= 0 && (s[j] == ' ' || s[j] == '\t' || s[j] == '\n' || s[j] == '\r' || s[j] == '.') {
		if s[j] == '.' {
			brk = '.'
		}
		j--
	}
	if j < 0 {
		return "", brk
	}
	if s[j] == ',' || s[j] == ':' || s[j] == ';' {
		return "", s[j]
	}
	end := j
	for j >= 0 && ((s[j] >= 'A' && s[j] <= 'Z') || (s[j] >= 'a' && s[j] <= 'z') || (s[j] >= '0' && s[j] <= '9')) {
		j--
	}
	return strings.ToLower(s[j+1 : end+1]), brk
}

func prevWordIsWork(word string) bool {
	switch word {
	case "book", "vol", "volume", "part", "pt", "lib", "sec", "section", "page", "antiquities", "institutes",
		"i", "ii", "iii", "iv", "v", "vi", "vii", "viii", "ix", "x", "xi", "xii":
		return true
	}
	if word == "" {
		return false
	}
	for _, r := range word {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// windowsPunctRe matches a Windows-1252 punctuation mark stored as a Unicode
// control number. &#147; is not a quotation mark, so the quote never appeared.
var windowsPunctRe = regexp.MustCompile(`(?i)&#(?:0*(133|134|135|140|145|146|147|148|149|150|151|156)|x0*(85|86|87|8c|91|92|93|94|95|96|97|9c));`)

// The Biblical Illustrator stored a missing letter as a cent sign. The letter
// is not the same in every word: "to", "magic", "it", and "be".
var centLetterPhrases = [][2]string{
	{"never again &#162;o falter", "never again to falter"},
	{"tears them &#162;o pieces", "tears them to pieces"},
	{"magi&#162; power", "magic power"},
	{"years pass, &#162;o go", "years pass, to go"},
	{"seemed &#162;o go", "seemed to go"},
	{"regard &#162;o the", "regard to the"},
	{"that i&#162; is", "that it is"},
	{"not t&#162; destroy", "not to destroy"},
	{"ought &#162;o be", "ought to be"},
	{"commend &#162;o others", "commend to others"},
	{"men &#162;o fruitfulness", "men to fruitfulness"},
	{"applies &#162;o himself", "applies to himself"},
	{"endeavour &#162;o make", "endeavour to make"},
	{"learning &#162;o a wise", "learning to a wise"},
	{"progress b&#162; the same", "progress be the same"},
}

// Gill stored a dotted e as a control number, so Laërt. and aënis never showed it.
var (
	diaeresisEBeforeRe = regexp.MustCompile(`(?i)([A-Za-z])&#(?:0*137|x0*89);`)
	diaeresisEAfterRe  = regexp.MustCompile(`(?i)&#(?:0*137|x0*89);([A-Za-z])`)
)

// diaeresisIRe matches the dotted i Robertson stored as a control number.
// choïkos, noï, and Ioudaïzein never showed the diaeresis.
var diaeresisIRe = regexp.MustCompile(`(?i)&#(?:0*139|x0*8b);`)

var windowsPunct = map[int]string{
	133: "…", 134: "†", 135: "‡", 140: "Œ",
	145: "‘", 146: "’", 147: "“", 148: "”",
	149: "•", 150: "–", 151: "—", 156: "œ",
}

func repairWindowsPunctuation(s string) string {
	if s == "" {
		return s
	}
	if strings.Contains(s, "]&#154;") {
		// Robertson stored a stray control after the bracketed number on Koiné.
		s = strings.ReplaceAll(s, "]&#154;", "]")
	}
	if strings.Contains(s, "&#") {
		s = diaeresisIRe.ReplaceAllString(s, "\u00ef")
		if strings.Contains(s, "&#162;") {
			for _, pair := range centLetterPhrases {
				if strings.Contains(s, pair[0]) {
					s = strings.ReplaceAll(s, pair[0], pair[1])
				}
			}
		}
		s = diaeresisEBeforeRe.ReplaceAllString(s, "${1}\u00eb")
		s = diaeresisEAfterRe.ReplaceAllString(s, "\u00eb${1}")
		s = windowsPunctRe.ReplaceAllStringFunc(s, func(m string) string {
			parts := windowsPunctRe.FindStringSubmatch(m)
			if len(parts) != 3 {
				return m
			}
			raw := parts[1]
			base := 10
			if raw == "" {
				raw = parts[2]
				base = 16
			}
			n, err := strconv.ParseInt(raw, base, 32)
			if err != nil {
				return m
			}
			if repl, ok := windowsPunct[int(n)]; ok {
				return repl
			}
			return m
		})
	}
	return strings.NewReplacer(
		"\u0085", "…",
		"\u0086", "†",
		"\u0087", "‡",
		"\u008c", "Œ",
		"\u0091", "‘",
		"\u0092", "’",
		"\u0093", "“",
		"\u0094", "”",
		"\u0095", "•",
		"\u0096", "–",
		"\u0097", "—",
		"\u009c", "œ",
	).Replace(s)
}

func applyLegacyFontColors(s string) string {
	return strings.NewReplacer(
		"<font color='3'>", "<font color='brown'>",
		`<font color="3">`, `<font color="brown">`,
		"<font color='4'>", "<font color='navy'>",
		`<font color="4">`, `<font color="navy">`,
	).Replace(s)
}

func FetchMorphology(morphDBPath string, b, c, v int) []MorphWord {
	conn, err := OpenReadOnly(morphDBPath)
	if err != nil {
		return nil
	}
	rows, err := conn.Query("SELECT WordID, ClauseID, Book, Chapter, Verse, Word, LexicalEntry, MorphologyCode, Morphology, Lexeme, Transliteration, Pronunciation, Interlinear, Translation, Gloss FROM morphology WHERE Book=? AND Chapter=? AND Verse=? ORDER BY WordID", b, c, v)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []MorphWord
	for rows.Next() {
		var w MorphWord
		if err := rows.Scan(&w.WordID, &w.ClauseID, &w.Book, &w.Chapter, &w.Verse, &w.Word, &w.LexicalEntry, &w.MorphologyCode, &w.Morphology, &w.Lexeme, &w.Transliteration, &w.Pronunciation, &w.Interlinear, &w.Translation, &w.Gloss); err == nil {
			out = append(out, w)
		}
	}
	return out
}

// FetchMorphologySource reads one verse from a morphology file that may be the Septuagint.
// source is "main" or "alternate" when that column exists. The gloss column is Translation
// in the Hebrew file and LiteralTranslation in the Septuagint file.
func FetchMorphologySource(morphDBPath string, b, c, v int, source string) []MorphWord {
	conn, err := OpenReadOnly(morphDBPath)
	if err != nil {
		return nil
	}
	present := map[string]bool{}
	if rows, err := conn.Query("PRAGMA table_info(morphology)"); err == nil {
		for rows.Next() {
			var cid, notnull, pk int
			var name, ctype string
			var dflt any
			if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil {
				present[name] = true
			}
		}
		_ = rows.Close()
	}
	trans := "''"
	switch {
	case present["Translation"]:
		trans = "COALESCE(Translation, '')"
	case present["LiteralTranslation"]:
		trans = "COALESCE(LiteralTranslation, '')"
	}
	gloss := "''"
	if present["Gloss"] {
		gloss = "COALESCE(Gloss, '')"
	}
	q := fmt.Sprintf(`SELECT WordID, COALESCE(ClauseID, 0), Book, Chapter, Verse, COALESCE(Word, ''), COALESCE(LexicalEntry, ''), COALESCE(MorphologyCode, ''), COALESCE(Morphology, ''), COALESCE(Lexeme, ''), COALESCE(Transliteration, ''), COALESCE(Pronunciation, ''), COALESCE(Interlinear, ''), %s, %s FROM morphology WHERE Book=? AND Chapter=? AND Verse=?`, trans, gloss)
	args := []any{b, c, v}
	if source != "" && present["Source"] {
		q += ` AND Source=?`
		args = append(args, source)
	}
	q += ` ORDER BY WordID`
	rows, err := conn.Query(q, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []MorphWord
	for rows.Next() {
		var w MorphWord
		if err := rows.Scan(&w.WordID, &w.ClauseID, &w.Book, &w.Chapter, &w.Verse, &w.Word, &w.LexicalEntry, &w.MorphologyCode, &w.Morphology, &w.Lexeme, &w.Transliteration, &w.Pronunciation, &w.Interlinear, &w.Translation, &w.Gloss); err == nil {
			out = append(out, w)
		}
	}
	return out
}

func FetchXrefs(xrefDBPath string, b, c, v int) string {
	conn, err := OpenReadOnly(xrefDBPath)
	if err != nil {
		return ""
	}
	var info string
	_ = conn.QueryRow("SELECT Information FROM ScrollMapper WHERE Book=? AND Chapter=? AND Verse=? LIMIT 1", b, c, v).Scan(&info)
	return info
}

func FetchTSKE(xrefDBPath string, b, c, v int) string {
	conn, err := OpenReadOnly(xrefDBPath)
	if err != nil {
		return ""
	}
	var info string
	_ = conn.QueryRow("SELECT Information FROM TSKe WHERE Book=? AND Chapter=? AND Verse=? LIMIT 1", b, c, v).Scan(&info)
	return info
}

// strongPadRe turns a zero-padded Strong’s number into the stored id.
// G0026 is G26, and H07225G is H7225G.
var strongPadRe = regexp.MustCompile(`(?i)^([HG])0+(\d+)(.*)$`)

func canonicalStrongTopic(topic string) string {
	topic = strings.TrimSpace(topic)
	m := strongPadRe.FindStringSubmatch(topic)
	if m == nil {
		return topic
	}
	return strings.ToUpper(m[1]) + m[2] + m[3]
}

func FetchLexiconEntry(lexPath, topic string) string {
	conn, err := OpenReadOnly(lexPath)
	if err != nil {
		return ""
	}
	topic = canonicalStrongTopic(topic)
	var def string
	if err := conn.QueryRow("SELECT Definition FROM Lexicon WHERE Topic=? LIMIT 1", topic).Scan(&def); err == nil {
		html := PrepareStudyHTML(def)
		// A concordance is already a list of verse links. Parsing those links
		// again takes half a minute and the page stays empty while it runs.
		if concordanceLexicon(lexPath) {
			return html
		}
		return linkCitationContinuations(parser.NewVerseParser("eng").ParseText(html))
	}
	return ""
}

func concordanceLexicon(path string) bool {
	return strings.HasPrefix(strings.ToLower(filepath.Base(path)), "concordance")
}

type LexiconHit struct {
	Topic string `json:"topic"`
	Label string `json:"label"`
}

func SearchLexiconTopics(lexPath, query string, offset, limit int) []LexiconHit {
	return searchLexiconTopicsFast(lexPath, query, offset, limit)
}

func ListLexiconTopics(lexPath, prefix string, offset, limit int) []LexiconHit {
	out := []LexiconHit{}
	conn, err := OpenReadOnly(lexPath)
	if err != nil {
		return out
	}
	if limit <= 0 {
		limit = 80
	}
	if offset < 0 {
		offset = 0
	}
	q := `SELECT Topic FROM Lexicon`
	args := []any{}
	prefix = strings.TrimSpace(prefix)
	if prefix != "" {
		q += ` WHERE Topic LIKE ? ESCAPE '\'`
		args = append(args, likeEscape(prefix)+"%")
	}
	q += ` ORDER BY Topic LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := conn.Query(q, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var topic string
		if err := rows.Scan(&topic); err != nil || topic == "" {
			continue
		}
		out = append(out, LexiconHit{Topic: topic, Label: topic})
	}
	return out
}

func lexiconSnippet(def, query string) string {
	plain := PlainStudyText(def)
	if plain == "" {
		return ""
	}
	runes := []rune(plain)
	start := 0
	if query != "" {
		idx := strings.Index(strings.ToLower(plain), strings.ToLower(query))
		if idx > 0 {
			start = len([]rune(plain[:idx]))
			if start > 28 {
				start -= 28
			} else {
				start = 0
			}
		}
	}
	end := start + 72
	if end > len(runes) {
		end = len(runes)
	}
	snip := strings.TrimSpace(string(runes[start:end]))
	if start > 0 {
		snip = "…" + snip
	}
	if end < len(runes) {
		snip += "…"
	}
	return snip
}

type CollectionEntry struct {
	Tool     int    `json:"tool"`
	Number   int    `json:"number"`
	Topic    string `json:"topic"`
	Passages string `json:"passages"`
}

func SafeCollectionTable(table string) string {
	switch strings.ToUpper(strings.TrimSpace(table)) {
	case "PROMISES", "PARALLEL":
		return strings.ToUpper(strings.TrimSpace(table))
	default:
		return ""
	}
}

func PlainStudyText(s string) string {
	s = htmlTagRe.ReplaceAllString(s, " ")
	return strings.Join(strings.Fields(s), " ")
}

type CollectionTopic struct {
	Tool   int    `json:"tool"`
	Number int    `json:"number"`
	Topic  string `json:"topic"`
	Key    string `json:"key"`
}

func ListCollectionTopics(collDBPath, table, query string) []CollectionTopic {
	out := []CollectionTopic{}
	table = SafeCollectionTable(table)
	if table == "" {
		return out
	}
	conn, err := OpenReadOnly(collDBPath)
	if err != nil {
		return out
	}
	q := fmt.Sprintf("SELECT Tool, Number, Topic FROM %s", table)
	var args []any
	query = strings.TrimSpace(query)
	if tool, number, ok := splitCollectionKey(query); ok {
		q += " WHERE Tool=? AND Number=?"
		args = append(args, tool, number)
	} else if query != "" {
		q += " WHERE Topic LIKE ?"
		args = append(args, "%"+query+"%")
	}
	q += " ORDER BY Tool, Number"
	rows, err := conn.Query(q, args...)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var topic string
		var item CollectionTopic
		if err := rows.Scan(&item.Tool, &item.Number, &topic); err != nil {
			continue
		}
		item.Topic = PlainStudyText(topic)
		item.Key = fmt.Sprintf("%d.%d", item.Tool, item.Number)
		out = append(out, item)
	}
	return out
}

// FetchVerseCollections lists promise and parallel topics that cite this verse.
func FetchVerseCollections(collDBPath string, b, c, v int) map[string][]CollectionTopic {
	out := map[string][]CollectionTopic{
		"promises":  {},
		"parallels": {},
	}
	if b <= 0 || c <= 0 || v <= 0 {
		return out
	}
	conn, err := OpenReadOnly(collDBPath)
	if err != nil {
		return out
	}
	like := fmt.Sprintf("%%(%d, %d, %d)%%", b, c, v)
	tables := []struct {
		name string
		key  string
	}{
		{"PROMISES_INDEXES", "promises"},
		{"PARALLEL_INDEXES", "parallels"},
	}
	for _, table := range tables {
		rows, err := conn.Query(fmt.Sprintf("SELECT Tool, Number, Topic FROM %s WHERE Passages LIKE ? ORDER BY Tool, Number", table.name), like)
		if err != nil {
			continue
		}
		for rows.Next() {
			var item CollectionTopic
			var topic string
			if err := rows.Scan(&item.Tool, &item.Number, &topic); err != nil {
				continue
			}
			item.Topic = PlainStudyText(topic)
			item.Key = fmt.Sprintf("%d.%d", item.Tool, item.Number)
			out[table.key] = append(out[table.key], item)
		}
		rows.Close()
	}
	return out
}

// FetchChapterCollections lists promise and parallel topics that cite any verse in this chapter.
func FetchChapterCollections(collDBPath string, b, c int) map[string][]CollectionTopic {
	out := map[string][]CollectionTopic{
		"promises":  {},
		"parallels": {},
	}
	if b <= 0 || c <= 0 {
		return out
	}
	conn, err := OpenReadOnly(collDBPath)
	if err != nil {
		return out
	}
	like := fmt.Sprintf("%%(%d, %d, %%", b, c)
	tables := []struct {
		name string
		key  string
	}{
		{"PROMISES_INDEXES", "promises"},
		{"PARALLEL_INDEXES", "parallels"},
	}
	for _, table := range tables {
		rows, err := conn.Query(fmt.Sprintf("SELECT Tool, Number, Topic FROM %s WHERE Passages LIKE ? ORDER BY Tool, Number", table.name), like)
		if err != nil {
			continue
		}
		for rows.Next() {
			var item CollectionTopic
			var topic string
			if err := rows.Scan(&item.Tool, &item.Number, &topic); err != nil {
				continue
			}
			item.Topic = PlainStudyText(topic)
			item.Key = fmt.Sprintf("%d.%d", item.Tool, item.Number)
			out[table.key] = append(out[table.key], item)
		}
		rows.Close()
	}
	return out
}

func splitCollectionKey(query string) (int, int, bool) {
	parts := strings.Split(query, ".")
	if len(parts) != 2 {
		return 0, 0, false
	}
	tool, err1 := strconv.Atoi(parts[0])
	number, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	return tool, number, true
}

func FetchCollectionList(collDBPath, table, query string) []CollectionEntry {
	conn, err := OpenReadOnly(collDBPath)
	if err != nil {
		return nil
	}
	table = SafeCollectionTable(table)
	if table == "" {
		return nil
	}
	q := fmt.Sprintf("SELECT Tool, Number, Topic, Passages FROM %s", table)
	var args []any
	if query != "" {
		q += " WHERE Topic LIKE ? OR Passages LIKE ?"
		args = append(args, "%"+query+"%", "%"+query+"%")
	}
	q += " ORDER BY Tool, Number"
	rows, err := conn.Query(q, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []CollectionEntry
	for rows.Next() {
		var e CollectionEntry
		if err := rows.Scan(&e.Tool, &e.Number, &e.Topic, &e.Passages); err == nil {
			out = append(out, e)
		}
	}
	return out
}

var htmlTagRe = regexp.MustCompile(`<[^>]+>`)

func FetchCollectionEntry(collDBPath, table, number string) (string, string) {
	table = SafeCollectionTable(table)
	if table == "" {
		return "", ""
	}
	conn, err := OpenReadOnly(collDBPath)
	if err != nil {
		return "", ""
	}
	parts := strings.SplitN(strings.TrimSpace(number), ".", 2)
	if len(parts) == 2 {
		if _, err1 := strconv.Atoi(parts[0]); err1 == nil {
			if _, err2 := strconv.Atoi(parts[1]); err2 == nil {
				var topic, passages string
				_ = conn.QueryRow(fmt.Sprintf("SELECT Topic, Passages FROM %s WHERE Tool=? AND Number=? LIMIT 1", table), parts[0], parts[1]).Scan(&topic, &passages)
				return topic, passages
			}
		}
	}
	topic, passages := collectionTopicPassages(conn, table, "Topic=?", number)
	if passages == "" {
		topic, passages = collectionTopicPassages(conn, table, "Topic LIKE ?", "%"+number+"%")
		if topic == "" {
			topic = number
		}
	}
	return topic, passages
}

// collectionTopicPassages joins every matching topic. A title such as HOPE is stored twice,
// and the web promise search reads both sets of verses.
func collectionTopicPassages(conn *sql.DB, table, where string, arg any) (string, string) {
	rows, err := conn.Query(fmt.Sprintf("SELECT Topic, Passages FROM %s WHERE %s", table, where), arg)
	if err != nil {
		return "", ""
	}
	defer rows.Close()
	var passages []string
	label := ""
	same := true
	for rows.Next() {
		var topic, body string
		if err := rows.Scan(&topic, &body); err != nil {
			continue
		}
		plain := PlainStudyText(topic)
		if label == "" {
			label = plain
		} else if plain != label {
			same = false
		}
		if strings.TrimSpace(body) != "" {
			passages = append(passages, body)
		}
	}
	if !same {
		label = ""
	}
	return label, strings.Join(passages, "; ")
}

var (
	locationImageRefRe = regexp.MustCompile(`(?s)<ref onclick="openHtmlImage\([^)]*\)">.*?</ref>`)
	photosImgRe        = regexp.MustCompile(`(?i)<img[^>]*src="photos\.png"[^>]*>`)
)

type LocationPin struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lng  float64 `json:"lng"`
}

var locationIDRe = regexp.MustCompile(`^BL\d+$`)

func FetchLocationPoints(dbPath, table string, paths []string) []LocationPin {
	out := []LocationPin{}
	switch table {
	case "exlbli", "exlbli_tc", "exlbli_sc":
	default:
		return out
	}
	clean := make([]string, 0, len(paths))
	seen := map[string]bool{}
	for _, path := range paths {
		if !locationIDRe.MatchString(path) || seen[path] {
			continue
		}
		seen[path] = true
		clean = append(clean, path)
		if len(clean) >= 300 {
			break
		}
	}
	if len(clean) == 0 {
		return out
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}
	holders := make([]string, len(clean))
	args := make([]any, len(clean))
	for i, path := range clean {
		holders[i] = "?"
		args[i] = path
	}
	rows, err := conn.Query(
		fmt.Sprintf("SELECT path, location, lat, lng FROM %s WHERE path IN (%s)", table, strings.Join(holders, ",")),
		args...,
	)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id, name, latS, lngS string
		if err := rows.Scan(&id, &name, &latS, &lngS); err != nil {
			continue
		}
		lat, errLat := strconv.ParseFloat(latS, 64)
		lng, errLng := strconv.ParseFloat(lngS, 64)
		if errLat != nil || errLng != nil || (lat == 0 && lng == 0) {
			continue
		}
		out = append(out, LocationPin{ID: id, Name: name, Lat: lat, Lng: lng})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func FetchLocationPoint(dbPath, table, path string) (string, float64, float64) {
	switch table {
	case "exlbli", "exlbli_tc", "exlbli_sc":
	default:
		return "", 0, 0
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return "", 0, 0
	}
	var name, latS, lngS string
	if err := conn.QueryRow(fmt.Sprintf("SELECT location, lat, lng FROM %s WHERE path=? LIMIT 1", table), path).Scan(&name, &latS, &lngS); err != nil {
		return "", 0, 0
	}
	lat, _ := strconv.ParseFloat(latS, 64)
	lng, _ := strconv.ParseFloat(lngS, 64)
	return name, lat, lng
}

func StripLocationChrome(html string) string {
	html = locationImageRefRe.ReplaceAllString(html, "")
	html = photosImgRe.ReplaceAllString(html, "")
	return html
}

// AddGoogleEarthLink puts a Google Earth link beside the live map link.
// English, Traditional Chinese, and Simplified Chinese articles use different wording.
func AddGoogleEarthLink(html, earth, lang string) string {
	if earth == "" || !strings.Contains(earth, "earth.google.com") {
		return html
	}
	label := "Google Earth"
	from, to := "Click HERE for a Live Google Map</ref>", "Google Map</ref>"
	switch lang {
	case "tc":
		label = "Google 地球"
		from, to = "點擊此處查看即時 Google 地圖</ref>", "Google 地圖</ref>"
	case "sc":
		label = "Google 地球"
		from, to = "点击此处查看即时 Google 地图</ref>", "Google 地图</ref>"
	}
	if !strings.Contains(html, from) {
		return html
	}
	link := fmt.Sprintf(` <ref onclick="emitEvent('website', ['%s']); return false;">%s</ref>`, earth, label)
	return strings.Replace(html, from, to+link, 1)
}

func FetchDataEntry(dbPath, table, path string) string {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return ""
	}
	var content string
	_ = conn.QueryRow(fmt.Sprintf("SELECT content FROM %s WHERE path=? LIMIT 1", table), path).Scan(&content)
	if strings.TrimSpace(content) != "" {
		content = parser.NewVerseParser("eng").ParseText(content)
		// A Traditional or Simplified article also contains plain citations
		// such as 羅馬書 11:36. The English pass leaves those as text.
		if lang := studyArticleLang(table); lang != "" {
			content = parser.NewVerseParser(lang).ParseText(content)
			// The stored line often kept only the closing tag, as in 羅馬書 11:36</a>.
			content = strings.ReplaceAll(content, "</ref></a>", "</ref>")
			content = strings.ReplaceAll(content, "</ref></u>", "</ref>")
		}
	}
	return PrepareStudyHTML(content)
}

func studyArticleLang(table string) string {
	switch {
	case strings.HasSuffix(table, "_tc"):
		return "tc"
	case strings.HasSuffix(table, "_sc"):
		return "sc"
	default:
		return ""
	}
}

type StudyHit struct {
	Path  string `json:"path"`
	Title string `json:"title"`
	score float64
}

// EXLBVectorPath is the title index for topics, people, and places.
// Chinese topic titles live in their own files, exlbt_tc.db and exlbt_sc.db.
// People and places keep every language in one file.
func EXLBVectorPath(dataDir, kind, lang string) (string, string) {
	kind = strings.ToLower(strings.TrimSpace(kind))
	table := kind
	if lang == "tc" || lang == "sc" {
		table = kind + "_" + lang
	}
	file := kind + ".db"
	if kind == "exlbt" && table != kind {
		file = table + ".db"
	}
	return filepath.Join(dataDir, "vectors", file), table
}

func safeStudyTable(table string) bool {
	switch table {
	case "Dictionary", "MSC", "KIT", "HAS", "DAC", "ISB", "DCG",
		"exlbt", "exlbt_tc", "exlbt_sc",
		"exlbp", "exlbp_tc", "exlbp_sc",
		"exlbl", "exlbl_tc", "exlbl_sc":
		return true
	default:
		return false
	}
}

// NameIndex reads the Bible-names vector table. Traditional and Simplified
// names live in exlbn_tc and exlbn_sc. The stored line is "Name - meaning".
func NameIndex(dbPath, table, query string) map[string]string {
	out := map[string]string{}
	switch table {
	case "exlbn", "exlbn_tc", "exlbn_sc":
	default:
		return out
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}
	query = strings.TrimSpace(query)
	var rows *sql.Rows
	if query == "" {
		rows, err = conn.Query(fmt.Sprintf(`SELECT path, COALESCE(entry,'') FROM %s WHERE path != '' ORDER BY path`, table))
	} else {
		esc := "%" + likeEscape(query) + "%"
		rows, err = conn.Query(
			fmt.Sprintf(`SELECT path, COALESCE(entry,'') FROM %s WHERE path LIKE ? ESCAPE '\' OR entry LIKE ? ESCAPE '\' ORDER BY path`, table),
			esc, esc,
		)
	}
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var path, entry string
		if err := rows.Scan(&path, &entry); err != nil || path == "" {
			continue
		}
		out[path] = NameMeaning(path, entry)
	}
	return out
}

// NameMeaning keeps the gloss after "Name - ". A line that is only the name
// returns an empty gloss.
func NameMeaning(name, entry string) string {
	entry = strings.TrimSpace(unescapeTitle(entry))
	name = strings.TrimSpace(name)
	if name != "" {
		for _, sep := range []string{" - ", " – ", " — ", " -", " –", " —"} {
			if rest, ok := strings.CutPrefix(entry, name+sep); ok {
				entry = strings.TrimSpace(rest)
				break
			}
		}
	}
	return strings.Trim(entry, " -–—")
}

func likeEscape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

func unescapeTitle(s string) string {
	return strings.NewReplacer(
		"&gt;", ">",
		"&lt;", "<",
		"&quot;", `"`,
		"&#39;", "'",
		"&amp;", "&",
	).Replace(s)
}

// SearchStudyTitles looks up article names in the vector index without running an embedding.
// Titles are what the reader sees; path stays the id used to open the article.
// A see-also stored as MEAT, or ABI-ALBON, still opens the article of that name.
// Armor, Arms opens Armor; Arms, and Locust (8) opens Locust.
// Tower of Babel opens Babel, Tower Of when that is the only article with those words.
func SearchStudyTitles(dbPath, table, query string, limit int) []StudyHit {
	hits := searchStudyTitlesQuery(dbPath, table, query, limit)
	trimmed := strings.TrimRight(strings.TrimSpace(query), ".,;:")
	if len(hits) == 0 && trimmed != "" && trimmed != strings.TrimSpace(query) {
		if exact := searchStudyTitlesExact(dbPath, table, trimmed, limit); len(exact) > 0 {
			return exact
		}
		if utf8.RuneCountInString(trimmed) >= 3 {
			hits = searchStudyTitlesQuery(dbPath, table, trimmed, limit)
		}
	}
	if len(hits) > 0 || trimmed == "" {
		return hits
	}
	if head := studyTitleHead(trimmed); head != "" {
		if exact := searchStudyTitlesExact(dbPath, table, head, limit); len(exact) > 0 {
			return exact
		}
	}
	if unique := searchStudyTitlesSameWords(dbPath, table, trimmed); len(unique) == 1 {
		return unique
	}
	return hits
}

// studyTitleHead keeps the article named before a second title or a section mark.
// "Charger; House" is Charger. "Locust (8)" is Locust.
func studyTitleHead(query string) string {
	q := strings.TrimSpace(query)
	changed := false
	if i := strings.IndexByte(q, ';'); i > 0 {
		q = strings.TrimSpace(q[:i])
		changed = true
	}
	if strings.HasSuffix(q, ")") {
		if i := strings.LastIndex(q, " ("); i > 0 {
			q = strings.TrimSpace(q[:i])
			changed = true
		}
	}
	q = strings.TrimRight(strings.TrimSpace(q), ".,;:")
	if !changed || q == "" {
		return ""
	}
	return q
}

func studyTitleWords(s string) []string {
	var words []string
	var b strings.Builder
	flush := func() {
		if b.Len() == 0 {
			return
		}
		words = append(words, b.String())
		b.Reset()
	}
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			continue
		}
		flush()
	}
	flush()
	return words
}

// searchStudyTitlesSameWords opens the one article whose words match once punctuation is ignored.
// Armor, Arms and Armor; Arms are the same title. Two articles with those words stay unopened.
// Tower of Babel opens Babel, Tower Of when that reordered title is the only one.
func searchStudyTitlesSameWords(dbPath, table, query string) []StudyHit {
	if cached, ok := searchStudyTitlesSameWordsCached(dbPath, table, query); ok {
		return cached
	}
	want := studyTitleWords(query)
	if len(want) < 2 || !safeStudyTable(table) || dbPath == "" {
		return nil
	}
	key := strings.Join(want, " ")
	sortedWant := append([]string(nil), want...)
	sort.Strings(sortedWant)
	sortedKey := strings.Join(sortedWant, " ")
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil
	}
	rows, err := conn.Query(fmt.Sprintf(`SELECT path, entry FROM %s WHERE entry IS NOT NULL AND entry != ''`, table))
	if err != nil {
		return nil
	}
	defer rows.Close()
	var hits, reordered []StudyHit
	seen := map[string]struct{}{}
	seenOrder := map[string]struct{}{}
	reorderedMany := false
	for rows.Next() {
		var hit StudyHit
		if err := rows.Scan(&hit.Path, &hit.Title); err != nil || hit.Path == "" {
			continue
		}
		got := studyTitleWords(hit.Title)
		joined := strings.Join(got, " ")
		if joined == key {
			if _, ok := seen[hit.Path]; ok {
				continue
			}
			seen[hit.Path] = struct{}{}
			hit.Title = unescapeTitle(hit.Title)
			hits = append(hits, hit)
			if len(hits) > 1 {
				return nil
			}
			continue
		}
		sortedGot := append([]string(nil), got...)
		sort.Strings(sortedGot)
		if reorderedMany || strings.Join(sortedGot, " ") != sortedKey {
			continue
		}
		if _, ok := seenOrder[hit.Path]; ok {
			continue
		}
		seenOrder[hit.Path] = struct{}{}
		hit.Title = unescapeTitle(hit.Title)
		reordered = append(reordered, hit)
		if len(reordered) > 1 {
			reorderedMany = true
			reordered = nil
		}
	}
	if len(hits) == 1 {
		return hits
	}
	if len(reordered) == 1 {
		return reordered
	}
	return nil
}

func searchStudyTitlesQuery(dbPath, table, query string, limit int) []StudyHit {
	return searchStudyTitlesQueryFast(dbPath, table, query, limit)
}

func foldSearchApostrophes(s string) string {
	return strings.Map(func(r rune) rune {
		if isSearchApostrophe(r) {
			return '\''
		}
		return r
	}, s)
}

func sqlFoldApostrophes(column string) string {
	expr := column
	for _, mark := range []string{"’", "‘", "ʼ", "`"} {
		expr = fmt.Sprintf("replace(%s, '%s', '''')", expr, mark)
	}
	return expr
}

func searchStudyTitlesExact(dbPath, table, query string, limit int) []StudyHit {
	return searchStudyTitlesExactFast(dbPath, table, query, limit)
}

func ListStudyTitles(dbPath, table string, offset, limit int) []StudyHit {
	out := []StudyHit{}
	if !safeStudyTable(table) || dbPath == "" {
		return out
	}
	if limit <= 0 {
		limit = 80
	}
	if offset < 0 {
		offset = 0
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}
	rows, err := conn.Query(
		fmt.Sprintf(`SELECT path, entry FROM %s WHERE entry IS NOT NULL AND entry != '' ORDER BY entry LIMIT ? OFFSET ?`, table),
		limit, offset,
	)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var hit StudyHit
		if err := rows.Scan(&hit.Path, &hit.Title); err != nil || hit.Path == "" {
			continue
		}
		hit.Title = unescapeTitle(hit.Title)
		out = append(out, hit)
	}
	return out
}

// FetchCollectionByKeys loads promise or parallel rows in the order of the keys, which are "tool.number".
func FetchCollectionByKeys(collDBPath, table string, keys []string) []CollectionEntry {
	table = SafeCollectionTable(table)
	if table == "" || len(keys) == 0 {
		return nil
	}
	conn, err := OpenReadOnly(collDBPath)
	if err != nil {
		return nil
	}
	var out []CollectionEntry
	for _, key := range keys {
		parts := strings.SplitN(key, ".", 2)
		if len(parts) != 2 {
			continue
		}
		var e CollectionEntry
		err := conn.QueryRow(
			fmt.Sprintf("SELECT Tool, Number, Topic, Passages FROM %s WHERE Tool=? AND Number=? LIMIT 1", table),
			parts[0], parts[1],
		).Scan(&e.Tool, &e.Number, &e.Topic, &e.Passages)
		if err != nil {
			continue
		}
		out = append(out, e)
	}
	return out
}

func SearchDataEntries(dbPath, table, query string, limit int) []string {
	return searchDataEntriesConcurrent(dbPath, table, query, limit)
}

type BookChapter struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

func FetchBookChapters(bookDBPath string) []BookChapter {
	conn, err := OpenReadOnly(bookDBPath)
	if err != nil {
		return nil
	}
	rows, err := conn.Query("SELECT rowid, COALESCE(Chapter,'') FROM Reference ORDER BY rowid")
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []BookChapter
	for rows.Next() {
		var ch BookChapter
		if err := rows.Scan(&ch.ID, &ch.Title); err == nil {
			out = append(out, ch)
		}
	}
	return out
}

type BookHit struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Snippet string `json:"snippet"`
}

func SearchBookChapters(bookDBPath, query string, limit int) []BookHit {
	query = strings.TrimSpace(query)
	if bookDBPath == "" || parser.QueryTooShort(query) {
		return []BookHit{}
	}
	return searchBookChaptersConcurrent(bookDBPath, query, limit)
}

func bookSnippet(content, query string) string {
	plain := PlainStudyText(content)
	lower := strings.ToLower(plain)
	at := strings.Index(lower, strings.ToLower(query))
	if at < 0 {
		at = 0
	}
	runes := []rune(plain)
	start := len([]rune(plain[:at]))
	from := start - 40
	if from < 0 {
		from = 0
	}
	to := start + len([]rune(query)) + 80
	if to > len(runes) {
		to = len(runes)
	}
	snip := strings.TrimSpace(string(runes[from:to]))
	if from > 0 {
		snip = "…" + snip
	}
	if to < len(runes) {
		snip += "…"
	}
	return snip
}

func FetchBookContent(bookDBPath string, rowID int, dark bool) string {
	conn, err := OpenReadOnly(bookDBPath)
	if err != nil {
		return ""
	}
	var content string
	_ = conn.QueryRow("SELECT Content FROM Reference WHERE rowid=? LIMIT 1", rowID).Scan(&content)
	if strings.Contains(filepath.Base(bookDBPath), "Nutshell") {
		content = linkNutshellSections(bookDBPath, rowID, content)
	}
	html := PrepareBookHTML(content, dark)
	html = linkLetterRanges(bookDBPath, rowID, html)
	html = linkTreatiseIndex(bookDBPath, rowID, html)
	html = linkWorkChapters(bookDBPath, rowID, html)
	html = linkLocalPageTargets(bookDBPath, rowID, html)
	html = linkNamedChapterHashes(bookDBPath, rowID, html)
	html = linkContentsHeadings(bookDBPath, rowID, html)
	html = linkLibraryContents(bookDBPath, rowID, html)
	html = linkHistoryContents(bookDBPath, rowID, html)
	html = linkIndentedContents(bookDBPath, rowID, html)
	html = linkExactChapterParagraphs(bookDBPath, rowID, html)
	if strings.Contains(strings.ToLower(filepath.Base(bookDBPath)), "fathers") {
		html = linkHomilyNumbers(bookDBPath, rowID, html)
	}
	html = repairMislabeledVerseLinks(html)
	if strings.Contains(filepath.Base(bookDBPath), "Gesenius Hebrew Grammar") {
		html = linkGeseniusBookAbbreviations(html)
		html = linkGeseniusSections(html)
	}
	if strings.Contains(filepath.Base(bookDBPath), "Burton") {
		html = linkBurtonSections(bookDBPath, rowID, html)
	}
	if strings.Contains(filepath.Base(bookDBPath), "Goodwin") {
		html = linkGoodwinSections(bookDBPath, rowID, html)
	}
	html = linkRomanChapterCites(html)
	html = parser.LinkLooseVerseCites(html)
	html = linkCitationContinuations(html)
	return html
}

// romanCiteRe matches a church-fathers citation such as "Rom. viii. 10" or "1 John iii. 2".
var romanCiteRe = regexp.MustCompile(`(?i)\b([1-3]\s+)?([A-Za-z]{2,12})(?:\.\s*|\s+)([ivxlcdm]{1,8})\.(?:\s*(\d{1,3})(?:\s*[-–]\s*(\d{1,3}))?)?`)

// linkRomanChapterCites opens "Rom. viii. 10" and "Matt. xviii. 10".
// A title such as "Vol. i. 2" stays plain text.
func linkRomanChapterCites(content string) string {
	content = parser.RepairMistypedCites(content)
	if !strings.Contains(content, ".") {
		return content
	}
	matches := romanCiteRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || skipRomanCite(content, m[0]) {
			continue
		}
		num := ""
		if m[2] >= 0 {
			num = content[m[2]:m[3]]
		}
		book, ok := lookupCitedBook(num, content[m[4]:m[5]])
		if !ok {
			continue
		}
		chapter := romanChapterNumber(content[m[6]:m[7]])
		verse := 1
		hasVerse := m[8] >= 0
		if hasVerse {
			verse, _ = strconv.Atoi(content[m[8]:m[9]])
		}
		book = regBeyondSamuel(content[m[4]:m[5]], book, chapter, verse)
		book = judgesBeyondJude(content, m[0], content[m[4]:m[5]], book, chapter, verse)
		if chapter < 1 || chapter > parser.GetChaptersCount(book) {
			continue
		}
		if hasVerse {
			if !verseInBook(book, chapter, verse) {
				continue
			}
		} else if strings.EqualFold(content[m[4]:m[5]], "Apoc") && m[7]+1 < len(content) {
			// "Cod. Apoc. V.T." names a collection, not Revelation 5.
			next := content[m[7]+1]
			if (next >= 'A' && next <= 'Z') || (next >= 'a' && next <= 'z') {
				continue
			}
		}
		labelEnd := m[7] + 1 // include the period after the roman numeral
		if hasVerse {
			labelEnd = m[9]
		}
		buf.WriteString(content[last:m[0]])
		writeRomanCite(&buf, book, chapter, verse, content[m[0]:labelEnd])
		pos := labelEnd
		if m[10] >= 0 {
			endVerse, _ := strconv.Atoi(content[m[10]:m[11]])
			if verseInBook(book, chapter, endVerse) {
				buf.WriteString(content[labelEnd:m[10]])
				writeRomanCite(&buf, book, chapter, endVerse, content[m[10]:m[11]])
				pos = m[11]
			}
		} else if hasVerse {
			pos = consumeRomanVerseFollow(&buf, content, labelEnd, book, chapter)
		}
		last = pos
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func writeRomanCite(buf *strings.Builder, book, chapter, verse int, label string) {
	fmt.Fprintf(buf, `<ref onclick="emitEvent('bcv', [%d,%d,%d]); return false;">%s</ref>`, book, chapter, verse, label)
}

func consumeRomanVerseFollow(buf *strings.Builder, content string, pos, book, chapter int) int {
	for pos < len(content) {
		m := sameChapterFollowRe.FindStringSubmatchIndex(content[pos:])
		if m == nil || (pos+m[1] < len(content) && content[pos+m[1]] == ':') {
			return pos
		}
		verse, _ := strconv.Atoi(content[pos+m[4] : pos+m[5]])
		if !verseInBook(book, chapter, verse) {
			return pos
		}
		buf.WriteString(content[pos+m[2] : pos+m[3]])
		writeRomanCite(buf, book, chapter, verse, content[pos+m[4]:pos+m[5]])
		pos += m[1]
	}
	return pos
}

func lookupCitedBook(num, name string) (int, bool) {
	name = strings.TrimSpace(name)
	if num != "" {
		n := strings.TrimSpace(num)
		if b, ok := parser.LookupBook(n + " " + name); ok {
			return b, true
		}
		if b, ok := parser.LookupBook(n + name); ok {
			return b, true
		}
		return 0, false
	}
	return parser.LookupBook(name)
}

func romanChapterNumber(s string) int {
	n := romanToInt(s)
	if n < 1 || !strings.EqualFold(s, intToRoman(n)) {
		return 0
	}
	return n
}

func romanToInt(s string) int {
	s = strings.ToLower(s)
	vals := map[byte]int{'i': 1, 'v': 5, 'x': 10, 'l': 50, 'c': 100}
	n := 0
	for i := 0; i < len(s); i++ {
		v, ok := vals[s[i]]
		if !ok {
			return 0
		}
		if i+1 < len(s) {
			next, ok := vals[s[i+1]]
			if !ok {
				return 0
			}
			if next > v {
				n += next - v
				i++
				continue
			}
		}
		n += v
	}
	return n
}

func intToRoman(n int) string {
	parts := []struct {
		v int
		s string
	}{
		{100, "c"}, {90, "xc"}, {50, "l"}, {40, "xl"},
		{10, "x"}, {9, "ix"}, {5, "v"}, {4, "iv"}, {1, "i"},
	}
	var b strings.Builder
	for _, p := range parts {
		for n >= p.v {
			b.WriteString(p.s)
			n -= p.v
		}
	}
	return b.String()
}

func skipRomanCite(s string, start int) bool {
	lt := strings.LastIndex(s[:start], "<")
	if lt >= 0 && lt > strings.LastIndex(s[:start], ">") {
		return true
	}
	if open := strings.LastIndex(s[:start], "<ref"); open >= 0 && open > strings.LastIndex(s[:start], "</ref>") {
		return true
	}
	if open := strings.LastIndex(s[:start], "<a "); open >= 0 && open > strings.LastIndex(s[:start], "</a>") {
		return true
	}
	return false
}

var twBibleRe = regexp.MustCompile(`(?is)<a\s+href="tw://bible\.\*\?id=(\d+)\.(\d+)\.(\d+)\|_AUTODETECT_\|"[^>]*>(.*?)</a>`)

// rewriteTheWordBibleLinks opens a TheWord citation such as Ap. 2. The stored
// address is book.chapter.verse, and a verse of 0 means the start of the chapter.
func rewriteTheWordBibleLinks(s string) string {
	if !strings.Contains(s, "tw://bible") {
		return s
	}
	return twBibleRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := twBibleRe.FindStringSubmatch(m)
		if len(parts) != 5 {
			return m
		}
		book, _ := strconv.Atoi(parts[1])
		chapter, _ := strconv.Atoi(parts[2])
		verse, _ := strconv.Atoi(parts[3])
		if book < 1 || book > 66 || chapter < 1 {
			return m
		}
		if verse < 1 {
			verse = 1
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('bcv', [%d,%d,%d]); return false;">%s</ref>`, book, chapter, verse, parts[4])
	})
}

var twCommentRe = regexp.MustCompile(`(?is)<a\b[^>]*\bhref=["']r?tw://cmt\.c(\d+)\?tid=\d+["'][^>]*>(.*?)</a>`)
var bareChapterRe = regexp.MustCompile(`^\d{1,3}$`)

// rewriteTheWordCommentaryLinks opens Matthew Henry on Acts 13, and on 14
// when the next link is only the chapter number.
func rewriteTheWordCommentaryLinks(s string) string {
	if !strings.Contains(s, "tw://cmt.") {
		return s
	}
	matches := twCommentRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	p := parser.NewVerseParser("eng")
	lastBook := 0
	var b strings.Builder
	prev := 0
	for _, m := range matches {
		b.WriteString(s[prev:m[0]])
		module := twCommentaryModule(s[m[2]:m[3]])
		inner := s[m[4]:m[5]]
		plain := strings.Join(strings.Fields(htmlTagRe.ReplaceAllString(html.UnescapeString(inner), " ")), " ")
		ref, book, chapter := commentaryPassage(p, plain, lastBook)
		if module == "" || ref == "" {
			b.WriteString(s[m[0]:m[1]])
			prev = m[1]
			continue
		}
		lastBook = book
		b.WriteString(`<a href="#" onclick="emitEvent('commentary', ['` + module + `', '` + bookJSString(ref) + `', ` + strconv.Itoa(book) + `, ` + strconv.Itoa(chapter) + `]); return false;">` + inner + `</a>`)
		prev = m[1]
	}
	b.WriteString(s[prev:])
	return b.String()
}

func twCommentaryModule(id string) string {
	if id == "7" {
		return "Henry"
	}
	return ""
}

func commentaryPassage(p *parser.VerseParser, plain string, lastBook int) (string, int, int) {
	if book, chapter, ok := commentaryTarget(p, plain); ok {
		return commentaryLabel(p, book, chapter), book, chapter
	}
	if lastBook > 0 && bareChapterRe.MatchString(plain) {
		if _, chapter, ok := commentaryTarget(p, parser.GetBookName(lastBook, "eng", false)+" "+plain); ok {
			return commentaryLabel(p, lastBook, chapter), lastBook, chapter
		}
	}
	return "", lastBook, 0
}

func commentaryTarget(p *parser.VerseParser, text string) (int, int, bool) {
	b, c, _, ok := bibleTitleTarget(p, text)
	if !ok && text != "" && !strings.Contains(text, ":") {
		b, c, _, ok = bibleTitleTarget(p, text+":1")
	}
	if !ok {
		return 0, 0, false
	}
	return b, c, true
}

func commentaryLabel(p *parser.VerseParser, book, chapter int) string {
	name := parser.GetBookName(book, "eng", true)
	if _, _, ok := commentaryTarget(p, name+" "+strconv.Itoa(chapter)); !ok {
		name = parser.GetBookName(book, "eng", false)
	}
	return name + " " + strconv.Itoa(chapter)
}

var historyNavRe = regexp.MustCompile(`(?i)href="tbh1_([a-z0-9]+)\.htm"`)

func historyNavChapter(code string) string {
	switch strings.ToLower(code) {
	case "tp":
		return "0 - Title"
	case "pre":
		return "01 - Preface"
	case "toc":
		return "02 - Contents"
	case "doe":
		return "03 - Dates"
	case "int":
		return "04 - Introduction"
	}
	n, err := strconv.Atoi(code)
	if err != nil || n < 1 || n > 23 {
		return ""
	}
	return fmt.Sprintf("%02d - Chapter%d", n+4, n)
}

var historyChromeImgRe = regexp.MustCompile(`(?i)<img\b[^>]*\bsrc\s*=\s*["']https?://www\.swartzentrover\.com/cotor/Bootstrap/img/[^"']*["'][^>]*>`)

// dropHistorySiteChrome removes the website slider and the download menu that
// were stored at the end of an Edersheim chapter. The footnotes stay.
func dropHistorySiteChrome(s string) string {
	low := strings.ToLower(s)
	if key := strings.Index(low, "site navigation"); key >= 0 {
		start := strings.LastIndex(low[:key], "<ul")
		endRel := strings.Index(low[key:], "</ul>")
		if start >= 0 && endRel >= 0 {
			s = s[:start] + s[key+endRel+len("</ul>"):]
			low = strings.ToLower(s)
		}
	}
	if strings.Contains(low, "swartzentrover.com/cotor/bootstrap/img/") {
		s = historyChromeImgRe.ReplaceAllString(s, "")
	}
	return s
}

// rewriteHistoryNav turns the Old Testament History sidebar into chapter jumps.
// Those links point at tbh1_*.htm files that are not shipped with the book.
func rewriteHistoryNav(s string) string {
	if !strings.Contains(strings.ToLower(s), "tbh1_") {
		return s
	}
	return historyNavRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := historyNavRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		chapter := historyNavChapter(parts[1])
		if chapter == "" {
			return m
		}
		return fmt.Sprintf(`href="#" onclick="emitEvent('book', ['OT_History1', '%s']); return false;"`, chapter)
	})
}

var (
	geseniusSectionRe = regexp.MustCompile(`§\s*(\d+)`)
	geseniusRangeRe   = regexp.MustCompile(`(?i)sections?\s+(\d+)(?:\s*-\s*(\d+))?`)
	// Gesenius writes 1 Samuel as "1 S 11:11", but the stored link wraps only the
	// numeral and points at the wrong book. S is Samuel, K is Kings, Ch is Chronicles.
	geseniusSplitBookRe   = regexp.MustCompile(`(?i)<a\s+onclick="emitEvent\('bcv', \[\d+,\d+,\d+\]\); return false;">([12])</a>\s+(S|K|Ch)\.?\s+(\d+):(\d+)`)
	geseniusPlainBookRe   = regexp.MustCompile(`(?i)([12])\s+(S|K|Ch)\.?\s+(\d+):(\d+)`)
	geseniusPunctLinkRe   = regexp.MustCompile(`<a onclick="emitEvent\('bcv', \[\d+,\d+,\d+\]\); return false;">([,;:.]+)</a>`)
	geseniusEditionRe     = regexp.MustCompile(`<a onclick="emitEvent\('bcv', \[\d+,\d+,0\]\); return false;">(ed\. \d+)</a>`)
	geseniusTailVerseRe   = regexp.MustCompile(`<a onclick="emitEvent\('bcv', \[(\d+),\d+,\d+\]\); return false;">(\d{1,3})</a>:(\d{1,3})`)
	geseniusColonHalfRe   = regexp.MustCompile(`<a onclick="emitEvent\('bcv', \[(\d+),(\d+),(\d+)\]\); return false;">([^<]*)</a><a onclick="emitEvent\('bcv', \[(\d+),(\d+),(\d+)\]\); return false;">:(\d+)</a>`)
	geseniusChronPairRe   = regexp.MustCompile(`<a onclick="emitEvent\('bcv', \[\d+,\d+,\d+\]\); return false;">([12])</a><a onclick="emitEvent\('bcv', \[\d+,\d+,\d+\]\); return false;">Ch (\d+):(\d+)</a>`)
	geseniusChapterPairRe = regexp.MustCompile(`<a onclick="emitEvent\('bcv', \[(\d+),(\d+),0\]\); return false;">([^<]*\d)</a><a onclick="emitEvent\('bcv', \[(\d+),(\d+),0\]\); return false;">(\d+)</a>`)
	geseniusFragmentRe    = regexp.MustCompile(`<a onclick="emitEvent\('bcv', \[\d+,\d+,0\]\); return false;">(Hebrew|pers\.|ss|al|f|Psalms|\(|\))</a>`)
	geseniusBareNumberRe  = regexp.MustCompile(`<a onclick="emitEvent\('bcv', \[\d+,\d+,0\]\); return false;">(\d{1,3})</a>`)
	labeledVerseLinkRe    = regexp.MustCompile(`(?i)<(a|ref)(\s+onclick="emitEvent\('bcv', \[)\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*(\]\); return false;">)([1-3]?[A-Za-z]+\.?)\s+(\d+):(\d+)((?:[-–]\d{1,3}(?::\d{1,3})?)?)</(a|ref)>`)
	// labeledChapterLinkRe matches a chapter name with no verse, as in Isaiah 53.
	labeledChapterLinkRe = regexp.MustCompile(`(?i)<(a|ref)(\s+onclick="emitEvent\('bcv', \[)\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*(\]\); return false;">)((?:[1-3]\s+)?[A-Za-z]{3,}\.?)\s+(\d{1,3})</(a|ref)>`)
	// judFromJudeRe matches Jud. 3:10 stored as Jude, before that impossible chapter is removed.
	judFromJudeRe       = regexp.MustCompile(`(?i)(<ref\s+onclick="bcv\()65(,\s*(\d+)\s*,\s*(\d+)\s*\)">Jud\.\s+(\d+):(\d+))`)
	shuStolenRe         = regexp.MustCompile(`(<ref\s+onclick="bcv\()6(,\s*(\d+)\s*,\s*(\d+)[^)]*\)">)([書书])`)
	isaColonRe          = regexp.MustCompile(`(?i)<ref onclick="bcv\(\d+,\d+,\d+\)"><a href='bible://[^']*'>(Isa\.?\s+)(\d+)</ref>:(\d+)(?:[-–](\d+))?</a>(?:(\d+)</a>|</a>)?`)
	repeatedVerseTailRe = regexp.MustCompile(`(?i)</ref>">(\d{1,3}:\d{1,3}(?:[-–]\d{1,3}(?::\d{1,3})?)?)(</a>)?`)
	isaEchoRe           = regexp.MustCompile(`"><ref onclick="bcv\(9,\d+,\d+\)">(?:<a href='bible://[^']*'>)?Isa\.?\s+\d+</ref>(?:\d+</a>:\d+</a>|:\d+</a>\d+</a>|:\d+</a>[-–]\d+</a>|:\d+[-–]\d+</a>\d+</a>|[-–]\d+</a>\d+</a>|:\d+</a>|\d+</a>)`)
	isaDigitRe          = regexp.MustCompile(`(?i)<ref onclick="bcv\(9,\d+,1\)"><a href='bible://[^']*'>(Isa\.?\s+)(\d+)</ref>(\d+)</a>(?::(\d+))?`)
	isaSpanRe           = regexp.MustCompile(`(?i)<ref onclick="bcv\(9,\d+,1\)"><a href='bible://[^']*'>(Isa\.?\s+)(\d+)-(\d+)</ref>(\d+)</a>`)
	johnSplitRe         = regexp.MustCompile(`(?i)([123])\s+<ref onclick="bcv\(43,\d+,\d+\)"><a href='bible://[^']*'>John\s+(\d+)(?::(\d+))?</ref>(-?\d+|:\d+)</a>`)
	johnWrappedRe       = regexp.MustCompile(`(?i)<ref onclick="bcv\(\d+,\d+,\d+\)">([123])</ref>\s+<ref onclick="bcv\(43,\d+,\d+\)"><a href='bible://[^']*'>John\s+(\d+)(?::(\d+))?</ref>(-?\d+|:\d+)</a>`)
	nestedBibleRe       = regexp.MustCompile(`(?i)<ref onclick="bcv\((\d+),(\d+),(\d+)\)">([A-Za-z][A-Za-z .]*?)<a href='bible://[^']*'>(\d+)</ref>(?::(\d+)(?:[-–](\d+))?)?</a>`)
	dotBibleHrefRe      = regexp.MustCompile(`<a href=\.bible://([A-Za-z]+)\.(\d+)\.(\d+)'>([^<]*)</a>`)
	hebSplitRe          = regexp.MustCompile(`(<ref onclick="bcv\(\d+,\d+,\d+\)">)(\d+:\d+), and especially <a href='bible://Heb\.\d+\.\d+'>Heb\. (\d+):(\d+)</ref>`)
	bracketBookRe       = regexp.MustCompile(`onclick="bcv\(『([^』]+)』,(\d+),(\d+)\)">([^<]*)`)
	manWordRe           = regexp.MustCompile(`<ref onclick="bcv\(『Man』,1,\d+\)">Man 1:\d+</ref>`)
	deadBracketRefRe    = regexp.MustCompile(`<ref\b[^>]*onclick="bcv\(『[^』]*』,\d+,\d+\)"[^>]*>([^<]*)</ref>`)
	namedParenRe        = regexp.MustCompile(`(?i)((?:[1-3]\s+)?[A-Za-z]{2,14}\.?)\s*(<ref\b[^>]*onclick=")bcv\(『[^』]+』,(\d+),(\d+)\)("[^>]*>\([^<]*\)</ref>)`)
	commentaryVidRe     = regexp.MustCompile(`id="v(\d+)\.`)
	geseniusChapters    = []string{
		"05. Introduction (Sections 1-4)",
		"06. 1.1 Sections 5-8",
		"07. 1.1 Sections 9-17",
		"08. 1.2 Sections 18-27",
		"09. 1.2 Sections 28-29",
		"10. 2.0 Sections 30-31",
		"11. 2.1 Sections 32-37",
		"12. 2.2 Sections 38-49",
		"13. 2.2 Sections 50-58",
		"14. 2.2 Sections 59-66",
		"15. 2.2 Sections 67-69",
		"16. 2.2 Sections 70-74",
		"17. 2.2 Sections 75-78",
		"18. 2.3 Sections 79-84",
		"19. 2.3 Sections 85-89",
		"20. 2.3 Sections 90-92",
		"21. 2.3 Section 93",
		"22. 2.3 Sections 94-98",
		"23. 2.4 Sections 99-103",
		"24. 2.4 Sections 104-105",
		"25. 3.1 Sections 106-107",
		"26. 3.1 Sections 108-112",
		"27. 3.1 Sections 113-116",
		"28. 3.1 Sections 117-118",
		"29. 3.1 Sections 119-121",
		"30. 3.1 Sections 122-125",
		"31. 3.1 Sections 126-129",
		"32. 3.1 Sections 130-134",
		"33. 3.1 Sections 135-139",
		"34. 3.2 Sections 140-147",
		"35. 3.2 Sections 148-156",
		"36. 3.2 Sections 157-167",
	}
)

func geseniusChapter(section int) string {
	for _, title := range geseniusChapters {
		parts := geseniusRangeRe.FindStringSubmatch(title)
		if len(parts) < 2 {
			continue
		}
		from, _ := strconv.Atoi(parts[1])
		to := from
		if len(parts) > 2 && parts[2] != "" {
			to, _ = strconv.Atoi(parts[2])
		}
		if section >= from && section <= to {
			return title
		}
	}
	return ""
}

// repairSplitBibleLinks rejoins a citation whose closing tag was written in the
// middle of the reference. The International Critical Commentary stores Isaiah
// 51:17 as 1 Samuel, and 1 John 2:12 as John. A second copy of the same Isaiah
// cite, and a range such as Isaiah 35:1-7, is repaired the same way.
func commentaryPageBook(s string) int {
	matches := commentaryVidRe.FindAllStringSubmatch(s, -1)
	book := 0
	for _, m := range matches {
		n, _ := strconv.Atoi(m[1])
		if n < 1 {
			continue
		}
		if book == 0 {
			book = n
			continue
		}
		if book != n {
			return 0
		}
	}
	return book
}

// repairManWords puts back the English word that was stored as the Prayer of Manasses.
// "and" was split so the d sat outside the link, and "against" kept only "st".
// A ranged citation such as Man 1:1-3 is that prayer and is left for the book repair.
func repairManWords(s string) string {
	if !strings.Contains(s, "『Man』") {
		return s
	}
	matches := manWordRe.FindAllStringIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last {
			continue
		}
		rest := s[m[1]:]
		repl := "Man"
		skip := 0
		switch {
		case strings.HasPrefix(rest, " d"):
			repl = "an"
			skip = 1
		case strings.HasPrefix(rest, " st"):
			repl = "again"
			skip = 1
		default:
			if rest != "" {
				r, _ := utf8.DecodeRuneInString(rest)
				if unicode.IsLetter(r) {
					repl = "Man "
				}
			}
		}
		b.WriteString(s[last:m[0]])
		b.WriteString(repl)
		last = m[1] + skip
	}
	b.WriteString(s[last:])
	return b.String()
}

func repairBracketBookLinks(s string) string {
	if !strings.Contains(s, "『") {
		return s
	}
	s = repairManWords(s)
	alias := map[string]int{
		"1ma": 81, "2ma": 82, "3ma": 83, "4ma": 84,
		"wis": 89, "1es": 76, "2es": 77,
		"dt": 5, "dn": 27, "ezk": 26, "ez": 26, "man": 85, "jo": 43,
	}
	s = repairNamedParenthetical(s)
	pageBook := commentaryPageBook(s)
	s = bracketBookRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := bracketBookRe.FindStringSubmatch(m)
		if len(parts) != 5 {
			return m
		}
		abbr := strings.Trim(parts[1], " .")
		chapter, _ := strconv.Atoi(parts[2])
		verse, _ := strconv.Atoi(parts[3])
		label := parts[4]
		named, ok := parser.LookupBook(abbr)
		if !ok {
			named, ok = alias[strings.ToLower(abbr)]
		}
		// Ez. is Ezra until the chapter passes Ezra. Ez. 48:1 is Ezekiel.
		if ok && named == 15 && chapter > 10 && strings.EqualFold(abbr, "ez") {
			named = 26
		}
		namedOK := ok && named > 0 && chapter <= parser.GetChaptersCount(named) && verseInBook(named, chapter, verse)
		pageOK := pageBook > 0 && chapter <= parser.GetChaptersCount(pageBook) && verseInBook(pageBook, chapter, verse)
		// A bare verse number in the Cambridge Greek Testament is the chapter
		// being read. The stored name is a fragment of the previous word, so
		// Tim 4:2 is not 1 Timothy when 2 Corinthians 4:2 is the open book.
		bare := !strings.ContainsFunc(label, unicode.IsLetter)
		book := 0
		switch {
		case bare && pageOK:
			book = pageBook
		case namedOK:
			book = named
		case !ok && pageOK:
			// The stored name is not a book, so a bare verse belongs to the chapter being read.
			book = pageBook
		default:
			return m
		}
		return fmt.Sprintf(`onclick="bcv(%d,%d,%d)">%s`, book, chapter, verse, label)
	})
	return dropUnresolvedBracketRefs(s)
}

func repairNamedParenthetical(s string) string {
	return namedParenRe.ReplaceAllStringFunc(s, func(m string) string {
		p := namedParenRe.FindStringSubmatch(m)
		if len(p) != 6 {
			return m
		}
		name := strings.TrimRight(strings.TrimSpace(p[1]), ".")
		book, ok := parser.LookupBook(name)
		if !ok {
			return m
		}
		chapter, _ := strconv.Atoi(p[3])
		verse, _ := strconv.Atoi(p[4])
		if n := parser.GetChaptersCount(book); chapter < 1 || (n > 0 && chapter > n) || !verseInBook(book, chapter, verse) {
			return m
		}
		return p[1] + " " + p[2] + fmt.Sprintf("bcv(%d,%d,%d)", book, chapter, verse) + p[5]
	})
}

func dropUnresolvedBracketRefs(s string) string {
	if !strings.Contains(s, "『") {
		return s
	}
	return deadBracketRefRe.ReplaceAllString(s, "$1")
}

func repairSplitBibleLinks(s string) string {
	if !strings.Contains(s, "bible://") {
		return s
	}
	s = isaEchoRe.ReplaceAllString(s, "")
	s = isaColonRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := isaColonRe.FindStringSubmatch(m)
		if len(parts) != 6 {
			return m
		}
		chapter, _ := strconv.Atoi(parts[2])
		verseText := parts[3]
		if parts[4] == "" && parts[5] != "" {
			verseText += parts[5]
		}
		verse, _ := strconv.Atoi(verseText)
		label := fmt.Sprintf("%s%d:%s", parts[1], chapter, verseText)
		endVerse := 0
		if parts[4] != "" {
			endVerse, _ = strconv.Atoi(parts[4])
			label += "-" + parts[4]
		}
		if !verseInBook(23, chapter, verse) || (endVerse > 0 && !verseInBook(23, chapter, endVerse)) {
			return label
		}
		return fmt.Sprintf(`<ref onclick="bcv(23,%d,%d)">%s</ref>`, chapter, verse, label)
	})
	s = isaDigitRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := isaDigitRe.FindStringSubmatch(m)
		if len(parts) != 5 {
			return m
		}
		chapter, _ := strconv.Atoi(parts[2] + parts[3])
		verse := 1
		label := parts[1] + strconv.Itoa(chapter)
		if parts[4] != "" {
			verse, _ = strconv.Atoi(parts[4])
			label += ":" + parts[4]
		}
		if !verseInBook(23, chapter, verse) {
			return m
		}
		return fmt.Sprintf(`<ref onclick="bcv(23,%d,%d)">%s</ref>`, chapter, verse, label)
	})
	s = isaSpanRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := isaSpanRe.FindStringSubmatch(m)
		if len(parts) != 5 {
			return m
		}
		start, _ := strconv.Atoi(parts[2])
		end, _ := strconv.Atoi(parts[3] + parts[4])
		if start < 1 || end < start || end > parser.GetChaptersCount(23) || !verseInBook(23, start, 1) {
			return m
		}
		return fmt.Sprintf(`<ref onclick="bcv(23,%d,1)">%s%d-%d</ref>`, start, parts[1], start, end)
	})
	s = johnSplitRe.ReplaceAllStringFunc(s, repairJohnSplit)
	s = johnWrappedRe.ReplaceAllStringFunc(s, repairJohnSplit)
	s = repairNestedBibleLinks(s)
	s = dotBibleHrefRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := dotBibleHrefRe.FindStringSubmatch(m)
		if len(parts) != 5 {
			return m
		}
		book, ok := parser.LookupBook(parts[1])
		if !ok {
			return m
		}
		chapter, _ := strconv.Atoi(parts[2])
		verse, _ := strconv.Atoi(parts[3])
		if strings.TrimSpace(parts[4]) == "" || !verseInBook(book, chapter, verse) {
			return m
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, parts[4])
	})
	s = hebSplitRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := hebSplitRe.FindStringSubmatch(m)
		if len(parts) != 5 {
			return m
		}
		chapter, _ := strconv.Atoi(parts[3])
		verse, _ := strconv.Atoi(parts[4])
		if !verseInBook(58, chapter, verse) {
			return m
		}
		return fmt.Sprintf(`%s%s</ref>, and especially <ref onclick="bcv(58,%d,%d)">Heb. %d:%d</ref>`, parts[1], parts[2], chapter, verse, chapter, verse)
	})
	return s
}

// dropRepeatedVerseTails removes a verse number written a second time after the
// link, as in Act 16:13">16:13 or Isa 60:3">60:3</a>. The International
// Critical Commentary stores that extra copy.
func dropRepeatedVerseTails(s string) string {
	if !strings.Contains(s, `</ref>">`) {
		return s
	}
	s = strings.ReplaceAll(s, `</ref>"><ref`, `</ref><ref`)
	matches := repeatedVerseTailRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		labelEnd := m[0]
		gt := strings.LastIndex(s[:labelEnd], ">")
		if gt < 0 || !strings.HasSuffix(s[gt+1:labelEnd], s[m[2]:m[3]]) {
			continue
		}
		b.WriteString(s[last:labelEnd])
		b.WriteString("</ref>")
		last = m[1]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

// commentarySplitVerseRe is a chapter and verse whose link closed after the
// chapter. "cf 5:19" was stored as verse 5 of the commentary's own chapter.
// "23:16-22" and "9:30-10:21" keep the rest of the passage in the label.
var commentarySplitVerseRe = regexp.MustCompile(`(?i)(?:([A-Za-z]+)\s+)?<ref onclick="bcv\((\d+),\d+,\d+\)">(\d{1,3})</ref>:(\d{1,3})(?:-(\d{1,3})(?::(\d{1,3}))?)?`)

func repairCommentarySplitVerses(s string) string {
	if !strings.Contains(s, "</ref>:") {
		return s
	}
	return commentarySplitVerseRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := commentarySplitVerseRe.FindStringSubmatch(m)
		if len(parts) != 7 {
			return m
		}
		switch strings.ToLower(parts[1]) {
		case "enoch", "baruch", "ascension", "zach":
			return m
		}
		book, _ := strconv.Atoi(parts[2])
		chapter, _ := strconv.Atoi(parts[3])
		verse, _ := strconv.Atoi(parts[4])
		if parser.GetVersesCount(book, chapter) < verse {
			return m
		}
		label := fmt.Sprintf("%d:%d", chapter, verse)
		if parts[6] != "" {
			endChapter, _ := strconv.Atoi(parts[5])
			endVerse, _ := strconv.Atoi(parts[6])
			if endChapter <= chapter || parser.GetVersesCount(book, endChapter) < endVerse {
				return m
			}
			label = fmt.Sprintf("%d:%d-%d:%d", chapter, verse, endChapter, endVerse)
		} else if parts[5] != "" {
			endVerse, _ := strconv.Atoi(parts[5])
			if endVerse < verse || parser.GetVersesCount(book, chapter) < endVerse {
				return m
			}
			label = fmt.Sprintf("%d:%d-%d", chapter, verse, endVerse)
		}
		lead := ""
		if parts[1] != "" {
			lead = parts[1] + " "
		}
		return lead + fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, label)
	})
}

// chapterVerseTailRe is "ch. 9:36" whose link closed before the verse and
// opened verse 1. crossChapterRangeRe is "Mk 2:23-3:6" or "8:1-9:34" whose
// link closed before the verse of the later chapter.
var chapterVerseTailRe = regexp.MustCompile(`(?i)<ref onclick="bcv\((\d+),(\d+),1\)">(ch(?:ap)?\.?\s+)(\d+)</ref>:(\d+)`)
var crossChapterRangeRe = regexp.MustCompile(`(?i)<ref onclick="bcv\((\d+),(\d+),(\d+)\)">((?:[1-3]\s*)?[A-Za-z][A-Za-z.]*\s+)?(\d+):(\d+)-(\d+)</ref>:(\d+)`)

func repairChapterVerseTails(s string) string {
	if !strings.Contains(s, "</ref>:") {
		return s
	}
	s = chapterVerseTailRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := chapterVerseTailRe.FindStringSubmatch(m)
		if len(parts) != 6 {
			return m
		}
		book, _ := strconv.Atoi(parts[1])
		chapter, _ := strconv.Atoi(parts[2])
		named, _ := strconv.Atoi(parts[4])
		verse, _ := strconv.Atoi(parts[5])
		if named != chapter || parser.GetVersesCount(book, chapter) < verse {
			return m
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s%d:%d</ref>`, book, chapter, verse, parts[3], chapter, verse)
	})
	return crossChapterRangeRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := crossChapterRangeRe.FindStringSubmatch(m)
		if len(parts) != 9 {
			return m
		}
		book, _ := strconv.Atoi(parts[1])
		chapter, _ := strconv.Atoi(parts[2])
		verse, _ := strconv.Atoi(parts[3])
		startChapter, _ := strconv.Atoi(parts[5])
		startVerse, _ := strconv.Atoi(parts[6])
		endChapter, _ := strconv.Atoi(parts[7])
		endVerse, _ := strconv.Atoi(parts[8])
		if startChapter != chapter || startVerse != verse || endChapter <= chapter || parser.GetVersesCount(book, endChapter) < endVerse {
			return m
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s%d:%d-%d:%d</ref>`, book, chapter, verse, parts[4], startChapter, startVerse, endChapter, endVerse)
	})
}

// chapterSpanVerseRe is "Mk 11-16:8", a run of chapters whose last verse
// sat outside the link. verseToNextChapterRe is "23-10:22".
var chapterSpanVerseRe = regexp.MustCompile(`<ref onclick="bcv\((\d+),(\d+),1\)">((?:[1-3]\s*)?[A-Za-z][A-Za-z.]*\s+)(\d+)-(\d+)</ref>:(\d+)`)
var verseToNextChapterRe = regexp.MustCompile(`<ref onclick="bcv\((\d+),(\d+),(\d+)\)">(\d+)-(\d+)</ref>:(\d+)`)

func repairOpenChapterSpans(s string) string {
	if !strings.Contains(s, "</ref>:") {
		return s
	}
	s = chapterSpanVerseRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := chapterSpanVerseRe.FindStringSubmatch(m)
		if len(parts) != 7 {
			return m
		}
		book, _ := strconv.Atoi(parts[1])
		chapter, _ := strconv.Atoi(parts[2])
		start, _ := strconv.Atoi(parts[4])
		end, _ := strconv.Atoi(parts[5])
		verse, _ := strconv.Atoi(parts[6])
		if start != chapter || end <= start || end > parser.GetChaptersCount(book) || parser.GetVersesCount(book, end) < verse {
			return m
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,1)">%s%d-%d:%d</ref>`, book, chapter, parts[3], start, end, verse)
	})
	return verseToNextChapterRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := verseToNextChapterRe.FindStringSubmatch(m)
		if len(parts) != 7 {
			return m
		}
		book, _ := strconv.Atoi(parts[1])
		chapter, _ := strconv.Atoi(parts[2])
		verse, _ := strconv.Atoi(parts[3])
		labelVerse, _ := strconv.Atoi(parts[4])
		endChapter, _ := strconv.Atoi(parts[5])
		endVerse, _ := strconv.Atoi(parts[6])
		if labelVerse != verse || endChapter <= chapter || endChapter > parser.GetChaptersCount(book) || parser.GetVersesCount(book, endChapter) < endVerse {
			return m
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%d-%d:%d</ref>`, book, chapter, verse, verse, endChapter, endVerse)
	})
}

// inheritedVerseRe is a bare "4:35" whose stored book has no such verse.
// The book is the one named by the nearest preceding citation.
var inheritedVerseRe = regexp.MustCompile(`<ref onclick="bcv\((\d+),\d+,\d+\)">(\d{1,3})</ref>:(\d{1,3})`)
var namedBookLinkRe = regexp.MustCompile(`(?i)bcv\((\d+),\d+,\d+\)">((?:[1-3]\s*)?[A-Za-z][A-Za-z.]*)`)
var outsideCanonRe = regexp.MustCompile(`(?i)\b(?:enoch|baruch|ecclus|sirach|wisdom|macc|josephus|herod|epist)\b`)

func repairInheritedBookVerses(s string) string {
	if !strings.Contains(s, "</ref>:") {
		return s
	}
	matches := inheritedVerseRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last {
			continue
		}
		storedBook, _ := strconv.Atoi(s[m[2]:m[3]])
		chapter, _ := strconv.Atoi(s[m[4]:m[5]])
		verse, _ := strconv.Atoi(s[m[6]:m[7]])
		if parser.GetVersesCount(storedBook, chapter) >= verse {
			continue
		}
		start := m[0] - 500
		if start < 0 {
			start = 0
		}
		window := s[start:m[0]]
		names := namedBookLinkRe.FindAllStringSubmatchIndex(window, -1)
		if len(names) == 0 {
			continue
		}
		name := names[len(names)-1]
		prevBook, _ := strconv.Atoi(window[name[2]:name[3]])
		if prevBook == storedBook || parser.GetVersesCount(prevBook, chapter) < verse {
			continue
		}
		if outsideCanonRe.MatchString(window[name[1]:]) {
			continue
		}
		buf.WriteString(s[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%d:%d</ref>`, prevBook, chapter, verse, chapter, verse)
		last = m[1]
	}
	if last == 0 {
		return s
	}
	buf.WriteString(s[last:])
	return buf.String()
}

// adjacentVerseRangeRe is "Gen 18:20:21" whose link closed before the next verse.
var adjacentVerseRangeRe = regexp.MustCompile(`<ref onclick="bcv\((\d+),(\d+),(\d+)\)">([^<]{1,48})</ref>:(\d+)`)

func repairAdjacentVerseRanges(s string) string {
	if !strings.Contains(s, "</ref>:") {
		return s
	}
	return adjacentVerseRangeRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := adjacentVerseRangeRe.FindStringSubmatch(m)
		if len(parts) != 6 {
			return m
		}
		book, _ := strconv.Atoi(parts[1])
		chapter, _ := strconv.Atoi(parts[2])
		verse, _ := strconv.Atoi(parts[3])
		tail, _ := strconv.Atoi(parts[5])
		if tail != verse+1 || parser.GetVersesCount(book, chapter) < tail {
			return m
		}
		label := parts[4]
		suffix := fmt.Sprintf("%d:%d", chapter, verse)
		if !strings.HasSuffix(label, suffix) {
			return m
		}
		if len(label) > len(suffix) && label[len(label)-len(suffix)-1] != ' ' {
			return m
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s-%d</ref>`, book, chapter, verse, label, tail)
	})
}

// splitVerseDigitRe is "2Ch 35:1:5" whose last verse digit was left outside the link.
var splitVerseDigitRe = regexp.MustCompile(`<ref onclick="bcv\((\d+),(\d+),(\d+)\)">([^<]{1,48})</ref>:(\d)`)
var listedVerseRe = regexp.MustCompile(`bcv\((\d+),\d+,\d+\)">([^<]{1,40})</ref>`)

func repairSplitVerseDigits(s string) string {
	if !strings.Contains(s, "</ref>:") {
		return s
	}
	matches := splitVerseDigitRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || (m[1] < len(s) && (s[m[1]] >= '0' && s[m[1]] <= '9' || (s[m[1]] >= 'A' && s[m[1]] <= 'Z') || (s[m[1]] >= 'a' && s[m[1]] <= 'z'))) {
			continue
		}
		book, _ := strconv.Atoi(s[m[2]:m[3]])
		chapter, _ := strconv.Atoi(s[m[4]:m[5]])
		verse, _ := strconv.Atoi(s[m[6]:m[7]])
		label := s[m[8]:m[9]]
		tail, _ := strconv.Atoi(s[m[10]:m[11]])
		if verse > 9 || verse < 1 {
			continue
		}
		suffix := fmt.Sprintf("%d:%d", chapter, verse)
		if !strings.HasSuffix(label, suffix) || (len(label) > len(suffix) && label[len(label)-len(suffix)-1] != ' ') {
			continue
		}
		combined := verse*10 + tail
		if parser.GetVersesCount(book, chapter) < combined {
			continue
		}
		if !splitVerseHasListedNeighbor(s, m[0], m[1], book) {
			continue
		}
		buf.WriteString(s[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s%d:%d</ref>`, book, chapter, combined, label[:len(label)-len(suffix)], chapter, combined)
		last = m[1]
	}
	if last == 0 {
		return s
	}
	buf.WriteString(s[last:])
	return buf.String()
}

func splitVerseHasListedNeighbor(s string, from, to, book int) bool {
	start := from - 250
	if start < 0 {
		start = 0
	}
	end := to + 80
	if end > len(s) {
		end = len(s)
	}
	window := s[start:end]
	big := false
	for _, m := range listedVerseRe.FindAllStringSubmatchIndex(window, -1) {
		abs := start + m[0]
		if abs >= from && abs < to {
			continue
		}
		other, _ := strconv.Atoi(window[m[2]:m[3]])
		verse := listedVerseNumber(window[m[4]:m[5]])
		if verse < 0 {
			continue
		}
		if other == book && verse < 10 {
			return false
		}
		if verse >= 10 {
			big = true
		}
	}
	return big
}

func listedVerseNumber(label string) int {
	label = strings.TrimSpace(label)
	i := strings.LastIndex(label, ":")
	if i < 0 || i == len(label)-1 {
		return -1
	}
	n := 0
	for _, r := range label[i+1:] {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
	}
	if n == 0 {
		return -1
	}
	return n
}

func repairJohnSplit(m string) string {
	parts := johnSplitRe.FindStringSubmatch(m)
	if parts == nil {
		parts = johnWrappedRe.FindStringSubmatch(m)
	}
	if len(parts) != 5 {
		return m
	}
	book, ok := parser.LookupBook(parts[1] + " John")
	if !ok {
		return m
	}
	chapter, _ := strconv.Atoi(parts[2])
	verse := 1
	tail := parts[4]
	label := ""
	switch {
	case strings.HasPrefix(tail, ":"):
		verse, _ = strconv.Atoi(tail[1:])
		label = fmt.Sprintf("%s John %d:%d", parts[1], chapter, verse)
	case strings.HasPrefix(tail, "-"):
		verse, _ = strconv.Atoi(parts[3])
		label = fmt.Sprintf("%s John %d:%d%s", parts[1], chapter, verse, tail)
	case parts[3] != "":
		verse, _ = strconv.Atoi(parts[3] + tail)
		label = fmt.Sprintf("%s John %d:%d", parts[1], chapter, verse)
	default:
		verse, _ = strconv.Atoi(parts[2] + tail)
		chapter = 1
		label = fmt.Sprintf("%s John %d", parts[1], verse)
	}
	if verse < 1 || !verseInBook(book, chapter, verse) {
		return m
	}
	return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, label)
}

func repairNestedBibleLinks(s string) string {
	return nestedBibleRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := nestedBibleRe.FindStringSubmatch(m)
		if len(parts) != 8 {
			return m
		}
		book, _ := strconv.Atoi(parts[1])
		chapter, _ := strconv.Atoi(parts[2])
		verse, _ := strconv.Atoi(parts[3])
		name := strings.TrimSpace(parts[4])
		number, _ := strconv.Atoi(parts[5])
		if parser.GetChaptersCount(book) == 1 && chapter > 1 {
			chapter = 1
			verse = number
		}
		tail := ""
		if parts[6] != "" {
			if n, err := strconv.Atoi(parts[6]); err == nil && n > 0 {
				verse = n
				tail = ":" + parts[6]
				if parts[7] != "" {
					tail += "-" + parts[7]
				}
			}
		}
		if name == "" || number < 1 || !verseInBook(book, chapter, verse) {
			return m
		}
		label := name + " " + parts[5] + tail
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, label)
	})
}

// repairShuStolenFromBook opens 腓立比書 2:3 as Philippians. The stored link
// kept only 書 and called that character Joshua. 參書 24:2 stays Joshua.
func repairShuStolenFromBook(s string) string {
	if !strings.Contains(s, `bcv(6,`) || (!strings.Contains(s, "書") && !strings.Contains(s, "书")) {
		return s
	}
	matches := shuStolenRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last {
			continue
		}
		shu := s[m[10]:m[11]]
		book, ok := bookBeforeShu(hanRunBefore(s, m[0]), shu)
		chapter, _ := strconv.Atoi(s[m[6]:m[7]])
		verse, _ := strconv.Atoi(s[m[8]:m[9]])
		if !ok || !verseInBook(book, chapter, verse) {
			continue
		}
		buf.WriteString(s[last:m[0]])
		buf.WriteString(s[m[2]:m[3]])
		buf.WriteString(strconv.Itoa(book))
		buf.WriteString(s[m[4]:m[5]])
		buf.WriteString(s[m[10]:m[11]])
		last = m[1]
	}
	if last == 0 {
		return s
	}
	buf.WriteString(s[last:])
	return buf.String()
}

func hanRunBefore(s string, i int) string {
	end := i
	for i > 0 {
		r, size := utf8.DecodeLastRuneInString(s[:i])
		if !unicode.Is(unicode.Han, r) {
			break
		}
		i -= size
	}
	return s[i:end]
}

func bookBeforeShu(prefix, shu string) (int, bool) {
	runes := []rune(prefix)
	for n := len(runes); n >= 1; n-- {
		name := string(runes[len(runes)-n:]) + shu
		if book, ok := parser.LookupBook(name); ok && book > 0 && book != 6 {
			return book, true
		}
		if book, ok := aiBookTitleAlias[name]; ok && book > 0 && book != 6 {
			return book, true
		}
	}
	return 0, false
}

// repairJudgesFromJude opens Jud. 3:10 as Judges. The stored link says Jude,
// and Jude has no chapter 3. Testament of Judah and Judith keep that abbreviation.
func repairJudgesFromJude(s string) string {
	if !strings.Contains(s, "Jud.") && !strings.Contains(s, "jud.") {
		return s
	}
	matches := judFromJudeRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last {
			continue
		}
		chapter, _ := strconv.Atoi(s[m[10]:m[11]])
		verse, _ := strconv.Atoi(s[m[12]:m[13]])
		storedChapter, _ := strconv.Atoi(s[m[6]:m[7]])
		storedVerse, _ := strconv.Atoi(s[m[8]:m[9]])
		if storedChapter != chapter || storedVerse != verse || chapter < 2 || !verseInBook(7, chapter, verse) || judContextIsNotJudges(s, m[0]) {
			continue
		}
		buf.WriteString(s[last:m[0]])
		buf.WriteString(s[m[2]:m[3]])
		buf.WriteString("7")
		buf.WriteString(s[m[4]:m[5]])
		last = m[1]
	}
	if last == 0 {
		return s
	}
	buf.WriteString(s[last:])
	return buf.String()
}

func judContextIsNotJudges(s string, at int) bool {
	from := at - 48
	if from < 0 {
		from = 0
	}
	pre := strings.ToLower(s[from:at])
	return strings.Contains(pre, "test") || strings.Contains(pre, "patr") || strings.Contains(pre, "judith")
}

// repairMislabeledVerseLinks trusts the citation the reader can see.
// Gesenius links Jon 1:14 to John, and the Unfolding Word grammar links ISA 30:12
// to 1 Samuel. The abbreviation in the label is the book that opens.
func repairMislabeledVerseLinks(s string) string {
	if !strings.Contains(s, "emitEvent('bcv'") {
		return s
	}
	s = labeledVerseLinkRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := labeledVerseLinkRe.FindStringSubmatch(m)
		if len(parts) != 12 || !strings.EqualFold(parts[1], parts[11]) {
			return m
		}
		want, ok := parser.LookupBook(strings.TrimRight(parts[7], "."))
		if !ok || want <= 0 {
			return m
		}
		have, _ := strconv.Atoi(parts[3])
		chapter, _ := strconv.Atoi(parts[8])
		verse, _ := strconv.Atoi(parts[9])
		if chapter < 1 || verse < 1 {
			return m
		}
		// A printed chapter the book does not have may be the Septuagint number.
		// Psalms 21:23 opens Psalm 22:22. The words on the page stay as printed.
		// Baruch 6 is the Epistle of Jeremiah and is left to that repair.
		if n := parser.GetChaptersCount(want); (n > 0 && chapter > n) || !verseInBook(want, chapter, verse) {
			label := strings.TrimSpace(parts[7] + " " + parts[8] + ":" + parts[9])
			refs := parser.NewVerseParser("eng").ExtractAllReferences(label, false)
			if len(refs) == 0 || refs[0].Verse < 1 || !verseInBook(refs[0].Book, refs[0].Chapter, refs[0].Verse) {
				return m
			}
			want = refs[0].Book
			chapter = refs[0].Chapter
			verse = refs[0].Verse
		}
		storedChapter, _ := strconv.Atoi(parts[4])
		storedVerse, _ := strconv.Atoi(parts[5])
		if want == have && chapter == storedChapter && verse == storedVerse {
			return m
		}
		return fmt.Sprintf(`<%s%s%d,%d,%d%s%s %s:%s%s</%s>`, parts[1], parts[2], want, chapter, verse, parts[6], parts[7], parts[8], parts[9], parts[10], parts[11])
	})
	return repairMislabeledChapterLinks(s)
}

// repairMislabeledChapterLinks opens a chapter whose stored book disagrees with
// the name, as in Isaiah 53 stored under 1 Samuel. A one-chapter book such as
// Jude 4 already names its verse and stays.
func repairMislabeledChapterLinks(s string) string {
	if !strings.Contains(s, "emitEvent('bcv'") {
		return s
	}
	return labeledChapterLinkRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := labeledChapterLinkRe.FindStringSubmatch(m)
		if len(parts) != 10 || !strings.EqualFold(parts[1], parts[9]) {
			return m
		}
		name := strings.TrimSpace(strings.TrimRight(parts[7], "."))
		want, ok := parser.LookupBook(name)
		if !ok || want <= 0 {
			return m
		}
		have, _ := strconv.Atoi(parts[3])
		number, _ := strconv.Atoi(parts[8])
		if number < 1 || want == have {
			return m
		}
		chapters := parser.GetChaptersCount(want)
		if chapters <= 1 || number > chapters || !verseInBook(want, number, 1) {
			return m
		}
		label := strings.TrimSpace(parts[7]) + " " + parts[8]
		return fmt.Sprintf(`<%s%s%d,%d,1%s%s</%s>`, parts[1], parts[2], want, number, parts[6], label, parts[9])
	})
}

// linkGeseniusBookAbbreviations repairs a citation such as "1 S 11:11" or "2 K 8:21".
// S is Samuel, K is Kings, and Ch is Chronicles. Some stored links wrap only the
// numeral and open the wrong book. The rest of these abbreviations are plain text.
// repairGeseniusSplitCites fixes citations that were cut in the middle.
// A comma or semicolon is not a verse. "ed. 2" is an edition, not Exodus 2.
// "21:2" after an Exodus citation opens Exodus 21:2. "Pro 20" and ":22"
// are one verse. "1" and "Ch 29:3" are 1 Chronicles 29:3. "Is 6" and "3"
// are Isaiah 63.
func repairGeseniusSplitCites(s string) string {
	if !strings.Contains(s, "emitEvent('bcv'") {
		return s
	}
	s = geseniusPunctLinkRe.ReplaceAllString(s, "$1")
	s = geseniusEditionRe.ReplaceAllString(s, "$1")
	s = geseniusColonHalfRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := geseniusColonHalfRe.FindStringSubmatch(m)
		if len(parts) != 9 || parts[1] != parts[5] || parts[2] != parts[6] || parts[3] != parts[7] || parts[3] != parts[8] {
			return m
		}
		book, _ := strconv.Atoi(parts[1])
		chapter, _ := strconv.Atoi(parts[2])
		verse, _ := strconv.Atoi(parts[3])
		if !verseInBook(book, chapter, verse) {
			return m
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('bcv', [%d,%d,%d]); return false;">%s:%d</ref>`, book, chapter, verse, parts[4], verse)
	})
	s = geseniusChronPairRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := geseniusChronPairRe.FindStringSubmatch(m)
		if len(parts) != 4 {
			return m
		}
		if ref := geseniusBookRef(parts[1], "Ch", parts[2], parts[3], ""); ref != "" {
			return ref
		}
		return m
	})
	s = geseniusChapterPairRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := geseniusChapterPairRe.FindStringSubmatch(m)
		if len(parts) != 7 || parts[1] != parts[4] || parts[2] != parts[5] {
			return m
		}
		book, _ := strconv.Atoi(parts[1])
		chapter, _ := strconv.Atoi(parts[2])
		combined := parts[3] + parts[6]
		if !strings.HasSuffix(combined, strconv.Itoa(chapter)) || chapter < 1 {
			return m
		}
		if parser.GetChaptersCount(book) < chapter {
			return m
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('bcv', [%d,%d,1]); return false;">%s</ref>`, book, chapter, combined)
	})
	s = geseniusTailVerseRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := geseniusTailVerseRe.FindStringSubmatch(m)
		if len(parts) != 4 {
			return m
		}
		book, _ := strconv.Atoi(parts[1])
		chapter, _ := strconv.Atoi(parts[2])
		verse, _ := strconv.Atoi(parts[3])
		if !verseInBook(book, chapter, verse) {
			return m
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('bcv', [%d,%d,%d]); return false;">%d:%d</ref>`, book, chapter, verse, chapter, verse)
	})
	s = geseniusFragmentRe.ReplaceAllString(s, "$1")
	return geseniusBareNumberRe.ReplaceAllString(s, "$1")
}

func linkGeseniusBookAbbreviations(s string) string {
	s = repairGeseniusSplitCites(s)
	if strings.Contains(s, "</a>") {
		s = geseniusSplitBookRe.ReplaceAllStringFunc(s, func(m string) string {
			parts := geseniusSplitBookRe.FindStringSubmatch(m)
			if len(parts) != 5 {
				return m
			}
			return geseniusBookRef(parts[1], parts[2], parts[3], parts[4], m)
		})
	}
	return linkGeseniusPlainBooks(s)
}

func linkGeseniusPlainBooks(s string) string {
	locs := geseniusPlainBookRe.FindAllStringSubmatchIndex(s, -1)
	if len(locs) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, loc := range locs {
		start, end := loc[0], loc[1]
		if start < last || geseniusSkipPlainBook(s, start) {
			continue
		}
		number := s[loc[2]:loc[3]]
		code := s[loc[4]:loc[5]]
		chapter := s[loc[6]:loc[7]]
		verse := s[loc[8]:loc[9]]
		ref := geseniusBookRef(number, code, chapter, verse, "")
		if ref == "" {
			continue
		}
		b.WriteString(s[last:start])
		b.WriteString(ref)
		last = end
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

func geseniusSkipPlainBook(s string, start int) bool {
	if start > 0 {
		prev := s[start-1]
		if prev == ':' || (prev >= '0' && prev <= '9') {
			return true
		}
	}
	lt := strings.LastIndex(s[:start], "<")
	if lt >= 0 && lt > strings.LastIndex(s[:start], ">") {
		return true
	}
	open := strings.LastIndex(s[:start], "<ref")
	if open >= 0 && open > strings.LastIndex(s[:start], "</ref>") {
		return true
	}
	return false
}

func geseniusBookRef(number, code, chapter, verse, fallback string) string {
	book := geseniusSplitBook(number, code)
	cNum, _ := strconv.Atoi(chapter)
	vNum, _ := strconv.Atoi(verse)
	if book == 0 || cNum < 1 || vNum < 1 {
		return fallback
	}
	label := number + " " + code + " " + chapter + ":" + verse
	return fmt.Sprintf(`<ref onclick="emitEvent('bcv', [%d,%d,%d]); return false;">%s</ref>`, book, cNum, vNum, label)
}

func geseniusSplitBook(number, code string) int {
	switch strings.ToUpper(number + code) {
	case "1S":
		return 9
	case "2S":
		return 10
	case "1K":
		return 11
	case "2K":
		return 12
	case "1CH":
		return 13
	case "2CH":
		return 14
	default:
		return 0
	}
}

// linkGeseniusSections turns a citation such as "see § 6" into a jump to the
// chapter that contains that section.
func linkGeseniusSections(s string) string {
	if !strings.Contains(s, "§") {
		return s
	}
	return geseniusSectionRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := geseniusSectionRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		n, _ := strconv.Atoi(parts[1])
		title := geseniusChapter(n)
		if title == "" {
			return m
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('book', ['Gesenius Hebrew Grammar', '%s']); return false;">%s</ref>`, title, m)
	})
}

var (
	bookFootnoteLinkRe = regexp.MustCompile(`(?i)<sup><a\s+href=["'](?:FOOTNOTE\\FN[^"']*\.HTM|(?:NPNF|ANF)\d+\.HTM)["'][^>]*>([^<]*)</a></sup>`)
	bookFootnoteMarkRe = regexp.MustCompile(`(?i)<sup>(\d+)\s*</sup>`)
)

// rewriteBookFootnotes turns a Nicene or Ante-Nicene footnote number into a jump
// to the note printed at the end of the same chapter. The stored link points at
// a missing file, FOOTNOTE\FN1.HTM or NPNF1049.HTM, while the note itself is a
// superscript paragraph in the chapter. A contents title such as Letter I stays
// a chapter link.
func rewriteBookFootnotes(s string) string {
	if !strings.Contains(s, "FOOTNOTE\\FN") && !strings.Contains(s, "FOOTNOTE/FN") && !strings.Contains(strings.ToLower(s), "footnote\\fn") && !bookFootnoteLinkRe.MatchString(s) {
		return s
	}
	s = bookFootnoteMarkRe.ReplaceAllString(s, `<sup data-bm-fn="$1">$1 </sup>`)
	return bookFootnoteLinkRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := bookFootnoteLinkRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		n := strings.TrimSpace(parts[1])
		if n == "" || strings.ContainsAny(n, `"'<>`) {
			return m
		}
		if _, err := strconv.Atoi(n); err != nil {
			return m
		}
		return fmt.Sprintf(`<sup><a href="#bm-fn-%s" onclick="emitEvent('bookfn', ['%s']); return false;">%s</a></sup>`, n, n, parts[1])
	})
}

var (
	anteFootHeadRe = regexp.MustCompile(`(?i)>FOOTNOTES</p>`)
	anteNoteParaRe = regexp.MustCompile(`(?i)<p(?:\s[^>]*)?>\s*<span style="color:#DA3737;(?:font-weight:bold;|font-style:italic;)?"><sup>(\d+)</sup></span>`)
	anteNoteSpanRe = regexp.MustCompile(`(?i)<span style="color:#DA3737;(?:font-weight:bold;|font-style:italic;)?"><sup>(\d+)</sup></span>`)
)

// rewriteAnteNiceneFootnotes turns a red note number in the Ante-Nicene
// Fathers into a jump to the note under that chapter's FOOTNOTES heading.
// The number is stored as a colored superscript, not as a link. A chapter
// that holds several works restarts the numbers, so the second 1 opens the
// second note.
func rewriteAnteNiceneFootnotes(s string) string {
	if !strings.Contains(s, "#DA3737") || !strings.Contains(s, "FOOTNOTES") {
		return s
	}
	heads := anteFootHeadRe.FindAllStringIndex(s, -1)
	if len(heads) == 0 {
		return s
	}
	type edit struct {
		start int
		end   int
		text  string
	}
	var edits []edit
	var noteParas [][2]int
	seen := map[string]int{}
	prev := 0
	for i, head := range heads {
		noteEnd := len(s)
		if i+1 < len(heads) {
			noteEnd = heads[i+1][0]
		}
		noteSlice := s[head[1]:noteEnd]
		firstNote := map[string]int{}
		for _, loc := range anteNoteParaRe.FindAllStringSubmatchIndex(noteSlice, -1) {
			paraEnd := strings.Index(s[head[1]+loc[1]:noteEnd], "</p>")
			if paraEnd < 0 {
				paraEnd = loc[1]
			} else {
				paraEnd = loc[1] + paraEnd + len("</p>")
			}
			noteParas = append(noteParas, [2]int{head[1] + loc[0], head[1] + paraEnd})
			n := noteSlice[loc[2]:loc[3]]
			if _, ok := firstNote[n]; ok {
				continue
			}
			firstNote[n] = head[1] + loc[2]
		}
		body := s[prev:head[0]]
		for n, numAt := range firstNote {
			idx := seen[n]
			seen[n] = idx + 1
			if numAt < 5 || !strings.EqualFold(s[numAt-5:numAt], "<sup>") {
				continue
			}
			edits = append(edits, edit{numAt - 5, numAt, `<sup data-bm-fn="` + n + `">`})
			args := `['` + n + `']`
			if idx > 0 {
				args = `['` + n + `', '` + strconv.Itoa(idx) + `']`
			}
			open := `<a href="#bm-fn-` + n + `" onclick="emitEvent('bookfn', ` + args + `); return false;">`
			for _, loc := range anteNoteSpanRe.FindAllStringSubmatchIndex(body, -1) {
				if body[loc[2]:loc[3]] != n || posInRanges(prev+loc[0], noteParas) {
					continue
				}
				edits = append(edits, edit{prev + loc[0], prev + loc[1], open + body[loc[0]:loc[1]] + `</a>`})
			}
		}
		prev = head[1]
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].start > edits[j].start })
	for _, e := range edits {
		s = s[:e.start] + e.text + s[e.end:]
	}
	return s
}

func posInRanges(pos int, ranges [][2]int) bool {
	for _, r := range ranges {
		if pos >= r[0] && pos < r[1] {
			return true
		}
	}
	return false
}

var (
	bookHTTPOpenRe         = regexp.MustCompile(`(?i)<a\b[^>]*\bhref\s*=\s*['"](?:https?://|(?:www\.)?[a-z0-9][a-z0-9.-]*\.(?:com|org|net|edu))[^'"]*['"][^>]*>`)
	localPageLinkRe        = regexp.MustCompile(`(?is)<a\s+href=["']([A-Za-z0-9][A-Za-z0-9_&-]*\.html?)["']\s*>(.*?)</a>`)
	namedChapterHashSingle = regexp.MustCompile(`(?is)<a\s+[^>]*href\s*=\s*'#([^']+)'[^>]*>(.*?)</a>`)
	namedChapterHashDouble = regexp.MustCompile(`(?is)<a\s+[^>]*href\s*=\s*"#([^"]+)"[^>]*>(.*?)</a>`)
	contentsBoldRe         = regexp.MustCompile(`(?i)<span style="font-weight:bold;">([^<]+)</span>`)
	contentsBookRe         = regexp.MustCompile(`^Book (\d+)$`)
	contentsChapterRe      = regexp.MustCompile(`^Chapter (\d+)$`)
	libraryContentsRe      = regexp.MustCompile(`(?is)<p style="(margin-left:(?:36|72)pt;)">(.*?)</p>`)
	libraryLeadNumRe       = regexp.MustCompile(`^\d+\.\s*`)
	libraryVolRe           = regexp.MustCompile(`(?i)^vol\s+\d+\s*-\s*`)
	historyContentsRe      = regexp.MustCompile(`([^<>]{1,80})</a>`)
	historyChapterWordRe   = regexp.MustCompile(`(?i)^chapter\s+(\d+)$`)
	historyIndexRe         = regexp.MustCompile(`^\d+\s*-\s*`)
	indentedContentsRe     = regexp.MustCompile(`(?is)<p style="(margin-left:36pt;font-size:13\.5pt;font-weight:bold;|margin-left:(?:36|72|108)pt;(?:font-style:italic;)?|text-align:center;(?:font-weight:bold;)?)">(.*?)</p>`)
	contentsDottedIndexRe  = regexp.MustCompile(`^\d+(?:\.\d+)+\s*`)
	contentsDashIndexRe    = regexp.MustCompile(`^\d+\s*-\s*`)
	contentsVolRe          = regexp.MustCompile(`(?i)^vol(?:ume)?\.?\s+\d+\s*-\s*`)
	contentsPageTitleRe    = regexp.MustCompile(`(?i)content|\bindex\b|fathers vol|century fathers`)
	letterRangeRe          = regexp.MustCompile(`(?i)\bletters?\s+([IVXLCDM]+)(?:\s*-\s*([IVXLCDM]+))?`)
	letterLabelRe          = regexp.MustCompile(`(?i)^letter\s+([IVXLCDM]+)\b`)
	letterLineRe           = regexp.MustCompile(`(?i)^letter\s+([IVXLCDM]+)\.?$`)
	treatiseTitleRe        = regexp.MustCompile(`(?i)\btreatise\s+([IVXLCDM]+)\b`)
	treatiseLabelRe        = regexp.MustCompile(`(?i)^([IVXLCDM]+)\.?$`)
	workPartRe             = regexp.MustCompile(`(?i)\s+(?:part|pt\.?)\s+\d+\s*$`)
	workChapterLabelRe     = regexp.MustCompile(`(?i)^chapter\s+[IVXLCDM]+\.$`)
)

type pageEdit struct {
	start int
	end   int
	text  string
}

// linkLetterRanges opens "Letter I" when one chapter holds that letter.
// Jerome's index stored every letter as a missing file. Letter I opens
// Letters I-III. A letter stored in several chapters is left for the heading
// search, which opens the chapter where that letter begins.
func linkLetterRanges(bookPath string, rowID int, content string) string {
	if bookPath == "" || content == "" || !strings.Contains(strings.ToLower(content), "letter") {
		return content
	}
	spans := letterSpans(bookChapterIDs(bookPath))
	if len(spans) == 0 {
		return content
	}
	bookName := strings.TrimSuffix(filepath.Base(bookPath), ".book")
	if localPageLinkRe.MatchString(content) {
		content = localPageLinkRe.ReplaceAllStringFunc(content, func(m string) string {
			parts := localPageLinkRe.FindStringSubmatch(m)
			if len(parts) != 3 || strings.Contains(parts[2], "emitEvent") {
				return m
			}
			plain := strings.Join(strings.Fields(htmlTagRe.ReplaceAllString(html.UnescapeString(parts[2]), " ")), " ")
			label := letterLabelRe.FindStringSubmatch(plain)
			if label == nil {
				return m
			}
			title := letterChapter(spans, romanChapterNumber(label[1]), rowID)
			if title == "" {
				return m
			}
			return `<ref onclick="emitEvent('book', ['` + bookJSString(bookName) + `', '` + bookJSString(title) + `']); return false;">` + parts[2] + `</ref>`
		})
	}
	page := strings.ToLower(chapterTitleFor(bookPath, rowID))
	if strings.Contains(page, "table of contents") || !contentsPageTitleRe.MatchString(page) {
		return content
	}
	return indentedContentsRe.ReplaceAllStringFunc(content, func(m string) string {
		parts := indentedContentsRe.FindStringSubmatch(m)
		if len(parts) != 3 || strings.Contains(parts[2], "emitEvent") {
			return m
		}
		plain := strings.Join(strings.Fields(htmlTagRe.ReplaceAllString(html.UnescapeString(parts[2]), " ")), " ")
		label := letterLineRe.FindStringSubmatch(plain)
		if label == nil {
			return m
		}
		title := letterChapter(spans, romanChapterNumber(label[1]), rowID)
		if title == "" {
			return m
		}
		return `<p style="` + parts[1] + `"><ref onclick="emitEvent('book', ['` + bookJSString(bookName) + `', '` + bookJSString(title) + `']); return false;">` + parts[2] + `</ref></p>`
	})
}

// linkTreatiseIndex opens a bare numeral on a treatise index. Cyprian's
// index stored VII as a missing file. VII opens Treatise VII. XII is stored
// in several chapters, so it stays text.
func linkTreatiseIndex(bookPath string, rowID int, content string) string {
	if bookPath == "" || content == "" || !localPageLinkRe.MatchString(content) {
		return content
	}
	if !contentsPageTitleRe.MatchString(chapterTitleFor(bookPath, rowID)) {
		return content
	}
	titles := bookChapterIDs(bookPath)
	byNumber := map[int][]string{}
	for name, ids := range titles {
		if len(ids) != 1 || ids[0] == rowID {
			continue
		}
		parts := treatiseTitleRe.FindStringSubmatch(name)
		if len(parts) < 2 {
			continue
		}
		n := romanChapterNumber(parts[1])
		if n == 0 {
			continue
		}
		byNumber[n] = append(byNumber[n], name)
	}
	if len(byNumber) == 0 {
		return content
	}
	bookName := strings.TrimSuffix(filepath.Base(bookPath), ".book")
	return localPageLinkRe.ReplaceAllStringFunc(content, func(m string) string {
		parts := localPageLinkRe.FindStringSubmatch(m)
		if len(parts) != 3 || strings.Contains(parts[2], "emitEvent") {
			return m
		}
		plain := strings.Join(strings.Fields(htmlTagRe.ReplaceAllString(html.UnescapeString(parts[2]), " ")), " ")
		label := treatiseLabelRe.FindStringSubmatch(plain)
		if label == nil {
			return m
		}
		hits := byNumber[romanChapterNumber(label[1])]
		if len(hits) != 1 {
			return m
		}
		return `<ref onclick="emitEvent('book', ['` + bookJSString(bookName) + `', '` + bookJSString(hits[0]) + `']); return false;">` + parts[2] + `</ref>`
	})
}

type letterSpan struct {
	title    string
	from, to int
	id       int
}

func letterSpans(titles map[string][]int) []letterSpan {
	var out []letterSpan
	for name, ids := range titles {
		if len(ids) != 1 {
			continue
		}
		parts := letterRangeRe.FindStringSubmatch(name)
		if len(parts) < 2 {
			continue
		}
		from := romanChapterNumber(parts[1])
		to := from
		if len(parts) > 2 && parts[2] != "" {
			to = romanChapterNumber(parts[2])
		}
		if from == 0 || to < from {
			continue
		}
		out = append(out, letterSpan{title: name, from: from, to: to, id: ids[0]})
	}
	return out
}

func letterChapter(spans []letterSpan, n, rowID int) string {
	if n == 0 {
		return ""
	}
	hit := ""
	for _, span := range spans {
		if n < span.from || n > span.to || span.id == rowID {
			continue
		}
		if hit != "" {
			return ""
		}
		hit = span.title
	}
	return hit
}

// linkWorkChapters opens a heading in a work that is split across parts.
// The stored link points at a missing file. A heading in the open part moves
// to that heading. A heading in a later part opens that part. The same words
// in another book stay as text.
func linkWorkChapters(bookPath string, rowID int, content string) string {
	if bookPath == "" || content == "" || !localPageLinkRe.MatchString(content) {
		return content
	}
	key := workTitle(chapterTitleFor(bookPath, rowID))
	if key == "" {
		return content
	}
	matches := localPageLinkRe.FindAllStringSubmatchIndex(content, -1)
	type chapHit struct {
		start, end int
		label      string
	}
	var hits []chapHit
	for _, m := range matches {
		if len(m) < 6 {
			continue
		}
		label := strings.TrimSpace(html.UnescapeString(content[m[4]:m[5]]))
		if strings.ContainsAny(label, "<>\"'") || utf8.RuneCountInString(label) < 8 {
			continue
		}
		hits = append(hits, chapHit{start: m[0], end: m[1], label: label})
	}
	if len(hits) == 0 {
		return content
	}
	siblings := siblingWorkChapters(bookPath, key)
	if len(siblings) == 0 {
		return content
	}
	type workTarget struct {
		title string
		id    int
		at    int
	}
	found := map[string]workTarget{}
	for _, hit := range hits {
		if _, ok := found[hit.label]; ok {
			continue
		}
		needle := ">" + hit.label + "</p>"
		var loc workTarget
		count := 0
		for _, sib := range siblings {
			hay := sib.content
			if sib.id == rowID {
				hay = content
			}
			at := strings.Index(hay, needle)
			if at < 0 {
				continue
			}
			count++
			loc = workTarget{title: sib.title, id: sib.id, at: at}
			if count > 1 {
				break
			}
		}
		if count == 1 {
			found[hit.label] = loc
		}
	}
	if len(found) == 0 {
		return content
	}
	bookName := strings.TrimSuffix(filepath.Base(bookPath), ".book")
	var edits []pageEdit
	ids := map[string]string{}
	inserted := map[int]bool{}
	next := 1
	for _, hit := range hits {
		loc, ok := found[hit.label]
		if !ok {
			continue
		}
		inner := content[hit.start:hit.end]
		open := strings.Index(inner, ">")
		close := strings.LastIndex(inner, "</a>")
		if open < 0 || close < open {
			continue
		}
		labelHTML := inner[open+1 : close]
		repl := labelHTML
		if loc.id == rowID {
			id, ok := ids[hit.label]
			if !ok {
				id = fmt.Sprintf("bm-wc-%d", next)
				next++
				ids[hit.label] = id
				p := strings.LastIndex(content[:loc.at], "<p")
				if p >= 0 && !inserted[p] {
					inserted[p] = true
					edits = append(edits, pageEdit{start: p, end: p, text: `<span id="` + id + `"></span>`})
				}
			}
			repl = `<a href="#` + id + `" onclick="emitEvent('page', ['` + id + `']); return false;">` + labelHTML + `</a>`
		} else {
			repl = `<ref onclick="emitEvent('book', ['` + bookJSString(bookName) + `', '` + bookJSString(loc.title) + `']); return false;">` + labelHTML + `</ref>`
		}
		edits = append(edits, pageEdit{start: hit.start, end: hit.end, text: repl})
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].start > edits[j].start })
	for _, e := range edits {
		content = content[:e.start] + e.text + content[e.end:]
	}
	return content
}

func workTitle(title string) string {
	title = strings.TrimSpace(title)
	title = contentsDottedIndexRe.ReplaceAllString(title, "")
	title = workPartRe.ReplaceAllString(title, "")
	return strings.ToLower(strings.TrimSpace(title))
}

type workChapter struct {
	id      int
	title   string
	content string
}

func siblingWorkChapters(bookPath, key string) []workChapter {
	ids := bookChapterIDs(bookPath)
	names := map[int]string{}
	var want []int
	for name, list := range ids {
		if workTitle(name) != key {
			continue
		}
		for _, id := range list {
			want = append(want, id)
			names[id] = name
		}
	}
	if len(want) == 0 {
		return nil
	}
	conn, err := OpenReadOnly(bookPath)
	if err != nil {
		return nil
	}
	holders := make([]string, len(want))
	args := make([]any, len(want))
	for i, id := range want {
		holders[i] = "?"
		args[i] = id
	}
	rows, err := conn.Query("SELECT rowid, Content FROM Reference WHERE rowid IN ("+strings.Join(holders, ",")+")", args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []workChapter
	for rows.Next() {
		var item workChapter
		if err := rows.Scan(&item.id, &item.content); err != nil {
			continue
		}
		item.title = names[item.id]
		out = append(out, item)
	}
	return out
}

// linkLocalPageTargets turns a contents entry such as ANF0506.HTM into a jump
// to the heading it names. The page file is not shipped with the book. A heading
// in the same chapter scrolls into view. A heading in another chapter of the
// same volume opens that chapter. A short label stays as text.
func linkLocalPageTargets(bookPath string, rowID int, content string) string {
	if content == "" || !localPageLinkRe.MatchString(content) {
		return content
	}
	matches := localPageLinkRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	spans := make([][2]int, len(matches))
	for i, m := range matches {
		spans[i] = [2]int{m[0], m[1]}
	}
	type pageItem struct {
		match   []int
		needle  string
		long    bool
		anchor  string
		chapter string
	}
	items := make([]pageItem, len(matches))
	targetID := map[int]string{}
	nextID := 1
	var needOther []int
	for i, m := range matches {
		inner := content[m[4]:m[5]]
		plain := html.UnescapeString(inner)
		plain = strings.Join(strings.Fields(plain), " ")
		item := pageItem{match: m, needle: inner, long: utf8.RuneCountInString(plain) >= 12 && !strings.Contains(inner, "<")}
		if item.long {
			if at := outsidePageIndex(content, inner, spans); at >= 0 {
				id, ok := targetID[at]
				if !ok {
					id = fmt.Sprintf("bm-pg-%d", nextID)
					nextID++
					targetID[at] = id
				}
				item.anchor = id
			} else {
				needOther = append(needOther, i)
			}
		}
		items[i] = item
	}
	if len(needOther) > 0 {
		chapters := loadBookPages(bookPath)
		for _, ix := range needOther {
			needle := items[ix].needle
			title := ""
			count := 0
			for _, ch := range chapters {
				if ch.id == rowID || !strings.Contains(ch.content, needle) {
					continue
				}
				count++
				title = ch.title
				if count > 1 {
					break
				}
			}
			if count == 1 {
				items[ix].chapter = title
			}
		}
	}
	if bookPath != "" {
		var unresolved []int
		for i := range items {
			if items[i].anchor == "" && items[i].chapter == "" {
				unresolved = append(unresolved, i)
			}
		}
		if len(unresolved) > 0 {
			heads := loadChapterHeadings(bookPath, rowID)
			for _, ix := range unresolved {
				title := headingChapter(heads, normalizeHeading(items[ix].needle))
				if title != "" {
					items[ix].chapter = title
				}
			}
		}
	}
	bookName := strings.TrimSuffix(filepath.Base(bookPath), ".book")
	var edits []pageEdit
	inserted := map[int]bool{}
	for at, id := range targetID {
		if inserted[at] {
			continue
		}
		inserted[at] = true
		edits = append(edits, pageEdit{start: at, end: at, text: `<span id="` + id + `"></span>`})
	}
	for _, item := range items {
		inner := content[item.match[4]:item.match[5]]
		repl := inner
		switch {
		case item.anchor != "":
			repl = `<a href="#` + item.anchor + `" onclick="emitEvent('page', ['` + item.anchor + `']); return false;">` + inner + `</a>`
		case item.chapter != "":
			repl = `<a href="#" onclick="emitEvent('book', ['` + bookJSString(bookName) + `', '` + bookJSString(item.chapter) + `']); return false;">` + inner + `</a>`
		}
		edits = append(edits, pageEdit{start: item.match[0], end: item.match[1], text: repl})
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].start > edits[j].start })
	for _, e := range edits {
		content = content[:e.start] + e.text + content[e.end:]
	}
	return content
}

var (
	chapterHeadingTagRe  = regexp.MustCompile(`(?is)<h[1-4]\b[^>]*>(.*?)</h[1-4]>|<title\b[^>]*>([^<]*)</title>`)
	chapterHeadingBoldRe = regexp.MustCompile(`(?i)<span\b[^>]*font-weight:\s*(?:bold|700)[^>]*>([^<]*)</span>|<b\b[^>]*>([^<]*)</b>`)
)

type chapterHeading struct {
	title string
	text  string
}

// loadChapterHeadings reads the headings of every chapter except the one on screen.
func loadChapterHeadings(bookPath string, rowID int) []chapterHeading {
	var out []chapterHeading
	for _, page := range loadBookPages(bookPath) {
		if page.id == rowID || strings.TrimSpace(page.title) == "" {
			continue
		}
		for _, text := range chapterHeadingTexts(page.content) {
			out = append(out, chapterHeading{title: page.title, text: text})
		}
	}
	return out
}

func chapterHeadingTexts(content string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(raw string) {
		text := normalizeHeading(raw)
		if utf8.RuneCountInString(text) < 8 || utf8.RuneCountInString(text) > 180 || seen[text] {
			return
		}
		seen[text] = true
		out = append(out, text)
	}
	for _, m := range chapterHeadingTagRe.FindAllStringSubmatch(content, -1) {
		add(m[1] + m[2])
	}
	for _, m := range chapterHeadingBoldRe.FindAllStringSubmatch(content, -1) {
		add(m[1] + m[2])
	}
	return out
}

func normalizeHeading(s string) string {
	s = html.UnescapeString(htmlTagRe.ReplaceAllString(s, " "))
	s = strings.ToLower(s)
	s = strings.NewReplacer("'", "", "’", "", "ʼ", "").Replace(s)
	var b strings.Builder
	space := true
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			space = false
			continue
		}
		if !space {
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}

// headingChapter opens a contents line on the chapter whose heading says the same thing.
// "Nebuchadnezzar's Dream" opens the chapter headed that way, and a title page opens
// the chapter whose document title ends with those words. A word such as Introduction,
// which is not a heading, stays text.
func headingChapter(heads []chapterHeading, label string) string {
	if utf8.RuneCountInString(label) < 8 {
		return ""
	}
	if title := uniqueHeadingTitle(heads, func(text string) bool { return text == label }); title != "" {
		return title
	}
	if utf8.RuneCountInString(label) >= 40 {
		if title := uniqueHeadingTitle(heads, func(text string) bool { return strings.HasPrefix(text, label+" ") }); title != "" {
			return title
		}
	}
	if utf8.RuneCountInString(label) >= 10 {
		return uniqueHeadingTitle(heads, func(text string) bool { return strings.HasSuffix(text, " "+label) })
	}
	return ""
}

func uniqueHeadingTitle(heads []chapterHeading, match func(string) bool) string {
	title := ""
	for _, head := range heads {
		if !match(head.text) {
			continue
		}
		if title == "" {
			title = head.title
			continue
		}
		if title != head.title {
			return ""
		}
	}
	return title
}

func outsidePageIndex(s, needle string, spans [][2]int) int {
	from := 0
	for from <= len(s) {
		j := strings.Index(s[from:], needle)
		if j < 0 {
			return -1
		}
		abs := from + j
		inside := false
		for _, sp := range spans {
			if abs >= sp[0] && abs < sp[1] {
				inside = true
				break
			}
		}
		if !inside {
			return abs
		}
		from = abs + 1
	}
	return -1
}

type bookPage struct {
	id      int
	title   string
	content string
}

// linkNamedChapterHashes opens a heading named by a hash such as
// "#j Hebrew Morphology Codes" when that heading is another chapter of the
// same book. A numbered note such as "#12" stays in the open chapter.
func linkNamedChapterHashes(bookPath string, rowID int, content string) string {
	if content == "" || bookPath == "" || (!strings.Contains(content, `href="#`) && !strings.Contains(content, `href='#`)) {
		return content
	}
	matches := namedChapterHashMatches(content)
	if len(matches) == 0 {
		return content
	}
	type hashHit struct {
		start    int
		end      int
		inner    int
		innerEnd int
		label    string
	}
	var hits []hashHit
	for _, m := range matches {
		tag := content[m[0]:m[1]]
		if strings.Contains(tag, "emitEvent") {
			continue
		}
		label := chapterHashLabel(content[m[2]:m[3]])
		if label == "" {
			continue
		}
		hits = append(hits, hashHit{start: m[0], end: m[1], inner: m[4], innerEnd: m[5], label: label})
	}
	if len(hits) == 0 {
		return content
	}
	titles := bookChapterIDs(bookPath)
	if len(titles) == 0 {
		return content
	}
	bookName := strings.TrimSuffix(filepath.Base(bookPath), ".book")
	for i := len(hits) - 1; i >= 0; i-- {
		hit := hits[i]
		ids := titles[hit.label]
		if len(ids) != 1 || ids[0] == rowID {
			continue
		}
		inner := content[hit.inner:hit.innerEnd]
		repl := `<a href="#" onclick="emitEvent('book', ['` + bookJSString(bookName) + `', '` + bookJSString(hit.label) + `']); return false;">` + inner + `</a>`
		content = content[:hit.start] + repl + content[hit.end:]
	}
	return content
}

// linkContentsHeadings opens a contents entry such as Preface or Chapter 1
// in The Wars of the Jews. Chapter 1 under Book 1 opens "Book 1, Chapter 1".
// The book title stays as text, and a later chapter is left unchanged.
func linkContentsHeadings(bookPath string, rowID int, content string) string {
	if bookPath == "" || content == "" || !strings.Contains(content, `font-weight:bold;`) {
		return content
	}
	if !strings.EqualFold(chapterTitleFor(bookPath, rowID), "Contents") {
		return content
	}
	titles := bookChapterIDs(bookPath)
	if len(titles) == 0 {
		return content
	}
	bookName := strings.TrimSuffix(filepath.Base(bookPath), ".book")
	bookNum := 0
	return contentsBoldRe.ReplaceAllStringFunc(content, func(m string) string {
		parts := contentsBoldRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		label := strings.TrimSpace(parts[1])
		if ids := titles[label]; len(ids) == 1 && ids[0] != rowID {
			return contentsChapterLink(bookName, label, parts[1])
		}
		if book := contentsBookRe.FindStringSubmatch(label); book != nil {
			n, _ := strconv.Atoi(book[1])
			if n > 0 {
				bookNum = n
			}
			return m
		}
		chapter := contentsChapterRe.FindStringSubmatch(label)
		if chapter == nil || bookNum < 1 {
			return m
		}
		full := fmt.Sprintf("Book %d, Chapter %s", bookNum, chapter[1])
		if len(titles[full]) != 1 {
			return m
		}
		return contentsChapterLink(bookName, full, parts[1])
	})
}

// linkLibraryContents opens a Wesley contents line when that line names
// exactly one chapter. "The Third Book" opens that chapter. A line that
// names two chapters, such as the martyrs of volume 2 and volume 3, stays text.
func linkLibraryContents(bookPath string, rowID int, content string) string {
	if bookPath == "" || content == "" || !strings.Contains(content, "margin-left:") {
		return content
	}
	if !strings.Contains(strings.ToLower(chapterTitleFor(bookPath, rowID)), "table of contents") {
		return content
	}
	titles := bookChapterIDs(bookPath)
	if len(titles) == 0 {
		return content
	}
	byKey := map[string][]string{}
	for name := range titles {
		key := libraryTitleKey(name)
		if key == "" {
			continue
		}
		byKey[key] = append(byKey[key], name)
	}
	bookName := strings.TrimSuffix(filepath.Base(bookPath), ".book")
	return libraryContentsRe.ReplaceAllStringFunc(content, func(m string) string {
		parts := libraryContentsRe.FindStringSubmatch(m)
		if len(parts) != 3 {
			return m
		}
		key := libraryTitleKey(parts[2])
		if len(key) < 8 {
			return m
		}
		names := byKey[key]
		if len(names) != 1 || len(titles[names[0]]) != 1 || titles[names[0]][0] == rowID {
			return m
		}
		return `<p style="` + parts[1] + `"><ref onclick="emitEvent('book', ['` + bookJSString(bookName) + `', '` + bookJSString(names[0]) + `']); return false;">` + parts[2] + `</ref></p>`
	})
}

// linkHistoryContents opens a contents label in Edersheim's Old Testament
// history. The stored page kept the close tag after the address was removed,
// so "CHAPTER 1" and "TITLE PAGE" did not open the chapter.
func linkHistoryContents(bookPath string, rowID int, content string) string {
	if bookPath == "" || content == "" || !strings.Contains(strings.ToLower(content), "</a>") {
		return content
	}
	if !strings.Contains(strings.ToLower(chapterTitleFor(bookPath, rowID)), "contents") {
		return content
	}
	titles := bookChapterIDs(bookPath)
	if len(titles) == 0 {
		return content
	}
	bookName := strings.TrimSuffix(filepath.Base(bookPath), ".book")
	matches := historyContentsRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var b strings.Builder
	last := 0
	for _, span := range matches {
		start := span[0]
		if start > 0 && content[start-1] == '>' && (start == 1 || content[start-2] == '>' || isHistorySpace(content[start-2])) {
			start--
		}
		if start < last {
			continue
		}
		label := strings.Join(strings.Fields(content[span[2]:span[3]]), " ")
		chapter, ok := historyContentsChapter(label, titles, rowID)
		b.WriteString(content[last:start])
		if !ok {
			b.WriteString(content[start:span[1]])
			last = span[1]
			continue
		}
		b.WriteString(`<ref onclick="emitEvent('book', ['` + bookJSString(bookName) + `', '` + bookJSString(chapter) + `']); return false;">` + html.EscapeString(label) + `</ref>`)
		last = span[1]
	}
	b.WriteString(content[last:])
	return b.String()
}

func isHistorySpace(c byte) bool {
	return c == ' ' || c == '\n' || c == '\r' || c == '\t'
}

type workNumber struct {
	word string
	n    int
}

var (
	homilyTitleRe = regexp.MustCompile(`(?i)\b(homily|tractate|hymn|lecture|oration|sermon|epistle)\s+([ivxlcdm]+)(?:\s*(?:-|&)\s*([ivxlcdm]+))?`)
	homilyLineRe  = regexp.MustCompile(`(?is)<p(?: style="([^"]*)")?>(\s*(?:<[^>]+>\s*)*(Homily|Tractate|Hymn|Lecture|Oration|Sermon|Epistle)\s+([IVXLCDM]+)\.?(?:\s*</[^>]+>)*)\s*</p>`)
	homilyMu      sync.Mutex
	homilyByPath  = map[string]map[workNumber]string{}
)

// linkHomilyNumbers opens a contents line that is only a numbered work,
// such as "Homily XVIII" or "Tractate I". A range stored as XVII-XVIII
// or I-II opens that chapter. A number stored in two chapters stays text.
func linkHomilyNumbers(bookPath string, rowID int, content string) string {
	if bookPath == "" || content == "" || !numberedWorkLine(content) {
		return content
	}
	index := homilyTargets(bookPath)
	if len(index) == 0 {
		return content
	}
	current := chapterTitleFor(bookPath, rowID)
	bookName := strings.TrimSuffix(filepath.Base(bookPath), ".book")
	return homilyLineRe.ReplaceAllStringFunc(content, func(m string) string {
		parts := homilyLineRe.FindStringSubmatch(m)
		if len(parts) != 5 || strings.Contains(parts[2], "emitEvent") {
			return m
		}
		n := romanChapterNumber(parts[4])
		title := index[workNumber{strings.ToLower(parts[3]), n}]
		if title == "" || title == current {
			return m
		}
		open := "<p>"
		if parts[1] != "" {
			open = `<p style="` + parts[1] + `">`
		}
		return open + `<ref onclick="emitEvent('book', ['` + bookJSString(bookName) + `', '` + bookJSString(title) + `']); return false;">` + strings.TrimSpace(parts[2]) + `</ref></p>`
	})
}

func numberedWorkLine(content string) bool {
	low := strings.ToLower(content)
	for _, word := range []string{"homily", "tractate", "hymn", "lecture", "oration", "sermon", "epistle"} {
		if strings.Contains(low, word) {
			return true
		}
	}
	return false
}

func homilyTargets(bookPath string) map[workNumber]string {
	homilyMu.Lock()
	defer homilyMu.Unlock()
	if got, ok := homilyByPath[bookPath]; ok {
		return got
	}
	lists := map[workNumber]map[string]bool{}
	conn, err := OpenReadOnly(bookPath)
	if err != nil {
		homilyByPath[bookPath] = map[workNumber]string{}
		return homilyByPath[bookPath]
	}
	rows, err := conn.Query(`SELECT COALESCE(Chapter,'') FROM Reference`)
	if err != nil {
		homilyByPath[bookPath] = map[workNumber]string{}
		return homilyByPath[bookPath]
	}
	defer rows.Close()
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			continue
		}
		title = strings.TrimSpace(title)
		for _, match := range homilyTitleRe.FindAllStringSubmatch(title, -1) {
			start := romanChapterNumber(match[2])
			end := start
			if match[3] != "" {
				end = romanChapterNumber(match[3])
			}
			if start < 1 || end < start || end-start > 40 {
				continue
			}
			word := strings.ToLower(match[1])
			for n := start; n <= end; n++ {
				key := workNumber{word, n}
				if lists[key] == nil {
					lists[key] = map[string]bool{}
				}
				lists[key][title] = true
			}
		}
	}
	out := map[workNumber]string{}
	for key, titles := range lists {
		if len(titles) == 1 {
			for title := range titles {
				out[key] = title
			}
		}
	}
	homilyByPath[bookPath] = out
	return out
}

// exactChapterParaRe is a whole paragraph. Burton and Goodwin print a chapter
// title as that paragraph and store no address.
var exactChapterParaRe = regexp.MustCompile(`(?is)<p\b([^>]*)>(.*?)</p>`)

// linkExactChapterParagraphs opens a paragraph whose text is exactly one other
// chapter title. "00.01 Preface" opens that chapter. A title stored twice, such
// as Burton's result clauses, stays text.
func linkExactChapterParagraphs(bookPath string, rowID int, content string) string {
	if bookPath == "" || content == "" || !strings.Contains(strings.ToLower(content), "<p") {
		return content
	}
	titles := bookChapterIDs(bookPath)
	if len(titles) == 0 {
		return content
	}
	byPlain := map[string]string{}
	blocked := map[string]bool{}
	for title, ids := range titles {
		key := strings.Join(strings.Fields(title), " ")
		if len(ids) != 1 || ids[0] == rowID {
			blocked[key] = true
			continue
		}
		if prev, ok := byPlain[key]; ok && prev != title {
			blocked[key] = true
			continue
		}
		byPlain[key] = title
	}
	bookName := strings.TrimSuffix(filepath.Base(bookPath), ".book")
	return exactChapterParaRe.ReplaceAllStringFunc(content, func(m string) string {
		parts := exactChapterParaRe.FindStringSubmatch(m)
		if len(parts) != 3 || strings.Contains(parts[2], "emitEvent") || strings.Contains(strings.ToLower(parts[2]), "href=") {
			return m
		}
		plain := strings.Join(strings.Fields(htmlTagRe.ReplaceAllString(html.UnescapeString(parts[2]), " ")), " ")
		if len([]rune(plain)) < 6 || blocked[plain] {
			return m
		}
		title := byPlain[plain]
		if title == "" {
			return m
		}
		return `<p` + parts[1] + `><ref onclick="emitEvent('book', ['` + bookJSString(bookName) + `', '` + bookJSString(title) + `']); return false;">` + parts[2] + `</ref></p>`
	})
}

var (
	burtonSectionHeadRe     = regexp.MustCompile(`(?i)<span style="([^"]*color:#(?:990000|fca5a5);font-weight:bold;)">(\d+)</span>`)
	burtonSectionCiteRe     = regexp.MustCompile(`(?i)<blu><b>(\d+)(?:-(\d+))?</b></blu>`)
	burtonSectionSpanCiteRe = regexp.MustCompile(`(?i)<span style="([^"]*color:#(?:2e78c2|93c5fd);font-weight:bold;)">(\d+)(?:-(\d+))?</span>`)
	burtonSectionMu         sync.Mutex
	burtonSectionByPath     = map[string]map[int]string{}
)

// linkBurtonSections opens a blue section number in Burton's grammar.
// The number 23 is the Imperfect section, so it opens that chapter. A number
// in the open chapter scrolls to the heading. A number with no heading stays text.
func linkBurtonSections(bookPath string, rowID int, content string) string {
	low := strings.ToLower(content)
	if bookPath == "" || content == "" || (!strings.Contains(low, "#990000") && !strings.Contains(low, "#fca5a5") && !strings.Contains(low, "#2e78c2") && !strings.Contains(low, "#93c5fd") && !strings.Contains(low, "<blu>")) {
		return content
	}
	index := burtonSections(bookPath)
	if len(index) == 0 {
		return content
	}
	current := chapterTitleFor(bookPath, rowID)
	bookName := strings.TrimSuffix(filepath.Base(bookPath), ".book")
	if strings.Contains(low, "#990000") || strings.Contains(low, "#fca5a5") {
		content = burtonSectionHeadRe.ReplaceAllString(content, `<span id="bm-pg-$2" style="$1">$2</span>`)
	}
	content = linkBurtonSectionCites(content, burtonSectionCiteRe, index, current, bookName)
	if strings.Contains(low, "#2e78c2") || strings.Contains(low, "#93c5fd") {
		content = burtonSectionSpanCiteRe.ReplaceAllStringFunc(content, func(m string) string {
			parts := burtonSectionSpanCiteRe.FindStringSubmatch(m)
			if len(parts) != 4 {
				return m
			}
			start, _ := strconv.Atoi(parts[2])
			end := start
			if parts[3] != "" {
				end, _ = strconv.Atoi(parts[3])
			}
			return burtonSectionLink(m, index, current, bookName, start, end)
		})
	}
	return content
}

func linkBurtonSectionCites(content string, re *regexp.Regexp, index map[int]string, current, bookName string) string {
	if !strings.Contains(strings.ToLower(content), "<blu>") {
		return content
	}
	return re.ReplaceAllStringFunc(content, func(m string) string {
		parts := re.FindStringSubmatch(m)
		if len(parts) != 3 {
			return m
		}
		start, _ := strconv.Atoi(parts[1])
		end := start
		if parts[2] != "" {
			end, _ = strconv.Atoi(parts[2])
		}
		return burtonSectionLink(m, index, current, bookName, start, end)
	})
}

func burtonSectionLink(m string, index map[int]string, current, bookName string, start, end int) string {
	chapter, anchor, ok := burtonSectionTarget(index, start, end)
	if !ok {
		return m
	}
	if chapter == current {
		return `<ref onclick="emitEvent('page', ['bm-pg-` + strconv.Itoa(anchor) + `']); return false;">` + m + `</ref>`
	}
	return `<ref onclick="emitEvent('book', ['` + bookJSString(bookName) + `', '` + bookJSString(chapter) + `']); return false;">` + m + `</ref>`
}

func burtonSections(bookPath string) map[int]string {
	burtonSectionMu.Lock()
	defer burtonSectionMu.Unlock()
	if got, ok := burtonSectionByPath[bookPath]; ok {
		return got
	}
	out := map[int]string{}
	blocked := map[int]bool{}
	conn, err := OpenReadOnly(bookPath)
	if err != nil {
		burtonSectionByPath[bookPath] = out
		return out
	}
	rows, err := conn.Query(`SELECT COALESCE(Chapter,''), COALESCE(Content,'') FROM Reference`)
	if err != nil {
		burtonSectionByPath[bookPath] = out
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var title, body string
		if err := rows.Scan(&title, &body); err != nil {
			continue
		}
		title = strings.TrimSpace(title)
		for _, match := range burtonSectionHeadRe.FindAllStringSubmatch(body, -1) {
			n, _ := strconv.Atoi(match[2])
			if n <= 0 || blocked[n] {
				continue
			}
			if prev, ok := out[n]; ok && prev != title {
				blocked[n] = true
				delete(out, n)
				continue
			}
			out[n] = title
		}
	}
	burtonSectionByPath[bookPath] = out
	return out
}

var (
	goodwinSectionHeadRe = regexp.MustCompile(`(?is)\[\*\](?:\s|<[^>]+>)*(\d+)\.`)
	goodwinSectionCiteRe = regexp.MustCompile(`(?i)\b(?:see|cf\.)\s+(\d{1,3})\b`)
	goodwinSectionMu     sync.Mutex
	goodwinSectionByPath = map[string]map[int]string{}
)

// linkGoodwinSections opens "see 243" in Goodwin's grammar. Section 243 is the
// potential optative, so the reference opens that chapter. A section in the
// open chapter scrolls to its heading. A number with no heading stays text.
func linkGoodwinSections(bookPath string, rowID int, content string) string {
	if bookPath == "" || content == "" || !strings.Contains(content, "[*]") && !goodwinSectionCiteRe.MatchString(content) {
		return content
	}
	index := goodwinSections(bookPath)
	if len(index) == 0 {
		return content
	}
	current := chapterTitleFor(bookPath, rowID)
	bookName := strings.TrimSuffix(filepath.Base(bookPath), ".book")
	if strings.Contains(content, "[*]") {
		content = goodwinSectionHeadRe.ReplaceAllStringFunc(content, func(m string) string {
			parts := goodwinSectionHeadRe.FindStringSubmatch(m)
			if len(parts) != 2 {
				return m
			}
			n, _ := strconv.Atoi(parts[1])
			if index[n] != current {
				return m
			}
			return `<span id="bm-pg-` + parts[1] + `"></span>` + m
		})
	}
	return goodwinSectionCiteRe.ReplaceAllStringFunc(content, func(m string) string {
		parts := goodwinSectionCiteRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		n, _ := strconv.Atoi(parts[1])
		chapter := index[n]
		if chapter == "" {
			return m
		}
		if chapter == current {
			return `<ref onclick="emitEvent('page', ['bm-pg-` + parts[1] + `']); return false;">` + m + `</ref>`
		}
		return `<ref onclick="emitEvent('book', ['` + bookJSString(bookName) + `', '` + bookJSString(chapter) + `']); return false;">` + m + `</ref>`
	})
}

func goodwinSections(bookPath string) map[int]string {
	goodwinSectionMu.Lock()
	defer goodwinSectionMu.Unlock()
	if got, ok := goodwinSectionByPath[bookPath]; ok {
		return got
	}
	out := map[int]string{}
	blocked := map[int]bool{}
	conn, err := OpenReadOnly(bookPath)
	if err != nil {
		goodwinSectionByPath[bookPath] = out
		return out
	}
	rows, err := conn.Query(`SELECT COALESCE(Chapter,''), COALESCE(Content,'') FROM Reference`)
	if err != nil {
		goodwinSectionByPath[bookPath] = out
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var title, body string
		if err := rows.Scan(&title, &body); err != nil {
			continue
		}
		title = strings.TrimSpace(title)
		for _, match := range goodwinSectionHeadRe.FindAllStringSubmatch(body, -1) {
			n, _ := strconv.Atoi(match[1])
			if n <= 0 || blocked[n] {
				continue
			}
			if prev, ok := out[n]; ok && prev != title {
				blocked[n] = true
				delete(out, n)
				continue
			}
			out[n] = title
		}
	}
	goodwinSectionByPath[bookPath] = out
	return out
}

func burtonSectionTarget(index map[int]string, start, end int) (string, int, bool) {
	if start <= 0 || end < start || end-start > 80 {
		return "", 0, false
	}
	chapter := ""
	anchor := 0
	for n := start; n <= end; n++ {
		title, ok := index[n]
		if !ok {
			continue
		}
		if chapter == "" {
			chapter = title
			anchor = n
			continue
		}
		if title != chapter {
			return "", 0, false
		}
	}
	if chapter == "" {
		return "", 0, false
	}
	return chapter, anchor, true
}

// linkIndentedContents opens a contents line in the Ante-Nicene and Nicene
// volumes when the chapter title ends with that name. "Epistle to Diognetus"
// opens that epistle. "Martyrdom" names more than one chapter, so it stays text.
// A later volume titled "Nicene Fathers Vol IX" uses the same contents lines.
// An italic work title is included. "I. On the Pallium" opens the one chapter
// that ends with those words. A title that names two chapters stays text.
func linkIndentedContents(bookPath string, rowID int, content string) string {
	if bookPath == "" || content == "" || !strings.Contains(content, "margin-left:") {
		return content
	}
	title := strings.ToLower(chapterTitleFor(bookPath, rowID))
	if strings.Contains(title, "table of contents") || !contentsPageTitleRe.MatchString(title) {
		return content
	}
	titles := bookChapterIDs(bookPath)
	if len(titles) == 0 {
		return content
	}
	prepared := make([]titledTokens, 0, len(titles))
	for name, ids := range titles {
		if len(ids) == 1 && ids[0] == rowID {
			continue
		}
		prepared = append(prepared, titledTokens{title: name, tokens: contentsTitleTokens(name)})
	}
	bookName := strings.TrimSuffix(filepath.Base(bookPath), ".book")
	return indentedContentsRe.ReplaceAllStringFunc(content, func(m string) string {
		parts := indentedContentsRe.FindStringSubmatch(m)
		if len(parts) != 3 || strings.Contains(parts[2], "emitEvent") {
			return m
		}
		needle := contentsTokens(parts[2])
		exactWord := strings.Contains(parts[1], "italic") || strings.HasPrefix(parts[1], "text-align:center")
		exactTitle := strings.Contains(parts[1], "font-size:")
		hit, ambiguous := indentedContentsChapter(prepared, titles, needle, exactWord, exactTitle)
		tried := needle
		if hit == "" && !ambiguous && len(tried) >= 3 && romanChapterNumber(tried[0]) > 0 {
			tried = tried[1:]
			hit, ambiguous = indentedContentsChapter(prepared, titles, tried, exactWord, exactTitle)
		}
		// "The Second Apology" is the chapter that ends with "Second Apology".
		// A heading that still names two chapters stays text.
		if hit == "" && !ambiguous && len(tried) >= 3 && (tried[0] == "a" || tried[0] == "an" || tried[0] == "the") {
			hit, _ = indentedContentsChapter(prepared, titles, tried[1:], exactWord, exactTitle)
		}
		if hit == "" {
			return m
		}
		return `<p style="` + parts[1] + `"><ref onclick="emitEvent('book', ['` + bookJSString(bookName) + `', '` + bookJSString(hit) + `']); return false;">` + parts[2] + `</ref></p>`
	})
}

// indentedContentsChapter returns the one chapter whose title ends with needle.
// An italic or centered one-word line must be the whole title, so "Ambrose"
// does not open a longer chapter that merely ends with that word. ambiguous
// is true when more than one chapter matches.
func indentedContentsChapter(prepared []titledTokens, titles map[string][]int, needle []string, exactWord, exactTitle bool) (string, bool) {
	if len(needle) == 0 || (len(needle) == 1 && len([]rune(needle[0])) < 5) {
		return "", false
	}
	hit := ""
	for _, item := range prepared {
		if exactTitle && len(item.tokens) != len(needle) {
			continue
		}
		if exactWord && len(needle) == 1 && len(item.tokens) != 1 {
			continue
		}
		if !tokensSuffix(item.tokens, needle) {
			continue
		}
		if hit != "" || len(titles[item.title]) != 1 {
			return "", true
		}
		hit = item.title
	}
	return hit, false
}

type titledTokens struct {
	title  string
	tokens []string
}

func contentsTitleTokens(title string) []string {
	title = contentsDottedIndexRe.ReplaceAllString(title, "")
	title = contentsDashIndexRe.ReplaceAllString(title, "")
	title = libraryLeadNumRe.ReplaceAllString(title, "")
	title = contentsVolRe.ReplaceAllString(title, "")
	return contentsTokens(title)
}

func contentsTokens(s string) []string {
	s = html.UnescapeString(s)
	s = htmlTagRe.ReplaceAllString(s, " ")
	var out []string
	var b strings.Builder
	flush := func() {
		if b.Len() == 0 {
			return
		}
		out = append(out, b.String())
		b.Reset()
	}
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			continue
		}
		flush()
	}
	flush()
	return out
}

func tokensSuffix(hay, needle []string) bool {
	if len(needle) == 0 || len(needle) > len(hay) {
		return false
	}
	off := len(hay) - len(needle)
	for i := range needle {
		if hay[off+i] != needle[i] {
			return false
		}
	}
	return true
}

func historyContentsChapter(label string, titles map[string][]int, rowID int) (string, bool) {
	want := ""
	switch strings.ToUpper(label) {
	case "TITLE PAGE":
		want = "title"
	case "PREFACE":
		want = "preface"
	case "DATES OF EVENTS":
		want = "dates"
	case "INTRODUCTION":
		want = "introduction"
	default:
		number := historyChapterWordRe.FindStringSubmatch(label)
		if number == nil {
			return "", false
		}
		want = "chapter" + number[1]
	}
	hit := ""
	for name := range titles {
		tail := strings.TrimSpace(historyIndexRe.ReplaceAllString(name, ""))
		if !strings.EqualFold(tail, want) {
			continue
		}
		if hit != "" || len(titles[name]) != 1 || titles[name][0] == rowID {
			return "", false
		}
		hit = name
	}
	return hit, hit != ""
}

func libraryTitleKey(s string) string {
	s = html.UnescapeString(s)
	s = htmlTagRe.ReplaceAllString(s, "")
	s = strings.TrimSpace(libraryVolRe.ReplaceAllString(libraryLeadNumRe.ReplaceAllString(s, ""), ""))
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			space = false
			b.WriteRune(r)
			continue
		}
		space = true
	}
	return b.String()
}

func contentsChapterLink(book, chapter, label string) string {
	return `<span style="font-weight:bold;"><ref onclick="emitEvent('book', ['` + bookJSString(book) + `', '` + bookJSString(chapter) + `']); return false;">` + label + `</ref></span>`
}

func chapterTitleFor(bookPath string, rowID int) string {
	conn, err := OpenReadOnly(bookPath)
	if err != nil {
		return ""
	}
	var title string
	if err := conn.QueryRow("SELECT COALESCE(Chapter,'') FROM Reference WHERE rowid=? LIMIT 1", rowID).Scan(&title); err != nil {
		return ""
	}
	return strings.TrimSpace(title)
}

func namedChapterHashMatches(content string) [][]int {
	single := namedChapterHashSingle.FindAllStringSubmatchIndex(content, -1)
	double := namedChapterHashDouble.FindAllStringSubmatchIndex(content, -1)
	if len(double) == 0 {
		return single
	}
	if len(single) == 0 {
		return double
	}
	matches := append(single, double...)
	sort.Slice(matches, func(i, j int) bool { return matches[i][0] < matches[j][0] })
	return matches
}

func chapterHashLabel(raw string) string {
	label := strings.TrimSpace(html.UnescapeString(raw))
	if len(label) >= 3 && label[1] == ' ' && label[0] >= 'a' && label[0] <= 'z' {
		label = strings.TrimSpace(label[2:])
	}
	for _, r := range label {
		if unicode.IsLetter(r) {
			return label
		}
	}
	return ""
}

func bookChapterIDs(bookPath string) map[string][]int {
	conn, err := OpenReadOnly(bookPath)
	if err != nil {
		return nil
	}
	rows, err := conn.Query("SELECT rowid, Chapter FROM Reference")
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := map[string][]int{}
	for rows.Next() {
		var id int
		var title string
		if err := rows.Scan(&id, &title); err != nil {
			continue
		}
		title = strings.TrimSpace(title)
		if title == "" {
			continue
		}
		out[title] = append(out[title], id)
	}
	return out
}

func loadBookPages(bookPath string) []bookPage {
	conn, err := OpenReadOnly(bookPath)
	if err != nil {
		return nil
	}
	rows, err := conn.Query("SELECT rowid, Chapter, Content FROM Reference")
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []bookPage
	for rows.Next() {
		var page bookPage
		if err := rows.Scan(&page.id, &page.title, &page.content); err != nil {
			continue
		}
		out = append(out, page)
	}
	return out
}

var (
	templePassageRe  = regexp.MustCompile(`(?is)<a\b[^>]*\bhref=["'][^"']*bible\.htm\?passage=([^"'&#]+)["'][^>]*>(.*?)</a>`)
	templeRedirectRe = regexp.MustCompile(`(?is)<a\b[^>]*\bhref=["'][^"']*redirect\.htm\?url=([^"']+)["'][^>]*>(.*?)</a>`)
)

// rewriteTempleLinks opens a tabernacle passage such as John 20:28, and a note
// that points at a real web page. A relative page that was not shipped is left
// as its words.
func rewriteTempleLinks(s string) string {
	low := strings.ToLower(s)
	if !strings.Contains(low, "bible.htm?passage=") && !strings.Contains(low, "redirect.htm?url=") {
		return s
	}
	p := parser.NewVerseParser("eng")
	if strings.Contains(low, "bible.htm?passage=") {
		s = templePassageRe.ReplaceAllStringFunc(s, func(m string) string {
			parts := templePassageRe.FindStringSubmatch(m)
			if len(parts) != 3 {
				return m
			}
			raw := strings.ReplaceAll(parts[1], "+", " ")
			if decoded, err := url.QueryUnescape(raw); err == nil {
				raw = decoded
			}
			raw = strings.TrimSpace(raw)
			b, c, v, ok := bibleTitleTarget(p, raw)
			if !ok && !strings.Contains(raw, ":") {
				b, c, v, ok = bibleTitleTarget(p, raw+":1")
			}
			if !ok {
				return m
			}
			return fmt.Sprintf(`<a href="#" onclick="emitEvent('bcv', [%d,%d,%d]); return false;">%s</a>`, b, c, v, parts[2])
		})
	}
	if strings.Contains(strings.ToLower(s), "redirect.htm?url=") {
		s = templeRedirectRe.ReplaceAllStringFunc(s, func(m string) string {
			parts := templeRedirectRe.FindStringSubmatch(m)
			if len(parts) != 3 {
				return m
			}
			target := html.UnescapeString(parts[1])
			if cut := strings.IndexAny(target, "&#"); cut >= 0 {
				target = target[:cut]
			}
			if decoded, err := url.QueryUnescape(target); err == nil {
				target = decoded
			}
			target = strings.TrimSpace(target)
			if !bookExternalURL(target) {
				return parts[2]
			}
			return `<a href="#" onclick="emitEvent('website', ['` + bookJSString(target) + `']); return false;">` + parts[2] + `</a>`
		})
	}
	return s
}

// rewriteBookExternalLinks opens a real web address in the browser. A sentence
// that was stored as an address, such as "on. is", is left as text so the book
// stays on screen.
func rewriteBookExternalLinks(s string) string {
	lower := strings.ToLower(s)
	if !strings.Contains(lower, "http://") && !strings.Contains(lower, "https://") && !strings.Contains(lower, "www.") && !strings.Contains(lower, ".com") && !strings.Contains(lower, ".org") && !strings.Contains(lower, ".net") && !strings.Contains(lower, ".edu") {
		return s
	}
	return bookHTTPOpenRe.ReplaceAllStringFunc(s, func(tag string) string {
		if strings.Contains(tag, "emitEvent") {
			return tag
		}
		at := strings.Index(strings.ToLower(tag), "href")
		if at < 0 {
			return tag
		}
		rest := tag[at+4:]
		i := 0
		for i < len(rest) && (rest[i] == ' ' || rest[i] == '\t' || rest[i] == '=' || rest[i] == '\n' || rest[i] == '\r') {
			i++
		}
		if i >= len(rest) || (rest[i] != '\'' && rest[i] != '"') {
			return tag
		}
		q := rest[i]
		end := strings.IndexByte(rest[i+1:], q)
		if end < 0 {
			return tag
		}
		raw := rest[i+1 : i+1+end]
		before := tag[:at]
		after := rest[i+1+end+1:]
		target := html.UnescapeString(strings.TrimSpace(raw))
		if !strings.Contains(target, "://") && bareHostRe.MatchString(target) {
			target = "https://" + target
		}
		if !bookExternalURL(target) {
			return before + after
		}
		return before + `href="#" onclick="emitEvent('website', ['` + bookJSString(target) + `']); return false;"` + after
	})
}

func bookExternalURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "" || strings.Contains(host, " ") {
		return false
	}
	if strings.HasPrefix(host, "www.") {
		return true
	}
	parts := strings.Split(host, ".")
	if len(parts) < 2 {
		return false
	}
	tld := parts[len(parts)-1]
	if len(tld) < 3 || len(tld) > 24 {
		return false
	}
	for _, label := range parts {
		if label == "" || len(label) > 63 {
			return false
		}
	}
	return true
}

func bookJSString(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `'`, `\'`)
	return html.EscapeString(s)
}

var (
	nutshellSectionHeadRe = regexp.MustCompile(`(?i)<b>\s*(?:&sect;|§)\s*(\d+)\.`)
	nutshellFileSectionRe = regexp.MustCompile(`(?i)<a\b[^>]*\bhref=["']file://[^"']*["'][^>]*>\s*(?:&sect;|§)\s*(\d+)\s*</a>`)
	fileURLLinkRe         = regexp.MustCompile(`(?i)<a\b[^>]*\bhref=["']file://[^"']*["'][^>]*>([^<]*)</a>`)
	brokenExportLinkRe    = regexp.MustCompile(`(?is)<a\b[^>]*\bhref=['"]r<p%3E[^'"]*['"][^>]*>(.*?)</a>`)
	brokenExportNoteRe    = regexp.MustCompile(`(?i)EndNote_Auto\.(\d+)([ab])`)
	bareHostRe            = regexp.MustCompile(`(?i)^(?:www\.)?[a-z0-9][a-z0-9.-]*\.(?:com|org|net|edu)$`)
	exportSlashRe         = regexp.MustCompile("^[\\\\/\\s]+$")
	pathOnlyLinkRe        = regexp.MustCompile(`(?i)<a\b[^>]*\bhref=["'][^"']*["'][^>]*>\s*(?:(?:\.\./|[\w.-]+/)*)[\w.-]+\.html?\s*</a>`)
	nutshellSectionMu     sync.Mutex
	nutshellSectionByPath = map[string]map[int]string{}
)

// linkNutshellSections opens § 61 in Strong's Greek in a Nutshell on the lesson
// that defines it. The stored address is a Windows file that is not on this machine.
func linkNutshellSections(bookPath string, rowID int, content string) string {
	if bookPath == "" || content == "" {
		return content
	}
	if strings.Contains(content, "<b>") {
		content = nutshellSectionHeadRe.ReplaceAllString(content, `<b id="bm-sec-$1">&sect; $1.`)
	}
	if !strings.Contains(strings.ToLower(content), "file://") {
		return content
	}
	index := nutshellSections(bookPath)
	if len(index) == 0 {
		return content
	}
	current := chapterTitleFor(bookPath, rowID)
	bookName := strings.TrimSuffix(filepath.Base(bookPath), ".book")
	return nutshellFileSectionRe.ReplaceAllStringFunc(content, func(m string) string {
		parts := nutshellFileSectionRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		n, _ := strconv.Atoi(parts[1])
		title := index[n]
		if title == "" {
			return m
		}
		label := "&sect; " + parts[1]
		if title == current {
			return `<a href="#bm-sec-` + parts[1] + `">` + label + `</a>`
		}
		return `<ref onclick="emitEvent('book', ['` + bookJSString(bookName) + `', '` + bookJSString(title) + `']); return false;">` + label + `</ref>`
	})
}

func nutshellSections(bookPath string) map[int]string {
	nutshellSectionMu.Lock()
	defer nutshellSectionMu.Unlock()
	if got, ok := nutshellSectionByPath[bookPath]; ok {
		return got
	}
	out := map[int]string{}
	conn, err := OpenReadOnly(bookPath)
	if err != nil {
		nutshellSectionByPath[bookPath] = out
		return out
	}
	rows, err := conn.Query(`SELECT COALESCE(Chapter,''), COALESCE(Content,'') FROM Reference ORDER BY rowid`)
	if err != nil {
		nutshellSectionByPath[bookPath] = out
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var title, body string
		if err := rows.Scan(&title, &body); err != nil {
			continue
		}
		title = strings.TrimSpace(title)
		for _, match := range nutshellSectionHeadRe.FindAllStringSubmatch(body, -1) {
			n, _ := strconv.Atoi(match[1])
			if n > 0 && title != "" && out[n] == "" {
				out[n] = title
			}
		}
	}
	nutshellSectionByPath[bookPath] = out
	return out
}

// dropPathOnlyLinks removes a link whose label is only a missing filename,
// such as the Talmud header that repeats ../../index.htm.
func dropPathOnlyLinks(s string) string {
	if !strings.Contains(strings.ToLower(s), ".htm") {
		return s
	}
	return pathOnlyLinkRe.ReplaceAllString(s, "")
}

// marvelFileRe matches a map or chart stored as openMarvelFile('books/...jpg').
var marvelFileRe = regexp.MustCompile(`(?i)<ref\b[^>]*onclick="openMarvelFile\('books/([^']+)'\)"[^>]*>(.*?)</ref>`)

// rewriteMarvelFiles shows a map that was only a file name. The satellite map
// of The Land and the Bible, and a high-quality timeline, are pictures.
func rewriteMarvelFiles(s string) string {
	if !strings.Contains(s, "openMarvelFile") {
		return s
	}
	return marvelFileRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := marvelFileRe.FindStringSubmatch(m)
		if len(parts) != 3 || !safeBookMedia(parts[1]) {
			return m
		}
		label := strings.TrimSpace(htmlTagRe.ReplaceAllString(parts[2], ""))
		return `<img style="display:block; max-width:100%;" src="` + bookMediaSrc(parts[1]) + `" alt="` + html.EscapeString(label) + `">`
	})
}

// marvelPrefix keeps a map that was written before the HTML document.
func marvelPrefix(content string) string {
	if !strings.Contains(content, "openMarvelFile") {
		return ""
	}
	low := strings.ToLower(content)
	cut := len(content)
	for _, mark := range []string{"<!doctype", "<html"} {
		if i := strings.Index(low, mark); i >= 0 && i < cut {
			cut = i
		}
	}
	if cut <= 0 || cut >= len(content) || !strings.Contains(content[:cut], "openMarvelFile") {
		return ""
	}
	return content[:cut]
}

func safeBookMedia(rel string) bool {
	if rel == "" || strings.Contains(rel, "..") || strings.Contains(rel, "\\") || strings.HasPrefix(rel, "/") {
		return false
	}
	return true
}

func bookMediaSrc(rel string) string {
	parts := strings.Split(rel, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return "/bookmedia/" + strings.Join(parts, "/")
}

// bibleTitleRe matches a passage stored as document.title="BIBLE:::Genesis 1-2".
// The letters immediately before the tag are the start of a name that was cut,
// as in Gene + sis 47:13-26.
var bibleTitleRe = regexp.MustCompile(`(?is)([A-Za-z]{0,14})(<(?:a|ref)\b[^>]*document\.title="BIBLE:::([^"]+)"[^>]*>)(.*?)</(?:a|ref)>`)

func rewriteBibleTitleLinks(s string) string {
	if !strings.Contains(s, "BIBLE:::") {
		return s
	}
	matches := bibleTitleRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	p := parser.NewVerseParser("eng")
	var b strings.Builder
	last := 0
	prevBook, prevStart := "", ""
	for _, m := range matches {
		if m[0] < last || len(m) < 10 {
			continue
		}
		prefix := s[m[2]:m[3]]
		open := s[m[4]:m[5]]
		rawRef := s[m[6]:m[7]]
		ref := strings.TrimSpace(strings.TrimLeft(rawRef, ">"))
		inner := s[m[8]:m[9]]
		noteStoryRange(ref, &prevBook, &prevStart)
		target := storyChapterAddress(ref, inner, prevBook, prevStart)
		joined := false
		if _, _, _, ok := bibleTitleTarget(p, target); !ok {
			if combined := combineSplitBook(prefix, ref); combined != "" {
				if book, _, _, ok := bibleTitleTarget(p, combined); ok && bookNameContinues(book, prefix, ref) {
					target = combined
					joined = true
				}
			}
		}
		book, chapter, verse, ok := bibleTitleTarget(p, target)
		b.WriteString(s[last:m[0]])
		if !ok {
			b.WriteString(s[m[0]:m[1]])
		} else if joined {
			b.WriteString(fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s%s</ref>`, book, chapter, verse, prefix, inner))
		} else {
			open = strings.Replace(open, `document.title="BIBLE:::`+rawRef+`"`, fmt.Sprintf(`bcv(%d,%d,%d)`, book, chapter, verse), 1)
			b.WriteString(prefix + open + inner + `</` + closeOf(open) + `>`)
		}
		last = m[1]
	}
	b.WriteString(s[last:])
	return b.String()
}

func closeOf(open string) string {
	if strings.HasPrefix(strings.ToLower(open), "<ref") {
		return "ref"
	}
	return "a"
}

func combineSplitBook(prefix, ref string) string {
	if prefix == "" || ref == "" {
		return ""
	}
	i := 0
	for i < len(ref) && isASCIILetter(ref[i]) {
		i++
	}
	if i < 2 {
		return ""
	}
	return prefix + ref
}

func bookNameContinues(book int, prefix, ref string) bool {
	name := parser.GetBookName(book, "eng", true)
	i := 0
	for i < len(ref) && isASCIILetter(ref[i]) {
		i++
	}
	if i == 0 || name == "" {
		return false
	}
	return strings.EqualFold(name, prefix+ref[:i])
}

func bibleTitleTarget(p *parser.VerseParser, text string) (int, int, int, bool) {
	refs := p.ExtractAllReferences(text, false)
	if len(refs) == 0 || refs[0].Book <= 0 || refs[0].Chapter <= 0 {
		return 0, 0, 0, false
	}
	verse := refs[0].Verse
	if verse < 1 {
		verse = 1
	}
	if !verseInBook(refs[0].Book, refs[0].Chapter, verse) {
		return 0, 0, 0, false
	}
	return refs[0].Book, refs[0].Chapter, verse, true
}

func isASCIILetter(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}

// storySourceRe matches an Open Bible Stories source such as b1 Samuel 10.
// The leading b marks a Bible passage. A later range keeps the book in the address.
var storySourceRe = regexp.MustCompile(`(?is)<a\b[^>]*\bhref=['"]b([^'"]{2,80})['"][^>]*>(.*?)</a>`)

// storyPlainRangeRe matches a chapter range such as Judges 1-3.
var storyPlainRangeRe = regexp.MustCompile(`^(.+?)\s+(\d{1,3})-(\d{1,3})$`)

// storyVerseAddressRe matches a verse address such as Judges 1:6-8.
var storyVerseAddressRe = regexp.MustCompile(`^(.+?)\s+(\d{1,3}):(\d{1,3})(?:-(\d{1,3}))?$`)

// storyBareLabelRe matches a continuation label such as 6-8 or 20.
var storyBareLabelRe = regexp.MustCompile(`^(\d{1,3})(?:-(\d{1,3}))?$`)

var storyBookNameRe = regexp.MustCompile(`^(.+?)\s+\d{1,3}(?:\s*-\s*\d{1,3})?$`)

func storyBookName(ref string) string {
	ref = strings.TrimSpace(ref)
	if i := strings.Index(ref, ":"); i >= 0 {
		ref = strings.TrimSpace(ref[:i])
	}
	if m := storyBookNameRe.FindStringSubmatch(ref); m != nil {
		return m[1]
	}
	return ""
}

func storyLabelText(label string) string {
	var b strings.Builder
	for i := 0; i < len(label); {
		if label[i] == '<' {
			if j := strings.IndexByte(label[i:], '>'); j >= 0 {
				i += j + 1
				continue
			}
		}
		b.WriteByte(label[i])
		i++
	}
	return strings.TrimSpace(b.String())
}

func noteStoryRange(ref string, prevBook, prevStart *string) {
	ref = strings.TrimSpace(ref)
	if m := storyPlainRangeRe.FindStringSubmatch(ref); m != nil && !strings.Contains(ref, ":") {
		*prevBook, *prevStart = m[1], m[2]
		return
	}
	if !strings.EqualFold(storyBookName(ref), *prevBook) {
		*prevBook, *prevStart = "", ""
	}
}

// storyChapterAddress reads a continuation of a chapter range.
// Judges 1-3 followed by Judges 1:6-8, labeled 6-8, is Judges 6.
// Numbers 10-14 followed by Numbers 10:20, labeled 20, is Numbers 20.
// A number that is not a verse of the stated chapter is itself the chapter.
// Isaiah 35:53, labeled 53, is Isaiah 53.
func storyChapterAddress(ref, label, prevBook, prevStart string) string {
	ref = strings.TrimSpace(ref)
	if next := storyRangeContinuation(ref, label, prevBook, prevStart); next != ref {
		return next
	}
	return storyImpossibleChapter(ref, label)
}

func storyRangeContinuation(ref, label, prevBook, prevStart string) string {
	lm := storyBareLabelRe.FindStringSubmatch(storyLabelText(label))
	rm := storyVerseAddressRe.FindStringSubmatch(ref)
	if lm == nil || rm == nil || prevBook == "" || prevStart == "" {
		return ref
	}
	if !strings.EqualFold(rm[1], prevBook) || rm[2] != prevStart || lm[1] != rm[3] {
		return ref
	}
	if lm[2] != "" && lm[2] != rm[4] {
		return ref
	}
	if lm[2] == "" {
		return rm[1] + " " + lm[1]
	}
	return rm[1] + " " + lm[1] + "-" + lm[2]
}

func storyImpossibleChapter(ref, label string) string {
	lm := storyBareLabelRe.FindStringSubmatch(storyLabelText(label))
	rm := storyVerseAddressRe.FindStringSubmatch(ref)
	if lm == nil || rm == nil || lm[1] != rm[3] {
		return ref
	}
	if lm[2] != "" && lm[2] != rm[4] {
		return ref
	}
	book, ok := parser.LookupBook(rm[1])
	if !ok {
		return ref
	}
	chapter, _ := strconv.Atoi(rm[2])
	verse, _ := strconv.Atoi(rm[3])
	if max := parser.GetVersesCount(book, chapter); max < 1 || verse <= max {
		return ref
	}
	want, _ := strconv.Atoi(lm[1])
	if parser.GetVersesCount(book, want) < 1 {
		return ref
	}
	if lm[2] == "" {
		return rm[1] + " " + lm[1]
	}
	return rm[1] + " " + lm[1] + "-" + lm[2]
}

func rewriteStorySourceLinks(s string) string {
	if !strings.Contains(s, `href='b`) && !strings.Contains(s, `href="b`) {
		return s
	}
	matches := storySourceRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	p := parser.NewVerseParser("eng")
	var b strings.Builder
	last := 0
	prevBook, prevStart := "", ""
	for _, m := range matches {
		if m[0] < last || len(m) < 6 {
			continue
		}
		ref := strings.TrimSpace(html.UnescapeString(s[m[2]:m[3]]))
		label := s[m[4]:m[5]]
		noteStoryRange(ref, &prevBook, &prevStart)
		ref = storyChapterAddress(ref, html.UnescapeString(label), prevBook, prevStart)
		book, chapter, verse, ok := bibleTitleTarget(p, ref)
		b.WriteString(s[last:m[0]])
		if !ok {
			b.WriteString(s[m[0]:m[1]])
		} else {
			b.WriteString(fmt.Sprintf(`<a onclick="bcv(%d,%d,%d)">%s</a>`, book, chapter, verse, label))
		}
		last = m[1]
	}
	b.WriteString(s[last:])
	return b.String()
}

// refSchemeRe matches a ministry outline citation such as ref:Mat.3.1-12.
var refSchemeRe = regexp.MustCompile(`(?is)<a\b[^>]*\bhref=['"]ref:([A-Za-z0-9]+)\.(\d+)\.(\d+)[^'"]*['"][^>]*>(.*?)</a>`)

// rewriteRefSchemeLinks opens Matthew 3:1-12, stored as ref:Mat.3.1-12, on that verse.
// A range that crosses a chapter, such as John 7:53-8:11, opens at the first verse.
func rewriteRefSchemeLinks(s string) string {
	lower := strings.ToLower(s)
	if !strings.Contains(lower, `href="ref:`) && !strings.Contains(lower, `href='ref:`) {
		return s
	}
	p := parser.NewVerseParser("eng")
	return refSchemeRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := refSchemeRe.FindStringSubmatch(m)
		if len(parts) != 5 {
			return m
		}
		label := parts[4]
		plain := strings.TrimSpace(htmlTagRe.ReplaceAllString(label, ""))
		book, chapter, verse := 0, 0, 0
		if refs := p.ExtractAllReferences(plain, false); len(refs) > 0 && refs[0].Book > 0 && refs[0].Chapter > 0 {
			book = refs[0].Book
			chapter = refs[0].Chapter
			verse = refs[0].Verse
		}
		if book <= 0 {
			if id, ok := parser.LookupBook(parts[1]); ok {
				book = id
			}
			chapter, _ = strconv.Atoi(parts[2])
			verse, _ = strconv.Atoi(parts[3])
		}
		if verse < 1 {
			verse = 1
		}
		if book <= 0 || chapter <= 0 || !verseInBook(book, chapter, verse) {
			return plain
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, label)
	})
}

// repairBrokenExportLinks removes an e-Sword export anchor whose address is a
// broken paragraph. A Talmud page number stored as backslashes disappears, so
// the sentence reads straight through. A Josephus endnote (1) opens the note
// printed at the end of the chapter. A marker such as G1 stays as text.
// endnoteHrefRe matches a Josephus note callout whose address is a missing
// folder, such as New%20folder/EndNote%20Ant%206.1b, rather than the note
// already on the page.
var endnoteHrefRe = regexp.MustCompile(`(?i)(\bhref\s*=\s*["'])([^"']*EndNote[^"']*)(["'])`)
var endnoteNameRe = regexp.MustCompile(`(?i)<a\b[^>]*\bname\s*=\s*["']([^"']+)["']`)

func rewriteJosephusEndnotes(s string) string {
	if !strings.Contains(s, "EndNote") && !strings.Contains(s, "endnote") {
		return s
	}
	names := map[string]string{}
	for _, m := range endnoteNameRe.FindAllStringSubmatch(s, -1) {
		names[strings.ToLower(m[1])] = m[1]
	}
	if len(names) == 0 {
		return s
	}
	return endnoteHrefRe.ReplaceAllStringFunc(s, func(full string) string {
		parts := endnoteHrefRe.FindStringSubmatch(full)
		if len(parts) != 4 || strings.HasPrefix(parts[2], "#") {
			return full
		}
		decoded, err := url.PathUnescape(parts[2])
		if err != nil {
			decoded = parts[2]
		}
		base := decoded
		if i := strings.LastIndex(base, "/"); i >= 0 {
			base = base[i+1:]
		}
		target, ok := names[strings.ToLower(base)]
		if !ok && base != "" {
			last := base[len(base)-1]
			flipped := ""
			switch last {
			case 'a':
				flipped = base[:len(base)-1] + "b"
			case 'b':
				flipped = base[:len(base)-1] + "a"
			case 'A':
				flipped = base[:len(base)-1] + "B"
			case 'B':
				flipped = base[:len(base)-1] + "A"
			}
			if flipped != "" {
				target, ok = names[strings.ToLower(flipped)]
			}
		}
		if !ok {
			return full
		}
		return parts[1] + "#" + target + parts[3]
	})
}

func repairBrokenExportLinks(s string) string {
	if !strings.Contains(s, "p%3E") {
		return s
	}
	return brokenExportLinkRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := brokenExportLinkRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		plain := strings.TrimSpace(htmlTagRe.ReplaceAllString(parts[1], ""))
		if note := brokenExportNoteRe.FindStringSubmatch(m); len(note) == 3 {
			label := plain
			if label == "" {
				label = "(" + note[1] + ")"
			}
			if note[2] == "a" || note[2] == "A" {
				return `<span id="bm-en-` + note[1] + `">` + label + `</span>`
			}
			return `<a href="#bm-en-` + note[1] + `">` + label + `</a>`
		}
		if plain == "" || exportSlashRe.MatchString(plain) {
			return ""
		}
		return plain
	})
}

// dropMissingFilePlaceholders removes a picture that was never stored.
// Gesenius prints the alphabet chart as a Windows path. A NET map already
// shows the picture and then repeats the filename underneath.
func dropMissingFilePlaceholders(s string) string {
	if strings.Contains(s, "[File:") || strings.Contains(s, "[file:") {
		s = fileCaptionRe.ReplaceAllString(s, "")
	}
	if strings.Contains(s, "File:") {
		s = missingFileImageRe.ReplaceAllString(s, "")
	}
	return s
}

// unwrapFileLinks keeps the label of a Windows path. The Genesis chart in
// Thru the Bible, and a superscript note number, stay readable.
func unwrapFileLinks(s string) string {
	if !strings.Contains(strings.ToLower(s), "file://") {
		return s
	}
	return fileURLLinkRe.ReplaceAllString(s, "$1")
}

var (
	bookScriptRe       = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script>`)
	bookStyleRe        = regexp.MustCompile(`(?is)<style\b[^>]*>.*?</style>`)
	bookBodyRe         = regexp.MustCompile(`(?is)<body[^>]*>(.*)</body>`)
	bookStrayRe        = regexp.MustCompile(`(?i)\s(on\w+)\s*=\s*("([^"]*)"|'([^']*)')`)
	bookJSURLRe        = regexp.MustCompile(`(?i)\s(?:href|src)\s*=\s*['"]\s*javascript:[^'"]*['"]`)
	fileCaptionRe      = regexp.MustCompile(`(?i)(?:<br\s*/?>\s*){0,4}\[File:\s*[^\[\]<>]{1,80}\]`)
	missingFileImageRe = regexp.MustCompile(`(?i)<{2,}\s*<a\b[^>]*>\s*File:[^<]{0,80}</a>\s*>{2,}`)
)

// PrepareBookHTML turns a stored reference-book chapter into a fragment.
// Full documents keep their styles and body. Legacy onclick handlers, including
// promise() and harmony(), go through emitEvent. Scripts and javascript: URLs are removed.
func PrepareBookHTML(content string, dark bool) string {
	if content == "" {
		return ""
	}
	content = bookScriptRe.ReplaceAllString(content, "")
	styles := strings.Join(bookStyleRe.FindAllString(content, -1), "")
	if body := bookBodyRe.FindStringSubmatch(content); len(body) == 2 {
		content = styles + marvelPrefix(content) + body[1]
	}
	content = repairImageMIME(content)
	content = linkPlainMaccabees(content)
	content = linkPlainDeuterocanon(content)
	content = linkAbbreviatedDeuterocanon(content)
	content = repairRomanOneBooks(content)
	content = repairShortOneLetterBooks(content)
	content = repairBaruchSix(content)
	content = repairSongOfTheThree(content)
	content = repairAdditionsToEsther(content)
	content = repairBelAndTheDragon(content)
	content = repairSusanna(content)
	content = repairPrayerOfManasses(content)
	content = linkPsalmsOfSolomon(content)
	// A story source is an address such as b1 Thessalonians 4:13-5:11. Resolve it
	// before a later pass reads the book name inside that address.
	content = rewriteStorySourceLinks(content)
	content = linkPlainCanonicalCitations(content)
	content = repairEsdrasReadAsEsther(content)
	content = repairFirstKingdomReadAsKings(content)
	content = rewriteRefSchemeLinks(content)
	content = rewriteBibleTitleLinks(content)
	content = rewriteLinkEvents(content)
	content = rewriteBookFootnotes(content)
	content = rewriteAnteNiceneFootnotes(content)
	content = rewriteTheWordBibleLinks(content)
	content = rewriteTheWordCommentaryLinks(content)
	content = dropHistorySiteChrome(content)
	content = rewriteHistoryNav(content)
	content = rewriteMarvelFiles(content)
	content = bookStrayRe.ReplaceAllStringFunc(content, func(m string) string {
		if strings.Contains(m, "emitEvent") {
			return m
		}
		return ""
	})
	content = bookJSURLRe.ReplaceAllString(content, "")
	content = dropPathOnlyLinks(content)
	content = unwrapFileLinks(content)
	content = dropMissingFilePlaceholders(content)
	content = repairBrokenExportLinks(content)
	content = rewriteJosephusEndnotes(content)
	content = rewriteTempleLinks(content)
	content = rewriteBookExternalLinks(content)
	if dark {
		content = strings.ReplaceAll(content, "<font color='3'>", "<font color='pink'>")
		content = strings.ReplaceAll(content, "<font color='4'>", "<font color='lightskyblue'>")
		content = strings.ReplaceAll(content, `color="brown">`, `color="pink">`)
		content = strings.ReplaceAll(content, `color="navy">`, `color="lightskyblue">`)
		content = strings.ReplaceAll(content, `<table bgcolor="#BFBFBF"`, `<table bgcolor="#424242"`)
		content = strings.ReplaceAll(content, `<td bgcolor="#FFFFFF">`, `<td bgcolor="#212121">`)
		content = strings.ReplaceAll(content, `<tr bgcolor="#FFFFFF">`, `<tr bgcolor="#212121">`)
		content = strings.ReplaceAll(content, `<tr bgcolor="#DFDFDF">`, `<tr bgcolor="#303030">`)
		content = ApplyStudyDark(content)
	} else {
		content = strings.ReplaceAll(content, "<font color='3'>", "<font color='brown'>")
		content = strings.ReplaceAll(content, "<font color='4'>", "<font color='navy'>")
	}
	return content
}

func FetchIndexes(indexDBPath string, b, c, v int, lang string) map[string]string {
	out := map[string]string{}
	for _, section := range []string{"dictionaries", "encyclopedia", "exlbp", "exlbt", "exlbl"} {
		if info := FetchIndexSection(indexDBPath, lang, b, c, v, section); info != "" {
			out[verseIndexTable(lang, section)] = info
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func verseIndexTable(lang, section string) string {
	suffix := ""
	if lang == "tc" {
		suffix = "_tc"
	} else if lang == "sc" {
		suffix = "_sc"
	}
	switch section {
	case "exlbp", "exlbl", "exlbt":
		return section + suffix
	case "dictionaries", "encyclopedia":
		return section
	default:
		return ""
	}
}

// FetchIndexSection reads one verse-index table. The page asks for Bible Topics
// first and reads another list when that heading is opened.
func FetchIndexSection(indexDBPath, lang string, b, c, v int, section string) string {
	tbl := verseIndexTable(lang, section)
	if tbl == "" || indexDBPath == "" || b <= 0 {
		return ""
	}
	conn, err := OpenReadOnly(indexDBPath)
	if err != nil {
		return ""
	}
	var info string
	if err := conn.QueryRow(
		fmt.Sprintf("SELECT Information FROM %s WHERE Book=? AND Chapter=? AND Verse=? LIMIT 1", tbl),
		b, c, v,
	).Scan(&info); err != nil || info == "" {
		return ""
	}
	return normalizeStudyHTML(info)
}

func FetchBookAnalysis(dbPath string, b int) []string {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil
	}
	rows, err := conn.Query("SELECT Content FROM Introduction WHERE Book=? ORDER BY Section", b)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err == nil {
			if analysisPlaceholder(c) {
				continue
			}
			section := prepareAnalysisSection(c)
			if section != "" {
				section = rewriteLinkEvents(linkSummaryVerseRefs(linkAIBookTitles(section), b))
			}
			out = append(out, section)
		}
	}
	return out
}

// analysisPlaceholder is the one-line stand-in stored as the overview of each
// Chinese New Testament book. Keeping it shifts every later section under the
// next heading. A missing overview such as [NO_CONTENT] stays, so those
// headings do not move.
func analysisPlaceholder(content string) bool {
	plain := strings.TrimSpace(htmlTagRe.ReplaceAllString(content, ""))
	plain = strings.TrimRight(plain, ".! \t\r\n")
	plain = strings.ReplaceAll(plain, "’", "'")
	return strings.EqualFold(plain, "Sure! Let's dive into the analysis process")
}

// analysisLeadRe removes a model offer such as "Here is a detailed outline"
// wherever it stands, including the line after a real opening paragraph.
var analysisLeadRe = regexp.MustCompile(`(?is)<p>\s*(?:Here (?:is|are)|As a Biblical Scholar|Let(?:'s| us)|Let’s|好的).*?</p>\s*(?:<hr\s*/?>\s*)?`)
var analysisCodeRe = regexp.MustCompile(`(?s)<pre><code>(.*?)</code></pre>`)
var analysisBoldRe = regexp.MustCompile(`\*\*([^*\n]+)\*\*`)

// unwrapAnalysisCode turns an outline that was stored as a code block back into
// text. Job, Micah, Zechariah, Galatians, 1 Timothy, and 1 John keep their
// outlines inside pre/code, with the verse links escaped and the headings in
// markdown bold. The reader otherwise shows that outline as source code.
func unwrapAnalysisCode(content string) string {
	if !strings.Contains(content, "<pre><code>") {
		return content
	}
	return analysisCodeRe.ReplaceAllStringFunc(content, func(m string) string {
		parts := analysisCodeRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		inner := html.UnescapeString(parts[1])
		return analysisBoldRe.ReplaceAllString(inner, "<strong>$1</strong>")
	})
}

func prepareAnalysisSection(content string) string {
	content = strings.TrimSpace(content)
	content = unwrapAnalysisCode(content)
	plain := strings.TrimSpace(htmlTagRe.ReplaceAllString(content, ""))
	if plain == "" || plain == "[NO_CONTENT]" {
		return ""
	}
	content = analysisLeadRe.ReplaceAllString(content, "")
	return strings.TrimSpace(formatAnalysisLists(content))
}

var analysisItemRe = regexp.MustCompile(`^(\s*)(\*|\d+\.|(?i:[ivx]{1,4})\.|[A-Za-z]\.)\s+(.*)$`)

type analysisItem struct {
	indent int
	kind   string
	body   string
}

func outlineKind(marker string) string {
	if marker == "*" {
		return "ul"
	}
	switch strings.ToLower(marker) {
	case "i.", "ii.", "iii.", "iv.", "v.", "vi.", "vii.", "viii.", "ix.", "x.", "xi.", "xii.", "xiii.", "xiv.", "xv.":
		if marker[0] >= 'A' && marker[0] <= 'Z' {
			return "I"
		}
		return "i"
	}
	if len(marker) == 2 && marker[1] == '.' && marker[0] >= 'a' && marker[0] <= 'z' {
		return "a"
	}
	if len(marker) == 2 && marker[1] == '.' && marker[0] >= 'A' && marker[0] <= 'Z' {
		return "A"
	}
	return "ol"
}

func outlineOpenTag(kind string) string {
	switch kind {
	case "ul":
		return "<ul>"
	case "a":
		return `<ol type="a" class="bm-ol-a">`
	case "A":
		return `<ol type="A" class="bm-ol-A">`
	case "i":
		return `<ol type="i" class="bm-ol-i">`
	case "I":
		return `<ol type="I" class="bm-ol-I">`
	default:
		return "<ol>"
	}
}

func formatAnalysisLists(content string) string {
	lines := strings.Split(content, "\n")
	var out []string
	for i := 0; i < len(lines); {
		if !analysisItemRe.MatchString(lines[i]) {
			out = append(out, lines[i])
			i++
			continue
		}
		j := i + 1
		for j < len(lines) {
			if analysisItemRe.MatchString(lines[j]) {
				j++
				continue
			}
			if strings.TrimSpace(lines[j]) == "" {
				k := j + 1
				for k < len(lines) && strings.TrimSpace(lines[k]) == "" {
					k++
				}
				if k < len(lines) && analysisItemRe.MatchString(lines[k]) {
					j = k
					continue
				}
			}
			break
		}
		out = append(out, renderAnalysisItems(lines[i:j]))
		i = j
	}
	return strings.Join(out, "\n")
}

func renderAnalysisItems(lines []string) string {
	var items []analysisItem
	for _, line := range lines {
		m := analysisItemRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		items = append(items, analysisItem{indent: len(m[1]), kind: outlineKind(m[2]), body: m[3]})
	}
	if len(items) == 0 {
		return strings.Join(lines, "\n")
	}
	var b strings.Builder
	for i := 0; i < len(items); {
		chunk, n := renderAnalysisLevel(items, i)
		b.WriteString(chunk)
		i = n
	}
	return b.String()
}

func renderAnalysisLevel(items []analysisItem, start int) (string, int) {
	level := items[start].indent
	kind := items[start].kind
	var b strings.Builder
	b.WriteString(outlineOpenTag(kind))
	i := start
	for i < len(items) && items[i].indent == level && items[i].kind == kind {
		b.WriteString("<li>")
		b.WriteString(items[i].body)
		i++
		if i < len(items) && items[i].indent > level {
			child, n := renderAnalysisLevel(items, i)
			b.WriteString(child)
			i = n
		}
		b.WriteString("</li>")
	}
	if kind == "ul" {
		b.WriteString("</ul>")
	} else {
		b.WriteString("</ol>")
	}
	return b.String(), i
}

func seeCiteRune(r rune) bool {
	switch r {
	case '參', '参', '見', '见':
		return true
	}
	return false
}

// sameBookGlueRune is a Chinese word that introduces a verse in the book being
// read, as in 在1:27, 與2:7, or 到了3:3. A book name that ends on 米, 壹, 上,
// 下, 阿, or 記 is not in this list, so 約壹1:7 stays 1 John.
func sameBookGlueRune(r rune) bool {
	switch r {
	case '在', '與', '与', '第', '了', '如', '從', '从', '是', '將', '将',
		'而', '到', '著', '着', '應', '应', '解', '文', '為', '为', '於', '于',
		'的', '續', '续', '對', '对', '及', '節', '节', '比', '示', '面', '析',
		'據', '据', '中', '接', '楚', '充', '然', '讓', '让', '至', '同', '以':
		return true
	}
	return false
}

// summaryVerseRe matches a same-book reference such as 1:1-5 or 8:1.
// A following colon, as in 1:1-2:3, is left for the book-title linker.
// summaryVerseFollowRe matches another verse of that chapter, as in 9:1,7 or 1:20, 24.
var summaryVerseRe = regexp.MustCompile(`(\d{1,3}):(\d{1,3})(?:\s*[–—-]\s*(\d{1,3}))?`)
var summaryVerseFollowRe = regexp.MustCompile(`^(\s*[,、;；]\s*)(\d{1,3})`)

func linkSummaryVerseRefs(content string, b int) string {
	if b < 1 || !strings.Contains(content, ":") {
		return content
	}
	chapters := parser.GetChaptersCount(b)
	matches := summaryVerseRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideLinkOrTag(content, m[0]) {
			continue
		}
		if m[0] > 0 {
			r, size := utf8.DecodeLastRuneInString(content[:m[0]])
			// 參1:2 and 在1:27 keep the word outside the link. 意見1:2 stays
			// plain, because 見 is part of the word before it.
			glued := sameBookGlueRune(r) || (seeCiteRune(r) && !prevRuneIsHan(content, m[0]-size))
			if !glued && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == ':' || r == '》' || r == '>') {
				continue
			}
		}
		if m[1] < len(content) && content[m[1]] == ':' {
			continue
		}
		chapter, _ := strconv.Atoi(content[m[2]:m[3]])
		verse, _ := strconv.Atoi(content[m[4]:m[5]])
		if chapter < 1 || (chapters > 0 && chapter > chapters) || !verseInBook(b, chapter, verse) {
			continue
		}
		buf.WriteString(content[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, b, chapter, verse, content[m[0]:m[1]])
		last = consumeSummaryVerseFollows(&buf, content, m[1], b, chapter)
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func consumeSummaryVerseFollows(buf *strings.Builder, content string, pos, b, chapter int) int {
	for pos < len(content) {
		m := summaryVerseFollowRe.FindStringSubmatchIndex(content[pos:])
		if m == nil {
			return pos
		}
		numStart, numEnd := pos+m[4], pos+m[5]
		if numEnd < len(content) {
			r, _ := utf8.DecodeRuneInString(content[numEnd:])
			if r == ':' || unicode.IsDigit(r) {
				return pos
			}
		}
		verse, _ := strconv.Atoi(content[numStart:numEnd])
		if !verseInBook(b, chapter, verse) {
			return pos
		}
		buf.WriteString(content[pos:numStart])
		fmt.Fprintf(buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, b, chapter, verse, content[numStart:numEnd])
		pos = numEnd
	}
	return pos
}

func FetchChapterSummary(dbPath string, b, c int) string {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return ""
	}
	var content string
	_ = conn.QueryRow("SELECT Content FROM Summary WHERE Book=? AND Chapter=? LIMIT 1", b, c).Scan(&content)
	content = linkAIBookTitles(cleanChapterSummary(content))
	return rewriteLinkEvents(linkSummaryVerseRefs(content, b))
}

type PeopleRelation struct {
	PersonID          int    `json:"person_id"`
	Name              string `json:"name"`
	Sex               string `json:"sex"`
	RelatedPersonID   int    `json:"related_person_id"`
	Relationship      string `json:"relationship"`
	RelationshipOrder int    `json:"relationship_order"`
}

func FetchPeopleRelationships(dbPath, nameQuery, lang string) []PeopleRelation {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil
	}
	tbl := "PEOPLERELATIONSHIP"
	if lang == "tc" {
		tbl = "PEOPLERELATIONSHIP_TC"
	} else if lang == "sc" {
		tbl = "PEOPLERELATIONSHIP_SC"
	}
	rows, err := conn.Query(fmt.Sprintf("SELECT PersonID, Name, Sex, RelatedPersonID, Relationship, RelationshipOrder FROM %s WHERE Name LIKE ? ORDER BY RelationshipOrder LIMIT 100", tbl), "%"+nameQuery+"%")
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []PeopleRelation
	for rows.Next() {
		var r PeopleRelation
		if err := rows.Scan(&r.PersonID, &r.Name, &r.Sex, &r.RelatedPersonID, &r.Relationship, &r.RelationshipOrder); err == nil {
			out = append(out, r)
		}
	}
	return out
}

var (
	blIDRe       = regexp.MustCompile(`BL[0-9]+`)
	chipRefRe    = regexp.MustCompile(`<ref onclick="(?:exlbp|exlbl|exlbt|bibleDict)\('([^']+)'\)">(.*?)</ref>`)
	encycChipRe  = regexp.MustCompile(`<ref onclick="encyclopedia\('([^']+)','([^']+)'\)">(.*?)</ref>`)
	tagStripRe   = regexp.MustCompile(`<[^>]+>`)
	chipOffsetRe = regexp.MustCompile(`^\(-?\d+\)\s*`)
)

// LocationIDsForRefs collects unique BL#### ids indexed for the given passages.
// Rows are read in rowid order, and the places inside a row stay in the order
// they were written. Genesis 20:1 is Kadesh, then Shur, then Gerar.
func LocationIDsForRefs(indexDB, lang string, refs []parser.VerseRef) []string {
	out := []string{}
	if indexDB == "" || len(refs) == 0 {
		return out
	}
	conn, err := OpenReadOnly(indexDB)
	if err != nil {
		return out
	}
	tbl := localizedIndexTable("exlbl", lang)
	seen := map[string]bool{}
	addInfo := func(info string) {
		for _, id := range blIDRe.FindAllString(info, -1) {
			if !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	scan := func(where string, args ...any) {
		rows, err := conn.Query(`SELECT Information FROM `+tbl+` WHERE `+where+` ORDER BY rowid`, args...)
		if err != nil {
			return
		}
		defer rows.Close()
		for rows.Next() {
			var info string
			if err := rows.Scan(&info); err == nil {
				addInfo(info)
			}
		}
	}
	for _, r := range refs {
		if r.Book <= 0 || r.Chapter <= 0 {
			continue
		}
		endC, endV := r.EndChapter, r.EndVerse
		if endC == 0 {
			endC = r.Chapter
		}
		if endV == 0 {
			endV = r.Verse
		}
		if endC == r.Chapter {
			if r.Verse <= 0 {
				scan(`Book=? AND Chapter=?`, r.Book, r.Chapter)
			} else if endV > r.Verse {
				scan(`Book=? AND Chapter=? AND Verse>=? AND Verse<=?`, r.Book, r.Chapter, r.Verse, endV)
			} else {
				scan(`Book=? AND Chapter=? AND Verse=?`, r.Book, r.Chapter, r.Verse)
			}
			continue
		}
		// "Esther 3-9" is a chapter span. EndVerse stays 0, so the last chapter
		// is the whole chapter rather than verse 1.
		if r.EndVerse == 0 {
			scan(`Book=? AND Chapter=? AND Verse>=?`, r.Book, r.Chapter, r.Verse)
			for c := r.Chapter + 1; c <= endC; c++ {
				scan(`Book=? AND Chapter=?`, r.Book, c)
			}
			continue
		}
		scan(`Book=? AND Chapter=? AND Verse>=?`, r.Book, r.Chapter, r.Verse)
		for c := r.Chapter + 1; c < endC; c++ {
			scan(`Book=? AND Chapter=?`, r.Book, c)
		}
		scan(`Book=? AND Chapter=? AND Verse<=?`, r.Book, endC, endV)
	}
	return out
}

type StudyChip struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// FetchScopeChips returns unique people, location, topic, dictionary, and encyclopedia
// links for a book (chapter <= 0) or a single chapter.
func FetchScopeChips(indexDB, lang string, book, chapter int) map[string][]StudyChip {
	out := map[string][]StudyChip{}
	for _, key := range []string{"people", "locations", "topics", "dictionaries", "encyclopedia"} {
		out[key] = FetchScopeSection(indexDB, lang, book, chapter, key)
	}
	return out
}

func scopeIndexTable(lang, section string) (string, bool) {
	suffix := ""
	if lang == "tc" || lang == "sc" {
		suffix = "_" + lang
	}
	switch section {
	case "people", "exlbp":
		return "exlbp" + suffix, true
	case "locations", "exlbl":
		return "exlbl" + suffix, true
	case "topics", "exlbt":
		return "exlbt" + suffix, true
	case "dictionaries":
		return "dictionaries", true
	case "encyclopedia":
		return "encyclopedia", true
	default:
		return "", false
	}
}

// FetchScopeSection reads one index list. The book and chapter pages ask for a
// list when its heading is opened, instead of reading every list first.
func FetchScopeSection(indexDB, lang string, book, chapter int, section string) []StudyChip {
	return fetchScopedIndexChips(indexDB, lang, book, chapter, 0, section)
}

// FetchVerseIndexSection reads deduplicated index chips for a single verse.
func FetchVerseIndexSection(indexDB, lang string, book, chapter, verse int, section string) []StudyChip {
	if verse <= 0 {
		return []StudyChip{}
	}
	return fetchScopedIndexChips(indexDB, lang, book, chapter, verse, section)
}

func fetchScopedIndexChips(indexDB, lang string, book, chapter, verse int, section string) []StudyChip {
	chips := []StudyChip{}
	tbl, ok := scopeIndexTable(lang, section)
	if !ok || indexDB == "" || book <= 0 {
		return chips
	}
	conn, err := OpenReadOnly(indexDB)
	if err != nil {
		return chips
	}
	q := fmt.Sprintf(`SELECT Information FROM %s WHERE Book=?`, tbl)
	args := []any{book}
	if chapter > 0 {
		q += ` AND Chapter=?`
		args = append(args, chapter)
	}
	if verse > 0 {
		q += ` AND Verse=?`
		args = append(args, verse)
	}
	rows, err := conn.Query(q, args...)
	if err != nil {
		return chips
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var info string
		if err := rows.Scan(&info); err != nil {
			continue
		}
		if section == "encyclopedia" {
			for _, m := range encycChipRe.FindAllStringSubmatch(info, -1) {
				label := cleanChipLabel(m[3])
				if label == "" {
					continue
				}
				id := m[1] + ":::" + m[2]
				if seen[id] {
					continue
				}
				seen[id] = true
				chips = append(chips, StudyChip{ID: id, Label: label})
			}
			continue
		}
		for _, m := range chipRefRe.FindAllStringSubmatch(info, -1) {
			label := cleanChipLabel(m[2])
			if section == "people" || section == "exlbp" {
				label = primaryName(label)
			}
			if label == "" || seen[m[1]] {
				continue
			}
			seen[m[1]] = true
			chips = append(chips, StudyChip{ID: m[1], Label: label})
		}
	}
	sort.Slice(chips, func(i, j int) bool { return chips[i].Label < chips[j].Label })
	return chips
}

func cleanChipLabel(s string) string {
	s = tagStripRe.ReplaceAllString(s, "")
	s = strings.TrimSpace(s)
	// The index stores a verse offset such as (-18) in front of the title.
	// The verse index table keeps it. A chapter or book chip shows the title.
	s = chipOffsetRe.ReplaceAllString(s, "")
	return strings.TrimSpace(s)
}

type FamilyPerson struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Sex  string `json:"sex"`
	Role string `json:"role"`
}

type FamilyGraph struct {
	ID                 int            `json:"id"`
	Name               string         `json:"name"`
	Sex                string         `json:"sex"`
	Parents            []FamilyPerson `json:"parents"`
	Spouses            []FamilyPerson `json:"spouses"`
	Children           []FamilyPerson `json:"children"`
	Siblings           []FamilyPerson `json:"siblings"`
	SiblingsSameFather []FamilyPerson `json:"siblings_same_father"`
	SiblingsSameMother []FamilyPerson `json:"siblings_same_mother"`
}

type ScopePerson struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Sex  string `json:"sex"`
}

type ScopeEdge struct {
	From         int    `json:"from"`
	To           int    `json:"to"`
	Relationship string `json:"relationship"`
}

type ScopePeopleGraph struct {
	People []ScopePerson `json:"people"`
	Edges  []ScopeEdge   `json:"edges"`
}

var personBracketRe = regexp.MustCompile(`\s*\[[^\]]*\]`)

func displayPersonName(name string) string {
	name = tagStripRe.ReplaceAllString(name, "")
	name = primaryName(name)
	cleaned := strings.TrimSpace(personBracketRe.ReplaceAllString(name, ""))
	if cleaned == "" {
		return strings.TrimSpace(name)
	}
	return cleaned
}

func FetchScopePeopleGraph(dbPath, lang string, book, chapter int) ScopePeopleGraph {
	out := ScopePeopleGraph{People: []ScopePerson{}, Edges: []ScopeEdge{}}
	if book < 1 {
		return out
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}
	people, rel := peopleTableNames(lang)
	q := fmt.Sprintf("SELECT DISTINCT PersonID, Name, Sex FROM %s WHERE Book=?", people)
	args := []any{book}
	if chapter > 0 {
		q += " AND Chapter=?"
		args = append(args, chapter)
	}
	rows, err := conn.Query(q, args...)
	if err != nil {
		return out
	}
	seenPeople := map[int]bool{}
	for rows.Next() {
		var id int
		var name, sex string
		if err := rows.Scan(&id, &name, &sex); err != nil || id == 0 || seenPeople[id] {
			continue
		}
		seenPeople[id] = true
		out.People = append(out.People, ScopePerson{ID: id, Name: displayPersonName(name), Sex: sex})
	}
	rows.Close()
	sort.Slice(out.People, func(i, j int) bool { return out.People[i].Name < out.People[j].Name })
	if len(out.People) < 2 {
		return out
	}
	ids := make([]any, 0, len(out.People))
	holders := make([]string, 0, len(out.People))
	for _, person := range out.People {
		ids = append(ids, person.ID)
		holders = append(holders, "?")
	}
	inList := strings.Join(holders, ",")
	edgeQuery := fmt.Sprintf(
		"SELECT PersonID, RelatedPersonID, Relationship FROM %s WHERE PersonID IN (%s) AND RelatedPersonID IN (%s)",
		rel, inList, inList,
	)
	edgeArgs := append(append([]any{}, ids...), ids...)
	edgeRows, err := conn.Query(edgeQuery, edgeArgs...)
	if err != nil {
		return out
	}
	defer edgeRows.Close()
	type edgeKey struct {
		a, b int
		rel  string
	}
	seenEdges := map[edgeKey]bool{}
	for edgeRows.Next() {
		var from, to int
		var relationship string
		if err := edgeRows.Scan(&from, &to, &relationship); err != nil || from == 0 || to == 0 || from == to {
			continue
		}
		a, b := from, to
		if a > b {
			a, b = b, a
		}
		key := edgeKey{a, b, strings.TrimSpace(relationship)}
		if seenEdges[key] {
			continue
		}
		seenEdges[key] = true
		out.Edges = append(out.Edges, ScopeEdge{From: from, To: to, Relationship: key.rel})
	}
	sort.Slice(out.Edges, func(i, j int) bool {
		if out.Edges[i].Relationship == out.Edges[j].Relationship {
			return out.Edges[i].From < out.Edges[j].From
		}
		return out.Edges[i].Relationship < out.Edges[j].Relationship
	})
	return out
}

func peopleTableNames(lang string) (people, rel string) {
	switch lang {
	case "tc":
		return "PEOPLE_TC", "PEOPLERELATIONSHIP_TC"
	case "sc":
		return "PEOPLE_SC", "PEOPLERELATIONSHIP_SC"
	default:
		return "PEOPLE", "PEOPLERELATIONSHIP"
	}
}

func primaryName(name string) string {
	if i := strings.IndexByte(name, '|'); i >= 0 {
		return strings.TrimSpace(name[:i])
	}
	return strings.TrimSpace(name)
}

func ListPeople(dbPath, lang string) []FamilyPerson {
	out := []FamilyPerson{}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}
	people, _ := peopleTableNames(lang)
	q := fmt.Sprintf(`
		SELECT p.PersonID, p.Name, p.Sex
		FROM %s p
		JOIN (SELECT PersonID, MIN(Number) AS n FROM %s GROUP BY PersonID) m
		  ON p.PersonID = m.PersonID AND p.Number = m.n
		ORDER BY p.Name`, people, people)
	rows, err := conn.Query(q)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var p FamilyPerson
		var name, sex string
		if err := rows.Scan(&p.ID, &name, &sex); err == nil {
			p.Name = primaryName(name)
			p.Sex = sex
			out = append(out, p)
		}
	}
	return out
}

func FetchFamilyGraph(dbPath, lang string, personID int) FamilyGraph {
	g := FamilyGraph{
		ID:      personID,
		Parents: []FamilyPerson{}, Spouses: []FamilyPerson{}, Children: []FamilyPerson{},
		Siblings: []FamilyPerson{}, SiblingsSameFather: []FamilyPerson{}, SiblingsSameMother: []FamilyPerson{},
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil || personID <= 0 {
		return g
	}
	people, rel := peopleTableNames(lang)
	var name, sex string
	err = conn.QueryRow(fmt.Sprintf(`
		SELECT Name, Sex FROM %s WHERE PersonID=? GROUP BY Name, Sex
		ORDER BY COUNT(*) DESC, MIN(Number) ASC LIMIT 1`, people), personID).Scan(&name, &sex)
	if err != nil {
		_ = conn.QueryRow(fmt.Sprintf(`SELECT Name, Sex FROM %s WHERE PersonID=? LIMIT 1`, rel), personID).Scan(&name, &sex)
	}
	g.Name = primaryName(name)
	g.Sex = sex

	q := fmt.Sprintf(`
		WITH primary_people AS (
			SELECT PersonID, Name, Sex FROM (
				SELECT PersonID, Name, Sex,
					ROW_NUMBER() OVER (PARTITION BY PersonID ORDER BY COUNT(*) DESC, MIN(Number) ASC) AS rn
				FROM %s GROUP BY PersonID, Name, Sex
			) WHERE rn = 1
		),
		rel_people AS (
			SELECT PersonID, Name, Sex FROM %s GROUP BY PersonID
		)
		SELECT DISTINCT r.RelatedPersonID, r.Relationship,
			COALESCE(p.Name, rp.Name), COALESCE(p.Sex, rp.Sex)
		FROM %s r
		LEFT JOIN primary_people p ON r.RelatedPersonID = p.PersonID
		LEFT JOIN rel_people rp ON r.RelatedPersonID = rp.PersonID
		WHERE r.PersonID = ?
		ORDER BY r.RelationshipOrder, 3`, people, rel, rel)
	rows, err := conn.Query(q, personID)
	if err != nil {
		return g
	}
	defer rows.Close()
	category := map[string]string{
		"son": "parents", "daughter": "parents",
		"father": "children", "mother": "children",
		"husband": "spouses", "wife": "spouses", "wife / concubine": "spouses", "spouse": "spouses",
		"brother": "siblings", "sister": "siblings",
		"half-brother [same father]": "siblings_same_father", "half-sister [same father]": "siblings_same_father",
		"half-brother [same mother]": "siblings_same_mother", "half-sister [same mother]": "siblings_same_mother",
	}
	seen := map[string]map[int]bool{}
	for _, k := range []string{"parents", "spouses", "children", "siblings", "siblings_same_father", "siblings_same_mother"} {
		seen[k] = map[int]bool{}
	}
	for rows.Next() {
		var id int
		var relType, relName, relSex string
		if err := rows.Scan(&id, &relType, &relName, &relSex); err != nil {
			continue
		}
		bucket := category[strings.ToLower(strings.TrimSpace(relType))]
		if bucket == "" || seen[bucket][id] {
			continue
		}
		seen[bucket][id] = true
		person := FamilyPerson{ID: id, Name: primaryName(relName), Sex: relSex, Role: relType}
		switch bucket {
		case "parents":
			g.Parents = append(g.Parents, person)
		case "spouses":
			g.Spouses = append(g.Spouses, person)
		case "children":
			g.Children = append(g.Children, person)
		case "siblings":
			g.Siblings = append(g.Siblings, person)
		case "siblings_same_father":
			g.SiblingsSameFather = append(g.SiblingsSameFather, person)
		case "siblings_same_mother":
			g.SiblingsSameMother = append(g.SiblingsSameMother, person)
		}
	}
	return g
}

func FetchImageBlob(imagesDBPath, table, path string) ([]byte, error) {
	switch table {
	case "AMT", "BBD", "BDB", "BMC", "CBA", "EAS", "EXLBL", "HAS", "KIT", "MSC":
	default:
		return nil, fmt.Errorf("unknown image table")
	}
	conn, err := OpenReadOnly(imagesDBPath)
	if err != nil {
		return nil, err
	}
	var blob []byte
	for _, candidate := range imageLookupPaths(path) {
		err = conn.QueryRow(fmt.Sprintf("SELECT image FROM %s WHERE path=? LIMIT 1", table), candidate).Scan(&blob)
		if err == nil && len(blob) > 0 {
			return blob, nil
		}
	}
	if err == nil {
		err = fmt.Errorf("image not found")
	}
	return nil, err
}

// imageLookupPaths tries the requested filename, then the same name with a
// space removed after the module prefix or added before the extension. Those
// are the only differences between an encyclopedia plate id and the stored file.
// A shorter id is left unchanged, so a truncated name does not match another plate.
func imageLookupPaths(path string) []string {
	paths := []string{path}
	collapsed := strings.Replace(path, "_ ", "_", 1)
	if collapsed != path {
		paths = append(paths, collapsed)
	}
	dot := strings.LastIndex(collapsed, ".")
	if dot > 0 && !strings.HasSuffix(collapsed[:dot], " ") {
		spaced := collapsed[:dot] + " ." + collapsed[dot+1:]
		if spaced != path {
			paths = append(paths, spaced)
		}
	}
	return paths
}
