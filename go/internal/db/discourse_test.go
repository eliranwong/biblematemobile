package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInjectDiscourseVerseText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "NET.bible")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Verses (Book INT, Chapter INT, Verse INT, Scripture TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO Verses VALUES (43,3,1,'There was a man'), (43,3,16,'For God so loved')`); err != nil {
		t.Fatal(err)
	}
	conn.Close()

	in := `<verse><vid id="v43.3.1" onclick="luV(1)">1</vid> <trans></trans>mid<verse><vid id="v43.3.16" onclick="luV(16)">16</vid> <trans></trans>`
	got := InjectOriginalDiscourseVerses(in, path, 43, 3)
	if !strings.Contains(got, "<trans>There was a man</trans>") || !strings.Contains(got, "<trans>For God so loved</trans>") || strings.Contains(got, "<trans></trans>") {
		t.Fatalf("got %s", got)
	}
	wrapped := WrapDiscourseTranslation(got + `<div class='e'>clause</div>`)
	if !strings.Contains(wrapped, "<txt><trans>There was a man</trans>") || !strings.Contains(wrapped, "</txt><div class='e'>") {
		t.Fatalf("wrapped %s", wrapped)
	}
}

func TestJohnDiscourseUsesTranslation(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	odb := filepath.Join(home, "biblemate", "data", "original", "AHGB-Dis.bible")
	net := filepath.Join(home, "biblemate", "data", "bibles", "NET.bible")
	if _, err := os.Stat(odb); err != nil {
		t.Skip(err)
	}
	chapter, err := GetBibleChapter(odb, 43, 3)
	if err != nil {
		t.Fatal(err)
	}
	got := InjectOriginalDiscourseVerses(chapter, net, 43, 3)
	if strings.Contains(got, "<trans></trans>") {
		t.Fatal("an empty translation slot remains in John 3")
	}
	if !strings.Contains(got, "Nicodemus") {
		t.Fatal("John 3:1 translation was not inserted")
	}
}
