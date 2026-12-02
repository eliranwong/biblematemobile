package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPartialBibleBookList(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := filepath.Join(home, "biblemate", "data", "bibles", "others", "SBLGNT.bible")
	if _, err := os.Stat(path); err != nil {
		t.Skip("SBLGNT not installed")
	}
	books, err := GetBibleBookList(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(books) != 27 || books[0] != 40 {
		t.Fatalf("SBLGNT books = %v", books)
	}
	for _, b := range books {
		if b < 40 {
			t.Fatalf("Old Testament book %d in SBLGNT", b)
		}
	}
	nrsv := filepath.Join(home, "biblemate", "data_custom", "bibles", "NRSV.bible")
	if _, err := os.Stat(nrsv); err != nil {
		return
	}
	extra, err := GetBibleBookList(nrsv)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, b := range extra {
		if b == 70 {
			found = true
		}
	}
	if !found {
		t.Fatalf("NRSV book list has no Baruch: %v", extra)
	}
}
