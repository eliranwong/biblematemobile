package db

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestTranslationVocabularyKeepsEveryVerse(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tagged.sqlite")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE morphology (
		WordID INTEGER, Book INTEGER, Chapter INTEGER, Verse INTEGER,
		LexicalEntry TEXT, Lexeme TEXT, Gloss TEXT, NET TEXT
	)`); err != nil {
		t.Fatal(err)
	}
	for v := 1; v <= 15; v++ {
		if _, err := conn.Exec(`INSERT INTO morphology (WordID, Book, Chapter, Verse, LexicalEntry, Lexeme, Gloss, NET) VALUES (?, 43, 3, ?, 'G26', 'agape', 'love', 'loved')`, v, v); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := conn.Exec(`INSERT INTO morphology (WordID, Book, Chapter, Verse, LexicalEntry, Lexeme, Gloss, NET) VALUES (99, 1, 1, 1, 'G26', 'agape', 'love', 'loved')`); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()

	_, _, filtered, _, rare := fetchTranslationVocabulary(path, "NET", "eng", 43, 3)
	if len(filtered) != 1 || filtered[0].Word != "loved" || filtered[0].Count != 15 {
		t.Fatalf("key words = %+v", filtered)
	}
	if len(filtered[0].Verses) != 15 || filtered[0].Verses[0] != "1" || filtered[0].Verses[14] != "15" {
		t.Fatalf("verses = %v", filtered[0].Verses)
	}
	if len(rare) != 0 {
		t.Fatalf("a word used sixteen times is not rare: %+v", rare)
	}
}
