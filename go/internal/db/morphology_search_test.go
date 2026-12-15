package db

import (
	"os"
	"testing"
)

func TestMorphologyRefs(t *testing.T) {
	path := os.Getenv("HOME") + "/biblemate/data/morphology.sqlite"
	if _, err := os.Stat(path); err != nil {
		t.Skip("morphology database not installed")
	}
	if !IsMorphologyQuery("E70001|preposition,%") || IsMorphologyQuery("love") {
		t.Fatal("query detection failed")
	}
	refs, limited := MorphologyRefs(path, "E70001|preposition,%", nil, 0, 5)
	if len(refs) != 5 || !limited {
		t.Fatalf("limited refs = %d limited=%v", len(refs), limited)
	}
	coded, _ := MorphologyRefs(path, "E70001|@prep", nil, 0, 5)
	if len(coded) == 0 || coded[0] != [3]int{1, 1, 1} {
		t.Fatalf("code search = %v", coded)
	}
	if refs[0] != [3]int{1, 1, 1} {
		t.Fatalf("first ref = %v", refs[0])
	}
	narrow, _ := MorphologyRefs(path, "E70001|preposition,%|%,verb,%", nil, 0, 20)
	if len(narrow) != 0 {
		t.Fatalf("a preposition that is also a verb returned %d", len(narrow))
	}
	stem, _ := MorphologyRefs(path, "E70234|verb,%|%,hif‘il,%", nil, 0, 0)
	if len(stem) != 120 {
		t.Fatalf("hif‘il of E70234 = %d", len(stem))
	}
	construct, _ := MorphologyRefs(path, "E70025|%,infinitive (construct),%", nil, 0, 0)
	if len(construct) != 5 {
		t.Fatalf("infinitive construct of E70025 = %d", len(construct))
	}
	john, _ := MorphologyRefs(path, "G26|", []int{43}, 15, 20)
	for _, ref := range john {
		if ref[0] != 43 || ref[1] != 15 {
			t.Fatalf("book filter returned %v", ref)
		}
	}
	if len(john) == 0 {
		t.Fatal("John 15 has no G26 hits")
	}
	rows := MorphologyBreakdown(path, "G26|", nil, 0)
	if len(rows) == 0 || rows[0].Morphology != "Noun,Nominative,Singular,Feminine" || rows[0].Count != 36 {
		t.Fatalf("G26 breakdown = %+v", rows)
	}
}

func TestMorphologyRefsSeptuagintLastTag(t *testing.T) {
	path := os.Getenv("HOME") + "/biblemate/data/morphologyLXX.sqlite"
	if _, err := os.Stat(path); err != nil {
		t.Skip("Septuagint morphology database not installed")
	}
	refs, _ := MorphologyRefsIn(path, "L701836|Noun,%|%,Dative,%|%,Singular,%|%,Feminine,%", nil, 0, 0, "main")
	found := false
	for _, ref := range refs {
		if ref == [3]int{1, 1, 1} {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("Genesis 1:1 missing from %d Septuagint refs", len(refs))
	}
}
