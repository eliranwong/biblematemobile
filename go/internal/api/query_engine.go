package api

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"BibleMateMobile/internal/config"
	"BibleMateMobile/internal/db"
	"BibleMateMobile/internal/parser"
	"BibleMateMobile/internal/staticdata"
)

var (
	studyRefRe    = regexp.MustCompile(`(?s)<ref\b([^>]*)>(.*?)</ref>`)
	entryIDRe     = regexp.MustCompile(`[A-Za-z]+[0-9]+[A-Za-z0-9]*`)
	strongTickRe  = regexp.MustCompile(`([HG][0-9]+[a-z]*)([\n ])`)
	morphCountRe  = regexp.MustCompile(`(?m)^([0-9]+) \(([^()\n]+)\)`)
	parenLineRe   = regexp.MustCompile(`(?m)^\(([^()\n]+)\)`)
	leftoverTagRe = regexp.MustCompile(`<[^<>]*?>`)
)

type Engine struct {
	Cfg *config.Manager
}

func NewEngine(cfg *config.Manager) *Engine {
	return &Engine{Cfg: cfg}
}

// Execute parses and executes a triple-colon API query: `{keyword}:::{options}:::{query}`
func (e *Engine) Execute(rawQuery, lang string, custom bool) string {
	switch strings.ToLower(strings.TrimSpace(rawQuery)) {
	case ".help":
		return apiHelp
	case ".resources":
		return e.resourcesJSON(custom)
	}
	return refineToolMarkdown(e.executeRaw(rawQuery, lang, custom))
}

const apiHelp = `# API Query

The commands ` + "`.help`" + ` and ` + "`.resources`" + ` are reserved.

` + "`.help`" + ` returns this guide. ` + "`.resources`" + ` lists the installed Bibles and study modules.

## Standard Queries

A query is a keyword, then ` + "`:::`" + `, then its options. An option marked with * can be omitted. Separate multiple values with commas, such as KJV,NET.

## Keywords

* chapter — chapter:::{bible}*:::{chapter reference} — chapter:::John 3
* comparechapter — comparechapter:::{bibles}*:::{chapter reference} — comparechapter:::KJV,CUV:::John 3
* verses — verses:::{bibles}*:::{verse references} — verses:::John 3:16; Rom 5:8
* search — literal and semantic — search:::{bibles or books}*:::{words}
* literal — literal string search — literal:::KJV:::love
* regex — regular expression search — regex:::Jesus.*?love
* semantic — semantic search — semantic:::Jesus love
* morphology — morphology:::{verse references} — morphology:::John 3:16
* commentary — commentary:::{module}*:::{verse references} — commentary:::John 3:16
* treasury — treasury:::{verse references} — treasury:::John 3:16
* xrefs — xrefs:::{bible}*:::{verse references} — xrefs:::John 3:16
* chronology — chronology:::{words}* — chronology:::70 AD
* promises — promises:::{bible}*:::{entry} — promises:::1.1
* parallels — parallels:::{bible}*:::{entry} — parallels:::1.1
* topics — topics:::{entry} — topics:::NAV100
* characters — characters:::{entry} — characters:::BP100
* locations — locations:::{entry} — locations:::BL100
* names — names:::{name} — names:::Joshua
* dictionaries — dictionaries:::{entry} — dictionaries:::EAS100
* encyclopedias — encyclopedias:::{entry} — encyclopedias:::ISBE100
* lexicons — lexicons:::{lexicon}*:::{entry} — lexicons:::H1
`

func (e *Engine) resourcesJSON(custom bool) string {
	bibles := e.Cfg.GetBibleVersionList(custom)
	bibleNames := make([]string, len(bibles))
	for i, abb := range bibles {
		bibleNames[i] = e.Cfg.GetBibleVersionName(abb, custom)
	}
	commentaries := e.Cfg.GetCommentaryList(custom)
	commentaryNames := make([]string, len(commentaries))
	for i, abb := range commentaries {
		commentaryNames[i] = e.Cfg.GetCommentaryName(abb, custom)
	}
	dictKeys := sortedMapKeys(config.Dictionaries)
	encycKeys := sortedMapKeys(config.Encyclopedias)
	topicKeys := sortedMapKeys(config.Topics)
	payload := map[string]any{
		"bibleListAbb":        bibles,
		"bibleList":           bibleNames,
		"commentaryListAbb":   commentaries,
		"commentaryList":      commentaryNames,
		"lexiconList":         e.Cfg.GetLexiconList(custom),
		"dictionaryListAbb":   dictKeys,
		"dictionaryList":      namesForKeys(config.Dictionaries, dictKeys),
		"encyclopediaListAbb": encycKeys,
		"encyclopediaList":    namesForKeys(config.Encyclopedias, encycKeys),
		"topicListAbb":        topicKeys,
		"topicList":           namesForKeys(config.Topics, topicKeys),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "{}"
	}
	return string(raw)
}

func sortedMapKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func namesForKeys(m map[string]string, keys []string) []string {
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = m[k]
	}
	return out
}

func (e *Engine) executeRaw(rawQuery, lang string, custom bool) string {
	rawQuery = strings.TrimSpace(rawQuery)
	if rawQuery == "" {
		return "[NO_CONTENT]"
	}
	parts := strings.SplitN(rawQuery, ":::", 2)
	if len(parts) < 2 {
		return e.getVerses(rawQuery, lang, custom)
	}
	keyword := strings.ToLower(strings.TrimSpace(parts[0]))
	rest := parts[1]

	switch keyword {
	case "chapter":
		return e.getChapter(rest, lang, custom)
	case "comparechapter":
		return e.getCompareChapters(rest, lang, custom)
	case "verses", "bible":
		return e.getVerses(rest, lang, custom)
	case "literal":
		return e.searchVerses(rest, 1, lang, custom)
	case "regex":
		return e.searchVerses(rest, 2, lang, custom)
	case "search":
		lit := e.searchVerses(rest, 1, lang, custom)
		sem := e.searchVerses(rest, 3, lang, custom)
		if lit == "" {
			lit = "[NO_CONTENT]"
		}
		if sem == "" {
			sem = "[NO_CONTENT]"
		}
		return "## Literal Search\n\n" + lit + "\n\n## Semantic Search\n\n" + sem
	case "semantic":
		return e.searchVerses(rest, 3, lang, custom)
	case "morphology":
		return e.getMorphology(rest, lang, custom)
	case "commentary":
		return e.getCommentary(rest, lang, custom)
	case "xrefs", "crossreference":
		return e.getXrefs(rest, lang, custom)
	case "treasury", "tske":
		return e.getTreasury(rest, lang)
	case "promises":
		return e.getCollection("PROMISES", "Promises", rest, lang, custom)
	case "parallels":
		return e.getCollection("PARALLEL", "Parallels", rest, lang, custom)
	case "lexicons", "lexicon":
		return e.getLexicon(rest, custom)
	case "chronology":
		return e.getChronology(rest)
	case "topics":
		return e.getEXLB("exlbt", rest, lang)
	case "locations":
		return e.getEXLB("exlbl", rest, lang)
	case "characters":
		return e.getEXLB("exlbp", rest, lang)
	case "names":
		return e.getNames(rest, lang)
	case "dictionaries":
		return studyMarkdown(db.FetchDataEntry(filepath.Join(e.Cfg.DataDir, "data", "dictionary.data"), "Dictionary", rest))
	case "encyclopedias":
		return e.getEncyclopedia(rest)
	default:
		return "[NO_CONTENT]"
	}
}

func (e *Engine) resolveOptions(q, defaultBible string, custom bool) ([]string, []int, string) {
	available := map[string]bool{}
	for _, b := range e.Cfg.GetBibleVersionList(custom) {
		available[b] = true
	}
	selectedBibles := []string{defaultBible}
	var selectedBooks []int
	if strings.Contains(q, ":::") {
		spl := strings.SplitN(q, ":::", 2)
		opts := spl[0]
		q = spl[1]
		var vb []string
		bookSet := map[int]bool{}
		for _, item := range strings.Split(opts, ",") {
			item = strings.TrimSpace(item)
			if available[item] {
				vb = append(vb, item)
			} else if item == "OT" {
				for i := 1; i <= 39; i++ {
					bookSet[i] = true
				}
			} else if item == "NT" {
				for i := 40; i <= 66; i++ {
					bookSet[i] = true
				}
			} else if id, ok := parser.LookupBook(item); ok {
				bookSet[id] = true
			}
		}
		if len(vb) > 0 {
			selectedBibles = vb
		}
		for id := range bookSet {
			selectedBooks = append(selectedBooks, id)
		}
	}
	return selectedBibles, selectedBooks, q
}

func (e *Engine) getChapter(q, lang string, custom bool) string {
	bibles, _, query := e.resolveOptions(q, e.Cfg.GetDefaultBible(lang), custom)
	module := bibles[0]
	p := parser.NewVerseParser(lang)
	refs := p.ExtractAllReferences(query, false)
	dbPath := e.Cfg.GetBiblePath(module, custom)
	var chapters []string
	seen := map[[2]int]bool{}
	for _, r := range refs {
		k := [2]int{r.Book, r.Chapter}
		if seen[k] {
			continue
		}
		seen[k] = true
		verses, err := db.GetBibleChapterVerses(dbPath, r.Book, r.Chapter)
		if err != nil || len(verses) == 0 {
			continue
		}
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("## %s [%s]\n\n", p.BcvToVerseReference(r, true), module))
		for _, v := range verses {
			sb.WriteString(fmt.Sprintf("(%d) %s\n", v.Verse, parser.StripHTML(v.Text)))
		}
		chapters = append(chapters, sb.String())
	}
	return strings.Join(chapters, "\n---\n")
}

func (e *Engine) getCompareChapters(q, lang string, custom bool) string {
	bibles, _, query := e.resolveOptions(q, e.Cfg.GetDefaultBible(lang), custom)
	if len(bibles) == 1 && bibles[0] == "NET" {
		bibles = []string{"NET", "AHGB-Int"}
	}
	var out []string
	for _, b := range bibles {
		out = append(out, e.getChapter(b+":::"+query, lang, custom))
	}
	return strings.Join(out, "\n---\n")
}

func (e *Engine) getVerses(q, lang string, custom bool) string {
	bibles, _, query := e.resolveOptions(q, e.Cfg.GetDefaultBible(lang), custom)
	var paths []string
	for _, b := range bibles {
		if p := e.Cfg.GetBiblePath(b, custom); p != "" {
			paths = append(paths, p)
		}
	}
	res := db.SearchBibleContent(query, paths, nil, 1, 20, false, e.Cfg.GetSettings().VersesLimit, lang, false, "", nil)
	var lines []string
	for _, r := range res.Results {
		lines = append(lines, fmt.Sprintf("(%s) %s", r.Ref, r.Content))
	}
	return strings.Join(lines, "\n")
}

func (e *Engine) searchVerses(q string, mode int, lang string, custom bool) string {
	bibles, books, query := e.resolveOptions(q, e.Cfg.GetDefaultBible(lang), custom)
	var paths []string
	for _, b := range bibles {
		if p := e.Cfg.GetBiblePath(b, custom); p != "" {
			paths = append(paths, p)
		}
	}
	top := e.Cfg.GetSettings().TopSimilarVerses
	var queryVector []float32
	vectorPath := ""
	if mode == 3 {
		vectorPath = filepath.Join(e.Cfg.DataDir, "vectors", "bible.db")
		queryVector, _ = db.EmbedQuery(query, e.Cfg.GetSettings().OllamaServer)
	}
	res := db.SearchBibleContent(query, paths, books, mode, top, false, e.Cfg.GetSettings().VersesLimit, lang, false, vectorPath, queryVector)
	var lines []string
	for _, r := range res.Results {
		lines = append(lines, fmt.Sprintf("(%s) %s", r.Ref, r.Content))
	}
	return strings.Join(lines, "\n")
}

func (e *Engine) getMorphology(q, lang string, custom bool) string {
	p := parser.NewVerseParser(lang)
	morphDB := e.Cfg.ResolveDB("morphology.sqlite", custom)
	var out []string
	for _, bcv := range p.ExtractExhaustiveReferences(q) {
		words := db.FetchMorphology(morphDB, bcv[0], bcv[1], bcv[2])
		if len(words) == 0 {
			continue
		}
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("## Morphology - %s\n\n", p.BcvToVerseReference(parser.VerseRef{Book: bcv[0], Chapter: bcv[1], Verse: bcv[2]}, false)))
		for _, w := range words {
			sb.WriteString(fmt.Sprintf("- **%s** (%s): %s — %s\n", w.Word, w.LexicalEntry, w.Morphology, w.Gloss))
		}
		out = append(out, sb.String())
	}
	return strings.Join(out, "\n\n---\n\n")
}

func (e *Engine) getCommentary(q, lang string, custom bool) string {
	module := "AIC"
	if lang == "tc" {
		module = "AICTC"
	} else if lang == "sc" {
		module = "AICSC"
	}
	if strings.Contains(q, ":::") {
		spl := strings.SplitN(q, ":::", 2)
		if e.Cfg.GetCommentaryPath(spl[0], custom) != "" {
			module = spl[0]
		}
		q = spl[1]
	}
	dbPath := e.Cfg.GetCommentaryPath(module, custom)
	p := parser.NewVerseParser(lang)
	type span struct {
		b, c   int
		verses []int
	}
	var spans []span
	for _, bcv := range p.ExtractExhaustiveReferences(q) {
		if len(spans) > 0 {
			last := &spans[len(spans)-1]
			if last.b == bcv[0] && last.c == bcv[1] {
				last.verses = append(last.verses, bcv[2])
				continue
			}
		}
		spans = append(spans, span{b: bcv[0], c: bcv[1], verses: []int{bcv[2]}})
	}
	var out []string
	for _, sp := range spans {
		html := db.FetchCommentarySpan(dbPath, sp.b, sp.c, sp.verses, lang)
		if html == "" {
			continue
		}
		label := parser.VerseRef{Book: sp.b, Chapter: sp.c, Verse: sp.verses[0]}
		if len(sp.verses) > 1 {
			contiguous := true
			for i := 1; i < len(sp.verses); i++ {
				if sp.verses[i] != sp.verses[0]+i {
					contiguous = false
					break
				}
			}
			if contiguous {
				label.EndVerse = sp.verses[len(sp.verses)-1]
			}
		}
		out = append(out, fmt.Sprintf("## %s - %s\n\n%s", module, p.BcvToVerseReference(label, false), studyMarkdown(html)))
	}
	return strings.Join(out, "\n\n---\n\n")
}

func (e *Engine) getXrefs(q, lang string, custom bool) string {
	bibles, _, query := e.resolveOptions(q, e.Cfg.GetDefaultBible(lang), custom)
	module := bibles[0]
	p := parser.NewVerseParser(lang)
	xrefDB := filepath.Join(e.Cfg.DataDir, "cross-reference.sqlite")
	var out []string
	for _, bcv := range p.ExtractExhaustiveReferences(query) {
		xr := db.FetchXrefs(xrefDB, bcv[0], bcv[1], bcv[2])
		if xr == "" {
			continue
		}
		refStr := p.BcvToVerseReference(parser.VerseRef{Book: bcv[0], Chapter: bcv[1], Verse: bcv[2]}, false)
		verses := e.getVerses(module+":::"+refStr+"; "+xr, lang, custom)
		out = append(out, fmt.Sprintf("## Cross References - %s\n\n%s", refStr, verses))
	}
	return strings.Join(out, "\n\n---\n\n")
}

func (e *Engine) getTreasury(q, lang string) string {
	p := parser.NewVerseParser(lang)
	xrefDB := filepath.Join(e.Cfg.DataDir, "cross-reference.sqlite")
	var out []string
	for _, bcv := range p.ExtractExhaustiveReferences(q) {
		html := db.FetchTSKE(xrefDB, bcv[0], bcv[1], bcv[2])
		if html != "" {
			refStr := p.BcvToVerseReference(parser.VerseRef{Book: bcv[0], Chapter: bcv[1], Verse: bcv[2]}, false)
			out = append(out, fmt.Sprintf("## TSKE - %s\n\n%s", refStr, studyMarkdown(html)))
		}
	}
	return strings.Join(out, "\n\n---\n\n")
}

func (e *Engine) getCollection(table, label, q, lang string, custom bool) string {
	bibles, _, query := e.resolveOptions(q, e.Cfg.GetDefaultBible(lang), custom)
	collDB := filepath.Join(e.Cfg.DataDir, "collections3.sqlite")
	topic, passages := db.FetchCollectionEntry(collDB, table, query)
	if passages == "" {
		return "[NO_CONTENT]"
	}
	verses := e.getVerses(bibles[0]+":::"+passages, lang, custom)
	return fmt.Sprintf("## %s - %s\n\n%s", label, topic, verses)
}

func (e *Engine) getLexicon(q string, custom bool) string {
	lex := "SECE"
	topic := q
	if strings.Contains(q, ":::") {
		spl := strings.SplitN(q, ":::", 2)
		lex = spl[0]
		topic = spl[1]
	}
	p := e.Cfg.GetLexiconPath(lex, custom)
	if p == "" {
		return "[NO_CONTENT]"
	}
	return studyMarkdown(db.FetchLexiconEntry(p, topic))
}

func (e *Engine) getChronology(q string) string {
	events := staticdata.Get().BibleEvents
	var sb strings.Builder
	sb.WriteString("## Bible Chronology\n\n")
	lq := strings.ToLower(strings.TrimSpace(q))
	for _, ev := range events {
		if lq == "" || strings.Contains(strings.ToLower(ev.Year), lq) || strings.Contains(strings.ToLower(ev.Event), lq) || strings.Contains(strings.ToLower(ev.Reference), lq) {
			sb.WriteString(fmt.Sprintf("- %s | %s | %s\n", ev.Year, ev.Event, ev.Reference))
		}
	}
	return sb.String()
}

func (e *Engine) getEXLB(table, q, lang string) string {
	if lang == "tc" || lang == "sc" {
		table += "_" + lang
	}
	html := db.FetchDataEntry(filepath.Join(e.Cfg.DataDir, "data", "exlb3.data"), table, q)
	if html == "" {
		return "[NO_CONTENT]"
	}
	return studyMarkdown(html)
}

func (e *Engine) getNames(q, lang string) string {
	tbl := "exlbn"
	if lang == "tc" || lang == "sc" {
		tbl += "_" + lang
	}
	conn, err := db.OpenReadOnly(filepath.Join(e.Cfg.DataDir, "vectors", "exlbn.db"))
	if err != nil {
		return ""
	}
	var entry string
	_ = conn.QueryRow(fmt.Sprintf("SELECT entry FROM %s WHERE path=? LIMIT 1", tbl), q).Scan(&entry)
	return entry
}

func (e *Engine) getEncyclopedia(q string) string {
	tbl := "ISB"
	if strings.Contains(q, ":::") {
		spl := strings.SplitN(q, ":::", 2)
		tbl = spl[0]
		q = spl[1]
	} else if len(q) >= 3 {
		prefix := q[:3]
		if _, ok := config.Encyclopedias[prefix]; ok {
			tbl = prefix
		}
	}
	return studyMarkdown(db.FetchDataEntry(filepath.Join(e.Cfg.DataDir, "data", "encyclopedia.data"), tbl, q))
}

// studyMarkdown keeps a lexicon or dictionary id that lives only in a link,
// and marks a gloss, before the article is flattened to text.
func studyMarkdown(html string) string {
	if html == "" {
		return ""
	}
	html = studyRefRe.ReplaceAllStringFunc(html, func(m string) string {
		sub := studyRefRe.FindStringSubmatch(m)
		if len(sub) != 3 {
			return m
		}
		ids := entryIDRe.FindAllString(sub[1], -1)
		if len(ids) == 0 {
			return m
		}
		id := ids[len(ids)-1]
		if strings.Contains(sub[2], id) {
			return m
		}
		return sub[2] + " [`" + id + "`]"
	})
	html = strings.ReplaceAll(html, "<gloss>", " `")
	html = strings.ReplaceAll(html, "</gloss>", "` ")
	return parser.HTMLToPlainText(html)
}

// refineToolMarkdown matches the web API's last pass: Strong's numbers are
// marked, count lines become lists, and leftover tags are dropped.
func refineToolMarkdown(content string) string {
	if content == "" || content == "[NO_CONTENT]" {
		return content
	}
	content += " "
	content = strongTickRe.ReplaceAllString(content, "[`$1`]$2")
	content = morphCountRe.ReplaceAllString(content, "- `$1` (`$2`)")
	content = parenLineRe.ReplaceAllString(content, "- (`$1`)")
	content = leftoverTagRe.ReplaceAllString(content, "")
	return strings.TrimRight(content, " \t")
}
