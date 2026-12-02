package db

import (
	"os"
	"path/filepath"
	"testing"

	"BibleMateMobile/internal/parser"
)

func TestJoshuaLocationsAndDavidFamily(t *testing.T) {
	home, _ := os.UserHomeDir()
	indexDB := filepath.Join(home, "biblemate", "data", "indexes2.sqlite")
	peopleDB := filepath.Join(home, "biblemate", "data", "data", "biblePeople.data")
	if _, err := os.Stat(indexDB); err != nil {
		t.Skip("indexes not installed")
	}
	p := parser.NewVerseParser("eng")
	refs := p.ExtractAllReferences("Josh 10:1", false)
	ids := LocationIDsForRefs(indexDB, "eng", refs)
	found := map[string]bool{}
	for _, id := range ids {
		found[id] = true
	}
	for _, want := range []string{"BL636", "BL634", "BL36"} {
		if !found[want] {
			t.Fatalf("missing %s in %v", want, ids)
		}
	}
	john := LocationIDsForRefs(indexDB, "eng", []parser.VerseRef{{Book: 43, Chapter: 3}})
	johnSet := map[string]bool{}
	for _, id := range john {
		johnSet[id] = true
	}
	for _, want := range []string{"BL658", "BL33", "BL1019", "BL653"} {
		if !johnSet[want] {
			t.Fatalf("John 3 chapter missing %s in %v", want, john)
		}
	}
	verse1 := LocationIDsForRefs(indexDB, "eng", []parser.VerseRef{{Book: 43, Chapter: 3, Verse: 1}})
	if len(verse1) != 0 {
		t.Fatalf("John 3:1 locations = %v", verse1)
	}
	want := []string{"BL661", "BL1090", "BL459"}
	for _, lang := range []string{"eng", "tc", "sc"} {
		got := LocationIDsForRefs(indexDB, lang, []parser.VerseRef{{Book: 1, Chapter: 20, Verse: 1}})
		if len(got) != len(want) {
			t.Fatalf("%s Genesis 20:1 = %v", lang, got)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s Genesis 20:1 = %v", lang, got)
			}
		}
	}

	if _, err := os.Stat(peopleDB); err != nil {
		t.Skip("people database not installed")
	}
	g := FetchFamilyGraph(peopleDB, "eng", 994)
	if g.Name != "David" {
		t.Fatalf("person 994 name = %q", g.Name)
	}
	if len(g.Children) == 0 {
		t.Fatal("expected David to have children in the family graph")
	}
	chapter := FetchScopePeopleGraph(peopleDB, "eng", 43, 3)
	if len(chapter.People) == 0 {
		t.Fatal("expected people in John 3")
	}
	book := FetchScopePeopleGraph(peopleDB, "eng", 1, 0)
	if len(book.People) < 2 || len(book.Edges) == 0 {
		t.Fatalf("Genesis people graph = %d people, %d edges", len(book.People), len(book.Edges))
	}
}
