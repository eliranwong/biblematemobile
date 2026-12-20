package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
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

func TestSeptuagintVocabularyUsesItsOwnText(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lxx.sqlite")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE morphology (
		WordID INTEGER, Book INTEGER, Chapter INTEGER, Verse INTEGER,
		LexicalEntry TEXT, Lexeme TEXT, LiteralTranslation TEXT, Source TEXT
	)`); err != nil {
		t.Fatal(err)
	}
	rows := [][]any{
		{1, 1, 1, 1, "L1,G1,", "ὁ", "the", "main"},
		{2, 1, 1, 1, "L2,G2,", "καί", "and", "main"},
		{3, 6, 15, 21, "L3,", "Καβσεηλ", "Cabzeel", "alternate"},
		{4, 1, 1, 1, "L9,", "ἄλλος", "other", "alternate"},
	}
	for _, row := range rows {
		if _, err := conn.Exec(`INSERT INTO morphology (WordID, Book, Chapter, Verse, LexicalEntry, Lexeme, LiteralTranslation, Source) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, row...); err != nil {
			t.Fatal(err)
		}
	}
	_ = conn.Close()

	main := FetchScopeVocabulary(path, "", "LXX1", "eng", 1, 1, "main")
	var got string
	for _, w := range main.Top {
		got += w.Lexeme + " "
		if w.Lexeme == "ὁ" && w.Gloss != "the" {
			t.Fatalf("gloss = %q", w.Gloss)
		}
	}
	if !strings.Contains(got, "ὁ") || !strings.Contains(got, "καί") || strings.Contains(got, "ἄλλος") {
		t.Fatalf("main lemmas = %s", got)
	}
	alt := FetchScopeVocabulary(path, "", "LXX2", "eng", 6, 15, "alternate")
	if len(alt.Top) != 1 || alt.Top[0].Lexeme != "Καβσεηλ" || alt.Top[0].Gloss != "Cabzeel" {
		t.Fatalf("alternate lemmas = %+v", alt.Top)
	}
}

func TestInstalledSeptuagintChapterVocabulary(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/morphologyLXX.sqlite"
	if _, err := os.Stat(path); err != nil {
		t.Skip("Septuagint morphology is not installed")
	}
	got := FetchScopeVocabulary(path, "", "LXX1", "eng", 1, 1, "main")
	var text string
	for _, w := range got.Top {
		text += w.Lexeme + " "
	}
	if !strings.Contains(text, "ὁ") || !strings.Contains(text, "θεός") {
		t.Fatalf("Genesis 1 lemmas = %s", text)
	}
	alt := FetchScopeVocabulary(path, "", "LXX2", "eng", 6, 15, "alternate")
	found := false
	for _, w := range append(append([]VocabLemma{}, alt.Top...), alt.Rare...) {
		if w.Lexeme == "Καβσεηλ" {
			found = true
		}
	}
	if !found {
		t.Fatal("LXX2 Joshua 15 did not include Καβσεηλ")
	}
}
