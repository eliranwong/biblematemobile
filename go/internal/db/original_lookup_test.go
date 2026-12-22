package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOriginalNormalization(t *testing.T) {
	if got := NormalizeGreekKey("ἄνθρωπος"); got != "ανθρωποσ" {
		t.Fatalf("NormalizeGreekKey(ἄνθρωπος) = %q, want %q", got, "ανθρωποσ")
	}
	if got := NormalizeGreekKey("ἀρχῇ"); got != "αρχη" {
		t.Fatalf("NormalizeGreekKey(ἀρχῇ) = %q, want %q", got, "αρχη")
	}
	if got := NormalizeHebrewConsonants("בְּאֵידְכֶ֣ם"); got != "באידכם" {
		t.Fatalf("NormalizeHebrewConsonants(בְּאֵידְכֶ֣ם) = %q, want %q", got, "באידכם")
	}
	if got := DetectOriginalLanguage("ἄνθρωπος"); got != "greek" {
		t.Fatalf("DetectOriginalLanguage(Greek) = %q", got)
	}
	if got := DetectOriginalLanguage("בְּאֵידְכֶם"); got != "hebrew" {
		t.Fatalf("DetectOriginalLanguage(Hebrew) = %q", got)
	}
	if got := DetectOriginalLanguage("grace"); got != "" {
		t.Fatalf("DetectOriginalLanguage(English) = %q", got)
	}
}

func TestLookupOriginalWord_RealData(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	morphPath := filepath.Join(home, "biblemate", "data", "morphology.sqlite")
	lxxPath := filepath.Join(home, "biblemate", "data", "morphologyLXX.sqlite")
	if _, err := os.Stat(morphPath); err != nil {
		t.Skip("morphology.sqlite not installed")
	}

	// Greek exact word from screenshot 1: ἄνθρωπος
	grkRes, err := LookupOriginalWord(morphPath, lxxPath, "ἄνθρωπος")
	if err != nil {
		t.Fatalf("LookupOriginalWord Greek error: %v", err)
	}
	if grkRes.Language != "greek" || len(grkRes.Entries) == 0 {
		t.Fatalf("expected Greek entries for ἄνθρωπος, got %+v", grkRes)
	}
	if grkRes.Entries[0].Gloss == "" && grkRes.Entries[0].Interlinear == "" {
		t.Fatalf("expected gloss/interlinear for ἄνθρωπος, got %+v", grkRes.Entries[0])
	}

	// Hebrew prefixed word from screenshot 2: בְּאֵידְכֶם (Prov 1:26)
	hebRes, err := LookupOriginalWord(morphPath, lxxPath, "בְּאֵידְכֶם")
	if err != nil {
		t.Fatalf("LookupOriginalWord Hebrew error: %v", err)
	}
	if hebRes.Language != "hebrew" || len(hebRes.Entries) == 0 {
		t.Fatalf("expected Hebrew entries for בְּאֵידְכֶם, got %+v", hebRes)
	}
	if len(hebRes.Prefixes) != 1 || hebRes.Prefixes[0].LexicalEntry != "H9003" {
		t.Fatalf("expected prefix H9003 for בְּאֵידְכֶם, got %+v", hebRes.Prefixes)
	}
	t.Logf("Greek ἄνθρωπος -> %+v", grkRes.Entries[0])
	t.Logf("Hebrew בְּאֵידְכֶם -> prefixes=%+v, entry=%+v", hebRes.Prefixes, hebRes.Entries[0])
}
