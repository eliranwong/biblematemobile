package parser

import "testing"

func TestPresentVerseHTML(t *testing.T) {
	if PresentVerseHTML("", "NET") != "" {
		t.Fatal("empty verse")
	}
	hidden := PresentVerseHTML(`before <hide/> after`, "NET")
	if !containsAll(hidden, `bm-restored`, "†", "before", "after") {
		t.Fatalf("hidden mark = %s", hidden)
	}
	ketiv := PresentVerseHTML(`<qere ketiv="כתב">קרי</qere>`, "NET")
	if !containsAll(ketiv, "קרי", "כתב", "bm-ketiv") {
		t.Fatalf("ketiv = %s", ketiv)
	}
	link := PresentVerseHTML(`<a href="bible://John.3.16">see</a> John`, "NET")
	if !containsAll(link, `bcv(43,3,16)`) {
		t.Fatalf("bible link = %s", link)
	}
	xref := PresentVerseHTML(`See <x>500 18:39-19:16</x> here`, "NET")
	if !containsAll(xref, `bcv(43,18,39)`, "John 18:39") {
		t.Fatalf("cross-reference = %s", xref)
	}
	broken := PresentVerseHTML("line<br>next", "NET")
	if !containsAll(broken, "line<br>next") {
		t.Fatalf("single break removed = %s", broken)
	}
	para := PresentVerseHTML("first<br><br>second", "NET")
	if !containsAll(para, "first<br><br>second") {
		t.Fatalf("double break not preserved = %s", para)
	}
	kept := PresentVerseHTML("line<br>next", "ORB")
	if !containsAll(kept, "<br>") {
		t.Fatalf("original break removed = %s", kept)
	}
	word := PresentVerseHTML(`<en id="w1">For</en>`, "NET")
	if !containsAll(word, `class="tooltip-word"`, "For") {
		t.Fatalf("word tip = %s", word)
	}
}

func containsAll(s string, parts ...string) bool {
	for _, part := range parts {
		if !contains(s, part) {
			return false
		}
	}
	return true
}

func contains(s, part string) bool {
	return len(part) == 0 || (len(s) >= len(part) && (s == part || len(s) > 0 && indexOf(s, part) >= 0))
}

func indexOf(s, part string) int {
	for i := 0; i+len(part) <= len(s); i++ {
		if s[i:i+len(part)] == part {
			return i
		}
	}
	return -1
}
