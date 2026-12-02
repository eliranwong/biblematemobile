package parser

import (
	"strings"
	"testing"
)

func TestChapterHTMLToMarkdown(t *testing.T) {
	in := `<verse><u><b>Conversation with Nicodemus</b></u><br><br><vid id="v43.3.1" onclick="luV(1)">1</vid> Now a man</verse>`
	got := ChapterHTMLToMarkdown(in)
	if !strings.Contains(got, "### Conversation with Nicodemus") {
		t.Fatalf("heading missing: %s", got)
	}
	if !strings.Contains(got, "**1** Now a man") {
		t.Fatalf("verse missing: %s", got)
	}
	if strings.Contains(got, "<") {
		t.Fatalf("tags left behind: %s", got)
	}
}
