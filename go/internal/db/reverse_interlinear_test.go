package db

import (
	"os"
	"strings"
	"testing"
)

func TestReverseInterlinearWords(t *testing.T) {
	home, _ := os.UserHomeDir()
	morph := home + "/biblemate/data/morphology.sqlite"
	lxx := home + "/biblemate/data/morphologyLXX.sqlite"
	if _, err := os.Stat(morph); err != nil {
		t.Skip("morphology database is not installed")
	}
	got := map[string]string{}
	for _, w := range ReverseInterlinearWords(morph, lxx, 1, 1) {
		got[w.ID] = w.Word
	}
	if !strings.Contains(got["wh1"], "ב") || !strings.Contains(got["wl1"], "ν") {
		t.Fatalf("Genesis 1 forms wh1=%q wl1=%q", got["wh1"], got["wl1"])
	}
	nt := map[string]string{}
	for _, w := range ReverseInterlinearWords(morph, lxx, 40, 1) {
		nt[w.ID] = w.Word
	}
	if !strings.Contains(nt["w1"], "Β") {
		t.Fatalf("Matthew 1:1 w1 = %q", nt["w1"])
	}
}

func TestOriginalReverseGlosses(t *testing.T) {
	home, _ := os.UserHomeDir()
	morph := home + "/biblemate/data/morphology.sqlite"
	lxx := home + "/biblemate/data/morphologyLXX.sqlite"
	if _, err := os.Stat(morph); err != nil {
		t.Skip("morphology database is not installed")
	}
	heb := map[string]string{}
	for _, w := range ReverseInterlinearGlosses(morph, 1, 1, "wh", "Translation", "") {
		heb[w.ID] = w.Word
	}
	if heb["wh1"] != "In" || !strings.Contains(heb["wh2"], "beginning") || heb["wh5"] != "" {
		t.Fatalf("AHGB Genesis glosses wh1=%q wh2=%q wh5=%q", heb["wh1"], heb["wh2"], heb["wh5"])
	}
	greek := map[string]string{}
	for _, w := range ReverseInterlinearGlosses(morph, 40, 1, "w", "Translation", "") {
		greek[w.ID] = w.Word
	}
	if !strings.Contains(greek["w1"], "record") {
		t.Fatalf("AHGB Matthew gloss w1 = %q", greek["w1"])
	}
	main := map[string]string{}
	for _, w := range ReverseInterlinearGlosses(lxx, 1, 1, "wl", "RefinedTranslation", "main") {
		main[w.ID] = w.Word
	}
	if main["wl1"] != "In" || main["wl3"] != "made" || main["wl4"] != "" {
		t.Fatalf("ARLXX glosses wl1=%q wl3=%q wl4=%q", main["wl1"], main["wl3"], main["wl4"])
	}
	alt := map[string]string{}
	for _, w := range ReverseInterlinearGlosses(lxx, 6, 15, "wl", "RefinedTranslation", "alternate") {
		alt[w.ID] = w.Word
	}
	if alt["wl139410"] != "Kabseel" {
		t.Fatalf("ARLXX-a gloss wl139410 = %q", alt["wl139410"])
	}
}
