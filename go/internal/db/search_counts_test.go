package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLiteralSearchCountsRepeatedWords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "HITS.bible")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Verses (Book INT, Chapter INT, Verse INT, Scripture TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO Verses VALUES (1,1,1,'God saw that God was good'), (1,1,2,'And God said'), (40,1,1,'no match here')`); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()

	got := SearchBibleContent("God", []string{path}, nil, 1, 5, false, 20, "eng", false, "", nil)
	if got.BookCounts[1] != 2 || got.HitCounts[1] != 3 || got.HitChapterCounts["1:1"] != 3 {
		t.Fatalf("verses=%v hits=%v chapters=%v", got.BookCounts, got.HitCounts, got.HitChapterCounts)
	}
	if got.BookCounts[40] != 0 || got.HitCounts[40] != 0 {
		t.Fatalf("a verse without the word was counted: %v %v", got.BookCounts, got.HitCounts)
	}
}

func TestLiteralSearchRespectsCase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "CASE.bible")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Verses (Book INT, Chapter INT, Verse INT, Scripture TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO Verses VALUES (43,3,16,'For God so loved the world'), (43,21,15,'Jesus said, Love one another')`); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()

	loose := SearchBibleContent("Love", []string{path}, nil, 1, 5, false, 20, "eng", false, "", nil)
	if len(loose.Results) != 2 {
		t.Fatalf("case-insensitive Love hits = %d", len(loose.Results))
	}
	strict := SearchBibleContent("Love", []string{path}, nil, 1, 5, true, 20, "eng", false, "", nil)
	if len(strict.Results) != 1 || !strings.Contains(strict.Results[0].Content, "Love one another") {
		t.Fatalf("case-sensitive Love hits = %+v", strict.Results)
	}
}

func TestApostropheSearchMatchesEitherMark(t *testing.T) {
	path := filepath.Join(t.TempDir(), "APOS.bible")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Verses (Book INT, Chapter INT, Verse INT, Scripture TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO Verses VALUES (1,2,21,'the man’s side'), (1,2,22,'the man''s rib'), (43,3,16,'For God so loved'), (19,23,1,'score 100 today'), (19,23,2,'score 100%')`); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()

	for _, query := range []string{"man's", "man’s"} {
		got := SearchBibleContent(query, []string{path}, nil, 1, 5, false, 20, "eng", false, "", nil)
		if len(got.Results) != 2 {
			t.Fatalf("%s hits = %+v", query, got.Results)
		}
	}
	percent := SearchBibleContent("100%", []string{path}, nil, 1, 5, false, 20, "eng", false, "", nil)
	if len(percent.Results) != 1 || !strings.Contains(percent.Results[0].Content, "100%") {
		t.Fatalf("a percent sign is not a wildcard: %+v", percent.Results)
	}
}

func TestReferenceSearchCountsOnlyBiblesThatHaveTheVerse(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "MISS.bible")
	present := filepath.Join(dir, "HAVE.bible")
	for _, path := range []string{missing, present} {
		conn, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := conn.Exec(`CREATE TABLE Verses (Book INT, Chapter INT, Verse INT, Scripture TEXT)`); err != nil {
			t.Fatal(err)
		}
		if path == present {
			if _, err := conn.Exec(`INSERT INTO Verses VALUES (40,17,21,'Howbeit this kind goeth not out but by prayer and fasting.')`); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := conn.Exec(`INSERT INTO Verses VALUES (43,3,16,'For God so loved'), (43,3,17,'For God sent not his Son')`); err != nil {
			t.Fatal(err)
		}
		_ = conn.Close()
	}

	got := SearchBibleContent("Matthew 17:21", []string{missing, present}, nil, 1, 5, false, 20, "eng", false, "", nil)
	if len(got.Results) != 1 || got.Results[0].Bible != "HAVE" || got.BookCounts[40] != 1 {
		t.Fatalf("missing verse counted a Bible that does not have it: results=%+v counts=%v", got.Results, got.BookCounts)
	}
	span := SearchBibleContent("Matthew 17:21-21", []string{missing, present}, nil, 1, 5, false, 20, "eng", false, "", nil)
	if len(span.Results) != 1 || span.BookCounts[40] != 1 {
		t.Fatalf("empty range still counted: results=%+v counts=%v", span.Results, span.BookCounts)
	}
	both := SearchBibleContent("John 3:16-17", []string{missing, present}, nil, 1, 5, false, 20, "eng", false, "", nil)
	if len(both.Results) != 2 || both.BookCounts[43] != 2 {
		t.Fatalf("a range present in both Bibles = results %d counts %v", len(both.Results), both.BookCounts)
	}
}

func TestIndexedVerseCountSkipsMissingAndRepeated(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "IDX.bible")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Verses (Book INT, Chapter INT, Verse INT, Scripture TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO Verses VALUES (40,1,1,'first'), (40,1,2,'second')`); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()

	refs := [][3]int{{40, 1, 1}, {40, 1, 1}, {40, 1, 3}, {40, 1, 2}}
	got := LoadIndexedVerses([]string{path}, refs, "eng", 20)
	if got.BookCounts[40] != 2 || got.ChapterCounts["40:1"] != 2 || len(got.Results) != 2 || got.LimitReached {
		t.Fatalf("repeated and missing verses: results=%d counts=%v chapters=%v limited=%v", len(got.Results), got.BookCounts, got.ChapterCounts, got.LimitReached)
	}
	capped := LoadIndexedVerses([]string{path}, refs, "eng", 1)
	if !capped.LimitReached || len(capped.Results) != 1 || capped.BookCounts[40] != 2 {
		t.Fatalf("the chart keeps every verse while the list stops: results=%d counts=%v limited=%v", len(capped.Results), capped.BookCounts, capped.LimitReached)
	}
}

func TestIndexedVersesKeepPrefaceAndInscription(t *testing.T) {
	path := filepath.Join(t.TempDir(), "LXX.bible")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Verses (Book INT, Chapter INT, Verse INT, Scripture TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO Verses VALUES
		(0,0,1,'King James Version'),
		(25,0,1,'And it came to pass'),
		(27,5,0,'King Belshazzar'),
		(25,1,1,'How the city sits')`); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()

	refs := [][3]int{{0, 0, 1}, {25, 0, 1}, {27, 5, 0}, {25, 1, 1}}
	got := LoadIndexedVerses([]string{path}, refs, "eng", 20)
	if len(got.Results) != 3 || got.BookCounts[0] != 0 || got.BookCounts[25] != 2 || got.BookCounts[27] != 1 {
		t.Fatalf("preface and inscription: results=%d counts=%v", len(got.Results), got.BookCounts)
	}
	if got.Results[0].Chapter != 0 || got.Results[0].Verse != 1 || !strings.Contains(got.Results[0].Content, "came to pass") {
		t.Fatalf("preface = %+v", got.Results[0])
	}
	if got.Results[1].Chapter != 5 || got.Results[1].Verse != 0 || !strings.Contains(got.Results[1].Content, "Belshazzar") {
		t.Fatalf("inscription = %+v", got.Results[1])
	}
	if got.ChapterCounts["25:0"] != 1 || got.ChapterCounts["27:5"] != 1 {
		t.Fatalf("chapters = %v", got.ChapterCounts)
	}
}

func TestLivePersonSearchSkipsOmittedVerse(t *testing.T) {
	home, _ := os.UserHomeDir()
	people := home + "/biblemate/data/data/biblePeople.data"
	index := home + "/biblemate/data/indexes2.sqlite"
	net := home + "/biblemate/data/bibles/NET.bible"
	for _, path := range []string{people, index, net} {
		if _, err := os.Stat(path); err != nil {
			t.Skip("study data not installed")
		}
	}
	refs, ok, _ := IndexEntryRefs(people, index, "BP2740", "eng", 0)
	if !ok || len(refs) != 17 {
		t.Fatalf("Silas verses = %d ok=%v", len(refs), ok)
	}
	got := LoadIndexedVerses([]string{net}, refs, "eng", 5)
	total := 0
	for _, n := range got.BookCounts {
		total += n
	}
	if total != 16 || got.ChapterCounts["44:15"] != 4 || len(got.Results) != 4 || !got.LimitReached {
		t.Fatalf("Acts 15:34 was counted for the NET: total=%d chapter=%d list=%d limited=%v", total, got.ChapterCounts["44:15"], len(got.Results), got.LimitReached)
	}
	for _, row := range got.Results {
		if row.Book == 44 && row.Chapter == 15 && row.Verse == 34 {
			t.Fatal("the NET list includes Acts 15:34")
		}
	}
}

func TestLiveApostropheSearch(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/bibles/NET.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("NET bible not installed")
	}
	got := SearchBibleContent("man's", []string{path}, nil, 1, 5, false, 5, "eng", false, "", nil)
	if len(got.Results) == 0 {
		t.Fatal("a straight apostrophe did not find the NET wording")
	}
	kjv := home + "/biblemate/data/bibles/KJV.bible"
	if _, err := os.Stat(kjv); err != nil {
		return
	}
	curly := SearchBibleContent("man’s", []string{kjv}, nil, 1, 5, false, 5, "eng", false, "", nil)
	if len(curly.Results) == 0 {
		t.Fatal("a curly apostrophe did not find the KJV wording")
	}
}

func TestSearchBibleBookCounts(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/bibles/NET.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("NET bible not installed")
	}
	res := SearchBibleContent("covenant", []string{path}, nil, 1, 20, false, 50, "eng", true, "", nil)
	if len(res.Results) == 0 || len(res.BookCounts) < 2 {
		t.Fatalf("expected hits across books, results=%d books=%d", len(res.Results), len(res.BookCounts))
	}
	ot, nt := 0, 0
	for b, n := range res.BookCounts {
		if n <= 0 {
			continue
		}
		if b < 40 {
			ot += n
		} else {
			nt += n
		}
	}
	if ot == 0 || nt == 0 {
		t.Fatalf("covenant should hit both testaments, OT=%d NT=%d", ot, nt)
	}
	genesis := SearchBibleContent("covenant", []string{path}, []int{1}, 1, 20, false, 50, "eng", true, "", nil)
	for _, row := range genesis.Results {
		if row.Book != 1 {
			t.Fatalf("book filter returned book %d", row.Book)
		}
	}
	if genesis.BookCounts[1] == 0 {
		t.Fatal("Genesis count missing")
	}
}

func TestSearchKeepsWordTooltips(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/bibles/NET.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("NET bible not installed")
	}
	res := SearchBibleContent("John 3:16", []string{path}, nil, 1, 5, false, 5, "eng", true, "", nil)
	for _, row := range res.Results {
		if row.Book == 43 && row.Chapter == 3 && row.Verse == 16 {
			if !strings.Contains(row.Content, `class="tooltip-word"`) || !strings.Contains(row.Content, `data-word="w50654"`) {
				t.Fatalf("John 3:16 search HTML lost word notes: %s", row.Content)
			}
			return
		}
	}
	t.Fatalf("John 3:16 missing from search results: %+v", res.Results)
}

func TestChineseReferenceSearch(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/bibles/NET.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("NET bible not installed")
	}
	res := SearchBibleContent("約 3:16", []string{path}, nil, 1, 5, false, 5, "tc", false, "", nil)
	if len(res.Results) != 1 || res.Results[0].Book != 43 || res.Results[0].Chapter != 3 || res.Results[0].Verse != 16 {
		t.Fatalf("約 3:16 = %+v", res.Results)
	}
	tight := SearchBibleContent("約3:16", []string{path}, nil, 1, 5, false, 5, "tc", false, "", nil)
	if len(tight.Results) != 1 || tight.Results[0].Verse != 16 {
		t.Fatalf("約3:16 = %+v", tight.Results)
	}
	both := SearchBibleContent("約 3:16；羅 5:8", []string{path}, nil, 1, 5, false, 5, "tc", false, "", nil)
	if len(both.Results) != 2 || both.Results[1].Book != 45 || both.Results[1].Chapter != 5 || both.Results[1].Verse != 8 {
		t.Fatalf("two refs = %+v", both.Results)
	}
	word := SearchBibleContent("love", []string{path}, nil, 1, 5, false, 5, "tc", false, "", nil)
	if len(word.Results) == 0 || word.Results[0].Book == 0 {
		t.Fatalf("love should stay a text search: %+v", word.Results)
	}
}

func TestJohn316PlainVerse(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/bibles/NET.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("NET bible not installed")
	}
	text := GetBibleVersePlain(path, 43, 3, 16)
	if len(text) < 20 || !strings.Contains(strings.ToLower(text), "loved") {
		t.Fatalf("John 3:16 plain text = %q", text)
	}
}
