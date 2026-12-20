package deeplink

import "testing"

func TestParseWebStyleLink(t *testing.T) {
	link, ok := Parse("biblemate://?bb=43&bc=3&bv=16&bbt=NET&tool=commentary")
	if !ok {
		t.Fatal("expected a link")
	}
	if link.Bible != "NET" || link.B != 43 || link.C != 3 || link.V != 16 || link.Tool != "Commentary" || !link.HasPassage {
		t.Fatalf("%#v", link)
	}
}

func TestParseBareQueryAndFlags(t *testing.T) {
	link, ok := Parse("biblemate://bb=1&bc=1&bv=1&l=1&d=true&s=false&lang=tc&tq=hope&tool=xrefs&fs=120&pc=%23827e67")
	if !ok {
		t.Fatal("expected a link")
	}
	if link.Layout != 1 || !link.SetDark || !link.Dark || !link.SetSync || link.Sync || link.Lang != "tc" || link.Query != "hope" || link.Tool != "Xrefs" {
		t.Fatalf("%#v", link)
	}
	if link.FontSize != 120 || link.PrimaryColor != "#827e67" {
		t.Fatalf("style %#v", link)
	}
}

func TestParseKeepsPrefaceInscriptionAndBookNote(t *testing.T) {
	preface, ok := Parse("biblemate://?bb=25&bc=0&bv=1&bbt=LXX1")
	if !ok || preface.B != 25 || preface.C != 0 || preface.V != 1 {
		t.Fatalf("preface %#v", preface)
	}
	line, ok := Parse("biblemate://?bb=27&bc=5&bv=0")
	if !ok || line.B != 27 || line.C != 5 || line.V != 0 {
		t.Fatalf("inscription %#v", line)
	}
	note, ok := Parse("biblemate://?bb=25&bc=0&bv=1&tool=notes&tc=0&tv=0")
	if !ok || note.Tool != "Notes" || note.TC != 0 || note.TV != 0 || note.C != 0 || note.V != 1 {
		t.Fatalf("book note %#v", note)
	}
	plain, ok := Parse("biblemate://?bb=43")
	if !ok || plain.B != 43 || plain.C != 1 || plain.V != 1 {
		t.Fatalf("missing chapter %#v", plain)
	}
}

func TestParseRejectsEmpty(t *testing.T) {
	if _, ok := Parse("biblemate://"); ok {
		t.Fatal("empty link should be rejected")
	}
	if _, ok := Parse("https://example.com"); ok {
		t.Fatal("unrelated url should be rejected")
	}
	if !LooksLike("biblemate://?bb=43") {
		t.Fatal("scheme should look like a link")
	}
}

func TestToolAliases(t *testing.T) {
	if ToolTitle("cross-reference") != "Xrefs" || ToolTitle("studio") != "Agents" || ToolTitle("reading_plan") != "ReadingPlan" {
		t.Fatal(ToolTitle("cross-reference"), ToolTitle("studio"), ToolTitle("reading_plan"))
	}
	if ToolTitle("reading") != "ReadingPlan" || ToolTitle("chapterindexes") != "ChapterIndex" || ToolTitle("bookindexes") != "BookIndex" {
		t.Fatal(ToolTitle("reading"), ToolTitle("chapterindexes"), ToolTitle("bookindexes"))
	}
	if ToolTitle("books") != "Books" || ToolTitle("parousia_zh") != "Parousia" || ToolTitle("agent") != "Agents" {
		t.Fatal(ToolTitle("books"), ToolTitle("parousia_zh"), ToolTitle("agent"))
	}
	if ToolTitle("chapterindex") != "ChapterIndex" || ToolTitle("readingplan") != "ReadingPlan" {
		t.Fatal("older desktop names should still open")
	}
	if ToolTitle("not-a-tool") != "" {
		t.Fatal("unknown tool should be ignored")
	}
}
