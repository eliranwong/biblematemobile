package db

import (
	"context"
	"fmt"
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
	Ref     string `json:"ref"`
	Content string `json:"content"`
	Bible   string `json:"bible"`
	Book    int    `json:"b"`
	Chapter int    `json:"c"`
	Verse   int    `json:"v"`
	Source  bool   `json:"source,omitempty"`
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
	Results       []SearchVerseResult `json:"results"`
	BookCounts    map[int]int         `json:"book_counts"`
	ChapterCounts map[string]int      `json:"chapter_counts"`
	LimitReached  bool                `json:"limit_reached"`
}

// GetBibleChapter fetches chapter HTML from the Bible table, falling back to Verses table.
func GetBibleChapter(dbPath string, b, c int) (string, error) {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return "", err
	}
	var scripture string
	err = conn.QueryRow("SELECT Scripture FROM Bible WHERE Book=? AND Chapter=?", b, c).Scan(&scripture)
	if err == nil && scripture != "" {
		return scripture, nil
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
		sb.WriteString(fmt.Sprintf(`<verse><vid id="v%d.%d.%d" onclick="luV(%d)">%d</vid> %s</verse>`, v.Book, v.Chapter, v.Verse, v.Verse, v.Verse, v.Text))
	}
	return sb.String(), nil
}

// GetBibleChapterVerses fetches all verses for a given Book and Chapter.
func GetBibleChapterVerses(dbPath string, b, c int) ([]VerseRow, error) {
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
	if err := conn.QueryRow("SELECT Scripture FROM Verses WHERE Book=? AND Chapter=? AND Verse=? LIMIT 1", b, c, v).Scan(&txt); err != nil {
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
	return out, nil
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
	return out, nil
}

var (
	clBlockRe        = regexp.MustCompile(`(?s)<cl[^>]*>.*?</cl>`)
	otClauseIDRe     = regexp.MustCompile(`class="[^"]*\bch(\d+)\b`)
	ntClauseIDRe     = regexp.MustCompile(`<cl id="c(\d+)"`)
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

// InjectOriginalParallelClauses fills <trans1></trans1><trans2></trans2> in OPB.bible.
func InjectOriginalParallelClauses(content, clauseDB1, clauseDB2 string, b, c int) string {
	if !strings.Contains(content, "<trans1></trans1><trans2></trans2>") {
		return content
	}
	m1 := loadClauseMap(clauseDB1, b, c)
	m2 := m1
	if clauseDB2 != clauseDB1 {
		m2 = loadClauseMap(clauseDB2, b, c)
	}
	cidRe := ntClauseIDRe
	if b < 40 {
		cidRe = otClauseIDRe
	}
	return clBlockRe.ReplaceAllStringFunc(content, func(block string) string {
		m := cidRe.FindStringSubmatch(block)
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
	morphQueryRe = regexp.MustCompile(`^([EGH][0-9]+)\|(.*)$`)
	// Hebrew stem names use a curly quote (hif‘il, pi“el) and an infinitive
	// construct uses parentheses. Those characters are data, not SQL.
	morphLikeRe = regexp.MustCompile(`^[%_,a-zA-Z0-9 \-()‘’“”]+$`)
	morphCodeRe = regexp.MustCompile(`^[A-Za-z0-9.]+$`)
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
		clause += ` AND Morphology LIKE ?`
		args = append(args, part)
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
	clause, args, ok := morphologyWhere(query, books, chapter)
	if !ok {
		return nil, false
	}
	conn, err := OpenReadOnly(morphDB)
	if err != nil {
		return [][3]int{}, false
	}
	q := `SELECT DISTINCT Book, Chapter, Verse FROM morphology WHERE ` + clause + ` ORDER BY Book, Chapter, Verse`
	if limit > 0 {
		q += ` LIMIT ?`
		args = append(args, limit+1)
	}
	rows, err := conn.Query(q, args...)
	if err != nil {
		return [][3]int{}, false
	}
	defer rows.Close()
	for rows.Next() {
		var b, c, v int
		if err := rows.Scan(&b, &c, &v); err == nil {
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
	return refs, limited
}

// MorphologyBreakdown counts the parsings for a lexical search, most common first.
func MorphologyBreakdown(morphDB, query string, books []int, chapter int) []MorphCount {
	clause, args, ok := morphologyWhere(query, books, chapter)
	if !ok {
		return []MorphCount{}
	}
	conn, err := OpenReadOnly(morphDB)
	if err != nil {
		return []MorphCount{}
	}
	rows, err := conn.Query(`SELECT Morphology, COUNT(*) FROM morphology WHERE `+clause+` GROUP BY Morphology ORDER BY 2 DESC LIMIT 25`, args...)
	if err != nil {
		return []MorphCount{}
	}
	defer rows.Close()
	var out []MorphCount
	for rows.Next() {
		var row MorphCount
		if err := rows.Scan(&row.Morphology, &row.Count); err != nil {
			continue
		}
		row.Morphology = strings.TrimRight(row.Morphology, ",")
		if row.Morphology != "" && row.Count > 0 {
			out = append(out, row)
		}
	}
	if out == nil {
		out = []MorphCount{}
	}
	return out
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
		Results:       []SearchVerseResult{},
		BookCounts:    map[int]int{},
		ChapterCounts: map[string]int{},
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
		if len(queryVector) == 0 || vectorDBPath == "" {
			return resp
		}
		if topSimilar <= 0 {
			topSimilar = 20
		}
		hits := SearchBibleVectors(vectorDBPath, queryVector, topSimilar, bookFilter)
		for _, h := range hits {
			refs = append(refs, parser.VerseRef{Book: h.Book, Chapter: h.Chapter, Verse: h.Verse})
		}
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

		for _, dbPath := range dbPaths {
			abb := strings.TrimSuffix(filepath.Base(dbPath), ".bible")
			conn, err := OpenReadOnly(dbPath)
			if err != nil {
				continue
			}
			for i, r := range unique {
				ck := fmt.Sprintf("%d:%d", r.Book, r.Chapter)
				if r.IsRange() {
					expanded := p.ExpandRefs([]parser.VerseRef{r})
					var sb strings.Builder
					b1, c1, v1 := r.Book, r.Chapter, r.Verse
					for _, bcv := range expanded {
						var txt string
						if err := conn.QueryRow("SELECT Scripture FROM Verses WHERE Book=? AND Chapter=? AND Verse=?", bcv[0], bcv[1], bcv[2]).Scan(&txt); err != nil {
							continue
						}
						sb.WriteString(fmt.Sprintf("<vid>%d</vid> %s ", bcv[2], present(txt, abb)))
					}
					if sb.Len() == 0 {
						continue
					}
					resp.BookCounts[r.Book]++
					resp.ChapterCounts[ck]++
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
					var txt string
					if err := conn.QueryRow("SELECT Scripture FROM Verses WHERE Book=? AND Chapter=? AND Verse=?", r.Book, r.Chapter, r.Verse).Scan(&txt); err != nil {
						continue
					}
					resp.BookCounts[r.Book]++
					resp.ChapterCounts[ck]++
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

	// Literal or Regex search concurrently across dbPaths
	bookClause := ""
	if len(bookFilter) > 0 {
		strs := make([]string, len(bookFilter))
		for i, b := range bookFilter {
			strs[i] = fmt.Sprintf("%d", b)
		}
		bookClause = "Book IN (" + strings.Join(strs, ",") + ") AND "
	}

	pattern := userInput
	op := "REGEXP"
	if searchMode == 1 {
		op, pattern = literalVersePattern(userInput, caseSensitive)
	} else if !caseSensitive && !strings.HasPrefix(pattern, "(?i)") {
		pattern = "(?i)" + pattern
	}

	type dbRes struct {
		rows []SearchVerseResult
		bc   map[int]int
		cc   map[string]int
	}
	resChan := make(chan dbRes, len(dbPaths))
	var wg sync.WaitGroup

	for _, dbPath := range dbPaths {
		wg.Add(1)
		go func(dp string) {
			defer wg.Done()
			abb := strings.TrimSuffix(filepath.Base(dp), ".bible")
			conn, err := OpenReadOnly(dp)
			if err != nil {
				return
			}
			ctx := context.Background()
			raw, err := conn.Conn(ctx)
			if err != nil {
				return
			}
			defer func() {
				if searchMode == 1 && caseSensitive {
					_, _ = raw.ExecContext(ctx, "PRAGMA case_sensitive_like = false")
				}
				_ = raw.Close()
			}()
			if op == "LIKE" && caseSensitive {
				if _, err := raw.ExecContext(ctx, "PRAGMA case_sensitive_like = true"); err != nil {
					return
				}
			}
			var hasPlain int
			_ = conn.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='VersesPlain'").Scan(&hasPlain)
			table := "Verses"
			if hasPlain > 0 {
				table = "VersesPlain"
			}
			match := fmt.Sprintf("Scripture %s ?", op)
			if op == "LIKE" {
				match += ` ESCAPE '\'`
			}
			q := fmt.Sprintf("SELECT Book, Chapter, Verse, Scripture FROM %s WHERE %s(%s) ORDER BY Book, Chapter, Verse", table, bookClause, match)
			rows, err := raw.QueryContext(ctx, q, pattern)
			if err != nil {
				return
			}
			defer rows.Close()

			local := dbRes{bc: map[int]int{}, cc: map[string]int{}}
			for rows.Next() {
				var b, c, v int
				var txt string
				if err := rows.Scan(&b, &c, &v, &txt); err != nil {
					continue
				}
				local.bc[b]++
				local.cc[fmt.Sprintf("%d:%d", b, c)]++
				if uncapped || len(local.rows) < versesLimit {
					if hasPlain > 0 && htmlOut {
						var rich string
						if err := conn.QueryRow("SELECT Scripture FROM Verses WHERE Book=? AND Chapter=? AND Verse=?", b, c, v).Scan(&rich); err == nil {
							txt = rich
						}
					}
					txt = present(txt, abb)
					refStr := p.BcvToVerseReference(parser.VerseRef{Book: b, Chapter: c, Verse: v}, false)
					if len(dbPaths) > 1 {
						refStr += " [" + abb + "]"
					}
					local.rows = append(local.rows, SearchVerseResult{
						Ref: refStr, Content: txt, Bible: abb, Book: b, Chapter: c, Verse: v,
					})
				}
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
		Results:       []SearchVerseResult{},
		BookCounts:    map[int]int{},
		ChapterCounts: map[string]int{},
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
		if r[0] <= 0 || r[1] <= 0 || r[2] <= 0 || seen[r] {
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
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return out
	}
	p := parser.NewVerseParser(lang)
	seen := map[[3]int]bool{}
	for _, r := range refs {
		if r[0] <= 0 || r[1] <= 0 || r[2] <= 0 || seen[r] {
			continue
		}
		seen[r] = true
		var txt string
		if err := conn.QueryRow("SELECT Scripture FROM Verses WHERE Book=? AND Chapter=? AND Verse=?", r[0], r[1], r[2]).Scan(&txt); err != nil {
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
