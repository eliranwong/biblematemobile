package parser

import (
	"fmt"
	"html"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"BibleMateMobile/internal/staticdata"
)

var (
	tagWordRe      = regexp.MustCompile(`<(heb|grk|en|zh)\s+id="([^"]*)"([^>]*)>`)
	classAttrRe    = regexp.MustCompile(`\bclass="([^"]*)"`)
	bnSingleRe     = regexp.MustCompile(`<ref onclick='bn\(([0-9]+?),[ ]*?([0-9]+?),[ ]*?([0-9]+?),[ ]*?"(.*?)"\)'>`)
	bnDoubleRe     = regexp.MustCompile(`<ref onclick="bn\(([0-9]+?),[ ]*?([0-9]+?),[ ]*?([0-9]+?),[ ]*?'(.*?)'\)">`)
	bnMarkRe       = regexp.MustCompile(`(<ref data-word="bn,([^"]+)" class="tooltip-word">)(?:&oplus;|⊕)(</ref>)`)
	lexSingleRe    = regexp.MustCompile(`<ref onclick='lex\("(.*?)"\)'>`)
	lexDoubleRe    = regexp.MustCompile(`<ref onclick="lex\('(.*?)'\)">`)
	stripTagsRe    = regexp.MustCompile(`<[^<>]*?>`)
	hideTagRe      = regexp.MustCompile(`(?i)<hide\b([^>]*)/?>`)
	hideAttrRe     = regexp.MustCompile(`(?i)\b(?:text|hide)\s*=\s*['"]([^'"]*)['"]`)
	qereRe         = regexp.MustCompile(`(?s)<qere\b([^>]*)>(.*?)</qere>`)
	ketivAttrRe    = regexp.MustCompile(`(?i)\bketiv\s*=\s*['"]([^'"]*)['"]`)
	bibleSchemeRe  = regexp.MustCompile(`(?i)<a\s+href=['"]bible://([1-3]?[A-Za-z]+)[.\s]+(\d+)[:.](\d+)['"]>`)
	isvParallelRe  = regexp.MustCompile(`(?i)<RX\s+(\d+)\.(\d+)\.(\d+)([a-z])?(?:-(ff|\d+)(?::(\d+))?([a-z])?)?\s*/?>`)
	t4tHeadingRe   = regexp.MustCompile(`(?s)<TS>\s*(.*?)\s*</b></u>`)
	brSpaceRe      = regexp.MustCompile(`<br\s*/?>`)
	blockCloseRe   = regexp.MustCompile(`</(?:p|div|h[1-6]|li|tr|hr)>`)
	multiSpaceRe   = regexp.MustCompile(`[ \t]+`)
	multiNewlineRe = regexp.MustCompile(`\n{3,}`)
)

// revealStyleToggles repairs markup that uses a capital tag to start a style and
// the same tag in lowercase to end it. HTML treats those as one element, so the
// words of Jesus in the Chinese Contemporary Bible never turned red, and a
// foreign word in the International Standard Version never turned italic. A
// Translation for Translators section title was stored as an unclosed tag.
func revealStyleToggles(content string) string {
	if strings.Contains(content, "<FR>") {
		content = strings.ReplaceAll(content, "<FR>", "<woj>")
		content = strings.ReplaceAll(content, "<Fr>", "</woj>")
	}
	if strings.Contains(content, "<FI>") {
		content = strings.ReplaceAll(content, "<FI>", "<i>")
		content = strings.ReplaceAll(content, "<Fi>", "</i>")
	}
	if strings.Contains(content, "<TS>") {
		content = t4tHeadingRe.ReplaceAllString(content, `<u><b>$1</b></u>`)
		content = strings.ReplaceAll(content, "<Ts>", "")
	}
	// <QR> starts a qere and <qr> ends it. HTML treats those as one element, so
	// the mark would cover every word after the qere.
	if strings.Contains(content, "<QR>") {
		content = strings.ReplaceAll(content, "<QR>", `<qere class="bm-qere">`)
		content = strings.ReplaceAll(content, "<qr>", `</qere>`)
	}
	return content
}

// revealISVParallels turns an International Standard Version heading tag such as
// <RX 13.19.1-19> into a verse link. The tag has no text, so the parallel
// passage otherwise never appears. A range opens at its first verse.
func revealISVParallels(content string) string {
	if !strings.Contains(content, "<RX") {
		return content
	}
	return isvParallelRe.ReplaceAllStringFunc(content, func(m string) string {
		sub := isvParallelRe.FindStringSubmatch(m)
		if len(sub) < 8 {
			return m
		}
		book, _ := strconv.Atoi(sub[1])
		chapter, _ := strconv.Atoi(sub[2])
		verse, _ := strconv.Atoi(sub[3])
		if book < 1 || chapter < 1 || verse < 1 {
			return m
		}
		name := GetBookName(book, "eng", false)
		if strings.HasPrefix(name, "Book ") {
			return m
		}
		label := fmt.Sprintf("%s %d:%d%s", name, chapter, verse, sub[4])
		end, endVerse, endLetter := sub[5], sub[6], sub[7]
		switch {
		case end == "ff":
			label += "ff"
		case end != "" && endVerse != "":
			label += "–" + end + ":" + endVerse + endLetter
		case end != "":
			label += "–" + end + endLetter
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, html.EscapeString(label))
	})
}

// PresentVerseHTML prepares one verse the same way the chapter reader prepares a chapter.
// A restored mark, a ketiv, a Bible link, and a cross-reference survive in search results,
// cross-references, collections, audio, and verse-by-verse comparison.
func PresentVerseHTML(content, bible string) string {
	if content == "" {
		return ""
	}
	content = OpenBibleSchemeLinks(RevealKetiv(ShowHiddenMarks(KeepWordSpaces(content))))
	switch bible {
	case "AHGB", "AHGB-Int", "AHGB-Par", "AHGB-Dis", "AHGB-Lin", "ORB", "OIB", "OPB", "ODB", "OLB", "ARLXX", "ARLXX-a", "ARLXX-Int", "ARLXX-Int-a", "ARLXX-Par", "ARLXX-Par-a", "LXX", "LXX-a", "LXX-int", "LXX-int-a":
	default:
		content = NormalizeChapterBreaks(content)
	}
	return AddBibleWordTooltips(content, bible)
}

// chapterTitleSingleRe matches a heading whose click only sets the window title.
// The Christian Standard Bible stores each psalm heading that way: Ps 23.
var chapterTitleSingleRe = regexp.MustCompile(`(?i)<ref\b[^>]*onclick='document\.title="([^"]*)"'[^>]*>(.*?)</ref>`)
var chapterTitleDoubleRe = regexp.MustCompile(`(?i)<ref\b[^>]*onclick="document\.title='([^']*)'"[^>]*>(.*?)</ref>`)

// unwrapChapterTitleCommands leaves a psalm heading as text. The stored click
// only assigned document.title, so the heading looked like a link and did nothing.
func unwrapChapterTitleCommands(content string) string {
	if !strings.Contains(content, "document.title") {
		return content
	}
	for _, re := range []*regexp.Regexp{chapterTitleSingleRe, chapterTitleDoubleRe} {
		content = re.ReplaceAllStringFunc(content, func(m string) string {
			parts := re.FindStringSubmatch(m)
			if len(parts) != 3 {
				return m
			}
			title := strings.TrimSpace(parts[1])
			if strings.HasPrefix(title, "BIBLE:::") || strings.HasPrefix(title, "BOOK:::") || title != strings.TrimSpace(parts[2]) {
				return m
			}
			return parts[2]
		})
	}
	return content
}

// AddBibleWordTooltips attaches tooltip-word attributes to tagged words, Strong's numbers, and study notes.
func AddBibleWordTooltips(content, version string) string {
	if content == "" {
		return ""
	}
	content = unwrapChapterTitleCommands(content)
	content = revealStyleToggles(content)
	content = revealISVParallels(content)
	content = repairSplitParagraphMarks(content)
	content = strings.ReplaceAll(content, "<br<", "<br><")
	content = strings.ReplaceAll(content, "<heb> </heb>", "<heb>&nbsp;</heb>")
	content = tagWordRe.ReplaceAllStringFunc(content, func(m string) string {
		sub := tagWordRe.FindStringSubmatch(m)
		if len(sub) < 4 {
			return m
		}
		tag, id, rest := sub[1], sub[2], sub[3]
		if classAttrRe.MatchString(rest) {
			rest = classAttrRe.ReplaceAllString(rest, `class="tooltip-word $1"`)
		} else {
			rest = ` class="tooltip-word"` + rest
		}
		return fmt.Sprintf(`<%s id="%s" data-word="%s"%s>`, tag, id, id, rest)
	})

	if strings.Contains(content, "<ref onclick='bn(") {
		content = bnSingleRe.ReplaceAllString(content, fmt.Sprintf(`<ref data-word="bn,%s,$1,$2,$3,$4" class="tooltip-word">`, version))
	} else if strings.Contains(content, `<ref onclick="bn(`) {
		content = bnDoubleRe.ReplaceAllString(content, fmt.Sprintf(`<ref data-word="bn,%s,$1,$2,$3,$4" class="tooltip-word">`, version))
	}

	lexData := staticdata.Get().LexicalData
	replaceLex := func(re *regexp.Regexp, s string) string {
		return re.ReplaceAllStringFunc(s, func(m string) string {
			sub := re.FindStringSubmatch(m)
			if len(sub) < 2 {
				return m
			}
			entry := sub[1]
			if vals, ok := lexData[entry]; ok && len(vals) > 0 {
				return fmt.Sprintf(`<ref data-word="%s" class="tooltip-word">%s`, entry, vals[0])
			}
			if vals, ok := lexData[entry+"a"]; ok && len(vals) > 0 {
				return fmt.Sprintf(`<ref data-word="%s" class="tooltip-word">%s`, entry, vals[0])
			}
			return fmt.Sprintf(`<ref data-word="%s" class="tooltip-word">`, entry)
		})
	}
	if strings.Contains(content, "<ref onclick='lex(") {
		content = replaceLex(lexSingleRe, content)
	} else if strings.Contains(content, `<ref onclick="lex(`) {
		content = replaceLex(lexDoubleRe, content)
	}

	return isolateHebrewVerse(markParagraphInitials(revealFootnoteMarks(content)))
}

// isolateHebrewVerse keeps a Hebrew verse in order. An English chapter that only
// quotes a Hebrew letter, such as the Psalm 119 acrostic, also contains English
// words and stays left to right.
func isolateHebrewVerse(content string) string {
	if strings.Contains(content, "bm-heb-verse") || !strings.Contains(content, "<heb") {
		return content
	}
	if strings.Contains(content, "<en") || strings.Contains(content, "<grk") || strings.Contains(content, "<zh") {
		return content
	}
	return `<div class="bm-heb-verse">` + content + `</div>`
}

// revealFootnoteMarks replaces the shared circle-plus with the note's own label.
// A study note stored as †1-26 and a lettered note stored as ⓐ were drawn as the
// same mark, so the two notes could not be told apart.
func revealFootnoteMarks(content string) string {
	return bnMarkRe.ReplaceAllStringFunc(content, func(m string) string {
		sub := bnMarkRe.FindStringSubmatch(m)
		if len(sub) != 4 {
			return m
		}
		fields := strings.SplitN(sub[2], ",", 5)
		if len(fields) < 5 {
			return m
		}
		mark := strings.TrimSpace(fields[4])
		if len(mark) >= 2 && mark[0] == '[' && mark[len(mark)-1] == ']' {
			mark = strings.TrimSpace(mark[1 : len(mark)-1])
		}
		if mark == "" {
			return m
		}
		return sub[1] + html.EscapeString(mark) + sub[3]
	})
}

var (
	mbeRe            = regexp.MustCompile(`(?s)<mbe>(.*?)</mbe>`)
	verseParagraphRe = regexp.MustCompile(`(<verse>\s*<vid\b[^>]*>[^<]*</vid>)\s*<pb\s*/?>`)
	paragraphMarkRe  = regexp.MustCompile(`(?i)<pb\s*/?>`)
	splitParagraphRe = regexp.MustCompile(`<<en\s+id="[^"]*">pb?</en>/?`)
	machineRangeRe   = regexp.MustCompile(`(?i)<u><b>\s*\(?\s*<x>\s*\d+\s+\d+(?:-\d+)?\s*</x>\s*\)?\s*</b></u>|<x>\s*\d+\s+\d+(?:-\d+)?\s*</x>`)
	xVerseRe         = regexp.MustCompile(`(?i)<x>\s*(\d+)\s+(\d+):(\d+)(?:-(\d+)(?::(\d+))?)?\s*</x>`)
)

// markParagraphInitials enlarges a one-letter paragraph initial, such as the
// leading N of "Now" in the NASB. A Chinese name such as 伊甸 is marked so the
// reader can see it. A one-character name such as 閃 is a name, not an initial.
func markParagraphInitials(content string) string {
	if !strings.Contains(content, "<mbe>") {
		return content
	}
	return mbeRe.ReplaceAllStringFunc(content, func(m string) string {
		sub := mbeRe.FindStringSubmatch(m)
		if len(sub) != 2 {
			return m
		}
		text := strings.TrimSpace(stripTagsRe.ReplaceAllString(sub[1], ""))
		letters := []rune(text)
		if len(letters) == 1 && letters[0] <= 127 && unicode.IsLetter(letters[0]) {
			return `<mbe class="bm-initial">` + sub[1] + `</mbe>`
		}
		if hanName(text) {
			return `<mbe class="bm-name">` + sub[1] + `</mbe>`
		}
		return m
	})
}

func hanName(text string) bool {
	for _, r := range text {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

// ApplyVerseHighlightsHTML wraps highlighted verses in chapter HTML with theme-appropriate inline styles.
func ApplyVerseHighlightsHTML(content string, b, c int, highlights map[string]string, darkMode bool, palette map[string][2]string) string {
	if len(highlights) == 0 || content == "" {
		return content
	}
	prefix := fmt.Sprintf("%d.%d.", b, c)
	themeIdx := 0
	if darkMode {
		themeIdx = 1
	}
	for k, color := range highlights {
		if !strings.HasPrefix(k, prefix) {
			continue
		}
		styles, ok := palette[color]
		if !ok {
			continue
		}
		vNum := strings.TrimPrefix(k, prefix)
		re := regexp.MustCompile(fmt.Sprintf(`<vid id="v%d\.%d\.%s"[^>]*>`, b, c, regexp.QuoteMeta(vNum)))
		loc := re.FindStringIndex(content)
		if loc == nil {
			continue
		}
		end := verseHighlightEnd(content[loc[0]:])
		matched := content[loc[0] : loc[0]+end]
		wrapped := fmt.Sprintf(`<span style="%s border-radius: 4px; padding: 1px 3px;">%s</span>`, styles[themeIdx], matched)
		content = content[:loc[0]] + wrapped + content[loc[0]+end:]
	}
	return content
}

// verseHighlightEnd is how far a highlight runs from the opening verse number.
// A line break stays inside the highlight. The next verse, or a real block, stops it.
func verseHighlightEnd(s string) int {
	gt := strings.IndexByte(s, '>')
	if gt < 0 {
		return len(s)
	}
	i := gt + 1
	lower := strings.ToLower(s)
	for i < len(s) {
		if s[i] != '<' {
			i++
			continue
		}
		rest := lower[i:]
		if strings.HasPrefix(rest, "</vid") {
			close := strings.IndexByte(s[i:], '>')
			if close < 0 {
				return len(s)
			}
			i += close + 1
			continue
		}
		if highlightStops(rest) {
			return i
		}
		i++
	}
	return len(s)
}

func highlightStops(rest string) bool {
	stops := []string{
		"</verse", "<verse", "<vid",
		"<div", "</div", "<table", "</table", "<tr", "</tr",
	}
	for _, stop := range stops {
		if strings.HasPrefix(rest, stop) {
			return true
		}
	}
	if strings.HasPrefix(rest, "<p>") || strings.HasPrefix(rest, "<p ") || strings.HasPrefix(rest, "</p") {
		return true
	}
	for n := 1; n <= 6; n++ {
		tag := fmt.Sprintf("<h%d", n)
		if strings.HasPrefix(rest, tag) || strings.HasPrefix(rest, "</"+tag[1:]) {
			return true
		}
	}
	return false
}

func StripHTML(s string) string {
	return strings.TrimSpace(stripTagsRe.ReplaceAllString(s, ""))
}

func HTMLToPlainText(s string) string {
	if s == "" {
		return ""
	}
	plain := brSpaceRe.ReplaceAllString(s, "\n")
	plain = blockCloseRe.ReplaceAllString(plain, "\n")
	plain = stripTagsRe.ReplaceAllString(plain, " ")
	plain = html.UnescapeString(plain)
	plain = multiSpaceRe.ReplaceAllString(plain, " ")
	plain = multiNewlineRe.ReplaceAllString(plain, "\n\n")
	lines := strings.Split(plain, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// KeepWordSpaces keeps the blank Hebrew or Greek tag the original readers use as a
// word separator. An inline tag that holds only a normal space collapses, so the
// words run together.
// OpenBibleSchemeLinks turns a NET alternate-verse link such as bible://1Sa.21.1
// into a passage click. The short form 1Sa is the one NET writes for 1 Samuel.
// A topical note writes the same address as Bible://1Ki 6:1.
func OpenBibleSchemeLinks(content string) string {
	if content == "" || (!strings.Contains(content, "bible://") && !strings.Contains(content, "Bible://")) {
		return content
	}
	return bibleSchemeRe.ReplaceAllStringFunc(content, func(m string) string {
		sub := bibleSchemeRe.FindStringSubmatch(m)
		if len(sub) != 4 {
			return m
		}
		token := sub[1]
		id, ok := LookupBook(token)
		if !ok {
			switch strings.ToLower(token) {
			case "1sa":
				id, ok = LookupBook("1Sam")
			case "2sa":
				id, ok = LookupBook("2Sam")
			}
		}
		ch, _ := strconv.Atoi(sub[2])
		vs, _ := strconv.Atoi(sub[3])
		if !ok || ch <= 0 || vs <= 0 {
			return m
		}
		return fmt.Sprintf(`<a href="#" onclick="bcv(%d,%d,%d); return false;">`, id, ch, vs)
	})
}

func KeepWordSpaces(content string) string {
	content = strings.ReplaceAll(content, "<br<", "<br><")
	content = strings.ReplaceAll(content, "<heb> </heb>", "<heb>&nbsp;</heb>")
	content = strings.ReplaceAll(content, "<grk> </grk>", "<grk>&nbsp;</grk>")
	return content
}

// ShowHiddenMarks turns a self-closing <hide> marker into the character it
// carries. The tag is not a void element, so a browser would otherwise swallow
// the following words and never show the dagger or the missing-letter dash.
func ShowHiddenMarks(content string) string {
	if content == "" || !strings.Contains(strings.ToLower(content), "<hide") {
		return content
	}
	return hideTagRe.ReplaceAllStringFunc(content, func(m string) string {
		mark := "†"
		if sub := hideAttrRe.FindStringSubmatch(m); len(sub) == 2 {
			if text := strings.TrimSpace(sub[1]); text != "" {
				mark = text
			}
		}
		return `<span class="bm-restored">` + html.EscapeString(mark) + `</span>`
	})
}

// RevealKetiv keeps the pointed reading and shows the written consonants beside it.
// The discourse text stores that written form only as a ketiv attribute.
func RevealKetiv(content string) string {
	if content == "" || !strings.Contains(content, "<qere") {
		return content
	}
	return qereRe.ReplaceAllStringFunc(content, func(m string) string {
		sub := qereRe.FindStringSubmatch(m)
		if len(sub) != 3 {
			return m
		}
		inner := sub[2]
		attr := ketivAttrRe.FindStringSubmatch(sub[1])
		if attr == nil {
			return `<qere>` + inner + `</qere>`
		}
		ketiv := strings.TrimSpace(html.UnescapeString(attr[1]))
		if ketiv == "" {
			return `<qere>` + inner + `</qere>`
		}
		return `<qere>` + inner + `<sup class="bm-ketiv" title="Ketiv">` + html.EscapeString(ketiv) + `</sup></qere>`
	})
}

// repairSplitParagraphMarks turns a NASB 1995 paragraph mark back into a break.
// Those files store the mark as a stray angle bracket plus the letter p, so the
// chapter showed "<p" at the end of the verse.
func repairSplitParagraphMarks(content string) string {
	if content == "" || (!strings.Contains(content, "<<") && !strings.Contains(content, "<pb")) {
		return content
	}
	if strings.Contains(content, "<<") {
		content = splitParagraphRe.ReplaceAllString(content, "<pb/>")
	}
	// A mark inside the last word, "of his life. <pb</en>/", never closed that word.
	content = strings.ReplaceAll(content, "<pb</en>/", "</en><pb/>")
	content = strings.ReplaceAll(content, "<pb</en>", "</en><pb/>")
	// The verse ended on "<pb" or "<pb/", so the next verse stayed in the paragraph.
	content = strings.ReplaceAll(content, "<pb/</verse>", "<pb/></verse>")
	content = strings.ReplaceAll(content, "<pb</verse>", "<pb/></verse>")
	return content
}

// linkCrossRefTags turns a Contemporary English Version parallel such as
// <x>50 1:9-18</x> into a verse link. A code with no verse, such as the Psalms
// division 230 1-41, is left for the machine-range cleaner.
func linkCrossRefTags(content string) string {
	if !strings.Contains(strings.ToLower(content), "<x>") {
		return content
	}
	books := staticdata.Get().CRBooks
	return xVerseRe.ReplaceAllStringFunc(content, func(m string) string {
		sub := xVerseRe.FindStringSubmatch(m)
		if len(sub) < 4 {
			return m
		}
		book := books[sub[1]]
		chapter, _ := strconv.Atoi(sub[2])
		verse, _ := strconv.Atoi(sub[3])
		if book <= 0 || chapter <= 0 || verse <= 0 {
			return m
		}
		name := GetBookName(book, "eng", false)
		if strings.HasPrefix(name, "Book ") {
			return m
		}
		label := fmt.Sprintf("%s %d:%d", name, chapter, verse)
		switch {
		case sub[4] != "" && sub[5] != "":
			label += "–" + sub[4] + ":" + sub[5]
		case sub[4] != "":
			label += "–" + sub[4]
		}
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, label)
	})
}

// NormalizeChapterBreaks repairs markup in translation chapters while preserving
// authored line breaks (<br>) and paragraph breaks (<br><br>).
// A paragraph mark after a verse number starts that verse on a new paragraph. A paragraph
// mark later in the verse starts a new paragraph there.
func NormalizeChapterBreaks(content string) string {
	if content == "" {
		return content
	}
	content = wrapBareVerses(content)
	content = repairSplitParagraphMarks(content)
	content = linkCrossRefTags(content)
	content = machineRangeRe.ReplaceAllString(content, "")
	content = strings.ReplaceAll(content, "</vid> <pb/><br>", "</vid> ")
	content = verseParagraphRe.ReplaceAllString(content, "<br><br>$1 ")
	content = paragraphMarkRe.ReplaceAllString(content, "<br><br>")
	return content
}

// wrapBareVerses gives LXX1 and LXX2 a verse element. Those chapters store
// each verse number and then a line break, with no verse wrapper, so removing
// the break would run the chapter together and leave the verse menu nothing to open.
var bareVerseBreakRe = regexp.MustCompile(`(?i)<br\s*/?>\s*(<vid\b)`)

func wrapBareVerses(content string) string {
	if strings.Contains(content, "<verse>") || strings.Contains(content, "<verse ") || !strings.Contains(content, "<vid") {
		return content
	}
	content = bareVerseBreakRe.ReplaceAllString(content, `</verse> <verse>$1`)
	content = strings.TrimSpace(content)
	if !strings.HasPrefix(content, "<verse>") {
		content = "<verse>" + content
	}
	if !strings.HasSuffix(content, "</verse>") {
		content += "</verse>"
	}
	return content
}

// keepLayerBreaks holds the line breaks that stack an interlinear word or a
// clause label. The chapter formatter removes every other single break.
var layerBreakRe = regexp.MustCompile(`(?s)<div class="int">.*?</div>|<div class=['"]p['"]>.*?</div>`)

func keepLayerBreaks(content string) string {
	if !strings.Contains(content, `<div class="int">`) && !strings.Contains(content, `class="p"`) && !strings.Contains(content, "class='p'") {
		return content
	}
	return layerBreakRe.ReplaceAllStringFunc(content, func(m string) string {
		return strings.ReplaceAll(m, "<br>", "\u0001")
	})
}

// MarkChapterNotesHTML places a note mark after each verse number that has a saved note.
// Verse numbers are matched only as the text of a vid, so verse 1 does not mark verse 10.
func MarkChapterNotesHTML(content string, b, c int, verses []string) string {
	if content == "" || b <= 0 || c < 0 {
		return content
	}
	seen := map[string]bool{}
	var nums []string
	for _, verse := range verses {
		if !digitsOnly(verse) || seen[verse] {
			continue
		}
		seen[verse] = true
		nums = append(nums, verse)
	}
	if len(nums) == 0 {
		return content
	}
	sort.Slice(nums, func(i, j int) bool {
		if len(nums[i]) != len(nums[j]) {
			return len(nums[i]) > len(nums[j])
		}
		return nums[i] < nums[j]
	})
	re := regexp.MustCompile(`>(?:` + strings.Join(nums, "|") + `)</vid>`)
	return re.ReplaceAllStringFunc(content, func(match string) string {
		n := strings.TrimSuffix(strings.TrimPrefix(match, ">"), "</vid>")
		return match + fmt.Sprintf(` <ref class="bm-note-mark" onclick="note(%d,%d,%s)">📝</ref>`, b, c, n)
	})
}

func digitsOnly(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
