package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSearchStudyFuzzy(t *testing.T) {
	home, _ := os.UserHomeDir()
	titlesDB := filepath.Join(home, "biblemate", "data", "study_titles.sqlite")
	englishDB := filepath.Join(home, "biblemate", "data", "lookup", "english.sqlite")
	if _, err := os.Stat(titlesDB); err != nil {
		t.Skip("study_titles.sqlite not installed")
	}

	cases := []struct {
		table string
		query string
		want  string
	}{
		{"Dictionary", "Abarham", "Abraham"},
		{"Dictionary", "Nebuchadnezer", "Nebuchadnezzar"},
		{"Dictionary", "Melchisedek", "Melchizedek"},
		{"Dictionary", "Justificaton", "Justification"},
		{"ISB", "Cesarea", "Caesarea"},
		{"exlbp", "Abarham", "Abraham"},
		{"exlbl", "Jeruslem", "Jerusalem"},
	}

	for _, tc := range cases {
		hits := SearchStudyFuzzy(titlesDB, tc.table, englishDB, tc.query, 8)
		if len(hits) == 0 {
			t.Fatalf("SearchStudyFuzzy(%s, %q) returned 0 hits", tc.table, tc.query)
		}
		found := false
		for _, h := range hits {
			if strings.Contains(strings.ToLower(h.Title), strings.ToLower(tc.want)) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("SearchStudyFuzzy(%s, %q): expected title containing %q, got %+v", tc.table, tc.query, tc.want, hits)
		}
	}
}

func TestSearchBibleSmart(t *testing.T) {
	home, _ := os.UserHomeDir()
	bibleDB := filepath.Join(home, "biblemate", "data", "bibles", "NET.bible")
	englishDB := filepath.Join(home, "biblemate", "data", "lookup", "english.sqlite")
	if _, err := os.Stat(bibleDB); err != nil {
		t.Skip("NET.bible not installed")
	}

	// John 11:35 ("Jesus wept") should be found even when searching base lemma "Jesus weep"
	refs := SearchBibleSmart(bibleDB, englishDB, "Jesus weep", 20, nil)
	if len(refs) == 0 {
		t.Fatalf("SearchBibleSmart(Jesus weep) returned 0 results")
	}
	foundJohn1135 := false
	for _, r := range refs {
		if r.Book == 43 && r.Chapter == 11 && r.Verse == 35 {
			foundJohn1135 = true
			break
		}
	}
	if !foundJohn1135 {
		t.Errorf("SearchBibleSmart(Jesus weep): expected John 11:35 in top 20, got %+v", refs[:min(5, len(refs))])
	}

	// "love your enemies" should surface Matthew 5:44 or Luke 6:27
	refs2 := SearchBibleSmart(bibleDB, englishDB, "love your enemies", 10, nil)
	if len(refs2) == 0 {
		t.Fatalf("SearchBibleSmart(love your enemies) returned 0 results")
	}
	foundEnemy := false
	for _, r := range refs2 {
		if (r.Book == 40 && r.Chapter == 5 && r.Verse == 44) || (r.Book == 42 && r.Chapter == 6 && (r.Verse == 27 || r.Verse == 35)) {
			foundEnemy = true
			break
		}
	}
	if !foundEnemy {
		t.Errorf("SearchBibleSmart(love your enemies): expected Matt 5:44 or Luke 6:27/35, got %+v", refs2)
	}
}

func TestExpandChineseMoedictTerms(t *testing.T) {
	home, _ := os.UserHomeDir()
	zhDB := filepath.Join(home, "biblemate", "data", "lookup", "chinese.sqlite")
	if _, err := os.Stat(zhDB); err != nil {
		t.Skip("chinese.sqlite not installed")
	}
	conn, err := OpenReadOnly(zhDB)
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]float64{}
	expandChineseMoedictTerms(conn, "慈愛", func(term string, w float64) {
		if cur, ok := got[term]; !ok || w > cur {
			got[term] = w
		}
	})
	if len(got) == 0 {
		t.Fatalf("expected TC/SC or MOEDict synonym expansions for 慈愛, got empty map")
	}
	if _, ok := got["慈爱"]; !ok {
		t.Errorf("expected Simplified counterpart 慈爱 in %+v", got)
	}
}
