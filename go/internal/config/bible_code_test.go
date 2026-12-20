package config

import (
	"encoding/json"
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
		"OHGB":        "AHGB.bible",
		"ORB":         "AHGB.bible",
		"BHS5":        "AHGB.bible",
		"OGNT":        "AHGB.bible",
		"OHGBi":       "AHGB-Int.bible",
		"OIB":         "AHGB-Int.bible",
		"OPB":         "AHGB-Par.bible",
		"ODB":         "AHGB-Dis.bible",
		"OLB":         "AHGB-Lin.bible",
		"AHGB-Lin":    "AHGB-Lin.bible",
		"LXX":         "ARLXX.bible",
		"LXX-a":       "ARLXX-a.bible",
		"LXX-int":     "ARLXX-Int.bible",
		"LXX-int-a":   "ARLXX-Int-a.bible",
		"ARLXX":       "ARLXX.bible",
		"ARLXX-Par":   "ARLXX-Par.bible",
		"ARLXX-Par-a": "ARLXX-Par-a.bible",
	}
	for name, file := range checks {
		got := m.GetBiblePath(name, false)
		want := filepath.Join(data, "original", file)
		if got != want || strings.Contains(got, string(filepath.Separator)+"bibles"+string(filepath.Separator)) {
			t.Fatalf("%s path = %s", name, got)
		}
	}
}

func TestLiteralSeptuagintAudioUsesTheTranslation(t *testing.T) {
	m := &Manager{Bibles: map[string]ResourceEntry{
		"ABT-LXX-L":   {Path: "/data/bibles/ABT-LXX-L.bible"},
		"ABT-LXX-L-a": {Path: "/data/bibles/ABT-LXX-L-a.bible"},
	}}
	if got := m.GetBiblePath("ABT-LXX-literal", false); got != "/data/bibles/ABT-LXX-L.bible" {
		t.Fatalf("literal audio text = %s", got)
	}
	if got := m.GetBiblePath("ABT-LXX-L", false); got != "/data/bibles/ABT-LXX-L.bible" {
		t.Fatalf("literal translation = %s", got)
	}
	if got := m.GetBiblePath("ABT-LXX-literal-a", false); got != "/data/bibles/ABT-LXX-L-a.bible" {
		t.Fatalf("alternate literal audio text = %s", got)
	}
	audio, text, ok := LiteralSeptuagint("ABT-LXX-L-a")
	if !ok || audio != "ABT-LXX-literal-a" || text != "ABT-LXX-L-a" {
		t.Fatalf("module = %s %s %v", audio, text, ok)
	}
}

func TestMarvelSeptuagintAudio(t *testing.T) {
	if SeptuagintAudioModule("LXX1") != "LXX" || SeptuagintAudioModule("LXX1i") != "LXX" {
		t.Fatal("LXX1 plays the main Septuagint recording")
	}
	if SeptuagintAudioModule("LXX2") != "LXX-a" || SeptuagintAudioModule("LXX2i") != "LXX-a" {
		t.Fatal("LXX2 plays the alternate Septuagint recording")
	}
	if SeptuagintAudioModule("ARLXX") != "LXX" || SeptuagintAudioModule("ARLXX-a") != "LXX-a" {
		t.Fatal("reader audio changed")
	}
	if IsSeptuagintReader("LXX1") || IsSeptuagintReader("LXX2") {
		t.Fatal("the marvel files are not original-folder readers")
	}
}

func TestOthersBiblesReplaceEmptyFiles(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(home, "biblemate", "data", "bibles")
	if _, err := os.Stat(filepath.Join(dir, "others", "LXX2i.bible")); err != nil {
		t.Skip("optional Bibles are not installed")
	}
	got := scanBibles(dir)
	for _, abb := range []string{"LXX1", "LXX1i", "LXX2", "LXX2i", "SBLGNT", "SBLGNTl", "ISV"} {
		entry, ok := got[abb]
		if !ok {
			t.Fatalf("%s missing", abb)
		}
		if !strings.Contains(entry.Path, string(filepath.Separator)+"others"+string(filepath.Separator)) {
			t.Fatalf("%s path = %s", abb, entry.Path)
		}
	}
	if net, ok := got["NET"]; ok && strings.Contains(net.Path, string(filepath.Separator)+"others"+string(filepath.Separator)) {
		t.Fatalf("NET path = %s", net.Path)
	}
	if got["LXX2i"].Title == "" || got["LXX2i"].Title == "LXX2i" {
		t.Fatalf("LXX2i title = %q", got["LXX2i"].Title)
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

func TestMissingMenuTogglesDefaultOn(t *testing.T) {
	raw := []byte(`{"dark_mode":true}`)
	var fresh UserSettings
	if err := json.Unmarshal(raw, &fresh); err != nil {
		t.Fatal(err)
	}
	fillMissingMenuToggles(raw, &fresh)
	if !fresh.ShowAhgbBibles || fresh.ShowArlxxBibles || fresh.ShowArlxxABibles || !fresh.Sync || !fresh.ShowTabs {
		t.Fatalf("missing toggles = ahgb %v arlxx %v arlxx-a %v sync %v tabs %v", fresh.ShowAhgbBibles, fresh.ShowArlxxBibles, fresh.ShowArlxxABibles, fresh.Sync, fresh.ShowTabs)
	}
	off := []byte(`{"show_ahgb_bibles":false,"show_arlxx_bibles":false,"show_arlxx_a_bibles":false}`)
	var saved UserSettings
	if err := json.Unmarshal(off, &saved); err != nil {
		t.Fatal(err)
	}
	fillMissingMenuToggles(off, &saved)
	if saved.ShowAhgbBibles || saved.ShowArlxxBibles || saved.ShowArlxxABibles || !saved.Sync || !saved.ShowTabs {
		t.Fatalf("saved off toggles were turned on, sync %v tabs %v", saved.Sync, saved.ShowTabs)
	}
	offSync := []byte(`{"sync":false}`)
	var kept UserSettings
	if err := json.Unmarshal(offSync, &kept); err != nil {
		t.Fatal(err)
	}
	fillMissingMenuToggles(offSync, &kept)
	if kept.Sync || !kept.ShowTabs {
		t.Fatal("saved sync off was turned on, or tabs were hidden")
	}
	hidden := []byte(`{"show_tabs":false}`)
	var hiddenTabs UserSettings
	if err := json.Unmarshal(hidden, &hiddenTabs); err != nil {
		t.Fatal(err)
	}
	fillMissingMenuToggles(hidden, &hiddenTabs)
	if hiddenTabs.ShowTabs {
		t.Fatal("saved hidden tabs were turned on")
	}
}

func TestClausePathOrFallsBack(t *testing.T) {
	m := &Manager{
		Clauses: map[string]string{
			"KJV": "/clauses/KJV.clause",
			"NET": "/clauses/NET.clause",
			"CUV": "/clauses/CUV.clause",
		},
	}
	if got := m.ClausePathOr("CUV", "KJV", false); got != "/clauses/CUV.clause" {
		t.Fatalf("installed clause = %q", got)
	}
	if got := m.ClausePathOr("WEB", "KJV", false); got != "/clauses/KJV.clause" {
		t.Fatalf("missing clause fallback = %q", got)
	}
	if got := m.ClausePathOr("WEB", "NET", false); got != "/clauses/NET.clause" {
		t.Fatalf("second line fallback = %q", got)
	}
	if got := m.ClausePathOr("WEB", "ASV", false); got != "" {
		t.Fatalf("missing fallback = %q", got)
	}
}
