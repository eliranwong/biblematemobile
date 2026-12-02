package db

import (
	"os"
	"strings"
	"testing"
)

func TestIndexEntryRefs(t *testing.T) {
	home, _ := os.UserHomeDir()
	people := home + "/biblemate/data/data/biblePeople.data"
	index := home + "/biblemate/data/indexes2.sqlite"
	if _, err := os.Stat(people); err != nil {
		t.Skip("people index not installed")
	}
	if _, _, ok := IndexEntryRefs(people, index, "love", "eng", 10); ok {
		t.Fatal("plain text was treated as an index id")
	}
	david, ok, _ := IndexEntryRefs(people, index, "BP994", "eng", 20)
	if !ok || len(david) == 0 {
		t.Fatalf("David verses = %d ok=%v", len(david), ok)
	}
	places, ok, _ := IndexEntryRefs(people, index, "BL636", "eng", 50)
	if !ok {
		t.Fatal("BL636 was not recognized")
	}
	found := false
	for _, r := range places {
		if r == [3]int{6, 10, 1} {
			found = true
		}
	}
	if !found {
		t.Fatalf("Joshua 10:1 missing from BL636: %v", places)
	}
	dict, ok, _ := IndexEntryRefs(people, index, "AMT232", "eng", 5)
	if !ok || len(dict) == 0 {
		t.Fatalf("AMT232 verses = %d ok=%v", len(dict), ok)
	}
}

func TestCleanChipLabelDropsVerseOffset(t *testing.T) {
	got := cleanChipLabel(`<i><sup>(-18)</sup></i>Son of God`)
	if got != "Son of God" {
		t.Fatalf("offset stayed in the chip: %q", got)
	}
	if cleanChipLabel("Grace") != "Grace" {
		t.Fatal("a plain title was changed")
	}
	if cleanChipLabel("Love (-18)") != "Love (-18)" {
		t.Fatal("an offset later in the title was removed")
	}
	home, _ := os.UserHomeDir()
	index := home + "/biblemate/data/indexes2.sqlite"
	if _, err := os.Stat(index); err != nil {
		return
	}
	chips := FetchScopeChips(index, "eng", 43, 3)
	var son string
	for _, chip := range chips["dictionaries"] {
		if chip.ID == "AMT1971" {
			son = chip.Label
		}
	}
	if son == "" || strings.Contains(son, "(-18)") || !strings.Contains(son, "Son of God") {
		t.Fatalf("John 3 dictionary chip = %q", son)
	}
	people := FetchScopeChips(index, "tc", 43, 3)
	var god string
	for _, chip := range people["people"] {
		if chip.ID == "BP7000" {
			god = chip.Label
		}
	}
	if god != "上帝" {
		t.Fatalf("Chinese God chip = %q", god)
	}
}

func TestBookIndexKeepsEveryEntry(t *testing.T) {
	home, _ := os.UserHomeDir()
	index := home + "/biblemate/data/indexes2.sqlite"
	if _, err := os.Stat(index); err != nil {
		t.Skip("index database not installed")
	}
	chips := FetchScopeChips(index, "eng", 1, 0)
	dicts := chips["dictionaries"]
	if len(dicts) < 4000 {
		t.Fatalf("Genesis dictionaries = %d", len(dicts))
	}
	found := false
	for _, chip := range dicts {
		if chip.ID == "EAS3862" && chip.Label == "Zaavan" {
			found = true
		}
	}
	if !found {
		t.Fatal("Zaavan was dropped from the Genesis dictionary index")
	}
	topics := FetchScopeSection(index, "eng", 43, 3, "topics")
	if len(topics) == 0 || len(topics) != len(FetchScopeChips(index, "eng", 43, 3)["topics"]) {
		t.Fatalf("topic section = %d", len(topics))
	}
	if len(FetchScopeSection(index, "eng", 43, 3, "missing")) != 0 {
		t.Fatal("an unknown section returned chips")
	}
	if len(chips["topics"]) < 2000 || len(chips["encyclopedia"]) < 4000 {
		t.Fatalf("topics=%d encyclopedia=%d", len(chips["topics"]), len(chips["encyclopedia"]))
	}
}
