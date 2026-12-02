package db

import (
	"os"
	"strings"
	"testing"
)

func TestDecodeNestedVector(t *testing.T) {
	got := decodeVector("[[1,2,3]]")
	if len(got) != 3 || got[0] != 1 {
		t.Fatalf("nested = %v", got)
	}
	flat := decodeVector("[4,5]")
	if len(flat) != 2 || flat[1] != 5 {
		t.Fatalf("flat = %v", flat)
	}
}

func TestSearchStudySimilarRejectsTable(t *testing.T) {
	if got := SearchStudySimilar("/tmp/nope", "not_a_table", []float32{1}, 3); len(got) != 0 {
		t.Fatalf("unknown table returned %+v", got)
	}
}

func TestDictionarySimilarFindsAaron(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/vectors/dictionary.db"
	if _, err := os.Stat(path); err != nil {
		t.Skip("dictionary vectors not installed")
	}
	if len(SearchStudyTitles(path, "Dictionary", "garden of Eden", 5)) > 0 {
		t.Fatal("title search unexpectedly matched the meaning query")
	}
	vec, err := EmbedQuery("garden of Eden")
	if err != nil {
		t.Skip(err)
	}
	hits := SearchStudySimilar(path, "Dictionary", vec, 8)
	for _, hit := range hits {
		if strings.Contains(strings.ToLower(hit.Title), "eden") {
			return
		}
	}
	t.Fatalf("Eden not in the closest dictionary articles: %+v", hits)
}

func TestPromiseSimilarOpensCollection(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/vectors/collection.db"
	coll := home + "/biblemate/data/collections3.sqlite"
	if _, err := os.Stat(path); err != nil {
		t.Skip("promise vectors not installed")
	}
	vec, err := EmbedQuery("God cares for the widow and the fatherless")
	if err != nil {
		t.Skip(err)
	}
	hits := SearchStudySimilar(path, "PROMISES", vec, 3)
	if len(hits) == 0 {
		t.Fatal("no promise hits")
	}
	rows := FetchCollectionByKeys(coll, "PROMISES", []string{hits[0].Path})
	if len(rows) != 1 || rows[0].Passages == "" {
		t.Fatalf("promise %s did not open: %+v hits %+v", hits[0].Path, rows, hits)
	}
}

func TestSemanticFindsCreation(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/vectors/bible.db"
	if _, err := os.Stat(path); err != nil {
		t.Skip("bible vectors not installed")
	}
	vec, err := EmbedQuery("In the beginning God created the heaven and the earth")
	if err != nil {
		t.Skip(err)
	}
	if len(vec) != 768 {
		t.Fatalf("embedding dim = %d", len(vec))
	}
	hits := SearchBibleVectors(path, vec, 5, nil)
	if len(hits) == 0 {
		t.Fatal("semantic search returned no verses")
	}
	for _, hit := range hits {
		if hit.Book == 1 && hit.Chapter == 1 && hit.Verse == 1 {
			return
		}
	}
	t.Fatalf("Genesis 1:1 not in the top hits: %+v", hits)
}
