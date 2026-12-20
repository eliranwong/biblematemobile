package db

import (
	"os"
	"strings"
	"testing"
)

func TestMorphologyRefs(t *testing.T) {
	path := os.Getenv("HOME") + "/biblemate/data/morphology.sqlite"
	if _, err := os.Stat(path); err != nil {
		t.Skip("morphology database not installed")
	}
	if !IsMorphologyQuery("E70001|preposition,%") || IsMorphologyQuery("love") {
		t.Fatal("query detection failed")
	}
	refs, limited := MorphologyRefs(path, "E70001|preposition,%", nil, 0, 5)
	if len(refs) != 5 || !limited {
		t.Fatalf("limited refs = %d limited=%v", len(refs), limited)
	}
	coded, _ := MorphologyRefs(path, "E70001|@prep", nil, 0, 5)
	if len(coded) == 0 || coded[0] != [3]int{1, 1, 1} {
		t.Fatalf("code search = %v", coded)
	}
	if refs[0] != [3]int{1, 1, 1} {
		t.Fatalf("first ref = %v", refs[0])
	}
	narrow, _ := MorphologyRefs(path, "E70001|preposition,%|%,verb,%", nil, 0, 20)
	if len(narrow) != 0 {
		t.Fatalf("a preposition that is also a verb returned %d", len(narrow))
	}
	stem, _ := MorphologyRefs(path, "E70234|verb,%|%,hif‘il,%", nil, 0, 0)
	if len(stem) != 120 {
		t.Fatalf("hif‘il of E70234 = %d", len(stem))
	}
	construct, _ := MorphologyRefs(path, "E70025|%,infinitive (construct),%", nil, 0, 0)
	if len(construct) != 5 {
		t.Fatalf("infinitive construct of E70025 = %d", len(construct))
	}
	john, _ := MorphologyRefs(path, "G26|", []int{43}, 15, 20)
	for _, ref := range john {
		if ref[0] != 43 || ref[1] != 15 {
			t.Fatalf("book filter returned %v", ref)
		}
	}
	if len(john) == 0 {
		t.Fatal("John 15 has no G26 hits")
	}
	rows := MorphologyBreakdown(path, "G26|", nil, 0)
	if len(rows) == 0 || rows[0].Morphology != "Noun,Nominative,Singular,Feminine" || rows[0].Count != 36 {
		t.Fatalf("G26 breakdown = %+v", rows)
	}
	dative, _ := MorphologyRefs(path, "G746|@N-DSF", nil, 0, 0)
	if len(dative) != 5 {
		t.Fatalf("dative singular of G746 = %d", len(dative))
	}
}

func TestMorphologyRefsSeptuagintLastTag(t *testing.T) {
	path := os.Getenv("HOME") + "/biblemate/data/morphologyLXX.sqlite"
	if _, err := os.Stat(path); err != nil {
		t.Skip("Septuagint morphology database not installed")
	}
	refs, _ := MorphologyRefsIn(path, "L701836|Noun,%|%,Dative,%|%,Singular,%|%,Feminine,%", nil, 0, 0, "main")
	found := false
	for _, ref := range refs {
		if ref == [3]int{1, 1, 1} {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("Genesis 1:1 missing from %d Septuagint refs", len(refs))
	}
	crasis, _ := MorphologyRefs(path, "L706969|@C+RP.NS", nil, 0, 0)
	if len(crasis) != 82 {
		t.Fatalf("C+RP.NS of L706969 = %d", len(crasis))
	}
	combined, _ := MorphologyRefs(path, "L702907|@N.G/D", nil, 0, 0)
	if len(combined) != 2 {
		t.Fatalf("N.G/D of L702907 = %d", len(combined))
	}
}

func TestLXXWordNoteAndParsing(t *testing.T) {
	path := os.Getenv("HOME") + "/biblemate/data/bibles/others/LXX2i.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("LXX2i is not installed")
	}
	note := ReadWordNote(path, "l139410")
	if !strings.Contains(note, "Καβσεηλ") || !strings.Contains(note, "N.NS") {
		t.Fatalf("word card = %s", note)
	}
	if ReadWordNote(path, "missing-word") != "" {
		t.Fatal("missing word card should be empty")
	}
	desc := ParsingDescription(path, "N.NS")
	if desc != "<b>N.NS</b><br>noun, Nom Sing" {
		t.Fatalf("parsing = %s", desc)
	}
	if ParsingDescription(path, "N.NS") != desc {
		t.Fatal("parsing cache changed the gloss")
	}
	if ParsingDescription(path, "nope code") != "" {
		t.Fatal("a code with a space should be refused")
	}
}

func TestLXXWordNoteAudio(t *testing.T) {
	dir := os.Getenv("HOME") + "/biblemate/data"
	if _, err := os.Stat(dir + "/morphologyLXX.sqlite"); err != nil {
		t.Skip("Septuagint morphology is not installed")
	}
	main := WordNoteAudioHTML(dir, "LXX1", "l1")
	if !strings.Contains(main, `/lxx_audio/1_1/LXX_1_1_1_1.mp3`) {
		t.Fatalf("main audio = %s", main)
	}
	alt := WordNoteAudioHTML(dir, "LXX2", "l139410")
	if !strings.Contains(alt, `/lxx_a_audio/6_15/LXX-a_6_15_21_139410.mp3`) {
		t.Fatalf("alternate audio = %s", alt)
	}
	if WordNoteAudioHTML(dir, "LXX1", "l139410") != "" {
		t.Fatal("the main edition used the alternate clip")
	}
	if WordNoteAudioHTML(dir, "SBLGNT", "1") != "" || WordNoteAudioHTML(dir, "LXX1", "L704639") != "" {
		t.Fatal("a note that is not an l-id gained a player")
	}
	preface := WordNoteAudioHTML(dir, "LXX1", "l566713")
	if !strings.Contains(preface, `/lxx_audio/25_0/LXX_25_0_1_566713.mp3`) {
		t.Fatalf("preface audio = %s", preface)
	}
}

func TestSBLStrongOpensLexicon(t *testing.T) {
	in := `<ref onclick="searchBible('SBLGNT', 'S70971')">lexeme</ref><ref onclick="searchBible('SBLGNTl', 'S976')"><wsn>G976</wsn></ref>`
	got := LinkSBLStrong(in)
	if strings.Contains(got, "'S976'") || !strings.Contains(got, `lex('G976')`) || !strings.Contains(got, `searchBible('SBLGNT', 'S70971')`) {
		t.Fatalf("rewrite = %s", got)
	}
	home, _ := os.UserHomeDir()
	note := ReadWordNote(home+"/biblemate/data/bibles/others/SBLGNT.bible", "1")
	if note == "" {
		return
	}
	live := LinkSBLStrong(note)
	if strings.Contains(live, "'S976'") || !strings.Contains(live, `lex('G976')`) || !strings.Contains(live, "S70971") {
		t.Fatalf("live note = %s", live)
	}
}
