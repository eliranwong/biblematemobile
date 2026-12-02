package api

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"BibleMateMobile/internal/config"
)

func TestStudyMarkdownKeepsEntryID(t *testing.T) {
	html := `<ref onclick="lex('G427')"><grk>ἄνευ</grk></ref> <ref onclick="gk('G0001')">G1</ref> <gloss>father</gloss>`
	out := studyMarkdown(html)
	if !strings.Contains(out, "[`G427`]") || !strings.Contains(out, "[`G0001`]") || !strings.Contains(out, "`father`") {
		t.Fatalf("entry id or gloss missing: %s", out)
	}
	if strings.Contains(out, "<grk>") || strings.Contains(out, "<gloss>") {
		t.Fatalf("tags remain: %s", out)
	}
}

func TestRefineToolMarkdown(t *testing.T) {
	out := refineToolMarkdown("See H7225 next\n1 (noun)\n(John 3:16) For God")
	if !strings.Contains(out, "[`H7225`]") || !strings.Contains(out, "- `1` (`noun`)") || !strings.Contains(out, "- (`John 3:16`)") {
		t.Fatalf("markdown refine missing: %s", out)
	}
}

func TestAPIHelpAndResources(t *testing.T) {
	cfg := config.NewManager()
	eng := NewEngine(cfg)
	help := eng.Execute(".help", "eng", true)
	if !strings.Contains(help, "verses:::") || !strings.Contains(help, ".resources") {
		t.Fatalf("help missing: %s", help)
	}
	res := eng.Execute(".resources", "eng", true)
	if !strings.Contains(res, "bibleListAbb") || !strings.Contains(res, "lexiconList") {
		t.Fatalf("resources missing: %s", res)
	}
}

func TestAPIQueryWithLocalData(t *testing.T) {
	cfg := config.NewManager()
	netPath := filepath.Join(cfg.DataDir, "bibles", "NET.bible")
	if _, err := os.Stat(netPath); err != nil {
		t.Skip("NET.bible not present in ~/biblemate/data; skipping live DB test")
	}

	eng := NewEngine(cfg)
	out := eng.Execute("verses:::NET:::John 3:16", "eng", true)
	if !strings.Contains(out, "John 3:16") {
		t.Fatalf("expected John 3:16 in output, got: %s", out)
	}

	morph := eng.Execute("morphology:::John 3:16", "eng", true)
	if !strings.Contains(morph, "Morphology") {
		t.Fatalf("expected Morphology header, got: %s", morph)
	}

	plural := eng.Execute("lexicons:::H1", "eng", true)
	singular := eng.Execute("lexicon:::H1", "eng", true)
	if plural != singular {
		t.Fatalf("lexicon alias diverged:\nplural: %s\nsingular: %s", plural, singular)
	}
}
