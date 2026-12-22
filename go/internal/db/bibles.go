package db

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	"BibleMateMobile/internal/parser"
)

type VerseRow struct {
	Book    int    `json:"b"`
	Chapter int    `json:"c"`
	Verse   int    `json:"v"`
	Text    string `json:"text"`
}

type SearchVerseResult struct {
	Ref     string   `json:"ref"`
	Content string   `json:"content"`
	Bible   string   `json:"bible"`
	Book    int      `json:"b"`
	Chapter int      `json:"c"`
	Verse   int      `json:"v"`
	Source  bool     `json:"source,omitempty"`
	Hits    []string `json:"hits,omitempty"`
}

// MarkLeadingSources flags the first copy of each requested verse. Cross-reference
// lists start with the verse that was looked up, and that copy is not another citation.
func MarkLeadingSources(verses []SearchVerseResult, sources [][3]int) []SearchVerseResult {
	left := map[[3]int]int{}
	for _, s := range sources {
		left[s]++
	}
	for i := range verses {
		key := [3]int{verses[i].Book, verses[i].Chapter, verses[i].Verse}
		if left[key] > 0 {
			verses[i].Source = true
			left[key]--
		}
	}
	return verses
}

// CitedVerseCounts counts citations after the looked-up verse that starts each group,
// and only when that Bible contains the verse. The list still shows the looked-up verse.
func CitedVerseCounts(dbPath string, groups [][][3]int) (map[int]int, map[string]int) {
	var cited [][3]int
	for _, group := range groups {
		if len(group) == 0 {
			continue
		}
		cited = append(cited, group[1:]...)
	}
	return CountPresentVerses(dbPath, cited)
}

// XrefChartCounts counts citations after the looked-up verse that starts each group.
// The verse list still shows that verse. The chart counts the references it points to.
func XrefChartCounts(groups [][][3]int) (map[int]int, map[string]int) {
	books := map[int]int{}
	chapters := map[string]int{}
	for _, group := range groups {
		start := 0
		if len(group) > 0 {
			start = 1
		}
		for _, ref := range group[start:] {
			if ref[0] <= 0 || ref[1] <= 0 || ref[2] <= 0 {
				continue
			}
			books[ref[0]]++
			chapters[fmt.Sprintf("%d:%d", ref[0], ref[1])]++
		}
	}
	return books, chapters
}

type BibleSearchResponse struct {
	Results            []SearchVerseResult   `json:"results"`
	BookCounts         map[int]int           `json:"book_counts"`
	ChapterCounts      map[string]int        `json:"chapter_counts"`
	HitCounts          map[int]int           `json:"hit_counts"`
	HitChapterCounts   map[string]int        `json:"hit_chapter_counts"`
	LimitReached       bool                  `json:"limit_reached"`
	SmartExpansions    []SmartExpansionGroup `json:"smart_expansions,omitempty"`
	SmartExactTerms    []string              `json:"smart_exact_terms,omitempty"`
	SmartExpandedTerms []string              `json:"smart_expanded_terms,omitempty"`
}

// GetBibleChapter fetches chapter HTML from the Bible table, falling back to Verses table.
func GetBibleChapter(dbPath string, b, c int) (string, error) {
	if scripture := readBibleTableChapter(dbPath, b, c); scripture != "" {
		return scripture, nil
	}
	if prayer, hymn, ok := azariahOdeChapters(dbPath, b, c); ok {
		html := prayer
		if hymn != "" {
			html += "<br>" + hymn
		}
		return retargetChapterVerseIDs(html, b, c), nil
	}
	if fb, fc, ok := storedAlternateChapter(dbPath, b, c); ok {
		if scripture := readBibleTableChapter(dbPath, fb, fc); scripture != "" {
			return retargetChapterVerseIDs(scripture, b, c), nil
		}
	}
	verses, err := GetBibleChapterVerses(dbPath, b, c)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	for i, v := range verses {
		if i > 0 {
			sb.WriteString("<br>")
		}
		sb.WriteString(fmt.Sprintf(`<verse><vid id="v%d.%d.%d" onclick="luV(%d)">%d</vid> %s</verse>`, b, c, v.Verse, v.Verse, v.Verse, v.Text))
	}
	return sb.String(), nil
}

// retargetChapterVerseIDs makes a stored chapter scroll in the book the reader opened.
// Psalm 151 is stored as Psalms 151, so its markers say v19.151.1 until this rewrites them to v86.1.1.
var chapterVerseIDRe = regexp.MustCompile(`id="v\d+\.\d+\.`)

func retargetChapterVerseIDs(chapterHTML string, b, c int) string {
	if chapterHTML == "" || b < 1 || c < 1 {
		return chapterHTML
	}
	return chapterVerseIDRe.ReplaceAllString(chapterHTML, fmt.Sprintf(`id="v%d.%d.`, b, c))
}

// ReadWordNote returns the word card stored in an LXX or SBLGNT Note table.
func ReadWordNote(dbPath, entry string) string {
	if dbPath == "" || strings.TrimSpace(entry) == "" {
		return ""
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return ""
	}
	var content string
	if err := conn.QueryRow(`SELECT content FROM Note WHERE path=? LIMIT 1`, strings.TrimSpace(entry)).Scan(&content); err != nil {
		return ""
	}
	return content
}

// WordNoteAudioHTML is a player for the recording of a Septuagint word.
// The note id is l plus the morphology word id, as in l1. A Strong's-style
// L code and a numeric SBL note are left alone.
func WordNoteAudioHTML(dataDir, bible, path string) string {
	path = strings.TrimSpace(path)
	if len(path) < 2 || path[0] != 'l' {
		return ""
	}
	wordID, err := strconv.Atoi(path[1:])
	if err != nil || wordID < 1 {
		return ""
	}
	source := "main"
	if LXXAlternate(bible) {
		source = "alternate"
	}
	conn, err := OpenReadOnly(filepath.Join(dataDir, "morphologyLXX.sqlite"))
	if err != nil {
		return ""
	}
	var book, chapter, verse int
	if err := conn.QueryRow(`SELECT Book, Chapter, Verse FROM morphology WHERE WordID=? AND Source=? LIMIT 1`, wordID, source).Scan(&book, &chapter, &verse); err != nil || book < 1 || chapter < 0 || verse < 1 {
		return ""
	}
	audioMod := "LXX"
	urlPrefix := "/lxx_audio"
	if source == "alternate" {
		audioMod = "LXX-a"
		urlPrefix = "/lxx_a_audio"
	}
	file := fmt.Sprintf("%s_%d_%d_%d_%d.mp3", audioMod, book, chapter, verse, wordID)
	disk := filepath.Join(dataDir, "audio", "bibles", audioMod, "default", fmt.Sprintf("%d_%d", book, chapter), file)
	if _, err := os.Stat(disk); err != nil {
		return ""
	}
	src := fmt.Sprintf("%s/%d_%d/%s", urlPrefix, book, chapter, file)
	return `<br><audio controls style="margin-top: 4px;"><source src="` + src + `" type="audio/mpeg"></audio>`
}

// sblStrongSearchRe matches a Strong's number stored as a Bible search.
// S976 is G976. A five-digit SBL lexeme id, such as S70971, stays a verse search.
var sblStrongSearchRe = regexp.MustCompile(`searchBible\('([^']*)',\s*'S(\d{1,4})'\)`)

// LinkSBLStrong opens the Greek lexicon for a Strong's number on an SBL word card.
func LinkSBLStrong(note string) string {
	if !strings.Contains(note, "searchBible(") {
		return note
	}
	return sblStrongSearchRe.ReplaceAllString(note, `lex('G$2')`)
}

// ParsingDescription reads the gloss stored beside a Septuagint parsing code,
// such as N.NS beside "noun, Nom Sing". The code is a bound lookup.
func ParsingDescription(dbPath, code string) string {
	code = strings.TrimSpace(code)
	if dbPath == "" || !morphCodeRe.MatchString(code) {
		return ""
	}
	key := dbPath + "\x00" + code
	if cached, ok := parsingDescCache.Load(key); ok {
		return cached.(string)
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return ""
	}
	var content string
	needle := "lxxmorph('" + code + "')"
	if err := conn.QueryRow(`SELECT content FROM Note WHERE instr(content, ?) > 0 LIMIT 1`, needle).Scan(&content); err != nil {
		return ""
	}
	const openTag = "<mdesc>"
	i := strings.Index(content, openTag)
	if i < 0 {
		return ""
	}
	rest := content[i+len(openTag):]
	j := strings.Index(rest, "</mdesc>")
	if j < 0 {
		return ""
	}
	desc := strings.TrimSpace(rest[:j])
	if desc == "" {
		return ""
	}
	got := "<b>" + html.EscapeString(code) + "</b><br>" + html.EscapeString(desc)
	parsingDescCache.Store(key, got)
	return got
}

var parsingDescCache sync.Map

func readBibleTableChapter(dbPath string, b, c int) string {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return ""
	}
	var scripture string
	if err := conn.QueryRow("SELECT Scripture FROM Bible WHERE Book=? AND Chapter=?", b, c).Scan(&scripture); err != nil {
		return ""
	}
	return scripture
}

func chapterCount(dbPath string, b int) int {
	chapters, err := GetBibleChapterList(dbPath, b)
	if err != nil {
		return 0
	}
	return len(chapters)
}

func chapterIsStored(dbPath string, b, c int) bool {
	if readBibleTableChapter(dbPath, b, c) != "" {
		return true
	}
	rows, err := readBibleChapterVerses(dbPath, b, c)
	return err == nil && len(rows) > 0
}

// SeptuagintStoresEsdrasA reports that this file keeps 1 Esdras in book 77.
func SeptuagintStoresEsdrasA(dbPath string) bool {
	_, _, ok := storedEsdrasA(dbPath, 76, 1)
	return ok
}

// StoredEsdrasChapter is the stored book and chapter for a 1 Esdras citation.
func StoredEsdrasChapter(dbPath string, b, c int) (int, int, bool) {
	return storedEsdrasA(dbPath, b, c)
}

// citeStoredEsdras shows a Septuagint search hit as 1 Esdras.
// The file stores that text at book 77. Citations and the book name use book 76.
func citeStoredEsdras(out *bibleSearchOutput) {
	if out == nil {
		return
	}
	if n := out.BookCounts[77]; n > 0 {
		out.BookCounts[76] += n
		delete(out.BookCounts, 77)
	}
	if n := out.HitCounts[77]; n > 0 {
		out.HitCounts[76] += n
		delete(out.HitCounts, 77)
	}
	moveEsdrasKey(out.ChapterCounts)
	moveEsdrasKey(out.HitChapterCounts)
	for i := range out.Hits {
		if out.Hits[i].Book == 77 && out.Hits[i].Chapter >= 1 && out.Hits[i].Chapter <= 9 {
			out.Hits[i].Book = 76
		}
	}
}

func moveEsdrasKey(counts map[string]int) {
	if counts == nil {
		return
	}
	for key, n := range counts {
		if len(key) < 3 || key[:3] != "77:" {
			continue
		}
		counts["76:"+key[3:]] += n
		delete(counts, key)
	}
}

// storedEsdrasA is where the Septuagint files keep 1 Esdras.
// Those files have no book 76. Book 77 there has nine chapters, which is 1 Esdras.
// A file whose book 77 has the sixteen chapters of 2 Esdras is left alone.
func storedEsdrasA(dbPath string, b, c int) (int, int, bool) {
	if b != 76 || c < 1 || c > 9 {
		return 0, 0, false
	}
	chapters, err := GetBibleChapterList(dbPath, 77)
	if err != nil || len(chapters) == 0 || len(chapters) > 9 {
		return 0, 0, false
	}
	for _, ch := range chapters {
		if ch == c {
			return 77, c, true
		}
	}
	return 0, 0, false
}

// alternateStoredChapters lists where a file keeps a book the book list numbers differently.
// Psalm 151 is Psalms 151 in the Septuagint, and a one-chapter book 90 in the English files.
// The eighteen-chapter Psalms of Solomon stays book 90. The Prayer of Manasseh is Odes 12.
func alternateStoredChapters(dbPath string, b, c int) [][2]int {
	var out [][2]int
	if b == 86 && c == 1 {
		out = append(out, [2]int{19, 151})
		if chapterCount(dbPath, 90) == 1 {
			out = append(out, [2]int{90, 1})
		}
	}
	if fb, fc, ok := storedEsdrasA(dbPath, b, c); ok {
		out = append(out, [2]int{fb, fc})
	}
	if b == 85 && c == 1 && chapterCount(dbPath, 91) >= 12 {
		out = append(out, [2]int{91, 12})
	}
	if fb, fc, ok := storedGreekEsther(dbPath, b, c); ok {
		out = append(out, [2]int{fb, fc})
	}
	return out
}

// storedGreekEsther is where the Septuagint keeps Esther with the Greek additions.
// Those files have no book 192. Their Esther begins with Mordecai's dream.
// A Hebrew Esther, which begins with Ahasuerus, is left alone.
func storedGreekEsther(dbPath string, b, c int) (int, int, bool) {
	if b != 192 || c < 1 || c > 10 {
		return 0, 0, false
	}
	rows, err := readBibleChapterVerses(dbPath, 17, 1)
	if err != nil || len(rows) == 0 {
		return 0, 0, false
	}
	text := strings.ToLower(parser.HTMLToPlainText(rows[0].Text))
	if !strings.Contains(text, "mordecai") || !strings.Contains(text, "dream") {
		return 0, 0, false
	}
	chapters, err := GetBibleChapterList(dbPath, 17)
	if err != nil {
		return 0, 0, false
	}
	for _, ch := range chapters {
		if ch == c {
			return 17, c, true
		}
	}
	return 0, 0, false
}

// azariahOdeChapters is the Septuagint Prayer of Azariah and the hymn that follows it.
// Those files have no book 72. The prayer is Odes 7 and the hymn is Odes 8.
// Their verse numbers are the Greek numbers, 26–45 and 52–88.
func azariahOdeChapters(dbPath string, b, c int) (prayer, hymn string, ok bool) {
	if b != 72 || c != 1 || chapterIsStored(dbPath, 72, 1) {
		return "", "", false
	}
	rows, err := readBibleChapterVerses(dbPath, 91, 7)
	if err != nil || len(rows) == 0 {
		return "", "", false
	}
	var bld strings.Builder
	for _, r := range rows {
		bld.WriteByte(' ')
		bld.WriteString(r.Text)
	}
	if !strings.Contains(strings.ToLower(parser.HTMLToPlainText(bld.String())), "azariah") {
		return "", "", false
	}
	prayer = readBibleTableChapter(dbPath, 91, 7)
	hymn = readBibleTableChapter(dbPath, 91, 8)
	if prayer == "" {
		return "", "", false
	}
	return prayer, hymn, true
}

func storedAlternateChapter(dbPath string, b, c int) (int, int, bool) {
	for _, pair := range alternateStoredChapters(dbPath, b, c) {
		if chapterIsStored(dbPath, pair[0], pair[1]) {
			return pair[0], pair[1], true
		}
	}
	return 0, 0, false
}

// GetBibleChapterVerses fetches all verses for a given Book and Chapter.
func GetBibleChapterVerses(dbPath string, b, c int) ([]VerseRow, error) {
	out, err := readBibleChapterVerses(dbPath, b, c)
	if err != nil || len(out) > 0 {
		return out, err
	}
	if _, _, ok := azariahOdeChapters(dbPath, b, c); ok {
		prayer, err := readBibleChapterVerses(dbPath, 91, 7)
		if err != nil {
			return nil, err
		}
		hymn, err := readBibleChapterVerses(dbPath, 91, 8)
		if err != nil || len(hymn) == 0 {
			return prayer, nil
		}
		return append(prayer, hymn...), nil
	}
	if fb, fc, ok := storedAlternateChapter(dbPath, b, c); ok {
		return readBibleChapterVerses(dbPath, fb, fc)
	}
	return out, nil
}

func readBibleChapterVerses(dbPath string, b, c int) ([]VerseRow, error) {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil, err
	}
	rows, err := conn.Query("SELECT Book, Chapter, Verse, Scripture FROM Verses WHERE Book=? AND Chapter=? ORDER BY Verse", b, c)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []VerseRow
	for rows.Next() {
		var r VerseRow
		if err := rows.Scan(&r.Book, &r.Chapter, &r.Verse, &r.Text); err == nil {
			out = append(out, r)
		}
	}
	return out, nil
}

// GetBibleVersePlain returns one verse with tags removed.
func GetBibleVersePlain(dbPath string, b, c, v int) string {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return ""
	}
	var txt string
	if err := conn.QueryRow("SELECT Scripture FROM Verses WHERE Book=? AND Chapter=? AND Verse=? LIMIT 1", b, c, v).Scan(&txt); err != nil || strings.TrimSpace(txt) == "" {
		if _, _, ok := azariahOdeChapters(dbPath, b, c); ok {
			switch {
			case v >= 26 && v <= 45:
				return GetBibleVersePlain(dbPath, 91, 7, v)
			case v >= 52 && v <= 88:
				return GetBibleVersePlain(dbPath, 91, 8, v)
			}
		}
		if fb, fc, ok := storedAlternateChapter(dbPath, b, c); ok {
			return GetBibleVersePlain(dbPath, fb, fc, v)
		}
		return ""
	}
	return strings.Join(strings.Fields(parser.HTMLToPlainText(txt)), " ")
}

func GetBibleBookList(dbPath string) ([]int, error) {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil, err
	}
	rows, err := conn.Query("SELECT DISTINCT Book FROM Verses WHERE Book > 0 ORDER BY Book")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int
	for rows.Next() {
		var b int
		if err := rows.Scan(&b); err == nil {
			out = append(out, b)
		}
	}
	return withStoredFallbacks(dbPath, out), nil
}

// withStoredFallbacks keeps a book on the list when its text is stored under another number.
// The chapter picker was leaving the Prayer of Azariah, because the Septuagint has no book 72.
func withStoredFallbacks(dbPath string, books []int) []int {
	have := map[int]bool{}
	for _, b := range books {
		have[b] = true
	}
	added := false
	for _, b := range []int{72, 76, 85, 86, 192} {
		// Book 77 in these Septuagint files is 1 Esdras. Listing book 76 as well
		// showed the same nine chapters a second time, under the name 2 Esdras.
		if b == 76 && have[77] && fallbackBookListed(dbPath, 76) {
			continue
		}
		if have[b] || !fallbackBookListed(dbPath, b) {
			continue
		}
		books = append(books, b)
		have[b] = true
		added = true
	}
	if added {
		sort.Ints(books)
	}
	return books
}

func fallbackBookListed(dbPath string, b int) bool {
	switch b {
	case 72:
		_, _, ok := azariahOdeChapters(dbPath, 72, 1)
		return ok
	case 76:
		_, _, ok := storedEsdrasA(dbPath, 76, 1)
		return ok
	case 85, 86, 192:
		_, _, ok := storedAlternateChapter(dbPath, b, 1)
		return ok
	default:
		return false
	}
}

func fallbackChapterList(dbPath string, b int) []int {
	switch b {
	case 72, 85, 86:
		if fallbackBookListed(dbPath, b) {
			return []int{1}
		}
	case 76:
		if _, _, ok := storedEsdrasA(dbPath, 76, 1); !ok {
			return nil
		}
		chapters, err := GetBibleChapterList(dbPath, 77)
		if err != nil {
			return nil
		}
		var out []int
		for _, ch := range chapters {
			if ch >= 1 && ch <= 9 {
				out = append(out, ch)
			}
		}
		return out
	case 192:
		if _, _, ok := storedGreekEsther(dbPath, 192, 1); !ok {
			return nil
		}
		chapters, err := GetBibleChapterList(dbPath, 17)
		if err != nil {
			return nil
		}
		var out []int
		for _, ch := range chapters {
			if ch >= 1 && ch <= 10 {
				out = append(out, ch)
			}
		}
		return out
	}
	return nil
}

func fallbackVerseList(dbPath string, b, c int) []int {
	if _, _, ok := azariahOdeChapters(dbPath, b, c); ok {
		prayer, err := readBibleChapterVerses(dbPath, 91, 7)
		if err != nil {
			return nil
		}
		hymn, _ := readBibleChapterVerses(dbPath, 91, 8)
		return positiveVerses(append(prayer, hymn...))
	}
	fb, fc, ok := storedAlternateChapter(dbPath, b, c)
	if !ok {
		return nil
	}
	rows, err := readBibleChapterVerses(dbPath, fb, fc)
	if err != nil {
		return nil
	}
	return positiveVerses(rows)
}

func positiveVerses(rows []VerseRow) []int {
	seen := map[int]bool{}
	var out []int
	for _, r := range rows {
		if r.Verse < 1 || seen[r.Verse] {
			continue
		}
		seen[r.Verse] = true
		out = append(out, r.Verse)
	}
	sort.Ints(out)
	return out
}

func GetBibleChapterList(dbPath string, b int) ([]int, error) {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil, err
	}
	rows, err := conn.Query("SELECT DISTINCT Chapter FROM Verses WHERE Book=? ORDER BY Chapter", b)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int
	for rows.Next() {
		var c int
		if err := rows.Scan(&c); err == nil {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		if extra := fallbackChapterList(dbPath, b); len(extra) > 0 {
			return extra, nil
		}
	}
	return out, nil
}

func GetBibleVerseList(dbPath string, b, c int) ([]int, error) {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil, err
	}
	rows, err := conn.Query("SELECT DISTINCT Verse FROM Verses WHERE Book=? AND Chapter=? ORDER BY Verse", b, c)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err == nil {
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		if extra := fallbackVerseList(dbPath, b, c); len(extra) > 0 {
			return extra, nil
		}
	}
	return out, nil
}

var (
	clBlockRe        = regexp.MustCompile(`(?s)<cl[^>]*>.*?</cl>`)
	otClauseIDRe     = regexp.MustCompile(`class="[^"]*\bch(\d+)\b`)
	ntClauseIDRe     = regexp.MustCompile(`<cl id="c(\d+)"`)
	lxxClauseClassRe = regexp.MustCompile(`class="[^"]*\bcl(\d+)\b`)
	discourseTransRe = regexp.MustCompile(`(?s)(<vid id="v\d+\.\d+\.(\d+)"[^>]*>.*?</vid>\s*)<trans></trans>`)
)

func loadClauseMap(clauseDBPath string, b, c int) map[string]string {
	out := map[string]string{}
	if clauseDBPath == "" {
		return out
	}
	conn, err := OpenReadOnly(clauseDBPath)
	if err != nil {
		return out
	}
	rows, err := conn.Query("SELECT ClauseID, Translation FROM clauses WHERE Book=? AND Chapter=?", b, c)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var tr string
		if err := rows.Scan(&cid, &tr); err == nil {
			out[fmt.Sprintf("%d", cid)] = tr
		}
	}
	return out
}

// InjectOriginalDiscourseVerses fills each empty <trans> in ODB.bible with that verse
// from the chosen translation. The chapter is stored as one line, and the slot sits
// directly after the verse number.
func InjectOriginalDiscourseVerses(content, bibleDBPath string, b, c int) string {
	if bibleDBPath == "" || !strings.Contains(content, "<trans></trans>") {
		return content
	}
	rows, err := GetBibleChapterVerses(bibleDBPath, b, c)
	if err != nil || len(rows) == 0 {
		return content
	}
	verses := map[int]string{}
	for _, row := range rows {
		verses[row.Verse] = row.Text
	}
	return discourseTransRe.ReplaceAllStringFunc(content, func(m string) string {
		sub := discourseTransRe.FindStringSubmatch(m)
		if len(sub) < 3 {
			return m
		}
		v, _ := strconv.Atoi(sub[2])
		text, ok := verses[v]
		if !ok {
			return m
		}
		return sub[1] + "<trans>" + text + "</trans>"
	})
}

// WrapDiscourseTranslation puts the verse translation in a left-to-right block
// before the Hebrew or Greek clause tree, matching the web discourse reader.
func WrapDiscourseTranslation(content string) string {
	if !strings.Contains(content, "<trans>") {
		return content
	}
	content = strings.ReplaceAll(content, "</vid> ", "</vid> <txt>")
	content = strings.ReplaceAll(content, "<div class='bhsa'>", "</txt><div class='bhsa'>")
	content = strings.ReplaceAll(content, "<div class='e'>", "</txt><div class='e'>")
	return content
}

// InjectLXXParallelClauses fills the two translation lines in ARLXX-Par.
// ARLXX-Par-a numbers the panel, such as <cl id="c17722">.
// ARLXX-Par numbers the Greek word, such as class="cl0". That number is the Septuagint ClauseID.
func InjectLXXParallelClauses(content, clauseDB1, clauseDB2 string, b, c int) string {
	return injectParallelClauses(content, clauseDB1, clauseDB2, b, c, true)
}

// InjectOriginalParallelClauses fills <trans1></trans1><trans2></trans2> in OPB.bible.
func InjectOriginalParallelClauses(content, clauseDB1, clauseDB2 string, b, c int) string {
	return injectParallelClauses(content, clauseDB1, clauseDB2, b, c, false)
}

func injectParallelClauses(content, clauseDB1, clauseDB2 string, b, c int, lxx bool) string {
	if !strings.Contains(content, "<trans1></trans1><trans2></trans2>") {
		return content
	}
	m1 := loadClauseMap(clauseDB1, b, c)
	m2 := m1
	if clauseDB2 != clauseDB1 {
		m2 = loadClauseMap(clauseDB2, b, c)
	}
	cidRe := ntClauseIDRe
	if !lxx && b < 40 {
		cidRe = otClauseIDRe
	}
	return clBlockRe.ReplaceAllStringFunc(content, func(block string) string {
		m := cidRe.FindStringSubmatch(block)
		if lxx && len(m) < 2 {
			m = lxxClauseClassRe.FindStringSubmatch(block)
		}
		if len(m) < 2 {
			return block
		}
		cid := m[1]
		t1 := m1[cid]
		t2 := m2[cid]
		return strings.ReplaceAll(block, "<trans1></trans1><trans2></trans2>", fmt.Sprintf("<trans1>%s</trans1><trans2>%s</trans2>", t1, t2))
	})
}

var (
	morphQueryRe = regexp.MustCompile(`^([EGHL][0-9]+)\|(.*)$`)
	// Hebrew stem names use a curly quote (hif‘il, pi“el) and an infinitive
	// construct uses parentheses. Those characters are data, not SQL.
	morphLikeRe = regexp.MustCompile(`^[%_,a-zA-Z0-9 \-()‘’“”]+$`)
	// A Greek parsing code uses hyphens, as in N-DSF. A Septuagint code can also
	// join two tags with + or /, as in C+RP.NS or N.G/D. The code is a bound value.
	morphCodeRe = regexp.MustCompile(`^[A-Za-z0-9.+/-]+$`)
)

// IsMorphologyQuery reports a morphology search such as "E70001|preposition,%".
func IsMorphologyQuery(query string) bool {
	return morphQueryRe.MatchString(strings.TrimSpace(query))
}

// MorphCount is one parsing and how often it occurs for a lexical search.
type MorphCount struct {
	Morphology string `json:"morphology"`
	Count      int    `json:"count"`
}

func morphologyWhere(query string, books []int, chapter int) (string, []any, bool) {
	m := morphQueryRe.FindStringSubmatch(strings.TrimSpace(query))
	if m == nil {
		return "", nil, false
	}
	clause := `LexicalEntry LIKE ?`
	args := []any{m[1] + ",%"}
	for _, part := range strings.Split(m[2], "|") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if code, ok := strings.CutPrefix(part, "@"); ok {
			if code == "" || !morphCodeRe.MatchString(code) {
				continue
			}
			clause += ` AND (MorphologyCode=? OR MorphologyCode LIKE ?)`
			args = append(args, code, code+".%")
			continue
		}
		if !morphLikeRe.MatchString(part) {
			continue
		}
		// Septuagint rows omit the trailing comma that Hebrew and Greek rows keep.
		// The same pattern is tried against the text with a comma added at the end.
		clause += ` AND (Morphology LIKE ? OR (Morphology || ',') LIKE ?)`
		args = append(args, part, part)
	}
	if len(books) > 0 {
		clause += ` AND Book IN (` + strings.Repeat("?,", len(books)-1) + `?)`
		for _, b := range books {
			args = append(args, b)
		}
	}
	if chapter > 0 {
		clause += ` AND Chapter=?`
		args = append(args, chapter)
	}
	return clause, args, true
}

// MorphologyRefs finds verses whose lexical entry and morphology match the query.
// The patterns after the first pipe are bound parameters, and only like-patterns are accepted.
func MorphologyRefs(morphDB, query string, books []int, chapter, limit int) (refs [][3]int, limited bool) {
	return MorphologyRefsIn(morphDB, query, books, chapter, limit, "")
}

// MorphologyRefsIn is MorphologyRefs with an optional Septuagint edition.
// source is "main" or "alternate". An empty source searches the whole file, which is the Hebrew and New Testament file.
func MorphologyRefsIn(morphDB, query string, books []int, chapter, limit int, source string) (refs [][3]int, limited bool) {
	if source == "" {
		if cached, lim, ok := morphologyRefsCached(morphDB, query, books, chapter, limit); ok {
			return cached, lim
		}
	}
	clause, args, ok := morphologyWhere(query, books, chapter)
	if !ok {
		return nil, false
	}
	if source != "" {
		clause += ` AND Source=?`
		args = append(args, source)
	}
	return morphologyRefsConcurrentSQL(morphDB, clause, args, limit)
}

// MorphologyBreakdown counts the parsings for a lexical search, most common first.
func MorphologyBreakdown(morphDB, query string, books []int, chapter int) []MorphCount {
	return MorphologyBreakdownIn(morphDB, query, books, chapter, "")
}

// MorphologyBreakdownIn is MorphologyBreakdown with an optional Septuagint edition.
func MorphologyBreakdownIn(morphDB, query string, books []int, chapter int, source string) []MorphCount {
	if source == "" {
		if cached, ok := morphologyBreakdownCached(morphDB, query, books, chapter); ok {
			return cached
		}
	}
	clause, args, ok := morphologyWhere(query, books, chapter)
	if !ok {
		return []MorphCount{}
	}
	if source != "" {
		clause += ` AND Source=?`
		args = append(args, source)
	}
	return morphologyBreakdownConcurrentSQL(morphDB, clause, args)
}

// literalVersePattern searches the words the user typed.
// A typed apostrophe and the curly mark in the NET or the KJV are the same letter.
// A percent sign stays a percent sign.
func literalVersePattern(userInput string, caseSensitive bool) (op, pattern string) {
	if !strings.ContainsFunc(userInput, isSearchApostrophe) {
		return "LIKE", "%" + likeEscape(userInput) + "%"
	}
	var b strings.Builder
	if !caseSensitive {
		b.WriteString("(?i)")
	}
	for _, r := range userInput {
		if isSearchApostrophe(r) {
			b.WriteString("['’‘ʼ`]")
			continue
		}
		b.WriteString(regexp.QuoteMeta(string(r)))
	}
	return "REGEXP", b.String()
}

func isSearchApostrophe(r rune) bool {
	switch r {
	case '\'', '’', '‘', 'ʼ', '`':
		return true
	}
	return false
}

// SearchBibleContent searches or retrieves verses across one or more Bible DB paths.
// searchMode: 1=literal (LIKE), 2=regex (REGEXP), 3=semantic (vector_db).
func SearchBibleContent(
	userInput string,
	dbPaths []string,
	bookFilter []int,
	searchMode int,
	topSimilar int,
	caseSensitive bool,
	versesLimit int,
	lang string,
	htmlOut bool,
	vectorDBPath string,
	queryVector []float32,
) BibleSearchResponse {
	resp := BibleSearchResponse{
		Results:          []SearchVerseResult{},
		BookCounts:       map[int]int{},
		ChapterCounts:    map[string]int{},
		HitCounts:        map[int]int{},
		HitChapterCounts: map[string]int{},
	}
	if len(dbPaths) == 0 {
		return resp
	}
	uncapped := versesLimit < 0
	if versesLimit == 0 {
		versesLimit = 2000
	}

	p := parser.NewVerseParser(lang)
	present := func(txt, bible string) string {
		txt = strings.TrimSpace(txt)
		if !htmlOut {
			return parser.StripHTML(txt)
		}
		return parser.PresentVerseHTML(txt, bible)
	}
	// A Chinese reference such as 約 3:16 has no ASCII book name, so it is parsed
	// directly. A plain word search returns no reference and stays a text search.
	refs := p.ExtractAllReferences(userInput, strings.Contains(userInput, `<ref onclick="bcv(`))

	if searchMode == 3 && len(refs) == 0 {
		if topSimilar <= 0 {
			topSimilar = 20
		}
		// Offline Smart Search (BM25 + WordNet/MOEDict lemma/synonym + original-language)
		smartRefs, meta := SearchBibleSmartWithMeta(dbPaths[0], vectorDBPath, userInput, topSimilar, bookFilter)
		refs = append(refs, smartRefs...)
		resp.SmartExpansions = meta.Groups
		resp.SmartExactTerms = meta.ExactTerms
		resp.SmartExpandedTerms = meta.ExpandedTerms
	}

	if len(refs) > 0 {
		// Deduplicate
		seen := map[parser.VerseRef]bool{}
		var unique []parser.VerseRef
		for _, r := range refs {
			if !seen[r] {
				seen[r] = true
				unique = append(unique, r)
			}
		}
		shown := len(unique)
		if !uncapped && shown > versesLimit {
			shown = versesLimit
			resp.LimitReached = true
		}

		var allCoords [][3]int
		expandedByIdx := make([][][3]int, len(unique))
		for i, r := range unique {
			if r.IsRange() {
				exp := p.ExpandRefs([]parser.VerseRef{r})
				expandedByIdx[i] = exp
				allCoords = append(allCoords, exp...)
			} else {
				allCoords = append(allCoords, [3]int{r.Book, r.Chapter, r.Verse})
			}
		}

		for _, dbPath := range dbPaths {
			abb := strings.TrimSuffix(filepath.Base(dbPath), ".bible")
			rawMap := fetchRawVersesByRef(dbPath, allCoords)
			for i, r := range unique {
				ck := fmt.Sprintf("%d:%d", r.Book, r.Chapter)
				if r.IsRange() {
					expanded := expandedByIdx[i]
					var sb strings.Builder
					b1, c1, v1 := r.Book, r.Chapter, r.Verse
					for _, bcv := range expanded {
						txt, ok := rawMap[bcv]
						if !ok {
							continue
						}
						sb.WriteString(fmt.Sprintf("<vid>%d</vid> %s ", bcv[2], present(txt, abb)))
					}
					if sb.Len() == 0 {
						continue
					}
					resp.BookCounts[r.Book]++
					resp.ChapterCounts[ck]++
					resp.HitCounts[r.Book]++
					resp.HitChapterCounts[ck]++
					if i >= shown {
						continue
					}
					refStr := p.BcvToVerseReference(r, false)
					if len(dbPaths) > 1 {
						refStr += " [" + abb + "]"
					}
					resp.Results = append(resp.Results, SearchVerseResult{
						Ref: refStr, Content: strings.TrimSpace(sb.String()), Bible: abb, Book: b1, Chapter: c1, Verse: v1,
					})
				} else {
					txt, ok := rawMap[[3]int{r.Book, r.Chapter, r.Verse}]
					if !ok {
						continue
					}
					resp.BookCounts[r.Book]++
					resp.ChapterCounts[ck]++
					resp.HitCounts[r.Book]++
					resp.HitChapterCounts[ck]++
					if i >= shown {
						continue
					}
					txt = present(txt, abb)
					refStr := p.BcvToVerseReference(r, false)
					if len(dbPaths) > 1 {
						refStr += " [" + abb + "]"
					}
					resp.Results = append(resp.Results, SearchVerseResult{
						Ref: refStr, Content: txt, Bible: abb, Book: r.Book, Chapter: r.Chapter, Verse: r.Verse,
					})
				}
			}
		}
		return resp
	}

	// Literal or Regex search concurrently across dbPaths (and across CPU cores per Bible)
	matcher, err := newVerseMatcher(userInput, searchMode, caseSensitive)
	if err != nil {
		return resp
	}

	type dbRes struct {
		rows []SearchVerseResult
		bc   map[int]int
		cc   map[string]int
		hc   map[int]int
		hcc  map[string]int
	}
	resChan := make(chan dbRes, len(dbPaths))
	var wg sync.WaitGroup

	for _, dbPath := range dbPaths {
		wg.Add(1)
		go func(dp string) {
			defer wg.Done()
			abb := strings.TrimSuffix(filepath.Base(dp), ".bible")
			out := searchSingleBible(dp, bookFilter, matcher, versesLimit, uncapped, htmlOut)
			if SeptuagintStoresEsdrasA(dp) {
				citeStoredEsdras(&out)
			}
			local := dbRes{
				rows: make([]SearchVerseResult, 0, len(out.Hits)),
				bc:   out.BookCounts,
				cc:   out.ChapterCounts,
				hc:   out.HitCounts,
				hcc:  out.HitChapterCounts,
			}
			for _, h := range out.Hits {
				txt := present(h.Text, abb)
				refStr := p.BcvToVerseReference(parser.VerseRef{Book: h.Book, Chapter: h.Chapter, Verse: h.Verse}, false)
				if len(dbPaths) > 1 {
					refStr += " [" + abb + "]"
				}
				local.rows = append(local.rows, SearchVerseResult{
					Ref: refStr, Content: txt, Bible: abb, Book: h.Book, Chapter: h.Chapter, Verse: h.Verse,
				})
			}
			resChan <- local
		}(dbPath)
	}
	wg.Wait()
	close(resChan)

	for lr := range resChan {
		for k, v := range lr.bc {
			resp.BookCounts[k] += v
		}
		for k, v := range lr.cc {
			resp.ChapterCounts[k] += v
		}
		for k, v := range lr.hc {
			resp.HitCounts[k] += v
		}
		for k, v := range lr.hcc {
			resp.HitChapterCounts[k] += v
		}
		resp.Results = append(resp.Results, lr.rows...)
	}
	sort.Slice(resp.Results, func(i, j int) bool {
		if resp.Results[i].Book != resp.Results[j].Book {
			return resp.Results[i].Book < resp.Results[j].Book
		}
		if resp.Results[i].Chapter != resp.Results[j].Chapter {
			return resp.Results[i].Chapter < resp.Results[j].Chapter
		}
		if resp.Results[i].Verse != resp.Results[j].Verse {
			return resp.Results[i].Verse < resp.Results[j].Verse
		}
		return resp.Results[i].Bible < resp.Results[j].Bible
	})
	if !uncapped && len(resp.Results) > versesLimit {
		resp.Results = resp.Results[:versesLimit]
		resp.LimitReached = true
	}
	return resp
}

// FetchVersesByRef loads individual verses in the given order.
// LoadIndexedVerses lists the verses behind a morphology or study-id search.
// A word that occurs twice in one verse counts once. A Bible that does not
// contain the verse is left out of the chart.
func LoadIndexedVerses(paths []string, refs [][3]int, lang string, limit int) BibleSearchResponse {
	resp := BibleSearchResponse{
		Results:          []SearchVerseResult{},
		BookCounts:       map[int]int{},
		ChapterCounts:    map[string]int{},
		HitCounts:        map[int]int{},
		HitChapterCounts: map[string]int{},
	}
	unique := uniqueVerseRefs(refs)
	if len(unique) == 0 || len(paths) == 0 {
		return resp
	}
	show := unique
	if limit > 0 && len(unique) > limit {
		show = unique[:limit]
		resp.LimitReached = true
	}
	for _, path := range paths {
		books, chapters := countPresentVerses(path, unique)
		for book, n := range books {
			resp.BookCounts[book] += n
		}
		for key, n := range chapters {
			resp.ChapterCounts[key] += n
		}
		abb := strings.TrimSuffix(filepath.Base(path), ".bible")
		resp.Results = append(resp.Results, FetchVersesByRef(path, abb, lang, show)...)
	}
	return resp
}

func uniqueVerseRefs(refs [][3]int) [][3]int {
	seen := map[[3]int]bool{}
	out := make([][3]int, 0, len(refs))
	for _, r := range refs {
		// Book 0 is the version title. Chapter 0 is the Septuagint preface,
		// and verse 0 is an inscription such as the heading of an ode.
		if r[0] <= 0 || r[1] < 0 || r[2] < 0 || seen[r] {
			continue
		}
		seen[r] = true
		out = append(out, r)
	}
	return out
}

// CountPresentVerses counts a reference only when that Bible contains the verse.
// A repeated reference counts once, matching the verse list.
func CountPresentVerses(dbPath string, refs [][3]int) (map[int]int, map[string]int) {
	return countPresentVerses(dbPath, uniqueVerseRefs(refs))
}

func countPresentVerses(dbPath string, refs [][3]int) (map[int]int, map[string]int) {
	if books, chapters, ok := countPresentVersesCached(dbPath, refs); ok {
		return books, chapters
	}
	books := map[int]int{}
	chapters := map[string]int{}
	if dbPath == "" || len(refs) == 0 {
		return books, chapters
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return books, chapters
	}
	const batch = 400
	for start := 0; start < len(refs); start += batch {
		end := start + batch
		if end > len(refs) {
			end = len(refs)
		}
		chunk := refs[start:end]
		var b strings.Builder
		args := make([]any, 0, len(chunk)*3)
		b.WriteString(`SELECT v.Book, v.Chapter, COUNT(*) FROM (VALUES `)
		for i, r := range chunk {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString("(?,?,?)")
			args = append(args, r[0], r[1], r[2])
		}
		b.WriteString(`) AS r JOIN Verses v ON v.Book = r.column1 AND v.Chapter = r.column2 AND v.Verse = r.column3 GROUP BY v.Book, v.Chapter`)
		rows, err := conn.Query(b.String(), args...)
		if err != nil {
			continue
		}
		for rows.Next() {
			var book, chapter, n int
			if err := rows.Scan(&book, &chapter, &n); err != nil {
				continue
			}
			books[book] += n
			chapters[fmt.Sprintf("%d:%d", book, chapter)] += n
		}
		rows.Close()
	}
	return books, chapters
}

func FetchVersesByRef(dbPath, bibleAbb, lang string, refs [][3]int) []SearchVerseResult {
	out := []SearchVerseResult{}
	if dbPath == "" || len(refs) == 0 {
		return out
	}
	rawMap := fetchRawVersesByRef(dbPath, refs)
	if len(rawMap) == 0 {
		return out
	}
	p := parser.NewVerseParser(lang)
	seen := map[[3]int]bool{}
	for _, r := range refs {
		if r[0] <= 0 || r[1] < 0 || r[2] < 0 || seen[r] {
			continue
		}
		seen[r] = true
		txt, ok := rawMap[r]
		if !ok {
			continue
		}
		txt = strings.TrimSpace(txt)
		txt = parser.PresentVerseHTML(txt, bibleAbb)
		ref := parser.VerseRef{Book: r[0], Chapter: r[1], Verse: r[2]}
		out = append(out, SearchVerseResult{
			Ref: p.BcvToVerseReference(ref, false), Content: txt, Bible: bibleAbb,
			Book: r[0], Chapter: r[1], Verse: r[2],
		})
	}
	return out
}

// FileExists is a helper used across db packages.
func FileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}
