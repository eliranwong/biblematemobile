package db

import (
	"os"
	"strings"
	"testing"
)

func TestInjectLXXParallelClauses(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	path := home + "/biblemate/data/clauses_lxx/ABT-LXX.clause"
	literal := home + "/biblemate/data/clauses_lxx/ABT-LXX-L.clause"
	if _, err := os.Stat(path); err != nil {
		t.Skip("Septuagint clauses are not installed")
	}
	in := `<cl id="c0"><div class="cltrans"><cit>greek</cit><trans1></trans1><trans2></trans2></div></cl>`
	got := InjectLXXParallelClauses(in, path, literal, 1, 1)
	if !strings.Contains(got, "<trans1><en id=\"wl1\">In</en>") || !strings.Contains(got, "<trans2><en id=\"wl1\">In</en>") {
		t.Fatalf("genesis clause 0 was not filled: %s", got)
	}
	if strings.Contains(got, "<trans1></trans1>") {
		t.Fatalf("empty slot remained: %s", got)
	}
	bible := home + "/biblemate/data/original/ARLXX-Par.bible"
	conn, err := OpenReadOnly(bible)
	if err != nil {
		t.Fatal(err)
	}
	var scripture string
	if err := conn.QueryRow("SELECT Scripture FROM Bible WHERE Book=1 AND Chapter=1").Scan(&scripture); err != nil {
		t.Fatal(err)
	}
	filled := InjectLXXParallelClauses(scripture, path, literal, 1, 1)
	if !strings.Contains(filled, `<trans1><en id="wl1">In</en>`) || strings.Contains(filled, "<trans1></trans1>") {
		t.Fatal("Genesis 1 in ARLXX-Par did not receive the clause translation")
	}
}
