package api

import (
	"strings"
	"testing"
)

func TestChronologyQueryIsLiteral(t *testing.T) {
	e := &Engine{}
	all := e.getChronology("")
	broken := e.getChronology("(?")
	if broken == all {
		t.Fatal("an invalid pattern returned every chronology event")
	}
	acts := e.getChronology("Acts")
	if !strings.Contains(acts, "Acts") {
		t.Fatalf("Acts search = %s", acts)
	}
}
