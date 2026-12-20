package deeplink

import (
	"net/url"
	"strconv"
	"strings"
)

// Link is a biblemate:// or web-style query that opens a passage and a tool.
// Field names follow the web app: bb, bc, bv, bbt, tb, tc, tv, tbt, tool, tq, l, lang, d, s, fs, pc, sc, nc.
type Link struct {
	Bible          string `json:"bible"`
	B              int    `json:"b"`
	C              int    `json:"c"`
	V              int    `json:"v"`
	HasPassage     bool   `json:"hasPassage"`
	Tool           string `json:"tool"`
	ToolBible      string `json:"toolBible"`
	TB             int    `json:"tb"`
	TC             int    `json:"tc"`
	TV             int    `json:"tv"`
	HasToolPassage bool   `json:"hasToolPassage"`
	Query          string `json:"query"`
	Layout         int    `json:"layout"`
	Lang           string `json:"lang"`
	SetDark        bool   `json:"setDark"`
	Dark           bool   `json:"dark"`
	SetSync        bool   `json:"setSync"`
	Sync           bool   `json:"sync"`
	FontSize       int    `json:"fontSize"`
	PrimaryColor   string `json:"primaryColor"`
	SecondaryColor string `json:"secondaryColor"`
	NegativeColor  string `json:"negativeColor"`
}

// LooksLike reports whether an argument might be a BibleMate link.
func LooksLike(raw string) bool {
	s := strings.ToLower(strings.TrimSpace(raw))
	return strings.HasPrefix(s, "biblemate:") || strings.Contains(s, "bb=") || strings.Contains(s, "tool=") || strings.Contains(s, "bbt=")
}

// Parse reads a biblemate:// URL or a bare query string.
// It returns false when the text has none of the recognized fields.
func Parse(raw string) (Link, bool) {
	values := queryValues(raw)
	if len(values) == 0 {
		return Link{}, false
	}
	var link Link
	if bible := first(values, "bbt"); bible != "" {
		link.Bible = bible
		link.HasPassage = true
	}
	_, hasB := values["bb"]
	_, hasC := values["bc"]
	_, hasV := values["bv"]
	if b, ok := atoi(first(values, "bb")); ok {
		link.B = b
		link.HasPassage = true
	}
	if c, ok := atoi(first(values, "bc")); ok {
		link.C = c
		link.HasPassage = true
	}
	if v, ok := atoi(first(values, "bv")); ok {
		link.V = v
		link.HasPassage = true
	}
	if link.HasPassage {
		// A missing book is Genesis. A missing chapter or verse is 1.
		// Chapter 0 is the Septuagint preface. Verse 0 is an inscription.
		if !hasB || link.B <= 0 {
			link.B = 1
		}
		if !hasC || link.C < 0 {
			link.C = 1
		}
		if !hasV || link.V < 0 {
			link.V = 1
		}
	}
	if toolBible := first(values, "tbt"); toolBible != "" {
		link.ToolBible = toolBible
		link.HasToolPassage = true
	}
	_, hasTB := values["tb"]
	_, hasTC := values["tc"]
	_, hasTV := values["tv"]
	if b, ok := atoi(first(values, "tb")); ok {
		link.TB = b
		link.HasToolPassage = true
	}
	if c, ok := atoi(first(values, "tc")); ok {
		link.TC = c
		link.HasToolPassage = true
	}
	if v, ok := atoi(first(values, "tv")); ok {
		link.TV = v
		link.HasToolPassage = true
	}
	if link.HasToolPassage {
		if !hasTB || link.TB <= 0 {
			if link.B > 0 {
				link.TB = link.B
			} else {
				link.TB = 1
			}
		}
		if !hasTC || link.TC < 0 {
			if hasC {
				link.TC = link.C
			} else {
				link.TC = 1
			}
		}
		if !hasTV || link.TV < 0 {
			if hasV {
				link.TV = link.V
			} else {
				link.TV = 1
			}
		}
	}
	if tool := ToolTitle(first(values, "tool")); tool != "" {
		link.Tool = tool
	}
	link.Query = first(values, "tq")
	if layout, ok := atoi(first(values, "l")); ok && layout >= 1 && layout <= 3 {
		link.Layout = layout
	}
	switch strings.ToLower(first(values, "lang")) {
	case "eng", "tc", "sc":
		link.Lang = strings.ToLower(first(values, "lang"))
	}
	if dark, ok := parseBool(first(values, "d")); ok {
		link.SetDark = true
		link.Dark = dark
	}
	if sync, ok := parseBool(first(values, "s")); ok {
		link.SetSync = true
		link.Sync = sync
	}
	if fs, ok := atoi(first(values, "fs")); ok && fs >= 50 && fs <= 200 {
		link.FontSize = fs
	}
	link.PrimaryColor = colorHex(first(values, "pc"))
	link.SecondaryColor = colorHex(first(values, "sc"))
	link.NegativeColor = colorHex(first(values, "nc"))
	if !link.HasPassage && link.Tool == "" && link.Query == "" && link.Layout == 0 && link.Lang == "" && !link.SetDark && !link.SetSync && link.FontSize == 0 && link.PrimaryColor == "" && link.SecondaryColor == "" && link.NegativeColor == "" {
		return Link{}, false
	}
	return link, true
}

// ToolTitle maps a web tool name onto a desktop tab title.
func ToolTitle(raw string) string {
	key := strings.ToLower(strings.TrimSpace(raw))
	key = strings.ReplaceAll(key, "_", "")
	key = strings.ReplaceAll(key, "-", "")
	key = strings.ReplaceAll(key, " ", "")
	if key == "" {
		return ""
	}
	known := map[string]string{
		"bible":           "Bible",
		"orb":             "AHGB",
		"ahgb":            "AHGB",
		"oib":             "AHGB-Int",
		"ohgbi":           "AHGB-Int",
		"ahgbint":         "AHGB-Int",
		"opb":             "AHGB-Par",
		"ahgbpar":         "AHGB-Par",
		"odb":             "AHGB-Dis",
		"ahgbdis":         "AHGB-Dis",
		"olb":             "AHGB-Lin",
		"ahgblin":         "AHGB-Lin",
		"commentary":      "Commentary",
		"morphology":      "Morphology",
		"xrefs":           "Xrefs",
		"crossreference":  "Xrefs",
		"crossreferences": "Xrefs",
		"treasury":        "Treasury",
		"tske":            "Treasury",
		"verses":          "Verses",
		"search":          "Verses",
		"audio":           "Audio",
		"podcast":         "Podcast",
		"notes":           "Notes",
		"notepad":         "Notepad",
		"maps":            "Maps",
		"map":             "Maps",
		"chronology":      "Chronology",
		"timelines":       "Timelines",
		"timeline":        "Timelines",
		"reading":         "ReadingPlan",
		"readingplan":     "ReadingPlan",
		"indexes":         "Indexes",
		"verseindexes":    "Indexes",
		"books":           "Books",
		"summary":         "Summary",
		"analysis":        "Analysis",
		"promises":        "Promises",
		"parallels":       "Parallels",
		"characters":      "Characters",
		"relationships":   "Relationships",
		"locations":       "Locations",
		"names":           "Names",
		"dictionaries":    "Dictionaries",
		"encyclopedias":   "Encyclopedias",
		"lexicons":        "Lexicons",
		"lexicon":         "Lexicons",
		"topics":          "Topics",
		"comparechapter":  "CompareChapter",
		"multitool":       "MultiTool",
		"parousia":        "Parousia",
		"agents":          "Agents",
		"workspace":       "Agents",
		"studio":          "Agents",
		"bookindex":       "BookIndex",
		"bookindexes":     "BookIndex",
		"chapterindex":    "ChapterIndex",
		"chapterindexes":  "ChapterIndex",
		"parousiazh":      "Parousia",
		"chat":            "Agents",
		"partner":         "Agents",
		"agent":           "Agents",
	}
	if title, ok := known[key]; ok {
		return title
	}
	return ""
}

func queryValues(raw string) url.Values {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	if i := strings.Index(raw, "?"); i >= 0 {
		values, err := url.ParseQuery(raw[i+1:])
		if err != nil {
			return nil
		}
		return values
	}
	lower := strings.ToLower(raw)
	rest := raw
	if strings.HasPrefix(lower, "biblemate://") {
		rest = raw[len("biblemate://"):]
	} else if strings.HasPrefix(lower, "biblemate:") {
		rest = raw[len("biblemate:"):]
	}
	rest = strings.TrimPrefix(rest, "/")
	if !strings.Contains(rest, "=") {
		return nil
	}
	values, err := url.ParseQuery(rest)
	if err != nil {
		return nil
	}
	return values
}

func first(values url.Values, key string) string {
	return strings.TrimSpace(values.Get(key))
}

func atoi(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return n, true
}

func parseBool(s string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "on":
		return true, true
	case "0", "false", "no", "off":
		return false, true
	default:
		return false, false
	}
}

func colorHex(s string) string {
	s = strings.TrimSpace(s)
	if len(s) == 7 && s[0] == '#' {
		for _, r := range s[1:] {
			if (r < '0' || r > '9') && (r < 'a' || r > 'f') && (r < 'A' || r > 'F') {
				return ""
			}
		}
		return s
	}
	return ""
}
