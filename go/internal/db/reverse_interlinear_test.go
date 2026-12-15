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
