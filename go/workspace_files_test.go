package mobileapp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkspaceTreeAndEdit(t *testing.T) {
	root := t.TempDir()
	study := filepath.Join(root, "biblemate")
	if err := os.MkdirAll(study, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(study, "2026-hope.md"), []byte("# Hope\n\nA study."), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "guide.md"), []byte("guide"), 0o644); err != nil {
		t.Fatal(err)
	}
	nodes := listWorkspaceTree(root)
	if len(nodes) == 0 || nodes[0].ID != "biblemate" {
		t.Fatalf("tree = %+v", nodes)
	}
	doc, err := readWorkspaceDoc(root, "biblemate/2026-hope.md")
	if err != nil || !strings.Contains(doc.Text, "A study.") {
		t.Fatalf("read = %+v %v", doc, err)
	}
	if err := saveWorkspaceMarkdown(root, "biblemate/2026-hope.md", "# Hope\n\nEdited."); err != nil {
		t.Fatal(err)
	}
	doc, err = readWorkspaceDoc(root, "biblemate/2026-hope.md")
	if err != nil || !strings.Contains(doc.Text, "Edited.") {
		t.Fatalf("saved = %+v %v", doc, err)
	}
	if err := saveWorkspaceMarkdown(root, "docs/guide.md", "no"); err == nil {
		t.Fatal("docs should stay read-only")
	}
	if _, err := readWorkspaceDoc(root, "../secret.md"); err == nil {
		t.Fatal("path escape should fail")
	}
}

func TestAgentReplyLinks(t *testing.T) {
	psalm, err := resolveAgentLink("", "Psalm%20121%3A3%E2%80%934", "Psalm 121:3–4", "eng")
	if err != nil || psalm.Kind != "bible" || psalm.Book != 19 || psalm.Chapter != 121 || psalm.Verse != 3 {
		t.Fatalf("psalm range = %+v %v", psalm, err)
	}
	one, err := resolveAgentLink("", "https://example.com/psalm", "Psalm 4:8", "tc")
	if err != nil || one.Kind != "bible" || one.Book != 19 || one.Chapter != 4 || one.Verse != 8 {
		t.Fatalf("psalm 4 = %+v %v", one, err)
	}
	scheme, err := resolveAgentLink("", "bible://Psa.4.8", "4:8", "eng")
	if err != nil || scheme.Kind != "bible" || scheme.Chapter != 4 || scheme.Verse != 8 {
		t.Fatalf("scheme = %+v %v", scheme, err)
	}
	web, err := resolveAgentLink("", "https://example.com/note", "read this", "eng")
	if err != nil || web.Kind != "url" || web.URL != "https://example.com/note" {
		t.Fatalf("url = %+v %v", web, err)
	}

	root := t.TempDir()
	dir := filepath.Join(root, "biblemate")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	body := []byte("# Evening prayer")
	name := "2026-11-30-00-26-52_evening_prayer.md"
	if err := os.WriteFile(filepath.Join(dir, name), body, 0o644); err != nil {
		t.Fatal(err)
	}
	file, err := resolveAgentLink(root, "biblemate/"+name, "biblemate/"+name, "eng")
	if err != nil || file.Kind != "file" || file.Path != "biblemate/"+name || !strings.Contains(file.Text, "Evening prayer") {
		t.Fatalf("study file = %+v %v", file, err)
	}
}

func TestAgentFileLink(t *testing.T) {
	root := t.TempDir()
	notes := filepath.Join(root, "notes")
	if err := os.MkdirAll(notes, 0o755); err != nil {
		t.Fatal(err)
	}
	body := []byte("# Note\n\nOpened from a reply.")
	if err := os.WriteFile(filepath.Join(notes, "hope.md"), body, 0o644); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte("outside"), 0o644); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	homeFile := filepath.Join(home, "biblemate", "notes", "tilde.md")
	if err := os.MkdirAll(filepath.Dir(homeFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(homeFile, []byte("tilde"), 0o644); err != nil {
		t.Fatal(err)
	}

	doc, err := readAgentFileLink(root, "notes/hope.md")
	if err != nil || doc.Path != "notes/hope.md" || !strings.Contains(doc.Text, "Opened from a reply.") {
		t.Fatalf("relative = %+v %v", doc, err)
	}
	doc, err = readAgentFileLink(root, "./notes/hope.md#section")
	if err != nil || doc.Path != "notes/hope.md" {
		t.Fatalf("dotted = %+v %v", doc, err)
	}
	doc, err = readAgentFileLink(root, outside)
	if err != nil || doc.Path != outside || !strings.Contains(doc.Text, "outside") {
		t.Fatalf("absolute = %+v %v", doc, err)
	}
	doc, err = readAgentFileLink(root, "file://"+outside)
	if err != nil || doc.Text != "outside" {
		t.Fatalf("file url = %+v %v", doc, err)
	}
	if _, err := readAgentFileLink(root, "../secret.md"); err == nil {
		t.Fatal("a relative path should stay inside ~/biblemate")
	}
	if _, err := readAgentFileLink(root, "https://example.com/note.md"); err == nil {
		t.Fatal("an online address is not a workspace file")
	}
	rel, full, err := resolveAgentFile(filepath.Join(home, "biblemate"), "~/biblemate/notes/tilde.md", home)
	if err != nil || rel != "notes/tilde.md" || full != homeFile {
		t.Fatalf("tilde = %s %s %v", rel, full, err)
	}
}

func TestTimelineImagePath(t *testing.T) {
	got, err := timelineImagePath("/data", "patriarchs.png")
	if err != nil || !strings.HasSuffix(got, filepath.Join("books", "Timelines", "patriarchs.png")) {
		t.Fatalf("path = %s %v", got, err)
	}
	if _, err := timelineImagePath("/data", "../secret.png"); err == nil {
		t.Fatal("a path outside Timelines should fail")
	}
}
