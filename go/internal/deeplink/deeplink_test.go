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
