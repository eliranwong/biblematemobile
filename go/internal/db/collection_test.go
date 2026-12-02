package db

import (
	"os"
	"strings"
	"testing"

	"BibleMateMobile/internal/parser"
)

func TestPromiseTopicsResolveVerses(t *testing.T) {
	home, _ := os.UserHomeDir()
	coll := home + "/biblemate/data/collections3.sqlite"
	if _, err := os.Stat(coll); err != nil {
		t.Skip("collections database not installed")
	}
	topics := ListCollectionTopics(coll, "PROMISES", "")
	if len(topics) < 300 {
		t.Fatalf("promise topics = %d", len(topics))
	}
	if SafeCollectionTable("promises;drop") != "" {
		t.Fatal("collection table name was not restricted")
	}
	found := ListCollectionTopics(coll, "PROMISES", "0.2")
	if len(found) != 1 || !strings.Contains(found[0].Topic, "TEMPORAL") {
		t.Fatalf("topic 0.2 = %+v", found)
	}
	_, passages := FetchCollectionEntry(coll, "PROMISES", "0.2")
	refs := parser.NewVerseParser("eng").ExpandRefs(parser.NewVerseParser("eng").ExtractAllReferences(passages, true))
	hasPsalm := false
	hasPhilippians := false
	for _, r := range refs {
		if r == [3]int{19, 23, 1} {
			hasPsalm = true
		}
		if r == [3]int{50, 4, 19} {
			hasPhilippians = true
		}
	}
	hits := FetchVerseCollections(coll, 43, 3, 16)
	if len(hits["promises"]) == 0 || len(hits["parallels"]) == 0 {
		t.Fatalf("John 3:16 collections = %+v", hits)
	}
	chapterHits := FetchChapterCollections(coll, 43, 3)
	if len(chapterHits["promises"]) < len(hits["promises"]) || len(chapterHits["parallels"]) == 0 {
		t.Fatalf("John 3 collections = %+v", chapterHits)
	}
	if !strings.Contains(hits["promises"][0].Key, ".") || hits["promises"][0].Topic == "" {
		t.Fatalf("promise hit = %+v", hits["promises"][0])
	}
	if !hasPsalm || !hasPhilippians {
		t.Fatalf("temporal blessings refs missing psalm or philippians: %v", refs)
	}
	hope, hopePassages := FetchCollectionEntry(coll, "PROMISES", "HOPE")
	if hope != "HOPE" || strings.Count(hopePassages, "; ") < 1 {
		t.Fatalf("HOPE should join both stored topics, got %q passages %d", hope, strings.Count(hopePassages, "; ")+1)
	}
	_, barabbas := FetchCollectionEntry(coll, "PARALLEL", "3.465")
	barabbasRefs := parser.NewVerseParser("eng").ExpandRefs(parser.NewVerseParser("eng").ExtractAllReferences(barabbas, true))
	citesOmitted := false
	for _, r := range barabbasRefs {
		if r == [3]int{42, 23, 17} {
			citesOmitted = true
		}
	}
	if !citesOmitted {
		t.Fatal("Jesus or Barabbas should cite Luke 23:17")
	}
	net := home + "/biblemate/data/bibles/NET.bible"
	if _, err := os.Stat(net); err == nil {
		books, chapters := CountPresentVerses(net, barabbasRefs)
		listed := FetchVersesByRef(net, "NET", "eng", barabbasRefs)
		sum := 0
		for _, n := range books {
			sum += n
		}
		if chapters["42:23"] != 6 || sum != len(listed) {
			t.Fatalf("NET Barabbas count chapter=%d total=%d listed=%d", chapters["42:23"], sum, len(listed))
		}
		for _, row := range listed {
			if row.Book == 42 && row.Chapter == 23 && row.Verse == 17 {
				t.Fatal("NET list included Luke 23:17")
			}
		}
	}
	_, parallel := FetchCollectionEntry(coll, "PARALLEL", "0.1")
	expanded := parser.NewVerseParser("eng").ExpandRefs(parser.NewVerseParser("eng").ExtractAllReferences(parallel, true))
	if len(expanded) < 4 {
		t.Fatalf("genealogy parallel did not expand, got %d refs", len(expanded))
	}
}
