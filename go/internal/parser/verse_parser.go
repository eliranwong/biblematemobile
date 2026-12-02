package parser

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

//go:embed bible_books_data.json
var bibleBooksJSON []byte

type BooksData struct {
	Abbrev   map[string]map[string][]string `json:"abbrev"`
	Chapters map[string]int                 `json:"chapters"`
	Verses   map[string]map[string]int      `json:"verses"`
}

var (
	booksOnce sync.Once
	booksData BooksData
	bookAlias map[string]int // lowercase alias -> book number
	aliasKeys []string       // sorted longest-first for regex matching
)

func loadBooks() {
	booksOnce.Do(func() {
		_ = json.Unmarshal(bibleBooksJSON, &booksData)
		bookAlias = map[string]int{}
		for _, langMap := range booksData.Abbrev {
			for bStr, names := range langMap {
				bNum, err := strconv.Atoi(bStr)
				if err != nil || bNum <= 0 {
					continue
				}
				for _, n := range names {
					n = strings.TrimSpace(n)
					if n == "" {
						continue
					}
					key := strings.ToLower(n)
					if prev, exists := bookAlias[key]; exists && prev < bNum {
						continue
					}
					bookAlias[key] = bNum
				}
			}
		}
		// Add common English/Chinese abbreviations
		extra := map[string]int{
			"ge": 1, "gn": 1, "gen": 1, "ex": 2, "exo": 2, "le": 3, "lv": 3, "lev": 3, "nm": 4, "nu": 4, "dt": 5, "deu": 5,
			"jos": 6, "jdg": 7, "jg": 7, "ru": 8, "rth": 8, "1sa": 9, "2sa": 10, "1ki": 11, "1kin": 11, "1king": 11, "2ki": 12, "2kin": 12, "2king": 12, "3ki": 11, "3kin": 11, "3king": 11, "3kings": 11, "3kgs": 11, "4ki": 12, "4kin": 12, "4king": 12, "4kings": 12, "4kgs": 12, "1ch": 13, "1 chr": 13, "2ch": 14, "2 chr": 14,
			"ezr": 15, "ne": 16, "est": 17, "jb": 18, "ps": 19, "psa": 19, "psal": 19, "psalm": 19, "pr": 20, "pro": 20,
			"ec": 21, "ecc": 21, "eccles": 21, "sos": 22, "ss": 22, "son": 22, "cant": 22, "canticles": 22, "song solomon": 22, "song of solomon": 22, "is": 23, "isa": 23, "je": 24, "jer": 24, "la": 25,
			"eze": 26, "ezk": 26, "da": 27, "dn": 27, "ho": 28, "jl": 29, "joe": 29, "am": 30, "amo": 30, "lamo": 25, "ob": 31, "oba": 31, "jnh": 32, "jon": 32,
			"mi": 33, "na": 34, "hb": 35, "zep": 36, "hg": 37, "zec": 38, "ml": 39,
			"mt": 40, "mat": 40, "mk": 41, "mar": 41, "mrk": 41, "lk": 42, "luk": 42, "jn": 43, "joh": 43, "ac": 44, "act": 44, "rm": 45, "ro": 45,
			"1co": 46, "2co": 47, "ga": 48, "ep": 49, "php": 50, "phi": 50, "col": 51, "1th": 52, "1thes": 52, "2th": 53, "2thes": 53,
			"1ti": 54, "2ti": 55, "tit": 56, "phm": 57, "he": 58, "jas": 59, "jm": 59,
			"1pe": 60, "2pe": 61, "1jn": 62, "1jh": 62, "1jo": 62, "2jn": 63, "2jo": 63, "3jn": 64, "3jo": 64, "jud": 65, "judeu": 65, "re": 66, "rv": 66, "apoc": 66, "jam": 59,
			"1ma": 81, "2ma": 82, "3ma": 83, "4ma": 84, "1mac": 81, "2mac": 82, "3mac": 83, "4mac": 84, "1es": 76, "1esdr": 76, "2es": 77, "2esdr": 77, "ecclus": 87, "ecclesiasticus": 87, "wisd": 89, "wisdom": 89, "sap": 89,
			"song of three child": 72, "song of three children": 72, "song of the three holy children": 72,
			"greek esther": 192, "esther (greek)": 192, "gk esth": 192,
		}
		for k, v := range extra {
			if _, exists := bookAlias[k]; !exists {
				bookAlias[k] = v
			}
		}
		// "1Thess" does not match the spaced form "1 Thess" used in notes and the Parousia page.
		spaced := map[string]int{}
		for k, v := range bookAlias {
			if len(k) >= 2 && k[0] >= '1' && k[0] <= '4' && k[1] != ' ' {
				spaced[k[:1]+" "+k[1:]] = v
			}
		}
		for k, v := range spaced {
			if _, exists := bookAlias[k]; !exists {
				bookAlias[k] = v
			}
		}
		aliasKeys = make([]string, 0, len(bookAlias))
		for k := range bookAlias {
			aliasKeys = append(aliasKeys, k)
		}
		sort.Slice(aliasKeys, func(i, j int) bool {
			if len(aliasKeys[i]) != len(aliasKeys[j]) {
				return len(aliasKeys[i]) > len(aliasKeys[j])
			}
			return aliasKeys[i] < aliasKeys[j]
		})
	})
}

// QueryTooShort reports an empty search or a single ASCII letter.
// One Hebrew, Greek, or Chinese character is a real query.
func QueryTooShort(query string) bool {
	rs := []rune(strings.TrimSpace(query))
	if len(rs) == 0 || (len(rs) == 1 && rs[0] <= 127) {
		return true
	}
	return false
}

func LookupBook(name string) (int, bool) {
	loadBooks()
	n, ok := bookAlias[strings.ToLower(strings.TrimSpace(name))]
	return n, ok && n > 0
}

func GetBooksData() BooksData {
	loadBooks()
	return booksData
}

func GetCanonicalBookNames() []string {
	loadBooks()
	out := make([]string, 0, 66)
	for i := 1; i <= 66; i++ {
		if pair, ok := booksData.Abbrev["eng"][strconv.Itoa(i)]; ok && len(pair) > 0 {
			out = append(out, pair[0])
		}
	}
	return out
}

func GetBookName(b int, lang string, full bool) string {
	loadBooks()
	if lang != "tc" && lang != "sc" {
		lang = "eng"
	}
	pair, ok := booksData.Abbrev[lang][strconv.Itoa(b)]
	if !ok || len(pair) == 0 {
		pair = booksData.Abbrev["eng"][strconv.Itoa(b)]
	}
	if len(pair) == 0 {
		return fmt.Sprintf("Book %d", b)
	}
	if full && len(pair) > 1 && pair[1] != "" {
		return pair[1]
	}
	return pair[0]
}

func GetChaptersCount(b int) int {
	loadBooks()
	return booksData.Chapters[strconv.Itoa(b)]
}

func realVerse(book, chapter, verse int) bool {
	if chapter < 1 || verse < 1 {
		return false
	}
	if n := GetChaptersCount(book); n > 0 && chapter > n {
		return false
	}
	if n := GetVersesCount(book, chapter); n > 0 && verse > n {
		return false
	}
	return true
}

// gluedVerseSpan reads a missing hyphen, as in 2 Chr 24:2022 for verses 20–22.
// A verse the chapter actually contains, such as Psalm 119:100, stays one verse.
func gluedVerseSpan(book, chapter, verse int) (start, end int, ok bool) {
	if verse < 1000 || verse > 9999 || realVerse(book, chapter, verse) {
		return 0, 0, false
	}
	start = verse / 100
	end = verse % 100
	if start < 1 || end <= start || !realVerse(book, chapter, start) || !realVerse(book, chapter, end) {
		return 0, 0, false
	}
	return start, end, true
}

func GetVersesCount(b, c int) int {
	loadBooks()
	if m, ok := booksData.Verses[strconv.Itoa(b)]; ok {
		return m[strconv.Itoa(c)]
	}
	return 0
}

type VerseRef struct {
	Book       int
	Chapter    int
	Verse      int
	EndChapter int // 0 if single verse/range in same chapter
	EndVerse   int // 0 if single verse
}

func (r VerseRef) IsRange() bool {
	return r.EndChapter > 0 || r.EndVerse > 0
}

var (
	bcvTagRe          = regexp.MustCompile(`bcv\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)(?:\s*,\s*(\d+)\s*,\s*(\d+))?\s*\)`)
	refSegRe          = regexp.MustCompile(`(\d+)(?:\s*[:：]\s*(\d+)(?:\s*[-–]\s*(\d+)(?:\s*[:：]\s*(\d+))?)?)?`)
	chapterSpanRe     = regexp.MustCompile(`^(\d+)\s*-+\s*(\d+)$`)
	oneChapterPieceRe = regexp.MustCompile(`^(\d{1,3})(?:\s*[-–]\s*(\d{1,3}))?$`)
)

type VerseParser struct {
	Language string
}

func NewVerseParser(lang string) *VerseParser {
	loadBooks()
	if lang == "" {
		lang = "eng"
	}
	return &VerseParser{Language: lang}
}

func (p *VerseParser) BcvToVerseReference(ref VerseRef, isChapter bool) string {
	name := GetBookName(ref.Book, p.Language, false)
	if isChapter {
		return fmt.Sprintf("%s %d", name, ref.Chapter)
	}
	if ref.EndChapter > 0 && ref.EndVerse > 0 {
		return fmt.Sprintf("%s %d:%d-%d:%d", name, ref.Chapter, ref.Verse, ref.EndChapter, ref.EndVerse)
	}
	if ref.EndVerse > 0 && ref.EndVerse != ref.Verse {
		return fmt.Sprintf("%s %d:%d-%d", name, ref.Chapter, ref.Verse, ref.EndVerse)
	}
	return fmt.Sprintf("%s %d:%d", name, ref.Chapter, ref.Verse)
}

// CitesVerse reports whether text names a Bible verse. A month, a personal
// name, or a Josephus citation does not.
func CitesVerse(text string) bool {
	return len(NewVerseParser("eng").ExtractAllReferences(text, false)) > 0
}

func (p *VerseParser) ExtractAllReferences(input string, tagged bool) []VerseRef {
	loadBooks()
	var refs []VerseRef

	if tagged {
		for _, m := range bcvTagRe.FindAllStringSubmatch(input, -1) {
			b, _ := strconv.Atoi(m[1])
			c, _ := strconv.Atoi(m[2])
			v, _ := strconv.Atoi(m[3])
			r := VerseRef{Book: b, Chapter: c, Verse: v}
			if m[4] != "" && m[5] != "" {
				r.EndChapter, _ = strconv.Atoi(m[4])
				r.EndVerse, _ = strconv.Atoi(m[5])
			}
			refs = append(refs, r)
		}
		if len(refs) > 0 {
			return refs
		}
	}

	// Normalize Chinese full-width punctuation and the dashes used in chronology ranges.
	// A chronology range is often written with two hyphens, as in Acts 3:1 --4:31.
	norm := strings.NewReplacer("：", ":", "；", ";", "，", ",", "、", ",", "－", "-", "—", "-", "–", "-", "||", ";").Replace(input)
	norm = strings.ReplaceAll(norm, "--", "-")
	norm = normalizeRomanBooks(norm)
	// A slash separates passages, as in "2 Chr 29:3 / Isaiah 14:28-32".
	parts := strings.FieldsFunc(norm, func(r rune) bool {
		return r == ';' || r == '\n' || r == '/'
	})

	lastBook := 0
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		// "cf. Rom 15:24" is Romans. The lead is not part of the book name.
		part = stripCitationLead(part)
		if part == "" {
			continue
		}
		// "Mar 16" in the chronology is March 16. "Mark 16" and "Mar 16:1" stay Mark.
		if strings.HasPrefix(strings.ToLower(part), "mar ") && !strings.Contains(part, ":") {
			continue
		}
		bookNum, rest := matchLeadingBook(part)
		if bookNum > 0 {
			lastBook = bookNum
		} else if lastBook > 0 && verseContinuation(part) {
			bookNum = lastBook
			rest = part
		} else {
			continue
		}

		// Handle comma-separated sub-references within the same book/chapter
		lastChap := 1
		subParts := strings.Split(rest, ",")
		for _, sp := range subParts {
			sp = strings.TrimSpace(sp)
			if sp == "" {
				continue
			}
			// Range like "1-3" after a chapter:verse
			if !strings.Contains(sp, ":") && lastChap > 0 && strings.Contains(sp, "-") {
				// Could be verse range "16-18" if we already had a colon in this part
				if strings.Contains(rest, ":") {
					bounds := strings.SplitN(sp, "-", 2)
					v1, err1 := strconv.Atoi(strings.TrimSpace(bounds[0]))
					v2, err2 := strconv.Atoi(strings.TrimSpace(bounds[1]))
					if err1 == nil && err2 == nil && realVerse(bookNum, lastChap, v1) {
						refs = append(refs, VerseRef{Book: bookNum, Chapter: lastChap, Verse: v1, EndChapter: lastChap, EndVerse: v2})
						continue
					}
				}
			}
			if !strings.Contains(sp, ":") && strings.Contains(rest, ":") {
				if v, err := strconv.Atoi(sp); err == nil && realVerse(bookNum, lastChap, v) {
					refs = append(refs, VerseRef{Book: bookNum, Chapter: lastChap, Verse: v})
					continue
				}
			}

			// Jude 14, Philemon 10, and 2 John 7 name a verse. Those books have one chapter.
			if GetChaptersCount(bookNum) == 1 && !strings.Contains(sp, ":") && oneChapterPieceRe.MatchString(sp) {
				if ref, ok := oneChapterPiece(bookNum, sp); ok {
					refs = append(refs, ref)
					lastChap = 1
				}
				continue
			}

			if !strings.Contains(sp, ":") {
				if rm := chapterSpanRe.FindStringSubmatch(sp); rm != nil {
					c1, _ := strconv.Atoi(rm[1])
					c2, _ := strconv.Atoi(rm[2])
					if c1 > 0 && c2 >= c1 && c2 <= GetChaptersCount(bookNum) {
						refs = append(refs, VerseRef{Book: bookNum, Chapter: c1, Verse: 1, EndChapter: c2})
						lastChap = c2
						continue
					}
				}
			}
			m := refSegRe.FindStringSubmatch(sp)
			loc := refSegRe.FindStringSubmatchIndex(sp)
			if m == nil || loc == nil {
				continue
			}
			c1, _ := strconv.Atoi(m[1])
			if c1 <= 0 {
				continue
			}
			lastChap = c1
			if m[2] == "" {
				// Chapter-only reference (e.g. "John 3")
				if realVerse(bookNum, c1, 1) {
					refs = append(refs, VerseRef{Book: bookNum, Chapter: c1, Verse: 1})
				}
				continue
			}
			v1, _ := strconv.Atoi(m[2])
			if !realVerse(bookNum, c1, v1) {
				if m[3] == "" {
					if start, end, ok := gluedVerseSpan(bookNum, c1, v1); ok {
						refs = append(refs, VerseRef{Book: bookNum, Chapter: c1, Verse: start, EndChapter: c1, EndVerse: end})
					}
				}
				continue
			}
			if m[3] != "" && m[4] != "" {
				c2, _ := strconv.Atoi(m[3])
				v2, _ := strconv.Atoi(m[4])
				refs = append(refs, VerseRef{Book: bookNum, Chapter: c1, Verse: v1, EndChapter: c2, EndVerse: v2})
				lastChap = c2
			} else if m[3] != "" {
				v2, _ := strconv.Atoi(m[3])
				refs = append(refs, VerseRef{Book: bookNum, Chapter: c1, Verse: v1, EndChapter: c1, EndVerse: v2})
			} else {
				refs = append(refs, VerseRef{Book: bookNum, Chapter: c1, Verse: v1})
			}
			refs, lastChap = attachRepeatedBook(refs, bookNum, sp, loc[1], lastChap)
		}
	}
	return refs
}

// attachRepeatedBook reads a range that names the book again, such as
// "Eph 4:32-Eph 5:2". The same book becomes one range. A different book,
// such as "2Chr 36:22-Ezra 1:3", keeps the second verse beside the first.
func attachRepeatedBook(refs []VerseRef, bookNum int, sp string, matchEnd, lastChap int) ([]VerseRef, int) {
	if matchEnd < 0 || matchEnd >= len(sp) || len(refs) == 0 {
		return refs, lastChap
	}
	suffix := strings.TrimSpace(sp[matchEnd:])
	if suffix == "" || suffix[0] != '-' {
		return refs, lastChap
	}
	endBook, endRest := matchLeadingBook(strings.TrimLeft(suffix, "- \t"))
	if endBook <= 0 {
		return refs, lastChap
	}
	end := refSegRe.FindStringSubmatch(strings.TrimSpace(endRest))
	if end == nil || end[2] == "" {
		return refs, lastChap
	}
	c2, _ := strconv.Atoi(end[1])
	v2, _ := strconv.Atoi(end[2])
	if c2 <= 0 || !realVerse(endBook, c2, v2) {
		return refs, lastChap
	}
	last := &refs[len(refs)-1]
	if endBook == bookNum && last.Book == bookNum && !last.IsRange() {
		last.EndChapter = c2
		last.EndVerse = v2
		return refs, c2
	}
	if endBook != bookNum {
		refs = append(refs, VerseRef{Book: endBook, Chapter: c2, Verse: v2})
	}
	return refs, lastChap
}

// verseContinuation is a bare chapter or verse after a book, such as "21:5"
// in "Gen 11:26; 21:5". A month name or a Josephus citation is not one, so
// "Josephus Ant 6:294" does not become verse 294 of the previous book.
func verseContinuation(part string) bool {
	part = strings.TrimSpace(part)
	lower := strings.ToLower(part)
	for _, lead := range []string{"and ", "also "} {
		if strings.HasPrefix(lower, lead) {
			part = strings.TrimSpace(part[len(lead):])
			break
		}
	}
	if part == "" || part[0] < '0' || part[0] > '9' {
		return false
	}
	for _, r := range part {
		if (r >= '0' && r <= '9') || r == ':' || r == '-' || r == ',' || r == ' ' || r == '.' {
			continue
		}
		return false
	}
	return true
}

func oneChapterPiece(book int, sp string) (VerseRef, bool) {
	m := oneChapterPieceRe.FindStringSubmatch(strings.TrimSpace(sp))
	if m == nil {
		return VerseRef{}, false
	}
	verse, _ := strconv.Atoi(m[1])
	end := 0
	if m[2] != "" {
		end, _ = strconv.Atoi(m[2])
	}
	return singleChapterVerse(book, verse, end)
}

func singleChapterVerse(book, verse, end int) (VerseRef, bool) {
	if GetChaptersCount(book) != 1 {
		return VerseRef{}, false
	}
	limit := GetVersesCount(book, 1)
	if limit <= 0 {
		limit = 176
	}
	if verse < 1 || verse > limit {
		return VerseRef{}, false
	}
	ref := VerseRef{Book: book, Chapter: 1, Verse: verse}
	if end == 0 {
		return ref, true
	}
	if end <= verse || end > limit {
		return VerseRef{}, false
	}
	ref.EndChapter = 1
	ref.EndVerse = end
	return ref, true
}

// romanBookLeadRe matches a church-fathers book number such as "I Cor" or "II Thess".
var romanBookLeadRe = regexp.MustCompile(`(?i)\b(III|II|IV|I)\s+(Corinthians|Chronicles|Thessalonians|Maccabees|Esdras|Samuel|Timothy|Peter|Kings|Thess|Chron|Macc|John|Cor|Sam|Tim|Chr|Kgs|Pet|Esd|Mac|Joh|Jhn|Thes|Co|Sa|Ki|Ch|Th|Ti|Pe|Pt|Jn|Jo|Ma|Es)\b`)

func normalizeRomanBooks(s string) string {
	if !strings.Contains(s, " ") {
		return s
	}
	return romanBookLeadRe.ReplaceAllStringFunc(s, arabicBook)
}

func arabicBook(name string) string {
	fields := strings.Fields(name)
	if len(fields) < 2 {
		return name
	}
	switch strings.ToUpper(fields[0]) {
	case "I":
		fields[0] = "1"
	case "II":
		fields[0] = "2"
	case "III":
		fields[0] = "3"
	case "IV":
		fields[0] = "4"
	default:
		return name
	}
	return strings.Join(fields, " ")
}

func stripCitationLead(s string) string {
	t := strings.TrimSpace(s)
	lower := strings.ToLower(t)
	for _, lead := range []string{"cf.", "cf "} {
		if strings.HasPrefix(lower, lead) {
			return strings.TrimSpace(t[len(lead):])
		}
	}
	return t
}

func matchLeadingBook(s string) (int, string) {
	lower := strings.ToLower(strings.TrimSpace(s))
	for _, key := range aliasKeys {
		if strings.HasPrefix(lower, key) {
			after := lower[len(key):]
			if after == "" || after[0] == ' ' || after[0] == '.' || after[0] == '_' || (after[0] >= '0' && after[0] <= '9') {
				rest := strings.TrimLeft(s[len(key):], " \t._")
				return bookAlias[key], rest
			}
		}
	}
	return 0, s
}

// CommentaryTargets turns a reference string into passages.
// A chapter such as "John 3" is returned with verse 0, meaning the whole chapter.
// A verse or range is expanded, and each part is capped at 60 verses.
func (p *VerseParser) CommentaryTargets(query string) [][3]int {
	norm := strings.NewReplacer("：", ":", "；", ";").Replace(query)
	var out [][3]int
	seen := map[[3]int]bool{}
	add := func(b, c, v int) {
		if b <= 0 || c <= 0 {
			return
		}
		key := [3]int{b, c, v}
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, key)
	}
	for _, part := range strings.Split(norm, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		refs := p.ExtractAllReferences(part, false)
		if len(refs) == 0 {
			continue
		}
		if !strings.Contains(part, ":") {
			add(refs[0].Book, refs[0].Chapter, 0)
			continue
		}
		expanded := p.ExpandRefs(refs)
		// One chapter, such as Psalm 119, keeps every verse. A range that
		// crosses chapters stops after 250 so a request for the whole Bible
		// does not load every commentary.
		if len(expanded) > 250 && spansChapters(expanded) {
			expanded = expanded[:250]
		}
		for _, r := range expanded {
			add(r[0], r[1], r[2])
		}
	}
	return out
}

func spansChapters(refs [][3]int) bool {
	if len(refs) == 0 {
		return false
	}
	b, c := refs[0][0], refs[0][1]
	for _, ref := range refs[1:] {
		if ref[0] != b || ref[1] != c {
			return true
		}
	}
	return false
}

func (p *VerseParser) ExpandRefs(refs []VerseRef) [][3]int {
	var out [][3]int
	seen := map[[3]int]bool{}
	add := func(b, c, v int) {
		k := [3]int{b, c, v}
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	for _, r := range refs {
		if !r.IsRange() {
			add(r.Book, r.Chapter, r.Verse)
			continue
		}
		cEnd := r.EndChapter
		if cEnd == 0 {
			cEnd = r.Chapter
		}
		startC, startV := r.Chapter, r.Verse
		endV := r.EndVerse
		// A stored range such as 2Ch 30:23-22 names the verses in reverse order.
		if endV > 0 && startV > 0 && (cEnd < startC || (cEnd == startC && endV < startV)) {
			startC, cEnd = cEnd, startC
			startV, endV = endV, startV
		}
		for c := startC; c <= cEnd; c++ {
			vStart := 1
			if c == startC {
				vStart = startV
			}
			vEnd := GetVersesCount(r.Book, c)
			if vEnd == 0 {
				vEnd = endV
			}
			if c == cEnd && endV > 0 && endV < vEnd {
				vEnd = endV
			}
			if c == startC && c == cEnd && endV > 0 {
				vEnd = endV
			}
			for v := vStart; v <= vEnd; v++ {
				add(r.Book, c, v)
			}
		}
	}
	return out
}

func (p *VerseParser) ExtractExhaustiveReferences(input string) [][3]int {
	return p.ExpandRefs(p.ExtractAllReferences(input, false))
}

var plainRefRe = regexp.MustCompile(`(?i)\b(?:also)?((?:` +
	`wisdom\s+of\s+solomon|` +
	`psalms\s+of\s+solomon|` +
	`prayer\s+of\s+(?:azariah|manasseh)|` +
	`epistle\s+of\s+jeremiah|` +
	`additions\s+to\s+(?:esther|daniel)|` +
	`bel\s+and\s+the\s+dragon|` +
	`song\s+(?:of\s+)?(?:solomon|songs)|` +
	`(?:[1-4]\s*|(?:III|II|IV|I)\s+)?[A-Za-z]+` +
	`))(?:\s+|_)(\d+):(\d+)(?:\s*[-–]\s*(\d+)(?::(\d+))?)?`)

// ParseText tags plain-text verse references into clickable <ref onclick="bcv(b,c,v)"> links.
// Matches already inside a tag or an existing reference are left alone.
func (p *VerseParser) ParseText(text string) string {
	loadBooks()
	locs := plainRefRe.FindAllStringIndex(text, -1)
	if len(locs) == 0 {
		return linkLooseVerseCites(text)
	}
	var b strings.Builder
	last := 0
	for _, loc := range locs {
		start, end := loc[0], loc[1]
		if start < last || insideMarkup(text, start) {
			continue
		}
		match := text[start:end]
		probe := match
		if len(probe) > 4 && strings.EqualFold(probe[:4], "also") {
			if rest := p.ExtractAllReferences(probe[4:], false); len(rest) > 0 {
				probe = probe[4:]
			}
		}
		refs := p.ExtractAllReferences(probe, false)
		if len(refs) == 0 {
			continue
		}
		r := refs[0]
		b.WriteString(text[last:start])
		fmt.Fprintf(&b, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, r.Book, r.Chapter, r.Verse, match)
		last = end
	}
	b.WriteString(text[last:])
	return linkLooseVerseCites(b.String())
}

// abbrevVerseRe matches a period after the book, as in Gal. 5:2, Rom. 1.21, or 1 Macc. 12:7.
// dottedVerseRe matches a dot between chapter and verse, as in John 3.16 or 1 John 2.13.
var abbrevVerseRe = regexp.MustCompile(`(?i)\b((?:(?:[1-4]\s*|(?:III|II|IV|I)\s+))?[A-Za-z]{2,16})\.\s*(\d{1,3})[:.](\d{1,3})(?:\s*[-–]\s*(\d{1,3}))?`)
var dottedVerseRe = regexp.MustCompile(`(?i)\b((?:(?:[1-4]\s*|(?:III|II|IV|I)\s+))?[A-Za-z]{2,16})\s+(\d{1,3})\.(\d{1,3})(?:\s*[-–]\s*(\d{1,3}))?`)

// looseEnglishAbbrev is a two-letter Bible abbreviation that is also an ordinary word.
// "is 1.2" stays plain. "Is. 1:2" still opens Isaiah because the period marks an abbreviation.
var looseEnglishAbbrev = map[string]bool{
	"am": true, "an": true, "as": true, "at": true, "be": true, "by": true,
	"do": true, "go": true, "he": true, "if": true, "in": true, "is": true,
	"it": true, "me": true, "my": true, "no": true, "of": true, "on": true,
	"or": true, "so": true, "to": true, "up": true, "us": true, "we": true,
}

// LinkLooseVerseCites opens Gal. 5:2, Rom. 1.21, John 3.16, and 1 Macc. 12:7.
// A section number such as chap. 4:6 or Dan 924.1 stays plain text.
func LinkLooseVerseCites(text string) string {
	return linkLooseVerseCites(text)
}

func linkLooseVerseCites(text string) string {
	if strings.Contains(text, ".") {
		text = linkLooseMatches(text, abbrevVerseRe, false)
		text = linkLooseMatches(text, dottedVerseRe, true)
		text = linkRomanChapterCites(text)
	}
	return linkOneChapterVerses(text)
}

// romanChapterCiteRe matches an old citation such as Eph. iii. 8 or Isa. liv. 10.
// A single letter such as v. is left alone, because those commentaries also use it for "verse".
var romanChapterCiteRe = regexp.MustCompile(`(?i)\b((?:[1-4]\s*)?[A-Za-z]{2,16})\.\s+([ivxlcdm]{2,8})\.\s*(\d{1,3})(?:\s*[-–]\s*(\d{1,3}))?`)
var romanSectionTailRe = regexp.MustCompile(`^\s*\.\s*\d`)
var romanDottedWordRe = regexp.MustCompile(`(?i)([A-Za-z]+)\.\s*$`)
var romanAdRe = regexp.MustCompile(`(?i)\bad\s+$`)
var romanDeRe = regexp.MustCompile(`(?i)\bde\s+$`)

var romanCiteSignal = map[string]bool{
	"cf": true, "cp": true, "comp": true, "see": true, "ver": true, "vv": true,
	"ch": true, "chap": true, "v": true, "viz": true,
}

func linkRomanChapterCites(content string) string {
	matches := romanChapterCiteRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[0]) {
			continue
		}
		end := 0
		if m[8] >= 0 {
			end, _ = strconv.Atoi(content[m[8]:m[9]])
		}
		chapter := romanChapter(content[m[4]:m[5]])
		verse, _ := strconv.Atoi(content[m[6]:m[7]])
		bookText := content[m[2]:m[3]]
		if !romanBookName(bookText) || chapter < 1 {
			continue
		}
		if m[1] < len(content) && romanSectionTailRe.MatchString(content[m[1]:]) {
			continue
		}
		before := content[max(0, m[0]-80):m[0]]
		if classicalRomanContext(before) {
			continue
		}
		ref, ok := looseVerseRef(bookText, chapter, verse, end, false)
		if !ok {
			continue
		}
		buf.WriteString(content[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, ref.Book, ref.Chapter, ref.Verse, content[m[0]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func romanBookName(bookText string) bool {
	letters := strings.TrimSpace(bookText)
	if len(letters) > 1 && letters[0] >= '1' && letters[0] <= '4' {
		letters = strings.TrimSpace(letters[1:])
	}
	if len(letters) < 3 || looseEnglishAbbrev[strings.ToLower(letters)] {
		return false
	}
	return true
}

func classicalRomanContext(before string) bool {
	if romanAdRe.MatchString(before) || romanDeRe.MatchString(before) {
		return true
	}
	low := strings.ToLower(before)
	for _, word := range []string{"quaest", "philo", "patriarch", "seneca", "pliny", "alciphron"} {
		if strings.Contains(low, word) {
			return true
		}
	}
	dotted := romanDottedWordRe.FindStringSubmatch(before)
	return dotted != nil && !romanCiteSignal[strings.ToLower(dotted[1])]
}

var (
	romanOnce     sync.Once
	romanChapters map[string]int
)

func romanChapter(s string) int {
	romanOnce.Do(func() {
		romanChapters = make(map[string]int, 150)
		for n := 1; n <= 150; n++ {
			romanChapters[toRoman(n)] = n
		}
	})
	return romanChapters[strings.ToLower(s)]
}

func toRoman(n int) string {
	vals := []int{100, 90, 50, 40, 10, 9, 5, 4, 1}
	syms := []string{"c", "xc", "l", "xl", "x", "ix", "v", "iv", "i"}
	var b strings.Builder
	for i, v := range vals {
		for n >= v {
			b.WriteString(syms[i])
			n -= v
		}
	}
	return b.String()
}

// oneChapterCiteRe matches "Jude 14", "Philemon 10", and "2 John 7".
var oneChapterCiteRe = regexp.MustCompile(`(?i)\b((?:(?:[1-3]|III|II|IV|I)\s+)?[A-Za-z]{3,22})\s+(\d{1,3})(?:\s*[-–]\s*(\d{1,3}))?`)

// songOfThreeRe matches the Cambridge abbreviation "Song of Three Child. 26".
// The period ends the shortened title. The number is a verse of that one chapter.
var songOfThreeRe = regexp.MustCompile(`(?i)\b(Song of Three Child(?:ren)?)\.\s*(\d{1,3})`)

func linkOneChapterVerses(content string) string {
	content = linkSongOfThree(content)
	matches := oneChapterCiteRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[0]) || followedByVerseMark(content, m[1]) {
			continue
		}
		book, rest := matchLeadingBook(arabicBook(content[m[2]:m[3]]))
		if book == 0 || strings.TrimSpace(rest) != "" {
			continue
		}
		verse, _ := strconv.Atoi(content[m[4]:m[5]])
		end := 0
		if len(m) > 7 && m[6] >= 0 {
			end, _ = strconv.Atoi(content[m[6]:m[7]])
		}
		ref, ok := singleChapterVerse(book, verse, end)
		if !ok {
			continue
		}
		buf.WriteString(content[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, ref.Book, ref.Chapter, ref.Verse, content[m[0]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func linkSongOfThree(content string) string {
	if !strings.Contains(strings.ToLower(content), "song of three child") {
		return content
	}
	matches := songOfThreeRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[0]) {
			continue
		}
		verse, _ := strconv.Atoi(content[m[4]:m[5]])
		ref, ok := singleChapterVerse(72, verse, 0)
		if !ok {
			continue
		}
		buf.WriteString(content[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, ref.Book, ref.Chapter, ref.Verse, content[m[0]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func followedByVerseMark(content string, at int) bool {
	if at >= len(content) {
		return false
	}
	i := at
	for i < len(content) && (content[i] == ' ' || content[i] == '\t') {
		i++
	}
	if i >= len(content) || (content[i] != ':' && content[i] != '.') {
		return false
	}
	i++
	for i < len(content) && content[i] == ' ' {
		i++
	}
	return i < len(content) && content[i] >= '0' && content[i] <= '9'
}

func linkLooseMatches(content string, re *regexp.Regexp, rejectWord bool) string {
	matches := re.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[0]) {
			continue
		}
		end := 0
		if len(m) > 9 && m[8] >= 0 {
			end, _ = strconv.Atoi(content[m[8]:m[9]])
		}
		chapter, _ := strconv.Atoi(content[m[4]:m[5]])
		verse, _ := strconv.Atoi(content[m[6]:m[7]])
		ref, ok := looseVerseRef(content[m[2]:m[3]], chapter, verse, end, rejectWord)
		if !ok {
			continue
		}
		buf.WriteString(content[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, ref.Book, ref.Chapter, ref.Verse, content[m[0]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func looseVerseRef(bookText string, chapter, verse, end int, rejectWord bool) (VerseRef, bool) {
	bookText = strings.TrimSpace(bookText)
	if rejectWord {
		key := strings.ToLower(bookText)
		if i := strings.LastIndex(key, " "); i >= 0 {
			key = key[i+1:]
		}
		if looseEnglishAbbrev[key] {
			return VerseRef{}, false
		}
	}
	book, rest := matchLeadingBook(arabicBook(bookText))
	if book == 0 || strings.TrimSpace(rest) != "" {
		return VerseRef{}, false
	}
	chapters := GetChaptersCount(book)
	if chapter < 1 || (chapters > 0 && chapter > chapters) {
		return VerseRef{}, false
	}
	limit := GetVersesCount(book, chapter)
	if limit <= 0 {
		limit = 176
	}
	if verse < 1 || verse > limit {
		return VerseRef{}, false
	}
	ref := VerseRef{Book: book, Chapter: chapter, Verse: verse}
	if end > verse && end <= limit {
		ref.EndVerse = end
		ref.EndChapter = chapter
	} else if end > 0 {
		return VerseRef{}, false
	}
	return ref, true
}

func insideMarkup(s string, at int) bool {
	lt := strings.LastIndex(s[:at], "<")
	if lt >= 0 && lt > strings.LastIndex(s[:at], ">") {
		return true
	}
	return insideTag(s, at, "ref") || insideTag(s, at, "a")
}

func insideTag(s string, at int, name string) bool {
	lower := strings.ToLower(s[:at])
	open := strings.LastIndex(lower, "<"+name)
	if open < 0 {
		return false
	}
	after := open + 1 + len(name)
	if after < len(lower) {
		switch lower[after] {
		case ' ', '>', '\t', '\n', '\r', '/':
		default:
			return false
		}
	}
	return open > strings.LastIndex(lower, "</"+name)
}
