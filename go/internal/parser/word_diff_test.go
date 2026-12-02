package parser

import (
	"strings"
	"testing"
)

func TestWordDiffHTML(t *testing.T) {
	same := WordDiffHTML("For God so loved the world", "For God loved the world")
	if strings.Contains(same, "bm-word-diff") {
		t.Fatalf("a deleted word should not mark the other text: %s", same)
	}
	if same != "For God loved the world" {
		t.Fatalf("equal words = %s", same)
	}
	changed := WordDiffHTML("For God so loved the world", "For God so loves the world")
	if !strings.Contains(changed, `<span class="bm-word-diff">loves</span>`) {
		t.Fatalf("replaced word was not marked: %s", changed)
	}
	if strings.Contains(changed, "loved") {
		t.Fatalf("base-only word leaked into the other text: %s", changed)
	}
	chinese := WordDiffHTML("上帝愛世人，甚至將他的獨生子賜給他們", "上帝爱世人，甚至将他的独生子赐给他们")
	want := `上帝<span class="bm-word-diff">爱</span>世人，甚至<span class="bm-word-diff">将</span>他的<span class="bm-word-diff">独</span>生子<span class="bm-word-diff">赐给</span>他<span class="bm-word-diff">们</span>`
	if chinese != want {
		t.Fatalf("Chinese characters = %s", chinese)
	}
}
