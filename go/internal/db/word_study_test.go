package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetWordStudy_RealData(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}
	morphPath := filepath.Join(home, "biblemate", "data", "morphology.sqlite")
	lxxPath := filepath.Join(home, "biblemate", "data", "morphologyLXX.sqlite")
	mapPath := filepath.Join(home, "biblemate", "data", "mapping_BHSA_LXX.sqlite")
	if _, err := os.Stat(morphPath); err != nil {
		t.Skip("morphology.sqlite not installed")
	}

	// Hebrew H2617 (chesed)
	heb, err := GetWordStudy(morphPath, lxxPath, mapPath, "H2617")
	if err != nil {
		t.Fatalf("GetWordStudy(H2617) error: %v", err)
	}
	if heb.Language != "hebrew" || heb.TotalCount == 0 || len(heb.Translations) == 0 || len(heb.Books) == 0 {
		t.Fatalf("unexpected H2617 report: %+v", heb)
	}
	t.Logf("H2617: lexeme=%s total=%d topTrans=%+v topLXX=%+v", heb.Lexeme, heb.TotalCount, heb.Translations[:minInt(3, len(heb.Translations))], heb.Equivalents[:minInt(3, len(heb.Equivalents))])

	// Greek G26 (agape)
	grk, err := GetWordStudy(morphPath, lxxPath, mapPath, "G26")
	if err != nil {
		t.Fatalf("GetWordStudy(G26) error: %v", err)
	}
	if grk.Language != "greek" || grk.TotalCount == 0 || len(grk.Translations) == 0 {
		t.Fatalf("unexpected G26 report: %+v", grk)
	}
	t.Logf("G26: lexeme=%s nt=%d lxx=%d zh=%s topTrans=%+v topMT=%+v", grk.Lexeme, grk.NTCount, grk.LXXCount, grk.ChineseGloss, grk.Translations[:minInt(3, len(grk.Translations))], grk.Equivalents[:minInt(3, len(grk.Equivalents))])
}
