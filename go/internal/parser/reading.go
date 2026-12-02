package parser

import "strings"

// ReadingPassage is one passage in a day of the Bible reading plan.
type ReadingPassage struct {
	Ref         string `json:"ref"`
	B           int    `json:"b"`
	C           int    `json:"c"`
	V           int    `json:"v"`
	ChapterOnly bool   `json:"chapter_only"`
}

// ParseReadingLine splits a plan line such as "Genesis 1, Genesis 2:1-17" into passages.
// Book names in the source line are English. The returned label uses lang.
func ParseReadingLine(line, lang string) []ReadingPassage {
	eng := NewVerseParser("eng")
	ui := NewVerseParser(lang)
	var out []ReadingPassage
	for _, segment := range strings.Split(line, ",") {
		seg := strings.TrimSpace(segment)
		if seg == "" {
			continue
		}
		refs := eng.ExtractAllReferences(seg, false)
		if len(refs) == 0 {
			out = append(out, ReadingPassage{Ref: seg, B: 1, C: 1, V: 1})
			continue
		}
		r := refs[0]
		v := r.Verse
		if v <= 0 {
			v = 1
		}
		chapterOnly := !strings.Contains(seg, ":") && !strings.Contains(seg, "：")
		out = append(out, ReadingPassage{
			Ref:         formatReadingRef(ui, r, v, chapterOnly),
			B:           r.Book,
			C:           r.Chapter,
			V:           v,
			ChapterOnly: chapterOnly,
		})
	}
	if out == nil {
		out = []ReadingPassage{}
	}
	return out
}

func formatReadingRef(p *VerseParser, r VerseRef, verse int, chapterOnly bool) string {
	name := GetBookName(r.Book, p.Language, true)
	if chapterOnly {
		return name + " " + itoa(r.Chapter)
	}
	if r.EndVerse > 0 && (r.EndChapter == 0 || r.EndChapter == r.Chapter) && r.EndVerse != verse {
		return name + " " + itoa(r.Chapter) + ":" + itoa(verse) + "-" + itoa(r.EndVerse)
	}
	if r.EndChapter > r.Chapter && r.EndVerse > 0 {
		return name + " " + itoa(r.Chapter) + ":" + itoa(verse) + "-" + itoa(r.EndChapter) + ":" + itoa(r.EndVerse)
	}
	return name + " " + itoa(r.Chapter) + ":" + itoa(verse)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
