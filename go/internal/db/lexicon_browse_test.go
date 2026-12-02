package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStudyBrowsePages(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := filepath.Join(home, "biblemate", "data", "vectors", "dictionary.db")
	if _, err := os.Stat(path); err != nil {
		t.Skip("dictionary index not installed")
	}
	page := ListStudyTitles(path, "Dictionary", 0, 5)
	if len(page) != 5 || page[0].Path == "" {
		t.Fatalf("first page = %+v", page)
	}
	next := ListStudyTitles(path, "Dictionary", 5, 5)
	if len(next) != 5 || next[0].Path == page[0].Path {
		t.Fatalf("second page = %+v first %s", next, page[0].Path)
	}
	enc := filepath.Join(home, "biblemate", "data", "vectors", "encyclopedia.db")
	if _, err := os.Stat(enc); err != nil {
		return
	}
	isb := ListStudyTitles(enc, "ISB", 0, 3)
	if len(isb) != 3 {
		t.Fatalf("ISB page = %+v", isb)
	}
}

func TestLexiconBrowsePages(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := filepath.Join(home, "biblemate", "data", "lexicons", "TBESH.lexicon")
	if _, err := os.Stat(path); err != nil {
		t.Skip("Hebrew lexicon not installed")
	}
	page := ListLexiconTopics(path, "", 0, 5)
	if len(page) != 5 || page[0].Topic == "" {
		t.Fatalf("first page = %+v", page)
	}
	next := ListLexiconTopics(path, "", 5, 5)
	if len(next) != 5 || next[0].Topic == page[0].Topic {
		t.Fatalf("second page = %+v first %s", next, page[0].Topic)
	}
	filtered := ListLexiconTopics(path, "H1", 0, 20)
	if len(filtered) == 0 {
		t.Fatal("expected topics starting with H1")
	}
	for _, hit := range filtered {
		if !strings.HasPrefix(strings.ToUpper(hit.Topic), "H1") {
			t.Fatalf("topic %s does not start with H1", hit.Topic)
		}
	}
}
