package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSearchGeseniusFindsAlphabet(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/books/Gesenius Hebrew Grammar.book"
	if _, err := os.Stat(path); err != nil {
		t.Skip("Gesenius is not installed")
	}
	hits := SearchBookChapters(path, "alphabet", 5)
	if len(hits) == 0 || hits[0].ID <= 0 || !strings.Contains(strings.ToLower(hits[0].Snippet), "alphabet") {
		t.Fatalf("alphabet hits = %+v", hits)
	}
	if len(SearchBookChapters(path, "x", 5)) != 0 {
		t.Fatal("a one-letter query should not search")
	}
}

func TestSearchBookKeepsEveryChapter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.book")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Reference (Chapter TEXT, Content TEXT)`); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 25; i++ {
		title := "Chapter"
		if _, err := conn.Exec(`INSERT INTO Reference (Chapter, Content) VALUES (?, ?)`, title, "God is mentioned here"); err != nil {
			t.Fatal(err)
		}
	}
	_ = conn.Close()
	hits := SearchBookChapters(path, "God", 0)
	if len(hits) != 25 {
		t.Fatalf("expected every matching chapter, got %d", len(hits))
	}
	if len(SearchBookChapters(path, "God", 5)) != 5 {
		t.Fatal("an explicit limit should still apply")
	}
}
