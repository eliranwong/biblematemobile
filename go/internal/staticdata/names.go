package staticdata

import (
	"regexp"
	"sort"
	"strings"
)

// BibleName is one entry from the Bible names list. The leading
// "<b>Name</b> - " label is removed so the meaning can stand beside the name.
type BibleName struct {
	Name    string `json:"name"`
	Meaning string `json:"meaning"`
}

var namePrefixRe = regexp.MustCompile(`(?i)^<b>.*?</b>\s*-\s*`)
var nameTermRe = regexp.MustCompile(`(?i)<Term>(.*?)</Term>`)

// ListBibleNames returns every name in alphabetical order.
func ListBibleNames() []BibleName {
	src := Get().BibleNames
	out := make([]BibleName, 0, len(src))
	for name, meaning := range src {
		meaning = namePrefixRe.ReplaceAllString(meaning, "")
		meaning = nameTermRe.ReplaceAllString(meaning, "$1")
		out = append(out, BibleName{
			Name:    name,
			Meaning: strings.TrimSpace(meaning),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}
