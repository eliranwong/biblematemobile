package db

import (
	"os"
	"strings"
	"testing"
)

func TestLXXGenesisPairs(t *testing.T) {
	home, _ := os.UserHomeDir()
	dir := home + "/biblemate/data"
	if _, err := os.Stat(dir + "/mapping_BHSA_LXX.sqlite"); err != nil {
		t.Skip("mapping database is not installed")
	}
	pairs := LXXHebrewPairs(dir, 1, 1, 50)
	got := map[int]map[int]bool{}
	for _, p := range pairs {
		if got[p.Hebrew] == nil {
			got[p.Hebrew] = map[int]bool{}
		}
		got[p.Hebrew][p.Greek] = true
	}
	if !got[1][1] || !got[3][3] || !got[4][5] || len(got[5]) != 0 {
		t.Fatalf("Genesis 1:1 pairs = %#v", got)
	}
	wife := map[int]bool{}
	for _, p := range LXXHebrewPairs(dir, 1, 2, 50) {
		if p.Hebrew == 1151 {
			wife[p.Greek] = true
		}
	}
	if !wife[1249] || wife[1250] {
		t.Fatalf("Genesis 2:24 wife at 50 = %#v", wife)
	}
	wife = map[int]bool{}
	for _, p := range LXXHebrewPairs(dir, 1, 2, 30) {
		if p.Hebrew == 1151 {
			wife[p.Greek] = true
		}
	}
	if !wife[1249] || !wife[1250] {
		t.Fatalf("Genesis 2:24 wife at 30 = %#v", wife)
	}
	alt := map[int]bool{}
	for _, p := range LXXHebrewPairs(dir, 6, 15, 50) {
		if p.Hebrew == 121833 {
			alt[p.Greek] = true
		}
	}
	if alt[139410] {
		t.Fatalf("Joshua 15 alternate at 50 = %#v", alt)
	}
	alt = map[int]bool{}
	for _, p := range LXXHebrewPairs(dir, 6, 15, 30) {
		if p.Hebrew == 121833 {
			alt[p.Greek] = true
		}
	}
	if !alt[139410] {
		t.Fatalf("Joshua 15 alternate at 30 = %#v", alt)
	}
	psalm := map[int]bool{}
	for _, p := range LXXHebrewPairs(dir, 19, 9, 50) {
		if p.Hebrew == 311765 {
			psalm[p.Greek] = true
		}
	}
	if !psalm[384113] {
		t.Fatalf("Septuagint Psalm 9 pairs = %#v", psalm)
	}
	_, words := lxxPartnerWords(dir, "wh3", 50)
	if len(words) != 1 || !strings.Contains(words[0].text, "ἐποίησεν") {
		t.Fatalf("partner of ברא = %#v", words)
	}
	_, none := lxxPartnerWords(dir, "wh5", 50)
	if len(none) != 0 {
		t.Fatalf("partner of את = %#v", none)
	}
	_, greek := lxxPartnerWords(dir, "wl5", 50)
	if len(greek) != 1 || greek[0].id != 4 || !strings.Contains(greek[0].text, "א") {
		t.Fatalf("partner of θεὸς = %#v", greek)
	}
	tip := LXXPartnerHTML(dir, "wl5", "Hebrew", "Septuagint", 50, dir+"/morphology.sqlite", dir+"/morphologyLXX.sqlite", map[string]bool{
		"HALOT": true, "CHALOT": true, "BDBE": true,
	})
	if !strings.Contains(tip, "<heb>") || !strings.Contains(tip, "H430") || !strings.Contains(tip, "HALOT451") || !strings.Contains(tip, `emitEvent('wd', ['H430']`) {
		t.Fatalf("hebrew partner tip = %s", tip)
	}
}

func TestLXXVerseAlign(t *testing.T) {
	home, _ := os.UserHomeDir()
	dir := home + "/biblemate/data"
	if _, err := os.Stat(dir + "/mapping_BHSA_LXX.sqlite"); err != nil {
		t.Skip("mapping database is not installed")
	}
	rows := LXXVerseAlign(dir, dir+"/morphology.sqlite", dir+"/morphologyLXX.sqlite", 1, 1, 1, false, false, 50)
	var bara, et, ho bool
	for _, row := range rows {
		if row.HebrewID == 3 && len(row.GreekIDs) == 1 && row.GreekIDs[0] == 3 && row.HebrewGloss == "created" && len(row.GreekGloss) == 1 && row.GreekGloss[0] == "made" {
			bara = true
		}
		if row.HebrewID == 5 && row.Kind == "hebrew" {
			et = true
		}
		if row.Kind == "greek" && len(row.GreekIDs) == 1 && row.GreekIDs[0] == 4 {
			ho = true
		}
	}
	if !bara || !et || !ho {
		t.Fatalf("Genesis 1:1 align bara=%v et=%v ho=%v rows=%d", bara, et, ho, len(rows))
	}
	wife := LXXVerseAlign(dir, "", "", 1, 2, 24, false, false, 50)
	var one, extra bool
	for _, row := range wife {
		if row.HebrewID != 1151 {
			continue
		}
		for _, id := range row.GreekIDs {
			if id == 1249 {
				one = true
			}
			if id == 1250 {
				extra = true
			}
		}
	}
	if !one || extra {
		t.Fatalf("Genesis 2:24 align at 50 one=%v extra=%v", one, extra)
	}
}

func TestLXXMappedVerses(t *testing.T) {
	home, _ := os.UserHomeDir()
	dir := home + "/biblemate/data"
	if _, err := os.Stat(dir + "/mapping_BHSA_LXX.sqlite"); err != nil {
		t.Skip("mapping database is not installed")
	}
	psalm := MapLXXVerse(dir, 19, 10, 1, false, false, 50)
	if psalm.Chapter != 9 || psalm.Verse != 22 {
		t.Fatalf("Psalm 10:1 = %+v", psalm)
	}
	back := MapLXXVerse(dir, 19, 9, 22, true, false, 50)
	if back.Chapter != 10 || back.Verse != 1 {
		t.Fatalf("Septuagint Psalm 9:22 = %+v", back)
	}
	jer := MapLXXVerse(dir, 24, 9, 1, false, false, 50)
	if jer.Chapter != 8 || jer.Verse != 23 {
		t.Fatalf("Jeremiah 9:1 = %+v", jer)
	}
	same := MapLXXVerse(dir, 1, 1, 1, false, false, 50)
	if same.Chapter != 1 || same.Verse != 1 {
		t.Fatalf("Genesis 1:1 = %+v", same)
	}
	if got := ClampLXXConf(0); got != 50 {
		t.Fatalf("default = %d", got)
	}
}

func TestLXXMorphologyVerse(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/morphologyLXX.sqlite"
	if _, err := os.Stat(path); err != nil {
		t.Skip("Septuagint morphology is not installed")
	}
	words := FetchMorphologySource(path, 1, 1, 1, "main")
	var made, article bool
	for _, w := range words {
		if w.WordID == 3 && w.Word == "ἐποίησεν" && strings.Contains(w.LexicalEntry, "L710582") && w.Translation == "made" {
			made = true
		}
		if w.WordID == 4 && w.Word == "ὁ" {
			article = true
		}
	}
	if !made || !article || len(words) < 5 {
		t.Fatalf("Genesis 1:1 Septuagint morphology made=%v article=%v n=%d", made, article, len(words))
	}
	refs, _ := MorphologyRefsIn(path, "L706192|Noun,%", nil, 0, 20, "main")
	found := false
	for _, ref := range refs {
		if ref == [3]int{1, 1, 1} {
			found = true
		}
	}
	if !found {
		t.Fatalf("θεός refs = %v", refs)
	}
	if got := LXXMorphSource([]string{"LXX-a"}); got != "alternate" {
		t.Fatalf("alternate source = %s", got)
	}
	if got := LXXMorphSource([]string{"ARLXX-a"}); got != "alternate" {
		t.Fatalf("ARLXX alternate source = %s", got)
	}
	if got := LXXMorphSource([]string{"LXX", "LXX-a"}); got != "main" {
		t.Fatalf("mixed source = %s", got)
	}
	if !LXXAlternate("LXX2") || !LXXAlternate("LXX2i") || LXXAlternate("LXX1") || LXXAlternate("LXX1i") {
		t.Fatal("LXX2 is the alternate Greek text")
	}
	if got := LXXMorphSource([]string{"LXX2"}); got != "alternate" {
		t.Fatalf("LXX2 source = %s", got)
	}
	alt := FetchMorphologySource(path, 6, 15, 21, "alternate")
	main := FetchMorphologySource(path, 6, 15, 21, "main")
	var altText, mainText string
	for _, w := range alt {
		altText += w.Word + " "
	}
	for _, w := range main {
		mainText += w.Word + " "
	}
	if !strings.Contains(altText, "Καβσεηλ") || strings.Contains(mainText, "Καβσεηλ") {
		t.Fatalf("Joshua 15:21 alternate=%q main=%q", altText, mainText)
	}
}

func TestLXXWordTooltip(t *testing.T) {
	home, _ := os.UserHomeDir()
	dir := home + "/biblemate/data"
	lxx := dir + "/morphologyLXX.sqlite"
	if _, err := os.Stat(lxx); err != nil {
		t.Skip("Septuagint morphology is not installed")
	}
	td := GetTooltipDataWithLXX("wl3", "", "", "", "", "", lxx, "", nil)
	if td == nil || !strings.Contains(td.Description, "ἐποίησεν") {
		t.Fatalf("wl3 tooltip missing, got %#v", td)
	}
	heb := dir + "/morphology.sqlite"
	if _, err := os.Stat(heb); err != nil {
		t.Skip("Hebrew morphology is not installed")
	}
	wh := GetTooltipDataWithLXX("wh3", "", "", "", "", heb, "", "", nil)
	if wh == nil || wh.Description == "" {
		t.Fatalf("wh3 tooltip missing")
	}
}
