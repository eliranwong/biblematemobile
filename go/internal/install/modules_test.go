package install

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClassifyDataArchive(t *testing.T) {
	cases := []struct {
		rel      string
		wantCat  string
		wantName string
		wantOpt  bool
	}{
		{"bibles/NET.bible", "bibles", "NET", false},
		{"bibles/KJV.bible", "bibles", "KJV", false},
		{"bibles/ESV.bible", "bibles", "ESV", true},
		{"commentaries/AIC.commentary", "commentaries", "AIC", false},
		{"commentaries/cCBSC.commentary", "commentaries", "cCBSC", true},
		{"books/Easton.book", "books", "Easton", true},
		{"study_titles.sqlite", "", "", false},
		{"lookup/english.sqlite", "", "", false},
	}
	for _, tc := range cases {
		cat, name, opt := ClassifyDataArchive(tc.rel)
		if cat != tc.wantCat || name != tc.wantName || opt != tc.wantOpt {
			t.Errorf("ClassifyDataArchive(%q) = (%q,%q,%v), want (%q,%q,%v)", tc.rel, cat, name, opt, tc.wantCat, tc.wantName, tc.wantOpt)
		}
	}

	if !IsLegacyVectorArchive("vectors/encyclopedia.db") {
		t.Errorf("expected vectors/encyclopedia.db to be classified as legacy vector archive")
	}
}

func TestDeleteModule(t *testing.T) {
	dir := t.TempDir()
	biblesDir := filepath.Join(dir, "bibles")
	if err := os.MkdirAll(biblesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	esv := filepath.Join(biblesDir, "ESV.bible")
	if err := os.WriteFile(esv, []byte("dummy-esv-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	net := filepath.Join(biblesDir, "NET.bible")
	if err := os.WriteFile(net, []byte("dummy-net-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Core starter module NET cannot be deleted
	if _, err := DeleteModule(dir, "bibles", "NET"); err == nil {
		t.Fatalf("expected error deleting core starter module NET")
	}

	// Optional module ESV can be deleted and returns freed bytes
	freed, err := DeleteModule(dir, "bibles", "ESV")
	if err != nil {
		t.Fatalf("DeleteModule(ESV) failed: %v", err)
	}
	if freed != int64(len("dummy-esv-bytes")) {
		t.Fatalf("unexpected freed bytes: %d", freed)
	}
	if _, err := os.Stat(esv); !os.IsNotExist(err) {
		t.Fatalf("expected ESV.bible to be removed")
	}
}
