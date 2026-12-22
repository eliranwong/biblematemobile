package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLookupEnglishWord(t *testing.T) {
	home, _ := os.UserHomeDir()
	dbPath := filepath.Join(home, "biblemate", "data", "lookup", "english.sqlite")
	if _, err := os.Stat(dbPath); err != nil {
		t.Skip("english.sqlite not installed")
	}

	cases := []struct {
		query     string
		wantLemma string
	}{
		{"take", "take"},
		{"took", "take"},
		{"taken", "take"},
		{"taking", "take"},
		{"running", "run"},
		{"shepherd’s", "shepherd"},
		{"cometh", "come"},
		{"knowest", "know"},
		{"spake", "speak"},
		{"begat", "beget"},
		{"Jerusalem", "Jerusalem"},
		{"saw", "see"},
	}

	for _, tc := range cases {
		res, err := LookupEnglishWord(dbPath, tc.query)
		if err != nil {
			t.Fatalf("LookupEnglishWord(%q) error: %v", tc.query, err)
		}
		if res.Missing {
			t.Fatalf("LookupEnglishWord(%q) reported missing", tc.query)
		}
		found := false
		for _, e := range res.Entries {
			if strings.EqualFold(e.Lemma, tc.wantLemma) && len(e.Senses) > 0 {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("LookupEnglishWord(%q): expected lemma %q in %+v", tc.query, tc.wantLemma, res.Entries)
		}
	}
}

func TestLookupBibleNames(t *testing.T) {
	home, _ := os.UserHomeDir()
	dbPath := filepath.Join(home, "biblemate", "data", "lookup", "english.sqlite")
	if _, err := os.Stat(dbPath); err != nil {
		t.Skip("english.sqlite not installed")
	}

	// Overlapping WordNet + Biblical Name + Aliases
	ab, err := LookupEnglishWord(dbPath, "Abraham’s")
	if err != nil {
		t.Fatalf("LookupEnglishWord(Abraham’s) error: %v", err)
	}
	if len(ab.BibleNames) == 0 || len(ab.Entries) == 0 {
		t.Fatalf("expected both BibleNames and WordNet entries for Abraham, got names=%d entries=%d", len(ab.BibleNames), len(ab.Entries))
	}
	if ab.BibleNames[0].NameEN != "Abraham" || ab.BibleNames[0].NameTC != "亞伯拉罕" || ab.BibleNames[0].NameSC != "亚伯拉罕" {
		t.Fatalf("unexpected Abraham entry: %+v", ab.BibleNames[0])
	}
	if len(ab.BibleNames[0].Aliases) == 0 {
		t.Fatalf("expected aliases (Abram) for Abraham, got none")
	}

	// Biblical-name-only (not in WordNet)
	pi, err := LookupEnglishWord(dbPath, "Pishon")
	if err != nil {
		t.Fatalf("LookupEnglishWord(Pishon) error: %v", err)
	}
	if len(pi.BibleNames) == 0 || pi.BibleNames[0].FirstReference != "Genesis 2:11" {
		t.Fatalf("expected Pishon biblical name with Genesis 2:11, got %+v", pi.BibleNames)
	}

	// Traditional & Simplified Chinese lookup
	tc := LookupBibleNamesByChinese(dbPath, "比遜")
	sc := LookupBibleNamesByChinese(dbPath, "比逊")
	if len(tc) == 0 || len(sc) == 0 || tc[0].NameEN != "Pishon" || sc[0].NameEN != "Pishon" {
		t.Fatalf("expected Traditional/Simplified Chinese lookup for Pishon, got tc=%+v sc=%+v", tc, sc)
	}
}
