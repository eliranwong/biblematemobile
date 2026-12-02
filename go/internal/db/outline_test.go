package db

import (
	"os"
	"strings"
	"testing"
)

func TestPromiseOutlineOpens(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/books/Bible_Promises.book"
	if _, err := os.Stat(path); err != nil {
		t.Skip("promise outline is not installed")
	}
	chapters := FetchBookChapters(path)
	if len(chapters) < 2 || chapters[0].Title == "" {
		t.Fatalf("promise chapters = %+v", chapters)
	}
	html := FetchBookContent(path, chapters[0].ID, false)
	if !strings.Contains(html, "emitEvent") || !strings.Contains(html, "promise") {
		t.Fatalf("promise outline lost its links: %.180s", html)
	}
}
