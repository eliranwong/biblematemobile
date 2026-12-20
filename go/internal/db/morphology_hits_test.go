package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestAttachMorphologyHitsUsesWordTags(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "morphology.sqlite")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE morphology (
		WordID INTEGER, Book INTEGER, Chapter INTEGER, Verse INTEGER,
		LexicalEntry TEXT, MorphologyCode TEXT, Morphology TEXT
	)`); err != nil {
		t.Fatal(err)
	}
	inserts := []struct {
		id, b, c, v int
		lex, morph  string
	}{
		{33, 1, 1, 3, "E70020,H559,", "verb,qal,wayyiqtol,third person,masculine,singular,"},
		{34, 1, 1, 3, "E70004,H430,", "noun,masculine,plural,absolute,"},
		{3, 40, 1, 1, "G2424,", "noun,masculine,singular,"},
		{9, 1, 1, 9, "E70020,H559,", "verb,qal,wayyiqtol,third person,masculine,singular,"},
	}
	for _, row := range inserts {
		if _, err := conn.Exec(`INSERT INTO morphology (WordID, Book, Chapter, Verse, LexicalEntry, MorphologyCode, Morphology) VALUES (?, ?, ?, ?, ?, '', ?)`, row.id, row.b, row.c, row.v, row.lex, row.morph); err != nil {
			t.Fatal(err)
		}
	}
	_ = conn.Close()
	t.Cleanup(ClearMorphologyCache)

	resp := BibleSearchResponse{Results: []SearchVerseResult{
		{Book: 1, Chapter: 1, Verse: 3},
		{Book: 40, Chapter: 1, Verse: 1},
	}}
	AttachMorphologyHits(&resp, path, "E70020|verb,%|%,wayyiqtol,%", "")
	if got := resp.Results[0].Hits; !reflect.DeepEqual(got, []string{"wh33"}) {
		t.Fatalf("hebrew hit = %v", got)
	}
	if resp.Results[1].Hits != nil {
		t.Fatalf("a Greek verse is not an E70020 hit: %v", resp.Results[1].Hits)
	}

	resp.Results[0].Hits = nil
	AttachMorphologyHits(&resp, path, "G2424|", "")
	if got := resp.Results[1].Hits; !reflect.DeepEqual(got, []string{"w3"}) {
		t.Fatalf("greek hit = %v", got)
	}
	if resp.Results[0].Hits != nil {
		t.Fatalf("a Hebrew verse is not a G2424 hit: %v", resp.Results[0].Hits)
	}
}

func TestAttachMorphologyHitsKeepsPrefaceAndInscription(t *testing.T) {
	path := filepath.Join(t.TempDir(), "morphologyLXX.sqlite")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE morphology (
		WordID INTEGER, Book INTEGER, Chapter INTEGER, Verse INTEGER,
		LexicalEntry TEXT, MorphologyCode TEXT, Morphology TEXT
	)`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO morphology (WordID, Book, Chapter, Verse, LexicalEntry, MorphologyCode, Morphology) VALUES
		(566713, 25, 0, 1, 'L707031,G2532,', '', 'conjunction'),
		(605690, 27, 5, 0, 'L707031,G2532,', '', 'conjunction')`); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	t.Cleanup(ClearMorphologyCache)

	resp := BibleSearchResponse{Results: []SearchVerseResult{
		{Book: 25, Chapter: 0, Verse: 1},
		{Book: 27, Chapter: 5, Verse: 0},
	}}
	AttachMorphologyHits(&resp, path, "L707031|", "")
	if got := resp.Results[0].Hits; !reflect.DeepEqual(got, []string{"wl566713"}) {
		t.Fatalf("preface hit = %v", got)
	}
	if got := resp.Results[1].Hits; !reflect.DeepEqual(got, []string{"wl605690"}) {
		t.Fatalf("inscription hit = %v", got)
	}
}

func TestAttachMorphologyHitsKeepsSeptuagintEdition(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "morphologyLXX.sqlite")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE morphology (
		WordID INTEGER, Book INTEGER, Chapter INTEGER, Verse INTEGER,
		LexicalEntry TEXT, MorphologyCode TEXT, Morphology TEXT, Source TEXT
	)`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO morphology (WordID, Book, Chapter, Verse, LexicalEntry, MorphologyCode, Morphology, Source) VALUES
		(31, 1, 1, 3, 'L705373,G3004,', '', 'verb,%', 'main'),
		(139410, 1, 1, 3, 'L705373,G3004,', '', 'verb,%', 'alternate')`); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()

	resp := BibleSearchResponse{Results: []SearchVerseResult{{Book: 1, Chapter: 1, Verse: 3}}}
	AttachMorphologyHits(&resp, path, "L705373|", "main")
	if got := resp.Results[0].Hits; !reflect.DeepEqual(got, []string{"wl31"}) {
		t.Fatalf("septuagint hit = %v", got)
	}
}

func TestMorphologyRefsLastTagWithoutTrailingComma(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "morphologyLXX.sqlite")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE morphology (
		WordID INTEGER, Book INTEGER, Chapter INTEGER, Verse INTEGER,
		LexicalEntry TEXT, MorphologyCode TEXT, Morphology TEXT, Source TEXT
	)`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO morphology (WordID, Book, Chapter, Verse, LexicalEntry, MorphologyCode, Morphology, Source) VALUES
		(2, 1, 1, 1, 'L701836,G746,', '', 'Noun,Dative,Singular,Feminine', 'main'),
		(8, 1, 1, 2, 'L701836,G746,', '', 'Noun,Accusative,Singular,Feminine', 'main')`); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()

	refs, _ := MorphologyRefsIn(path, "L701836|Noun,%|%,Dative,%|%,Singular,%|%,Feminine,%", nil, 0, 0, "main")
	if len(refs) != 1 || refs[0] != [3]int{1, 1, 1} {
		t.Fatalf("refs = %v", refs)
	}
}

func TestRealMorphologyCacheKeepsWordID(t *testing.T) {
	path := os.Getenv("HOME") + "/biblemate/data/morphology.sqlite"
	if _, err := os.Stat(path); err != nil {
		t.Skip("morphology database not installed")
	}
	ClearMorphologyCache()
	t.Cleanup(ClearMorphologyCache)
	cm, err := getCachedMorphology(path)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range cm.byLex["E70020"] {
		if e.Book == 1 && e.Chapter == 1 && e.Verse == 3 && e.WordID == 33 {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("cached Gen 1:3 said is not word 33")
	}
}
