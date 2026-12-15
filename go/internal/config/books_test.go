package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReferenceBooksFollowTheFolder(t *testing.T) {
	dir := t.TempDir()
	m := &Manager{DataDir: dir}
	booksDir := filepath.Join(dir, "books")
	if err := os.MkdirAll(booksDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if names := m.ReferenceBookNames(false); len(names) != 0 {
		t.Fatalf("empty folder = %v", names)
	}
	if err := os.WriteFile(filepath.Join(booksDir, "Sample.book"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(booksDir, "Bible_Promises.book"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	names := m.ReferenceBookNames(false)
	if len(names) != 1 || names[0] != "Sample" {
		t.Fatalf("names = %v", names)
	}
	if err := os.Remove(filepath.Join(booksDir, "Sample.book")); err != nil {
		t.Fatal(err)
	}
	if names = m.ReferenceBookNames(false); len(names) != 0 {
		t.Fatalf("removed book still listed: %v", names)
	}
}

func TestEmptyCommentaryStaysOffTheList(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "cCambridge.commentary"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "cWesley.commentary"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := scanCommentaries(dir)
	if _, ok := got["Cambridge"]; ok {
		t.Fatal("empty commentary was listed")
	}
	wesley, ok := got["Wesley"]
	if !ok || wesley.Title == "" || wesley.Title == "Wesley" {
		t.Fatalf("Wesley = %#v", wesley)
	}
}
