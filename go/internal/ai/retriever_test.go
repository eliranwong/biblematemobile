package ai

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseDirectCommand(t *testing.T) {
	spec, args, ok := ParseDirectCommand("  /Bible NET John 3:16 ")
	if !ok || spec.script != "bible/bible_retriever.py" || strings.Join(args, " ") != "NET John 3:16" {
		t.Fatalf("spec=%+v args=%v ok=%v", spec, args, ok)
	}
	if _, _, ok := ParseDirectCommand("explain John 3:16"); ok {
		t.Fatal("a plain question was treated as a lookup")
	}
	if _, _, ok := ParseDirectCommand("/unknown John"); ok {
		t.Fatal("an unknown slash command should stay with the CLI")
	}
	spec, _, ok = ParseDirectCommand("/chapter-summary John 3")
	if !ok || spec.script != "chapter-summary/chapter_summary_retriever.py" {
		t.Fatalf("summary spec=%+v", spec)
	}
	spec, args, ok = ParseDirectCommand("/testimony")
	if !ok || spec.script != "testimony/testimony_retriever.py" || len(args) != 0 {
		t.Fatalf("testimony spec=%+v args=%v", spec, args)
	}
}

func TestBibleRetrieverJohn(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	workspace := filepath.Join(home, "biblemate")
	script := filepath.Join(workspace, ".agents", "skills", "bible", "bible_retriever.py")
	if _, err := os.Stat(script); err != nil {
		t.Skip("workspace retriever not installed")
	}
	text, direct, err := NewClient().RunLocalRetriever(context.Background(), workspace, "/bible NET John 3:16")
	if err != nil || !direct || !strings.Contains(strings.ToLower(text), "loved") {
		sample := text
		if len(sample) > 400 {
			sample = sample[:400]
		}
		t.Fatalf("direct=%v err=%v text=%s", direct, err, sample)
	}
}

func TestTestimonyListsLocalStories(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	workspace := filepath.Join(home, "biblemate")
	script := filepath.Join(workspace, ".agents", "skills", "testimony", "testimony_retriever.py")
	if _, err := os.Stat(script); err != nil {
		t.Skip("workspace retriever not installed")
	}
	text, direct, err := NewClient().RunLocalRetriever(context.Background(), workspace, "/testimony")
	if err != nil || !direct || !strings.Contains(text, "Available Historical Testimonies") {
		sample := text
		if len(sample) > 400 {
			sample = sample[:400]
		}
		t.Fatalf("direct=%v err=%v text=%s", direct, err, sample)
	}
}
