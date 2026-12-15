package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBibleCodeRecoversGroupedMenu(t *testing.T) {
	got := bibleCode(map[string]any{
		"label": "Original languages",
		"options": []any{
			map[string]any{"label": "OLB — Literal", "value": "OLB"},
		},
	})
	if got != "OLB" {
		t.Fatalf("grouped menu code = %q", got)
	}
	if bibleCode("CUV") != "CUV" {
		t.Fatal("plain code was changed")
	}
}

func TestSanitizeHistoryBible(t *testing.T) {
	s := UserSettings{ReadingHistory: []map[string]any{{
		"b":     3,
		"c":     1,
		"v":     1,
		"bible": map[string]any{"label": "Original languages", "options": []any{map[string]any{"value": "OLB"}}},
		"label": "[object Object] Lev 1:1",
	}}}
	s.VerseComparisonBibles = []string{"NET", "OHGBi"}
	s.ReadingHistory = append(s.ReadingHistory, map[string]any{
		"bible": "ORB",
		"title": "ORB",
		"label": "ORB Gen 1",
	})
	sanitizeBibleFields(&s)
	if s.ReadingHistory[0]["bible"] != "AHGB-Lin" {
		t.Fatalf("bible = %#v", s.ReadingHistory[0]["bible"])
	}
	if s.ReadingHistory[0]["label"] != "AHGB-Lin Lev 1:1" {
		t.Fatalf("label = %#v", s.ReadingHistory[0]["label"])
	}
	if s.ReadingHistory[1]["bible"] != "AHGB" || s.ReadingHistory[1]["title"] != "AHGB" || s.ReadingHistory[1]["label"] != "AHGB Gen 1" {
		t.Fatalf("renamed reader = %#v", s.ReadingHistory[1])
	}
	if len(s.VerseComparisonBibles) != 2 || s.VerseComparisonBibles[1] != "AHGB-Int" {
		t.Fatalf("comparison = %#v", s.VerseComparisonBibles)
	}
}

func TestOriginalReadersDoNotOpenOHGB(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(home, "biblemate", "data")
	if _, err := os.Stat(filepath.Join(data, "original", "AHGB.bible")); err != nil {
		t.Skip("AHGB is not installed")
	}
	m := &Manager{
		DataDir: data,
		Bibles: map[string]ResourceEntry{
			"OHGB":  {Path: filepath.Join(data, "bibles", "OHGB.bible")},
			"OHGBi": {Path: filepath.Join(data, "bibles", "OHGBi.bible")},
		},
	}
	checks := map[string]string{
		"OHGB":     "AHGB.bible",
		"ORB":      "AHGB.bible",
		"BHS5":     "AHGB.bible",
		"OGNT":     "AHGB.bible",
		"OHGBi":    "AHGB-Int.bible",
		"OIB":      "AHGB-Int.bible",
		"OPB":      "AHGB-Par.bible",
		"ODB":      "AHGB-Dis.bible",
		"OLB":      "AHGB-Lin.bible",
		"AHGB-Lin": "AHGB-Lin.bible",
	}
	for name, file := range checks {
		got := m.GetBiblePath(name, false)
		want := filepath.Join(data, "original", file)
		if got != want || strings.Contains(got, string(filepath.Separator)+"bibles"+string(filepath.Separator)) {
			t.Fatalf("%s path = %s", name, got)
		}
	}
}

func TestBibleTitleUsesDetailsTitle(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	net := filepath.Join(home, "biblemate", "data", "bibles", "NET.bible")
	if _, err := os.Stat(net); err != nil {
		t.Skip("NET is not installed")
	}
	if got := getBibleTitle(net, "NET"); got != "Bible" {
		t.Fatalf("NET title = %q", got)
	}
	homeTitle := getBibleTitle(filepath.Join(home, "biblemate", "data", "original", "AHGB.bible"), "AHGB")
	if homeTitle != "Accord Hebrew-Greek Bible (Reader Edition)" {
		t.Fatalf("AHGB title = %q", homeTitle)
	}
}
