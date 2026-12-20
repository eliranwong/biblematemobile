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
	"unicode/utf8"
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
		lxxBooks := map[string]map[string][2]string{
			"eng": {
				"70": {"Bar", "Baruch"},
				"73": {"Bel", "Bel and the Dragon"},
				"75": {"Sus", "Susanna"},
				"77": {"1Esdr", "1 Esdras"},
				"79": {"EpJer", "Epistle of Jeremiah"},
				"80": {"Jdt", "Judith"},
				"81": {"1Mac", "1 Maccabees"},
				"82": {"2Mac", "2 Maccabees"},
				"83": {"3Mac", "3 Maccabees"},
				"84": {"4Mac", "4 Maccabees"},
				"87": {"Sir", "Wisdom of Sirach"},
				"88": {"Tob", "Tobit"},
				"89": {"Wis", "Wisdom of Solomon"},
				"90": {"PsSol", "Psalms of Solomon"},
				"91": {"Od", "Odes"},
			},
			"tc": {
				"70": {"巴", "巴錄書"},
				"73": {"彼勒", "彼勒與大龍"},
				"75": {"蘇", "蘇撒拿"},
				"77": {"以斯得拉一", "以斯得拉一書"},
				"79": {"耶書", "耶利米書信"},
				"80": {"猶滴", "猶滴傳"},
				"81": {"馬加比一", "馬加比一書"},
				"82": {"馬加比二", "馬加比二書"},
				"83": {"馬加比三", "馬加比三書"},
				"84": {"馬加比四", "馬加比四書"},
				"87": {"便西拉", "便西拉智訓"},
				"88": {"多比", "多比傳"},
				"89": {"所羅門智訓", "所羅門智訓"},
				"90": {"所羅門詩篇", "所羅門詩篇"},
				"91": {"頌歌", "頌歌"},
			},
			"sc": {
				"70": {"巴", "巴录书"},
				"73": {"彼勒", "彼勒与大龙"},
				"75": {"苏", "苏撒拿"},
				"77": {"以斯得拉一", "以斯得拉一书"},
				"79": {"耶书", "耶利米书信"},
				"80": {"犹滴", "犹滴传"},
				"81": {"马加比一", "马加比一书"},
				"82": {"马加比二", "马加比二书"},
				"83": {"马加比三", "马加比三书"},
				"84": {"马加比四", "马加比四书"},
				"87": {"便西拉", "便西拉智训"},
				"88": {"多比", "多比传"},
				"89": {"所罗门智训", "所罗门智训"},
				"90": {"所罗门诗篇", "所罗门诗篇"},
				"91": {"颂歌", "颂歌"},
			},
		}
		for lang, entries := range lxxBooks {
			if booksData.Abbrev[lang] == nil {
				booksData.Abbrev[lang] = map[string][]string{}
			}
			for id, pair := range entries {
				if _, exists := booksData.Abbrev[lang][id]; !exists {
					booksData.Abbrev[lang][id] = []string{pair[0], pair[1]}
				}
			}
		}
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
			"ge": 1, "gn": 1, "gen": 1, "ex": 2, "exo": 2, "le": 3, "lv": 3, "lev": 3, "levit": 3, "neb": 16, "nm": 4, "nu": 4, "numb": 4, "dt": 5, "deu": 5,
			"jos": 6, "jdg": 7, "jg": 7, "ru": 8, "rth": 8, "1sa": 9, "1sm": 9, "1 sm": 9, "1sam": 9, "samuel": 9, "2sa": 10, "2sm": 10, "2 sm": 10, "2sam": 10, "1ki": 11, "1kg": 11, "1 kg": 11, "1kin": 11, "1king": 11, "1kings": 11, "2ki": 12, "2kg": 12, "2 kg": 12, "2kin": 12, "2king": 12, "2kings": 12, "kings": 12, "3ki": 11, "3kin": 11, "3king": 11, "3kings": 11, "3kgs": 11, "4ki": 12, "4kin": 12, "4king": 12, "4kings": 12, "4kgs": 12, "1 reg": 9, "2 reg": 10, "3 reg": 11, "4 reg": 12, "1ch": 13, "1 chr": 13, "1 chron": 13, "1chron": 13, "2ch": 14, "2 chr": 14, "2 chron": 14, "2chron": 14, "chronicles": 14, "1 paral": 13, "2 paral": 14,
			"ezr": 15, "ez": 15, "esdr": 15, "ne": 16, "est": 17, "jb": 18, "ps": 19, "psa": 19, "psal": 19, "psalm": 19, "pss": 19, "pr": 20, "pro": 20,
			"ec": 21, "ecc": 21, "eccles": 21, "sos": 22, "ss": 22, "son": 22, "cant": 22, "cantic": 22, "canticles": 22, "song solomon": 22, "song of solomon": 22, "is": 23, "isa": 23, "je": 24, "jer": 24, "la": 25,
			"eze": 26, "ezk": 26, "da": 27, "dn": 27, "ho": 28, "jl": 29, "joe": 29, "am": 30, "amo": 30, "lamo": 25, "ob": 31, "oba": 31, "jnh": 32, "jon": 32,
			"mi": 33, "na": 34, "hb": 35, "zep": 36, "hg": 37, "hagg": 37, "zec": 38, "ml": 39,
			"mt": 40, "mat": 40, "mk": 41, "mar": 41, "mrk": 41, "lk": 42, "lu": 42, "luk": 42, "luc": 42, "jn": 43, "jno": 43, "joh": 43, "jo": 43, "ac": 44, "act": 44, "rm": 45, "ro": 45,
			"1co": 46, "2co": 47, "corinthians": 46, "ga": 48, "ep": 49, "ephes": 49, "ph": 50, "php": 50, "phi": 50, "philip": 50, "philipp": 50, "col": 51, "1th": 52, "1thes": 52, "thess": 52, "thessalonians": 52, "2th": 53, "2thes": 53, "timothy": 54, "peter": 60,
			"1ti": 54, "1tm": 54, "1 tm": 54, "tim": 54, "2ti": 55, "2tm": 55, "2 tm": 55, "tit": 56, "phm": 57, "philem": 57, "he": 58, "hebrew": 58, "jas": 59, "jm": 59,
			"1pe": 60, "1pt": 60, "1 pt": 60, "pet": 60, "pe": 60, "2pe": 61, "2pt": 61, "2 pt": 61, "1jn": 62, "1jh": 62, "1jo": 62, "1 jo": 62, "2jn": 63, "2 jn": 63, "2jo": 63, "2 jo": 63, "3jn": 64, "3 jn": 64, "3jo": 64, "3 jo": 64, "jud": 65, "judeu": 65, "re": 66, "rv": 66, "apoc": 66, "jam": 59, "ja": 59,
			"1ma": 81, "2ma": 82, "3ma": 83, "4ma": 84, "1mac": 81, "2mac": 82, "3mac": 83, "4mac": 84, "1 maccab": 81, "2 maccab": 82, "3 maccab": 83, "4 maccab": 84, "1es": 76, "1esdr": 76, "1 esr": 76, "1 esra": 76, "1 ezra": 76, "2es": 77, "2esdr": 77, "4 esr": 77, "4 esd": 77, "4 esdr": 77, "4 esdras": 77, "4 esra": 77, "4 ezr": 77, "4 ezra": 77, "ecclus": 87, "sirac": 87, "ecclesiasticus": 87, "jdth": 80, "jth": 80, "wisd": 89, "wisd. of sol": 89, "wisd of sol": 89, "wisdom": 89, "sap": 89, "ps. sol": 90, "pss. sol": 90, "ps sol": 90, "pss sol": 90, "ps.-sol": 90, "pss.-sol": 90, "ps-sol": 90, "pss-sol": 90,
			"song of three child": 72, "song of three children": 72, "song of the three holy children": 72,
			"greek esther": 192, "esther (greek)": 192, "gk esth": 192,
			"列王記上": 11, "列王記下": 12, "列王记上": 11, "列王记下": 12, "列上": 11, "列下": 12, "哀歌": 25, "斯帖記": 17, "斯帖记": 17, "以斯帖": 17, "撒母耳上": 9, "撒母耳下": 10, "約壹": 62, "约壹": 62, "所羅門之歌": 22, "約翰": 43, "约翰": 43, "何西阿": 28, "彌迦": 33, "弥迦": 33, "耶利米": 24, "出埃及": 2, "哈巴谷": 35, "伯記": 18, "伯记": 18, "歷上": 13, "歷下": 14, "历上": 13, "历下": 14, "阿摩司": 30, "尼希米": 16, "哥前": 46, "哥後": 47, "哥后": 47, "以弗所": 49, "瑪太福音": 40, "玛太福音": 40, "智慧篇": 89, "默示錄": 66, "默示录": 66,
			"腓利比書": 50, "腓利比书": 50, "腓立比": 50, "腓利比": 50, "希": 58, "1林": 46, "2林": 47, "1 林": 46, "2 林": 47, "1撒": 9, "2撒": 10, "1 撒": 9, "2 撒": 10, "1彼": 60, "2彼": 61, "1 帖": 52, "2 帖": 53, "1列": 11, "2列": 12, "1列王": 11, "2列王": 12, "1歷": 13, "2歷": 14, "1 歷": 13, "2 歷": 14, "1历": 13, "2历": 14, "1 历": 13, "2 历": 14, "但以理": 27, "瑪拉基": 39, "马拉基": 39, "羅馬": 45, "罗马": 45, "雅各": 59, "士師": 7, "士师": 7, "1王": 11, "2王": 12, "1 王": 11, "2 王": 12, "約翰壹書": 62, "约翰壹书": 62, "約翰貳書": 63, "约翰贰书": 63, "約翰參書": 64, "约翰参书": 64,
			"三童歌": 72, "以斯帖記補編": 78, "以斯帖记补编": 78, "以斯拉續篇上卷": 76, "以斯拉续篇上卷": 76, "以斯拉續篇下卷": 77, "以斯拉续篇下卷": 77,
			"便西拉智訓": 87, "便西拉智训": 87, "多比傳": 88, "多比传": 88, "巴錄書": 70, "巴录书": 70, "所羅門智訓": 89, "所罗门智训": 89, "所羅門詩篇": 90, "所罗门诗篇": 90,
			"比勒與大龍": 73, "比勒与大龙": 73, "猶滴傳": 80, "犹滴传": 80, "瑪拿西禱言": 85, "玛拿西祷言": 85, "耶利米書信": 79, "耶利米书信": 79, "蘇撒拿傳": 75, "苏撒拿传": 75,
			"馬加比一書": 81, "马加比一书": 81, "馬加比二書": 82, "马加比二书": 82, "馬加比三書": 83, "马加比三书": 83, "馬加比四書": 84, "马加比四书": 84, "瑪加伯上": 81, "玛加伯上": 81, "瑪加伯下": 82, "玛加伯下": 82,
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

// TextlessBook is named in the book list but is not in the installed library.
// Jubilees, Enoch, and Hermas stay text instead of opening an empty chapter.
func TextlessBook(book int) bool {
	switch book {
	case 93, 94, 95, 105, 106, 107, 113:
		return true
	}
	return false
}

func realVerse(book, chapter, verse int) bool {
	if TextlessBook(book) || chapter < 1 || verse < 1 {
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

// psalmTitleVerses is how many opening verses the Hebrew text counts that the
// English verse numbers leave in the title. Psalms 51, 52, 54, and 60 have two.
// A psalm with no title has none. The rest have one.
func psalmTitleVerses(chapter int) int {
	switch chapter {
	case 51, 52, 54, 60:
		return 2
	case 1, 2, 10, 33, 43, 71, 91, 93, 94, 95, 96, 97, 99,
		104, 105, 106, 107, 111, 112, 113, 114, 115, 116, 117, 118, 119,
		135, 136, 137, 146, 147, 148, 149, 150:
		return 0
	}
	if chapter < 1 || chapter > 150 {
		return 0
	}
	return 1
}

// mapHebrewPsalmVerse converts a Hebrew psalm verse that runs past the English
// count. Psalm 77:21 is English 77:20. Psalm 54:8 is English 54:6. A verse the
// English chapter already contains is left alone, and so is a number that is
// still past the chapter after the title is removed.
func mapHebrewPsalmVerse(book, chapter, verse int) (int, bool) {
	if book != 19 {
		return 0, false
	}
	limit := GetVersesCount(book, chapter)
	extra := psalmTitleVerses(chapter)
	if limit <= 0 || extra <= 0 || verse <= limit {
		return 0, false
	}
	mapped := verse - extra
	if mapped < 1 || mapped > limit {
		return 0, false
	}
	return mapped, true
}

// lxxPsalm opens a Septuagint or Vulgate psalm at the English psalm.
// Psalm 67:19 is Psalm 68:18, the verse Ephesians 4:8 quotes. Psalm 9:28 is
// Psalm 10:7. A verse the English psalm already contains is not sent here.
// Psalm 151 stays text.
func lxxPsalm(chapter, verse int) (int, int, bool) {
	if verse < 1 {
		return 0, 0, false
	}
	switch {
	case chapter >= 1 && chapter <= 8:
		return lxxPsalmVerse(chapter, verse)
	case chapter == 9:
		switch {
		case verse >= 2 && verse <= 21:
			return 9, verse - 1, realVerse(19, 9, verse-1)
		case verse >= 22 && verse <= 39:
			return 10, verse - 21, realVerse(19, 10, verse-21)
		}
	case chapter >= 10 && chapter <= 112:
		return lxxPsalmVerse(chapter+1, verse)
	case chapter == 113:
		switch {
		case verse <= 8:
			return 114, verse, realVerse(19, 114, verse)
		case verse <= 26:
			return 115, verse - 8, realVerse(19, 115, verse-8)
		}
	case chapter == 114 && verse <= 9:
		return 116, verse, realVerse(19, 116, verse)
	case chapter == 115 && verse <= 10:
		return 116, verse + 9, realVerse(19, 116, verse+9)
	case chapter >= 116 && chapter <= 145:
		return lxxPsalmVerse(chapter+1, verse)
	case chapter == 146 && verse <= 11:
		return 147, verse, realVerse(19, 147, verse)
	case chapter == 147 && verse <= 9:
		return 147, verse + 11, realVerse(19, 147, verse+11)
	case chapter >= 148 && chapter <= 150:
		return lxxPsalmVerse(chapter, verse)
	}
	return 0, 0, false
}

// hebrewPsalmCouldExplain is a verse just past the English count that the
// Hebrew title numbering can still name. Those stay text unless the commentary
// is marked as using Hebrew psalms. A verse further past that is Septuagint.
func hebrewPsalmCouldExplain(chapter, verse int) bool {
	limit := GetVersesCount(19, chapter)
	if limit <= 0 {
		return false
	}
	return verse <= limit+psalmTitleVerses(chapter)
}

func lxxPsalmVerse(chapter, verse int) (int, int, bool) {
	mapped := verse - lxxPsalmExtra(chapter)
	if !realVerse(19, chapter, mapped) {
		return 0, 0, false
	}
	return chapter, mapped, true
}

// lxxPsalmExtra is how many opening verses the Septuagint counts that the
// English psalm leaves in the title. Psalms 51, 52, 54, and 60 have two.
func lxxPsalmExtra(chapter int) int {
	switch chapter {
	case 51, 52, 54, 60:
		return 2
	case 3, 4, 5, 6, 7, 8, 12, 18, 19, 20, 21, 22, 30, 31, 34, 36, 38, 39, 40, 41, 42, 44, 45, 46, 47, 48, 49, 53, 55, 56, 57, 58, 59, 61, 62, 63, 64, 65, 67, 68, 69, 70, 75, 76, 77, 80, 81, 83, 84, 85, 88, 89, 92, 102, 108, 140, 142:
		return 1
	}
	return 0
}

// lxxJeremiah opens a Septuagint Jeremiah chapter at the English chapter.
// Jeremiah 38:34 is Jeremiah 31:34, the verse Hebrews 8:12 quotes. Jeremiah 38:35
// is Jeremiah 31:37. A verse the English chapter already contains stays there.
// hebrewBridge opens a Hebrew verse that the English Bible puts in the next chapter.
// Isaiah 8:23 is Isaiah 9:1. Isaiah 9:22 is Isaiah 10:1. Malachi 3:22 is Malachi 4:4.
// Daniel 3:31 and Daniel 3:98 are Daniel 4:1. A verse the English chapter contains stays there.
func hebrewBridge(book, chapter, verse int) (int, int, bool) {
	switch book {
	case 23:
		if chapter == 8 && verse == 23 {
			return 9, 1, realVerse(23, 9, 1)
		}
		if chapter == 9 && verse == 22 {
			return 10, 1, realVerse(23, 10, 1)
		}
	case 27:
		if chapter == 3 && (verse == 31 || verse == 98) {
			return 4, 1, realVerse(27, 4, 1)
		}
	case 39:
		if chapter == 3 && verse >= 19 && verse <= 24 {
			mapped := verse - 18
			return 4, mapped, realVerse(39, 4, mapped)
		}
	}
	return 0, 0, false
}

func lxxJeremiah(chapter, verse int) (int, int, bool) {
	eng, ok := lxxJeremiahChapter(chapter)
	if !ok || verse < 1 {
		return 0, 0, false
	}
	if chapter == 38 {
		switch verse {
		case 35:
			verse = 37
		case 36:
			verse = 35
		case 37:
			verse = 36
		}
	}
	if !realVerse(24, eng, verse) {
		return 0, 0, false
	}
	return eng, verse, true
}

func lxxJeremiahChapter(chapter int) (int, bool) {
	switch chapter {
	case 27:
		return 50, true
	case 28:
		return 51, true
	case 31:
		return 48, true
	case 37:
		return 30, true
	case 38:
		return 31, true
	case 39:
		return 32, true
	case 43:
		return 36, true
	case 47:
		return 40, true
	}
	return 0, false
}

func (p *VerseParser) hebrewPsalmVerse(book, chapter, verse int) (int, bool) {
	if p == nil || !p.HebrewPsalms {
		return 0, false
	}
	return mapHebrewPsalmVerse(book, chapter, verse)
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
	// HebrewPsalms opens a psalm verse counted with the Hebrew title at the
	// English verse. Keil and Delitzsch, Lange, and the Pulpit Commentary use
	// that numbering. Other text keeps the English verse count.
	HebrewPsalms bool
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
	norm := strings.NewReplacer("：", ":", "；", ";", "，", ",", "、", ",", "－", "-", "—", "-", "–", "-", "||", ";").Replace(normalizeFullwidth(input))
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
		// "1. Samuel 2:30" is 1 Samuel. The period is the same mark as "1. Sam."
		part = arabicBook(part)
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
		rest = chineseMarkedRest(rest, bookNum)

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

			// 約第3節 is not John 3. A one-chapter book such as 門第12節 is rewritten before this loop.
			if markedJieRe.MatchString(sp) && GetChaptersCount(bookNum) != 1 {
				continue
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
			bookNum = sirachAbbrev(part, bookNum, c1)
			bookNum = ezraAbbrev(part, bookNum, c1)
			bookNum = pairAbbrev(part, bookNum, c1)
			if bookNum == 0 {
				continue
			}
			c1 = joelChapter(bookNum, c1)
			lastBook = bookNum
			lastChap = c1
			if m[2] == "" {
				// Chapter-only reference (e.g. "John 3")
				if realVerse(bookNum, c1, 1) {
					refs = append(refs, VerseRef{Book: bookNum, Chapter: c1, Verse: 1})
				}
				continue
			}
			v1, _ := strconv.Atoi(m[2])
			srcChap := c1
			if mapped, ok := p.hebrewPsalmVerse(bookNum, c1, v1); ok {
				v1 = mapped
			}
			if bookNum == 19 && !p.HebrewPsalms && !realVerse(bookNum, c1, v1) && !hebrewPsalmCouldExplain(c1, v1) {
				if ch, vs, ok := lxxPsalm(c1, v1); ok {
					c1, v1 = ch, vs
					lastChap = c1
				}
			}
			if bookNum == 24 && !realVerse(bookNum, c1, v1) {
				if ch, vs, ok := lxxJeremiah(c1, v1); ok {
					c1, v1 = ch, vs
					lastChap = c1
				}
			}
			if !realVerse(bookNum, c1, v1) {
				if ch, vs, ok := hebrewBridge(bookNum, c1, v1); ok {
					c1, v1 = ch, vs
					lastChap = c1
				}
			}
			if !realVerse(bookNum, c1, v1) {
				if next := esdrasBeyondEzra(part, bookNum, c1, v1); next != bookNum {
					bookNum = next
					lastBook = bookNum
				}
			}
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
				if mapped, ok := p.hebrewPsalmVerse(bookNum, c2, v2); ok {
					v2 = mapped
				}
				refs = append(refs, VerseRef{Book: bookNum, Chapter: c1, Verse: v1, EndChapter: c2, EndVerse: v2})
				lastChap = c2
			} else if m[3] != "" {
				v2, _ := strconv.Atoi(m[3])
				if bookNum == 19 && !p.HebrewPsalms && srcChap != c1 {
					if _, vs, ok := lxxPsalm(srcChap, v2); ok {
						v2 = vs
					}
				} else if bookNum == 24 && srcChap != c1 {
					if _, vs, ok := lxxJeremiah(srcChap, v2); ok {
						v2 = vs
					}
				} else if mapped, ok := p.hebrewPsalmVerse(bookNum, c1, v2); ok {
					v2 = mapped
				}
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
var romanBookLeadRe = regexp.MustCompile(`(?i)\b(III|II|IV|I)\.?\s+(Corinthians|Chronicles|Thessalonians|Maccabees|Esdras|Samuel|Timothy|Peter|Kings|Thess|Chron|Macc|John|Cor|Sam|Tim|Chr|Kgs|Pet|Esd|Mac|Joh|Jhn|Thes|Co|Sa|Ki|Ch|Th|Ti|Pe|Pt|Jn|Jo|Ma|Es)\b`)

func normalizeRomanBooks(s string) string {
	if !strings.Contains(s, " ") {
		return s
	}
	return romanBookLeadRe.ReplaceAllStringFunc(s, arabicBook)
}

// sirachAbbrev reads Eccles. 48:18 as Sirach. Chapters 1–12 stay Ecclesiastes.
func sirachAbbrev(name string, book, chapter int) int {
	if book != 21 || chapter < 13 || chapter > 51 {
		return book
	}
	word := strings.ToLower(strings.TrimSpace(name))
	if i := strings.IndexAny(word, " .:"); i >= 0 {
		word = word[:i]
	}
	word = strings.TrimRight(word, ".")
	switch word {
	case "ecc", "eccl", "eccles":
		return 87
	}
	return book
}

// regBeyondSamuel reads 2 Reg. iv. 16 as 2 Kings. Gill cites that verse from
// Romans 9:9, and 2 Samuel 4 ends at verse 12. 1 Reg. 17:39 stays 1 Samuel,
// because 1 Kings 17 has no verse 39. 2 Reg. 32:30 stays text.
func regBeyondSamuel(bookText string, book, chapter, verse int) int {
	if book != 9 && book != 10 {
		return book
	}
	if !strings.Contains(strings.ToLower(bookText), "reg") {
		return book
	}
	if realVerse(book, chapter, verse) {
		return book
	}
	kings := book + 2
	if realVerse(kings, chapter, verse) {
		return kings
	}
	return book
}

// ezraAbbrev reads Ez. 36:25 as Ezekiel. Ezra has ten chapters, so a higher
// chapter is Ezekiel. Ez. 2:26 stays Ezra, which is the list of those who returned.
func ezraAbbrev(name string, book, chapter int) int {
	if book != 15 || chapter <= 10 {
		return book
	}
	word := strings.ToLower(strings.TrimSpace(name))
	if i := strings.IndexAny(word, " .:"); i >= 0 {
		word = word[:i]
	}
	word = strings.TrimRight(word, ".")
	if word != "ez" {
		return book
	}
	if n := GetChaptersCount(26); n > 0 && chapter > n {
		return book
	}
	return 26
}

// esdrasBeyondEzra reads Esdr. 4:31 as 1 Esdras. Ezra 4 ends at verse 24.
// Esdr. 8:28 stays Ezra. Esdr. 8:44 is 1 Esdras, the treasury verse.
func esdrasBeyondEzra(name string, book, chapter, verse int) int {
	if book != 15 || realVerse(book, chapter, verse) {
		return book
	}
	word := strings.ToLower(strings.TrimSpace(name))
	if i := strings.IndexAny(word, " .:"); i >= 0 {
		word = word[:i]
	}
	word = strings.TrimRight(word, ".")
	if word != "esdr" {
		return book
	}
	if realVerse(76, chapter, verse) {
		return 76
	}
	if next, ok := esdrasApocalypse(name, chapter, verse); ok {
		return next
	}
	return book
}

// esdrasApocalypse reads a bare Esd., Esdr., or Esdras citation in chapters
// 11–16 as 2 Esdras. Ezra ends at chapter 10 and 1 Esdras ends at chapter 9.
func esdrasApocalypse(name string, chapter, verse int) (int, bool) {
	word := strings.ToLower(strings.TrimSpace(name))
	if i := strings.IndexAny(word, " .:"); i >= 0 {
		word = word[:i]
	}
	word = strings.TrimRight(word, ".")
	switch word {
	case "esd", "esdr", "esdras":
	default:
		return 0, false
	}
	if chapter < 11 || chapter > 16 || !realVerse(77, chapter, verse) {
		return 0, false
	}
	return 77, true
}

func esdrasPlainRef(match string) (VerseRef, bool) {
	name, rest, ok := strings.Cut(strings.TrimSpace(match), " ")
	if !ok {
		return VerseRef{}, false
	}
	chapterText, verseText, ok := strings.Cut(rest, ":")
	if !ok {
		return VerseRef{}, false
	}
	if i := strings.IndexAny(verseText, "-–—"); i >= 0 {
		verseText = verseText[:i]
	}
	chapter, err1 := strconv.Atoi(strings.TrimSpace(chapterText))
	verse, err2 := strconv.Atoi(strings.TrimSpace(verseText))
	if err1 != nil || err2 != nil {
		return VerseRef{}, false
	}
	book, ok := esdrasApocalypse(name, chapter, verse)
	if !ok {
		return VerseRef{}, false
	}
	return VerseRef{Book: book, Chapter: chapter, Verse: verse}, true
}

func apocalypseVerse(book, chapter, verse, end int) VerseRef {
	ref := VerseRef{Book: book, Chapter: chapter, Verse: verse}
	limit := GetVersesCount(book, chapter)
	if end > verse && (limit <= 0 || end <= limit) {
		ref.EndChapter = chapter
		ref.EndVerse = end
	}
	return ref
}

// pairAbbrev leaves a paired book as text when that chapter is in both books.
// Timothy 6:16, Peter 5:4, and Thessalonians 5:23 open the first letter.
// Samuel 31:13 opens 1 Samuel, Kings 23:4 opens 2 Kings, Chronicles 36:8 opens
// 2 Chronicles, and Corinthians 15:42 opens 1 Corinthians. Timothy 4:12,
// Peter 3:12, and Corinthians 6:14 stay text.
func pairAbbrev(name string, book, chapter int) int {
	word := strings.ToLower(strings.TrimSpace(name))
	if i := strings.IndexAny(word, " .:"); i >= 0 {
		word = word[:i]
	}
	word = strings.TrimRight(word, ".")
	switch word {
	case "tim", "timothy":
		if chapter >= 1 && chapter <= 4 {
			return 0
		}
	case "pet", "peter", "pe":
		if chapter >= 1 && chapter <= 3 {
			return 0
		}
	case "thess", "thessalonians":
		if chapter >= 1 && chapter <= 3 {
			return 0
		}
	case "samuel":
		if chapter < 25 {
			return 0
		}
	case "kings":
		if chapter < 23 {
			return 0
		}
	case "chronicles":
		if chapter < 30 {
			return 0
		}
	case "corinthians":
		if chapter < 14 {
			return 0
		}
	}
	return book
}

// joelChapter opens Joel 4 at English Joel 3. The Hebrew text and the
// Septuagint give Joel a fourth chapter, and that chapter is English chapter 3.
func joelChapter(book, chapter int) int {
	if book == 29 && chapter == 4 {
		return 3
	}
	return chapter
}

func arabicBook(name string) string {
	fields := strings.Fields(name)
	if len(fields) < 2 {
		return name
	}
	if head := fields[0]; len(head) == 2 && head[1] == '.' && head[0] >= '1' && head[0] <= '4' {
		fields[0] = head[:1]
		return strings.Join(fields, " ")
	}
	switch strings.ToUpper(strings.TrimRight(fields[0], ".")) {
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
			afterRune := rune(0)
			if after != "" {
				afterRune, _ = utf8.DecodeRuneInString(after)
			}
			if after == "" || after[0] == ' ' || after[0] == '.' || after[0] == '_' || (after[0] >= '0' && after[0] <= '9') || afterRune == '第' {
				rest := strings.TrimLeft(s[len(key):], " \t._")
				return bookAlias[key], rest
			}
		}
	}
	return 0, s
}

func chineseMarkedRest(rest string, book int) string {
	rest = strings.TrimSpace(rest)
	if m := markedZhangRe.FindStringSubmatchIndex(rest); m != nil && m[0] == 0 && citeTail(rest[m[1]:]) {
		chapter := rest[m[2]:m[3]]
		verse := rest[m[4]:m[5]]
		if m[6] >= 0 {
			return chapter + ":" + verse + "-" + rest[m[6]:m[7]]
		}
		return chapter + ":" + verse
	}
	if GetChaptersCount(book) == 1 {
		if m := markedJieRe.FindStringSubmatch(rest); len(m) == 2 {
			return m[1]
		}
	}
	return rest
}

func citeTail(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return true
	}
	for _, r := range s {
		switch r {
		case '。', '，', ',', '；', ';', '、', ' ', '\t':
			continue
		default:
			return false
		}
	}
	return true
}

var markedZhangRe = regexp.MustCompile(`^第?(\d{1,3})章第?(\d{1,3})(?:(?:至|到|[-－~～])第?(\d{1,3}))?[節节]`)
var markedJieRe = regexp.MustCompile(`^第(\d{1,3})[節节]$`)
var navLineRe = regexp.MustCompile(`^(\d{1,3})(?:\s*:\s*(\d{1,3}))?$`)

// NavigationLine reads one passage typed into search or a Go box.
// Lamentations chapter 0 is the Septuagint preface. Verse 0 is an inscription.
// A sentence, a range, and an empty number such as John 0:1 stay out, so
// commentary text is unchanged.
func NavigationLine(lang, query string) (VerseRef, bool) {
	_ = NewVerseParser(lang)
	norm := strings.TrimSpace(strings.NewReplacer("：", ":").Replace(normalizeFullwidth(query)))
	norm = arabicBook(normalizeRomanBooks(norm))
	if norm == "" || strings.ContainsAny(norm, ";\n/") {
		return VerseRef{}, false
	}
	book, rest := matchLeadingBook(norm)
	if book <= 0 {
		return VerseRef{}, false
	}
	rest = strings.TrimSpace(chineseMarkedRest(rest, book))
	m := navLineRe.FindStringSubmatch(rest)
	if m == nil {
		return VerseRef{}, false
	}
	chapter, _ := strconv.Atoi(m[1])
	verse := 1
	if m[2] != "" {
		verse, _ = strconv.Atoi(m[2])
	}
	if chapter == 0 {
		if book != 25 || verse < 1 {
			return VerseRef{}, false
		}
		return VerseRef{Book: book, Chapter: 0, Verse: verse}, true
	}
	if verse == 0 && chapter > 0 && realVerse(book, chapter, 1) {
		return VerseRef{Book: book, Chapter: chapter, Verse: 0}, true
	}
	return VerseRef{}, false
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
		if !strings.Contains(part, ":") && !strings.ContainsAny(part, "節节") {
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
	`(?:[1-4]\s*|(?:III|II|IV|I)\.?\s+)?[A-Za-z]+` +
	`))(?:[\s_]*)(\d+):(\d+)(?:\s*[-–—]\s*(\d+)(?::(\d+))?)?`)

// ParseText tags plain-text verse references into clickable <ref onclick="bcv(b,c,v)"> links.
// Matches already inside a tag or an existing reference are left alone.
func normalizeFullwidth(s string) string {
	if !strings.ContainsAny(s, "０１２３４５６７８９：－") {
		return s
	}
	return strings.NewReplacer(
		"０", "0", "１", "1", "２", "2", "３", "3", "４", "4",
		"５", "5", "６", "6", "７", "7", "８", "8", "９", "9",
		"：", ":",
		"－", "-",
	).Replace(s)
}

func normalizeDashEntities(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	return strings.NewReplacer(
		"&ndash;", "–",
		"&mdash;", "—",
		"&#150;", "–",
		"&#151;", "—",
		"&#8211;", "–",
		"&#8212;", "—",
	).Replace(s)
}

func (p *VerseParser) ParseText(text string) string {
	loadBooks()
	text = RepairMistypedCites(text)
	text = normalizeDashEntities(normalizeFullwidth(text))
	text = linkDottedFullNames(text)
	locs := plainRefRe.FindAllStringIndex(text, -1)
	if len(locs) == 0 {
		return linkLooseVerseCites(text, p.HebrewPsalms)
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
			at := start
			if probe != match {
				if i := strings.LastIndex(match, probe); i >= 0 {
					at = start + i
				}
			}
			if ref, ok := judgesPlainRef(text, at, probe); ok {
				refs = []VerseRef{ref}
			} else if ref, ok := esdrasPlainRef(probe); ok {
				refs = []VerseRef{ref}
			}
		}
		if len(refs) == 0 {
			continue
		}
		if refs[0].Book == 65 && judClassicalContext(text, start) {
			continue
		}
		if refs[0].Book == 70 && apocBaruchContext(text, start) {
			continue
		}
		r := refs[0]
		if cut := crossBookCut(text, start, end, r.Verse); cut < end {
			end = cut
			match = text[start:end]
		}
		b.WriteString(text[last:start])
		fmt.Fprintf(&b, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, r.Book, r.Chapter, r.Verse, match)
		last = end
	}
	b.WriteString(text[last:])
	return linkLooseVerseCites(b.String(), p.HebrewPsalms)
}

// abbrevVerseRe matches a period after the book, as in Gal. 5:2, Rom. 1.21, or 1 Macc. 12:7.
// dottedVerseRe matches a dot between chapter and verse, as in John 3.16, John 3. 16, or 1 John 2.13.
var abbrevVerseRe = regexp.MustCompile(`(?i)\b((?:(?:[1-4]\.\s+|[1-4]\s*|(?:III|II|IV|I)\.?\s+))?[A-Za-z]{2,16})\.\s*(\d{1,3})[:.](\d{1,3})(?:\s*[-–]\s*(\d{1,3})(?:[:.](\d{1,3}))?)?`)

// dottedChapterRe matches "Ps. 44" and "1 Cor. 15". "Ex. 15. 11" is a verse
// and is linked by linkDottedPeriodVerses.
var dottedChapterRe = regexp.MustCompile(`(?i)\b((?:[1-3]\s+)?[A-Za-z]{2,12})\.\s+(\d{1,3})`)

// dottedPeriodVerseRe matches "Ex. 15. 11" and "1 Co. 3. 9".
// "Lev. 1. 2. 3" is a list of chapters, so the following number is checked in code.
var dottedPeriodVerseRe = regexp.MustCompile(`(?i)\b((?:[1-3]\s+)?[A-Za-z]{2,12})\.\s*(\d{1,3})\. (\d{1,3})`)

// solomonPsalmRe matches Ps. Sol. 17:27 and Ps.-Sol. 16:7. The installed Septuagint has that book.
var solomonPsalmRe = regexp.MustCompile(`(?i)\b((?:Pss|Ps)\.?\s*[-–]?\s*Sol\.?)\s+(\d{1,3}):(\d{1,3})`)

// hanVerseRe matches 創世記 1:1, 约 3:16, and a range into the next chapter such as 書 18:11-19:48.
// A full-width colon is the same mark.
var hanVerseRe = regexp.MustCompile(`(\p{Han}{1,12})\s*(\d{1,3})[:：](\d{1,3})(?:\s*[-–－]\s*(\d{1,3})(?:[:：](\d{1,3}))?)?`)

// hanOneChapterRe matches 門 12, 猶 14, and 約二 7. Only a one-chapter book is linked.
var hanOneChapterRe = regexp.MustCompile(`(\p{Han}{1,12})\s*(\d{1,3})(?:\s*[-–－]\s*(\d{1,3}))?`)

// hanZhangRe matches 創世記第1章第1節. The 第 before the chapter keeps the book name clear of that character.
var hanZhangRe = regexp.MustCompile(`(\p{Han}{1,12}?)第(\d{1,3})章第?(\d{1,3})(?:(?:至|到|[-－~～])第?(\d{1,3}))?[節节]`)

// hanZhangPlainRe matches 约3章16节, where no 第 sits before the chapter.
var hanZhangPlainRe = regexp.MustCompile(`(\p{Han}{1,12})(\d{1,3})章第?(\d{1,3})(?:(?:至|到|[-－~～])第?(\d{1,3}))?[節节]`)

// hanJieRe matches 門第12節. A book with more than one chapter stays text.
var hanJieRe = regexp.MustCompile(`(\p{Han}{1,12}?)第(\d{1,3})[節节]`)

// A chapter with no verse, such as 創世記第1章 or 约3章.
var hanZhangChapterRe = regexp.MustCompile(`(\p{Han}{1,12}?)第(\d{1,3})章`)
var hanZhangPlainChapterRe = regexp.MustCompile(`(\p{Han}{1,12})(\d{1,3})章`)

// wisdomSolomonRe matches Wisd. of Sol. 7:17. Sol. alone is not Song of Solomon.
var wisdomSolomonRe = regexp.MustCompile(`(?i)\b(Wisd\.\s+of\s+Sol\.?)\s+(\d{1,3}):(\d{1,3})`)
var dottedVerseRe = regexp.MustCompile(`(?i)\b((?:(?:[1-4]\s*|(?:III|II|IV|I)\.?\s+))?[A-Za-z]{2,16})\s+(\d{1,3})\.\s*(\d{1,3})(?:\s*[-–]\s*(\d{1,3})(?:[:.](\d{1,3}))?)?`)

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
	return linkLooseVerseCites(text, false)
}

func linkLooseVerseCites(text string, hebrewPsalms bool) string {
	if strings.Contains(text, ".") {
		text = linkLooseMatches(text, solomonPsalmRe, false, hebrewPsalms)
		text = linkLooseMatches(text, wisdomSolomonRe, false, hebrewPsalms)
		text = linkDottedFullNames(text)
		text = linkLooseMatches(text, abbrevVerseRe, false, hebrewPsalms)
		text = linkDottedPeriodVerses(text, hebrewPsalms)
		text = linkDottedChapters(text)
		text = linkNumberedKings(text)
		text = linkNumberedPeter(text)
		text = linkLooseMatches(text, dottedVerseRe, true, hebrewPsalms)
		text = linkApocalypseRoman(text)
		text = linkRomanChapterCites(text)
	}
	if strings.ContainsFunc(text, func(r rune) bool { return r >= 0x4E00 && r <= 0x9FFF }) {
		text = linkHanVerses(text)
		text = linkHanChapterMarks(text)
		text = linkHanOneChapter(text)
	}
	text = linkFullNameChapters(text)
	text = linkPlainAbbrevChapters(text)
	return linkOneChapterVerses(text)
}

// dottedFullNameRe matches 1. Samuel 2:30. The period belongs to the book
// number. A verse that ends "5:4. Baruch" is not a book number.
var dottedFullNameRe = regexp.MustCompile(`(?i)(^|[^:\dA-Za-z])([1-4])\.\s+(Samuel|Kings|Chronicles|Corinthians|Timothy|Peter|Thessalonians|Maccabees)\s+(\d{1,3}):(\d{1,3})((?:[-–]\d{1,3})?)`)

func dottedFullBook(number int, name string) int {
	switch strings.ToLower(name) {
	case "samuel":
		if number == 1 {
			return 9
		}
		if number == 2 {
			return 10
		}
	case "kings":
		if number == 1 {
			return 11
		}
		if number == 2 {
			return 12
		}
	case "chronicles":
		if number == 1 {
			return 13
		}
		if number == 2 {
			return 14
		}
	case "corinthians":
		if number == 1 {
			return 46
		}
		if number == 2 {
			return 47
		}
	case "timothy":
		if number == 1 {
			return 54
		}
		if number == 2 {
			return 55
		}
	case "peter":
		if number == 1 {
			return 60
		}
		if number == 2 {
			return 61
		}
	case "thessalonians":
		if number == 1 {
			return 52
		}
		if number == 2 {
			return 53
		}
	case "maccabees":
		if number >= 1 && number <= 4 {
			return 80 + number
		}
	}
	return 0
}

func linkDottedFullNames(content string) string {
	matches := dottedFullNameRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || len(m) < 12 || insideMarkup(content, m[4]) {
			continue
		}
		number, _ := strconv.Atoi(content[m[4]:m[5]])
		chapter, _ := strconv.Atoi(content[m[8]:m[9]])
		verse, _ := strconv.Atoi(content[m[10]:m[11]])
		book := dottedFullBook(number, content[m[6]:m[7]])
		if book == 0 || !realVerse(book, chapter, verse) {
			continue
		}
		buf.WriteString(content[last:m[4]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, book, chapter, verse, content[m[4]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

// linkDottedPeriodVerses opens Ex. 15. 11. A list such as Lev. 1. 2. 3 stays
// text, and folio numbers such as fol. 14. 2 stay text.
func linkDottedPeriodVerses(content string, hebrewPsalms bool) string {
	matches := dottedPeriodVerseRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[0]) || periodListFollows(content, m[1]) {
			continue
		}
		name := content[m[2]:m[3]]
		chapter, _ := strconv.Atoi(content[m[4]:m[5]])
		verse, _ := strconv.Atoi(content[m[6]:m[7]])
		if !allowDottedPeriodVerse(name) {
			if ref, ok := judgesFromJud(content, m[0], name, chapter, verse); ok {
				buf.WriteString(content[last:m[0]])
				fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, ref.Book, ref.Chapter, ref.Verse, content[m[0]:m[1]])
				last = m[1]
			}
			continue
		}
		book, ok := LookupBook(name)
		if !ok {
			book, ok = LookupBook(strings.ReplaceAll(name, " ", ""))
		}
		if !ok || (verse <= 3 && numberedBookFollows(content, m[1])) {
			continue
		}
		if !realVerse(book, chapter, verse) {
			mapped, mok := 0, false
			if hebrewPsalms {
				mapped, mok = mapHebrewPsalmVerse(book, chapter, verse)
			}
			if !mok {
				continue
			}
			verse = mapped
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

func allowDottedPeriodVerse(name string) bool {
	if allowDottedChapter(name) {
		return true
	}
	switch strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), " ", "")) {
	case "1co", "1chron", "1ki", "1maccab", "2chron", "2ki", "2maccab", "3maccab", "4maccab", "cant", "luc", "numb", "psal":
		return true
	}
	return false
}

func periodListFollows(s string, at int) bool {
	i := at
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	if i >= len(s) || s[i] != '.' {
		return false
	}
	i++
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	if i >= len(s) || s[i] < '0' || s[i] > '9' {
		return false
	}
	n := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		n = n*10 + int(s[i]-'0')
		i++
	}
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	if n >= 1 && n <= 3 && i < len(s) && ((s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z')) {
		j := i
		for j < len(s) && ((s[j] >= 'A' && s[j] <= 'Z') || (s[j] >= 'a' && s[j] <= 'z')) {
			j++
		}
		if numberedBookRest(s[i:j]) {
			return false
		}
	}
	return true
}

func numberedBookFollows(s string, at int) bool {
	i := at
	for i < len(s) {
		switch s[i] {
		case ' ', '\t', '\n', '\r':
			i++
			continue
		case '<':
			end := strings.IndexByte(s[i:], '>')
			if end < 0 {
				return false
			}
			i += end + 1
			continue
		}
		break
	}
	if i >= len(s) || !((s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z')) {
		return false
	}
	j := i
	for j < len(s) && ((s[j] >= 'A' && s[j] <= 'Z') || (s[j] >= 'a' && s[j] <= 'z')) {
		j++
	}
	return numberedBookRest(s[i:j])
}

// fullNameChapterRe matches "Acts 2" and "John 6". A verse after the chapter,
// such as John 3:16, is left for the verse linker.
var fullNameChapterRe = regexp.MustCompile(`(?i)\b((?:[1-3]\s+)?[A-Za-z][a-z]+(?:\s+[A-Za-z][a-z]+){0,3})\s+(\d{1,3})\b`)

// linkFullNameChapters opens Acts 2 at the first verse of that chapter.
// Isaiah 140 stays text, because Isaiah has no such chapter.
// plainAbbrevChapterRe matches Isa 53 and Psa 22, a chapter with no verse.
// Meyer (Exo 2), Dio Cass. Lev 23, and Act 3 Macc stay text: those are a
// commentator, a historian, and the Maccabees, not Exodus, Leviticus, or Acts.
var plainAbbrevChapterRe = regexp.MustCompile(`(?i)\b(Isa|Psa|Gen|Deu|Joh|Mar|Luk|Rev|Jer|Rom|Act|Eze|Dan|Hos|Amo|Mic|Zec|Mal|Mat|Gal|Eph|Col|Heb|Pro|Neh|Jos|Jdg|Rut|Ezr|Est|Lam|Job)\s+(\d{1,3})\b`)

func linkPlainAbbrevChapters(content string) string {
	matches := plainAbbrevChapterRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[0]) || plainChapterBlocked(content, m[0], m[1]) {
			continue
		}
		book, ok := LookupBook(content[m[2]:m[3]])
		chapter, _ := strconv.Atoi(content[m[4]:m[5]])
		if !ok || !realVerse(book, chapter, 1) {
			continue
		}
		buf.WriteString(content[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,1)">%s</ref>`, book, chapter, content[m[0]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func plainChapterBlocked(s string, start, end int) bool {
	if end < len(s) && (s[end] == ':' || (s[end] == '.' && end+1 < len(s) && s[end+1] >= '0' && s[end+1] <= '9')) {
		return true
	}
	i := end
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == ',' || s[i] == ';') {
		i++
	}
	j := i
	for j < len(s) && ((s[j] >= 'A' && s[j] <= 'Z') || (s[j] >= 'a' && s[j] <= 'z') || s[j] == '.') {
		j++
	}
	switch strings.ToLower(strings.TrimRight(s[i:j], ".")) {
	case "macc", "maccabees", "vol", "line", "pp", "p", "stadia", "stades", "page", "lambec":
		return true
	}
	k := start
	for k > 0 && (s[k-1] == ' ' || s[k-1] == '\t' || s[k-1] == '(' || s[k-1] == ',') {
		k--
	}
	p := k
	for p > 0 && ((s[p-1] >= 'A' && s[p-1] <= 'Z') || (s[p-1] >= 'a' && s[p-1] <= 'z') || s[p-1] == '.') {
		p--
	}
	switch strings.ToLower(strings.TrimRight(s[p:k], ".")) {
	case "meyer", "winer", "dio", "cass", "tract", "cod", "ignat", "hom", "psychologie", "bp":
		return true
	}
	return false
}

func linkFullNameChapters(content string) string {
	matches := fullNameChapterRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[0]) || verseFollows(content, m[1]) {
			continue
		}
		if m[0] > 0 && content[m[0]-1] >= '0' && content[m[0]-1] <= '9' {
			continue
		}
		name := content[m[2]:m[3]]
		book, labelName := trimToFullBook(name)
		chapter, _ := strconv.Atoi(content[m[4]:m[5]])
		if book == 0 || !realVerse(book, chapter, 1) {
			continue
		}
		labelStart := m[0]
		if !strings.EqualFold(strings.Join(strings.Fields(name), " "), labelName) {
			rel := strings.LastIndex(strings.ToLower(content[m[0]:m[1]]), strings.ToLower(labelName))
			if rel < 0 {
				continue
			}
			labelStart = m[0] + rel
		}
		buf.WriteString(content[last:labelStart])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,1)">%s</ref>`, book, chapter, content[labelStart:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func trimToFullBook(name string) (int, string) {
	fields := strings.Fields(name)
	for len(fields) > 0 {
		candidate := strings.Join(fields, " ")
		if book := fullEnglishChapter(candidate); book != 0 {
			return book, candidate
		}
		fields = fields[1:]
	}
	return 0, ""
}

func fullEnglishChapter(name string) int {
	book, ok := LookupBook(strings.TrimSpace(name))
	if !ok {
		return 0
	}
	full := GetBookName(book, "eng", true)
	if strings.EqualFold(strings.Join(strings.Fields(name), " "), full) {
		return book
	}
	if book == 19 {
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "psalm", "psalms":
			return 19
		}
	}
	return 0
}

// linkDottedChapters opens Ps. 44 at the first verse of that chapter.
// Act. 4 and Ep. 87 stay text: those are scene and letter numbers, and the
// short names are not the book abbreviations Acts and Eph.
func linkDottedChapters(content string) string {
	matches := dottedChapterRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[0]) || verseFollows(content, m[1]) {
			continue
		}
		name := content[m[2]:m[3]]
		if !allowDottedChapter(name) {
			continue
		}
		book, ok := LookupBook(name)
		if !ok {
			book, ok = LookupBook(strings.ReplaceAll(name, " ", ""))
		}
		chapter, _ := strconv.Atoi(content[m[4]:m[5]])
		if !ok || !realVerse(book, chapter, 1) {
			continue
		}
		// Acts. 1 Tim. is 1 Timothy, not the first verse of Acts.
		if chapter <= 3 && numberedBookFollows(content, m[1]) {
			continue
		}
		buf.WriteString(content[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,1)">%s</ref>`, book, chapter, content[m[0]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func verseFollows(s string, at int) bool {
	i := at
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	if i >= len(s) {
		return false
	}
	if s[i] == ':' {
		i++
		for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
			i++
		}
		return i < len(s) && s[i] >= '0' && s[i] <= '9'
	}
	if s[i] != '.' {
		return false
	}
	i++
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	if i >= len(s) || s[i] < '0' || s[i] > '9' {
		return false
	}
	n := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		n = n*10 + int(s[i]-'0')
		i++
	}
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	if n >= 1 && n <= 3 && i < len(s) && s[i] >= 'A' && s[i] <= 'z' {
		j := i
		for j < len(s) && ((s[j] >= 'A' && s[j] <= 'Z') || (s[j] >= 'a' && s[j] <= 'z')) {
			j++
		}
		if numberedBookRest(s[i:j]) {
			return false
		}
	}
	return true
}

func numberedBookRest(word string) bool {
	switch strings.ToLower(word) {
	case "cor", "co", "sam", "sa", "sm", "kgs", "kg", "ki", "kin", "king", "kings", "chr", "ch", "chron", "pet", "pe", "pt", "tim", "ti", "tm", "thess", "thes", "th", "john", "jn", "jo", "jh", "mac", "macc":
		return true
	}
	return false
}

var (
	dottedChapterOnce sync.Once
	dottedChapterOK   map[string]struct{}
)

func allowDottedChapter(name string) bool {
	dottedChapterOnce.Do(func() {
		dottedChapterOK = map[string]struct{}{}
		for b := 1; b <= 66; b++ {
			short := strings.ToLower(strings.ReplaceAll(GetBookName(b, "eng", false), " ", ""))
			if short != "" {
				dottedChapterOK[short] = struct{}{}
			}
		}
		for _, w := range []string{"mt", "mk", "lk", "lu", "jn", "ex", "ge", "gn", "ro", "rm", "jb", "dt", "nu", "nm", "pr", "ga", "le", "lv", "jg", "est"} {
			dottedChapterOK[w] = struct{}{}
		}
	})
	key := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), " ", ""))
	_, ok := dottedChapterOK[key]
	return ok
}

// linkHanVerses opens 創世記 1:1. A word before the book, such as 見創世記 1:1, stays outside the link.
func linkHanVerses(content string) string {
	matches := hanVerseRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[0]) {
			continue
		}
		name := content[m[2]:m[3]]
		book, bookName := hanBook(name)
		if book == 0 {
			continue
		}
		chapter, _ := strconv.Atoi(content[m[4]:m[5]])
		verse, _ := strconv.Atoi(content[m[6]:m[7]])
		end := 0
		if len(m) > 9 && m[8] >= 0 {
			end, _ = strconv.Atoi(content[m[8]:m[9]])
		}
		if len(m) > 11 && m[10] >= 0 {
			// 書 18:11-19:48 continues into the next chapter. 19 is not verse 19.
			endChapter := end
			endVerse, _ := strconv.Atoi(content[m[10]:m[11]])
			chapters := GetChaptersCount(book)
			limit := GetVersesCount(book, endChapter)
			if limit <= 0 {
				limit = 176
			}
			if endChapter < chapter || (chapters > 0 && endChapter > chapters) || endVerse < 1 || endVerse > limit {
				m[1] = m[7]
			}
			end = 0
		}
		ref, ok := looseVerseRef(bookName, chapter, verse, end, false, false)
		if !ok || ref.Book != book {
			continue
		}
		start := m[3] - len(bookName)
		buf.WriteString(content[last:start])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, ref.Book, ref.Chapter, ref.Verse, content[start:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

// linkHanOneChapter opens 門 12 and 約二 7. 創世記 1 stays text, because Genesis has more than one chapter.
func linkHanOneChapter(content string) string {
	matches := hanOneChapterRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[0]) || followedByVerseMark(content, m[1]) {
			continue
		}
		name := content[m[2]:m[3]]
		book, bookName := hanBook(name)
		if book == 0 {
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
		start := m[3] - len(bookName)
		buf.WriteString(content[last:start])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, ref.Book, ref.Chapter, ref.Verse, content[start:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

// linkHanChapterMarks opens 創世記第1章第1節, 约3章16节, 門第12節, and a chapter such as 創世記第1章.
func linkHanChapterMarks(content string) string {
	content = linkHanZhang(content, hanZhangRe, true)
	content = linkHanZhang(content, hanZhangPlainRe, true)
	content = linkHanZhang(content, hanJieRe, false)
	content = linkHanChapterOnly(content, hanZhangChapterRe)
	return linkHanChapterOnly(content, hanZhangPlainChapterRe)
}

func linkHanChapterOnly(content string, re *regexp.Regexp) string {
	matches := re.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[0]) || hanVerseFollows(content[m[1]:]) {
			continue
		}
		name := content[m[2]:m[3]]
		book, bookName := hanBook(name)
		if book == 0 {
			continue
		}
		chapter, _ := strconv.Atoi(content[m[4]:m[5]])
		if !realVerse(book, chapter, 1) {
			continue
		}
		start := m[3] - len(bookName)
		buf.WriteString(content[last:start])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,1)">%s</ref>`, book, chapter, content[start:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

// hanVerseFollows keeps 創世記第1章第1節 as one verse link. The chapter pattern stops before 第1節.
func hanVerseFollows(s string) bool {
	s = strings.TrimLeft(s, " \t")
	if strings.HasPrefix(s, "第") {
		s = strings.TrimPrefix(s, "第")
	}
	i := 0
	for i < len(s) && i < 3 && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 {
		return false
	}
	return strings.HasPrefix(s[i:], "節") || strings.HasPrefix(s[i:], "节")
}

func linkHanZhang(content string, re *regexp.Regexp, withChapter bool) string {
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
		name := content[m[2]:m[3]]
		book, bookName := hanBook(name)
		if book == 0 {
			continue
		}
		var ref VerseRef
		var ok bool
		if withChapter {
			chapter, _ := strconv.Atoi(content[m[4]:m[5]])
			verse, _ := strconv.Atoi(content[m[6]:m[7]])
			end := 0
			if len(m) > 9 && m[8] >= 0 {
				end, _ = strconv.Atoi(content[m[8]:m[9]])
			}
			ref, ok = looseVerseRef(bookName, chapter, verse, end, false, false)
			if ok && ref.Book != book {
				ok = false
			}
		} else {
			verse, _ := strconv.Atoi(content[m[4]:m[5]])
			ref, ok = singleChapterVerse(book, verse, 0)
		}
		if !ok {
			continue
		}
		start := m[3] - len(bookName)
		buf.WriteString(content[last:start])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, ref.Book, ref.Chapter, ref.Verse, content[start:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func hanBook(name string) (int, string) {
	rs := []rune(name)
	for i := 0; i < len(rs); i++ {
		// A one-character name such as 約 is only the book when it is the whole word.
		// 大約 3:16 is not John.
		if i > 0 && len(rs)-i < 2 {
			continue
		}
		part := string(rs[i:])
		book, rest := matchLeadingBook(part)
		if book != 0 && strings.TrimSpace(rest) == "" && !TextlessBook(book) {
			return book, part
		}
	}
	return 0, ""
}

// romanChapterCiteRe matches an old citation such as Eph. iii. 8, Isa. liv. 10,
// Hos. i. 1, Mic. v. 2, or a full name such as 1 John v. 4. The period after
// the book name is optional. A one-letter chapter is the lowercase i, v, x, l,
// or c those notes use, so Gen. l. 26 is Genesis 50. An uppercase V. is the
// word verse, as in "wisdom. V. 23".
// A page such as Isaiah ii. 166 stays text because that chapter has no such verse.
var romanChapterCiteRe = regexp.MustCompile(`(?i)\b((?:(?:[1-4]\.\s+|[1-4]\s*))?[A-Za-z]{2,16})\.?\s+((?-i:[ivxlc])|[ivxlcdm]{2,8})(?:\.\s*|\s+)(\d{1,3})(?:\s*[-–]\s*(\d{1,3}))?`)

// apocRomanRe matches "Apoc. i. 5" and "Apoc. v. 6" before the general roman
// pass. "Cod. Apoc. V.T." has no verse number, and "Hor. Apoc. iv. 367" is a page.
var apocRomanRe = regexp.MustCompile(`(?i)\bApoc\.\s+([ivx])\.\s*(\d{1,3})`)
var romanSectionTailRe = regexp.MustCompile(`^\s*\.\s*\d`)

// bookFollowsSectionDigit reports a book after the period-digit that otherwise
// looks like a classical section, as in "1 Chron. xx. 3. 2 Sam".
func bookFollowsSectionDigit(content string, at int) bool {
	loc := romanSectionTailRe.FindStringIndex(content[at:])
	if loc == nil || loc[0] != 0 {
		return false
	}
	return nextCiteFollows(content, at+loc[1])
}

var romanDottedWordRe = regexp.MustCompile(`(?i)([A-Za-z]+)\.\s*$`)
var romanDeRe = regexp.MustCompile(`(?i)\bde\s+$`)

var romanCiteSignal = map[string]bool{
	"cf": true, "cp": true, "comp": true, "see": true, "ver": true, "vv": true,
	"ch": true, "chap": true, "v": true, "viz": true, "in": true,
	"vid": true, "on": true, "targ": true, "vers": true,
}

// numberedKingsRe matches "1 K. 19:8" and "2 K. 1:8". The letter is Kings.
// "3 K." is the Septuagint's 3 Kingdoms, which is 1 Kings. "13 K. Lake" is a person.
var numberedKingsRe = regexp.MustCompile(`(?i)\b([1-4])\s+K\.\s*(\d{1,3}):(\d{1,3})`)

func linkNumberedKings(content string) string {
	if !strings.Contains(content, " K.") && !strings.Contains(content, " k.") {
		return content
	}
	matches := numberedKingsRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[0]) {
			continue
		}
		n, _ := strconv.Atoi(content[m[2]:m[3]])
		chapter, _ := strconv.Atoi(content[m[4]:m[5]])
		verse, _ := strconv.Atoi(content[m[6]:m[7]])
		book := 11
		if n == 2 || n == 4 {
			book = 12
		}
		if !realVerse(book, chapter, verse) {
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

// numberedPeterRe matches "1 P. 1:20" and "2 P. 3:11". The letter is Peter.
// "1 P. 94" is a page, because it has no verse.
var numberedPeterRe = regexp.MustCompile(`(?i)\b([12])\s+P\.\s*(\d{1,3}):(\d{1,3})`)

func linkNumberedPeter(content string) string {
	if !strings.Contains(content, " P.") && !strings.Contains(content, " p.") {
		return content
	}
	matches := numberedPeterRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[0]) {
			continue
		}
		n, _ := strconv.Atoi(content[m[2]:m[3]])
		chapter, _ := strconv.Atoi(content[m[4]:m[5]])
		verse, _ := strconv.Atoi(content[m[6]:m[7]])
		book := 59 + n
		if !realVerse(book, chapter, verse) {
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

func linkApocalypseRoman(content string) string {
	if !strings.Contains(strings.ToLower(content), "apoc.") {
		return content
	}
	matches := apocRomanRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[0]) {
			continue
		}
		chapter := 0
		switch strings.ToLower(content[m[2]:m[3]]) {
		case "i":
			chapter = 1
		case "v":
			chapter = 5
		case "x":
			chapter = 10
		}
		verse, _ := strconv.Atoi(content[m[4]:m[5]])
		ref, ok := looseVerseRef("Apoc", chapter, verse, 0, false, false)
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

// lsaCiteRe matches a mistyped Isaiah citation such as lsa. lxv. 13.
// lsa. Homil stays a homily, and lsa. xvii. fol. stays a folio.
var lsaCiteRe = regexp.MustCompile(`\blsa\.(\s+[ivxlcdm]{1,8}\.\s+\d)`)

// dentCiteRe matches Dent. vi. 5, which is Deuteronomy.
var dentCiteRe = regexp.MustCompile(`\bDent\.(\s+[ivxlcdm]{1,8}\.\s+\d)`)

// dottedFirstRegRe matches 1. Reg. xx. 33. The period after the number marks
// 1 Kings. 1 Reg without that period stays 1 Samuel.
var dottedFirstRegRe = regexp.MustCompile(`\b1\.\s+Reg\.(\s+[ivxlcdm]{2,8}\.\s+\d)`)

// zachCiteRe matches Zach. xiv. 10 and Zach. 8:20. Zach. Schürer stays a name.
var zachCiteRe = regexp.MustCompile(`\bZach\.(\s+(?:[ivxlcdm]{1,8}\.\s*\d{1,3}|\d{1,3}:\d{1,3}))`)

// paslCiteRe and exekCiteRe match one-letter slips, Pasl. cxlvii. 9 and Exek. xliv. 22.
var paslCiteRe = regexp.MustCompile(`\bPasl\.(\s+[ivxlcdm]{2,8}\.\s+\d)`)
var exekCiteRe = regexp.MustCompile(`\bExek\.(\s+[ivxlcdm]{1,8}\.\s+\d)`)

func RepairMistypedCites(s string) string {
	if strings.Contains(s, "lsa.") {
		s = lsaCiteRe.ReplaceAllString(s, "Isa.$1")
	}
	if strings.Contains(s, "Dent.") {
		s = dentCiteRe.ReplaceAllString(s, "Deut.$1")
	}
	if strings.Contains(s, "1.") && strings.Contains(s, "Reg.") {
		s = dottedFirstRegRe.ReplaceAllString(s, "1 Kings$1")
	}
	if strings.Contains(s, "Zach.") {
		s = zachCiteRe.ReplaceAllString(s, "Zech.$1")
	}
	if strings.Contains(s, "Pasl.") {
		s = paslCiteRe.ReplaceAllString(s, "Psal.$1")
	}
	if strings.Contains(s, "Exek.") {
		s = exekCiteRe.ReplaceAllString(s, "Ezek.$1")
	}
	return s
}

func linkRomanChapterCites(content string) string {
	content = RepairMistypedCites(content)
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
		if len(content[m[4]:m[5]]) == 1 && !strings.Contains(content[m[5]:m[6]], ".") {
			continue
		}
		if !romanBookName(bookText) || chapter < 1 {
			continue
		}
		before := content[max(0, m[0]-80):m[0]]
		if classicalRomanContext(before) {
			continue
		}
		ref, ok := looseVerseRef(bookText, chapter, verse, end, false, false)
		if !ok {
			ref, ok = judgesFromJud(content, m[0], bookText, chapter, verse)
		}
		if ok && ref.Book == 65 && judClassicalContext(content, m[0]) {
			continue
		}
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
	key := strings.ToLower(letters)
	if looseEnglishAbbrev[key] {
		return false
	}
	if len(letters) >= 3 {
		return true
	}
	// Ps. ii. 8 and Mk v. 9. Ordinary words and Ec iv (an eclogue) stay text.
	switch key {
	case "ps", "mt", "mk", "lk", "jn", "ex":
		return true
	}
	return false
}

func classicalRomanContext(before string) bool {
	if romanDeRe.MatchString(before) {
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

// epistleJeremiahRe matches Ep. Jer 66 and Ep. Jerem. 70.
// The letter is one chapter. The New Revised Standard Version has 73 verses.
var epistleJeremiahRe = regexp.MustCompile(`(?i)\b(Ep\.?\s+Jer(?:em)?\.?)\s+(\d{1,3})`)

// oneChapterCiteRe matches "Jude 14", "Philemon 10", and "2 John 7".
var oneChapterCiteRe = regexp.MustCompile(`(?i)\b((?:(?:[1-3]|III|II|IV|I)\s*)?[A-Za-z]{2,22})(?:\.\s*|\s+)(\d{1,3})(?:\s*[-–]\s*(\d{1,3}))?`)

// songOfThreeRe matches a verse of the Song of the Three, Bel and the Dragon,
// or the Prayer of Azariah. Each of those is one chapter. "Song of Three Child. 26",
// "Song of the Three Children 32", and "Bel and the Dragon, verse 36" are those books.
// A title with no verse number stays text. The New Revised Standard Version gives
// the Song 68 verses, and Bel and the Dragon has 42.
var songOfThreeRe = regexp.MustCompile(`(?i)\b(Song of (?:the )?Three(?:\s+Holy)?(?:\s+Child(?:ren)?)?|Bel and the Dragon|Prayer of Azar(?:iah|ias)?)\.?(?:,|\s+etc\.?)?\s*(?:(?:verses?|vv\.?|ver\.)\s+)?(\d{1,3})(?:\s*:\s*(\d{1,3}))?(?:\s*[-–]\s*(\d{1,3}))?`)

func linkEpistleJeremiah(content string) string {
	if !strings.Contains(strings.ToLower(content), "jer") {
		return content
	}
	matches := epistleJeremiahRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[0]) || verseFollows(content, m[1]) {
			continue
		}
		verse, _ := strconv.Atoi(content[m[4]:m[5]])
		if verse < 1 || verse > 73 {
			continue
		}
		buf.WriteString(content[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(79,1,%d)">%s</ref>`, verse, content[m[0]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

// baruchSixRe matches "Baruch 6:27" and "Bar. 6:40". Baruch has five chapters.
// Chapter 6 is the Epistle of Jeremiah, one chapter of 73 verses.
var baruchSixRe = regexp.MustCompile(`(?i)(^|[^A-Za-z0-9>])((?:Baruch|Bar)\.?\s+6:(\d{1,3}))`)

func linkBaruchSix(content string) string {
	if !strings.Contains(strings.ToLower(content), "bar") {
		return content
	}
	matches := baruchSixRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[4]) || numberedCanonBefore(content, m[2]) {
			continue
		}
		verse, _ := strconv.Atoi(content[m[6]:m[7]])
		if verse < 1 || verse > 73 {
			continue
		}
		buf.WriteString(content[last:m[4]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(79,1,%d)">%s</ref>`, verse, content[m[4]:m[5]])
		last = m[5]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func numberedCanonBefore(s string, at int) bool {
	if at <= 0 {
		return false
	}
	j := at - 1
	for j >= 0 && (s[j] == ' ' || s[j] == '\t') {
		j--
	}
	end := j + 1
	for j >= 0 {
		c := s[j]
		if (c >= '0' && c <= '9') || c == 'I' || c == 'V' || c == 'X' || c == 'i' || c == 'v' || c == 'x' {
			j--
			continue
		}
		break
	}
	word := s[j+1 : end]
	if word == "" {
		return false
	}
	if word[0] >= '0' && word[0] <= '9' {
		return true
	}
	switch strings.ToLower(word) {
	case "i", "ii", "iii", "iv":
		return true
	}
	return false
}

// maccLateRe matches "Macc. 18:8". Chapters 17 and 18 are only in 4 Maccabees.
// "Macc. 4:16" stays text, because that chapter is in more than one of the books.
var maccLateRe = regexp.MustCompile(`(?i)(^|[^0-9A-Za-z>])(Macc\.\s+(1[78]):(\d{1,3}))`)

func linkMaccabeesLate(content string) string {
	if !strings.Contains(strings.ToLower(content), "macc") {
		return content
	}
	matches := maccLateRe.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[4]) || numberedCanonBefore(content, m[2]) {
			continue
		}
		chapter, _ := strconv.Atoi(content[m[6]:m[7]])
		verse, _ := strconv.Atoi(content[m[8]:m[9]])
		if verse < 1 || verse > 24 {
			continue
		}
		buf.WriteString(content[last:m[4]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(84,%d,%d)">%s</ref>`, chapter, verse, content[m[4]:m[5]])
		last = m[5]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func linkOneChapterVerses(content string) string {
	content = linkBaruchSix(content)
	content = linkMaccabeesLate(content)
	content = linkEpistleJeremiah(content)
	content = linkSongOfThree(content)
	content = linkSusannaAndManasseh(content)
	var buf strings.Builder
	last := 0
	pos := 0
	for pos < len(content) {
		m := oneChapterCiteRe.FindStringSubmatchIndex(content[pos:])
		if m == nil {
			break
		}
		start, end := pos+m[0], pos+m[1]
		if insideMarkup(content, start) || followedByVerseMark(content, end) {
			pos = end
			continue
		}
		book, rest := matchLeadingBook(arabicBook(content[pos+m[2] : pos+m[3]]))
		verse, _ := strconv.Atoi(content[pos+m[4] : pos+m[5]])
		endVerse := 0
		if len(m) > 7 && m[6] >= 0 {
			endVerse, _ = strconv.Atoi(content[pos+m[6] : pos+m[7]])
		}
		ref, ok := VerseRef{}, false
		if book != 0 && strings.TrimSpace(rest) == "" {
			ref, ok = singleChapterVerse(book, verse, endVerse)
		}
		if !ok {
			// "See 2 Jn. 7" first looks like the word See plus a number.
			pos = start + 1
			continue
		}
		buf.WriteString(content[last:start])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,%d,%d)">%s</ref>`, ref.Book, ref.Chapter, ref.Verse, content[start:end])
		last = end
		pos = end
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

func linkSongOfThree(content string) string {
	low := strings.ToLower(content)
	if !strings.Contains(low, "three") && !strings.Contains(low, "dragon") && !strings.Contains(low, "azar") {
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
		name := strings.ToLower(content[m[2]:m[3]])
		book := 73
		limit := 42
		if strings.Contains(name, "three") || strings.Contains(name, "azar") {
			book = 72
			limit = 68
		}
		n1, _ := strconv.Atoi(content[m[4]:m[5]])
		chapter, verse := 1, n1
		if m[6] >= 0 {
			chapter = n1
			verse, _ = strconv.Atoi(content[m[6]:m[7]])
		}
		if chapter != 1 || verse < 1 || verse > limit {
			continue
		}
		if m[8] >= 0 {
			end, _ := strconv.Atoi(content[m[8]:m[9]])
			if end <= verse || end > limit {
				continue
			}
		}
		buf.WriteString(content[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,1,%d)">%s</ref>`, book, verse, content[m[0]:m[1]])
		last = m[1]
	}
	if last == 0 {
		return content
	}
	buf.WriteString(content[last:])
	return buf.String()
}

// susannaVerseRe matches "Hist. Susanna, verse 42" and "Story of Susanna, verses 55".
// Susanna is one chapter of 64 verses. A title with no verse number stays text.
var susannaVerseRe = regexp.MustCompile(`(?i)\b((?:(?:Hist(?:ory)?|Story)\.?\s+of\s+|Hist\.?\s+)?Susannah?),?\s+(?:verses?|vv\.?|ver\.)\s+(\d{1,3})(?:\s*[-–]\s*(\d{1,3}))?`)

// manassesVerseRe matches "Prayer of Manasses 6" and "Or. Man. 4".
// That prayer is one chapter of 15 verses. "Prayer of Manasseh 1:7" uses the verse after the colon.
var manassesVerseRe = regexp.MustCompile(`(?i)\b(Prayer of Manass(?:es|eh)|Or\. Man\.)\.?,?\s+(\d{1,3})(?:\s*:\s*(\d{1,3}))?`)

func linkSusannaAndManasseh(content string) string {
	low := strings.ToLower(content)
	if strings.Contains(low, "susan") {
		content = linkCappedVerse(content, susannaVerseRe, 75, 64, false)
	}
	if strings.Contains(low, "manass") || strings.Contains(low, "or. man") {
		content = linkCappedVerse(content, manassesVerseRe, 85, 15, true)
	}
	return content
}

func linkCappedVerse(content string, re *regexp.Regexp, book, limit int, colonForm bool) string {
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
		n1, _ := strconv.Atoi(content[m[4]:m[5]])
		verse := n1
		if m[6] >= 0 {
			n2, _ := strconv.Atoi(content[m[6]:m[7]])
			if colonForm {
				if n1 != 1 {
					continue
				}
				verse = n2
			} else if n2 <= verse || n2 > limit {
				continue
			}
		}
		if verse < 1 || verse > limit {
			continue
		}
		buf.WriteString(content[last:m[0]])
		fmt.Fprintf(&buf, `<ref onclick="bcv(%d,1,%d)">%s</ref>`, book, verse, content[m[0]:m[1]])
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

// nextCiteFollows reports a book name after a dash-number, as in 5:14-2 Jn. 5.
func nextCiteFollows(content string, at int) bool {
	for at < len(content) && (content[at] == ' ' || content[at] == '\t') {
		at++
	}
	end := at
	for end < len(content) && ((content[end] >= 'A' && content[end] <= 'Z') || (content[end] >= 'a' && content[end] <= 'z')) {
		end++
	}
	if end == at {
		return false
	}
	word := content[at:end]
	book, rest := matchLeadingBook(word)
	if book > 0 && strings.TrimSpace(rest) == "" {
		return true
	}
	switch strings.ToLower(word) {
	case "cor", "corinthians", "pet", "peter", "tim", "timothy", "thess", "thessalonians", "sam", "samuel", "chr", "chron", "chronicles", "kgs", "macc", "mac", "maccabees":
		return true
	}
	return false
}

// trimRangeTail drops the dash and the next book number from a match.
func trimRangeTail(content string, start, number int) int {
	cut := number
	for cut > start {
		prev := content[cut-1]
		if prev == '-' || prev == ' ' || prev == '\t' || prev == '\n' {
			cut--
			continue
		}
		if cut >= start+3 {
			dash := content[cut-3 : cut]
			if dash == "–" || dash == "—" {
				cut -= 3
				continue
			}
		}
		break
	}
	return cut
}

// crossBookCut drops a dash-number that begins the next book, as in
// 1 Kings 16:29-2 Kings 10. A forward range such as Romans 8:1-2 stays whole.
func crossBookCut(text string, start, end, verse int) int {
	if end <= start || end > len(text) {
		return end
	}
	match := text[start:end]
	for _, dash := range []string{"—", "–", "-"} {
		i := strings.LastIndex(match, dash)
		if i < 0 {
			continue
		}
		tail := strings.TrimSpace(match[i+len(dash):])
		if tail == "" || strings.ContainsAny(tail, ":.") {
			continue
		}
		n, err := strconv.Atoi(tail)
		if err != nil || n < 1 || !nextCiteFollows(text, end) {
			continue
		}
		cut := start + i
		for cut > start && (text[cut-1] == ' ' || text[cut-1] == '\t') {
			cut--
		}
		return cut
	}
	return end
}

func linkLooseMatches(content string, re *regexp.Regexp, rejectWord bool, hebrewPsalms bool) string {
	matches := re.FindAllStringSubmatchIndex(content, -1)
	if len(matches) == 0 {
		return content
	}
	var buf strings.Builder
	last := 0
	shrunk := false
	for _, m := range matches {
		if m[0] < last || insideMarkup(content, m[0]) {
			continue
		}
		end := 0
		// Jer. 2:1-3:5 runs into the next chapter. The number after the dash is not a verse.
		if len(m) > 11 && m[10] >= 0 {
			end = 0
		} else if len(m) > 9 && m[8] >= 0 {
			end, _ = strconv.Atoi(content[m[8]:m[9]])
		}
		chapter, _ := strconv.Atoi(content[m[4]:m[5]])
		verse, _ := strconv.Atoi(content[m[6]:m[7]])
		ref, ok := looseVerseRef(content[m[2]:m[3]], chapter, verse, end, rejectWord, hebrewPsalms)
		if !ok {
			ref, ok = judgesFromJud(content, m[0], content[m[2]:m[3]], chapter, verse)
		}
		if end > 0 && m[8] >= 0 && nextCiteFollows(content, m[9]) {
			// 1 Chr. 10:1-2 Chr. 36 is two citations. The 2 begins the next book.
			if ref, ok = looseVerseRef(content[m[2]:m[3]], chapter, verse, 0, rejectWord, hebrewPsalms); ok {
				m[1] = trimRangeTail(content, m[0], m[8])
				shrunk = true
			}
		}
		if !ok || (ref.Book == 65 && judClassicalContext(content, m[0])) || (ref.Book == 70 && apocBaruchContext(content, m[0])) {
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
	if shrunk {
		return linkLooseMatches(buf.String(), re, rejectWord, hebrewPsalms)
	}
	return buf.String()
}

func judgesPlainRef(content string, at int, match string) (VerseRef, bool) {
	name, rest, ok := strings.Cut(strings.TrimSpace(match), " ")
	if !ok {
		return VerseRef{}, false
	}
	chapterText, verseText, ok := strings.Cut(rest, ":")
	if !ok {
		return VerseRef{}, false
	}
	if i := strings.IndexAny(verseText, "-–—"); i >= 0 {
		verseText = verseText[:i]
	}
	chapter, err1 := strconv.Atoi(strings.TrimSpace(chapterText))
	verse, err2 := strconv.Atoi(strings.TrimSpace(verseText))
	if err1 != nil || err2 != nil {
		return VerseRef{}, false
	}
	return judgesFromJud(content, at, name, chapter, verse)
}

func judgesFromJud(content string, at int, bookText string, chapter, verse int) (VerseRef, bool) {
	name := strings.TrimRight(strings.TrimSpace(bookText), ".")
	if !strings.EqualFold(name, "Jud") || chapter < 2 || judClassicalContext(content, at) {
		return VerseRef{}, false
	}
	return looseVerseRef("Judg", chapter, verse, 0, false, false)
}

func judClassicalContext(content string, at int) bool {
	from := at - 48
	if from < 0 {
		from = 0
	}
	pre := strings.ToLower(content[from:at])
	return strings.Contains(pre, "test") || strings.Contains(pre, "patr") || strings.Contains(pre, "judith") || strings.Contains(pre, "bell")
}

func apocBaruchContext(content string, at int) bool {
	from := at - 16
	if from < 0 {
		from = 0
	}
	return strings.Contains(strings.ToLower(content[from:at]), "apoc")
}

func looseVerseRef(bookText string, chapter, verse, end int, rejectWord bool, hebrewPsalms bool) (VerseRef, bool) {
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
		if book == 0 {
			if next, ok := esdrasApocalypse(bookText, chapter, verse); ok {
				return apocalypseVerse(next, chapter, verse, end), true
			}
		}
		return VerseRef{}, false
	}
	book = sirachAbbrev(bookText, book, chapter)
	book = ezraAbbrev(bookText, book, chapter)
	book = pairAbbrev(bookText, book, chapter)
	book = regBeyondSamuel(bookText, book, chapter, verse)
	if book == 0 || TextlessBook(book) {
		return VerseRef{}, false
	}
	chapter = joelChapter(book, chapter)
	chapters := GetChaptersCount(book)
	if chapter < 1 || (chapters > 0 && chapter > chapters) {
		if next, ok := esdrasApocalypse(bookText, chapter, verse); ok {
			return apocalypseVerse(next, chapter, verse, end), true
		}
		return VerseRef{}, false
	}
	limit := GetVersesCount(book, chapter)
	if limit <= 0 {
		limit = 176
	}
	if hebrewPsalms && verse > limit {
		if mapped, ok := mapHebrewPsalmVerse(book, chapter, verse); ok {
			verse = mapped
		}
	}
	if hebrewPsalms && end > limit {
		if mapped, ok := mapHebrewPsalmVerse(book, chapter, end); ok {
			end = mapped
		}
	}
	if book == 19 && !hebrewPsalms && verse > limit && !hebrewPsalmCouldExplain(chapter, verse) {
		if ch, vs, ok := lxxPsalm(chapter, verse); ok {
			src := chapter
			chapter, verse = ch, vs
			limit = GetVersesCount(book, chapter)
			if end > 0 {
				if _, vs2, ok2 := lxxPsalm(src, end); ok2 {
					end = vs2
				}
			}
		}
	}
	if book == 24 && verse > limit {
		if ch, vs, ok := lxxJeremiah(chapter, verse); ok {
			src := chapter
			chapter, verse = ch, vs
			limit = GetVersesCount(book, chapter)
			if end > 0 {
				if _, vs2, ok2 := lxxJeremiah(src, end); ok2 {
					end = vs2
				}
			}
		}
	}
	if verse > limit {
		if ch, vs, ok := hebrewBridge(book, chapter, verse); ok {
			chapter, verse = ch, vs
			limit = GetVersesCount(book, chapter)
		}
	}
	if verse > limit {
		if next := esdrasBeyondEzra(bookText, book, chapter, verse); next != book {
			book = next
			limit = GetVersesCount(book, chapter)
			if limit <= 0 {
				limit = 176
			}
		}
	}
	if verse < 1 || verse > limit {
		return VerseRef{}, false
	}
	ref := VerseRef{Book: book, Chapter: chapter, Verse: verse}
	if end > verse && end <= limit {
		ref.EndVerse = end
		ref.EndChapter = chapter
	} else if end > limit {
		// 2Sa. 12:23-40 names a real verse and then runs past the chapter.
		// The full name 2 Samuel 12:23-40 already opens verse 23.
	} else if end == chapter+1 && end <= GetChaptersCount(book) {
		// 王下6:24-7 names the next chapter, not verse 7.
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
	if open <= strings.LastIndex(lower, "</"+name) {
		return false
	}
	// A bare <ref> is not a link. An unclosed one used to leave the rest of the note unlinked.
	gt := strings.IndexByte(s[open:], '>')
	if gt < 0 {
		return false
	}
	tag := strings.ToLower(s[open : open+gt])
	switch name {
	case "ref":
		return strings.Contains(tag, "onclick")
	case "a":
		return strings.Contains(tag, "href") || strings.Contains(tag, "onclick")
	}
	return true
}
