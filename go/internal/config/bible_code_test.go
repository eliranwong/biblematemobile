package config

import "testing"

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
	sanitizeBibleFields(&s)
	if s.ReadingHistory[0]["bible"] != "OLB" {
		t.Fatalf("bible = %#v", s.ReadingHistory[0]["bible"])
	}
	if s.ReadingHistory[0]["label"] != "OLB Lev 1:1" {
		t.Fatalf("label = %#v", s.ReadingHistory[0]["label"])
	}
}
