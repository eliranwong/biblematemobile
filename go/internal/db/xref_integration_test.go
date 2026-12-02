package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"BibleMateMobile/internal/parser"
)

func TestXrefChartSkipsTheLookedUpVerse(t *testing.T) {
	books, chapters := XrefChartCounts([][][3]int{
		{{43, 3, 16}, {1, 1, 1}, {45, 5, 8}},
		{{45, 5, 8}, {43, 3, 16}},
	})
	if books[43] != 1 || books[1] != 1 || books[45] != 1 {
		t.Fatalf("books = %#v", books)
	}
	if chapters["43:3"] != 1 || chapters["1:1"] != 1 || chapters["45:5"] != 1 {
		t.Fatalf("chapters = %#v", chapters)
	}
}

func TestCitedVerseCountSkipsOmittedVerse(t *testing.T) {
	home, _ := os.UserHomeDir()
	xrefPath := filepath.Join(home, "biblemate", "data", "cross-reference.sqlite")
	netPath := filepath.Join(home, "biblemate", "data", "bibles", "NET.bible")
	if _, err := os.Stat(xrefPath); err != nil {
		t.Skip("cross-reference database not installed")
	}
	if _, err := os.Stat(netPath); err != nil {
		t.Skip("NET not installed")
	}
	info := FetchXrefs(xrefPath, 1, 34, 14)
	p := parser.NewVerseParser("eng")
	src := p.BcvToVerseReference(parser.VerseRef{Book: 1, Chapter: 34, Verse: 14}, false)
	refs := p.ExtractExhaustiveReferences(src + "; " + info)
	citesOmitted := false
	parsedChapter := 0
	for _, ref := range refs[1:] {
		if ref == [3]int{40, 23, 14} {
			citesOmitted = true
		}
		if ref[0] == 40 && ref[1] == 23 {
			parsedChapter++
		}
	}
	if !citesOmitted {
		t.Fatal("Genesis 34:14 should cite Matthew 23:14")
	}
	books, chapters := CitedVerseCounts(netPath, [][][3]int{refs})
	sum := 0
	for _, n := range books {
		sum += n
	}
	listed := FetchVersesByRef(netPath, "NET", "eng", refs[1:])
	if chapters["40:23"] != parsedChapter-1 || sum != len(listed) {
		t.Fatalf("NET xref count chapter=%d parsed=%d total=%d listed=%d", chapters["40:23"], parsedChapter, sum, len(listed))
	}
	for _, row := range listed {
		if row.Book == 40 && row.Chapter == 23 && row.Verse == 14 {
			t.Fatal("NET list included Matthew 23:14")
		}
	}
}

func TestMarkLeadingSourcesSkipsLaterCitation(t *testing.T) {
	verses := []SearchVerseResult{
		{Book: 1, Chapter: 1, Verse: 1},
		{Book: 58, Chapter: 11, Verse: 3},
		{Book: 1, Chapter: 1, Verse: 1},
	}
	got := MarkLeadingSources(verses, [][3]int{{1, 1, 1}})
	if !got[0].Source || got[1].Source || got[2].Source {
		t.Fatalf("%+v", got)
	}
}

func TestLiveCrossReferences(t *testing.T) {
	home, _ := os.UserHomeDir()
	xrefPath := filepath.Join(home, "biblemate", "data", "cross-reference.sqlite")
	biblePath := filepath.Join(home, "biblemate", "data", "bibles", "NET.bible")
	if _, err := os.Stat(xrefPath); err != nil {
		t.Skip("cross-reference database not installed")
	}
	if _, err := os.Stat(biblePath); err != nil {
		t.Skip("NET bible not installed")
	}
	raw := FetchXrefs(xrefPath, 1, 1, 1)
	if !strings.Contains(raw, "Heb 11:3") || !strings.Contains(raw, "Exod 20:11") {
		t.Fatalf("unexpected ScrollMapper text: %.120q", raw)
	}
	p := parser.NewVerseParser("eng")
	expanded := p.ExtractExhaustiveReferences("Gen 1:1; " + raw)
	if len(expanded) < 40 {
		t.Fatalf("expected a full cross-reference set, got %d", len(expanded))
	}
	verses := MarkLeadingSources(FetchVersesByRef(biblePath, "NET", "eng", expanded), [][3]int{{1, 1, 1}})
	if len(verses) == 0 || !verses[0].Source || verses[0].Book != 1 || verses[0].Verse != 1 {
		t.Fatalf("source verse = %+v", verses[0])
	}
	if len(verses) < 40 {
		t.Fatalf("expected verse texts, got %d", len(verses))
	}
	foundHeb := false
	for _, v := range verses {
		if v.Book == 58 && v.Chapter == 11 && v.Verse == 3 && strings.TrimSpace(v.Content) != "" {
			foundHeb = true
		}
	}
	if !foundHeb {
		t.Fatal("Hebrews 11:3 was not loaded from the cross-reference list")
	}
}
