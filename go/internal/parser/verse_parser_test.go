package parser

import (
	"database/sql"
	"os"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestQueryTooShort(t *testing.T) {
	if !QueryTooShort("") || !QueryTooShort("a") || !QueryTooShort(" ") {
		t.Fatal("a single English letter is too short")
	}
	if QueryTooShort("א") || QueryTooShort("神") || QueryTooShort("love") {
		t.Fatal("a Hebrew letter, a Chinese character, or a word is a real query")
	}
}

func TestUBAAbbreviations(t *testing.T) {
	p := NewVerseParser("eng")
	refs := p.ExtractAllReferences("Joh 7:50-51; Mat 5:3; 2Ma 15:36", false)
	if len(refs) != 3 {
		t.Fatalf("refs = %+v", refs)
	}
	if refs[0].Book != 43 || refs[0].Chapter != 7 || refs[0].Verse != 50 {
		t.Fatalf("John = %+v", refs[0])
	}
	if refs[1].Book != 40 || refs[1].Chapter != 5 || refs[1].Verse != 3 {
		t.Fatalf("Matthew = %+v", refs[1])
	}
	if refs[2].Book != 82 || refs[2].Chapter != 15 || refs[2].Verse != 36 {
		t.Fatalf("2 Maccabees = %+v", refs[2])
	}
}

func TestExtractAllReferences(t *testing.T) {
	p := NewVerseParser("eng")
	refs := p.ExtractAllReferences("John 3:16-18; Rom 5:8", false)
	if len(refs) != 2 {
		t.Fatalf("expected 2 refs, got %d", len(refs))
	}
	if refs[0].Book != 43 || refs[0].Chapter != 3 || refs[0].Verse != 16 || refs[0].EndVerse != 18 {
		t.Fatalf("unexpected first ref: %+v", refs[0])
	}
	if refs[1].Book != 45 || refs[1].Chapter != 5 || refs[1].Verse != 8 {
		t.Fatalf("unexpected second ref: %+v", refs[1])
	}

	expanded := p.ExpandRefs(refs)
	if len(expanded) != 4 {
		t.Fatalf("expected 4 expanded verses (John 3:16,17,18 + Rom 5:8), got %d", len(expanded))
	}
}

func TestRepeatedBookRange(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ExtractExhaustiveReferences("Eph 4:32-Eph 5:2")
	want := [][3]int{{49, 4, 32}, {49, 5, 1}, {49, 5, 2}}
	if len(got) != len(want) {
		t.Fatalf("eph = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("eph[%d] = %v", i, got[i])
		}
	}
	cross := p.ExtractExhaustiveReferences("2Chr 36:22-Ezra 1:3")
	if len(cross) != 2 || cross[0] != [3]int{14, 36, 22} || cross[1] != [3]int{15, 1, 3} {
		t.Fatalf("cross = %v", cross)
	}
	treasury := p.ExtractExhaustiveReferences("2Co 5:19-21; Joh 1:1-3")
	wantTreasury := [][3]int{{47, 5, 19}, {47, 5, 20}, {47, 5, 21}, {43, 1, 1}, {43, 1, 2}, {43, 1, 3}}
	if len(treasury) != len(wantTreasury) {
		t.Fatalf("treasury = %v", treasury)
	}
	for i := range wantTreasury {
		if treasury[i] != wantTreasury[i] {
			t.Fatalf("treasury[%d] = %v", i, treasury[i])
		}
	}
	baasha := p.ExtractExhaustiveReferences("1King16:5-6")
	if len(baasha) != 2 || baasha[0] != [3]int{11, 16, 5} || baasha[1] != [3]int{11, 16, 6} {
		t.Fatalf("baasha = %v", baasha)
	}
	feast := p.ExpandRefs(p.ExtractAllReferences(`<ref onclick="bcv(14,30,23,30,22)">2Ch 30:23-22</ref>`, true))
	if len(feast) != 2 || feast[0] != [3]int{14, 30, 22} || feast[1] != [3]int{14, 30, 23} {
		t.Fatalf("feast = %v", feast)
	}
}

func TestUnderscoreVerseRefs(t *testing.T) {
	p := NewVerseParser("eng")
	refs := p.ExtractAllReferences("Psa_57:5; 2Ch_14:3-15", false)
	if len(refs) != 2 {
		t.Fatalf("refs = %+v", refs)
	}
	if refs[0].Book != 19 || refs[0].Chapter != 57 || refs[0].Verse != 5 {
		t.Fatalf("Psalm = %+v", refs[0])
	}
	if refs[1].Book != 14 || refs[1].Chapter != 14 || refs[1].Verse != 3 || refs[1].EndVerse != 15 {
		t.Fatalf("Chronicles = %+v", refs[1])
	}
	got := p.ParseText(`<span style="color:#804DB3;text-decoration:underline ;">Psa_57:5; Psa_57:11</span>`)
	if !strings.Contains(got, `onclick="bcv(19,57,5)">Psa_57:5</ref>`) || !strings.Contains(got, `onclick="bcv(19,57,11)">Psa_57:11</ref>`) {
		t.Fatalf("linked = %s", got)
	}
	if strings.Contains(got, `style="<ref`) {
		t.Fatalf("attribute was rewritten: %s", got)
	}
}

func TestParseTextLinksWisdomAndMaccabees(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`(Wisd. 16:20) and (Wisd. 8:17, 20). (2 Macc. 2:4, 5).`)
	if !strings.Contains(got, `bcv(89,16,20)`) || !strings.Contains(got, `>Wisd. 16:20</ref>`) {
		t.Fatalf("wisdom: %s", got)
	}
	if !strings.Contains(got, `bcv(82,2,4)`) || !strings.Contains(got, `>2 Macc. 2:4</ref>`) {
		t.Fatalf("maccabees: %s", got)
	}
}

func TestParseTextLinksNumberedKings(t *testing.T) {
	got := NewVerseParser("eng").ParseText(`1 K. 19:8. 2 K. 1:8. LXX 3 K. 2:16. 1 K. 99:1 stays. 13 K. Lake stays.`)
	for _, want := range []string{`bcv(11,19,8)`, `>1 K. 19:8</ref>`, `bcv(12,1,8)`, `bcv(11,2,16)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, `bcv(11,99,`) || strings.Contains(got, `>13 K.`) || strings.Contains(got, `>K. Lake`) {
		t.Fatalf("a missing chapter or a person's name was linked: %s", got)
	}
}

func TestParseTextLinksNumberedPeter(t *testing.T) {
	got := NewVerseParser("eng").ParseText(`1 P. 1:20. 2 P. 3:11. 1 P. 5:13. 1 P. 94, footnote. 1 P. 6:1 stays. 2 P. 4:1 stays.`)
	for _, want := range []string{`bcv(60,1,20)`, `>1 P. 1:20</ref>`, `bcv(61,3,11)`, `bcv(60,5,13)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, `bcv(60,94,`) || strings.Contains(got, `bcv(60,6,`) || strings.Contains(got, `bcv(61,4,`) {
		t.Fatalf("a page or a missing chapter was linked: %s", got)
	}
	if !strings.Contains(got, "1 P. 94, footnote") {
		t.Fatalf("page number changed: %s", got)
	}
}

func TestParseTextLinksApocalypse(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Mark 1:1; Apoc. 14:6. Apoc. 22:15.`)
	if !strings.Contains(got, `bcv(66,14,6)`) || !strings.Contains(got, `>Apoc. 14:6</ref>`) {
		t.Fatalf("revelation: %s", got)
	}
	if !strings.Contains(got, `bcv(66,22,15)`) {
		t.Fatalf("revelation 22: %s", got)
	}
	if strings.Contains(p.ParseText(`Apoc. 30:1`), "bcv(") {
		t.Fatal("Apoc. 30 is not a Revelation chapter")
	}
	roman := p.ParseText(`Apoc. i. 5. Apoc. v. 6. Cod. Apoc. V.T. p. 547. Hor. Apoc. iv. 367.`)
	if !strings.Contains(roman, `bcv(66,1,5)`) || !strings.Contains(roman, `>Apoc. i. 5</ref>`) || !strings.Contains(roman, `bcv(66,5,6)`) || !strings.Contains(roman, `>Apoc. v. 6</ref>`) {
		t.Fatalf("apocalypse roman: %s", roman)
	}
	if strings.Contains(roman, `bcv(66,5,1)`) || strings.Contains(roman, `bcv(66,4,`) || !strings.Contains(roman, "Cod. Apoc. V.T.") {
		t.Fatalf("apocrypha collection or page: %s", roman)
	}
}

func TestParseTextLinksSongAndPsalmAbbreviations(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Psal. 18:46. Cant. 3:1. Canticles 1.5.`)
	for _, want := range []string{`bcv(19,18,46)`, `bcv(22,3,1)`, `bcv(22,1,5)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if !strings.Contains(got, `>Psal. 18:46</ref>`) || !strings.Contains(got, `>Canticles 1.5</ref>`) {
		t.Fatalf("labels changed: %s", got)
	}
}

func TestParseTextLinksRomanBookNumbers(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`See I Cor. 15:3 and II Cor. 2:12 and I Kings 1:52.`)
	if !strings.Contains(got, `bcv(46,15,3)`) || !strings.Contains(got, `>I Cor. 15:3</ref>`) {
		t.Fatalf("1 Corinthians: %s", got)
	}
	if !strings.Contains(got, `bcv(47,2,12)`) || !strings.Contains(got, `>II Cor. 2:12</ref>`) {
		t.Fatalf("2 Corinthians: %s", got)
	}
	if !strings.Contains(got, `bcv(11,1,52)`) || !strings.Contains(got, `>I Kings 1:52</ref>`) {
		t.Fatalf("1 Kings: %s", got)
	}
	isaiah := p.ParseText(`Isaiah 1:17 still opens.`)
	if !strings.Contains(isaiah, `bcv(23,1,17)`) {
		t.Fatalf("Isaiah was rewritten: %s", isaiah)
	}
	if strings.Contains(p.ParseText(`I Have 3 friends.`), "bcv(") {
		t.Fatal("I Have was treated as a book")
	}
}

func TestParseTextLinksVulgateKings(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`4 Kings 2:7. 3 Kings 8:11. III Kings 17:1-6. IV Kings 9:32.`)
	for _, want := range []string{`bcv(12,2,7)`, `bcv(11,8,11)`, `bcv(11,17,1)`, `bcv(12,9,32)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if !strings.Contains(got, `>4 Kings 2:7</ref>`) || !strings.Contains(got, `>III Kings 17:1-6</ref>`) {
		t.Fatalf("labels changed: %s", got)
	}
	one := p.ParseText(`I Kings 1:52 and 1 Kings 8:11 and 2 Kings 2:7.`)
	if !strings.Contains(one, `bcv(11,1,52)`) || !strings.Contains(one, `bcv(11,8,11)`) || !strings.Contains(one, `bcv(12,2,7)`) {
		t.Fatalf("modern Kings changed: %s", one)
	}
	plain := p.ParseText(`lifted up his head out of prison (3 Kings 25:27-30).`)
	if strings.Contains(plain, "bcv(") {
		t.Fatalf("3 Kings 25 should stay plain: %s", plain)
	}
}

func TestParseTextLinksOneChapterBooks(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`See Jude 14, Philemon 24, 2 John 7, and Obadiah 17.`)
	for _, want := range []string{`bcv(65,1,14)`, `bcv(57,1,24)`, `bcv(63,1,7)`, `bcv(31,1,17)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	colon := p.ParseText(`Jude 1:14`)
	if !strings.Contains(colon, `bcv(65,1,14)`) || strings.Contains(colon, `>Jude 1</ref>`) {
		t.Fatalf("colon form = %s", colon)
	}
	if strings.Contains(p.ParseText(`John 3 ends the story.`), "bcv(") {
		t.Fatal("John 3 is a chapter, not a one-chapter verse")
	}
}

func TestParseTextLinksFullBookTitles(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`See Wisdom of Solomon 7:25, Psalms of Solomon 7:9, Prayer of Azariah 1:6, Prayer of Manasseh 1:7, Epistle of Jeremiah 1:61, Additions to Esther 4:42, and Song of Solomon 1:9.`)
	for _, want := range []string{
		`bcv(89,7,25)`,
		`bcv(90,7,9)`,
		`bcv(72,1,6)`,
		`bcv(85,1,7)`,
		`bcv(79,1,61)`,
		`bcv(78,4,42)`,
		`bcv(22,1,9)`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, `bcv(19,`) {
		t.Fatalf("Psalms of Solomon opened Psalms: %s", got)
	}
}

func TestParseTextLinksSapientia(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`not the O.T.) Sap. 1:5. Neither Sap. 7:7 nor Sap. 11:21.`)
	for _, want := range []string{`bcv(89,1,5)`, `bcv(89,7,7)`, `bcv(89,11,21)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	roman := p.ParseText(`the legend underlying Sap. xvi. 20.`)
	if !strings.Contains(roman, `bcv(89,16,20)`) || !strings.Contains(roman, ">Sap. xvi. 20</ref>") {
		t.Fatalf("roman chapter = %s", roman)
	}
	stay := p.ParseText(`Sap does not run in them. Lactant. de Fals. Sap. l. 3. c. 9. Comp. Sap. Joh 15:8.`)
	if strings.Contains(stay, `bcv(89,`) {
		t.Fatalf("Sap. was read as Wisdom: %s", stay)
	}
	if !strings.Contains(stay, `bcv(43,15,8)`) {
		t.Fatalf("John stayed closed: %s", stay)
	}
}

func TestParseTextLinksLooseAbbreviations(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`See Gal. 5:2, Rom. 1.21, 1 Tim. 5.5, 1 John 2.13, John 3.16, Tob. 3:8, Wis. 2:24, Ecclus. 16:26, and 1 Macc. 12:7. Sir. 1:3. 3Macc. 3:24. 4 Macc. 18:7. 1 Esdr. 1:10. 2Esdr. 7:20. Phi 1:6. 1Jo 4:10. 2Jo 1:1. 3Jo 1:11. Phm 1:10. 1Thes 4:15. 2Thes 2:3. 1Kin 2:5. 2Kin 4:10. Le 16:30.`)
	for _, want := range []string{
		`bcv(48,5,2)`,
		`bcv(45,1,21)`,
		`bcv(54,5,5)`,
		`bcv(62,2,13)`,
		`bcv(43,3,16)`,
		`bcv(88,3,8)`,
		`bcv(89,2,24)`,
		`bcv(87,16,26)`,
		`bcv(81,12,7)`,
		`bcv(83,3,24)`,
		`bcv(84,18,7)`,
		`bcv(76,1,10)`,
		`bcv(77,7,20)`,
		`bcv(87,1,3)`,
		`bcv(50,1,6)`,
		`bcv(62,4,10)`,
		`bcv(63,1,1)`,
		`bcv(64,1,11)`,
		`bcv(57,1,10)`,
		`bcv(52,4,15)`,
		`bcv(53,2,3)`,
		`bcv(11,2,5)`,
		`bcv(12,4,10)`,
		`bcv(3,16,30)`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, plain := range []string{"chap. 4:6", "cf. 16:1", "This is 1.2", "Dan 924.1", "Ps. 101:15", "March 15", "left 16:30"} {
		out := p.ParseText(plain)
		if strings.Contains(out, "bcv(") {
			t.Fatalf("%s should stay plain: %s", plain, out)
		}
	}
}

func TestParseTextLinksJnoAndDottedNumbers(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`(Jno. 12:31). see Levit. 27:28. and in 1. Sam. 31:10. Comp. 1. Cor. 15:52. cf 1. Thess. 2:1. Levit. 5:22 stays.`)
	for _, want := range []string{`bcv(43,12,31)`, `bcv(3,27,28)`, `bcv(9,31,10)`, `bcv(46,15,52)`, `bcv(52,2,1)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, `bcv(3,5,22)`) {
		t.Fatalf("Leviticus 5:22 was linked: %s", got)
	}
}

func TestParseTextLinksSirachEzraAndSolomon(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Eccles. 48:18. Eccles. 2:20. Ps. Sol. 17:27. Ps. Sol. 9:19 stays. 4 Esr. 6:26. 2 Esr. 7:43 stays.`)
	for _, want := range []string{`bcv(87,48,18)`, `bcv(21,2,20)`, `bcv(90,17,27)`, `bcv(77,6,26)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, `bcv(90,9,19)`) || strings.Contains(got, `bcv(77,7,43)`) {
		t.Fatalf("ambiguous cite was linked: %s", got)
	}
	refs := p.ExtractAllReferences("Ecc 50:25; 4 Ezra 3:21", false)
	if len(refs) < 2 || refs[0].Book != 87 || refs[0].Chapter != 50 || refs[1].Book != 77 || refs[1].Chapter != 3 {
		t.Fatalf("extract = %+v", refs)
	}
}

func TestParseTextLinksEphesiansAndJudith(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`the armor of God (Ephes. 6:13). Christ and the church (Ephes. 5:22). Jdth. 9:13. Ephes. 7:1 stays.`)
	for _, want := range []string{`bcv(49,6,13)`, `bcv(49,5,22)`, `bcv(80,9,13)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, `bcv(49,7,1)`) {
		t.Fatalf("Ephesians 7 was linked: %s", got)
	}
}

func TestParseTextLinksJudithAndWisdom(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`See also Jth. 9:4. cf. Jth. 13:1. Wisd. of Sol. 7:17. Sol. 7:17 stays.`)
	for _, want := range []string{`bcv(80,9,4)`, `bcv(80,13,1)`, `bcv(89,7,17)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, `bcv(22,7,17)`) {
		t.Fatalf("Song took the Wisdom citation: %s", got)
	}
}

func TestParseTextLeavesEmptyBooksPlain(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`cf. Jub. 1:5. 1 Enoch 1:9. Herm. 1:1. Ph. 3:21. Ph. 5:1 stays. Prayer of Manasseh 1:7.`)
	if !strings.Contains(got, `bcv(50,3,21)`) || !strings.Contains(got, `bcv(85,1,7)`) {
		t.Fatalf("missing a real book in %s", got)
	}
	for _, bad := range []string{`bcv(113,`, `bcv(93,`, `bcv(105,`, `bcv(50,5,1)`} {
		if strings.Contains(got, bad) {
			t.Fatalf("linked %s in %s", bad, got)
		}
	}
}

func TestParseTextLinksNebAndDottedOneChapter(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Neb. 13:25. Neb. 8:19 stays. Neb. came up. Philem. 12. Philem. 30 stays. Obad. 17. Jude. 14. Ps. 23 stays a psalm.`)
	for _, want := range []string{`bcv(16,13,25)`, `bcv(57,1,12)`, `bcv(31,1,17)`, `bcv(65,1,14)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, bad := range []string{`bcv(16,8,19)`, `bcv(57,1,30)`, `bcv(19,1,23)`} {
		if strings.Contains(got, bad) {
			t.Fatalf("linked %s in %s", bad, got)
		}
	}
}

func TestParseTextLinksShortOneChapterNames(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`See 2 Jn. 7 and 3 Jn. 4 and 2Jn. 7. Ob. 17. Ob. 2:20 stays. Ob. 30 stays. 2 Jn. 20 stays. Man 1 stays. 3Jo 15. The farewell. 3Jo 16 stays.`)
	for _, want := range []string{`bcv(63,1,7)`, `bcv(64,1,4)`, `bcv(31,1,17)`, `bcv(64,1,15)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, bad := range []string{`bcv(31,2,20)`, `bcv(31,1,2)`, `bcv(31,1,30)`, `bcv(63,1,20)`, `bcv(85,`, `bcv(64,1,16)`} {
		if strings.Contains(got, bad) {
			t.Fatalf("linked %s in %s", bad, got)
		}
	}
}

func TestParseTextLinksTightBookNumbers(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`See John3:16 and Genesis1:1 and John_3:16. the3:16 stays. in3:16 stays.`)
	if strings.Count(got, `bcv(43,3,16)`) != 2 || !strings.Contains(got, `bcv(1,1,1)`) || strings.Contains(got, `>the3:16</ref>`) || strings.Contains(got, `>in3:16</ref>`) {
		t.Fatalf("tight book = %s", got)
	}
}

func TestParseTextLinksCompactBookNames(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`1 Pt. 1:3. 2 Pt. 3:9. 1 Tm. 3:16. 2 Tm. 1:7. 1 Sm. 16:7. 2 Sm. 7:12. 1 Kg. 8:27. 2 Kg. 5:14. 1 Jo. 3:5. 2Sa. 12:23-40. 1Chron. 16:26. 2Chron 35:21. 1Kings 17:6. 2Kings 6:8. 1Chron. 36:21 stays. 2Sa. 12:99 stays. 1 Pt. 6:1 stays. 1 K 8:27 stays.`)
	for _, want := range []string{
		`bcv(60,1,3)`, `bcv(61,3,9)`, `bcv(54,3,16)`, `bcv(55,1,7)`,
		`bcv(9,16,7)`, `bcv(10,7,12)`, `bcv(11,8,27)`, `bcv(12,5,14)`, `bcv(62,3,5)`, `bcv(10,12,23)`,
		`bcv(13,16,26)`, `bcv(14,35,21)`, `bcv(11,17,6)`, `bcv(12,6,8)`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, `bcv(60,6,1)`) || strings.Contains(got, `>1 K 8:27</ref>`) || strings.Contains(got, `>2Sa. 12:99</ref>`) || strings.Contains(got, `>1Chron. 36:21</ref>`) {
		t.Fatalf("short name was linked too far: %s", got)
	}
	span := p.ParseText(`Jer. 2:1-3:5 and Rev. 2:26-3:21 and Rom. 1:1-2`)
	if !strings.Contains(span, `>Jer. 2:1-3:5</ref>`) || !strings.Contains(span, `bcv(24,2,1)`) || !strings.Contains(span, `>Rev. 2:26-3:21</ref>`) || !strings.Contains(span, `bcv(66,2,26)`) || !strings.Contains(span, `>Rom. 1:1-2</ref>`) || strings.Contains(span, `</ref>:5`) || strings.Contains(span, `</ref>:21`) {
		t.Fatalf("cross chapter = %s", span)
	}
}

func TestParseTextLinksChineseBooks(t *testing.T) {
	p := NewVerseParser("tc")
	got := p.ParseText(`見創世記 1:1。约 3:16。詩篇 23:1。創世記 1：1。大約 3:16 stays. 不是書 1:1 stays. 門 12。猶 14。約二 7。俄 17。俄 30 stays。俄 2:20 stays。約二 20 stays。創世記 1 stays.`)
	for _, want := range []string{`bcv(1,1,1)`, `bcv(43,3,16)`, `bcv(19,23,1)`, `bcv(57,1,12)`, `bcv(65,1,14)`, `bcv(63,1,7)`, `bcv(31,1,17)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if !strings.Contains(got, `見<ref onclick="bcv(1,1,1)">創世記 1:1</ref>`) || strings.Contains(got, `>不是書 1:1</ref>`) || strings.Contains(got, `>約 3:16</ref>`) || strings.Contains(got, `>創世記 1</ref>`) || strings.Contains(got, `bcv(31,1,30)`) || strings.Contains(got, `bcv(31,2,20)`) || strings.Contains(got, `bcv(63,1,20)`) {
		t.Fatalf("chinese link = %s", got)
	}
	refs := p.CommentaryTargets("創世記 1:1")
	if len(refs) != 1 || refs[0] != [3]int{1, 1, 1} {
		t.Fatalf("jump = %+v", refs)
	}
	jump := p.ParseText(`哥前 13:4。約壹 1:7。列上 6:1。約翰 12:40。哥前 99:1 stays. 腓利比書 4:4。腓利比書 5:1 stays. 約翰貳書 7。巴錄書 3:14。所羅門智訓 7:17。馬加比一書 4:52。頌歌 1:1 stays.`)
	for _, want := range []string{`bcv(46,13,4)`, `bcv(62,1,7)`, `bcv(11,6,1)`, `bcv(43,12,40)`, `bcv(50,4,4)`, `bcv(63,1,7)`, `bcv(70,3,14)`, `bcv(89,7,17)`, `bcv(81,4,52)`, `bcv(91,1,1)`} {
		if !strings.Contains(jump, want) {
			t.Fatalf("missing %s in %s", want, jump)
		}
	}
	if strings.Contains(jump, `bcv(46,99,1)`) || strings.Contains(jump, `bcv(50,5,1)`) {
		t.Fatalf("missing chapter was linked: %s", jump)
	}
	opened := p.CommentaryTargets("哥前 13:4")
	if len(opened) != 1 || opened[0] != [3]int{46, 13, 4} {
		t.Fatalf("jump = %+v", opened)
	}
	zhang := p.ParseText(`見創世記第1章第1節。约3章16节。門第12節。約第3節 stays. 第3節 stays.`)
	if !strings.Contains(zhang, `見<ref onclick="bcv(1,1,1)">創世記第1章第1節</ref>`) || !strings.Contains(zhang, `bcv(43,3,16)`) || !strings.Contains(zhang, `bcv(57,1,12)`) || strings.Contains(zhang, `>約第3節</ref>`) || strings.Contains(zhang, `>第3節</ref>`) {
		t.Fatalf("chapter mark = %s", zhang)
	}
	chapter := p.ParseText(`見創世記第1章。約第3章。约3章。創世記第99章 stays. 大約第3章 stays.`)
	if !strings.Contains(chapter, `見<ref onclick="bcv(1,1,1)">創世記第1章</ref>`) || !strings.Contains(chapter, `>約第3章</ref>`) || !strings.Contains(chapter, `>约3章</ref>`) || strings.Count(chapter, `bcv(43,3,1)`) != 2 || strings.Contains(chapter, `>創世記第99章</ref>`) || strings.Contains(chapter, `大<ref`) {
		t.Fatalf("chapter only = %s", chapter)
	}
	wide := p.ParseText(`約３：１６ and John ３:１６ and John 3:16－18`)
	if strings.Count(wide, `bcv(43,3,16)`) != 3 || !strings.Contains(wide, `>John 3:16-18</ref>`) {
		t.Fatalf("fullwidth digits = %s", wide)
	}
	wideJump := p.CommentaryTargets("約３：１６")
	if len(wideJump) != 1 || wideJump[0] != [3]int{43, 3, 16} {
		t.Fatalf("fullwidth jump = %+v", wideJump)
	}
	for _, check := range []struct {
		q    string
		want [3]int
	}{
		{"創世記第1章第1節", [3]int{1, 1, 1}},
		{"约3章16节", [3]int{43, 3, 16}},
		{"門第12節", [3]int{57, 1, 12}},
	} {
		got := p.CommentaryTargets(check.q)
		if len(got) != 1 || got[0] != check.want {
			t.Fatalf("%s jump = %+v", check.q, got)
		}
	}
	span := p.CommentaryTargets("創世記第1章第1至3節")
	if len(span) != 3 || span[0] != [3]int{1, 1, 1} || span[2] != [3]int{1, 1, 3} {
		t.Fatalf("zhang span = %+v", span)
	}
	if got := p.CommentaryTargets("約第3節"); len(got) != 0 {
		t.Fatalf("john section = %+v", got)
	}
	if got := p.CommentaryTargets("John 3"); len(got) != 1 || got[0] != [3]int{43, 3, 0} {
		t.Fatalf("john chapter = %+v", got)
	}
}

func TestParseTextLinksRomanChapters(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Robinson on Eph. iii. 8. comp. Isa. liv. 10. in Col. ii. 5. Hab. ii. 11.`)
	for _, want := range []string{`bcv(49,3,8)`, `bcv(23,54,10)`, `bcv(51,2,5)`, `bcv(35,2,11)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, plain := range []string{
		"cf. v. 24",
		"Heb. v. 8",
		"Philo, Quaest. in Gen. ii. 22",
		"Seneca in Ep. vi. 5",
		"Test. of the Twelve Patriarchs, Lev. iv. 1",
		"Seneca says (De prov. iv. 4)",
		"Hist. Rom. vi. 22. 6",
		"Phil. ii. 42",
		"more privileged than he. V. 12",
	} {
		out := p.ParseText(plain)
		if strings.Contains(out, "bcv(") {
			t.Fatalf("%s should stay plain: %s", plain, out)
		}
	}
}

func TestParseTextLinksVisibleVerses(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`<p>See John 3:16.</p><a title="John 3:16">note</a><ref onclick="bcv(43,3,16)">John 3:16</ref>`)
	if !strings.Contains(got, `<p>See <ref onclick="bcv(43,3,16)">John 3:16</ref>.</p>`) {
		t.Fatalf("visible verse was not linked: %s", got)
	}
	if strings.Contains(got, `<ref onclick="bcv(43,3,16)"><ref`) {
		t.Fatalf("existing reference was wrapped again: %s", got)
	}
	if strings.Count(got, `title="John 3:16"`) != 1 || strings.Contains(got, `title="<ref`) {
		t.Fatalf("attribute was rewritten: %s", got)
	}
	span := p.ParseText(`dogs licked his blood, 1 Kings 16:29-22:40. <a onclick="bcv(11,16,29)">1 Kings 16:29</a>`)
	if !strings.Contains(span, `<ref onclick="bcv(11,16,29)">1 Kings 16:29-22:40</ref>`) || strings.Contains(span, `</ref>:40`) {
		t.Fatalf("chapter span = %s", span)
	}
	if strings.Count(span, `bcv(11,16,29)`) != 2 {
		t.Fatalf("existing anchor was wrapped again: %s", span)
	}
	song := p.ParseText(`poured down towards Damascus, Song Solomon 4:8.`)
	if !strings.Contains(song, `<ref onclick="bcv(22,4,8)">Song Solomon 4:8</ref>`) {
		t.Fatalf("Song Solomon = %s", song)
	}
	abbr := p.ParseText(`(Jg 9:1). broke it, LAmo 2:19. JuDeu 1:14. see alsoJoh 9:27. and Man 1:1.`)
	for _, want := range []string{
		`<ref onclick="bcv(7,9,1)">Jg 9:1</ref>`,
		`<ref onclick="bcv(25,2,19)">LAmo 2:19</ref>`,
		`<ref onclick="bcv(65,1,14)">JuDeu 1:14</ref>`,
		`<ref onclick="bcv(43,9,27)">alsoJoh 9:27</ref>`,
	} {
		if !strings.Contains(abbr, want) {
			t.Fatalf("missing %s in %s", want, abbr)
		}
	}
	if strings.Contains(abbr, `bcv(85,`) || strings.Contains(abbr, `>Man 1:1</ref>`) {
		t.Fatalf("Man 1:1 was treated as a verse: %s", abbr)
	}
}

func TestLookupApocryphaBook(t *testing.T) {
	id, ok := LookupBook("Baruch")
	if !ok || id != 70 {
		t.Fatalf("Baruch = %d %v", id, ok)
	}
	id, ok = LookupBook("bar")
	if !ok || id != 70 {
		t.Fatalf("Bar = %d %v", id, ok)
	}
	if _, ok := LookupBook("not-a-book"); ok {
		t.Fatal("unknown name matched a book")
	}
}

func TestApocryphaReference(t *testing.T) {
	p := NewVerseParser("eng")
	refs := p.ExtractAllReferences("Baruch 1:1", false)
	if len(refs) != 1 || refs[0].Book != 70 || refs[0].Chapter != 1 || refs[0].Verse != 1 {
		t.Fatalf("Baruch: %+v", refs)
	}
	if GetBookName(192, "eng", true) != "Esther (Greek)" {
		t.Fatalf("book 192 name = %s", GetBookName(192, "eng", true))
	}
	if GetBookName(192, "tc", false) != "希臘斯" {
		t.Fatalf("tc 192 = %s", GetBookName(192, "tc", false))
	}
	if GetChaptersCount(192) != 10 || GetVersesCount(192, 1) != 22 {
		t.Fatalf("192 size %d %d", GetChaptersCount(192), GetVersesCount(192, 1))
	}
	id, ok := LookupBook("Greek Esther")
	if !ok || id != 192 {
		t.Fatalf("Greek Esther = %d %v", id, ok)
	}
	id, ok = LookupBook("Additions to Esther")
	if !ok || id != 78 {
		t.Fatalf("Additions to Esther = %d %v", id, ok)
	}
	refs = p.ExtractAllReferences("Esther (Greek) 1:1", false)
	if len(refs) != 1 || refs[0].Book != 192 || refs[0].Chapter != 1 || refs[0].Verse != 1 {
		t.Fatalf("Esther (Greek): %+v", refs)
	}
	refs = p.ExtractAllReferences("Esther 1:1", false)
	if len(refs) != 1 || refs[0].Book != 17 {
		t.Fatalf("Esther stayed the Hebrew book: %+v", refs)
	}
	refs = p.ExtractAllReferences("Ecclesiasticus 45:12", false)
	if len(refs) != 1 || refs[0].Book != 87 || refs[0].Chapter != 45 || refs[0].Verse != 12 {
		t.Fatalf("Ecclesiasticus: %+v", refs)
	}
	if strings.Contains(p.ParseText("Ecclesiastes 12:13"), `bcv(87,`) {
		t.Fatal("Ecclesiastes was read as Ecclesiasticus")
	}
	linked := p.ParseText("The son of Sirach, Ecclesiasticus 45:12 speaks very highly")
	if !strings.Contains(linked, `bcv(87,45,12)`) || !strings.Contains(linked, ">Ecclesiasticus 45:12</ref>") {
		t.Fatalf("linked = %s", linked)
	}
	macc := p.ExtractAllReferences("I Maccabees 1:24", false)
	if len(macc) != 1 || macc[0].Book != 81 || macc[0].Chapter != 1 || macc[0].Verse != 24 {
		t.Fatalf("I Maccabees: %+v", macc)
	}
	refs = p.ExtractAllReferences("Wisdom 14:25", false)
	if len(refs) != 1 || refs[0].Book != 89 || refs[0].Chapter != 14 || refs[0].Verse != 25 {
		t.Fatalf("Wisdom: %+v", refs)
	}
	refs = p.ExtractAllReferences("Wisdom of Solomon 7:25", false)
	if len(refs) != 1 || refs[0].Book != 89 || refs[0].Chapter != 7 || refs[0].Verse != 25 {
		t.Fatalf("Wisdom of Solomon: %+v", refs)
	}
	if len(p.ExtractAllReferences("Wisdom shall die with you", false)) != 0 {
		t.Fatal("the English word wisdom became a verse")
	}
	wisdom := p.ParseText("see above, and Wisdom 14:25: in the root")
	if !strings.Contains(wisdom, `bcv(89,14,25)`) || !strings.Contains(wisdom, ">Wisdom 14:25</ref>") {
		t.Fatalf("linked wisdom = %s", wisdom)
	}
	refs = p.ExtractAllReferences("Song of Three Child. 26", false)
	if len(refs) != 1 || refs[0].Book != 72 || refs[0].Chapter != 1 || refs[0].Verse != 26 {
		t.Fatalf("Song of Three: %+v", refs)
	}
	song := p.ParseText("the Three Children (Song of Three Child. 26) it is said")
	if !strings.Contains(song, `bcv(72,1,26)`) || !strings.Contains(song, ">Song of Three Child. 26</ref>") {
		t.Fatalf("linked song = %s", song)
	}
	if strings.Contains(p.ParseText("the three children out of the fiery furnace"), "bcv(72,") {
		t.Fatal("the three children in Daniel became the Song")
	}
}

func TestCommentaryTargets(t *testing.T) {
	p := NewVerseParser("eng")
	chapter := p.CommentaryTargets("John 3")
	if len(chapter) != 1 || chapter[0] != [3]int{43, 3, 0} {
		t.Fatalf("chapter: %+v", chapter)
	}
	verses := p.CommentaryTargets("John 3:16-18; Rom 5:8")
	if len(verses) != 4 || verses[0] != [3]int{43, 3, 16} || verses[3] != [3]int{45, 5, 8} {
		t.Fatalf("verses: %+v", verses)
	}
	psalm := p.CommentaryTargets("Psalm 119:1-176")
	if len(psalm) != 176 || psalm[0] != [3]int{19, 119, 1} || psalm[175] != [3]int{19, 119, 176} {
		t.Fatalf("psalm 119 = %d %+v", len(psalm), psalm)
	}
}

func TestScrollMapperAbbreviations(t *testing.T) {
	p := NewVerseParser("eng")
	raw := "Heb 11:3; Isa 45:18; John 1:1-3; Exod 20:11; 2Pet 3:5; 1Cor 8:6; 1Chr 16:26; Neh 9:6; Zech 12:1; Prov 3:19; Eccl 12:1; Matt 11:25; Acts 17:24; Eph 3:9; Rev 4:11; Ps 33:6"
	expanded := p.ExtractExhaustiveReferences(raw)
	// John 1:1-3 expands to three verses; every other segment is a single verse.
	if len(expanded) != 18 {
		t.Fatalf("expected 18 verses, got %d (%v)", len(expanded), expanded)
	}
	want := map[int]bool{58: false, 2: false, 61: false, 46: false, 13: false, 16: false, 38: false, 49: false, 66: false}
	for _, bcv := range expanded {
		if _, ok := want[bcv[0]]; ok {
			want[bcv[0]] = true
		}
	}
	for book, ok := range want {
		if !ok {
			t.Fatalf("missing book %d in %v", book, expanded)
		}
	}
}

func TestParagraphInitialIsLarger(t *testing.T) {
	out := AddBibleWordTooltips(`<mbe><en id="w1">N</en></mbe><en id="w2">ow</en> <mbe>閃</mbe> <mbe>David and Abigail</mbe>`, "NASB2020")
	if !strings.Contains(out, `<mbe class="bm-initial"><en id="w1" data-word="w1" class="tooltip-word">N</en></mbe>`) {
		t.Fatalf("initial = %s", out)
	}
	if strings.Contains(out, `bm-initial">閃`) || strings.Contains(out, `bm-initial">David`) {
		t.Fatalf("name was treated as an initial: %s", out)
	}
	if !strings.Contains(out, `<mbe class="bm-name">閃</mbe>`) {
		t.Fatalf("Chinese name = %s", out)
	}
	title := AddBibleWordTooltips(`<mbe>A song of ascents.</mbe>`, "NIV")
	if strings.Contains(title, "bm-name") || strings.Contains(title, "bm-initial") {
		t.Fatalf("psalm title = %s", title)
	}
}

func TestQereSpanCloses(t *testing.T) {
	in := `<QR><heb id="wh3897">הַיְצֵ֣א</heb><heb> </heb><qr><heb id="wh3898">אִתָּ֑ךְ</heb>`
	got := AddBibleWordTooltips(in, "ORB")
	if !strings.Contains(got, `<qere class="bm-qere"><heb id="wh3897"`) || !strings.Contains(got, `</qere><heb id="wh3898"`) || strings.Contains(got, "<QR>") || strings.Contains(got, "<qr>") {
		t.Fatalf("qere = %s", got)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	path := home + "/biblemate/data/original/ORB.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("ORB is not installed")
	}
	conn, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var scripture string
	if err := conn.QueryRow(`SELECT Scripture FROM Bible WHERE Book=1 AND Chapter=8`).Scan(&scripture); err != nil {
		t.Fatal(err)
	}
	out := AddBibleWordTooltips(scripture, "ORB")
	if strings.Contains(out, "<QR>") || strings.Contains(out, "<qr>") || !strings.Contains(out, `class="bm-qere"`) {
		t.Fatal("Genesis 8 qere span was not closed")
	}
}

func TestStyleToggles(t *testing.T) {
	ccb := AddBibleWordTooltips(`耶穌回答說：<FR>「你就這樣做吧！」<Fr>於是約翰答應了。`, "CCB")
	if !strings.Contains(ccb, `<woj>「你就這樣做吧！」</woj>於是約翰答應了。`) || strings.Contains(ccb, "<FR>") || strings.Contains(ccb, "<Fr>") {
		t.Fatalf("ccb = %s", ccb)
	}
	isv := AddBibleWordTooltips(`the <FI>pur<Fi> (that is, the lot)`, "ISV")
	if !strings.Contains(isv, `<i>pur</i>`) || strings.Contains(isv, "<FI>") || strings.Contains(isv, "<Fi>") {
		t.Fatalf("isv = %s", isv)
	}
	t4t := AddBibleWordTooltips(`<TS>Matthew 1:1-17 </b></u><br><br> <vid>1</vid> <Ts><i>This is</i> the record`, "T4T")
	if !strings.Contains(t4t, `<u><b>Matthew 1:1-17</b></u>`) || strings.Contains(t4t, "<TS>") || strings.Contains(t4t, "<Ts>") || !strings.Contains(t4t, `<i>This is</i> the record`) {
		t.Fatalf("t4t = %s", t4t)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	checks := []struct {
		path string
		gone string
		end  string
		want string
	}{
		{home + "/biblemate/data_custom/bibles/others/CCB.bible", "<FR>", "<Fr>", "<woj>"},
		{home + "/biblemate/data/bibles/others/ISV.bible", "<FI>", "<Fi>", "<i>"},
		{home + "/biblemate/data_custom/bibles/others/T4T.bible", "<TS>", "<Ts>", "<u><b>"},
	}
	for _, check := range checks {
		if _, err := os.Stat(check.path); err != nil {
			continue
		}
		conn, err := sql.Open("sqlite", "file:"+check.path+"?mode=ro")
		if err != nil {
			t.Fatal(err)
		}
		rows, err := conn.Query(`SELECT Book, Chapter, Scripture FROM Bible WHERE Scripture LIKE ?`, "%"+check.gone+"%")
		if err != nil {
			conn.Close()
			t.Fatal(err)
		}
		left := 0
		for rows.Next() {
			var book, chapter int
			var scripture string
			if err := rows.Scan(&book, &chapter, &scripture); err != nil {
				t.Fatal(err)
			}
			got := AddBibleWordTooltips(scripture, "TEST")
			if strings.Contains(got, check.gone) || strings.Contains(got, check.end) || !strings.Contains(got, check.want) {
				left++
			}
		}
		rows.Close()
		conn.Close()
		if left > 0 {
			t.Fatalf("%s left %d chapters unchanged", check.path, left)
		}
	}
}

func TestISVParallelHeadings(t *testing.T) {
	cases := []struct{ in, want string }{
		{`<em><RX 13.19.1-19></em>`, `<em><ref onclick="bcv(13,19,1)">1Chr 19:1–19</ref></em>`},
		{`<RX 13.19.1>`, `<ref onclick="bcv(13,19,1)">1Chr 19:1</ref>`},
		{`<RX 13.15.25-16:3>`, `<ref onclick="bcv(13,15,25)">1Chr 15:25–16:3</ref>`},
		{`<RX 4.22.1-24:25>`, `<ref onclick="bcv(4,22,1)">Num 22:1–24:25</ref>`},
		{`<RX 41.8.31-9:1>`, `<ref onclick="bcv(41,8,31)">Mark 8:31–9:1</ref>`},
		{`<RX 43.18.39-19:16>`, `<ref onclick="bcv(43,18,39)">John 18:39–19:16</ref>`},
		{`<RX 24.52.1-3a>`, `<ref onclick="bcv(24,52,1)">Jer 52:1–3a</ref>`},
		{`<RX 24.52.3b-30>`, `<ref onclick="bcv(24,52,3)">Jer 52:3b–30</ref>`},
		{`<RX 13.2.1-ff>`, `<ref onclick="bcv(13,2,1)">1Chr 2:1ff</ref>`},
	}
	for _, tc := range cases {
		got := AddBibleWordTooltips(tc.in, "ISV")
		if got != tc.want {
			t.Fatalf("%s = %s", tc.in, got)
		}
	}
	path := os.Getenv("HOME") + "/biblemate/data/bibles/others/ISV.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("ISV bible is not installed")
	}
	conn, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	rows, err := conn.Query(`SELECT Book, Chapter, Scripture FROM Bible WHERE Scripture LIKE '%<RX%'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	left := 0
	for rows.Next() {
		var book, chapter int
		var scripture string
		if err := rows.Scan(&book, &chapter, &scripture); err != nil {
			t.Fatal(err)
		}
		got := AddBibleWordTooltips(scripture, "ISV")
		if strings.Contains(got, "<RX") {
			left++
			if left < 4 {
				t.Errorf("book %d chapter %d still has an RX tag", book, chapter)
			}
		}
	}
	if left > 0 {
		t.Fatalf("%d chapters still hide a parallel", left)
	}
}

func TestAddBibleWordTooltips(t *testing.T) {
	in := `<heb id="wh1">בְּרֵאשִׁית</heb>`
	out := AddBibleWordTooltips(in, "ORB")
	if !strings.Contains(out, `data-word="wh1"`) || !strings.Contains(out, "tooltip-word") {
		t.Fatalf("expected tooltip-word injection, got %s", out)
	}
	if !strings.Contains(out, `class="bm-heb-verse"`) {
		t.Fatalf("a Hebrew verse should read right to left: %s", out)
	}
	mixed := AddBibleWordTooltips(`<heb>א</heb> <en id="w1">Alef</en>`, "NET")
	if strings.Contains(mixed, "bm-heb-verse") {
		t.Fatalf("an English verse that quotes Hebrew stays left to right: %s", mixed)
	}

	in2 := `<grk id="w050393" class="c10398 G1510">Ἦν</grk>`
	out2 := AddBibleWordTooltips(in2, "ORB")
	note := `<sup><ref onclick='bn(43, 3, 3, "[1]")'>&oplus;</ref></sup>`
	marked := AddBibleWordTooltips(note, "BSB")
	if !strings.Contains(marked, `data-word="bn,BSB,43,3,3,[1]"`) || !strings.Contains(marked, ">1</ref>") || strings.Contains(marked, "oplus") {
		t.Fatalf("footnote marker: %s", marked)
	}
	esv := `<sup><ref onclick='bn(19, 23, 1, "[†1-26]")'>&oplus;</ref></sup><sup><ref onclick='bn(19, 23, 1, "ⓐ")'>&oplus;</ref></sup>`
	esvOut := AddBibleWordTooltips(esv, "ESV2016")
	if !strings.Contains(esvOut, ">†1-26</ref>") || !strings.Contains(esvOut, ">ⓐ</ref>") || strings.Contains(esvOut, "oplus") {
		t.Fatalf("esv markers: %s", esvOut)
	}
	if out2 != `<grk id="w050393" data-word="w050393" class="tooltip-word c10398 G1510">Ἦν</grk>` {
		t.Fatalf("expected merged class attribute, got %s", out2)
	}
}
