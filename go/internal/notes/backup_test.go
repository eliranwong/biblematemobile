package notes

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestNotesBackupRoundTrip(t *testing.T) {
	dir := t.TempDir()
	src := NewStore(dir)
	if err := src.SaveNote(43, 3, 16, "For God so loved"); err != nil {
		t.Fatal(err)
	}
	if err := src.SaveNotepad("scratch"); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	n, err := src.WriteBackup(&buf)
	if err != nil || n != 2 {
		t.Fatalf("backup notes=%d err=%v", n, err)
	}

	dst := NewStore(filepath.Join(dir, "restored"))
	got, err := dst.ImportFile("biblemate_notes.zip", buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if got != 2 {
		t.Fatalf("imported %d", got)
	}
	if dst.GetNote(43, 3, 16) != "For God so loved" || dst.GetNotepad() != "scratch" {
		t.Fatalf("note %q notepad %q", dst.GetNote(43, 3, 16), dst.GetNotepad())
	}

	web := []byte(`{"verse_id":"1_1_1","content":"In the beginning"}`)
	one, err := dst.ImportFile("1_1_1.json", web)
	if err != nil || one != 1 || dst.GetNote(1, 1, 1) != "In the beginning" {
		t.Fatalf("json import n=%d err=%v text=%q", one, err, dst.GetNote(1, 1, 1))
	}
	if _, err := os.Stat(filepath.Join(dir, "restored", "1_1_1.md")); err != nil {
		t.Fatal(err)
	}
}

func TestApocryphaNoteID(t *testing.T) {
	dir := t.TempDir()
	src := NewStore(dir)
	if err := src.SaveNote(70, 1, 1, "Baruch opens"); err != nil {
		t.Fatal(err)
	}
	n, err := src.ImportFile("70_1_1.md", []byte("Baruch opens"))
	if err != nil || n != 1 || src.GetNote(70, 1, 1) == "" {
		t.Fatalf("import n=%d err=%v text=%q", n, err, src.GetNote(70, 1, 1))
	}
}

func TestListSeesANoteWrittenBesideTheApp(t *testing.T) {
	dir := t.TempDir()
	src := NewStore(dir)
	path := filepath.Join(dir, "43_3_16.md")
	if err := os.WriteFile(path, []byte("loved"), 0644); err != nil {
		t.Fatal(err)
	}
	if !hasString(src.ListAllNotes(), "43_3_16") {
		t.Fatal("list missed a note written beside the app")
	}
	if !hasString(src.GetChapterNotesVerses(43, 3), "16") {
		t.Fatal("chapter marks missed the note")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if hasString(src.ListAllNotes(), "43_3_16") {
		t.Fatal("removed note is still listed")
	}
	if hasString(src.GetChapterNotesVerses(43, 3), "16") {
		t.Fatal("removed note is still marked")
	}
}

func hasString(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func TestSearchNoteText(t *testing.T) {
	dir := t.TempDir()
	src := NewStore(dir)
	if err := src.SaveNote(43, 3, 16, "For God so loved the world"); err != nil {
		t.Fatal(err)
	}
	if err := src.SaveNote(1, 1, 1, "In the beginning"); err != nil {
		t.Fatal(err)
	}
	if err := src.SaveNotepad("a private scratch about mercy"); err != nil {
		t.Fatal(err)
	}
	hits := src.SearchText("loved", 10)
	if len(hits) != 1 || hits[0].Key != "43_3_16" || hits[0].Snippet == "" {
		t.Fatalf("loved hits = %+v", hits)
	}
	if src.SearchText("x", 10) != nil {
		t.Fatal("one letter should not search")
	}
	pad := src.SearchText("mercy", 10)
	if len(pad) != 1 || pad[0].Key != "notepad" {
		t.Fatalf("notepad hits = %+v", pad)
	}
}
