package parser

import (
	"fmt"
	"strings"
	"testing"

	"BibleMateMobile/internal/staticdata"
)

func TestChronologyReferences(t *testing.T) {
	if CitesVerse("Birth of Saul") || CitesVerse("Nisan") || CitesVerse("March 15") || CitesVerse("Mar 16") || CitesVerse("Ant. 14.158") || CitesVerse("Josephus, Ant. 14.389; War 1.344") || CitesVerse("") {
		t.Fatal("a name, a month, or a Josephus note was treated as a verse")
	}
	if !CitesVerse("1 Sam 11") || !CitesVerse("1 Mac 4:52") || !CitesVerse("cf. Rom 15:24, 28") || !CitesVerse("1 Sam 4:15; Josephus Ant 6:294") || !CitesVerse("15 Kislev; 1 Macc 1:54") {
		t.Fatal("a chronology note that cites a verse was not linked")
	}
	mixed := NewVerseParser("eng").ExtractAllReferences("1 Sam 4:15; Josephus Ant 6:294", false)
	if len(mixed) != 1 || mixed[0].Book != 9 || mixed[0].Chapter != 4 || mixed[0].Verse != 15 {
		t.Fatalf("Josephus tail = %+v", mixed)
	}
	kislev := NewVerseParser("eng").ExtractAllReferences("15 Kislev; 1 Macc 1:54", false)
	if len(kislev) != 1 || kislev[0].Book != 81 || kislev[0].Chapter != 1 || kislev[0].Verse != 54 {
		t.Fatalf("Kislev prefix = %+v", kislev)
	}
	p := NewVerseParser("eng")
	one := func(text string, b, c, v int) {
		t.Helper()
		refs := p.ExtractAllReferences(text, false)
		if len(refs) != 1 || refs[0].Book != b || refs[0].Chapter != c || refs[0].Verse != v {
			t.Fatalf("%s = %+v", text, refs)
		}
	}
	one("Gen 30: 19-20", 1, 30, 19)
	if got := p.ExtractAllReferences("Gen 30: 19-20", false); len(got) != 1 || got[0].EndVerse != 20 {
		t.Fatalf("range = %+v", got)
	}
	one("Acts 12: 25", 44, 12, 25)
	zechariah := p.ExtractAllReferences("2 Chr 24:2022", false)
	if len(zechariah) != 1 || zechariah[0].Book != 14 || zechariah[0].Chapter != 24 || zechariah[0].Verse != 20 || zechariah[0].EndVerse != 22 {
		t.Fatalf("zechariah = %+v", zechariah)
	}
	if !CitesVerse("2 Chr 24:2022") {
		t.Fatal("the Zechariah chronology note was not linked")
	}
	psalm := p.ExtractAllReferences("Psa 119:100", false)
	if len(psalm) != 1 || psalm[0].Chapter != 119 || psalm[0].Verse != 100 || psalm[0].EndVerse != 0 {
		t.Fatalf("psalm 119 = %+v", psalm)
	}
	one("Isaiah 6", 23, 6, 1)
	one("1 Sam 11", 9, 11, 1)
	one("Mark 16", 41, 16, 1)
	one("Jude 14", 65, 1, 14)
	one("Philemon 10", 57, 1, 10)
	one("2 John 7", 63, 1, 7)
	one("Obadiah 17", 31, 1, 17)
	one("John 3", 43, 3, 1)
	one("I Cor. 15:3", 46, 15, 3)
	one("II Cor. 2:12", 47, 2, 12)
	one("I Kings 1:52", 11, 1, 52)
	one("I Thess. 1:8", 52, 1, 8)
	one("III John 4", 64, 1, 4)
	jude := p.ExtractAllReferences("Jude 14-15", false)
	if len(jude) != 1 || jude[0].Book != 65 || jude[0].Chapter != 1 || jude[0].Verse != 14 || jude[0].EndVerse != 15 {
		t.Fatalf("jude range = %+v", jude)
	}
	if len(p.ExtractAllReferences("Jude 30", false)) != 0 {
		t.Fatal("Jude 30 is past the last verse")
	}
	if len(p.ExtractAllReferences("Mar 16", false)) != 0 {
		t.Fatal("Mar 16 is March 16, not Mark")
	}
	parallel := p.ExtractAllReferences("2 Sam 6 || 1 Chr 13; 16", false)
	if len(parallel) != 3 || parallel[0].Book != 10 || parallel[0].Chapter != 6 || parallel[1].Book != 13 || parallel[1].Chapter != 13 || parallel[2].Book != 13 || parallel[2].Chapter != 16 {
		t.Fatalf("parallel = %+v", parallel)
	}
	span := p.ExtractAllReferences("Esth 3-9", false)
	if len(span) != 1 || span[0].Book != 17 || span[0].Chapter != 3 || span[0].EndChapter != 9 {
		t.Fatalf("esther = %+v", span)
	}
	ezek := p.ExtractAllReferences("Ezek 1 —5", false)
	if len(ezek) != 1 || ezek[0].Book != 26 || ezek[0].Chapter != 1 || ezek[0].EndChapter != 5 {
		t.Fatalf("ezekiel = %+v", ezek)
	}
	acts := p.ExtractAllReferences("Acts 3:1 --4:31", false)
	if len(acts) != 1 || acts[0].Book != 44 || acts[0].Chapter != 3 || acts[0].Verse != 1 || acts[0].EndChapter != 4 || acts[0].EndVerse != 31 {
		t.Fatalf("acts range = %+v", acts)
	}
	through := p.ExtractAllReferences("Ezek 32:1 --39:29", false)
	if len(through) != 1 || through[0].Book != 26 || through[0].Chapter != 32 || through[0].Verse != 1 || through[0].EndChapter != 39 || through[0].EndVerse != 29 {
		t.Fatalf("ezekiel through = %+v", through)
	}
	isaiah := p.ExtractAllReferences("2 Chr 29:3 / Isaiah 14:28-32", false)
	if len(isaiah) != 2 || isaiah[0].Book != 14 || isaiah[0].Chapter != 29 || isaiah[0].Verse != 3 || isaiah[1].Book != 23 || isaiah[1].Chapter != 14 || isaiah[1].Verse != 28 || isaiah[1].EndVerse != 32 {
		t.Fatalf("slash = %+v", isaiah)
	}
	fall := p.ExtractAllReferences("2 Kgs 25:8; Jer 39:2; 52:5, 12 / Ezek 26 --28; 30:20--31:18; Jer 44", false)
	want := []VerseRef{
		{Book: 12, Chapter: 25, Verse: 8},
		{Book: 24, Chapter: 39, Verse: 2},
		{Book: 24, Chapter: 52, Verse: 5},
		{Book: 24, Chapter: 52, Verse: 12},
		{Book: 26, Chapter: 26, Verse: 1, EndChapter: 28},
		{Book: 26, Chapter: 30, Verse: 20, EndChapter: 31, EndVerse: 18},
		{Book: 24, Chapter: 44, Verse: 1},
	}
	if len(fall) != len(want) {
		t.Fatalf("fall = %+v", fall)
	}
	for i, ref := range want {
		if fall[i] != ref {
			t.Fatalf("fall[%d] = %+v, want %+v", i, fall[i], ref)
		}
	}
	if len(p.ExtractAllReferences("10 Tishri/October 23", false)) != 0 || len(p.ExtractAllReferences("Ezra 4:24 /Haggai/ Zech 1:1-6", false)) != 2 {
		t.Fatalf("haggai slash = %+v", p.ExtractAllReferences("Ezra 4:24 /Haggai/ Zech 1:1-6", false))
	}
	one("25 Kislev; 1 Mac 4:52", 81, 4, 52)
	one("1 Maccabees 4:52", 81, 4, 52)
	rom := p.ExtractAllReferences("cf. Rom 15:24, 28", false)
	if len(rom) != 2 || rom[0].Book != 45 || rom[0].Chapter != 15 || rom[0].Verse != 24 || rom[1].Book != 45 || rom[1].Chapter != 15 || rom[1].Verse != 28 {
		t.Fatalf("spain = %+v", rom)
	}
	for _, plain := range []string{"March 15", "Ant. 14.158", "Josephus, Ant. 15.121", "War 1.344"} {
		if len(p.ExtractAllReferences(plain, false)) != 0 {
			t.Fatalf("%s should stay plain", plain)
		}
	}
}

func TestSpacedBookAbbreviations(t *testing.T) {
	p := NewVerseParser("eng")
	checks := []struct {
		text    string
		b, c, v int
	}{
		{"1 Thess 4:15", 52, 4, 15},
		{"1 Cor 15:23", 46, 15, 23},
		{"2 Pet 3:12", 61, 3, 12},
		{"1 John 2:28", 62, 2, 28},
		{"Rev 20", 66, 20, 1},
		{"Ps 2", 19, 2, 1},
		{"1 Kgs 3:4", 11, 3, 4},
		{"John 3:16", 43, 3, 16},
	}
	for _, check := range checks {
		refs := p.ExtractAllReferences(check.text, false)
		if len(refs) != 1 || refs[0].Book != check.b || refs[0].Chapter != check.c || refs[0].Verse != check.v {
			t.Fatalf("%s = %+v", check.text, refs)
		}
	}
	zh := NewVerseParser("tc").ExtractAllReferences("羅 14:10", false)
	if len(zh) != 1 || zh[0].Book != 45 || zh[0].Chapter != 14 || zh[0].Verse != 10 {
		t.Fatalf("chinese = %+v", zh)
	}
}

func TestParseReadingLineDayOne(t *testing.T) {
	got := ParseReadingLine("Genesis 1, Genesis 2:1-17, Matthew 1:1-25, Psalm 1:1-6", "eng")
	if len(got) != 4 {
		t.Fatalf("passages = %+v", got)
	}
	if !got[0].ChapterOnly || got[0].B != 1 || got[0].C != 1 || got[0].Ref != "Genesis 1" {
		t.Fatalf("first = %+v", got[0])
	}
	if got[1].ChapterOnly || got[1].Ref != "Genesis 2:1-17" || got[1].V != 1 {
		t.Fatalf("second = %+v", got[1])
	}
	if got[2].B != 40 || got[2].Ref != "Matthew 1:1-25" {
		t.Fatalf("matthew = %+v", got[2])
	}
	if got[3].B != 19 || got[3].Ref != "Psalms 1:1-6" {
		t.Fatalf("psalm = %+v", got[3])
	}
	cross := ParseReadingLine("Matthew 5:1-7:29", "eng")
	if len(cross) != 1 || cross[0].Ref != "Matthew 5:1-7:29" || cross[0].B != 40 || cross[0].C != 5 || cross[0].V != 1 {
		t.Fatalf("cross chapter = %+v", cross)
	}
	zh := ParseReadingLine("Genesis 1", "tc")
	if len(zh) != 1 || zh[0].Ref == "Genesis 1" || zh[0].B != 1 {
		t.Fatalf("traditional label = %+v", zh)
	}
}

func TestEveryReadingDayResolves(t *testing.T) {
	var bad []string
	for day := 1; day <= 365; day++ {
		raws := staticdata.Get().Readings[fmt.Sprint(day)]
		if len(raws) == 0 || strings.TrimSpace(raws[0]) == "" {
			bad = append(bad, fmt.Sprintf("day %d empty", day))
			continue
		}
		got := ParseReadingLine(raws[0], "eng")
		if len(got) == 0 {
			bad = append(bad, fmt.Sprintf("day %d none: %s", day, raws[0]))
			continue
		}
		for _, p := range got {
			if p.B < 1 || p.B > 66 || p.C < 1 {
				bad = append(bad, fmt.Sprintf("day %d %+v from %s", day, p, raws[0]))
			}
		}
	}
	if len(bad) > 0 {
		t.Fatalf("%d bad readings\n%s", len(bad), strings.Join(bad, "\n"))
	}
}
