package db

import (
	"fmt"
	"html"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"BibleMateMobile/internal/parser"
	"BibleMateMobile/internal/staticdata"
)

type TooltipData struct {
	Description string `json:"description"`
	Links       string `json:"links"`
}

var (
	morphWordIDRe     = regexp.MustCompile(`^(wh|wl|w)[0-9]+$`)
	strongWordRe      = regexp.MustCompile(`^(H|G)[0-9]`)
	studyEventFns     = `bdbid|bdbeid|bdagid|halotid|chalotid|lsjid|lex|gk|cr|bcv|bn|note|luV1|luV2|luV|luW|bibleDict|encyclopedia|exlbl|exlbp|exlbt|website|searchLexicalEntry|searchWord|searchEntry|promise|harmony`
	eventLink1Re      = regexp.MustCompile(`(onclick|ondblclick)="(` + studyEventFns + `)\((.*?)\)"`)
	eventLink2Re      = regexp.MustCompile(`(onclick|ondblclick)='(` + studyEventFns + `)\((.*?)\)'`)
	searchModuleRefRe = regexp.MustCompile(`<ref onclick="(?:searchDict|searchEncyc)\('(?:[^']*)'\)">(.*?)</ref>`)
	ubaCmdRe          = regexp.MustCompile(`<ref onclick='document\.title="BIBLE:::([^<>]+?)"'>`)
	bookCmdRe         = regexp.MustCompile(`<ref onclick='document\.title="BOOK:::([^"]+)"'>`)
	characterPromptRe = regexp.MustCompile(`(?i)<br>\s*<div align="center"><font color="navy">(?:Click for more details|點擊查看更多詳情|点击查看更多详情)</font></div>?\s*</sm>`)
)

func GetTooltipData(
	word string,
	hebrewLexPath string,
	greekLexPath string,
	hebrewLexName string,
	greekLexName string,
	morphDBPath string,
	bibleNoteDBPath string,
	availableLexicons map[string]bool,
) *TooltipData {
	return GetTooltipDataWithLXX(word, hebrewLexPath, greekLexPath, hebrewLexName, greekLexName, morphDBPath, "", bibleNoteDBPath, availableLexicons)
}

func GetTooltipDataWithLXX(
	word string,
	hebrewLexPath string,
	greekLexPath string,
	hebrewLexName string,
	greekLexName string,
	morphDBPath string,
	morphLXXDBPath string,
	bibleNoteDBPath string,
	availableLexicons map[string]bool,
) *TooltipData {
	if strings.HasPrefix(word, "bn,") {
		return getBNData(word, bibleNoteDBPath)
	}
	if morphWordIDRe.MatchString(word) {
		dbPath := morphDBPath
		if strings.HasPrefix(word, "wl") && morphLXXDBPath != "" {
			dbPath = morphLXXDBPath
		}
		return getMorphologyTooltip(word, dbPath, availableLexicons)
	}
	if strongWordRe.MatchString(word) {
		lexPath := greekLexPath
		lexName := greekLexName
		if strings.HasPrefix(word, "H") {
			lexPath = hebrewLexPath
			lexName = hebrewLexName
		}
		return getLexicalTooltip(word, lexPath, lexName)
	}
	return nil
}

func getLexicalTooltip(word, dbPath, lexName string) *TooltipData {
	if dbPath == "" {
		return nil
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil
	}
	var def string
	if err := conn.QueryRow("SELECT Definition FROM Lexicon WHERE Topic=? LIMIT 1", word).Scan(&def); err != nil {
		return nil
	}
	content := fmt.Sprintf(`<ref onclick='lex("%s")'>[%s] %s</ref><hr>%s`, word, lexName, word, def)
	content = rewriteLinkEvents(content)
	return &TooltipData{Description: content}
}

func getMorphologyTooltip(word, morphDBPath string, availableLexicons map[string]bool) *TooltipData {
	if morphDBPath == "" {
		return nil
	}
	conn, err := OpenReadOnly(morphDBPath)
	if err != nil {
		return nil
	}

	extraCols := []string{"ClauseID", "Gloss", "Source", "eStrongContextSpecific", "BDAGContextSpecific", "LSJContextSpecific", "HALOTContextSpecific", "CHALOTContextSpecific", "BDBEContextSpecific"}
	present := map[string]bool{}
	if rows, err := conn.Query("PRAGMA table_info(morphology)"); err == nil {
		for rows.Next() {
			var cid int
			var name, ctype string
			var notnull int
			var dflt any
			var pk int
			if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil {
				present[name] = true
			}
		}
		_ = rows.Close()
	}

	var presentExtras []string
	for _, col := range extraCols {
		if present[col] {
			presentExtras = append(presentExtras, col)
		}
	}

	// Hebrew morphology stores the gloss in Translation. The Septuagint
	// morphology database has no column by that name; its gloss is LiteralTranslation.
	transExpr := "''"
	switch {
	case present["Translation"]:
		transExpr = "COALESCE(Translation, '')"
	case present["LiteralTranslation"]:
		transExpr = "COALESCE(LiteralTranslation, '')"
	case present["RefinedTranslation"]:
		transExpr = "COALESCE(RefinedTranslation, '')"
	}
	baseCols := "WordID, Book, Chapter, Verse, Word, LexicalEntry, MorphologyCode, Morphology, Lexeme, Transliteration, Pronunciation, Interlinear, " + transExpr
	cols := baseCols
	if len(presentExtras) > 0 {
		cols += ", " + strings.Join(presentExtras, ", ")
	}

	isLXX := strings.HasPrefix(word, "wl")
	isHeb := strings.HasPrefix(word, "wh")
	idStr := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(word, "wl"), "wh"), "w")
	wordID, err := strconv.Atoi(idStr)
	if err != nil {
		return nil
	}

	cond := "WordID=? AND Book > 39"
	if isLXX {
		cond = "WordID=?"
	} else if isHeb {
		cond = "WordID=? AND Book < 40"
	}
	q := fmt.Sprintf("SELECT %s FROM morphology WHERE %s LIMIT 1", cols, cond)

	var (
		rWordID, book, chapter, verse                                                 int
		wText, lexicalEntry, morphCode, morphology, lexeme, translit, pron, inter, tr string
	)
	extraVals := make([]string, len(presentExtras))
	dest := []any{&rWordID, &book, &chapter, &verse, &wText, &lexicalEntry, &morphCode, &morphology, &lexeme, &translit, &pron, &inter, &tr}
	for i := range extraVals {
		dest = append(dest, &extraVals[i])
	}
	if err := conn.QueryRow(q, wordID).Scan(dest...); err != nil {
		return nil
	}

	extraMap := map[string]string{}
	for i, col := range presentExtras {
		extraMap[col] = extraVals[i]
	}

	audioPath := "/ognt_audio"
	audioMod := "OGNT"
	tag := "grk"
	if isLXX {
		if extraMap["Source"] == "alternate" {
			audioPath = "/lxx_a_audio"
			audioMod = "LXX-a"
		} else {
			audioPath = "/lxx_audio"
			audioMod = "LXX"
		}
		tag = "grk"
	} else if book < 40 {
		audioPath = "/bhs5_audio"
		audioMod = "BHS5"
		tag = "heb"
	}
	audioFile := fmt.Sprintf("%s/%d_%d/%s_%d_%d_%d_%d.mp3", audioPath, book, chapter, audioMod, book, chapter, verse, rWordID)
	audioFileLex := fmt.Sprintf("%s/%d_%d/lex_%s_%d_%d_%d_%d.mp3", audioPath, book, chapter, audioMod, book, chapter, verse, rWordID)

	lexParts := strings.Split(lexicalEntry, ",")
	lexEntry1 := lexParts[0]
	morphParts := strings.Split(strings.TrimSuffix(morphology, ","), ",")
	var morphQueries []string
	for idx, el := range morphParts {
		if el != "" && el != "unknown" {
			if idx == 0 {
				morphQueries = append(morphQueries, el+",%")
			} else {
				morphQueries = append(morphQueries, "%,"+el+",%")
			}
		}
	}
	wordMorphQuery := lexEntry1 + "|%"
	if len(morphQueries) > 0 {
		wordMorphQuery = strings.Join(append([]string{lexEntry1}, morphQueries...), "|")
	}
	lexemeMorphQuery := lexEntry1 + "|%"

	hasAudio := !availableLexicons["__audio_checked"] || availableLexicons["__audio:"+audioMod]
	var audioWordHTML, audioLexHTML string
	if hasAudio {
		audioWordHTML = fmt.Sprintf(`<audio controls style="margin-top: 4px;">
  <source src="%s" type="audio/mpeg">
</audio><br>`, audioFile)
		audioLexHTML = fmt.Sprintf(`<audio controls style="margin-top: 4px;">
  <source src="%s" type="audio/mpeg">
</audio><br>`, audioFileLex)
	} else {
		audioWordHTML = fmt.Sprintf(`<button class="bm-tip-download-btn" onclick="emitEvent('downloadAudio', ['%s']); return false;">Download %s Audio</button><br>`, audioMod, audioMod)
	}

	desc := fmt.Sprintf(`<%s onclick="emitEvent('morph', ['%s']); return false;">%s</%s> | <wphono>%s</wphono> | <wphono>%s</wphono><br>
%s<%s onclick="emitEvent('morph', ['%s']); return false;">%s</%s><br>
%s<clid>%s</clid><br>
<wgloss>%s</wgloss><br>
<wtrans>%s</wtrans>`,
		tag, wordMorphQuery, wText, tag, translit, pron,
		audioWordHTML,
		tag, lexemeMorphQuery, lexeme, tag,
		audioLexHTML,
		strings.ReplaceAll(strings.TrimSuffix(morphology, ","), ",", ", "),
		inter, tr,
	)

	if extraLines := lexiconLinkLines(lexicalEntry, extraMap, availableLexicons); len(extraLines) > 0 {
		desc += "<hr>" + strings.Join(extraLines, ", ")
	}
	return &TooltipData{Description: desc}
}

// lexiconLinkLines is the gold lexicon row under a word: the lexical entry,
// Strong's number, and any installed lexicon such as HALOT or BDAG.
func lexiconLinkLines(lexicalEntry string, extraMap map[string]string, available map[string]bool) []string {
	var extraLines []string
	estrongRaw := extraMap["eStrongContextSpecific"]
	estrongSet := map[string]bool{}
	var estrongEntries []string
	for _, e := range strings.Split(estrongRaw, ",") {
		e = strings.TrimSpace(e)
		if e != "" {
			estrongSet[e] = true
			estrongEntries = append(estrongEntries, e)
		}
	}
	var lexEntries []string
	for _, e := range strings.Split(lexicalEntry, ",") {
		e = strings.TrimSpace(e)
		if e != "" && !((strings.HasPrefix(e, "H") || strings.HasPrefix(e, "G")) && estrongSet[e]) {
			lexEntries = append(lexEntries, e)
		}
	}
	if len(lexEntries) > 0 {
		var links []string
		for _, e := range lexEntries {
			links = append(links, fmt.Sprintf(`<ref onclick="emitEvent('wd', ['%s']); return false;">%s</ref>`, e, e))
		}
		extraLines = append(extraLines, strings.Join(links, ", "))
	}
	if len(estrongEntries) > 0 {
		var links []string
		for _, e := range estrongEntries {
			links = append(links, fmt.Sprintf(`<ref onclick="emitEvent('wd', ['%s']); return false;">%s</ref>`, e, e))
		}
		extraLines = append(extraLines, strings.Join(links, ", "))
	}
	for _, lexName := range []string{"BDAG", "LSJ", "HALOT", "CHALOT", "BDBE"} {
		if !available[lexName] {
			continue
		}
		raw := extraMap[lexName+"ContextSpecific"]
		if raw == "" {
			continue
		}
		var links []string
		for _, e := range strings.Split(raw, ",") {
			e = strings.TrimSpace(e)
			if e != "" {
				links = append(links, fmt.Sprintf(`<ref onclick="emitEvent('wd', ['%s:::%s']); return false;">%s</ref>`, lexName, e, e))
			}
		}
		if len(links) > 0 {
			extraLines = append(extraLines, strings.Join(links, ", "))
		}
	}
	return extraLines
}

// morphLexiconLine looks up one original-language word and returns its lexicon links.
// hebrew selects the Hebrew morphology row (Book < 40). A Septuagint word uses the Septuagint file as given.
func morphLexiconLine(dbPath string, wordID int, hebrew bool, available map[string]bool) string {
	if dbPath == "" || wordID < 1 {
		return ""
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return ""
	}
	extraCols := []string{"eStrongContextSpecific", "BDAGContextSpecific", "LSJContextSpecific", "HALOTContextSpecific", "CHALOTContextSpecific", "BDBEContextSpecific"}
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
	if !present["LexicalEntry"] {
		return ""
	}
	var presentExtras []string
	for _, col := range extraCols {
		if present[col] {
			presentExtras = append(presentExtras, col)
		}
	}
	cols := "COALESCE(LexicalEntry, '')"
	for _, col := range presentExtras {
		cols += ", COALESCE(" + col + ", '')"
	}
	cond := "WordID=?"
	if hebrew {
		cond = "WordID=? AND Book < 40"
	}
	q := fmt.Sprintf("SELECT %s FROM morphology WHERE %s LIMIT 1", cols, cond)
	var lexical string
	extraVals := make([]string, len(presentExtras))
	dest := []any{&lexical}
	for i := range extraVals {
		dest = append(dest, &extraVals[i])
	}
	if err := conn.QueryRow(q, wordID).Scan(dest...); err != nil {
		return ""
	}
	extraMap := map[string]string{}
	for i, col := range presentExtras {
		extraMap[col] = extraVals[i]
	}
	lines := lexiconLinkLines(lexical, extraMap, available)
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, ", ")
}

func getBNData(word, dbPath string) *TooltipData {
	parts := strings.SplitN(word, ",", 6)
	if len(parts) < 6 || dbPath == "" {
		return nil
	}
	b, _ := strconv.Atoi(parts[2])
	c, _ := strconv.Atoi(parts[3])
	v, _ := strconv.Atoi(parts[4])
	id := parts[5]

	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil
	}
	var note string
	if err := conn.QueryRow("SELECT Note FROM Notes WHERE Book=? AND Chapter=? AND Verse=? AND ID=?", b, c, v, id).Scan(&note); err != nil {
		return nil
	}
	if strings.Contains(note, "\u2009") || strings.Contains(note, "\u2007") || strings.Contains(note, "\u202f") || strings.Contains(note, "\u00a0") {
		note = strings.NewReplacer("\u2009", " ", "\u2007", " ", "\u202f", " ", "\u00a0", " ").Replace(note)
	}
	note = parser.NewVerseParser("eng").ParseText(note)
	note = linkNoteSameBookRefs(note, b)
	note = linkCitationContinuations(note)
	if strings.Contains(note, `<ref onclick='document.title="BIBLE:::`) {
		p := parser.NewVerseParser("eng")
		note = ubaCmdRe.ReplaceAllStringFunc(note, func(m string) string {
			sub := ubaCmdRe.FindStringSubmatch(m)
			if len(sub) > 1 {
				refs := p.ExtractAllReferences(sub[1], false)
				if len(refs) > 0 {
					return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">`, refs[0].Book, refs[0].Chapter, refs[0].Verse)
				}
			}
			return m
		})
	}
	note = finishVerseNote(note)
	return &TooltipData{Description: note}
}

// finishVerseNote drops the navigation footer and any picture that points at a
// missing Images folder. A scripture reference inside the note stays a link.
// noteSameBookRe links a footnote that points at another verse of the same book,
// such as "In 9:11", "see 31:10", "see also 20:16", "compare 18:10", "also 14:26",
// "cf. 1:14", or "(11:1)". "Ch 3:31 in Aram" is an alternate numbering and is left plain.
var noteSameBookRe = regexp.MustCompile(`(?i)(?:\b(?:also\s+)?(?:in|see(?:\s+also)?|cf\.|compare)\s+|\balso\s+|\()(\d{1,3}):(\d{1,3})(?:\s*[-–]\s*(\d{1,3}))?`)

func linkNoteSameBookRefs(content string, book int) string {
	if book < 1 || !strings.Contains(content, ":") || parser.GetChaptersCount(book) < 1 {
		return content
	}
	matches := noteSameBookRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideLinkOrTag(content, m[2]) {
			continue
		}
		prev := content[max(0, m[2]-4):m[2]]
		if strings.Contains(strings.ToLower(prev), "ch") {
			continue
		}
		chapter, _ := strconv.Atoi(content[m[2]:m[3]])
		verse, _ := strconv.Atoi(content[m[4]:m[5]])
		if chapter < 1 || chapter > parser.GetChaptersCount(book) || !verseInBook(book, chapter, verse) {
			continue
		}
		labelEnd := m[5]
		if m[6] >= 0 && (m[7] == len(content) || content[m[7]] != ':') {
			endVerse, _ := strconv.Atoi(content[m[6]:m[7]])
			if verseInBook(book, chapter, endVerse) {
				labelEnd = m[7]
			}
		}
		b.WriteString(content[last:m[2]])
		fmt.Fprintf(&b, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, content[m[2]:labelEnd])
		last = labelEnd
	}
	b.WriteString(content[last:])
	return b.String()
}

// finishVerseNote drops the navigation footer and any picture that points at a
// missing Images folder. A scripture reference inside the note stays a link.
func finishVerseNote(note string) string {
	note = rewriteStudyNoteRefs(note)
	note = rewriteBookCodeLinks(note)
	note = rewriteLinkEvents(note)
	note = studyNoteChromeRe.ReplaceAllString(note, "")
	note = studyScriptRe.ReplaceAllString(note, "")
	note = relativeImgRe.ReplaceAllString(note, "")
	return strings.TrimSpace(note)
}

// FetchStudyArticle loads the book introduction, or a numbered study article,
// stored in the Bible's Notes table at chapter 0 verse 0.
func FetchStudyArticle(dbPath string, book int) string {
	if dbPath == "" || book <= 0 {
		return ""
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return ""
	}
	rows, err := conn.Query(`SELECT Note FROM Notes WHERE Book=? AND Chapter=0 AND Verse=0 AND Note<>''`, book)
	if err != nil {
		return ""
	}
	defer rows.Close()
	var parts []string
	for rows.Next() {
		var note string
		if err := rows.Scan(&note); err != nil {
			continue
		}
		note = strings.TrimSpace(note)
		if note != "" {
			parts = append(parts, note)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return prepareStudyArticle(strings.Join(parts, "\n"))
}

// HasStudyArticle reports whether this Bible stores an introduction or article
// for the given book number.
func HasStudyArticle(dbPath string, book int) bool {
	if dbPath == "" || book <= 0 {
		return false
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return false
	}
	var n int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM Notes WHERE Book=? AND Chapter=0 AND Verse=0 AND Note<>''`, book).Scan(&n); err != nil {
		return false
	}
	return n > 0
}

func prepareStudyArticle(note string) string {
	note = rewriteStudyNoteRefs(note)
	note = rewriteLinkEvents(note)
	note = studyScriptRe.ReplaceAllString(note, "")
	note = relativeImgRe.ReplaceAllString(note, "")
	return strings.TrimSpace(note)
}

var studyRefRe = regexp.MustCompile(`href=['"]C:@(\d+)\s+(\d+):(\d+)(?:-\d+(?::\d+)?)?['"]`)
var studyNoteChromeRe = regexp.MustCompile(`(?s)<center\s+class="TOC">.*?</center>`)
var relativeImgRe = regexp.MustCompile(`(?i)<img\b[^>]*\bsrc="(?:\.\./|Images/)[^"]*"[^>]*>`)

func rewriteStudyNoteRefs(s string) string {
	if !strings.Contains(s, "C:@") {
		return s
	}
	return studyRefRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := studyRefRe.FindStringSubmatch(m)
		if len(sub) != 4 {
			return m
		}
		book, _ := strconv.Atoi(sub[1])
		chapter, _ := strconv.Atoi(sub[2])
		if chapter <= 0 {
			if book <= 0 {
				return m
			}
			return fmt.Sprintf(`href="javascript:void(0)" onclick="emitEvent('studyArticle', [%d]); return false;"`, book)
		}
		return fmt.Sprintf(`href="javascript:void(0)" onclick="emitEvent('cr', [%s,%s,%s]); return false;"`, sub[1], sub[2], sub[3])
	})
}

var memoryImgRe = regexp.MustCompile(`(?i)<img\s+src="memory:img(\d+)\.png"\s*/?>`)

func rewriteUBABibleLinks(s string) string {
	if !strings.Contains(s, "BIBLE:::") {
		return s
	}
	p := parser.NewVerseParser("eng")
	return ubaCmdRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := ubaCmdRe.FindStringSubmatch(m)
		if len(sub) < 2 {
			return m
		}
		refs := p.ExtractAllReferences(sub[1], false)
		if len(refs) == 0 || refs[0].Book <= 0 || refs[0].Chapter <= 0 {
			return m
		}
		verse := refs[0].Verse
		if verse <= 0 {
			verse = 1
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">`, refs[0].Book, refs[0].Chapter, verse)
	})
}

func rewriteBookChapterLinks(s string) string {
	if !strings.Contains(s, "BOOK:::") {
		return s
	}
	return bookCmdRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := bookCmdRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		book, chapter, ok := strings.Cut(parts[1], ":::")
		book, chapter = strings.TrimSpace(book), strings.TrimSpace(chapter)
		if !ok || book == "" || chapter == "" {
			return m
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('book', ['%s', '%s']); return false;">`, jsArg(book), jsArg(chapter))
	})
}

func jsArg(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `'`, `\'`)
	return s
}

// lxxMaccRe matches a Septuagint citation stored as &amp;4Ma;10.5 in Liddell and Scott.
var lxxMaccRe = regexp.MustCompile(`&amp;([1-4])Ma;(\d{1,3})\.(\d{1,3})`)

// lxxEsdrasRe matches 1Es.6.32 and 2Es.9.2, including one written after <LXX>.
var lxxEsdrasRe = regexp.MustCompile(`([^A-Za-z0-9])?([12])Es\.(\d{1,3})\.(\d{1,3})`)

func linkLXXMaccabees(s string) string {
	if strings.Contains(s, "Ma;") {
		books := map[string]int{"1": 81, "2": 82, "3": 83, "4": 84}
		s = lxxMaccRe.ReplaceAllStringFunc(s, func(m string) string {
			p := lxxMaccRe.FindStringSubmatch(m)
			if len(p) != 4 {
				return m
			}
			book := books[p[1]]
			chapter, _ := strconv.Atoi(p[2])
			verse, _ := strconv.Atoi(p[3])
			if !lxxVerseOK(book, chapter, verse) {
				return m
			}
			return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s Macc. %d:%d</ref>`, book, chapter, verse, p[1], chapter, verse)
		})
	}
	if strings.Contains(s, "Es.") {
		s = linkLXXEsdras(s)
	}
	if strings.Contains(strings.ToLower(s), "lxx") {
		s = linkLXXPrefixedBooks(s)
	}
	return s
}

// lxxPrefixedBookRe matches a Septuagint citation written right after Lxx, such as LxxIs.12.6.
// Isaeus is also abbreviated Is., so the Lxx mark is required.
var lxxPrefixedBookRe = regexp.MustCompile(`(?i)(^|[^A-Za-z0-9])Lxx(?:</span>)?\s*(?:<LXX>)?\s*([1-4]?[A-Za-z]{2,12})\.(\d{1,3})\.(\d{1,3})`)

func linkLXXPrefixedBooks(s string) string {
	matches := lxxPrefixedBookRe.FindAllStringSubmatchIndex(s, -1)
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
		book, ok := parser.LookupBook(name)
		if !ok || book == 76 || book == 77 {
			continue
		}
		chapter, _ := strconv.Atoi(s[m[6]:m[7]])
		verse, _ := strconv.Atoi(s[m[8]:m[9]])
		if !lxxVerseOK(book, chapter, verse) {
			continue
		}
		b.WriteString(s[last:m[4]])
		fmt.Fprintf(&b, `<ref onclick="bcv(%d,%d,%d)">%s. %d:%d</ref>`, book, chapter, verse, parser.GetBookName(book, "eng", false), chapter, verse)
		last = m[1]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

func lxxInsideRef(s string, at int) bool {
	if at > len(s) {
		at = len(s)
	}
	// A citation inside an unclosed tag, such as a story-source address, is not a new link.
	if lt := strings.LastIndex(s[:at], "<"); lt >= 0 && lt > strings.LastIndex(s[:at], ">") {
		return true
	}
	lower := strings.ToLower(s[:at])
	open := strings.LastIndex(lower, "<ref")
	if open >= 0 && strings.LastIndex(lower, "</ref>") < open {
		return true
	}
	anchor := strings.LastIndex(lower, "<a")
	if anchor < 0 || strings.LastIndex(lower, "</a>") >= anchor {
		return false
	}
	after := anchor + 2
	if after < len(lower) && lower[after] != ' ' && lower[after] != '>' && lower[after] != '\t' && lower[after] != '\n' {
		return false
	}
	tagEnd := strings.IndexByte(s[anchor:], '>')
	if tagEnd < 0 {
		return false
	}
	tag := strings.ToLower(s[anchor : anchor+tagEnd])
	return strings.Contains(tag, "onclick") || strings.Contains(tag, "href='b") || strings.Contains(tag, `href="b`)
}

func linkLXXEsdras(s string) string {
	matches := lxxEsdrasRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last {
			continue
		}
		prefix := ""
		if m[2] >= 0 {
			prefix = s[m[2]:m[3]]
			if prefix == ">" && lxxTagIsLink(s, m[2]) {
				continue
			}
		}
		number := s[m[4]:m[5]]
		book := 76
		if number == "2" {
			book = 77
		}
		chapter, _ := strconv.Atoi(s[m[6]:m[7]])
		verse, _ := strconv.Atoi(s[m[8]:m[9]])
		if !lxxVerseOK(book, chapter, verse) {
			continue
		}
		b.WriteString(s[last:m[0]])
		fmt.Fprintf(&b, `%s<ref onclick="bcv(%d,%d,%d)">%s Esdr. %d:%d</ref>`, prefix, book, chapter, verse, number, chapter, verse)
		last = m[1]
	}
	if last == 0 {
		return s
	}
	b.WriteString(s[last:])
	return b.String()
}

func lxxTagIsLink(s string, gt int) bool {
	lt := strings.LastIndex(s[:gt], "<")
	if lt < 0 {
		return false
	}
	tag := strings.ToLower(s[lt+1 : gt])
	return strings.HasPrefix(tag, "ref") || tag == "a" || strings.HasPrefix(tag, "a ")
}

// thayerFootnoteRe matches Thayer's alternate-number marker, as in <FOOTNOTE:10> (Ps. 39:14>).
var thayerFootnoteRe = regexp.MustCompile(`(?i)<FOOTNOTE:\d+>`)

func repairThayerFootnotes(s string) string {
	if !strings.Contains(strings.ToLower(s), "footnote:") {
		return s
	}
	matches := thayerFootnoteRe.FindAllStringIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last {
			continue
		}
		b.WriteString(s[last:m[0]])
		rest := s[m[1]:]
		pad := 0
		for pad < len(rest) && (rest[pad] == ' ' || rest[pad] == '\t') {
			pad++
		}
		note := rest[pad:]
		if strings.HasPrefix(note, "(") {
			end := strings.Index(note, ")")
			lt := strings.Index(note, "<")
			if end > 0 && (lt < 0 || end < lt) {
				b.WriteString(strings.ReplaceAll(note[:end+1], ">", ""))
				last = m[1] + pad + end + 1
				continue
			}
		}
		last = m[1]
	}
	b.WriteString(s[last:])
	return b.String()
}

func lxxVerseOK(book, chapter, verse int) bool {
	if book < 1 || chapter < 1 || verse < 1 {
		return false
	}
	if n := parser.GetChaptersCount(book); n > 0 && chapter > n {
		return false
	}
	return verseInBook(book, chapter, verse)
}

func rewriteLinkEvents(s string) string {
	s = rewriteUBABibleLinks(s)
	s = rewriteBookChapterLinks(s)
	s = eventLink1Re.ReplaceAllString(s, `$1="emitEvent('$2', [$3]); return false;"`)
	s = eventLink2Re.ReplaceAllString(s, `$1='emitEvent("$2", [$3]); return false;'`)
	if strings.Contains(strings.ToLower(s), "memory:img") {
		s = memoryImgRe.ReplaceAllString(s, `<img style="display:block; max-width:100%;" src="/dbimage/KIT/KIT_img$1.png">`)
	}
	return s
}

var (
	morphSearchRe = regexp.MustCompile(`(?i)(?:<ref onclick="(?:etcbcmorph|rmac)\('([^']*)'\)">([^<]*)</ref>((?:</b>)?(?:</u>)?)\s*)?\[<ref onclick="(searchBook|searchCode)\('([^']*)','([^']*)'\)">search</ref>\]`)
	glossCloseRe  = regexp.MustCompile(`(</[on]tgloss>)`)
	studyScriptRe = regexp.MustCompile(`(?s)<script.*?>.*?</script>`)
	studyImageRe  = regexp.MustCompile(`<img src="getImage\.php\?resource=([A-Za-z0-9]+)&(?:amp;)?id=([^"]+)"\s*/?>`)
	louwRefRe     = regexp.MustCompile(`(?s)<ref0\b[^>]*\sentry="(\d+\.\d+)"[^>]*>(.*?)</ref0>`)
	hebrewRefRe   = regexp.MustCompile(`<reflink>([^<]*\p{Hebrew}[^<]*)</reflink>`)
	// A transliteration may hold a superscript, as in Keil's (e)kad, so the
	// closer is the next span and not the next tag. Robertson's blessing in
	// 2 Corinthians 13 is a Greek sentence of that kind. A span farther off
	// is a later sentence, and the italic stays where it was.
	langSpanRe               = regexp.MustCompile(`(?is)<(lat|heb|grk)>(.{0,180}?)</span>`)
	dictHrefRe               = regexp.MustCompile(`(?i)<a href="\.\./dictionary/([HG]\d+[a-z]?)\.html">([^<]*)</a>`)
	locationMapRe            = regexp.MustCompile(`(?i)<a\b[^>]*href="\.\./maps/(BL\d+)\.html"[^>]*>([^<]*)</a>`)
	searchDictionaryWordRe   = regexp.MustCompile(`(?i)<ref onclick="searchDictionary\('([A-Za-z0-9]+)'\)">([^<]*)`)
	searchEncyclopediaWordRe = regexp.MustCompile(`(?i)<ref onclick="searchEncyclopedia\('([A-Za-z0-9]+)'\)">([^<]*)</ref>`)
	searchModuleAnchorRe     = regexp.MustCompile(`(?i)<a href="search([A-Z0-9]+)\.html">([^<]*)`)
	searchModuleQueryRe      = regexp.MustCompile(`(?i)<a href="search([A-Z0-9]+)\.html\?[^"]*"[^>]*>([^<]{1,60})</a>`)
	quotedSearchLinkRe       = regexp.MustCompile(`(?i)<a href="search([A-Z0-9]+)\.html\?([^"]*)"([^>]*)>([^<]*)</a>`)
	nestedQuotedSearchRe     = regexp.MustCompile(`(?is)<a href="search([A-Z0-9]+)\.html\?(.*?)"\s*target="_blank">(.*?)</a>`)
	doubledQuoteSearchRe     = regexp.MustCompile(`(?i)<a\s+href="search([A-Z0-9]+)\.html\?"([A-Za-z][^"]{0,40})""[^>]*>"([A-Za-z][^"<]{0,40})"`)
	studyRefLabelRe          = regexp.MustCompile(`(?i)(onclick=(['"])cr\(\d+\s*,\s*\d+\s*,\s*\d+\)['"]>)([^<]*)`)
	searchWindowHeadingRe    = regexp.MustCompile(`(?s)<h1 class="window"><a href="search([A-Z0-9]*)\.html\?(.*?)</a></h1>(\s*<div class="topic">)(.*?)(</div>)`)
	searchTagRe              = regexp.MustCompile(`(?s)<[^>]*>`)
	dictFolderLinkRe         = regexp.MustCompile(`(?i)<a href="dict/(Buck|PrMD)/([^"]+)">([^<]*)</a>`)
	bookCodeHrefRe           = regexp.MustCompile(`(?i)<a href=['"]B:(\d+)\s+(\d+)(?::(\d+))?[^'"]*['"]>([^<]{0,80})</a>`)
	bookCodeLabelVerseRe     = regexp.MustCompile(`^(\d{1,3}):(\d{1,3})\b`)
	crossRefLabelRe          = regexp.MustCompile(`(?i)onclick=(['"])cr\((\d+)\s*,\s*(\d+)\s*,\s*(\d+)\)['"]>([^<]{0,80})`)
	bcv2Re                   = regexp.MustCompile(`(?i)<ref2\s+onclick=['"]bcv2\(\s*\d+\s*,\s*\d+\s*,\s*\d+\s*\)['"]>([^<]{0,80})</ref2>`)
	wisdomLabelRe            = regexp.MustCompile(`(?i)^wisdom\s+(\d+):(\d+)\b`)
	baruchSixRe              = regexp.MustCompile(`(?i)^(?:baruch|bar)\s+6:(\d+)\b`)
	bibleAttrRe              = regexp.MustCompile(`(?i)<a\s+bible=['"][^'"]+['"]>([^<]*)</a>`)
	strongHrefRe             = regexp.MustCompile(`(?i)<a href=['"]S:([HG])(\d+)['"]>(.*?)</a>`)
	ssbookHrefRe             = regexp.MustCompile(`(?i)<a\s+href=["']ssbook:s([gh])ebrew\|(\d+)[^"']*["']>(.*?)</p>`)
	mismatchedFootnoteRe     = regexp.MustCompile(`(?i)<a href="#fn(\d+)" name="ft(\d+)">([^<]*)</a>`)
	personMarkRe             = regexp.MustCompile(`(?is)<exlbp\s+class=["'](\d+)["']\s*>(.*?)</exlbp>`)
	darkInkRe                = regexp.MustCompile(`(?i)(^|[^-\w])(color\s*[:=]\s*["']?)(#000080|#008000|#800000|#808080|#666666|#333333|#000000|#000|#990000|#9a0000|#cc3333|#da3737|#365f91|#2e78c2|#4d80b3|#804db3|#238554|#003300|#006600|#333300|#666600|#330033|#330000|#993300|#008080|black|gray|grey|blue|green|purple|navy)\b`)
	chartFillRe              = regexp.MustCompile(`(?i)background:\s*(#ddddff|#b4ffff|#b4cab4|#ffffb4|#ffb4ff|#b4b4ca|#e2e2e2|#cacaca|#b4ffb4|#b4caca|fuchsia)\b`)
	windowBorderRe           = regexp.MustCompile(`(?i)(border(?:-[a-z]+)?\s*:[^;"]{0,48}?)windowtext`)
	boldThenItalicRe         = regexp.MustCompile(`<b>([^<]*)</i>(</b>)?`)
	italicThenBoldRe         = regexp.MustCompile(`<i>([^<]*)</b></i>`)
)

// PrepareStudyHTML makes a stored article safe to show: lexicon cross-links go
// through emitEvent, embedded pictures load from the local image database, and
// morphology glosses break onto their own line.
func rewriteMorphSearch(s string) string {
	return morphSearchRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := morphSearchRe.FindStringSubmatch(m)
		if len(parts) != 7 || strings.ContainsAny(parts[5]+parts[6], `'"`) {
			return ""
		}
		query := parts[5] + "|@" + parts[6]
		if strings.EqualFold(parts[4], "searchBook") {
			query = parts[6] + ":::" + parts[5] + "|"
		}
		search := fmt.Sprintf(`<ref onclick="emitEvent('morph', ['%s']); return false;">search</ref>`, query)
		if parts[2] == "" {
			return search
		}
		label := parts[2]
		if strings.ContainsAny(label, `'"><`) {
			label = parts[6]
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('morph', ['%s']); return false;">%s</ref>%s %s`, query, label, parts[3], search)
	})
}

func rewriteSearchEncyclopediaWords(s string) string {
	if !strings.Contains(strings.ToLower(s), "searchencyclopedia") {
		return s
	}
	return searchEncyclopediaWordRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := searchEncyclopediaWordRe.FindStringSubmatch(m)
		if len(parts) != 3 {
			return m
		}
		title := strings.TrimSpace(parts[2])
		safe := sanitizeSearchTitle(title)
		if safe == "" {
			return title
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('searchEntry', ['%s', '%s']); return false;">%s</ref>`, strings.ToUpper(parts[1]), safe, title)
	})
}

func rewriteSearchDictionaryWords(s string) string {
	return searchDictionaryWordRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := searchDictionaryWordRe.FindStringSubmatch(m)
		if len(parts) != 3 {
			return m
		}
		title, rest := dictionaryAnchorTitle(parts[2])
		if title == "" {
			title, rest = leadingEntryName(parts[2])
		}
		safe := sanitizeSearchTitle(title)
		if safe == "" {
			return parts[2]
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('searchEntry', ['%s', '%s']); return false;">%s</ref>%s`, strings.ToUpper(parts[1]), safe, title, rest)
	})
}

// rewriteSearchModuleLinks turns Fausset and American Tract cross-links into
// dictionary lookups. The stored form is an anchor such as
// <a href="searchFAU.html">KORAH, often wrapped in a searchDictionary ref that
// names only the module. The word itself is the entry to open.
// preferFullerRefLabels keeps a citation that the topic copy shortened.
// Buck's Paradise article prints "1-56" where the heading copy still says Luke 23:1-56.
func preferFullerRefLabels(full, topic string) string {
	if !strings.Contains(topic, "cr(") || !strings.Contains(full, "cr(") {
		return topic
	}
	labels := map[string]string{}
	for _, parts := range studyRefLabelRe.FindAllStringSubmatch(full, -1) {
		if len(parts) == 4 && len(parts[3]) > len(labels[parts[1]]) {
			labels[parts[1]] = parts[3]
		}
	}
	if len(labels) == 0 {
		return topic
	}
	return studyRefLabelRe.ReplaceAllStringFunc(topic, func(m string) string {
		parts := studyRefLabelRe.FindStringSubmatch(m)
		if len(parts) != 4 {
			return m
		}
		better := labels[parts[1]]
		if len(better) > len(parts[3]) && strings.HasSuffix(better, parts[3]) {
			return parts[1] + better
		}
		return m
	})
}

// repairQuotedSearchLinks opens a dictionary see-also whose quotation mark
// closed the address early. Fausset's Altar link had swallowed "were simply
// projections", and Bithiah was searched as the gloss "daughter of Jehovah".
func repairQuotedSearchLinks(s string) string {
	if !strings.Contains(s, ".html?") && !strings.Contains(s, ".HTML?") {
		return s
	}
	s = doubledQuoteSearchRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := doubledQuoteSearchRe.FindStringSubmatch(m)
		if len(parts) != 4 || !strings.EqualFold(parts[2], parts[3]) {
			return m
		}
		safe := sanitizeSearchTitle(parts[3])
		if safe == "" {
			return m
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('searchEntry', ['%s', '%s']); return false;">%s</ref>`, strings.ToUpper(parts[1]), safe, parts[3])
	})
	s = quotedSearchLinkRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := quotedSearchLinkRe.FindStringSubmatch(m)
		if len(parts) != 5 {
			return m
		}
		label, rest, ok := splitQuotedSearch(parts[2], parts[4])
		safe := sanitizeSearchTitle(label)
		if !ok || safe == "" || strings.ContainsAny(safe, "<>") {
			return m
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('searchEntry', ['%s', '%s']); return false;">%s</ref>%s`, strings.ToUpper(parts[1]), safe, label, rest)
	})
	return nestedQuotedSearchRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := nestedQuotedSearchRe.FindStringSubmatch(m)
		if len(parts) != 4 || !strings.Contains(parts[3], "<") {
			return m
		}
		label, rest, ok := splitNestedQuotedSearch(parts[2], parts[3])
		safe := sanitizeSearchTitle(label)
		if !ok || safe == "" {
			// "the first" in Acts 3:26 is the verse's wording, not a dictionary title.
			// The verse citation inside the link still has to open.
			return parts[3]
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('searchEntry', ['%s', '%s']); return false;">%s</ref>%s`, strings.ToUpper(parts[1]), safe, label, rest)
	})
}

// splitNestedQuotedSearch separates a see-also whose link text holds a verse
// citation. "Abyss on the bottomless pit" opens Abyss and leaves the verse.
func splitNestedQuotedSearch(query, body string) (label, rest string, ok bool) {
	entry := strings.TrimSpace(query)
	low := strings.ToLower(entry)
	for _, sep := range []string{" means", " on", " with"} {
		if i := strings.Index(low, sep); i > 0 {
			entry = strings.TrimSpace(entry[:i])
			break
		}
	}
	entry = strings.Trim(entry, `"'`)
	if entry == "" || strings.ContainsAny(entry, `"'<>`) || len(entry) > 40 {
		return "", "", false
	}
	head := body
	if cut := strings.Index(body, "<"); cut >= 0 {
		head = body[:cut]
	}
	if len(head) < len(entry) || !strings.EqualFold(head[:len(entry)], entry) {
		return "", "", false
	}
	return head[:len(entry)], body[len(entry):], true
}

func quotedSearchHeadword(visible string) string {
	visible = strings.Trim(strings.TrimSpace(visible), `"'`)
	if visible == "" || len(visible) > 40 || strings.ContainsAny(visible, "()<>") {
		return ""
	}
	for _, r := range visible {
		if r == ' ' || r == '-' || r == '\'' {
			continue
		}
		if !unicode.IsLetter(r) {
			return ""
		}
	}
	return visible
}

func splitQuotedSearch(query, visible string) (label, rest string, ok bool) {
	query = strings.TrimSpace(query)
	visible = strings.TrimSpace(visible)
	if query == "" && visible == "" {
		return "", "", false
	}
	if query == "" {
		if i := strings.Index(visible, ":"); i > 0 {
			return strings.TrimSpace(visible[:i]), visible[i:], true
		}
		return visible, "", true
	}
	if len(query) > 48 {
		return "", "", false
	}
	entry := query
	low := strings.ToLower(query)
	for _, sep := range []string{" means", " on", " with"} {
		if i := strings.Index(low, sep); i > 0 {
			entry = strings.TrimSpace(query[:i])
			break
		}
	}
	entry = strings.Trim(entry, `"'`)
	if entry == "" || strings.ContainsAny(entry, "<>") {
		return "", "", false
	}
	if len(visible) >= len(entry) && strings.EqualFold(visible[:len(entry)], entry) {
		label = visible[:len(entry)]
		rest = visible[len(entry):]
	} else if head := quotedSearchHeadword(visible); head != "" {
		// Vine stores the gloss in the address and the entry as the link text.
		// CONFIDENT opens CONFIDENT, not "Confidence (Noun, or Verb".
		return head, "", true
	} else {
		return entry, "", true
	}
	if strings.HasPrefix(rest, `"`) && len(rest) > 1 && strings.ContainsRune(" (,.;:", rune(rest[1])) {
		rest = rest[1:]
	}
	if strings.Trim(rest, `" `) == "" {
		rest = ""
	} else if strings.HasSuffix(rest, ` "`) {
		rest = strings.TrimRight(rest[:len(rest)-1], " ")
	}
	return label, rest, true
}

func rewriteSearchModuleLinks(s string) string {
	s = repairSearchModuleHeadings(s)
	s = repairQuotedSearchLinks(s)
	lower := strings.ToLower(s)
	if !strings.Contains(lower, "searchdictionary") && !strings.Contains(lower, ".html") {
		return s
	}
	s = rewriteSearchDictionaryWords(s)
	s = searchModuleAnchorRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := searchModuleAnchorRe.FindStringSubmatch(m)
		if len(parts) != 3 {
			return m
		}
		title, rest := dictionaryAnchorTitle(parts[2])
		safe := sanitizeSearchTitle(title)
		if safe == "" {
			return parts[2]
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('searchEntry', ['%s', '%s']); return false;">%s</ref>%s`, strings.ToUpper(parts[1]), safe, title, rest)
	})
	return searchModuleQueryRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := searchModuleQueryRe.FindStringSubmatch(m)
		if len(parts) != 3 {
			return m
		}
		title, _ := dictionaryAnchorTitle(parts[2])
		safe := sanitizeSearchTitle(title)
		if safe == "" {
			return m
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('searchEntry', ['%s', '%s']); return false;">%s</ref>`, strings.ToUpper(parts[1]), safe, title)
	})
}

// repairSearchModuleHeadings restores a dictionary or encyclopedia title whose
// link was split by a quotation mark. Buck's Absolution article is stored as
// one href, and the quote in John 20:23 closes that href, so the heading began
// at "John 20:23" and the opening sentence never appeared. Kitto's Chestnut-Tree
// article and the Messiah article in the Dictionary of Christ and the Gospels
// put the opening inside the same kind of link. A short heading is the entry
// name. A heading that swallowed the definition keeps the name, and an opening
// that is not already in the article is placed back in front of it.
func repairSearchModuleHeadings(s string) string {
	if !strings.Contains(strings.ToLower(s), "<h1") || !strings.Contains(strings.ToLower(s), ".html") {
		return s
	}
	return searchWindowHeadingRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := searchWindowHeadingRe.FindStringSubmatch(m)
		if len(parts) != 6 {
			return m
		}
		label, safe := searchHeadingTitle(parts[2])
		if safe == "" {
			return m
		}
		module := strings.ToUpper(parts[1])
		var heading string
		if module == "" {
			heading = `<h1 class="window">` + label + `</h1>`
		} else {
			heading = fmt.Sprintf(`<h1 class="window"><ref onclick="emitEvent('searchEntry', ['%s', '%s']); return false;">%s</ref></h1>`, module, safe, label)
		}
		visible := parts[2]
		if i := strings.LastIndex(strings.ToLower(parts[2]), `target="_blank">`); i >= 0 {
			visible = parts[2][i+len(`target="_blank">`):]
		}
		topic := preferFullerRefLabels(visible, parts[4])
		plain := strings.TrimSpace(searchTagRe.ReplaceAllString(topic, ""))
		if len(plain) < 40 {
			topic = visible
		} else if openingMissing(visible, topic) {
			topic = visible + topic
		}
		return heading + parts[3] + topic + parts[5]
	})
}

func searchHeadingTitle(payload string) (label, safe string) {
	visible := payload
	if i := strings.LastIndex(strings.ToLower(payload), `target="_blank">`); i >= 0 {
		visible = payload[i+len(`target="_blank">`):]
	}
	plain := strings.Join(strings.Fields(searchTagRe.ReplaceAllString(visible, " ")), " ")
	plain = strings.Trim(plain, `"' .,;:`)
	if plain == "" {
		return "", ""
	}
	if len(plain) > 80 {
		if i := strings.Index(visible, "<"); i > 0 {
			prefix := strings.Trim(strings.TrimSpace(visible[:i]), `"' .,;:`)
			if prefix != "" {
				plain = prefix
			}
		}
		if len(plain) > 80 {
			word, _, _ := strings.Cut(plain, " ")
			plain = strings.Trim(word, `"'.,;:`)
		}
	}
	return plain, sanitizeSearchTitle(plain)
}

// openingMissing reports that the heading holds the start of the article and
// the topic div starts later.
func openingMissing(payload, topic string) bool {
	opening := strings.ToLower(strings.Join(strings.Fields(searchTagRe.ReplaceAllString(payload, " ")), " "))
	if len(opening) > 60 {
		opening = opening[:60]
	}
	if len(opening) < 40 {
		return false
	}
	body := strings.ToLower(strings.Join(strings.Fields(searchTagRe.ReplaceAllString(topic, " ")), " "))
	return !strings.HasPrefix(body, opening)
}

func sanitizeSearchTitle(title string) string {
	title = strings.NewReplacer(`"`, "", `'`, "", `\`, "").Replace(title)
	return strings.TrimSpace(title)
}

func rewriteDictionaryFolderLinks(s string) string {
	if !strings.Contains(s, `href="dict/`) {
		return s
	}
	folders := map[string]string{"buck": "BUC", "prmd": "PMD"}
	return dictFolderLinkRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := dictFolderLinkRe.FindStringSubmatch(m)
		if len(parts) != 4 {
			return m
		}
		module := folders[strings.ToLower(parts[1])]
		title := strings.Trim(strings.TrimSpace(parts[3]), " ;,.")
		if title == "" {
			title = strings.TrimSpace(parts[2])
		}
		if module == "" || title == "" || strings.ContainsAny(title, `'"\`) || len(title) > 80 {
			return m
		}
		label := strings.TrimSpace(parts[3])
		if label == "" {
			label = title
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('searchEntry', ['%s', '%s']); return false;">%s</ref>`, module, title, label)
	})
}

var hastingsSectionRe = regexp.MustCompile(`(?i)\s+\d+(?:\s*\([^)]*\))?$`)

type hastingsIndex struct {
	exact    map[string]string
	comma    map[string]string
	plain    map[string]string
	commaAmb map[string]bool
	plainAmb map[string]bool
}

var (
	hastingsOnce    sync.Once
	hastingsCache   hastingsIndex
	hastingsTitleRe = regexp.MustCompile(`searchEntry\("HAS", "([^"]+)"\)`)
	hastingsSeeRe   = regexp.MustCompile(`(?is)<a href="dict/Hastings://[^"]*">(.*?)</a>`)
	hastingsVerseRe = regexp.MustCompile(`(?i)(?:cr|bcv)\((\d+),(\d+),(\d+)\)">([^<]*)`)
)

// rewriteHastingsSeeLinks opens a Hastings cross-reference that was stored as
// dict/Hastings://Love. Beloved opens Love, Lover, Lovely, Beloved. "Diamond
// below" and "Gazelle 2" open those articles. A link that already holds a
// verse, such as the Sinew note, keeps that verse and drops the broken address.
func rewriteHastingsSeeLinks(s string) string {
	const marker = `<a href="dict/Hastings://`
	if !strings.Contains(s, marker) {
		return s
	}
	index := hastingsTitles()
	s = hastingsSeeRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := hastingsSeeRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		inner := parts[1]
		if strings.Contains(inner, "onclick") || strings.Contains(inner, "emitEvent") {
			return inner
		}
		title := hastingsMatch(index, hastingsHeadword(inner))
		if title == "" {
			return inner
		}
		return `<ref onclick="emitEvent('searchEntry', ['HAS', '` + bookJSString(title) + `']); return false;">` + inner + `</ref>`
	})
	if !strings.Contains(s, marker) {
		return s
	}
	return repairBrokenHastingsSee(s)
}

// repairBrokenHastingsSee drops a Hastings address whose quote was closed by a
// verse link. The Sinew article keeps Genesis 32:32 and the sentence after it.
func repairBrokenHastingsSee(s string) string {
	const marker = `<a href="dict/Hastings://`
	var b strings.Builder
	rest := s
	for {
		i := strings.Index(rest, marker)
		if i < 0 {
			b.WriteString(rest)
			break
		}
		b.WriteString(rest[:i])
		rest = rest[i:]
		end := strings.Index(rest, `</a>`)
		if end < 0 {
			b.WriteString(rest)
			break
		}
		anchor := rest[:end]
		rest = rest[end+len(`</a>`):]
		matches := hastingsVerseRe.FindAllStringSubmatch(anchor, -1)
		if len(matches) == 0 {
			b.WriteString(htmlTagRe.ReplaceAllString(anchor, ""))
			continue
		}
		last := matches[len(matches)-1]
		loc := hastingsVerseRe.FindAllStringSubmatchIndex(anchor, -1)
		tail := anchor[loc[len(loc)-1][1]:]
		tail = strings.TrimPrefix(tail, "</ref>")
		b.WriteString(`<ref onclick="cr(` + last[1] + `,` + last[2] + `,` + last[3] + `)">` + last[4] + `</ref>` + tail)
	}
	return b.String()
}

// unwrapEncyclopediaBibliography turns a Dictionary of the Apostolic Church or
// Dictionary of Christ and the Gospels bibliography back into text. The whole
// list was stored as dict/H-DAC or dict/H-DCG, and a quotation mark closed the
// address early, so the book title disappeared and the footnote sat inside it.
func unwrapEncyclopediaBibliography(s string) string {
	if !strings.Contains(s, "dict/H-DAC://") && !strings.Contains(s, "dict/H-DCG://") {
		return s
	}
	var b strings.Builder
	rest := s
	for {
		i := bibliographyAt(rest)
		if i < 0 {
			b.WriteString(rest)
			break
		}
		b.WriteString(rest[:i])
		scheme := strings.Index(rest[i:], "://")
		if scheme < 0 {
			b.WriteString(rest[i:])
			break
		}
		payloadStart := i + scheme + 3
		payload := rest[payloadStart:]
		n := 24
		if q := strings.IndexByte(payload, '"'); q >= 0 && q < n {
			n = q
		}
		if n > len(payload) {
			n = len(payload)
		}
		if n < 8 {
			b.WriteString(rest[i:payloadStart])
			rest = rest[payloadStart:]
			continue
		}
		prefix := payload[:n]
		bodyAt := strings.Index(rest[payloadStart:], `">`+prefix)
		closeAt := -1
		body := 0
		if bodyAt >= 0 {
			body = payloadStart + bodyAt + 2
			closeAt = bibliographyClose(rest, body)
		}
		if closeAt < 0 {
			b.WriteString(rest[i:payloadStart])
			rest = rest[payloadStart:]
			continue
		}
		b.WriteString(rest[body:closeAt])
		rest = rest[closeAt+len("</a>"):]
	}
	return b.String()
}

func bibliographyAt(s string) int {
	dac := strings.Index(s, `<a href="dict/H-DAC://`)
	dcg := strings.Index(s, `<a href="dict/H-DCG://`)
	if dac < 0 {
		return dcg
	}
	if dcg < 0 || dac < dcg {
		return dac
	}
	return dcg
}

func bibliographyClose(s string, body int) int {
	depth := 1
	j := body
	for j < len(s) {
		nextA := strings.Index(s[j:], "<a ")
		nextC := strings.Index(s[j:], "</a>")
		if nextC < 0 {
			return -1
		}
		if nextA >= 0 && nextA < nextC {
			depth++
			j += nextA + 3
			continue
		}
		depth--
		if depth == 0 {
			return j + nextC
		}
		j += nextC + 4
	}
	return -1
}

func hastingsHeadword(inner string) string {
	plain := html.UnescapeString(htmlTagRe.ReplaceAllString(inner, " "))
	plain = strings.Join(strings.Fields(plain), " ")
	low := strings.ToLower(plain)
	if i := strings.Index(low, " below"); i > 0 {
		plain = strings.TrimSpace(plain[:i])
		low = strings.ToLower(plain)
	}
	if i := strings.Index(low, " under "); i > 0 {
		plain = strings.TrimSpace(plain[:i])
	}
	plain = strings.TrimSpace(hastingsSectionRe.ReplaceAllString(plain, ""))
	return strings.Trim(plain, " .")
}

func hastingsMatch(index hastingsIndex, head string) string {
	if len([]rune(head)) < 3 {
		return ""
	}
	key := strings.ToLower(head)
	if title := index.exact[key]; title != "" {
		return title
	}
	folded := foldHastings(key)
	if !index.plainAmb[folded] {
		if title := index.plain[folded]; title != "" {
			return title
		}
	}
	if index.commaAmb[key] {
		return ""
	}
	return index.comma[key]
}

func foldHastings(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, ",", " ")
	return strings.Join(strings.Fields(s), " ")
}

func hastingsTitles() hastingsIndex {
	hastingsOnce.Do(func() {
		hastingsCache = hastingsIndex{
			exact:    map[string]string{},
			comma:    map[string]string{},
			plain:    map[string]string{},
			commaAmb: map[string]bool{},
			plainAmb: map[string]bool{},
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return
		}
		conn, err := OpenReadOnly(home + "/biblemate/data/data/encyclopedia.data")
		if err != nil {
			return
		}
		rows, err := conn.Query(`SELECT content FROM HAS`)
		if err != nil {
			return
		}
		defer rows.Close()
		commaLists := map[string]map[string]bool{}
		plainLists := map[string]map[string]bool{}
		for rows.Next() {
			var content string
			if err := rows.Scan(&content); err != nil {
				continue
			}
			match := hastingsTitleRe.FindStringSubmatch(content)
			if len(match) != 2 {
				continue
			}
			title := match[1]
			hastingsCache.exact[strings.ToLower(title)] = title
			folded := foldHastings(title)
			if plainLists[folded] == nil {
				plainLists[folded] = map[string]bool{}
			}
			plainLists[folded][title] = true
			if comma := strings.Index(title, ","); comma > 0 {
				key := strings.ToLower(strings.TrimSpace(title[:comma]))
				if commaLists[key] == nil {
					commaLists[key] = map[string]bool{}
				}
				commaLists[key][title] = true
			}
		}
		for key, titles := range commaLists {
			if len(titles) == 1 {
				for title := range titles {
					hastingsCache.comma[key] = title
				}
			} else {
				hastingsCache.commaAmb[key] = true
			}
		}
		for key, titles := range plainLists {
			if len(titles) == 1 {
				for title := range titles {
					hastingsCache.plain[key] = title
				}
			} else {
				hastingsCache.plainAmb[key] = true
			}
		}
	})
	return hastingsCache
}

var (
	storedRefRe     = regexp.MustCompile(`(?i)<a\s+href='ref://(\d+)\.(\d+)\.(\d+);?'>`)
	storedCodeRe    = regexp.MustCompile(`(?i)(?:<a\s+classb>'\s*|a\s+)href='(\d+)\s+(\d+)(?::(\d+))?'>([^<]*)</a>`)
	dottedChapterRe = regexp.MustCompile(`(?i)<a\s+href='(\d+)\.(\d+):-\d+'>([^<]*)</a>`)
	fileFootnoteRe  = regexp.MustCompile(`(?i)href="[^"]+\.htm#(_ftnref\d+)"`)
	// footnoteMarkerRe is a Lange note mark whose jump was saved under a
	// different number. The mark for 16 points at footnote 1, while footnote
	// 16 is in the same chapter.
	footnoteMarkerRe = regexp.MustCompile(`(?i)<a name="(_ftnref(\d+))" id="(_ftnref\d+)"></a>(?:</span>)?<sup><a href="#(_ftn\d+)"`)
	bookIntroRe      = regexp.MustCompile(`(?i)href='book://[A-Za-z]+\.(\d+)'`)
)

// repairStoredVerseAddresses opens a commentary address that was saved as a
// link instead of a verse event. ref://5.30.16 is Deuteronomy 30:16. A code
// such as 520 2:3 uses the cross-reference book numbers. 19.115:-18 opens
// Psalm 115, the chapter named before the broken tail.
func repairStoredVerseAddresses(s string) string {
	if strings.Contains(s, "ref://") {
		s = storedRefRe.ReplaceAllStringFunc(s, func(m string) string {
			parts := storedRefRe.FindStringSubmatch(m)
			if len(parts) != 4 {
				return m
			}
			book, _ := strconv.Atoi(parts[1])
			chapter, _ := strconv.Atoi(parts[2])
			verse, _ := strconv.Atoi(parts[3])
			if chapter < 1 || parser.GetChaptersCount(book) < chapter || !verseInBook(book, chapter, verse) {
				return m
			}
			return fmt.Sprintf(`</ref><ref onclick="bcv(%d,%d,%d)">`, book, chapter, verse)
		})
	}
	if !strings.Contains(s, "href='") {
		return s
	}
	s = storedCodeRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := storedCodeRe.FindStringSubmatch(m)
		if len(parts) != 5 {
			return m
		}
		book := staticdata.Get().CRBooks[parts[1]]
		chapter, _ := strconv.Atoi(parts[2])
		verse := 1
		if parts[3] != "" {
			verse, _ = strconv.Atoi(parts[3])
		}
		if book < 1 || chapter < 1 || parser.GetChaptersCount(book) < chapter || !verseInBook(book, chapter, verse) {
			return m
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, parts[4])
	})
	return dottedChapterRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := dottedChapterRe.FindStringSubmatch(m)
		if len(parts) != 4 {
			return m
		}
		book, _ := strconv.Atoi(parts[1])
		chapter, _ := strconv.Atoi(parts[2])
		if chapter < 1 || parser.GetChaptersCount(book) < chapter || !verseInBook(book, chapter, 1) {
			return m
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,1)">%s</ref>`, book, chapter, parts[3])
	})
}

// repairFileFootnotes turns Lange's return link, stored as a missing chapter
// file plus a hash, into a jump to the marker in the chapter already open.
func repairFileFootnotes(s string) string {
	if !strings.Contains(s, ".htm#") {
		return s
	}
	return fileFootnoteRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := fileFootnoteRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		id := parts[1]
		if !strings.Contains(s, `id="`+id+`"`) && !strings.Contains(s, `name="`+id+`"`) {
			return m
		}
		return `href="#` + id + `"`
	})
}

// repairMisnumberedFootnotes opens the Lange note named by the marker.
// In 2 Samuel 17 the mark for note 16 was stored as a jump to note 1.
// A mark whose number already matches its note is left as it is, and a
// number with no note in the chapter stays unchanged.
func repairMisnumberedFootnotes(s string) string {
	if !strings.Contains(s, "_ftnref") {
		return s
	}
	return footnoteMarkerRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := footnoteMarkerRe.FindStringSubmatch(m)
		if len(parts) != 5 || parts[1] != parts[3] {
			return m
		}
		want := "_ftn" + parts[2]
		if parts[4] == want {
			return m
		}
		if !strings.Contains(s, `id="`+want+`"`) && !strings.Contains(s, `name="`+want+`"`) {
			return m
		}
		return strings.Replace(m, `href="#`+parts[4]+`"`, `href="#`+want+`"`, 1)
	})
}

// repairBookIntroLinks opens a commentary introduction stored in the same
// chapter. book://PHC.34 is the marker v34.0.0 already on the page.
func repairBookIntroLinks(s string) string {
	if !strings.Contains(strings.ToLower(s), "book://") {
		return s
	}
	return bookIntroRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := bookIntroRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		id := "v" + parts[1] + ".0.0"
		if !strings.Contains(s, `id="`+id+`"`) {
			return m
		}
		return `href="#` + id + `"`
	})
}

// repairNamedCrossRefs uses the printed book when a cross-reference code names
// another book. McClintock stores Judges as 720, and 720 is Jude.
func repairNamedCrossRefs(s string) string {
	if !strings.Contains(s, "cr(") {
		return s
	}
	books := staticdata.Get().CRBooks
	return crossRefLabelRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := crossRefLabelRe.FindStringSubmatch(m)
		if len(parts) != 6 {
			return m
		}
		mapped := books[parts[2]]
		if mapped == 0 {
			return m
		}
		chapter, _ := strconv.Atoi(parts[3])
		verse, _ := strconv.Atoi(parts[4])
		if verse < 1 {
			verse = 1
		}
		label := strings.TrimSpace(parts[5])
		named := parser.NewVerseParser("eng").ExtractAllReferences(label, false)
		if len(named) > 0 && named[0].Book > 0 && named[0].Book != mapped && named[0].Chapter == chapter && verseInBook(named[0].Book, chapter, verse) {
			return fmt.Sprintf(`onclick=%scr(%d,%d,%d)%s>%s`, parts[1], named[0].Book, chapter, verse, parts[1], parts[5])
		}
		// "Judges 9" was stored as Jude 1:9. The number is the chapter of Judges.
		if len(named) > 0 && named[0].Book > 0 && named[0].Book != mapped && chapter == 1 && named[0].Chapter == verse && named[0].Chapter > 1 && !strings.Contains(label, ":") {
			target := named[0].Chapter
			count := parser.GetChaptersCount(named[0].Book)
			if (count == 0 || target <= count) && verseInBook(named[0].Book, target, 1) {
				return fmt.Sprintf(`onclick=%scr(%d,%d,1)%s>%s`, parts[1], named[0].Book, target, parts[1], parts[5])
			}
		}
		// "Psalm 151" is its own book. It was stored as Psalm chapter 151.
		if chapter > parser.GetChaptersCount(mapped) {
			if id, ok := parser.LookupBook(label); ok && id != mapped {
				return fmt.Sprintf(`onclick=%scr(%d,1,1)%s>%s`, parts[1], id, parts[1], parts[5])
			}
		}
		return m
	})
}

// repairSecondCanonRefs opens a Thayer citation stored as bcv2. The printed
// name is the book. Baruch 6 is the Epistle of Jeremiah, which this library
// keeps as its own book.
// rewriteBibleAttributeLinks opens a citation stored as <a bible='280 48:13-14'>Sir 48:13-14</a>.
// The attribute uses a numbering scheme that does not match this library, so the printed name is the verse.
func rewriteBibleAttributeLinks(s string) string {
	if !strings.Contains(strings.ToLower(s), "<a bible=") {
		return s
	}
	return bibleAttrRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := bibleAttrRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		label := strings.TrimSpace(parts[1])
		if label == "" || !strings.ContainsFunc(label, unicode.IsLetter) {
			return m
		}
		book, chapter, verse, ok := secondCanonTarget(label)
		if !ok {
			return m
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, parts[1])
	})
}

func repairSecondCanonRefs(s string) string {
	if !strings.Contains(s, "bcv2(") {
		return s
	}
	return bcv2Re.ReplaceAllStringFunc(s, func(m string) string {
		parts := bcv2Re.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		label := strings.TrimSpace(parts[1])
		book, chapter, verse, ok := secondCanonTarget(label)
		if !ok {
			return m
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, label)
	})
}

func secondCanonTarget(label string) (int, int, int, bool) {
	if m := wisdomLabelRe.FindStringSubmatch(label); m != nil {
		chapter, _ := strconv.Atoi(m[1])
		verse, _ := strconv.Atoi(m[2])
		if parser.GetChaptersCount(89) >= chapter && verseInBook(89, chapter, verse) {
			return 89, chapter, verse, true
		}
		return 0, 0, 0, false
	}
	if m := baruchSixRe.FindStringSubmatch(label); m != nil {
		verse, _ := strconv.Atoi(m[1])
		if verseInBook(79, 1, verse) {
			return 79, 1, verse, true
		}
		return 0, 0, 0, false
	}
	named := parser.NewVerseParser("eng").ExtractAllReferences(label, false)
	if len(named) == 0 || named[0].Verse < 1 {
		return 0, 0, 0, false
	}
	ref := named[0]
	if parser.GetChaptersCount(ref.Book) < ref.Chapter || !verseInBook(ref.Book, ref.Chapter, ref.Verse) {
		return 0, 0, 0, false
	}
	return ref.Book, ref.Chapter, ref.Verse, true
}

func rewriteBookCodeLinks(s string) string {
	if !strings.Contains(s, "href='B:") && !strings.Contains(s, `href="B:`) {
		return s
	}
	books := staticdata.Get().CRBooks
	return bookCodeHrefRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := bookCodeHrefRe.FindStringSubmatch(m)
		if len(parts) < 3 {
			return m
		}
		book := books[parts[1]]
		chapter, _ := strconv.Atoi(parts[2])
		verse := 1
		if len(parts) > 3 && parts[3] != "" {
			if n, err := strconv.Atoi(parts[3]); err == nil && n > 0 {
				verse = n
			}
		}
		label := ""
		if len(parts) > 4 {
			label = parts[4]
		}
		// A code such as 90 is 1 Samuel, which has no chapter 36. The printed
		// name in "Isaiah 36:1" is the book the article is citing.
		if book > 0 && chapter > parser.GetChaptersCount(book) && label != "" {
			named := parser.NewVerseParser("eng").ExtractAllReferences(label, false)
			if len(named) > 0 && named[0].Chapter == chapter && parser.GetChaptersCount(named[0].Book) >= chapter {
				book = named[0].Book
				if named[0].Verse > 0 {
					verse = named[0].Verse
				}
			}
		}
		// Psalm 30 has twelve verses. The printed "57:8" was stored as 30:57.
		if book > 0 && !verseInBook(book, chapter, verse) {
			if swapped := bookCodeLabelVerseRe.FindStringSubmatch(strings.TrimSpace(label)); len(swapped) == 3 {
				chapter2, _ := strconv.Atoi(swapped[1])
				verse2, _ := strconv.Atoi(swapped[2])
				if verseInBook(book, chapter2, verse2) {
					chapter, verse = chapter2, verse2
				}
			}
		}
		if book <= 0 || chapter <= 0 {
			return m
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, label)
	})
}

// doubledBookCodeRe matches a chain-reference citation stored as B:B:290 55:6.
// bareBookCodeRe matches the same citation without the B: prefix, as in 530 15:32.
// nestedRefSchemeRe matches a verse whose link was closed by the next citation,
// so Deuteronomy 30:16 sat inside the link for 30:6.
var (
	doubledBookCodeRe = regexp.MustCompile(`(?i)<a href=['"]B:B:(\d+)\s+(\d+):(\d+)['"]>([^<]*)</a>`)
	bareBookCodeRe    = regexp.MustCompile(`(?i)<a href=['"](\d{2,4})\s+(\d+):(\d+)['"]>([^<]*)</a>`)
	nestedRefSchemeRe = regexp.MustCompile(`(?i)<ref onclick="bcv\((\d+),(\d+),(\d+)\)">([^<]{1,48}?);\s*<a href=['"]ref://(\d+)\.(\d+)\.(\d+);['"]>([^<]{1,48})</ref>`)
)

// brokenInlineBookCodeRe matches a chain link whose address swallowed the
// next two verse links, as in the Recovery Version note on Isaiah 53.
// unclosedNestedAnchorRe matches a verse link that opened again before it
// closed, so the rest of the note stayed inside the first link.
var (
	brokenInlineBookCodeRe = regexp.MustCompile(`(?s)<a href='B:\d+\s+(<a href="javascript:void\(0\)" onclick="cr\(\d+,\d+,\d+\)">[^<]*</a>\s*[^<]{0,12}<a href="javascript:void\(0\)" onclick="cr\(\d+,\d+,\d+\)">[^<]*)</a'>>[^<]*</a>`)
	unclosedNestedAnchorRe = regexp.MustCompile(`(?i)(<a href="javascript:void\(0\)" onclick="cr\((\d+),(\d+),(\d+)\)">)([^<]{1,8})(<a href="javascript:void\(0\)" onclick="cr\((\d+),(\d+),(\d+)\)">[^<]*</a>)([^<])`)
)

func repairNestedAnchors(s string) string {
	if strings.Contains(s, "href='B:") {
		s = brokenInlineBookCodeRe.ReplaceAllString(s, "$1</a>")
	}
	if !strings.Contains(s, "<a ") {
		return s
	}
	return unclosedNestedAnchorRe.ReplaceAllStringFunc(s, func(m string) string {
		p := unclosedNestedAnchorRe.FindStringSubmatch(m)
		if len(p) != 11 {
			return m
		}
		if p[5] == "-" && p[2] == p[7] && p[3] == p[8] {
			return `<a href="javascript:void(0)" onclick="cr(` + p[2] + `,` + p[3] + `,` + p[4] + `)">` + p[3] + `:` + p[4] + `-</a>` + p[6] + p[10]
		}
		return p[1] + p[5] + `</a>` + p[6] + p[10]
	})
}

// bareVerseAnchorRe matches a same-book verse whose link lost its address,
// as in the Cambridge Greek Testament’s “note on <a 12:27</a>”.
var bareVerseAnchorRe = regexp.MustCompile(`<a\s+(\d+):(\d+)</a>`)
var nearbyBookRe = regexp.MustCompile(`bcv\((\d+),`)

func repairBareVerseAnchors(s string) string {
	if !strings.Contains(s, "<a ") {
		return s
	}
	matches := bareVerseAnchorRe.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		chapter, _ := strconv.Atoi(s[m[2]:m[3]])
		verse, _ := strconv.Atoi(s[m[4]:m[5]])
		book := 0
		if prev := nearbyBookRe.FindAllStringSubmatch(s[:m[0]], -1); len(prev) > 0 {
			book, _ = strconv.Atoi(prev[len(prev)-1][1])
		}
		label := s[m[2]:m[3]] + ":" + s[m[4]:m[5]]
		b.WriteString(s[last:m[0]])
		if book > 0 && verseInBook(book, chapter, verse) {
			b.WriteString(fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, label))
		} else {
			b.WriteString(label)
		}
		last = m[1]
	}
	b.WriteString(s[last:])
	return b.String()
}

func repairCommentaryCitations(s string) string {
	s = repairNestedAnchors(s)
	s = repairBareVerseAnchors(s)
	if strings.Contains(s, "B:B:") {
		s = doubledBookCodeRe.ReplaceAllStringFunc(s, func(m string) string {
			parts := doubledBookCodeRe.FindStringSubmatch(m)
			if ref := crBookCodeRef(parts[1], parts[2], parts[3], parts[4]); ref != "" {
				return ref
			}
			return m
		})
	}
	if bareBookCodeRe.MatchString(s) {
		s = bareBookCodeRe.ReplaceAllStringFunc(s, func(m string) string {
			parts := bareBookCodeRe.FindStringSubmatch(m)
			if ref := crBookCodeRef(parts[1], parts[2], parts[3], parts[4]); ref != "" {
				return ref
			}
			return m
		})
	}
	if strings.Contains(s, "ref://") {
		s = nestedRefSchemeRe.ReplaceAllStringFunc(s, func(m string) string {
			parts := nestedRefSchemeRe.FindStringSubmatch(m)
			if len(parts) != 9 {
				return m
			}
			book, _ := strconv.Atoi(parts[5])
			chapter, _ := strconv.Atoi(parts[6])
			verse, _ := strconv.Atoi(parts[7])
			if !verseInBook(book, chapter, verse) {
				return m
			}
			return fmt.Sprintf(`<ref onclick="bcv(%s,%s,%s)">%s</ref>; <ref onclick="bcv(%d,%d,%d)">%s</ref>`,
				parts[1], parts[2], parts[3], strings.TrimSpace(parts[4]), book, chapter, verse, parts[8])
		})
	}
	return s
}

func crBookCodeRef(code, chapter, verse, label string) string {
	book := staticdata.Get().CRBooks[code]
	c, _ := strconv.Atoi(chapter)
	v, _ := strconv.Atoi(verse)
	if book <= 0 || !verseInBook(book, c, v) {
		return ""
	}
	return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, c, v, label)
}

func dictionaryAnchorTitle(raw string) (title, rest string) {
	raw = strings.TrimLeft(raw, " \t\r\n")
	body := raw
	tail := ""
	if i := strings.Index(body, ". "); i > 0 && i <= 48 && len(body) > 48 {
		tail = body[i:]
		body = body[:i]
	} else if len(body) > 48 {
		return "", raw
	}
	title = strings.TrimRight(body, " \t;,.")
	if title == "" {
		return "", raw
	}
	return title, body[len(title):] + tail
}

// leadingEntryName keeps the entry when a missing closing tag swallowed the
// following sentence, as in "LADDER, ) promised him" or "EGYPT below as to".
func leadingEntryName(raw string) (title, rest string) {
	raw = strings.TrimLeft(raw, " \t\r\n")
	i := 0
	end := 0
	for i < len(raw) {
		for i < len(raw) && raw[i] == ' ' {
			i++
		}
		start := i
		for i < len(raw) && (raw[i] == '-' || raw[i] == '\'' || (raw[i] >= 'A' && raw[i] <= 'Z') || (raw[i] >= 'a' && raw[i] <= 'z')) {
			i++
		}
		if start == i {
			break
		}
		word := raw[start:i]
		if word[0] < 'A' || word[0] > 'Z' {
			break
		}
		lower := false
		for _, r := range word[1:] {
			if r >= 'a' && r <= 'z' {
				lower = true
				break
			}
		}
		if lower && end > 0 {
			break
		}
		end = i
		if lower {
			break
		}
	}
	if end == 0 {
		return "", raw
	}
	title = strings.TrimSpace(raw[:end])
	return title, raw[end:]
}

// rewriteStrongHrefs opens a Septuagint cross-reference such as S:G2 in the
// Greek lexicon. An internal id such as G70001 has no article, so the link is
// removed and the label stays as text.
func rewriteStrongHrefs(s string) string {
	if !strings.Contains(s, "S:G") && !strings.Contains(s, "S:H") && !strings.Contains(s, "S:g") && !strings.Contains(s, "S:h") {
		return s
	}
	return strongHrefRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := strongHrefRe.FindStringSubmatch(m)
		if len(parts) != 4 {
			return m
		}
		letter := strings.ToUpper(parts[1])
		n, err := strconv.Atoi(parts[2])
		if err != nil || n <= 0 {
			return m
		}
		limit := 8674
		if letter == "G" {
			limit = 5624
		}
		if n > limit {
			return parts[3]
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('lex', ['%s%d']); return false;">%s</ref>`, letter, n, parts[3])
	})
}

// rewriteSSBookLinks opens a Poor Man's Dictionary pointer such as
// ssbook:shebrew|3559. The stored tag never closes, so the number could not
// open the Hebrew lexicon.
func rewriteSSBookLinks(s string) string {
	if !strings.Contains(s, "ssbook:") {
		return s
	}
	return ssbookHrefRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := ssbookHrefRe.FindStringSubmatch(m)
		if len(sub) != 4 {
			return m
		}
		letter := strings.ToUpper(sub[1])
		n, err := strconv.Atoi(sub[2])
		if err != nil || n <= 0 {
			return m
		}
		limit := 8674
		if letter == "G" {
			limit = 5624
		}
		if n > limit {
			return m
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('lex', ['%s%d']); return false;">%s</ref></p>`, letter, n, sub[3])
	})
}

func rewriteStudyImage(s string) string {
	return studyImageRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := studyImageRe.FindStringSubmatch(m)
		if len(parts) != 3 {
			return m
		}
		file := url.PathEscape(parts[1] + "_" + parts[2])
		return fmt.Sprintf(`<img style="display: inline-block; max-width: 100%%;" src="/dbimage/%s/%s"/>`, parts[1], file)
	})
}

func rewriteHebrewReflink(s string) string {
	return hebrewRefRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := hebrewRefRe.FindStringSubmatch(m)
		if len(parts) != 2 || strings.ContainsAny(parts[1], `'"\`) {
			return m
		}
		word := strings.TrimSpace(parts[1])
		if word == "" {
			return m
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('lex', ['BDB:::%s']); return false;">%s</ref>`, word, parts[1])
	})
}

// crossedGreekRe matches a Greek word opened as gu and closed as grk.
// In the Expositor's Greek Testament on Hebrews 10 that close never came,
// so the rest of the note used the Greek type.
var crossedGreekRe = regexp.MustCompile(`(?i)<gu>([^<]{0,40})</grk>`)

func closeLanguageSpans(s string) string {
	if strings.Contains(strings.ToLower(s), "<gu>") && strings.Contains(strings.ToLower(s), "</grk>") {
		s = crossedGreekRe.ReplaceAllString(s, "<grk>$1</grk>")
	}
	lower := strings.ToLower(s)
	if !strings.Contains(lower, "<lat>") && !strings.Contains(lower, "<heb>") && !strings.Contains(lower, "<grk>") {
		return s
	}
	return langSpanRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := langSpanRe.FindStringSubmatch(m)
		if len(parts) != 3 {
			return m
		}
		inner := strings.ToLower(parts[2])
		if strings.Contains(inner, "</lat>") || strings.Contains(inner, "</heb>") || strings.Contains(inner, "</grk>") || strings.Contains(inner, "<lat") || strings.Contains(inner, "<heb") || strings.Contains(inner, "<grk") {
			return m
		}
		return "<" + parts[1] + ">" + parts[2] + "</" + parts[1] + ">"
	})
}

func repairStudyMarkup(s string) string {
	s = repairCrossedEmphasis(s)
	s = closeLanguageSpans(s)
	s = dictHrefRe.ReplaceAllString(s, `<ref onclick="emitEvent('lex', ['$1']); return false;">$2</ref>`)
	s = locationMapRe.ReplaceAllString(s, `<ref onclick="emitEvent('exlbl', ['$1']); return false;">$2</ref>`)
	return s
}

// repairCrossedEmphasis closes a bold heading that was left open, and drops a
// bold close that was written inside an italic phrase. In the Cambridge
// homilies a title such as "THE SONG OF THE BOW" opens bold and then closes
// italic, so the bold runs on into the quotation and the following section.
func repairCrossedEmphasis(s string) string {
	if s == "" || (!strings.Contains(s, "<b>") && !strings.Contains(s, "</b>")) {
		return s
	}
	s = closeBoldAtCrossedItalic(s)
	s = boldThenItalicRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := boldThenItalicRe.FindStringSubmatch(m)
		if len(sub) != 3 || sub[2] != "" {
			return m
		}
		return "<b>" + sub[1] + "</b></i>"
	})
	return italicThenBoldRe.ReplaceAllString(s, "<i>$1</i>")
}

func rewritePersonMarks(s string) string {
	if !strings.Contains(strings.ToLower(s), "<exlbp") {
		return s
	}
	return personMarkRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := personMarkRe.FindStringSubmatch(m)
		if len(parts) != 3 {
			return m
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil || n <= 0 || strings.ContainsAny(parts[2], `'`) {
			return m
		}
		return fmt.Sprintf(`<ref onclick="emitEvent('exlbp', ['BP%s']); return false;">%s</ref>`, parts[1], parts[2])
	})
}

// topicTagRe is a Thayer cross-reference whose headword was stored only in the tag,
// as in <TOPIC:Deep>. referenceWorkRe is the matching source tag.
// bitmapTagRe is a Syriac or Arabic letter stored as a missing picture.
var topicTagRe = regexp.MustCompile(`(?i)<TOPIC:([^>]+)>`)
var referenceWorkRe = regexp.MustCompile(`(?i)<REFERENCE\b[^>]*>`)
var bitmapTagRe = regexp.MustCompile(`(?i)<BITMAP:([A-Za-z]+)[^>]*>`)
var dateTagRe = regexp.MustCompile(`(?i)<DATE\b[^:]*:([^<>]*)>`)
var errorCiteRe = regexp.MustCompile(`(?i)<ERROR\b[^<>]*>`)
var errorOpenRe = regexp.MustCompile(`(?i)<ERROR\b[^<]*`)

func revealTopicTags(s string) string {
	upper := strings.ToUpper(s)
	if !strings.Contains(s, "<TOPIC:") && !strings.Contains(s, "<BITMAP:") && !strings.Contains(upper, "<REFERENCE") && !strings.Contains(upper, "<DATE") && !strings.Contains(upper, "<ERROR") {
		return s
	}
	s = topicTagRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := topicTagRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return ""
		}
		return html.EscapeString(strings.TrimSpace(parts[1]))
	})
	s = bitmapTagRe.ReplaceAllString(s, `<i>$1</i>`)
	s = dateTagRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := dateTagRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return ""
		}
		return html.EscapeString(strings.TrimSpace(parts[1]))
	})
	s = errorCiteRe.ReplaceAllStringFunc(s, func(m string) string {
		colon := strings.Index(m, ":")
		if colon < 0 || colon+1 >= len(m)-1 {
			return ""
		}
		return html.EscapeString(strings.TrimSpace(m[colon+1 : len(m)-1]))
	})
	s = errorOpenRe.ReplaceAllString(s, "")
	return referenceWorkRe.ReplaceAllString(s, "")
}

var studyOutlineHrefRe = regexp.MustCompile(`href="#((?:fn|hd)-[^"]+)"`)
var studyOutlineNameRe = regexp.MustCompile(`(?:id|name)="((?:fn|hd)-[^"]*)"`)
var quotedOutlineAttrRe = regexp.MustCompile(`(href|name)="((?:#)?(?:fn|hd)-)"([^"]*)"([^"]*)"`)

// repairStudyOutlineAnchors points an outline item at the heading it names.
// A missing "the" still matches. A quotation mark that cut the address, or a
// subtitle that was left off the heading, still opens that section when only
// one heading fits. A title that differs by one letter, or only by a period,
// opens that same heading. An item stored on the heading mark matches the
// note with the same words when only one heading fits.
// repairMismatchedFootnoteMarks leaves a bibliography number as text.
// The Dictionary of the Apostolic Church stores Lightfoot's volume as
// <a href="#fn4" name="ft4">4</a>. The article has no footnote 4, so the
// click went nowhere. The 1 in "1/6th" was the same kind of mark.
func repairMismatchedFootnoteMarks(s string) string {
	if !strings.Contains(s, `href="#fn`) || !strings.Contains(s, `name="ft`) {
		return s
	}
	return mismatchedFootnoteRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := mismatchedFootnoteRe.FindStringSubmatch(m)
		if len(parts) != 4 || parts[1] != parts[2] {
			return m
		}
		return parts[3]
	})
}

func repairStudyOutlineAnchors(s string) string {
	if strings.Contains(s, `fn-"`) || strings.Contains(s, `hd-"`) {
		s = quotedOutlineAttrRe.ReplaceAllString(s, `$1="$2$3$4"`)
	}
	if !strings.Contains(s, `href="#fn-`) && !strings.Contains(s, `href="#hd-`) {
		return s
	}
	names := studyOutlineNameRe.FindAllStringSubmatch(s, -1)
	if len(names) == 0 {
		return s
	}
	exact := map[string]struct{}{}
	byKey := map[string][]string{}
	byStem := map[string][]string{}
	var headings []string
	seenHeading := map[string]struct{}{}
	for _, name := range names {
		value := name[1]
		exact[value] = struct{}{}
		key := outlineAnchorKey(value)
		if stem := outlineStem(key); len(stem) >= 4 {
			byStem[stem] = append(byStem[stem], value)
		}
		if !strings.HasPrefix(value, "fn-") || len(key) < 4 {
			continue
		}
		byKey[key] = append(byKey[key], value)
		if len(key) < 24 {
			continue
		}
		if _, ok := seenHeading[value]; ok {
			continue
		}
		seenHeading[value] = struct{}{}
		headings = append(headings, value)
	}
	hrefs := studyOutlineHrefRe.FindAllStringSubmatch(s, -1)
	repl := map[string]string{}
	claims := map[string]int{}
	type prefixWant struct{ href, heading string }
	var wants []prefixWant
	for _, href := range hrefs {
		value := href[1]
		if _, ok := exact[value]; ok {
			continue
		}
		key := outlineAnchorKey(value)
		if target, ok := oneOutlineName(byKey[key]); ok && len(key) >= 4 && target != value {
			repl[value] = target
			continue
		}
		if stem := outlineStem(key); len(stem) >= 4 {
			if target, ok := oneOutlineName(byStem[stem]); ok && target != value {
				repl[value] = target
				continue
			}
		}
		if len(key) >= 18 {
			var near []string
			for other, names := range byKey {
				if other == key || outlineKeyDistance(key, other) != 1 {
					continue
				}
				near = append(near, names...)
			}
			if target, ok := oneOutlineName(near); ok && target != value {
				repl[value] = target
				continue
			}
		}
		if len(key) >= 12 {
			var longer []string
			for _, heading := range headings {
				if strings.HasPrefix(outlineAnchorKey(heading), key+" ") {
					longer = append(longer, heading)
				}
			}
			if target, ok := oneOutlineName(longer); ok {
				repl[value] = target
				continue
			}
		}
		if len(key) < 24 {
			continue
		}
		var shorter []string
		for _, heading := range headings {
			headingKey := outlineAnchorKey(heading)
			if len(headingKey) >= 24 && strings.HasPrefix(key, headingKey+" ") {
				shorter = append(shorter, heading)
			}
		}
		if target, ok := oneOutlineName(shorter); ok {
			claims[target]++
			wants = append(wants, prefixWant{value, target})
		}
	}
	for _, want := range wants {
		if claims[want.heading] == 1 {
			repl[want.href] = want.heading
		}
	}
	if len(repl) == 0 {
		return s
	}
	return studyOutlineHrefRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := studyOutlineHrefRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		target, ok := repl[parts[1]]
		if !ok {
			return m
		}
		return `href="#` + html.EscapeString(target) + `"`
	})
}

func oneOutlineName(values []string) (string, bool) {
	seen := map[string]struct{}{}
	only := ""
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		if only != "" {
			return "", false
		}
		only = value
	}
	return only, only != ""
}

func outlineKeyDistance(a, b string) int {
	ar, br := []rune(a), []rune(b)
	if d := len(ar) - len(br); d > 1 || d < -1 {
		return 2
	}
	prev := make([]int, len(br)+1)
	for j := range prev {
		prev[j] = j
	}
	for i, ca := range ar {
		cur := make([]int, len(br)+1)
		cur[0] = i + 1
		for j, cb := range br {
			cost := 1
			if ca == cb {
				cost = 0
			}
			del, ins, sub := prev[j+1]+1, cur[j]+1, prev[j]+cost
			cur[j+1] = del
			if ins < cur[j+1] {
				cur[j+1] = ins
			}
			if sub < cur[j+1] {
				cur[j+1] = sub
			}
		}
		prev = cur
	}
	return prev[len(br)]
}

func outlineStem(key string) string {
	if strings.HasPrefix(key, "fn ") {
		return key[3:]
	}
	if strings.HasPrefix(key, "hd ") {
		return key[3:]
	}
	return ""
}

func outlineAnchorKey(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	word := strings.Builder{}
	flush := func() {
		w := word.String()
		word.Reset()
		if w == "" || w == "a" || w == "an" || w == "the" {
			return
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(w)
	}
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			word.WriteRune(r)
			continue
		}
		flush()
	}
	flush()
	return b.String()
}

// An acute accent in McClintock was stored as the letters of an HTML code, and a
// final sigma was stored as a Latin v. ςσυπv and ς\x8bσυπς were wrappers around the word.
var greekAcuteReplacer = strings.NewReplacer(
	"α\u1fceλτ\u037e", "ά",
	"ε\u1fceλτ\u037e", "έ",
	"η\u1fceλτ\u037e", "ή",
	"ι\u1fceλτ\u037e", "ί",
	"ο\u1fceλτ\u037e", "ό",
	"υ\u1fceλτ\u037e", "ύ",
	"ω\u1fceλτ\u037e", "ώ",
)

var mccGreekTagRe = regexp.MustCompile(`(?s)(<grk>)(.*?)(</grk>)`)

func repairMcClintockGreek(s string) string {
	// The same broken accent appears in Greek that was left outside the Greek tags.
	if strings.Contains(s, "\u1fce") {
		s = greekAcuteReplacer.Replace(s)
		s = strings.ReplaceAll(s, "\u1fceαμπ\u037e", "")
	}
	s = repairGreekDatives(s)
	if !strings.Contains(s, "<grk>") {
		return s
	}
	if !strings.Contains(s, "v") && !strings.Contains(s, "\u1fce") && !strings.Contains(s, "\u008b") && !strings.Contains(s, "^^") && !strings.Contains(s, "\u1fbf") && !strings.Contains(s, "\u1ffe") && !strings.Contains(s, "\u1fdf") {
		return s
	}
	return mccGreekTagRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := mccGreekTagRe.FindStringSubmatch(m)
		if len(parts) != 4 {
			return m
		}
		return parts[1] + repairGreekInner(parts[2]) + parts[3]
	})
}

func repairGreekCarets(s string) string {
	if !strings.Contains(s, "^^") {
		return s
	}
	rs := []rune(s)
	var b strings.Builder
	for i := 0; i < len(rs); {
		// ἐν ᾧ keeps the omega. Inside a word, as in Κύριος, the same mark is upsilon.
		if i+3 < len(rs) && rs[i] == 'ω' && rs[i+1] == '^' && rs[i+2] == '^' && rs[i+3] == '\u1fdf' {
			if i > 0 && unicode.IsLetter(rs[i-1]) && unicode.Is(unicode.Greek, rs[i-1]) {
				b.WriteRune('ύ')
			} else {
				b.WriteRune('ᾧ')
			}
			i += 4
			continue
		}
		if i+2 < len(rs) && rs[i+1] == '^' && rs[i+2] == '^' && i+3 < len(rs) && unicode.IsLetter(rs[i+3]) && unicode.Is(unicode.Greek, rs[i+3]) {
			switch rs[i] {
			case 'η':
				b.WriteRune('ἦ')
				i += 3
				continue
			case 'ι':
				b.WriteRune('ῖ')
				i += 3
				continue
			}
		}
		b.WriteRune(rs[i])
		i++
	}
	return b.String()
}

func repairGreekBreathings(s string) string {
	if !strings.Contains(s, "\u1fbf") && !strings.Contains(s, "\u1ffe") {
		return s
	}
	psili := map[rune]rune{'Α': 'Ἀ', 'Ε': 'Ἐ', 'Η': 'Ἠ', 'Ι': 'Ἰ', 'Ο': 'Ὀ', 'Ω': 'Ὠ'}
	dasia := map[rune]rune{'Α': 'Ἁ', 'Ε': 'Ἑ', 'Η': 'Ἡ', 'Ι': 'Ἱ', 'Ο': 'Ὁ', 'Υ': 'Ὑ', 'Ω': 'Ὡ', 'Ρ': 'Ῥ'}
	rs := []rune(s)
	var b strings.Builder
	for i := 0; i < len(rs); {
		if i+1 < len(rs) && (rs[i] == '\u1fbf' || rs[i] == '\u1ffe') {
			table := psili
			if rs[i] == '\u1ffe' {
				table = dasia
			}
			if repl, ok := table[rs[i+1]]; ok {
				b.WriteRune(repl)
				i += 2
				continue
			}
		}
		if i+1 < len(rs) && (rs[i+1] == '\u1fbf' || rs[i+1] == '\u1ffe') {
			table := psili
			if rs[i+1] == '\u1ffe' {
				table = dasia
			}
			if repl, ok := table[rs[i]]; ok {
				b.WriteRune(repl)
				i += 2
				continue
			}
		}
		b.WriteRune(rs[i])
		i++
	}
	return b.String()
}

func repairGreekDatives(s string) string {
	if !strings.Contains(s, "\u1fdf") {
		return s
	}
	// τῷ, θεῷ, and πυγμῇ stored the iota as a mark after the circumflex.
	sub := map[rune]rune{'ῶ': 'ῷ', 'ῆ': 'ῇ', 'ᾶ': 'ᾷ'}
	rs := []rune(s)
	var b strings.Builder
	for i := 0; i < len(rs); {
		if i+1 < len(rs) && rs[i+1] == '\u1fdf' {
			if repl, ok := sub[rs[i]]; ok {
				if i+2 >= len(rs) || !unicode.IsLetter(rs[i+2]) {
					b.WriteRune(repl)
					i += 2
					continue
				}
			}
		}
		b.WriteRune(rs[i])
		i++
	}
	return b.String()
}

func repairGreekInner(inner string) string {
	if !strings.Contains(inner, "v") && !strings.Contains(inner, "\u1fce") && !strings.Contains(inner, "\u008b") && !strings.Contains(inner, "^^") && !strings.Contains(inner, "\u1fbf") && !strings.Contains(inner, "\u1ffe") && !strings.Contains(inner, "\u1fdf") {
		return inner
	}
	inner = repairGreekCarets(inner)
	inner = repairGreekBreathings(inner)
	inner = repairGreekDatives(inner)
	inner = strings.ReplaceAll(inner, "ςσυπv", "")
	inner = strings.ReplaceAll(inner, "ς\u008bσυπς", "")
	inner = greekAcuteReplacer.Replace(inner)
	inner = strings.ReplaceAll(inner, "\u1fceαμπ\u037e", "")
	rs := []rune(inner)
	out := make([]rune, 0, len(rs))
	for i, r := range rs {
		if r != 'v' {
			out = append(out, r)
			continue
		}
		if i > 0 && (rs[i-1] == 'σ' || rs[i-1] == 'ς') {
			continue
		}
		if i+1 < len(rs) && unicode.IsLetter(rs[i+1]) && unicode.Is(unicode.Greek, rs[i+1]) {
			continue
		}
		// λαόν and Χριστόν are accusatives. πρός is the preposition, so it keeps sigma.
		if i >= 3 && rs[i-3] == 'π' && rs[i-2] == 'ρ' && rs[i-1] == 'ό' {
			out = append(out, 'ς')
			continue
		}
		if i > 0 && (rs[i-1] == 'ό' || rs[i-1] == 'ὸ' || rs[i-1] == 'ο') {
			out = append(out, 'ν')
			continue
		}
		out = append(out, 'ς')
	}
	return string(out)
}

// The digits 22 were inserted between a Hebrew letter and its vowel, so פֵּרוּשׁ showed as פּ22ֵרוּשׁ.
var mccHebTagRe = regexp.MustCompile(`(?s)(<heb>)(.*?)(</heb>)`)

func repairHebrewDigitBreak(s string) string {
	if !strings.Contains(s, "<heb>") {
		return s
	}
	if !strings.Contains(s, "22") && !strings.Contains(s, "׃פסֻ") && !strings.Contains(s, "8") && !strings.Contains(s, "2\u05b92") && !strings.Contains(s, "\u008b") {
		return s
	}
	return mccHebTagRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := mccHebTagRe.FindStringSubmatch(m)
		if len(parts) != 4 {
			return m
		}
		inner := parts[2]
		if !strings.Contains(inner, "22") && !strings.Contains(inner, "׃פסֻ") && !strings.Contains(inner, "8") && !strings.Contains(inner, "2\u05b92") && !strings.Contains(inner, "\u008b") {
			return m
		}
		// ׃פסֹֻ wraps a book title. The longer form, with the extra holam, has to go first.
		inner = strings.ReplaceAll(inner, "׃פסֹֻ", "")
		inner = strings.ReplaceAll(inner, "׃פסֻ", "")
		// Two digits wrapped the holam of יְהוָה and of חֹדֶשׁ.
		inner = strings.ReplaceAll(inner, "2\u05b92", "\u05b9")
		// The final aleph of מִטְאֲטֵא and of Artaxerxes was stored as a Windows control.
		inner = strings.ReplaceAll(inner, "\u008b", "א")
		rs := []rune(inner)
		out := make([]rune, 0, len(rs))
		for i := 0; i < len(rs); i++ {
			if i+2 < len(rs) && rs[i] == '2' && rs[i+1] == '2' && unicode.Is(unicode.Hebrew, rs[i+2]) && unicode.Is(unicode.Mn, rs[i+2]) {
				i++
				continue
			}
			if rs[i] == '8' {
				out = append(out, '׳')
				continue
			}
			out = append(out, rs[i])
		}
		return parts[1] + string(out) + parts[3]
	})
}

var (
	bdbPointedTagRe = regexp.MustCompile(`(?s)(<bd(?:bheb|barc)>)(.*?)(</bd(?:bheb|barc)>)`)
	checkingRefRe   = regexp.MustCompile(`(?is)<checkingNeeded\s*/>\s*(<ref\b[^>]*>.*?</ref>)`)
	bcvClickRe      = regexp.MustCompile(`onclick="bcv\((\d+),(\d+),(\d+)\)"`)
	checkingMarkRe  = regexp.MustCompile(`(?i)</?(?:checkingNeeded|wrongReferenceRemoved)\s*/?>`)
)

// A citation such as Deuteronomy 20:22 was flagged because that verse does not exist.
func repairCheckedReferences(s string) string {
	if !strings.Contains(s, "checkingNeeded") && !strings.Contains(s, "wrongReferenceRemoved") {
		return s
	}
	s = checkingRefRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := checkingRefRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		ref := parts[1]
		click := bcvClickRe.FindStringSubmatch(ref)
		if len(click) != 4 {
			return ref
		}
		b, _ := strconv.Atoi(click[1])
		c, _ := strconv.Atoi(click[2])
		v, _ := strconv.Atoi(click[3])
		if c < 1 || c > parser.GetChaptersCount(b) || v < 1 || v > parser.GetVersesCount(b, c) {
			if i := strings.Index(ref, ">"); i >= 0 && strings.HasSuffix(ref, "</ref>") {
				return ref[i+1 : len(ref)-len("</ref>")]
			}
		}
		return ref
	})
	return checkingMarkRe.ReplaceAllString(s, "")
}

func isBDBNiqqud(r rune) bool {
	return r >= 0x05B0 && r <= 0x05BD && r != 0x05BC
}

func isBDBGap(r rune) bool {
	return r < 0x20 || (r >= 0x7F && r <= 0x9F) || r == '\u00a0'
}

func isBDBAccent(r rune) bool {
	return (r >= 0x0591 && r <= 0x05AF) || r == 0x05C4
}

func bdbLetterHasVowel(rs []rune, i int) bool {
	for j := i + 1; j < len(rs) && unicode.Is(unicode.Mn, rs[j]); j++ {
		if isBDBNiqqud(rs[j]) {
			return true
		}
	}
	return false
}

func repairBDBPointRun(rs []rune) string {
	out := make([]rune, 0, len(rs))
	i := 0
	for i < len(rs) {
		floating := isBDBNiqqud(rs[i]) && (i == 0 || (rs[i-1] < 0x05D0 || rs[i-1] > 0x05EA) && !unicode.Is(unicode.Mn, rs[i-1]))
		if !floating {
			// U+008B is a final aleph in McClintock. In Brown-Driver-Briggs it is a gap, as in הֹלָכֶתי.
			if rs[i] >= 0x80 && rs[i] <= 0x9F {
				i++
				continue
			}
			out = append(out, rs[i])
			i++
			continue
		}
		start := i
		for i < len(rs) && (isBDBNiqqud(rs[i]) || isBDBAccent(rs[i])) {
			i++
		}
		moved := rs[start:i]
		for i < len(rs) && isBDBGap(rs[i]) {
			i++
		}
		if i < len(rs) && rs[i] == ' ' {
			i++
		}
		if i >= len(rs) || rs[i] < 0x05D0 || rs[i] > 0x05EA || bdbLetterHasVowel(rs, i) {
			out = append(out, rs[start:i]...)
			continue
		}
		j := i + 1
		for j < len(rs) && unicode.Is(unicode.Mn, rs[j]) {
			j++
		}
		var dagesh, vowels, accents, onLetter []rune
		for _, r := range moved {
			if isBDBNiqqud(r) {
				vowels = append(vowels, r)
			} else {
				accents = append(accents, r)
			}
		}
		for _, r := range rs[i+1 : j] {
			if r == 0x05BC || r == 0x05C1 || r == 0x05C2 {
				dagesh = append(dagesh, r)
			} else {
				onLetter = append(onLetter, r)
			}
		}
		out = append(out, rs[i])
		out = append(out, dagesh...)
		out = append(out, vowels...)
		out = append(out, accents...)
		out = append(out, onLetter...)
		i = j
	}
	return string(out)
}

// A vowel was stored before its letter, so אֵיכָכָה showed the tsere first.
func repairBDBLeadingVowels(s string) string {
	if !strings.Contains(s, "<bdbheb>") && !strings.Contains(s, "<bdbarc>") {
		return s
	}
	return bdbPointedTagRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := bdbPointedTagRe.FindStringSubmatch(m)
		if len(parts) != 4 {
			return m
		}
		if parts[1] == "<bdbheb>" && parts[3] != "</bdbheb>" {
			return m
		}
		if parts[1] == "<bdbarc>" && parts[3] != "</bdbarc>" {
			return m
		}
		return parts[1] + repairBDBPointRun([]rune(parts[2])) + parts[3]
	})
}

// markSpokenRed uses the same red-letter element as the Bible. A topical Bible
// wraps the words of Jesus in <r>, which otherwise has no color.
func markSpokenRed(s string) string {
	if !strings.Contains(s, "<r>") && !strings.Contains(s, "</r>") {
		return s
	}
	s = strings.ReplaceAll(s, "<r>", "<j>")
	return strings.ReplaceAll(s, "</r>", "</j>")
}

// estherEsdrasRe matches Esdras stored as Esther, as in bcv(17,8,15) labeled Es.8.15.
// A numbered 2Es. is the Septuagint name for Ezra and is left as stored.
var estherEsdrasRe = regexp.MustCompile(`(?i)(<ref\b[^>]*onclick="bcv\()(\d+),(\d+),(\d+)(\)"[^>]*>)Es\.(\d{1,3})\.(\d{1,3})`)

func repairEsdrasReadAsEsther(s string) string {
	if !strings.Contains(s, ">Es.") && !strings.Contains(s, ">es.") {
		return s
	}
	return estherEsdrasRe.ReplaceAllStringFunc(s, func(m string) string {
		p := estherEsdrasRe.FindStringSubmatch(m)
		if len(p) != 8 {
			return m
		}
		have, _ := strconv.Atoi(p[2])
		storedChapter, _ := strconv.Atoi(p[3])
		storedVerse, _ := strconv.Atoi(p[4])
		chapter, _ := strconv.Atoi(p[6])
		verse, _ := strconv.Atoi(p[7])
		book := 0
		if chapter >= 1 && chapter <= 10 && verseInBook(15, chapter, verse) {
			book = 15
		} else if chapter >= 11 && chapter <= 16 && lxxVerseOK(77, chapter, verse) {
			book = 77
		}
		if book == 0 || (have == book && storedChapter == chapter && storedVerse == verse) {
			return m
		}
		return p[1] + strconv.Itoa(book) + "," + strconv.Itoa(chapter) + "," + strconv.Itoa(verse) + p[5] + "Es." + p[6] + "." + p[7]
	})
}

// firstKingdomRe matches 1 Kingdoms stored as 1 Kings. In this lexicon 1Ki. is 1 Samuel.
var firstKingdomRe = regexp.MustCompile(`(?i)(<ref\b[^>]*onclick="bcv\()11,(\d+),(\d+)(\)"[^>]*>)1Ki\.(\d{1,3})\.(\d{1,3})`)

func repairFirstKingdomReadAsKings(s string) string {
	if !strings.Contains(s, "1Ki.") && !strings.Contains(s, "1ki.") {
		return s
	}
	return firstKingdomRe.ReplaceAllStringFunc(s, func(m string) string {
		p := firstKingdomRe.FindStringSubmatch(m)
		if len(p) != 7 {
			return m
		}
		chapter, _ := strconv.Atoi(p[5])
		verse, _ := strconv.Atoi(p[6])
		if !verseInBook(9, chapter, verse) {
			return m
		}
		return p[1] + "9," + p[5] + "," + p[6] + p[4] + "1Ki." + p[5] + "." + p[6]
	})
}

func PrepareStudyHTML(s string) string {
	// An empty Hebrew or Greek tag was the space between words, and an empty tag collapses.
	s = parser.KeepWordSpaces(s)
	s = repairDoubleEntities(s)
	s = repairThayerFootnotes(s)
	s = repairImageMIME(s)
	// A final pe in McClintock was stored as a Windows control, so כָּנָף showed without its last letter.
	if strings.Contains(s, "\u008a") {
		s = strings.ReplaceAll(s, "\u008a", "ף")
	}
	// Brown-Driver-Briggs stored a control in the middle of a word, so יָצְאוּ showed a gap.
	if strings.Contains(s, "\u0098") {
		s = strings.ReplaceAll(s, "\u0098", "")
	}
	// Three more controls in that lexicon were the same kind of gap.
	for _, gap := range []string{"\u0088", "\u0089", "\u0099"} {
		if strings.Contains(s, gap) {
			s = strings.ReplaceAll(s, gap, "")
		}
	}
	s = markSpokenRed(s)
	s = repairBDBLeadingVowels(s)
	s = repairMcClintockGreek(s)
	s = repairHebrewDigitBreak(s)
	s = revealTopicTags(s)
	s = characterPromptRe.ReplaceAllString(s, "")
	s = rewritePersonMarks(s)
	s = rewriteSearchModuleLinks(s)
	s = rewriteSearchEncyclopediaWords(s)
	s = rewriteDictionaryFolderLinks(s)
	s = rewriteHastingsSeeLinks(s)
	s = unwrapEncyclopediaBibliography(s)
	s = rewriteBookCodeLinks(s)
	s = repairNamedCrossRefs(s)
	s = rewriteBibleAttributeLinks(s)
	s = repairSecondCanonRefs(s)
	s = rewriteStrongHrefs(s)
	s = rewriteSSBookLinks(s)
	s = repairStudyMarkup(s)
	s = rewriteMorphSearch(s)
	s = glossCloseRe.ReplaceAllString(s, "$1<br>")
	s = rewriteHebrewReflink(s)
	s = repairStudyOutlineAnchors(s)
	s = repairMismatchedFootnoteMarks(s)
	s = repairCheckedReferences(s)
	s = repairEsdrasReadAsEsther(s)
	s = repairFirstKingdomReadAsKings(s)
	s = repairImpossibleVerseLinks(s)
	s = repairSplitBookNumbers(s)
	s = linkLXXKingdoms(s)
	s = linkLXXMaccabees(s)
	s = linkPlainMaccabees(s)
	s = linkPlainDeuterocanon(s)
	s = linkAbbreviatedDeuterocanon(s)
	s = linkPlainCanonicalCitations(s)
	s = rewriteLinkEvents(s)
	s = parser.OpenBibleSchemeLinks(s)
	s = strings.ReplaceAll(s, `<div id="map" style="width:100%;height:500px"></div>`, "")
	s = studyScriptRe.ReplaceAllString(s, "")
	s = rewriteStudyImage(s)
	s = louwRefRe.ReplaceAllString(s, `<ref onclick="emitEvent('lex', ['SECE:::$1']); return false;">$2</ref>`)
	return s
}

// ApplyStudyDark recolors the hard-coded light palette used in older articles.
func ApplyStudyDark(s string) string {
	replacer := strings.NewReplacer(
		`color="brown"`, `color="pink"`,
		`color="navy"`, `color="lightskyblue"`,
		`color='brown'`, `color='pink'`,
		`color='navy'`, `color='lightskyblue'`,
		`<table bgcolor="#BFBFBF"`, `<table bgcolor="#424242"`,
		`<table bgcolor="#f0f0f0"`, `<table bgcolor="#212121"`,
		`<table bgcolor="#F0F0F0"`, `<table bgcolor="#212121"`,
		`<td bgcolor="#FFFFFF">`, `<td bgcolor="#212121">`,
		`<tr bgcolor="#FFFFFF">`, `<tr bgcolor="#212121">`,
		`<tr bgcolor="#DFDFDF">`, `<tr bgcolor="#303030">`,
	)
	s = replacer.Replace(s)
	s = windowBorderRe.ReplaceAllString(s, `${1}#9ca3af`)
	s = chartFillRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := chartFillRe.FindStringSubmatch(m)
		if len(parts) != 2 {
			return m
		}
		switch strings.ToLower(parts[1]) {
		case "#ddddff":
			return "background:#2c2c54"
		case "#b4ffff":
			return "background:#1a3f42"
		case "#b4cab4":
			return "background:#243028"
		case "#ffffb4":
			return "background:#3a3414"
		case "#ffb4ff":
			return "background:#3a1a3a"
		case "#b4b4ca":
			return "background:#2a2a38"
		case "#e2e2e2", "#cacaca":
			return "background:#3a3a3a"
		case "#b4ffb4":
			return "background:#1e3a24"
		case "#b4caca":
			return "background:#1a3333"
		case "fuchsia":
			return "background:#3a1a3a"
		default:
			return m
		}
	})
	return darkInkRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := darkInkRe.FindStringSubmatch(m)
		if len(sub) != 4 {
			return m
		}
		ink := "#d1d5db"
		switch strings.ToLower(sub[3]) {
		case "#000080", "#365f91", "#2e78c2", "#4d80b3", "blue", "navy":
			ink = "#93c5fd"
		case "#008000", "#238554", "#003300", "#006600", "green":
			ink = "#86efac"
		case "#333300", "#666600":
			ink = "#fde68a"
		case "#008080":
			ink = "#5eead4"
		case "#800000", "#990000", "#9a0000", "#cc3333", "#da3737", "#330000", "#993300":
			ink = "#fca5a5"
		case "#804db3", "#330033", "purple":
			ink = "#e9d5ff"
		case "#808080", "#666666", "gray", "grey":
			ink = "#d1d5db"
		case "black", "#000", "#000000", "#333333":
			ink = "#e5e7eb"
		}
		return sub[1] + sub[2] + ink
	})
}

// normalizeStudyHTML turns resource-index fragments into a real table and
// routes legacy onclick handlers through emitEvent.
func normalizeStudyHTML(info string) string {
	info = searchModuleRefRe.ReplaceAllString(info, "$1")
	info = rewriteLinkEvents(info)
	trimmed := strings.TrimSpace(info)
	if strings.HasPrefix(trimmed, "<tr") || strings.HasPrefix(trimmed, "<td") {
		return `<table class="bm-index-table"><tbody>` + info + `</tbody></table>`
	}
	if strings.HasPrefix(trimmed, "<table") && !strings.Contains(trimmed, "bm-index-table") {
		return strings.Replace(trimmed, "<table", `<table class="bm-index-table"`, 1)
	}
	return info
}
