package parser

import (
	"database/sql"
	"os"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestMistypedCitesOpenTheBook(t *testing.T) {
	p := NewVerseParser("eng")
	isa := p.ParseText("Comment. in lsa. lxv. 13. and lsa. xl. 31.")
	if !strings.Contains(isa, "bcv(23,65,13)") || !strings.Contains(isa, "bcv(23,40,31)") || strings.Contains(isa, "lsa.") {
		t.Fatalf("isaiah typos = %s", isa)
	}
	homily := p.ParseText("in lsa. Homil. 1. fol. 101. Hieronymul in lsa. xvii. fol. 39.")
	if strings.Contains(homily, "bcv(") {
		t.Fatalf("homily or folio was linked: %s", homily)
	}
	dent := p.ParseText("Targum Jon. in Dent. vi. 5.")
	if !strings.Contains(dent, "bcv(5,6,5)") {
		t.Fatalf("dent = %s", dent)
	}
	kings := p.ParseText("Dissert. ad 1. Reg. xx. 33. Comment in 1. Reg. xv. 6.")
	if !strings.Contains(kings, "bcv(11,20,33)") || !strings.Contains(kings, "bcv(11,15,6)") || strings.Contains(kings, "bcv(9,") {
		t.Fatalf("1. Reg = %s", kings)
	}
	samuel := p.ParseText("Kimchi in 1 Reg. vi. 7.")
	if !strings.Contains(samuel, "bcv(9,6,7)") || strings.Contains(samuel, "bcv(11,6,7)") {
		t.Fatalf("1 Reg = %s", samuel)
	}
	zach := p.ParseText("Comment. in Zach. xiv. 16. Zach. 8:20.")
	if !strings.Contains(zach, "bcv(38,14,16)") || !strings.Contains(zach, "bcv(38,8,20)") {
		t.Fatalf("zach = %s", zach)
	}
	person := p.ParseText("the quarto of Zach. Schürer (1620).")
	if strings.Contains(person, "bcv(38,") {
		t.Fatalf("publisher = %s", person)
	}
	pasl := p.ParseText("Hieron. in Pasl. cxlvii. 9.")
	if !strings.Contains(pasl, "bcv(19,147,9)") {
		t.Fatalf("pasl = %s", pasl)
	}
	exek := p.ParseText("Jarchi in Exek. xliv. 22.")
	if !strings.Contains(exek, "bcv(26,44,22)") {
		t.Fatalf("exek = %s", exek)
	}
}

func TestQueryTooShort(t *testing.T) {
	if !QueryTooShort("") || !QueryTooShort("a") || !QueryTooShort(" ") {
		t.Fatal("a single English letter is too short")
	}
	if QueryTooShort("א") || QueryTooShort("神") || QueryTooShort("love") {
		t.Fatal("a Hebrew letter, a Chinese character, or a word is a real query")
	}
}

func TestParseTextLinksDottedChapters(t *testing.T) {
	got := NewVerseParser("eng").ParseText("see also Matt. 1:1-17. and Ps. 44; Gen. 49. Ex. 24. 1 Cor. 15. Ex. 15. 11. Act. 4. Sc. 2. Ep. 87. No. 5.")
	for _, want := range []string{"bcv(40,1,1)", "bcv(19,44,1)", "bcv(1,49,1)", "bcv(2,24,1)", "bcv(46,15,1)", "bcv(2,15,11)"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "bcv(44,") || strings.Contains(got, "bcv(49,") || strings.Contains(got, ">No. 5</ref>") || strings.Contains(got, "bcv(2,15,1)") {
		t.Fatalf("chapter-only false link: %s", got)
	}
	split := NewVerseParser("eng").ParseText(`<i>Acts. 1 </i><i>Tim.</i> continues. Acts. 2.`)
	if strings.Contains(split, "bcv(44,1,1)") || !strings.Contains(split, "bcv(44,2,1)") {
		t.Fatalf("Acts. 1 Tim. = %s", split)
	}
}

func TestParseTextLinksLukeAndEstherAbbreviations(t *testing.T) {
	got := NewVerseParser("eng").ParseText("genealogy (Lu. 3) and the publican, Lu. 18. knew him, Lu. 24:16. feast Est. 1 and Est. 8. col. 557. Cicero, Phil. 2:40.")
	for _, want := range []string{"bcv(42,3,1)", "bcv(42,18,1)", "bcv(42,24,16)", "bcv(17,1,1)", "bcv(17,8,1)"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "bcv(51,557") || strings.Contains(got, "bcv(50,2,40)") {
		t.Fatalf("column or Cicero: %s", got)
	}
}

func TestParseTextLinksJohnAbbreviation(t *testing.T) {
	got := NewVerseParser("eng").ParseText("to the passover (Jn. 2), with Nicodemus (Jn. 3). cf. Jn. 24. 1 Jn. 2:28.")
	for _, want := range []string{"bcv(43,2,1)", "bcv(43,3,1)", "bcv(62,2,28)"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "bcv(43,24") {
		t.Fatalf("John 24: %s", got)
	}
}

func TestParseTextLinksPlainChapterAbbreviations(t *testing.T) {
	got := NewVerseParser("eng").ParseText("Texts from Psa 22 and Isa 53. Act 15. Rev 20 and 21. Meyer (Exo 2). Dio Cass. Lev 23. year of Rom 747. reff. Act 3 Macc. Isa 53:4.")
	for _, want := range []string{"bcv(19,22,1)", "bcv(23,53,1)", "bcv(44,15,1)", "bcv(66,20,1)", "bcv(23,53,4)"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "bcv(2,") || strings.Contains(got, "bcv(3,") || strings.Contains(got, "bcv(45,747") || strings.Contains(got, "bcv(44,3,") {
		t.Fatalf("plain chapter false link: %s", got)
	}
}

func TestParseTextLinksDottedPeriodVerses(t *testing.T) {
	got := NewVerseParser("eng").ParseText("Ex. 15. 11. Esth. 1. 13. 1 Co. 3. 9. Isa. 1. 1. Num. 6. 2. Rev. 1. 20. Ps. 91. 5, 6. Cant. 3. 8. Qu. in Gen. 25. 13. Lev. 1. 2. 3. Deut. 99. 2. fol. 14. 2. Act. 2. 15. Ep. 4. 1.")
	for _, want := range []string{"bcv(2,15,11)", "bcv(17,1,13)", "bcv(46,3,9)", "bcv(23,1,1)", "bcv(4,6,2)", "bcv(66,1,20)", "bcv(19,91,5)", "bcv(22,3,8)", "bcv(1,25,13)"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "bcv(3,1,2)") || strings.Contains(got, "bcv(5,99") || strings.Contains(got, ">fol. 14. 2</ref>") || strings.Contains(got, "bcv(44,2,15)") || strings.Contains(got, "bcv(49,4,1)") {
		t.Fatalf("period verse false link: %s", got)
	}
	space := NewVerseParser("eng").ParseText(`Kimchi in Joel 2. 28. Mark 1. 3. Aben Ezra in Num 11. 25. Targum in 2 Chron 15. 16. is 1. 2 stays.`)
	for _, want := range []string{"bcv(29,2,28)", "bcv(41,1,3)", "bcv(4,11,25)", "bcv(14,15,16)"} {
		if !strings.Contains(space, want) {
			t.Fatalf("missing %s in %s", want, space)
		}
	}
	if strings.Contains(space, ">is 1. 2</ref>") {
		t.Fatalf("ordinary words opened: %s", space)
	}
	abbrev := NewVerseParser("eng").ParseText(`Baal Hatturim in Numb. 26. 10. in Psal. 85. 11. in Hos. 11. 4. in Obad. 1. 19. Comment. in 1 Chron. 15. 27. Targum in 2 Chron. 15. 16. Targum Jon. in Deut. 27. 4. Sacerdot. Hebr. 1. 2. c. 11. In Titum 1. 12.`)
	for _, want := range []string{"bcv(4,26,10)", "bcv(19,85,11)", "bcv(28,11,4)", "bcv(31,1,19)", "bcv(13,15,27)", "bcv(14,15,16)", "bcv(5,27,4)"} {
		if !strings.Contains(abbrev, want) {
			t.Fatalf("missing %s in %s", want, abbrev)
		}
	}
	if strings.Contains(abbrev, "bcv(58,1,2)") || strings.Contains(abbrev, ">Titum 1. 12</ref>") {
		t.Fatalf("a book title opened as a verse: %s", abbrev)
	}
	macc := NewVerseParser("eng").ParseText(`see 1 Maccab. 5. 3. Ben Gersom in Jud. 11. 26. De Bello Jud. 1. 3. c. 35. Kimchi in 1 Reg. 3. 1.`)
	if !strings.Contains(macc, "bcv(81,5,3)") || !strings.Contains(macc, "bcv(7,11,26)") {
		t.Fatalf("maccabees or judges: %s", macc)
	}
	if strings.Contains(macc, "bcv(65,1,3)") || strings.Contains(macc, "bcv(7,1,3)") || strings.Contains(macc, "bcv(9,3,1)") || strings.Contains(macc, "bcv(11,3,1)") {
		t.Fatalf("josephus or 1 reg opened the wrong book: %s", macc)
	}
	kings := NewVerseParser("eng").ParseText(`or 1 Ki. 3. 1. and 2 Ki. 1. 8.`)
	if !strings.Contains(kings, "bcv(11,3,1)") || !strings.Contains(kings, "bcv(12,1,8)") {
		t.Fatalf("kings abbreviations: %s", kings)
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
	dotted := p.ParseText(`The Chronicler also relates (II. Chron 32:23). I. Chron 21:1. II. Chron 22:16.`)
	if !strings.Contains(dotted, `bcv(14,32,23)`) || !strings.Contains(dotted, `>II. Chron 32:23</ref>`) {
		t.Fatalf("2 Chronicles: %s", dotted)
	}
	if !strings.Contains(dotted, `bcv(13,21,1)`) || !strings.Contains(dotted, `>I. Chron 21:1</ref>`) {
		t.Fatalf("1 Chronicles: %s", dotted)
	}
	if strings.Contains(dotted, "bcv(14,22,16)") {
		t.Fatalf("2 Chronicles 22 has no verse 16: %s", dotted)
	}
	heb := p.ParseText(`Hebrew 10:19. Hebrew 4:14-16. Hebrews 10:19. Hebrew 14:1.`)
	if !strings.Contains(heb, `bcv(58,10,19)`) || !strings.Contains(heb, `>Hebrew 10:19</ref>`) || !strings.Contains(heb, `>Hebrews 10:19</ref>`) {
		t.Fatalf("Hebrews: %s", heb)
	}
	if !strings.Contains(heb, `bcv(58,4,14)`) || !strings.Contains(heb, `>Hebrew 4:14-16</ref>`) {
		t.Fatalf("Hebrews range: %s", heb)
	}
	if strings.Contains(heb, "bcv(58,14,") {
		t.Fatalf("Hebrews has 13 chapters: %s", heb)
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
	chapter := p.ParseText(`John 3 ends the story.`)
	if !strings.Contains(chapter, `bcv(43,3,1)`) || strings.Contains(chapter, `bcv(43,1,3)`) {
		t.Fatalf("John 3 is a chapter, not a one-chapter verse: %s", chapter)
	}
}

func TestParseTextLinksEpistleOfJeremiahAbbrev(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Ep. Jer 66. Ep. Jerem. 70. ep. Jerem. 9. Jer. 1:1. Ep. Jer 73. Ep. Jer 74 stays.`)
	for _, want := range []string{`bcv(79,1,66)`, `bcv(79,1,70)`, `bcv(79,1,9)`, `bcv(79,1,73)`, `bcv(24,1,1)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, `bcv(79,1,74)`) || strings.Contains(got, `bcv(24,66,`) {
		t.Fatalf("wrong book: %s", got)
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
	for _, plain := range []string{"chap. 4:6", "cf. 16:1", "This is 1.2", "Dan 924.1", "March 15", "left 16:30"} {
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
	full := p.ParseText(`1. Samuel 2:30. 1. Timothy 1:13. 1. Peter 1:2. 2. Corinthians 11:5. 1. Timothy 6:12. Philipp. 3:20. Samuel 2:30. Hebr. 8:23.`)
	for _, want := range []string{
		`bcv(9,2,30)`, `>1. Samuel 2:30</ref>`,
		`bcv(54,1,13)`, `>1. Timothy 1:13</ref>`,
		`bcv(60,1,2)`, `>1. Peter 1:2</ref>`,
		`bcv(47,11,5)`, `>2. Corinthians 11:5</ref>`,
		`bcv(54,6,12)`, `>1. Timothy 6:12</ref>`,
		`bcv(50,3,20)`, `>Philipp. 3:20</ref>`,
	} {
		if !strings.Contains(full, want) {
			t.Fatalf("missing %s in %s", want, full)
		}
	}
	if strings.Contains(full, `bcv(9,2,30)">Samuel`) || strings.Contains(full, "bcv(58,8,23)") || strings.Contains(full, "bcv(23,8,23)") {
		t.Fatalf("an ambiguous name was linked: %s", full)
	}
}

func TestParseTextLinksSirachEzraAndSolomon(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Eccles. 48:18. Eccles. 2:20. Ps. Sol. 17:27. Ps.-Sol. 16:7. Pss.-Sol 13:3. Ps. Sol. 9:19 stays. 4 Esr. 6:26. 2 Esr. 7:43 stays.`)
	for _, want := range []string{`bcv(87,48,18)`, `bcv(21,2,20)`, `bcv(90,17,27)`, `bcv(90,16,7)`, `bcv(90,13,3)`, `bcv(77,6,26)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	four := p.ParseText(`4 Esdr. 7:43 [2 Esdras 7:43]. 4 Esdras 2:11. 4 Esd. 7:43.`)
	for _, want := range []string{`bcv(77,7,43)`, `bcv(77,2,11)`, `>4 Esdr. 7:43</ref>`, `>4 Esdras 2:11</ref>`, `>4 Esd. 7:43</ref>`} {
		if !strings.Contains(four, want) {
			t.Fatalf("missing %s in %s", want, four)
		}
	}
	if strings.Contains(got, `bcv(90,9,19)`) || strings.Contains(got, `bcv(77,7,43)`) {
		t.Fatalf("ambiguous cite was linked: %s", got)
	}
	short := p.ParseText(`Cantic. i. 11. Cantic. iv. 12. Sirac. 9:10.`)
	for _, want := range []string{`bcv(22,1,11)`, `bcv(22,4,12)`, `bcv(87,9,10)`} {
		if !strings.Contains(short, want) {
			t.Fatalf("missing %s in %s", want, short)
		}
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
	cross := p.ParseText(`書 18:11-19:48。士 9:23-41。書 18:11-99:1 stays. 王下6:24-7。瑪加伯上 9:73。`)
	if !strings.Contains(cross, `>書 18:11-19:48</ref>`) || !strings.Contains(cross, `bcv(6,18,11)`) || !strings.Contains(cross, `>士 9:23-41</ref>`) || !strings.Contains(cross, `bcv(7,9,23)`) || strings.Contains(cross, `書 18:11-19</ref>`) || strings.Contains(cross, `書 18:11-99:1</ref>`) || !strings.Contains(cross, `>書 18:11</ref>-99:1`) || !strings.Contains(cross, `>王下6:24-7</ref>`) || !strings.Contains(cross, `bcv(12,6,24)`) || !strings.Contains(cross, `>瑪加伯上 9:73</ref>`) || !strings.Contains(cross, `bcv(81,9,73)`) {
		t.Fatalf("cross chapter = %s", cross)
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
	got := p.ParseText(`Robinson on Eph. iii. 8. comp. Isa. liv. 10. in Col. ii. 5. Hab. ii. 11. Vid. Jarchium in. Psal. lxviii. 14. Vid. Beckium in Targ. 1 Chron. xviii. 15. vid. 2 Sam. viii. 18. See Hammond on. Phil. iv. 10.`)
	for _, want := range []string{`bcv(49,3,8)`, `bcv(23,54,10)`, `bcv(51,2,5)`, `bcv(35,2,11)`, `bcv(19,68,14)`, `bcv(13,18,15)`, `bcv(10,8,18)`, `bcv(50,4,10)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, plain := range []string{
		"cf. v. 24",
		"Philo, Quaest. in Gen. ii. 22",
		"Seneca in Ep. vi. 5",
		"Test. of the Twelve Patriarchs, Lev. iv. 1",
		"Seneca says (De prov. iv. 4)",
		"Hist. Rom. vi. 22. 6",
		"Phil. ii. 42",
		"more privileged than he. V. 12",
		"Drechsler ( Isaiah ii. 166-169)",
		"Hupfeld (Ps. iv. 450)",
		"Fletcher's Piscatory Eclogues. Ec iv. 5",
		"Mk v. 48",
		"1 Apol. i. 14",
		"2 Clem. vii. 6",
		"Mk v 9",
		"Hist. Eccl. II 1",
		"Vid. Plin. l. 8. c. 22.",
		"Vid. Herodot. l. 2.",
	} {
		out := p.ParseText(plain)
		if strings.Contains(out, "bcv(") {
			t.Fatalf("%s should stay plain: %s", plain, out)
		}
	}
	full := p.ParseText(`2 Esdras vi. 56, 57. (1 John v. 4). Titus i. 5. Tobit i. 21-25, Vulg.`)
	for _, want := range []string{
		`bcv(77,6,56)`, `>2 Esdras vi. 56</ref>`,
		`bcv(62,5,4)`, `>1 John v. 4</ref>`,
		`bcv(56,1,5)`, `>Titus i. 5</ref>`,
		`bcv(88,1,21)`, `>Tobit i. 21-25</ref>`,
	} {
		if !strings.Contains(full, want) {
			t.Fatalf("missing %s in %s", want, full)
		}
	}
	if strings.Contains(full, `bcv(43,5,4)`) || strings.Contains(full, `bcv(15,6,56)`) {
		t.Fatalf("full name opened the wrong book: %s", full)
	}
	short := p.ParseText(`Ps. ii. 8. anticipated from Mk v. 9. Mt v. 14. Lk v. 23. Mk. v. 33.`)
	for _, want := range []string{
		`bcv(19,2,8)`, `>Ps. ii. 8</ref>`,
		`bcv(41,5,9)`, `>Mk v. 9</ref>`,
		`bcv(40,5,14)`, `>Mt v. 14</ref>`,
		`bcv(42,5,23)`, `>Lk v. 23</ref>`,
		`bcv(41,5,33)`, `>Mk. v. 33</ref>`,
	} {
		if !strings.Contains(short, want) {
			t.Fatalf("missing %s in %s", want, short)
		}
	}
	numbered := p.ParseText(`1 Chron. xx. 3. 2 Sam. viii. 18. 1 Pet. v. 10.`)
	for _, want := range []string{
		`bcv(13,20,3)`, `>1 Chron. xx. 3</ref>`,
		`bcv(10,8,18)`, `>2 Sam. viii. 18</ref>`,
		`bcv(60,5,10)`, `>1 Pet. v. 10</ref>`,
	} {
		if !strings.Contains(numbered, want) {
			t.Fatalf("missing %s in %s", want, numbered)
		}
	}
	space := p.ParseText(`not inhabited Jer xvii 6. in Psal. xvi 5. in Zech. xii 10.`)
	for _, want := range []string{
		`bcv(24,17,6)`, `>Jer xvii 6</ref>`,
		`bcv(19,16,5)`, `>Psal. xvi 5</ref>`,
		`bcv(38,12,10)`, `>Zech. xii 10</ref>`,
	} {
		if !strings.Contains(space, want) {
			t.Fatalf("missing %s in %s", want, space)
		}
	}
}

func TestParseTextLinksRomanFiftyAndFollowingVerse(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Targum in Isa. xvi. 1. 5. Targ. Hieros. in Ex. xii. 42. Targum Jon. in Gen. l. 26. Targum in Psal. l. 3. Arab. vers. Deut. i. 44. Targum Jon. in Deut. iii. 4. 14.`)
	for _, want := range []string{
		`bcv(23,16,1)`, `bcv(2,12,42)`, `bcv(1,50,26)`, `bcv(19,50,3)`, `bcv(5,1,44)`, `bcv(5,3,4)`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, plain := range []string{
		"Quaest. is Gen. l. 1. p. 54.",
		"De Bello Jud. l. 5. c. 2.",
		"Hist. Eccl. l. 3. c. 4.",
		"Hist. Rom. vi. 22. 6",
	} {
		out := p.ParseText(plain)
		if strings.Contains(out, "bcv(") {
			t.Fatalf("%s should stay plain: %s", plain, out)
		}
	}
}

func TestParseTextLinksSingleRomanChapters(t *testing.T) {
	got := NewVerseParser("eng").ParseText("Comment. in Hos. i. 1; Comment. in Mic. v. 2; Jarchi in Isa. v. 6; Targum in Cant. i. 1; Matt. i. 17; Heb. v. 8.")
	for _, want := range []string{"bcv(28,1,1)", "bcv(33,5,2)", "bcv(23,5,6)", "bcv(22,1,1)", "bcv(40,1,17)", "bcv(58,5,8)"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, plain := range []string{
		"De Bello Jud. I. 6. c. 5.",
		"a teacher of wisdom. V. 23",
		"cf. v. 24",
	} {
		out := NewVerseParser("eng").ParseText(plain)
		if strings.Contains(out, "bcv(") {
			t.Fatalf("%s should stay plain: %s", plain, out)
		}
	}
}

func TestParseTextMapsHebrewPsalmVerses(t *testing.T) {
	plain := NewVerseParser("eng")
	english := plain.ParseText("Ps. 77:21 and Psalm 54:8 and Ps 23:1.")
	if strings.Contains(english, "bcv(19,77,") || strings.Contains(english, "bcv(19,54,") {
		t.Fatalf("english numbering should leave the Hebrew verses plain: %s", english)
	}
	if !strings.Contains(english, "bcv(19,23,1)") {
		t.Fatalf("Psalm 23:1 = %s", english)
	}
	p := NewVerseParser("eng")
	p.HebrewPsalms = true
	got := p.ParseText("see Ps. 77:21 and Psalm 54:8 and Ps 51:21 and Ps 60:14 and Psalm 1:7 and Ps. 73:36 and Ps 23:1.")
	for _, want := range []string{"bcv(19,77,20)", "bcv(19,54,6)", "bcv(19,51,19)", "bcv(19,60,12)", "bcv(19,23,1)"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "bcv(19,1,") || strings.Contains(got, "bcv(19,73,") || strings.Contains(got, "bcv(19,77,21)") || strings.Contains(got, "bcv(19,54,8)") {
		t.Fatalf("wrong psalm link: %s", got)
	}
	if !strings.Contains(got, ">Ps. 77:21</ref>") || !strings.Contains(got, ">Psalm 54:8</ref>") {
		t.Fatalf("label should keep the Hebrew number: %s", got)
	}
}

func TestParseTextLinksEsdrasAsEzra(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Esdr. 8:28. Esdr. 7:6. Esdr. 3:8. 1 Esdr. 1:10. 2Esdr. 7:20.`)
	for _, want := range []string{
		`bcv(15,8,28)`, `>Esdr. 8:28</ref>`,
		`bcv(15,7,6)`, `>Esdr. 7:6</ref>`,
		`bcv(15,3,8)`, `>Esdr. 3:8</ref>`,
		`bcv(76,1,10)`, `>1 Esdr. 1:10</ref>`,
		`bcv(77,7,20)`, `>2Esdr. 7:20</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	late := p.ParseText("Esdr. 4:31. Esdr. 8:44. Ezra 8:44.")
	if !strings.Contains(late, `bcv(76,4,31)`) || !strings.Contains(late, `>Esdr. 4:31</ref>`) || !strings.Contains(late, `bcv(76,8,44)`) || !strings.Contains(late, `>Esdr. 8:44</ref>`) {
		t.Fatalf("1 Esdras = %s", late)
	}
	if strings.Contains(late, "bcv(15,4,31)") || strings.Contains(late, "bcv(15,8,44)") || strings.Contains(p.ParseText("Ezra 8:44."), "bcv(") {
		t.Fatal("Ezra was given a verse it does not have")
	}
	apocalypse := p.ParseText("Esdras 14:38. Esd. 16:38. Esdr. 14:44. 2 Esdras 16:78. 4 Esdras 14:22. Esdras 7:43. Esd. 8:28. Esdras 14:49. Esdr. 14:49.")
	for _, want := range []string{
		`bcv(77,14,38)`, `>Esdras 14:38</ref>`,
		`bcv(77,16,38)`, `>Esd. 16:38</ref>`,
		`bcv(77,14,44)`, `>Esdr. 14:44</ref>`,
		`bcv(77,16,78)`, `>2 Esdras 16:78</ref>`,
		`bcv(77,14,22)`, `>4 Esdras 14:22</ref>`,
	} {
		if !strings.Contains(apocalypse, want) {
			t.Fatalf("missing %s in %s", want, apocalypse)
		}
	}
	if strings.Contains(apocalypse, "bcv(77,7,43)") || strings.Contains(apocalypse, "bcv(15,8,28)") || strings.Contains(apocalypse, "bcv(77,14,49)") || strings.Contains(apocalypse, "bcv(15,14,") {
		t.Fatalf("ambiguous Esdras citation was linked: %s", apocalypse)
	}
}

func TestParseTextStopsAtLastDeuterocanonVerse(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Tobit 14:15. Sirach 51:30. Wisdom 19:22. Baruch 5:9. Judith 16:25. 1 Maccabees 16:24. 2 Maccabees 15:39. 1 Esdras 9:55. 2 Esdras 16:78. Prayer of Manasseh 1:15.`)
	for _, want := range []string{
		`bcv(88,14,15)`, `bcv(87,51,30)`, `bcv(89,19,22)`, `bcv(70,5,9)`,
		`bcv(80,16,25)`, `bcv(81,16,24)`, `bcv(82,15,39)`, `bcv(76,9,55)`,
		`bcv(77,16,78)`, `bcv(85,1,15)`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, plain := range []string{
		"Tobit 14:16.", "Sirach 51:31.", "Wisdom 19:23.", "Baruch 5:10.",
		"Judith 16:26.", "1 Maccabees 16:25.", "2 Maccabees 15:40.",
		"1 Esdras 9:56.", "2 Esdras 16:79.", "Prayer of Manasseh 1:16.",
	} {
		if strings.Contains(p.ParseText(plain), "bcv(") {
			t.Fatalf("verse past the book was linked: %s -> %s", plain, p.ParseText(plain))
		}
	}
}

func TestParseTextLinksMaccabeesLate(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Macc. 18:8. Macc. 17:1. 4 Macc. 18:8. 1 Macc. 4:16. 3 Macc. 7:23. Odes 14:1.`)
	for _, want := range []string{
		`bcv(84,18,8)`, `>Macc. 18:8</ref>`,
		`bcv(84,17,1)`, `>Macc. 17:1</ref>`,
		`bcv(84,18,8)`, `>4 Macc. 18:8</ref>`,
		`bcv(81,4,16)`, `>1 Macc. 4:16</ref>`,
		`bcv(83,7,23)`, `>3 Macc. 7:23</ref>`,
		`bcv(91,14,1)`, `>Odes 14:1</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, plain := range []string{"Macc. 4:16.", "Macc. 18:25.", "3 Macc. 8:1.", "4 Macc. 19:1.", "4 Macc. 18:25.", "Odes 15:1."} {
		if strings.Contains(p.ParseText(plain), "bcv(") {
			t.Fatalf("macc cite was linked: %s -> %s", plain, p.ParseText(plain))
		}
	}
}

func TestParseTextLinksHebrewChapterBridge(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Isaiah 8:23. Isa. 9:22. Mal. 3:22. Malachi 3:18. Daniel 3:31. Daniel 3:98. Daniel 3:30. Isaiah 9:1.`)
	for _, want := range []string{
		`bcv(23,9,1)`, `>Isaiah 8:23</ref>`,
		`bcv(23,10,1)`, `>Isa. 9:22</ref>`,
		`bcv(39,4,4)`, `>Mal. 3:22</ref>`,
		`bcv(39,3,18)`, `>Malachi 3:18</ref>`,
		`bcv(27,4,1)`, `>Daniel 3:31</ref>`,
		`bcv(27,4,1)`, `>Daniel 3:98</ref>`,
		`bcv(27,3,30)`, `>Daniel 3:30</ref>`,
		`bcv(23,9,1)`, `>Isaiah 9:1</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, plain := range []string{"Malachi 3:25.", "Daniel 3:34."} {
		if strings.Contains(p.ParseText(plain), "bcv(") {
			t.Fatalf("cite was linked: %s -> %s", plain, p.ParseText(plain))
		}
	}
}

func TestParseTextLinksSeptuagintJeremiah(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Jeremiah 38:34. Jeremiah 38:31. Jeremiah 38:35. Jeremiah 27:26. Jeremiah 39:37. Jeremiah 43:23. Jeremiah 47:10. Jeremiah 31:31.`)
	for _, want := range []string{
		`bcv(24,31,34)`, `>Jeremiah 38:34</ref>`,
		`bcv(24,31,31)`, `>Jeremiah 38:31</ref>`,
		`bcv(24,31,37)`, `>Jeremiah 38:35</ref>`,
		`bcv(24,50,26)`, `>Jeremiah 27:26</ref>`,
		`bcv(24,32,37)`, `>Jeremiah 39:37</ref>`,
		`bcv(24,36,23)`, `>Jeremiah 43:23</ref>`,
		`bcv(24,40,10)`, `>Jeremiah 47:10</ref>`,
		`bcv(24,31,31)`, `>Jeremiah 31:31</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(p.ParseText("Jeremiah 38:99."), "bcv(") {
		t.Fatal("Jeremiah 38:99 was linked")
	}
	eng := p.ParseText("Jeremiah 31:31.")
	if strings.Contains(eng, "bcv(24,48,") {
		t.Fatalf("English Jeremiah 31 was moved: %s", eng)
	}
}

func TestParseTextLinksSeptuagintPsalms(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Psalm 67:19. Ps. 15:10. Psalm 70:20. Psalm 117:22. Ps. 118:30. Psalm 101:27. Ps. 101:15. Psalm 21:20. Psalm 9:28. Psalm 23:1. Psalm 50:21.`)
	for _, want := range []string{
		`bcv(19,68,18)`, `>Psalm 67:19</ref>`,
		`bcv(19,16,10)`, `>Ps. 15:10</ref>`,
		`bcv(19,71,20)`, `>Psalm 70:20</ref>`,
		`bcv(19,118,22)`, `>Psalm 117:22</ref>`,
		`bcv(19,119,30)`, `>Ps. 118:30</ref>`,
		`bcv(19,102,26)`, `>Psalm 101:27</ref>`,
		`bcv(19,102,14)`, `>Ps. 101:15</ref>`,
		`bcv(19,22,19)`, `>Psalm 21:20</ref>`,
		`bcv(19,10,7)`, `>Psalm 9:28</ref>`,
		`bcv(19,23,1)`, `>Psalm 23:1</ref>`,
		`bcv(19,50,21)`, `>Psalm 50:21</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, plain := range []string{"Ps. 77:21.", "Psalm 54:8.", "Psalm 151:3.", "Psalm 9:40."} {
		if strings.Contains(p.ParseText(plain), "bcv(19,") {
			t.Fatalf("psalm cite was linked: %s -> %s", plain, p.ParseText(plain))
		}
	}
}

func TestParseTextLinksNumbAndJudgesRoman(t *testing.T) {
	got := NewVerseParser("eng").ParseText("Baal Hatturim in Numb. xxv. 12. Numb. 25:12. Targum in Jud. vi. 38. Josephus (De Bell. Jud. iii. 10).")
	for _, want := range []string{"bcv(4,25,12)", "bcv(7,6,38)"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "bcv(65,") || strings.Contains(got, "bcv(7,3,10)") {
		t.Fatalf("Judges roman false link: %s", got)
	}
}

func TestParseTextLinksDottedRegAndLuc(t *testing.T) {
	got := NewVerseParser("eng").ParseText("1. Reg. xx. 33; 1. Reg. xv. 6; Luc. xxiv. 13; Hagg. ii. 23; Luc. 12. 49; 2 Reg. iv. 16.")
	for _, want := range []string{"bcv(11,20,33)", "bcv(11,15,6)", "bcv(42,24,13)", "bcv(37,2,23)", "bcv(42,12,49)", "bcv(12,4,16)"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "bcv(10,4,16)") || strings.Contains(got, "bcv(9,20,33)") {
		t.Fatalf("Regum opened the wrong book: %s", got)
	}
}

func TestParseTextLinksFullNameChapters(t *testing.T) {
	got := NewVerseParser("eng").ParseText("converted on a single day Acts 2, and the parable of John 6 and Isaiah 140 years and John 3:16.")
	for _, want := range []string{"bcv(44,2,1)", "bcv(43,6,1)", "bcv(43,3,16)"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "bcv(23,140") || strings.Contains(got, ">John 3</ref>") {
		t.Fatalf("full name chapter false link: %s", got)
	}
}

func TestParseTextKeepsEntityDashRange(t *testing.T) {
	got := NewVerseParser("eng").ParseText("The words of Isaiah [Isa 40:29&ndash;31] and 2 Kings 18:15&#150;20.")
	if !strings.Contains(got, `bcv(23,40,29)`) || !strings.Contains(got, "40:29–31") || !strings.Contains(got, `bcv(12,18,15)`) || !strings.Contains(got, "18:15–20") {
		t.Fatalf("dash range: %s", got)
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
	thayer := p.ParseText(`Song of the Three Children 32. Song of the Three 23. Song of the Three, 63. Song of the Three Children, verse 3. Song of the Three Holy Children 1:24. Prayer of Azar. 13. Bel and the Dragon, 33. Bel and the Dragon, verse 36. Bel and the Dragon, vv. 10-15.`)
	for _, want := range []string{
		`bcv(72,1,32)`, `>Song of the Three Children 32</ref>`,
		`bcv(72,1,23)`, `>Song of the Three 23</ref>`,
		`bcv(72,1,63)`, `>Song of the Three, 63</ref>`,
		`bcv(72,1,3)`, `>Song of the Three Children, verse 3</ref>`,
		`bcv(72,1,24)`, `>Song of the Three Holy Children 1:24</ref>`,
		`bcv(72,1,13)`, `>Prayer of Azar. 13</ref>`,
		`bcv(73,1,33)`, `>Bel and the Dragon, 33</ref>`,
		`bcv(73,1,36)`, `>Bel and the Dragon, verse 36</ref>`,
		`bcv(73,1,10)`, `>Bel and the Dragon, vv. 10-15</ref>`,
	} {
		if !strings.Contains(thayer, want) {
			t.Fatalf("missing %s in %s", want, thayer)
		}
	}
	for _, plain := range []string{
		"The Song of the Three Children is a noble expansion.",
		"The History of Bel and the Dragon is another book.",
		"Song of the Three 99.",
		"Bel and the Dragon 50.",
		"Song of the Three Holy Children 2:5.",
	} {
		if strings.Contains(p.ParseText(plain), "bcv(") {
			t.Fatalf("plain title was linked: %s", plain)
		}
	}
}

func TestParseTextLinksSusannaAndManasses(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Hist. Susanna, verse 42. History of Susanna, verse 56. Story of Susanna, verses 55. Susanna, verse 33. Prayer of Manasses 6. Prayer of Manasses, 7. Or. Man. 4. Prayer of Manasseh 1:7.`)
	for _, want := range []string{
		`bcv(75,1,42)`, `>Hist. Susanna, verse 42</ref>`,
		`bcv(75,1,56)`, `>History of Susanna, verse 56</ref>`,
		`bcv(75,1,55)`, `>Story of Susanna, verses 55</ref>`,
		`bcv(75,1,33)`, `>Susanna, verse 33</ref>`,
		`bcv(85,1,6)`, `>Prayer of Manasses 6</ref>`,
		`bcv(85,1,7)`, `>Prayer of Manasses, 7</ref>`,
		`bcv(85,1,4)`, `>Or. Man. 4</ref>`,
		`bcv(85,1,7)`, `>Prayer of Manasseh 1:7</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Count(got, `bcv(85,1,7)`) != 2 {
		t.Fatalf("manasseh verses = %s", got)
	}
	for _, plain := range []string{
		"The History of Susanna is another title.",
		"Hist. Susanna, Genesis stays.",
		"Susanna, verse 99.",
		"Prayer of Manasses 30.",
		"Or. Man. Prayer of the king.",
	} {
		if strings.Contains(p.ParseText(plain), "bcv(") {
			t.Fatalf("plain title was linked: %s", plain)
		}
	}
}

func TestParseTextLinksEzraJamesAndJohn(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Ez. 36:25. Ez. 2:26. Ez. 10:23. Ja. 1:27. Ja. 5:15. Jo. 4:22. Jo. 1:32. 1 Jo. 5:4. Ezk. 20:8. Joel 2:1.`)
	for _, want := range []string{
		`bcv(26,36,25)`, `>Ez. 36:25</ref>`,
		`bcv(15,2,26)`, `>Ez. 2:26</ref>`,
		`bcv(15,10,23)`, `>Ez. 10:23</ref>`,
		`bcv(59,1,27)`, `>Ja. 1:27</ref>`,
		`bcv(59,5,15)`, `>Ja. 5:15</ref>`,
		`bcv(43,4,22)`, `>Jo. 4:22</ref>`,
		`bcv(43,1,32)`, `>Jo. 1:32</ref>`,
		`bcv(62,5,4)`, `>1 Jo. 5:4</ref>`,
		`bcv(26,20,8)`, `>Ezk. 20:8</ref>`,
		`bcv(29,2,1)`, `>Joel 2:1</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, plain := range []string{"Ez. 49:1.", "Ja. 6:1.", "Jo. 22:1."} {
		if strings.Contains(p.ParseText(plain), "bcv(") {
			t.Fatalf("plain cite was linked: %s", plain)
		}
	}
}

func TestParseTextLinksPhilipAsPhilippians(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Philip. 3:12. Philip. 3:21. Philip. 4:13. Philippians 4:13. Phi. 1:1.`)
	for _, want := range []string{
		`bcv(50,3,12)`, `>Philip. 3:12</ref>`,
		`bcv(50,3,21)`, `>Philip. 3:21</ref>`,
		`bcv(50,4,13)`, `>Philip. 4:13</ref>`,
		`bcv(50,4,13)`, `>Philippians 4:13</ref>`,
		`bcv(50,1,1)`, `>Phi. 1:1</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
}

func TestParseTextLinksJudAsJudges(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Jud 9:20. Jud 18:31. Jud 21:19. Jud 1:13. Judges 7:1. Jude 1:13. Judith 8:1.`)
	for _, want := range []string{
		`bcv(7,9,20)`, `>Jud 9:20</ref>`,
		`bcv(7,18,31)`, `>Jud 18:31</ref>`,
		`bcv(7,21,19)`, `>Jud 21:19</ref>`,
		`bcv(65,1,13)`, `>Jud 1:13</ref>`,
		`bcv(7,7,1)`, `>Judges 7:1</ref>`,
		`bcv(65,1,13)`, `>Jude 1:13</ref>`,
		`bcv(80,8,1)`, `>Judith 8:1</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, plain := range []string{"Jud 50:20.", "Antiqu. Jud. 50:20.", "the Testament says Jud 5:1.", "Pt. 5:2.", "Ti 3:2.", "Ti 1:11."} {
		if strings.Contains(p.ParseText(plain), "bcv(") {
			t.Fatalf("linked a citation that stays text: %s -> %s", plain, p.ParseText(plain))
		}
	}
}

func TestParseTextLinksFullPairNames(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Timothy 6:16. Peter 5:4. Thessalonians 5:23. Samuel 31:13. Kings 23:4. Chronicles 36:8. Corinthians 15:42. 1 Timothy 4:12. 2 Timothy 1:7. 2 Samuel 1:1. 1 Kings 8:44. 1 Chronicles 29:1. 2 Corinthians 13:14.`)
	for _, want := range []string{
		`bcv(54,6,16)`, `>Timothy 6:16</ref>`,
		`bcv(60,5,4)`, `>Peter 5:4</ref>`,
		`bcv(52,5,23)`, `>Thessalonians 5:23</ref>`,
		`bcv(9,31,13)`, `>Samuel 31:13</ref>`,
		`bcv(12,23,4)`, `>Kings 23:4</ref>`,
		`bcv(14,36,8)`, `>Chronicles 36:8</ref>`,
		`bcv(46,15,42)`, `>Corinthians 15:42</ref>`,
		`bcv(54,4,12)`, `>1 Timothy 4:12</ref>`,
		`bcv(55,1,7)`, `>2 Timothy 1:7</ref>`,
		`bcv(10,1,1)`, `>2 Samuel 1:1</ref>`,
		`bcv(11,8,44)`, `>1 Kings 8:44</ref>`,
		`bcv(13,29,1)`, `>1 Chronicles 29:1</ref>`,
		`bcv(47,13,14)`, `>2 Corinthians 13:14</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	pe := p.ParseText(`Pe 4:13. 1 Pe 1:2. 2 Pe 3:18. Pet. 5:4.`)
	for _, want := range []string{`bcv(60,4,13)`, `bcv(60,1,2)`, `bcv(61,3,18)`, `bcv(60,5,4)`} {
		if !strings.Contains(pe, want) {
			t.Fatalf("missing %s in %s", want, pe)
		}
	}
	for _, plain := range []string{"Timothy 4:12.", "Peter 3:12.", "Thessalonians 1:8.", "Samuel 2:30.", "Kings 8:44.", "Chronicles 29:1.", "Corinthians 6:14.", "Pe 1:22.", "Pe 2:19."} {
		if strings.Contains(p.ParseText(plain), "bcv(") {
			t.Fatalf("shared chapter was linked: %s", plain)
		}
	}
}

func TestParseTextLinksPairedLetters(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Tim. 5:18. Pet. 5:12. Thess. 5:23. Thess. 4:16. 1 Tim. 4:12. 2 Tim. 1:7.`)
	for _, want := range []string{
		`bcv(54,5,18)`, `>Tim. 5:18</ref>`,
		`bcv(60,5,12)`, `>Pet. 5:12</ref>`,
		`bcv(52,5,23)`, `>Thess. 5:23</ref>`,
		`bcv(52,4,16)`, `>Thess. 4:16</ref>`,
		`bcv(54,4,12)`, `>1 Tim. 4:12</ref>`,
		`bcv(55,1,7)`, `>2 Tim. 1:7</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, plain := range []string{"Tim. 4:12.", "Pet. 1:2.", "Thess. 2:1.", "Thess. 6:14.", "Pet. 8:9.", "Apoc. Pet. 1:2."} {
		if strings.Contains(p.ParseText(plain), "bcv(") {
			t.Fatalf("ambiguous cite was linked: %s", plain)
		}
	}
}

func TestParseTextLinksJoelFour(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Joel 4:13. Joel. 4:18. Joel 3:14. Joe 3:13.`)
	for _, want := range []string{
		`bcv(29,3,13)`, `>Joel 4:13</ref>`,
		`bcv(29,3,18)`, `>Joel. 4:18</ref>`,
		`bcv(29,3,14)`, `>Joel 3:14</ref>`,
		`bcv(29,3,13)`, `>Joe 3:13</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(p.ParseText("Joel 4:22."), "bcv(") {
		t.Fatal("Joel 4:22 was linked")
	}
}

func TestParseTextLinksBaruchSix(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Baruch 6:27. Bar. 6:40. Baruch 1:19. Bar. 5:4. Baruch 6:73.`)
	for _, want := range []string{
		`bcv(79,1,27)`, `>Baruch 6:27</ref>`,
		`bcv(79,1,40)`, `>Bar. 6:40</ref>`,
		`bcv(70,1,19)`, `>Baruch 1:19</ref>`,
		`bcv(70,5,4)`, `>Bar. 5:4</ref>`,
		`bcv(79,1,73)`, `>Baruch 6:73</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, plain := range []string{"Baruch 6:99.", "Baruch 6:74.", "3 Baruch 6:1."} {
		if strings.Contains(p.ParseText(plain), "bcv(79,") {
			t.Fatalf("Baruch 6 was linked too far: %s", plain)
		}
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
	path := home + "/biblemate/data/original/AHGB.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("AHGB is not installed")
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
	heading := AddBibleWordTooltips(`<u><b><ref onclick='document.title="Ps 23"'>Ps 23</ref></b></u>`, "CSB")
	if strings.Contains(heading, "document.title") || strings.Contains(heading, "<ref") || !strings.Contains(heading, "<u><b>Ps 23</b></u>") {
		t.Fatalf("psalm heading: %s", heading)
	}
	kept := AddBibleWordTooltips(`<ref onclick='document.title="BIBLE:::John 3:16"'>John 3:16</ref>`, "CSB")
	if !strings.Contains(kept, `BIBLE:::John 3:16`) {
		t.Fatalf("bible command: %s", kept)
	}
	psalm := AddBibleWordTooltips(`<sup><ref onclick='bn(19, 23, 1, "[†1-6]")'>&oplus;</ref></sup><sup><ref onclick='bn(19, 23, 1, "ⓓ")'>&oplus;</ref></sup>`, "ESV2016")
	if !strings.Contains(psalm, ">†1-6</ref>") || !strings.Contains(psalm, ">ⓓ</ref>") || strings.Contains(psalm, "oplus") {
		t.Fatalf("psalm marks: %s", psalm)
	}
	if out2 != `<grk id="w050393" data-word="w050393" class="tooltip-word c10398 G1510">Ἦν</grk>` {
		t.Fatalf("expected merged class attribute, got %s", out2)
	}
}

func TestCSBPsalmHeadingIsText(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	path := home + "/biblemate/data/bibles/CSB.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("CSB is not installed")
	}
	conn, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var scripture string
	if err := conn.QueryRow(`SELECT Scripture FROM Bible WHERE Book=19 AND Chapter=23`).Scan(&scripture); err != nil {
		t.Fatal(err)
	}
	out := AddBibleWordTooltips(scripture, "CSB")
	if strings.Contains(out, "document.title") || !strings.Contains(out, ">Ps 23</b>") || !strings.Contains(out, "The Good Shepherd") {
		t.Fatalf("Psalm 23 heading: %s", out[:400])
	}
}

func TestParseTextLinksCrossBookDash(t *testing.T) {
	p := NewVerseParser("eng")
	got := p.ParseText(`Harley 5537. 1 Jn. 5:14-2 Jn. 5 missing. Rom. 8:1-2 stays a range. (1 Kings 16:29-2 Kings 10). (2 Cor. 1:22-2 Cor. 2:4). 1 John 5:14-2 John 5 missing. (1 Chr. 10:1-2 Chr. 36).`)
	for _, want := range []string{
		`bcv(62,5,14)`, `>1 Jn. 5:14</ref>`, `bcv(63,1,5)`, `>2 Jn. 5</ref>`,
		`>Rom. 8:1-2</ref>`,
		`bcv(11,16,29)`, `>1 Kings 16:29</ref>`, `bcv(12,10,1)`, `>2 Kings 10</ref>`,
		`bcv(47,1,22)`, `>2 Cor. 1:22</ref>`, `bcv(47,2,4)`, `>2 Cor. 2:4</ref>`,
		`>1 John 5:14</ref>`, `>2 John 5</ref>`,
		`bcv(13,10,1)`, `>1 Chr. 10:1</ref>`, `bcv(14,36,1)`, `>2 Chr. 36</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, `bcv(43,5,1)`) || strings.Contains(got, `>1 Kings 16:29-2</ref>`) {
		t.Fatalf("cross book swallowed the next number: %s", got)
	}
}

func TestNavigationLineKeepsPrefaceAndInscription(t *testing.T) {
	preface, ok := NavigationLine("eng", "Lam 0:1")
	if !ok || preface.Book != 25 || preface.Chapter != 0 || preface.Verse != 1 {
		t.Fatalf("preface = %+v %v", preface, ok)
	}
	short, ok := NavigationLine("eng", "Lamentations 0")
	if !ok || short.Chapter != 0 || short.Verse != 1 {
		t.Fatalf("chapter only = %+v %v", short, ok)
	}
	inscription, ok := NavigationLine("eng", "Dan 5:0")
	if !ok || inscription.Book != 27 || inscription.Chapter != 5 || inscription.Verse != 0 {
		t.Fatalf("inscription = %+v %v", inscription, ok)
	}
	chinese, ok := NavigationLine("tc", "哀歌 0:1")
	if !ok || chinese.Book != 25 || chinese.Chapter != 0 || chinese.Verse != 1 {
		t.Fatalf("chinese = %+v %v", chinese, ok)
	}
	for _, query := range []string{"John 0:1", "John 3:16", "see Lam 0:1", "Lam 0:1-2"} {
		if _, ok := NavigationLine("eng", query); ok {
			t.Fatalf("%s should stay out of navigation", query)
		}
	}
	p := NewVerseParser("eng")
	if refs := p.ExtractAllReferences("Lam 0:1. Dan 5:0.", false); len(refs) != 0 {
		t.Fatalf("commentary parser accepted a stored line: %+v", refs)
	}
	linked := p.ParseText("The preface is Lam 0:1 and the heading is Dan 5:0.")
	if strings.Contains(linked, "bcv(25,0,1)") || strings.Contains(linked, "bcv(27,5,0)") {
		t.Fatalf("stored line became a citation: %s", linked)
	}
}
