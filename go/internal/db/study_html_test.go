package db

import (
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestChinesePlainStudyCiteOpens(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	path := home + "/biblemate/data/data/exlb3.data"
	if _, err := os.Stat(path); err != nil {
		t.Skip(err)
	}
	plain := FetchDataEntry(path, "exlbt_tc", "HIT669")
	if !strings.Contains(plain, `[45,11,36]`) || strings.Contains(plain, "羅馬書 11:36</a>") || strings.Count(plain, `[66,1,6]`) != 1 {
		t.Fatalf("romans: %s", plain[max(0, strings.Index(plain, "羅馬書")-40):])
	}
	phlm := FetchDataEntry(path, "exlbt_tc", "HIT4")
	if !strings.Contains(phlm, `[57,1,1]`) || strings.Contains(phlm, "腓利門書 1:1</a>") {
		t.Fatalf("philemon missing")
	}
	matthew := FetchDataEntry(path, "exlbt_tc", "TOR98")
	if !strings.Contains(matthew, `[40,24,3]`) || strings.Contains(matthew, "太 24:3</u>") {
		t.Fatalf("matthew missing")
	}
	kings := FetchDataEntry(path, "exlbl_tc", "BL1022")
	if !strings.Contains(kings, `[12,6,24]`) || !strings.Contains(kings, ">王下6:24-7</ref>") {
		t.Fatalf("kings range")
	}
	macc := FetchDataEntry(path, "exlbl_tc", "BL792")
	if !strings.Contains(macc, `[81,9,73]`) || strings.Contains(macc, "瑪加伯上 9:73。") && !strings.Contains(macc, ">瑪加伯上 9:73</ref>") {
		t.Fatalf("maccabees")
	}
	joshua := FetchDataEntry(path, "exlbt_tc", "HIT941")
	if !strings.Contains(joshua, `[6,18,11]`) || !strings.Contains(joshua, ">書 18:11-19:48</ref>") || strings.Contains(joshua, "書 18:11-19</ref>") {
		t.Fatalf("joshua range")
	}
	english := FetchDataEntry(path, "exlbt", "HIT955")
	if strings.Contains(english, `bcv(45,11,36)`) && strings.Contains(english, "羅馬書") {
		t.Fatalf("english article was parsed as Chinese")
	}
}

func TestLexiconKeepsOriginalWordSpaces(t *testing.T) {
	got := PrepareStudyHTML(`especially neg. <heb> </heb><heb>לֹא</heb> <grk> </grk><img src="a.png"/>`)
	if strings.Contains(got, "<heb> </heb>") || strings.Contains(got, "<grk> </grk>") || !strings.Contains(got, "<heb>&nbsp;</heb>") || !strings.Contains(got, "<grk>&nbsp;</grk>") {
		t.Fatal(got)
	}
	if strings.Contains(PrepareStudyHTML(`<heb></heb>`), "&nbsp;") {
		t.Fatal("an empty tag with no space was filled")
	}
}

func TestBDBWordIsNotSplitByAControlCharacter(t *testing.T) {
	got := PrepareStudyHTML("<bdbheb>יָ\u0098צְאוּ</bdbheb>")
	if strings.Contains(got, "\u0098") || !strings.Contains(got, "יָצְאוּ") {
		t.Fatalf("word = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/lexicons/BDB.lexicon"
	if _, err := os.Stat(path); err != nil {
		t.Skip("BDB not installed")
	}
	live := FetchLexiconEntry(path, "BDB336")
	if strings.Contains(live, "\u0098") || !strings.Contains(live, "יָצְאוּ") {
		t.Fatalf("joshua: %.160s", live)
	}
	how := PrepareStudyHTML("<bdbheb>ֵ\u0098איכָכָה</bdbheb>")
	if strings.Contains(how, "ֵא") || !strings.Contains(how, "אֵיכָכָה") {
		t.Fatalf("how = %s", how)
	}
	entry := FetchLexiconEntry(path, "BDB365")
	if strings.Contains(entry, "ֵאיכ") || !strings.Contains(entry, "אֵיכ") {
		t.Fatalf("how live: %.180s", entry)
	}
	thousand := PrepareStudyHTML("<bdbheb>ֶ\u05ab אלֶף</bdbheb>")
	if strings.Contains(thousand, ">ֶ") || !strings.Contains(thousand, "אֶ\u05abלֶף") {
		t.Fatalf("thousand = %s", thousand)
	}
	liveThousand := FetchLexiconEntry(path, "BDB502")
	if strings.Contains(liveThousand, ">ֶ") || !strings.Contains(liveThousand, "אֶ\u05abלֶף") {
		t.Fatalf("thousand live: %.180s", liveThousand)
	}
	gave := PrepareStudyHTML("<bdbheb>וְלֹא ָנתְנוּ</bdbheb>")
	if strings.Contains(gave, " ָ") || !strings.Contains(gave, "וְלֹא נָתְנוּ") {
		t.Fatalf("gave = %s", gave)
	}
	liveGave := FetchLexiconEntry(path, "BDB2090")
	if strings.Contains(liveGave, " ָנ") || !strings.Contains(liveGave, "נָתְנוּ") {
		t.Fatalf("gave live: %.180s", liveGave)
	}
	badRef := PrepareStudyHTML(`<checkingNeeded/><ref ref="Deut 20:22" onclick="bcv(5,20,22)">Deut 20:22</ref> <checkingNeeded/><ref onclick="bcv(9,4,1)">1Sam 4:1-5:12</ref>`)
	if strings.Contains(badRef, "bcv(5,20,22)") || strings.Contains(badRef, "checkingNeeded") || !strings.Contains(badRef, "Deut 20:22") {
		t.Fatalf("bad ref = %s", badRef)
	}
	if !strings.Contains(badRef, "emitEvent('bcv', [9,4,1])") || !strings.Contains(badRef, "1Sam 4:1-5:12") {
		t.Fatalf("range = %s", badRef)
	}
	kings := FetchLexiconEntry(path, "BDB17")
	if strings.Contains(kings, "bcv(11,50,1)") || strings.Contains(kings, "checkingNeeded") || !strings.Contains(kings, "1Kgs 50:1") {
		t.Fatalf("kings: %.220s", kings[strings.Index(kings, "1Kgs"):])
	}
	walked := PrepareStudyHTML("<bdbheb>ָ\u0099הלְכוּ</bdbheb>")
	if strings.Contains(walked, "\u0099") || !strings.Contains(walked, "הָלְכוּ") {
		t.Fatalf("walked = %s", walked)
	}
	water := PrepareStudyHTML("<bdbheb>וְחֵ֨מַת ַ\u0099מיִם</bdbheb>")
	if strings.Contains(water, "\u0099") || !strings.Contains(water, "מַיִם") {
		t.Fatalf("water = %s", water)
	}
	heal := PrepareStudyHTML("<bdbheb>רְָ\u0088פא</bdbheb>")
	if strings.Contains(heal, "\u0088") || !strings.Contains(heal, "רְָפא") {
		t.Fatalf("heal = %s", heal)
	}
	beside := PrepareStudyHTML("<bdbheb>אַָ\u0089צל</bdbheb>")
	if strings.Contains(beside, "\u0089") || !strings.Contains(beside, "אַָצל") {
		t.Fatalf("beside = %s", beside)
	}
	went := PrepareStudyHTML("<bdbheb>הֹלָכֶ\u008bתי</bdbheb>")
	if strings.Contains(went, "\u008b") || strings.Contains(went, "כֶא") || !strings.Contains(went, "הֹלָכֶתי") {
		t.Fatalf("went = %s", went)
	}
	besom := PrepareStudyHTML("<heb>מִטְאֲטֵ\u008b</heb>")
	if strings.Contains(besom, "\u008b") || !strings.Contains(besom, "מִטְאֲטֵא") {
		t.Fatalf("besom = %s", besom)
	}
	liveWalked := FetchLexiconEntry(path, "BDB2162")
	if strings.Contains(liveWalked, "\u0099") || strings.Contains(liveWalked, "\u008b") || !strings.Contains(liveWalked, "הָלְכוּ") || !strings.Contains(liveWalked, "הֹלָכֶתי") {
		t.Fatalf("walked live: %.240s", liveWalked)
	}
}

func TestHastingsHeadingOpensTheEncyclopedia(t *testing.T) {
	got := PrepareStudyHTML(`<h1 class="window"><ref onclick="searchEncyclopedia('HAS')">Phoenicia, PhNicians</ref></h1><h1 class="window"><ref onclick="searchEncyclopedia('HAS')">Mss</ref></h1>`)
	if strings.Contains(got, "searchEncyclopedia") || !strings.Contains(got, `emitEvent('searchEntry', ['HAS', 'Phoenicia, PhNicians'])`) || !strings.Contains(got, `emitEvent('searchEntry', ['HAS', 'Mss'])`) {
		t.Fatalf("heading = %s", got)
	}
	home, _ := os.UserHomeDir()
	enc := home + "/biblemate/data/data/encyclopedia.data"
	if _, err := os.Stat(enc); err != nil {
		return
	}
	live := FetchDataEntry(enc, "HAS", "HAS4365")
	if strings.Contains(live, "searchEncyclopedia") || !strings.Contains(live, `emitEvent('searchEntry', ['HAS', 'Phoenicia, PhNicians'])`) {
		t.Fatalf("phoenicia: %.180s", live)
	}
}

func TestStudyNoteReferenceOpensVerse(t *testing.T) {
	in := `<a class="B" href="C:@500 1:14">John 1:14</a> <a class="B" href="C:@690 2:2">1 John 2:2</a> <a href="C:@1000 0:0">intro</a> <a href="C:@290 40:25-26">Isa. 40:25–26</a> <a href='C:@10 1:1'>1:1</a>`
	out := rewriteStudyNoteRefs(in)
	if !strings.Contains(out, `emitEvent('cr', [500,1,14])`) || !strings.Contains(out, `emitEvent('cr', [690,2,2])`) || !strings.Contains(out, `emitEvent('cr', [290,40,25])`) || !strings.Contains(out, `emitEvent('cr', [10,1,1])`) || strings.Contains(out, "C:@") {
		t.Fatalf("study refs = %s", out)
	}
	if !strings.Contains(out, `emitEvent('studyArticle', [1000])`) {
		t.Fatalf("article link = %s", out)
	}
}

func TestUBABibleLinkBecomesVerse(t *testing.T) {
	in := `<p>cf. <ref onclick='document.title="BIBLE:::Joh 7:50-51"'>Joh 7:50-51</ref>.</p>`
	out := rewriteLinkEvents(in)
	if !strings.Contains(out, `emitEvent('bcv', [43,7,50])`) || !strings.Contains(out, ">Joh 7:50-51</ref>") {
		t.Fatalf("uba link = %s", out)
	}
	if strings.Contains(out, "BIBLE:::") {
		t.Fatalf("uba command left in place: %s", out)
	}
}

func TestBSBFootnote(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/bibles/BSB.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("BSB not installed")
	}
	td := GetTooltipData("bn,BSB,43,3,3,[1]", "", "", "", "", "", path, nil)
	if td == nil || !strings.Contains(td.Description, "born from above") {
		t.Fatalf("footnote = %+v", td)
	}
	cmd := getBNData("bn,BSB,2,20,12,[1]", path)
	if cmd == nil || !strings.Contains(cmd.Description, `emitEvent('bcv', [49,6,2])`) {
		t.Fatalf("commandment footnote = %+v", cmd)
	}
	list := getBNData("bn,BSB,46,5,13,[1]", path)
	if list == nil || !strings.Contains(list.Description, `emitEvent('bcv', [5,17,7])`) || !strings.Contains(list.Description, `emitEvent('bcv', [5,24,7])`) || !strings.Contains(list.Description, "24:7</ref>") {
		t.Fatalf("deuteronomy list = %+v", list)
	}
}

func TestNASBFootnoteOpensChronicles(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/bibles/NASB2020.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("NASB2020 not installed")
	}
	td := getBNData("bn,NASB2020,1,10,3,[156]", path)
	if td == nil || !strings.Contains(td.Description, `emitEvent('bcv', [13,1,6])`) || strings.Contains(td.Description, "1\u2009Chr") {
		t.Fatalf("chronicles footnote = %+v", td)
	}
}

func TestNASBFootnoteOpensSameBook(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/bibles/NASB2020.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("NASB2020 not installed")
	}
	mesh := getBNData("bn,NASB2020,13,6,12,[68]", path)
	if mesh == nil || !strings.Contains(mesh.Description, `emitEvent('bcv', [13,9,11])`) || !strings.Contains(mesh.Description, ">9:11</ref>") {
		t.Fatalf("chronicles cross note = %+v", mesh)
	}
	reuel := getBNData("bn,NASB2020,4,2,14,[12]", path)
	if reuel == nil || !strings.Contains(reuel.Description, `emitEvent('bcv', [4,1,14])`) {
		t.Fatalf("numbers cf = %+v", reuel)
	}
	nahash := getBNData("bn,NASB2020,9,10,27,[100]", path)
	if nahash == nil || !strings.Contains(nahash.Description, `emitEvent('bcv', [9,11,1])`) {
		t.Fatalf("samuel note = %+v", nahash)
	}
	esv := home + "/biblemate/data_custom/bibles/ESV2016.bible"
	if _, err := os.Stat(esv); err == nil {
		garments := getBNData("bn,ESV2016,2,35,19,[2]", esv)
		if garments == nil || !strings.Contains(garments.Description, `emitEvent('bcv', [2,31,10])`) || !strings.Contains(garments.Description, ">31:10</ref>") {
			t.Fatalf("esv see = %+v", garments)
		}
	}
	aram := getBNData("bn,NASB2020,27,4,1,[90]", path)
	if aram == nil || strings.Contains(aram.Description, "bcv(") || strings.Contains(aram.Description, "emitEvent('bcv'") {
		t.Fatalf("aramaic chapter number was linked: %+v", aram)
	}
	if _, err := os.Stat(esv); err != nil {
		return
	}
	judges := getBNData("bn,ESV2016,7,18,7,[1]", esv)
	if judges == nil || !strings.Contains(judges.Description, `emitEvent('bcv', [7,18,10])`) || !strings.Contains(judges.Description, ">18:10</ref>") {
		t.Fatalf("compare footnote = %+v", judges)
	}
	bezalel := getBNData("bn,ESV2016,2,36,10,[2]", esv)
	if bezalel == nil || !strings.Contains(bezalel.Description, `emitEvent('bcv', [2,35,30])`) || !strings.Contains(bezalel.Description, `emitEvent('bcv', [2,37,1])`) {
		t.Fatalf("compare list = %+v", bezalel)
	}
	counselor := getBNData("bn,ESV2016,43,14,16,[6]", esv)
	if counselor == nil || !strings.Contains(counselor.Description, `emitEvent('bcv', [43,14,26])`) || !strings.Contains(counselor.Description, `emitEvent('bcv', [43,16,7])`) {
		t.Fatalf("also list = %+v", counselor)
	}
	foreigner := getBNData("bn,ESV2016,20,27,13,[2]", esv)
	if foreigner == nil || !strings.Contains(foreigner.Description, `emitEvent('bcv', [20,20,16])`) {
		t.Fatalf("see also = %+v", foreigner)
	}
}

func TestNLTBookCodeOpensVerse(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/bibles/NLT2015.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("NLT not installed")
	}
	ceased := getBNData("bn,NLT2015,1,2,2,a", path)
	if ceased == nil || !strings.Contains(ceased.Description, `emitEvent('bcv', [1,2,3])`) || strings.Contains(ceased.Description, "B:") {
		t.Fatalf("genesis address = %+v", ceased)
	}
	lodebar := getBNData("bn,NLT2015,6,13,26,a", path)
	if lodebar == nil || !strings.Contains(lodebar.Description, `emitEvent('bcv', [10,9,4])`) || !strings.Contains(lodebar.Description, ">2 Sam 9:4<") {
		t.Fatalf("samuel address = %+v", lodebar)
	}
}

func TestCNETStudyNoteOpensVerse(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/bibles/CNETn.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("CNET notes not installed")
	}
	note := getBNData("bn,CNETn,1,2,1,[56]", path)
	if note == nil || !strings.Contains(note.Description, `emitEvent('cr', [10,1,1])`) || strings.Contains(note.Description, "C:@") || !strings.Contains(note.Description, ">1:1<") {
		t.Fatalf("genesis note = %+v", note)
	}
}

func TestESVStudyNoteOmitsNavigation(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/bibles/ESV2016.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("ESV not installed")
	}
	td := getBNData("bn,ESV2016,19,23,1,[†1-6]", path)
	if td == nil || !strings.Contains(td.Description, "Shepherd") {
		t.Fatalf("note = %+v", td)
	}
	if strings.Contains(td.Description, "TOC") || strings.Contains(strings.ToLower(td.Description), "<script") || strings.Contains(td.Description, "hArr") {
		t.Fatalf("navigation footer remains: %s", td.Description)
	}
}

func TestESVStudyArticle(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/bibles/ESV2016.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("ESV not installed")
	}
	if !HasStudyArticle(path, 1) || HasStudyArticle(path, 0) {
		t.Fatal("Genesis introduction should be the only book-0 article required here")
	}
	html := FetchStudyArticle(path, 1)
	if !strings.Contains(html, "Introduction to Genesis") {
		t.Fatalf("intro missing: %.200s", html)
	}
	if !strings.Contains(html, `emitEvent('cr', [10,1,1])`) || !strings.Contains(html, `emitEvent('studyArticle', [20])`) || !strings.Contains(html, `emitEvent('studyArticle', [1000])`) {
		t.Fatal("introduction links were not rewritten")
	}
	if strings.Contains(strings.ToLower(html), "<script") || strings.Contains(html, `src="../`) {
		t.Fatal("page script or missing picture remains")
	}
	if !strings.Contains(html, "data:image") {
		t.Fatal("embedded chart was removed")
	}
	lib := FetchStudyArticle(path, 1000)
	if !strings.Contains(lib, "Global Study Bible") {
		t.Fatalf("library = %.160s", lib)
	}
}

func TestRepairTreasuryMarkup(t *testing.T) {
	in := `from the Saxon <lat>fleon</span>, to fly. into <heb>&#x05D6;</span>, seven. <a href="../dictionary/H2053.html">H2053</a>`
	out := PrepareStudyHTML(in)
	if strings.Contains(out, "</span>") || strings.Contains(out, "dictionary/") {
		t.Fatalf("broken markup remains: %s", out)
	}
	if !strings.Contains(out, "<lat>fleon</lat>") || !strings.Contains(out, "<heb>&#x05D6;</heb>") {
		t.Fatalf("words not closed: %s", out)
	}
	if !strings.Contains(out, `emitEvent('lex', ['H2053'])`) || !strings.Contains(out, ">H2053</ref>") {
		t.Fatalf("dictionary link: %s", out)
	}
}

func TestRepairCrossedEmphasis(t *testing.T) {
	in := `<p align="center"><i><b>THE SONG OF THE BOW</i><br>quote</p><p>David’s <i>In Memoriam</b></i> friend</p>`
	out := repairCrossedEmphasis(in)
	if !strings.Contains(out, `<i><b>THE SONG OF THE BOW</b></i>`) {
		t.Fatalf("heading bold still open: %s", out)
	}
	if strings.Contains(out, `Memoriam</b>`) || !strings.Contains(out, `<i>In Memoriam</i>`) {
		t.Fatalf("italic phrase still closes bold: %s", out)
	}
}

func TestApplyStudyDarkInk(t *testing.T) {
	in := `<span style="color:#000080;font-weight:bold;">A.M.</span> <span style="color:#008000">note</span> <span style="color:gray">side</span> <span style="color:#4D80B3">1</span> <td style='background:#DDDDFF'><span style='color:black'>Kings of Judah</span></td> <td style='background:#B4FFFF'><span style='color:black'>Under Jeconiah</span></td> <td style='background:#FFFFB4'>Joseph</td> <span style="border-color:black">x</span> <span style='color:white'>Chronology</span>`
	out := ApplyStudyDark(in)
	if strings.Contains(strings.ToLower(out), "#000080") || strings.Contains(strings.ToLower(out), "#008000") || strings.Contains(strings.ToLower(out), "#4d80b3") || strings.Contains(out, "color:gray") || strings.Contains(out, "'color:black'") || strings.Contains(strings.ToLower(out), "#ddddff") || strings.Contains(strings.ToLower(out), "#b4ffff") || strings.Contains(strings.ToLower(out), "#ffffb4") {
		t.Fatalf("dark ink remains: %s", out)
	}
	if !strings.Contains(out, "#93c5fd") || !strings.Contains(out, "#86efac") || !strings.Contains(out, "#d1d5db") || !strings.Contains(out, "color:#e5e7eb") || !strings.Contains(out, "background:#2c2c54") || !strings.Contains(out, "background:#1a3f42") || !strings.Contains(out, "background:#3a3414") || !strings.Contains(out, "border-color:black") || !strings.Contains(out, "color:white") || !strings.Contains(out, "Kings of Judah") || !strings.Contains(out, "Joseph") {
		t.Fatalf("light ink missing: %s", out)
	}
	grid := ApplyStudyDark(`<td style='border:solid windowtext 1.0pt;border-bottom:solid windowtext 1.0pt'>`)
	if strings.Contains(strings.ToLower(grid), "windowtext") || !strings.Contains(grid, "border:solid #9ca3af") || !strings.Contains(grid, "border-bottom:solid #9ca3af") {
		t.Fatalf("chart grid: %s", grid)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cBarnes.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := ApplyStudyDark(FetchCommentary(path, 11, 15, 0, "eng"))
	if strings.Contains(live, "color:black") || strings.Contains(strings.ToLower(live), "#ddddff") || strings.Contains(strings.ToLower(live), "windowtext") || !strings.Contains(live, "Kings of Judah") || !strings.Contains(live, "#e5e7eb") || !strings.Contains(live, "background:#2c2c54") || !strings.Contains(live, "#9ca3af") {
		t.Fatal("Barnes chart heading stays black")
	}
	clarke := ApplyStudyDark(FetchCommentary(home+"/biblemate/data/commentaries/cClarke.commentary", 1, 31, 0, "eng"))
	if strings.Contains(strings.ToLower(clarke), "#ffffb4") || !strings.Contains(clarke, "background:#3a3414") {
		t.Fatal("Clarke yellow chart cell stays bright")
	}
	plain := ApplyStudyDark(`<td style='background:#E2E2E2'>labor</td><td style='background:#CACACA'>Bilhah</td><td style='background:#B4CACA'>Zilpah</td><td style='background:fuchsia'>Rachel</td><td style='background:#B4FFB4'>Ministry</td>`)
	low := strings.ToLower(plain)
	if strings.Contains(low, "#e2e2e2") || strings.Contains(low, "#cacaca") || strings.Contains(low, "#b4caca") || strings.Contains(low, "fuchsia") || strings.Contains(low, "#b4ffb4") {
		t.Fatalf("light chart fill remains: %s", plain)
	}
	if !strings.Contains(plain, "background:#3a3a3a") || !strings.Contains(plain, "background:#1a3333") || !strings.Contains(plain, "background:#3a1a3a") || !strings.Contains(plain, "background:#1e3a24") {
		t.Fatalf("dark chart fill missing: %s", plain)
	}
	note := ApplyStudyDark(`<span style="color:#808080;">[1]</span> <span style='color:blue'>Tyre</span> <span style="color:#666666">verb</span> <span style="color:#333333">Rebuilding</span> <span style="color:green">bow</span> <span style="border-color:blue">edge</span> <font color="Navy">Note</font> <span style="border-color:navy">rule</span>`)
	noteLow := strings.ToLower(note)
	if strings.Contains(noteLow, "color:#808080") || strings.Contains(note, "color:blue'>Tyre") || strings.Contains(noteLow, "color:#666666") || strings.Contains(noteLow, "color:#333333") || strings.Contains(noteLow, "color:green") || strings.Contains(note, `color="Navy"`) {
		t.Fatalf("dark note ink remains: %s", note)
	}
	if !strings.Contains(note, "#d1d5db") || !strings.Contains(note, "#93c5fd") || !strings.Contains(note, "#e5e7eb") || !strings.Contains(note, "#86efac") || !strings.Contains(note, "border-color:blue") || !strings.Contains(note, "border-color:navy") || !strings.Contains(note, ">Note</font>") {
		t.Fatalf("light note ink missing: %s", note)
	}
	bookInk := ApplyStudyDark(`<span style="color:#990000;font-weight:bold;">6.</span> <span style="color:#9A0000">96</span> <p style="color:#365F91">Bolton</p> <span style="color:#804DB3">Psa 57:5</span> <span style="color:#CC3333"><sup>£</sup></span> <span style="color:#DA3737"><sup>1</sup></span> <a style="color:#238554;">1</a> <a style="color:#2E78C2;">Ap. 2</a> <span style="border-color:#990000">keep</span>`)
	bookLow := strings.ToLower(bookInk)
	if strings.Contains(bookLow, `style="color:#990000`) || strings.Contains(bookLow, "color:#9a0000") || strings.Contains(bookLow, "color:#365f91") || strings.Contains(bookLow, "color:#804db3") || strings.Contains(bookLow, "color:#cc3333") || strings.Contains(bookLow, "color:#da3737") || strings.Contains(bookLow, "color:#238554") || strings.Contains(bookLow, "color:#2e78c2") {
		t.Fatalf("dark book ink remains: %s", bookInk)
	}
	if !strings.Contains(bookInk, ">6.</span>") || !strings.Contains(bookInk, ">Bolton</p>") || !strings.Contains(bookInk, ">Psa 57:5</span>") || !strings.Contains(bookInk, ">£</sup>") || !strings.Contains(bookInk, "#fca5a5") || !strings.Contains(bookInk, "#93c5fd") || !strings.Contains(bookInk, "#e9d5ff") || !strings.Contains(bookInk, "#86efac") || !strings.Contains(bookInk, "border-color:#990000") {
		t.Fatalf("light book ink missing: %s", bookInk)
	}
	greek := ApplyStudyDark(`<span style="color:#330033;">kai</span> <span style="color:#003300;">diethrei</span> <span style="color:#333300;">CLASSIFICATION</span> <span style="color:#666600">(1)</span> <span style="color:#006600">294</span> <span style="color:#330000">Usage</span> <span style="color:#993300">note</span> <span style="color:#008080">teal</span> <span style="border-color:#333300">keep</span>`)
	greekLow := strings.ToLower(greek)
	if strings.Contains(greekLow, `style="color:#330033`) || strings.Contains(greekLow, `style="color:#003300`) || strings.Contains(greekLow, `style="color:#333300`) || strings.Contains(greekLow, `style="color:#666600`) || strings.Contains(greekLow, `style="color:#006600`) || strings.Contains(greekLow, `style="color:#330000`) || strings.Contains(greekLow, `style="color:#993300`) || strings.Contains(greekLow, `style="color:#008080`) {
		t.Fatalf("dark greek ink remains: %s", greek)
	}
	if !strings.Contains(greek, ">kai</span>") || !strings.Contains(greek, ">CLASSIFICATION</span>") || !strings.Contains(greek, "#e9d5ff") || !strings.Contains(greek, "#86efac") || !strings.Contains(greek, "#fde68a") || !strings.Contains(greek, "#fca5a5") || !strings.Contains(greek, "#5eead4") || !strings.Contains(greek, "border-color:#333300") {
		t.Fatalf("light greek ink missing: %s", greek)
	}
	cba := ApplyStudyDark(`<table bgcolor="#f0f0f0" border="1"><tr><td>God (or He) created</td></tr></table>`)
	if strings.Contains(strings.ToLower(cba), "#f0f0f0") || !strings.Contains(cba, `bgcolor="#212121"`) || !strings.Contains(cba, "God (or He) created") {
		t.Fatalf("companion table: %s", cba)
	}
}

func TestCharacterDetailsPromptRemoved(t *testing.T) {
	out := PrepareStudyHTML(`<b>Aaron</b><br><div align="center"><font color="navy">Click for more details</font></div></sm><div align="center"><p>Vital Data</p></div>`)
	if strings.Contains(out, "Click for more details") || strings.Contains(out, "</sm>") || !strings.Contains(out, "Vital Data") {
		t.Fatalf("english prompt: %s", out)
	}
	broken := PrepareStudyHTML(`<br><div align="center"><font color="navy">Click for more details</font></div</sm><p>Vital</p>`)
	if strings.Contains(broken, "Click for more details") || !strings.Contains(broken, "Vital") {
		t.Fatalf("broken prompt: %s", broken)
	}
	zh := PrepareStudyHTML(`<br><div align="center"><font color="navy">點擊查看更多詳情</font></div></sm><p>基本資料</p>`)
	sc := PrepareStudyHTML(`<br><div align="center"><font color="navy">点击查看更多详情</font></div></sm><p>基本资料</p>`)
	if strings.Contains(zh, "更多詳情") || strings.Contains(sc, "更多详情") || !strings.Contains(zh, "基本資料") || !strings.Contains(sc, "基本资料") {
		t.Fatalf("zh %s sc %s", zh, sc)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/data/exlb3.data"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchDataEntry(path, "exlbp", "BP1")
	if strings.Contains(live, "Click for more details") || !strings.Contains(live, "Vital Data") {
		t.Fatalf("Aaron article: %s", live[:400])
	}
}

func TestDictionaryPlainCitationOpens(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/data/dictionary.data"
	if _, err := os.Stat(path); err != nil {
		t.Skip("dictionary not installed")
	}
	html := FetchDataEntry(path, "Dictionary", "AMT84")
	if !strings.Contains(html, `emitEvent('bcv', [11,16,29])`) || !strings.Contains(html, `>1 Kings 16:29-22:40</ref>`) {
		t.Fatalf("Ahab reign: %.400s", html)
	}
	song := FetchDataEntry(path, "Dictionary", "AMT121")
	if !strings.Contains(song, `emitEvent('bcv', [22,4,8])`) || !strings.Contains(song, `>Song Solomon 4:8</ref>`) {
		t.Fatalf("Song Solomon: %.400s", song)
	}
	judges := FetchDataEntry(path, "Dictionary", "PMD20")
	if !strings.Contains(judges, `emitEvent('bcv', [7,9,1])`) || !strings.Contains(judges, `>Jg 9:1</ref>`) {
		t.Fatalf("Judges: %.300s", judges)
	}
	watch := FetchDataEntry(path, "Dictionary", "AMT1031")
	if !strings.Contains(watch, `emitEvent('bcv', [25,2,19])`) {
		t.Fatalf("Lamentations watch: %.300s", watch)
	}
	enoch := FetchDataEntry(path, "Dictionary", "AMT723")
	if !strings.Contains(enoch, `emitEvent('bcv', [65,1,14])`) {
		t.Fatalf("Jude: %.300s", enoch)
	}
	vine := FetchDataEntry(path, "Dictionary", "VNT98")
	if !strings.Contains(vine, `emitEvent('bcv', [43,9,27])`) || !strings.Contains(vine, `>alsoJoh 9:27</ref>`) {
		t.Fatalf("Vine alsoJoh: %.300s", vine)
	}
}

func TestBibliographyNumberIsNotAMissingFootnote(t *testing.T) {
	got := PrepareStudyHTML(`See Lightfoot, <i>Philippians</i><a href="#fn4" name="ft4">4</a>, 1878, p. 174f.`)
	if strings.Contains(got, "#fn") || strings.Contains(got, "ft4") || !strings.Contains(got, "Philippians</i>4, 1878") {
		t.Fatalf("volume = %s", got)
	}
	fraction := PrepareStudyHTML(`only about <a href="#fn1" name="ft1">1</a>/6th the size`)
	if strings.Contains(fraction, "#fn") || !strings.Contains(fraction, "1/6th") {
		t.Fatalf("fraction = %s", fraction)
	}
	kept := PrepareStudyHTML(`<a href="#fn4" name="ft9">4</a>`)
	if !strings.Contains(kept, `href="#fn4"`) {
		t.Fatalf("different numbers should stay: %s", kept)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/data/encyclopedia.data"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchDataEntry(path, "DAC", "DAC6")
	if strings.Contains(live, "#fn4") || !strings.Contains(live, "Philippians") || !strings.Contains(live, "1878") {
		t.Fatalf("live lightfoot: %.200s", live)
	}
}

func TestTopicalBibleSpeaksInRed(t *testing.T) {
	got := PrepareStudyHTML(`<font color="brown">"Saying, <r>I am Alpha and Omega</r> <i>it</i>"</font>`)
	if strings.Contains(got, "<r>") || strings.Contains(got, "</r>") || !strings.Contains(got, "<j>I am Alpha and Omega</j>") {
		t.Fatalf("spoken = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/data/exlb3.data"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchDataEntry(path, "exlbt", "HIT23")
	if strings.Contains(live, "<r>") || !strings.Contains(live, "<j>I am Alpha and Omega") || !strings.Contains(live, "Rev") {
		t.Fatalf("revelation: %.240s", live)
	}
}

func TestQuotedDictionaryLinkOpensTheEntry(t *testing.T) {
	altar := PrepareStudyHTML(`<p>The <a href="searchFAU.html?Altar" were simply projections from the four corners" target="_blank">ALTAR" were simply projections from the four corners</a>. The peak</p>`)
	if !strings.Contains(altar, `emitEvent('searchEntry', ['FAU', 'ALTAR'])`) || !strings.Contains(altar, `</ref> were simply projections from the four corners. The peak`) || strings.Contains(altar, "searchFAU") {
		t.Fatalf("altar = %s", altar)
	}
	bithiah := PrepareStudyHTML(`<p>(See <a href="searchFAU.html?Bithiah means "daughter of jehovah"" target="_blank">BITHIAH means "daughter of Jehovah"</a>)</p>`)
	if !strings.Contains(bithiah, `emitEvent('searchEntry', ['FAU', 'BITHIAH'])`) || !strings.Contains(bithiah, `</ref> means "daughter of Jehovah"`) || strings.Contains(bithiah, "searchFAU") {
		t.Fatalf("bithiah = %s", bithiah)
	}
	jesus := PrepareStudyHTML(`<p>(See <a href="searchFAU.html?Jesus christ on "the feast of the jews" target="_blank">JESUS CHRIST on "the feast of the Jews</a>)</p>`)
	if !strings.Contains(jesus, `emitEvent('searchEntry', ['FAU', 'JESUS CHRIST'])`) || strings.Contains(jesus, "JESUS CHRIST on") || !strings.Contains(jesus, `on "the feast of the Jews`) {
		t.Fatalf("jesus = %s", jesus)
	}
	wee := PrepareStudyHTML(`<a href="searchDRE.html?"Wee Free" Church" target="_blank">"Wee Free" Church</a>`)
	if !strings.Contains(wee, `emitEvent('searchEntry', ['DRE', 'Wee Free Church'])`) || !strings.Contains(wee, `>"Wee Free" Church</ref>`) {
		t.Fatalf("wee = %s", wee)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/data/dictionary.data"
	if _, err := os.Stat(path); err != nil {
		return
	}
	liveAltar := FetchDataEntry(path, "Dictionary", "FAU1712")
	if !strings.Contains(liveAltar, `emitEvent('searchEntry', ['FAU', 'ALTAR'])`) || !strings.Contains(liveAltar, "projections from the four corners") || strings.Contains(liveAltar, "searchFAU.html") {
		t.Fatalf("live altar: %.300s", liveAltar)
	}
	liveBithiah := FetchDataEntry(path, "Dictionary", "FAU365")
	if !strings.Contains(liveBithiah, `emitEvent('searchEntry', ['FAU', 'BITHIAH'])`) || !strings.Contains(liveBithiah, `daughter of Jehovah`) || strings.Contains(liveBithiah, "searchFAU.html") {
		t.Fatalf("live bithiah: %.300s", liveBithiah)
	}
	paradise := FetchDataEntry(path, "Dictionary", "BUC1085")
	if !strings.Contains(paradise, "Luke 23:1-56") || strings.Contains(paradise, ">1-56</ref>") {
		t.Fatalf("paradise: %.300s", paradise)
	}
	abyss := PrepareStudyHTML(`(See <a href="searchFAU.html?Abyss on the "bottomless pit": rev 9:1-2" target="_blank">ABYSS on the "bottomless pit": <ref onclick="cr(730,9,1)">Rev 9:1-2</ref></a>)`)
	if strings.Contains(abyss, "searchFAU") || !strings.Contains(abyss, `emitEvent('searchEntry', ['FAU', 'ABYSS'])`) || !strings.Contains(abyss, `emitEvent('cr', [730,9,1])`) || !strings.Contains(abyss, "bottomless pit") {
		t.Fatalf("abyss = %s", abyss)
	}
	first := PrepareStudyHTML(`(See <a href="searchFAU.html?The "first" in act 3:26" target="_blank">the "first" in <ref onclick="cr(510,3,26)">Acts 3:26</ref></a>, implying others)`)
	if strings.Contains(first, "searchFAU") || strings.Contains(first, "searchEntry") || !strings.Contains(first, `emitEvent('cr', [510,3,26])`) || !strings.Contains(first, `the "first"`) {
		t.Fatalf("first = %s", first)
	}
	liveAbyss := FetchDataEntry(path, "Dictionary", "FAU2961")
	if strings.Contains(liveAbyss, "searchFAU.html") || !strings.Contains(liveAbyss, `emitEvent('searchEntry', ['FAU', 'ABYSS'])`) || !strings.Contains(liveAbyss, "Rev 9:1-2") {
		t.Fatalf("live abyss: %.400s", liveAbyss)
	}
	livePeter := FetchDataEntry(path, "Dictionary", "FAU2903")
	if strings.Contains(livePeter, "searchFAU.html") || !strings.Contains(livePeter, "Acts 3:26") || !strings.Contains(livePeter, `the "first"`) {
		t.Fatalf("live peter: %.400s", livePeter)
	}
}

func TestFaussetKorahLink(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/data/dictionary.data"
	if _, err := os.Stat(path); err != nil {
		t.Skip("dictionary not installed")
	}
	html := FetchDataEntry(path, "Dictionary", "FAU38")
	if !strings.Contains(html, `emitEvent('searchEntry', ['FAU', 'KORAH'])`) || strings.Contains(html, "searchFAU.html") || strings.Contains(html, "searchDictionary") {
		t.Fatalf("FAU38 Korah link: %.400s", html)
	}
	lxxPath := home + "/biblemate/data/lexicons/LXX.lexicon"
	if _, err := os.Stat(lxxPath); err == nil {
		lxx := FetchLexiconEntry(lxxPath, "L700005")
		if !strings.Contains(lxx, `emitEvent('lex', ['G2'])`) || strings.Contains(lxx, "href='S:") {
			t.Fatalf("LXX Aaron: %.240s", lxx)
		}
	}
	buck := FetchDataEntry(path, "Dictionary", "BUC3")
	if !strings.Contains(buck, `emitEvent('searchEntry', ['BUC', 'MONASTERY'])`) || strings.Contains(buck, `href="dict/`) {
		t.Fatalf("BUC3 monastery link: %.300s", buck)
	}
	absolution := FetchDataEntry(path, "Dictionary", "BUC10")
	if strings.Contains(absolution, "searchBUC.html") || !strings.Contains(absolution, `emitEvent('searchEntry', ['BUC', 'Absolution'])`) || !strings.Contains(absolution, "Absolution Signifies") {
		t.Fatalf("BUC10 absolution: %.240s", absolution)
	}
	if !strings.Contains(absolution, `emitEvent('cr', [500,20,23])`) {
		t.Fatalf("BUC10 lost John 20:23: %.240s", absolution)
	}
	morality := FetchDataEntry(path, "Dictionary", "BUC993")
	if strings.Contains(morality, "searchBUC.html") || !strings.Contains(morality, `emitEvent('searchEntry', ['BUC', 'Morality'])`) || !strings.Contains(morality, "Morality Is That Relation") {
		t.Fatalf("BUC993 morality: %.240s", morality)
	}
	mazzah := FetchDataEntry(path, "Dictionary", "DRE2116")
	if strings.Contains(mazzah, "searchDRE.html") || !strings.Contains(mazzah, `emitEvent('searchEntry', ['DRE', 'Mazzah (Plural: Mazzot)'])`) || !strings.Contains(mazzah, "unleavened") {
		t.Fatalf("DRE2116 mazzah: %.240s", mazzah)
	}
	vineHeading := FetchDataEntry(path, "Dictionary", "VNT537")
	if strings.Contains(vineHeading, "searchVNT.html") || !strings.Contains(vineHeading, "Confidence (Noun, Or Verb With") || !strings.Contains(vineHeading, "pepoithesis") {
		t.Fatalf("VNT537: %.240s", vineHeading)
	}
	confident := FetchDataEntry(path, "Dictionary", "VNT72")
	if !strings.Contains(confident, `emitEvent('searchEntry', ['VNT', 'CONFIDENT'])`) || strings.Contains(confident, "searchVNT.html") || strings.Contains(confident, `['VNT', 'Confidence (Noun, or Verb']`) {
		t.Fatalf("VNT72 confident: %.300s", confident)
	}
	wee := FetchDataEntry(path, "Dictionary", "DRE3291")
	if strings.Contains(wee, "searchDRE.html") || !strings.Contains(wee, `emitEvent('searchEntry', ['DRE', 'Wee Free Church'])`) {
		t.Fatalf("DRE3291 wee free: %.300s", wee)
	}
	enc := home + "/biblemate/data/data/encyclopedia.data"
	if _, err := os.Stat(enc); err != nil {
		return
	}
	messiah := FetchDataEntry(enc, "DCG", "DCG909")
	if strings.Contains(messiah, "search.html") || !strings.Contains(messiah, ">Messiah</h1>") || !strings.Contains(messiah, "English word based on the Greek") || !strings.Contains(messiah, "Anointing of Kings") {
		t.Fatalf("DCG909 messiah: %.300s", messiah)
	}
	chestnut := FetchDataEntry(enc, "KIT", "KIT553")
	if strings.Contains(chestnut, "search.html") || !strings.Contains(chestnut, ">Chestnut-Tree</h1>") || !strings.Contains(strings.ToLower(chestnut), "named thrice") || !strings.Contains(chestnut, "/dbimage/KIT/KIT_img130.png") {
		t.Fatalf("KIT553 chestnut: %.300s", chestnut)
	}
	jerry := FetchDataEntry(enc, "MSC", "MSC32461")
	if strings.Contains(jerry, "search.html") || !strings.Contains(jerry, ">McAuley,") || !strings.Contains(jerry, "evangelist") {
		t.Fatalf("MSC32461: %.240s", jerry)
	}
}

func TestPrepareStudyHTML(t *testing.T) {
	in := `[<ref onclick="searchCode('E70001','prep')">search</ref>] [<ref onclick="searchBook('E70001','Gen')">search</ref>] <entry onclick="bdbid('BDB1')">BDB1</entry> <ref onclick="gk('G0001')">G1</ref> <ref0 class="word" entry="25.43">25.43</ref0> <img src="getImage.php?resource=BDB&id=1.gif"/> <otgloss>in</otgloss>`
	out := PrepareStudyHTML(in)
	if strings.Contains(out, "searchBook") || strings.Contains(out, "searchCode") || strings.Contains(out, "getImage.php") {
		t.Fatalf("unprocessed html: %s", out)
	}
	if !strings.Contains(out, `emitEvent('morph', ['E70001|@prep'])`) || !strings.Contains(out, `emitEvent('morph', ['Gen:::E70001|'])`) {
		t.Fatalf("morph search: %s", out)
	}
	code := PrepareStudyHTML(`<u><b><ref onclick="rmac('N-NSN-T')">N-NSN-T</ref></b></u> [<ref onclick="searchCode('G1','N-NSN-T')">search</ref>]`)
	if strings.Contains(code, "rmac") || strings.Contains(code, "searchCode") || strings.Count(code, `emitEvent('morph', ['G1|@N-NSN-T'])`) != 2 || !strings.Contains(code, ">N-NSN-T</ref>") {
		t.Fatalf("parsing code: %s", code)
	}
	hebrew := PrepareStudyHTML(`<u><b><ref onclick="etcbcmorph('conj')">conj</ref></b></u> [<ref onclick="searchCode('E70001','conj')">search</ref>]`)
	if strings.Contains(hebrew, "etcbcmorph") || strings.Count(hebrew, `emitEvent('morph', ['E70001|@conj'])`) != 2 {
		t.Fatalf("hebrew code: %s", hebrew)
	}
	if !strings.Contains(out, `emitEvent('lex', ['SECE:::25.43'])`) || strings.Contains(out, "<ref0") {
		t.Fatalf("louw link: %s", out)
	}
	if !strings.Contains(out, `emitEvent('gk', ['G0001'])`) {
		t.Fatalf("gk link: %s", out)
	}
	if !strings.Contains(out, `emitEvent('bdbid', ['BDB1'])`) {
		t.Fatalf("bdb link: %s", out)
	}
	spaced := PrepareStudyHTML(`<img src="getImage.php?resource=MSC&id=abacus 1.gif"/>`)
	if !strings.Contains(spaced, `src="/dbimage/MSC/MSC_abacus%201.gif"`) || strings.Contains(spaced, "abacus 1") {
		t.Fatalf("spaced image: %s", spaced)
	}
	if !strings.Contains(out, `src="/dbimage/BDB/BDB_1.gif"`) {
		t.Fatalf("image: %s", out)
	}
	if !strings.Contains(out, `</otgloss><br>`) {
		t.Fatalf("gloss break: %s", out)
	}
	thayer := PrepareStudyHTML(`under the word <REFERENCE WORK:Smith's Bible Dictionary><TOPIC:Deep>).`)
	if strings.Contains(thayer, "<TOPIC:") || strings.Contains(thayer, "<REFERENCE") || !strings.Contains(thayer, "under the word Deep") {
		t.Fatalf("topic tag: %s", thayer)
	}
	dated := PrepareStudyHTML(`Ctesias (<DATE RANGE:401 B.C.>) Pers. <ERROR/BIBLE:2 Tim. 4:23> <ERROR/BIBLE:): <ref0 class="word" entry="x">x</ref0>`)
	if strings.Contains(dated, "<DATE") || strings.Contains(dated, "<ERROR") || !strings.Contains(dated, "401 B.C.") || !strings.Contains(dated, "2 Tim. 4:23") || !strings.Contains(dated, `entry="x"`) {
		t.Fatalf("hidden lexicon marks: %s", dated)
	}
	if home, err := os.UserHomeDir(); err == nil {
		entry := FetchLexiconEntry(home+"/biblemate/data/lexicons/Thayer.lexicon", "G12")
		if entry != "" && (strings.Contains(entry, "<TOPIC:") || !strings.Contains(entry, "Deep")) {
			t.Fatalf("Thayer G12 topic: %.180s", entry)
		}
		glyph := FetchLexiconEntry(home+"/biblemate/data/lexicons/Thayer.lexicon", "G2")
		if glyph != "" && (strings.Contains(glyph, "<BITMAP:") || !strings.Contains(glyph, "<i>Syriac</i>")) {
			t.Fatalf("Thayer G2 glyph: %.180s", glyph)
		}
		datedLive := FetchLexiconEntry(home+"/biblemate/data/lexicons/Thayer.lexicon", "G140")
		if datedLive != "" && (strings.Contains(strings.ToUpper(datedLive), "<DATE") || !strings.Contains(datedLive, "B.C.")) {
			t.Fatalf("Thayer G140 date: %.180s", datedLive)
		}
		sirach := FetchLexiconEntry(home+"/biblemate/data/lexicons/Thayer.lexicon", "G12")
		if sirach != "" && !strings.Contains(sirach, `bcv(87,1,3)`) {
			t.Fatalf("Thayer G12 Sirach: %.220s", sirach)
		}
		macc := FetchLexiconEntry(home+"/biblemate/data/lexicons/Thayer.lexicon", "G160")
		if macc != "" && !strings.Contains(macc, `bcv(83,3,24)`) {
			t.Fatalf("Thayer G160 3 Maccabees: %.220s", macc)
		}
		bel := FetchLexiconEntry(home+"/biblemate/data/lexicons/Thayer.lexicon", "G159")
		if bel != "" && (strings.Contains(bel, "bcv2(") || !strings.Contains(bel, `emitEvent('bcv', [73,1,41])`)) {
			t.Fatalf("Thayer G159 Bel: %.220s", bel)
		}
	}
	apoc := PrepareStudyHTML(`<ref2 onclick="bcv2(345,1,41)">Bel 1:41</ref2> <ref2 onclick="bcv2(280,51,27)">Sirach 51:27</ref2> <ref2 onclick="bcv2(270,4,7)">Wis 4:7</ref2> <ref2 onclick="bcv2(270,3,13)">Wisdom 3:13</ref2> <ref2 onclick="bcv2(320,6,66)">Baruch 6:66</ref2> <ref2 onclick="bcv2(345,9,9)">Bel 9:9</ref2>`)
	if strings.Contains(apoc, "bcv2(345,1,41)") || strings.Contains(apoc, "<ref2 onclick=\"bcv2(280") ||
		!strings.Contains(apoc, `emitEvent('bcv', [73,1,41])`) || !strings.Contains(apoc, `emitEvent('bcv', [87,51,27])`) ||
		!strings.Contains(apoc, `emitEvent('bcv', [89,4,7])`) || !strings.Contains(apoc, `emitEvent('bcv', [89,3,13])`) ||
		!strings.Contains(apoc, `emitEvent('bcv', [79,1,66])`) || !strings.Contains(apoc, `bcv2(345,9,9)`) {
		t.Fatalf("second canon: %s", apoc)
	}
	atonement := PrepareStudyHTML(`(See <a href="searchFAU.html?"atonement"" target="_blank">"ATONEMENT"; <ref onclick="searchDictionary('FAU')">SACRIFICE; <a href="searchFAU.html">PROPITIATION</ref>.)`)
	if strings.Contains(atonement, "searchFAU") || !strings.Contains(atonement, `emitEvent('searchEntry', ['FAU', 'ATONEMENT'])`) || !strings.Contains(atonement, `emitEvent('searchEntry', ['FAU', 'SACRIFICE'])`) || !strings.Contains(atonement, `emitEvent('searchEntry', ['FAU', 'PROPITIATION'])`) {
		t.Fatalf("atonement = %s", atonement)
	}
	fausset := PrepareStudyHTML(`(See <ref onclick="searchDictionary('FAU')">AARON; <a href="searchFAU.html">KORAH</ref>.) (See <ref onclick="searchDictionary('FAU')"><ref onclick="cr(30,10,8)">Lev 10:8-9</ref></ref>)`)
	if strings.Contains(fausset, "searchFAU.html") || strings.Contains(fausset, "searchDictionary") {
		t.Fatalf("dictionary module link left in place: %s", fausset)
	}
	if !strings.Contains(fausset, `emitEvent('searchEntry', ['FAU', 'KORAH'])`) || !strings.Contains(fausset, `emitEvent('searchEntry', ['FAU', 'AARON'])`) || !strings.Contains(fausset, `emitEvent('cr', [30,10,8])`) {
		t.Fatalf("fausset links: %s", fausset)
	}
	gerizim := PrepareStudyHTML(`See <ref onclick="searchDictionary('AMT')">GERIZIM, <a href="searchAMT.html">SHECHEM</ref>.`)
	if !strings.Contains(gerizim, `emitEvent('searchEntry', ['AMT', 'GERIZIM'])`) || !strings.Contains(gerizim, `emitEvent('searchEntry', ['AMT', 'SHECHEM'])`) {
		t.Fatalf("tract society words: %s", gerizim)
	}
	ladder := PrepareStudyHTML(`(see <ref onclick="searchDictionary('AMT')">LADDER, ) promised him His protection, and declared His purpose relative to his descendants`)
	if !strings.Contains(ladder, `emitEvent('searchEntry', ['AMT', 'LADDER'])`) || !strings.Contains(ladder, ") promised him") {
		t.Fatalf("ladder: %s", ladder)
	}
	egypt := PrepareStudyHTML(`(See <ref onclick="searchDictionary('FAU')">EGYPT below as to Thothmes III and the inscription favoring`)
	if !strings.Contains(egypt, `emitEvent('searchEntry', ['FAU', 'EGYPT'])`) || !strings.Contains(egypt, "below as to") {
		t.Fatalf("egypt: %s", egypt)
	}
	buck := PrepareStudyHTML(`See <a href="dict/Buck/Monastery">MONASTERY</a>. See <a href="dict/PrMD/Devil">Devil</a>.`)
	if strings.Contains(buck, `href="dict/`) || !strings.Contains(buck, `emitEvent('searchEntry', ['BUC', 'MONASTERY'])`) || !strings.Contains(buck, `emitEvent('searchEntry', ['PMD', 'Devil'])`) {
		t.Fatalf("dictionary folder links: %s", buck)
	}
	scheme := PrepareStudyHTML(`According To <A Href="Bible://1Ki 6:1">1 Kings 6:1</A>, It Was Only 331 Years.`)
	if strings.Contains(scheme, "Bible://") || !strings.Contains(scheme, `onclick="bcv(11,6,1); return false;"`) || !strings.Contains(scheme, ">1 Kings 6:1</A>") {
		t.Fatalf("topical bible scheme: %s", scheme)
	}
	nachon := PrepareStudyHTML(`from kuwn <a href="ssbook:shebrew|3559. kuwn">SHebrew: 3559. kuwn.</p></div>`)
	if strings.Contains(nachon, "ssbook:") || !strings.Contains(nachon, `emitEvent('lex', ['H3559'])`) || !strings.Contains(nachon, ">SHebrew: 3559. kuwn.</ref></p>") {
		t.Fatalf("nachon strong link: %s", nachon)
	}
	if home, err := os.UserHomeDir(); err == nil {
		data := home + "/biblemate/data/data"
		if _, err := os.Stat(data + "/exlb3.data"); err == nil {
			live := FetchDataEntry(data+"/exlb3.data", "exlbt", "HIT955")
			if strings.Contains(live, "Bible://") || !strings.Contains(live, `onclick="bcv(11,6,1); return false;"`) || !strings.Contains(live, ">1 Kings 6:1</A>") {
				t.Fatalf("live judges note: %s", live[max(0, strings.Index(live, "Kings")-40):])
			}
			zh := FetchDataEntry(data+"/exlb3.data", "exlbt_tc", "HIT955")
			if strings.Contains(zh, "Bible://") || !strings.Contains(zh, `bcv(11,6,1)`) || !strings.Contains(zh, ">列王紀上 6:1</A>") {
				t.Fatalf("live chinese judges note missing 1 Kings")
			}
		}
		if _, err := os.Stat(data + "/dictionary.data"); err == nil {
			live := FetchDataEntry(data+"/dictionary.data", "Dictionary", "PMD901")
			if strings.Contains(live, "ssbook:") || !strings.Contains(live, `emitEvent('lex', ['H3559'])`) {
				t.Fatalf("live nachon: %s", live)
			}
		}
	}
	kings := PrepareStudyHTML(`<a href='B:110 4-13'>1 Kings 4-13</a> <a href='B:290 36:22'>Isa 36:22</a> <a href='B:90 36:1-38'>Isaiah 36:1-38:22.</a>`)
	if strings.Contains(kings, "href='B:") || strings.Contains(kings, "</a>") || !strings.Contains(kings, `>1 Kings 4-13</ref>`) || !strings.Contains(kings, `emitEvent('bcv', [11,4,1])`) || !strings.Contains(kings, `emitEvent('bcv', [23,36,22])`) || !strings.Contains(kings, `emitEvent('bcv', [23,36,1])`) || strings.Contains(kings, `emitEvent('bcv', [9,36,1])`) {
		t.Fatalf("book code links: %s", kings)
	}
	ziklag := PrepareStudyHTML(`<a href='B:90 27:1-29'>27:1-29:11.</a>`)
	if !strings.Contains(ziklag, `emitEvent('bcv', [9,27,1])`) {
		t.Fatalf("ziklag = %s", ziklag)
	}
	judges := PrepareStudyHTML(`<ref onclick="cr(720,12,13)">Judges 12:13-15</ref> <ref onclick="cr(720,1,9)">Judges 1:9</ref> <ref onclick="cr(720,1,9)">Judges 9</ref> <ref onclick="cr(720,1,5)">Jude 1:5</ref> <ref onclick="cr(70,6,34)">Judges 6:34</ref>`)
	if !strings.Contains(judges, `emitEvent('cr', [7,12,13])`) || !strings.Contains(judges, `emitEvent('cr', [7,1,9])`) || !strings.Contains(judges, `emitEvent('cr', [7,9,1])`) || strings.Contains(judges, `[720,12,13]`) || strings.Contains(judges, `[720,1,9]`) || !strings.Contains(judges, `[720,1,5]`) || !strings.Contains(judges, `[70,6,34]`) {
		t.Fatalf("judges cross refs: %s", judges)
	}
	psalm := PrepareStudyHTML(`<ref onclick="cr(230,151,1)">Psalm 151</ref>`)
	if !strings.Contains(psalm, `emitEvent('cr', [86,1,1])`) || strings.Contains(psalm, `[230,151,1]`) {
		t.Fatalf("psalm 151 = %s", psalm)
	}
	glory := PrepareStudyHTML(`<a href='B:230 30:57'>57:8; 108:1, is equivalent to my soul</a>`)
	if !strings.Contains(glory, `emitEvent('bcv', [19,57,8])`) || strings.Contains(glory, `emitEvent('bcv', [19,30,57])`) {
		t.Fatalf("glory = %s", glory)
	}
	lxx := PrepareStudyHTML(`<sup><a href='S:G70001'>NT</a></sup> <a href='S:G2'><grk>Ἀαρών</grk></a>`)
	if strings.Contains(lxx, "S:G") || !strings.Contains(lxx, `emitEvent('lex', ['G2'])`) || !strings.Contains(lxx, ">NT</sup>") {
		t.Fatalf("lxx strong links: %s", lxx)
	}
	vine := PrepareStudyHTML(`<a href="searchVNT.html?Confidence (Noun, or Verb with "have"), Confident " target="_blank">CONFIDENT</a>`)
	if strings.Contains(vine, "searchVNT.html") || !strings.Contains(vine, `emitEvent('searchEntry', ['VNT', 'CONFIDENT'])`) || !strings.Contains(vine, ">CONFIDENT</ref>") {
		t.Fatalf("vine link: %s", vine)
	}
	long := PrepareStudyHTML(`<a href="searchAMT.html">ARK OF NOAH. The sins of mankind were the cause of the deluge and the rest of this sentence keeps going past the title.`)
	if !strings.Contains(long, `emitEvent('searchEntry', ['AMT', 'ARK OF NOAH'])`) || !strings.Contains(long, "The sins of mankind") {
		t.Fatalf("long anchor: %s", long)
	}
	linked := PrepareStudyHTML(`<reflink>אבה</reflink> <reflink>J</reflink>`)
	if !strings.Contains(linked, `emitEvent('lex', ['BDB:::אבה'])`) || !strings.Contains(linked, `<reflink>J</reflink>`) {
		t.Fatalf("hebrew reflink: %s", linked)
	}
	dark := ApplyStudyDark(`<font color="brown">x</font>`)
	if !strings.Contains(dark, `color="pink"`) {
		t.Fatalf("dark: %s", dark)
	}
}

func TestInstalledLexiconImage(t *testing.T) {
	home, _ := os.UserHomeDir()
	html := FetchLexiconEntry(home+"/biblemate/data/lexicons/BDB.lexicon", "BDB3")
	if html == "" {
		t.Skip("BDB lexicon not installed")
	}
	root := FetchLexiconEntry(home+"/biblemate/data/lexicons/BDB.lexicon", "BDB1")
	if !strings.Contains(root, `emitEvent('lex', ['BDB:::אבה'])`) {
		t.Fatal("BDB1 did not link its Hebrew cross-reference")
	}
	hits := SearchLexiconTopics(home+"/biblemate/data/lexicons/BDB.lexicon", "אבה", 0, 5)
	found := false
	for _, hit := range hits {
		if hit.Topic == "BDB1" {
			found = true
		}
	}
	if !found {
		t.Fatalf("אבה search = %+v", hits)
	}
	if !strings.Contains(html, `/dbimage/BDB/BDB_1.gif`) {
		t.Fatalf("BDB3 image was not rewritten: %s", html[strings.Index(html, "img")-20:])
	}
	img, err := FetchImageBlob(home+"/biblemate/data/images.sqlite", "BDB", "BDB_1.gif")
	if err != nil || len(img) < 8 {
		t.Fatalf("image blob: %v len=%d", err, len(img))
	}
	if _, err := FetchImageBlob(home+"/biblemate/data/images.sqlite", "not_a_table", "x"); err == nil {
		t.Fatal("unknown image table was accepted")
	}
	sece := home + "/biblemate/data/lexicons/SECE.lexicon"
	love := FetchLexiconEntry(sece, "G26")
	if love == "" {
		return
	}
	if !strings.Contains(love, `emitEvent('lex', ['SECE:::25.43'])`) {
		t.Fatal("SECE G26 did not link its Louw-Nida domain")
	}
	hits = SearchLexiconTopics(sece, "25.43", 0, 10)
	found = false
	for _, hit := range hits {
		if hit.Topic == "G26" {
			found = true
		}
	}
	if !found {
		t.Fatalf("domain 25.43 hits = %+v", hits)
	}
	plate, err := url.PathUnescape("MSC_abacus%201.gif")
	if err != nil {
		t.Fatal(err)
	}
	blob, err := FetchImageBlob(home+"/biblemate/data/images.sqlite", "MSC", plate)
	if err != nil || len(blob) < 8 {
		t.Fatalf("MSC plate: %v len=%d", err, len(blob))
	}
	age, err := FetchImageBlob(home+"/biblemate/data/images.sqlite", "MSC", "MSC_ age.gif")
	if err != nil || len(age) < 8 {
		t.Fatalf("age plate: %v len=%d", err, len(age))
	}
	alabaster, err := FetchImageBlob(home+"/biblemate/data/images.sqlite", "MSC", "MSC_albaster 2.gif")
	if err != nil || len(alabaster) < 8 {
		t.Fatalf("alabaster plate: %v len=%d", err, len(alabaster))
	}
	if _, err := FetchImageBlob(home+"/biblemate/data/images.sqlite", "MSC", "MSC_absalom"); err == nil {
		t.Fatal("truncated plate id was accepted")
	}
}

func TestTreasuryPersonMarkOpensCharacter(t *testing.T) {
	out := PrepareStudyHTML(`<red>For <exlbp class="7000">God</exlbp> so loved</red>`)
	if !strings.Contains(out, `emitEvent('exlbp', ['BP7000'])`) || strings.Contains(out, "<exlbp") || !strings.Contains(out, ">God</ref>") {
		t.Fatalf("person mark: %s", out)
	}
	eden := PrepareStudyHTML(`planted a garden eastward in <a class="bl" href="../maps/BL381.html" target="_blank">Eden</a>`)
	if !strings.Contains(eden, `emitEvent('exlbl', ['BL381'])`) || !strings.Contains(eden, ">Eden</ref>") || strings.Contains(eden, "../maps/") {
		t.Fatalf("eden: %s", eden)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/cross-reference.sqlite"
	if _, err := os.Stat(path); err != nil {
		t.Skip("treasury not installed")
	}
	live := PrepareStudyHTML(FetchTSKE(path, 43, 3, 16))
	if !strings.Contains(live, `emitEvent('exlbp', ['BP7000'])`) || strings.Contains(live, "<exlbp") {
		t.Fatalf("John 3:16 treasury: %.500s", live)
	}
	garden := PrepareStudyHTML(FetchTSKE(path, 1, 2, 8))
	if !strings.Contains(garden, `emitEvent('exlbl', ['BL381'])`) || !strings.Contains(garden, ">Eden</ref>") {
		t.Fatalf("Genesis 2:8: %.400s", garden)
	}
}

func TestIndexModuleColumn(t *testing.T) {
	rows := `<tr><td>[<b><ref onclick="searchDict('AMT')">AMT</ref></b>]</td><td><ref onclick="bibleDict('AMT918')">Grace</ref></td></tr>`
	out := normalizeStudyHTML(rows)
	if !strings.Contains(out, `class="bm-index-table"`) || strings.Contains(out, "searchDict") || !strings.Contains(out, ">Grace</ref>") {
		t.Fatalf("dictionary rows = %s", out)
	}
	topics := normalizeStudyHTML(`<table><tr><td>HIT</td><td>God</td></tr></table>`)
	if !strings.Contains(topics, `<table class="bm-index-table">`) {
		t.Fatalf("topics = %s", topics)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/indexes2.sqlite"
	if _, err := os.Stat(path); err != nil {
		t.Skip("indexes not installed")
	}
	got := FetchIndexes(path, 43, 3, 16, "eng")
	dict := got["dictionaries"]
	if !strings.Contains(dict, `class="bm-index-table"`) || !strings.Contains(dict, ">AMT<") || !strings.Contains(dict, ">Grace</ref>") {
		t.Fatalf("John 3:16 dictionaries = %.400s", dict)
	}
}

func TestMcClintockGreekAccentAndName(t *testing.T) {
	got := PrepareStudyHTML("ὁ ἀνη\u1fceλτ\u037eρ Θεῶ\u1fdf <grk>ἀναφέρων επι\u1fceλτ\u037e Θεόν</grk> <grk>ςσυπvἀνάθεμας\u008bσυπς</grk> <grk>Αβιχαϊvλ</grk> <grk>τῆv γραφῆvς\u008bσυπς</grk> <grk>ἐν ω^^\u1fdf</grk> <grk>ὁ Κω^^\u1fdfριό</grk> <grk>η^^ν</grk> <grk>Α\u1fbfαρών</grk> <grk>\u1ffeΗγεμών</grk> <grk>\u1ffeΡεβέκκα</grk> <grk>\u1fbfΗσαΐας</grk> <grk>τῶ\u1fdf πατρί</grk> <grk>θεῶ\u1fdf</grk> <grk>πυγμῆ\u1fdf</grk> <grk>λαόv μου</grk> <grk>πρόv με</grk>")
	for _, want := range []string{"ὁ ἀνήρ", "Θεῷ", "ἀναφέρων επί Θεόν", "ἀνάθεμα", "Αβιχαϊλ", "τῆς γραφῆς", "ἐν ᾧ", "Κύριό", "ἦν", "Ἀαρών", "Ἡγεμών", "Ῥεβέκκα", "Ἠσαΐας", "τῷ", "θεῷ", "πυγμῇ", "λαόν μου", "πρός με"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "\u1fce") || strings.Contains(got, "v") || strings.Contains(got, "\u008b") || strings.Contains(got, "^^") || strings.Contains(got, "\u1fbf") || strings.Contains(got, "\u1ffe") {
		t.Fatalf("greek junk remains: %s", got)
	}
	home, _ := os.UserHomeDir()
	enc := home + "/biblemate/data/data/encyclopedia.data"
	if _, err := os.Stat(enc); err != nil {
		return
	}
	people := FetchDataEntry(enc, "MSC", "MSC2657")
	if !strings.Contains(people, "λαόν") || strings.Contains(people, "λαόv") {
		t.Fatalf("people: %.180s", people)
	}
	god := FetchDataEntry(enc, "MSC", "MSC1370")
	if !strings.Contains(god, "Θεῷ") {
		t.Fatalf("god: %.180s", god)
	}
	man := FetchDataEntry(enc, "MSC", "MSC236")
	if !strings.Contains(man, "ἀνήρ") || strings.Contains(man, "\u1fceλτ") {
		t.Fatalf("man: %.180s", man)
	}
	isaiah := FetchDataEntry(enc, "MSC", "MSC21681")
	if !strings.Contains(isaiah, "Ἠσα") || strings.Contains(isaiah, "\u1fbfΗ") {
		t.Fatalf("isaiah: %.180s", isaiah)
	}
	fist := FetchDataEntry(enc, "MSC", "MSC303")
	if !strings.Contains(fist, "πυγμῇ") {
		t.Fatalf("fist: %.180s", fist)
	}
	aaron := FetchDataEntry(enc, "MSC", "MSC39")
	if !strings.Contains(aaron, "Ἀαρ") || strings.Contains(aaron, "\u1fbf") {
		t.Fatalf("aaron: %.180s", aaron)
	}
	lord := FetchDataEntry(enc, "MSC", "MSC28399")
	if !strings.Contains(lord, "Κύρι") || strings.Contains(lord, "^^") {
		t.Fatalf("lord: %.200s", lord)
	}
	abel := FetchDataEntry(enc, "MSC", "MSC183")
	if !strings.Contains(abel, "ἀναφέρων ἐπί Θεόν") || strings.Contains(abel, "\u1fce") {
		t.Fatalf("abel greek: %.400s", abel)
	}
}

func TestHebrewDigitBreakJoinsTheVowel(t *testing.T) {
	got := PrepareStudyHTML("<heb>פּ22ֵרוּשׁ</heb> <heb>ז22ְקֵנַים</heb> <heb>׃פסֹֻ שֶׁמֶן׃פסֻ</heb> <heb>ס8 עקרים</heb> <heb>יְהו2ֹ2ה</heb> <heb>ח2ֹ2דֶשׁ</heb> <heb>מִטְאֲטֵ\u008b</heb>")
	if strings.Contains(got, "22") || strings.Contains(got, "׃פסֻ") || strings.Contains(got, "8") || strings.Contains(got, "2ֹ2") || strings.Contains(got, "\u008b") || !strings.Contains(got, "פֵּרוּשׁ") || !strings.Contains(got, "זְקֵנַים") || !strings.Contains(got, "שֶׁמֶן") || !strings.Contains(got, "ס׳ עקרים") || !strings.Contains(got, "יְהוֹה") || !strings.Contains(got, "חֹדֶשׁ") || !strings.Contains(got, "מִטְאֲטֵא") {
		t.Fatalf("digit break = %s", got)
	}
	home, _ := os.UserHomeDir()
	enc := home + "/biblemate/data/data/encyclopedia.data"
	if _, err := os.Stat(enc); err != nil {
		return
	}
	besom := FetchDataEntry(enc, "MSC", "MSC8123")
	if !strings.Contains(besom, "מִטְאֲטֵא") || strings.Contains(besom, "\u008b") {
		t.Fatalf("besom: %.180s", besom)
	}
	name := FetchDataEntry(enc, "MSC", "MSC8989")
	if !strings.Contains(name, "יְהוֹה") || strings.Contains(name, "2ֹ2") {
		t.Fatalf("the name: %.200s", name)
	}
	page := FetchDataEntry(enc, "MSC", "MSC327")
	if strings.Contains(page, "22ֵ") || strings.Contains(page, "22ַ") || strings.Contains(page, "׃פסֻ") || !strings.Contains(page, "פֵּרוּשׁ") || !strings.Contains(page, "פֵּ׳") {
		t.Fatalf("rishonim page: %.240s", page)
	}
}

func TestHebrewFinalPeWasAControlCharacter(t *testing.T) {
	got := PrepareStudyHTML("<heb>כָּנָ\u008a</heb>")
	if !strings.Contains(got, "כָּנָף") || strings.Contains(got, "\u008a") {
		t.Fatalf("wing = %s", got)
	}
	home, _ := os.UserHomeDir()
	enc := home + "/biblemate/data/data/encyclopedia.data"
	if _, err := os.Stat(enc); err != nil {
		return
	}
	aph := FetchDataEntry(enc, "MSC", "MSC3119")
	if !strings.Contains(aph, "אִף") && !strings.Contains(aph, "ף") || strings.Contains(aph, "\u008a") {
		t.Fatalf("aph = %.180s", aph)
	}
}

func TestStudyOutlineAnchorIgnoresAnArticle(t *testing.T) {
	in := `<a href="#fn-other than historical">Other than historical</a><a name="fn-other than the historical">Other than the historical</a>`
	out := PrepareStudyHTML(in)
	if !strings.Contains(out, `href="#fn-other than the historical"`) || strings.Contains(out, `href="#fn-other than historical"`) {
		t.Fatalf("outline = %s", out)
	}
	typo := PrepareStudyHTML(`<a href="#fn-cognate and illustrative biblical languange">x</a><a name="fn-cognate and illustrative biblical language">y</a>`)
	if !strings.Contains(typo, `href="#fn-cognate and illustrative biblical language"`) {
		t.Fatalf("typo outline = %s", typo)
	}
	lilith := PrepareStudyHTML(`<a href="#fn-the term lilith.">x</a><a name="fn-the term lilith">y</a>`)
	if !strings.Contains(lilith, `href="#fn-the term lilith"`) {
		t.Fatalf("lilith outline = %s", lilith)
	}
	garments := PrepareStudyHTML(`<a href="#fn-the inner garments">Inner</a><a name="fn-the outer garments">Outer</a>`)
	if strings.Contains(garments, `href="#fn-the outer garments"`) {
		t.Fatalf("garments = %s", garments)
	}
	home, _ := os.UserHomeDir()
	enc := home + "/biblemate/data/data/encyclopedia.data"
	if _, err := os.Stat(enc); err != nil {
		return
	}
	abraham := FetchDataEntry(enc, "ISB", "ISBE88")
	if !strings.Contains(abraham, `href="#fn-interpretations of the story other than the historical"`) || strings.Contains(abraham, `href="#fn-interpretations of the story other than historical"`) {
		t.Fatal("Abraham outline still misses the historical section")
	}
	liver := PrepareStudyHTML(`<a href="#fn-looking in the liver">Looking in the Liver</a><a name="fn-"looking in the liver"">Looking in the Liver</a>`)
	if !strings.Contains(liver, `name="fn-looking in the liver"`) || strings.Contains(liver, `name="fn-"`) {
		t.Fatalf("quoted heading = %s", liver)
	}
	quoted := PrepareStudyHTML(`<a href="#fn-alleged equivalence to ">Alleged</a><a name="fn-alleged equivalence to messiah">Alleged Equivalence to Messiah</a>`)
	if !strings.Contains(quoted, `href="#fn-alleged equivalence to messiah"`) {
		t.Fatalf("quoted outline = %s", quoted)
	}
	shared := PrepareStudyHTML(`<a href="#fn-historical celebrations old testament">OT</a><a href="#fn-historical celebrations new testament">NT</a><a name="fn-historical celebrations">Celebrations</a>`)
	if strings.Contains(shared, `href="#fn-historical celebrations"`) {
		t.Fatalf("shared heading = %s", shared)
	}
	messiah := FetchDataEntry(enc, "ISB", "ISBE8204")
	if !strings.Contains(messiah, `href="#fn-alleged equivalence to messiah - personal sense implied"`) {
		t.Fatal("Messiah outline still stops at the quotation mark")
	}
	divination := FetchDataEntry(enc, "ISB", "ISBE904")
	if !strings.Contains(divination, `name="fn-looking in the liver"`) || strings.Contains(divination, `name="fn-"`) {
		t.Fatal("Looking in the Liver still has a broken anchor")
	}
	if !strings.Contains(divination, `href="#fn-systems of astrology"`) || !strings.Contains(divination, `href="#fn-the star-gazers, or seers of the constellations"`) {
		t.Fatal("astrology outline still misses its heading")
	}
	damascus := FetchDataEntry(enc, "ISB", "ISBE2504")
	if !strings.Contains(damascus, `href="#fn-name"`) {
		t.Fatal("Damascus outline still misses Name")
	}
	altar := PrepareStudyHTML(`<a href="#fn-the altar of josh 22">The Altar of Josh 22</a><a name="hd-the altar of josh 22">The Altar of Josh 22</a>`)
	if !strings.Contains(altar, `href="#hd-the altar of josh 22"`) {
		t.Fatalf("altar outline = %s", altar)
	}
	crossed := PrepareStudyHTML(`<a href="#fn-the inner garments">Inner</a><a name="hd-the outer garments">Outer</a>`)
	if strings.Contains(crossed, `href="#hd-the outer garments"`) {
		t.Fatalf("crossed garments = %s", crossed)
	}
	both := PrepareStudyHTML(`<a href="#fn-altar views">x</a><a name="hd-the altar views">a</a><a name="hd-altar views">b</a>`)
	if strings.Contains(both, `href="#hd-`) {
		t.Fatalf("two headings = %s", both)
	}
	josh := FetchDataEntry(enc, "ISB", "ISBE424")
	if !strings.Contains(josh, `href="#hd-the altar of josh 22"`) || !strings.Contains(josh, `href="#hd-the altar of ahaz"`) {
		t.Fatal("altar outline still misses its heading")
	}
	views := FetchDataEntry(enc, "ISB", "ISBE561")
	if !strings.Contains(views, `href="#hd-mediaeval views"`) || !strings.Contains(views, `href="#fn-medieval views"`) {
		t.Fatal("Mediaeval Views still misses its heading")
	}
}

func TestHastingsSeeAlsoOpensTheArticle(t *testing.T) {
	home, _ := os.UserHomeDir()
	enc := home + "/biblemate/data/data/encyclopedia.data"
	if _, err := os.Stat(enc); err != nil {
		t.Skip("encyclopedia not installed")
	}
	checks := []struct{ path, event string }{
		{"HAS842", `emitEvent('searchEntry', ['HAS', 'Love, Lover, Lovely, Beloved'])`},
		{"HAS1193", `emitEvent('searchEntry', ['HAS', 'Agate'])`},
		{"HAS3088", `emitEvent('searchEntry', ['HAS', 'Diamond'])`},
		{"HAS4686", `emitEvent('searchEntry', ['HAS', 'Gazelle'])`},
		{"HAS5174", `emitEvent('searchEntry', ['HAS', 'Dress'])`},
		{"HAS5742", `emitEvent('searchEntry', ['HAS', 'Wit'])`},
		{"HAS5743", `emitEvent('searchEntry', ['HAS', 'Magic, Divination, And Sorcery'])`},
	}
	for _, check := range checks {
		got := FetchDataEntry(enc, "HAS", check.path)
		if !strings.Contains(got, check.event) || strings.Contains(got, "dict/Hastings") {
			t.Fatalf("%s = %.300s", check.path, got)
		}
	}
	sinew := FetchDataEntry(enc, "HAS", "HAS5156")
	if strings.Contains(sinew, "dict/Hastings") || !strings.Contains(sinew, "traditional origin") || !strings.Contains(sinew, "10,32,32") {
		t.Fatalf("sinew = %.400s", sinew)
	}
}

func TestEncyclopediaBibliographyStaysReadable(t *testing.T) {
	home, _ := os.UserHomeDir()
	enc := home + "/biblemate/data/data/encyclopedia.data"
	if _, err := os.Stat(enc); err != nil {
		t.Skip("encyclopedia not installed")
	}
	dac := FetchDataEntry(enc, "DAC", "DAC560")
	if strings.Contains(dac, "dict/H-DAC") || strings.Contains(dac, `href="#fn2"`) || !strings.Contains(dac, "J. G. Droysen") || !strings.Contains(dac, "1877-78") || strings.Count(dac, "J. G. Droysen") != 1 {
		t.Fatalf("DAC bibliography = %.300s", dac)
	}
	keys := FetchDataEntry(enc, "DAC", "DAC671")
	if strings.Contains(keys, "dict/H-DAC") || !strings.Contains(keys, "article ‘Keys.’") {
		t.Fatalf("keys = %.240s", keys)
	}
	huhn := FetchDataEntry(enc, "DCG", "DCG1466")
	if strings.Contains(huhn, "dict/H-DCG") || !strings.Contains(huhn, "Messianischen Weissagungen") || strings.Count(huhn, "Messianischen Weissagungen") != 1 {
		t.Fatalf("Huhn = %.240s", huhn)
	}
}

func TestThayerFootnoteReadsCleanly(t *testing.T) {
	got := PrepareStudyHTML(`<ref onclick="bcv(19,38,14)">Psa 38:14</ref><FOOTNOTE:10> (Ps. 39:14>); <ref onclick="bcv(19,12,3)">Psa 12:3</ref><FOOTNOTE:10> (Ps. 13>:)); <FOOTNOTE:10> (<ref onclick="bcv(19,114,4)">Psa 114:4</ref>)`)
	if strings.Contains(got, "FOOTNOTE") || strings.Contains(got, "39:14>") || strings.Contains(got, "13>:") || !strings.Contains(got, "(Ps. 39:14)") || !strings.Contains(got, "(Ps. 13:)") || !strings.Contains(got, "emitEvent('bcv', [19,114,4])") {
		t.Fatalf("footnote = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/lexicons/Thayer.lexicon"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchLexiconEntry(path, "G404")
	if strings.Contains(live, "FOOTNOTE") || strings.Contains(live, "39:14>") || !strings.Contains(live, "(Ps. 39:14)") {
		t.Fatal("Thayer still shows the alternate psalm number as a broken footnote")
	}
}

func TestLSJMaccabeesCitationOpens(t *testing.T) {
	got := PrepareStudyHTML(`Lxx&amp;4Ma;10.5, cf. Lxx 1Es.6.32; 2Es.9.2. LxxIs.12.6, LxxProv.23.6. Is.8.43 stays.`)
	if strings.Contains(got, "&amp;4Ma;") || strings.Contains(got, "1Es.") || strings.Contains(got, "2Es.") || strings.Contains(got, "Is.12.6") || strings.Contains(got, "Prov.23.6") || !strings.Contains(got, "Is.8.43") || !strings.Contains(got, "emitEvent('bcv', [84,10,5])") || !strings.Contains(got, "4 Macc. 10:5") || !strings.Contains(got, "emitEvent('bcv', [76,6,32])") || !strings.Contains(got, "emitEvent('bcv', [77,9,2])") || !strings.Contains(got, "emitEvent('bcv', [23,12,6])") || !strings.Contains(got, "Isa. 12:6") || !strings.Contains(got, "emitEvent('bcv', [20,23,6])") {
		t.Fatalf("macc = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/lexicons/LSJ.lexicon"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchLexiconEntry(path, "LSJ18412")
	if strings.Contains(live, "&amp;4Ma;") || !strings.Contains(live, "emitEvent('bcv', [84,10,5])") {
		t.Fatal("Liddell and Scott still shows 4 Maccabees as a code")
	}
	esdras := FetchLexiconEntry(path, "LSJ4978")
	if strings.Contains(esdras, "1Es.") || !strings.Contains(esdras, "emitEvent('bcv', [76,6,32])") {
		t.Fatal("Liddell and Scott still leaves 1 Esdras as plain text")
	}
	isaiah := FetchLexiconEntry(path, "LSJ452")
	if strings.Contains(isaiah, "Is.12.6") || !strings.Contains(isaiah, "emitEvent('bcv', [23,12,6])") {
		t.Fatal("Liddell and Scott still leaves LXX Isaiah as plain text")
	}
}

func TestEsdrasNotOpenedAsEsther(t *testing.T) {
	got := PrepareStudyHTML(`Lxx<ref onclick="bcv(17,8,15)">Es.8.15</ref> <ref onclick="bcv(78,1,11)">Es.11.11</ref> <ref onclick="bcv(78,15,13)">Es.8.13(E 21)</ref> <ref onclick="bcv(78,15,10)">Es.15.10</ref> <ref onclick="bcv(15,2,62)">2Es.2.62</ref>`)
	for _, want := range []string{
		`emitEvent('bcv', [15,8,15])`, `>Es.8.15</ref>`,
		`emitEvent('bcv', [77,11,11])`, `>Es.11.11</ref>`,
		`emitEvent('bcv', [15,8,13])`, `>Es.8.13(E 21)</ref>`,
		`emitEvent('bcv', [77,15,10])`, `>Es.15.10</ref>`,
		`emitEvent('bcv', [15,2,62])`, `>2Es.2.62</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[17,8,15]") || strings.Contains(got, "[78,1,11]") || strings.Contains(got, "[78,15,13]") {
		t.Fatalf("esdras = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/lexicons/LSJ.lexicon"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchLexiconEntry(path, "LSJ2347")
	if strings.Contains(live, "[17,8,15]") || !strings.Contains(live, "emitEvent('bcv', [15,8,15])") {
		t.Fatal("Liddell and Scott still opens Es.8.15 as Esther")
	}
}

func TestFirstKingdomNotOpenedAsKings(t *testing.T) {
	got := PrepareStudyHTML(`<LXX><ref onclick="bcv(11,17,22)">1Ki.17.22</ref> <ref onclick="bcv(11,1,47)">3Ki.1.47</ref> <ref onclick="bcv(9,20,7)">1Ki.20.7</ref>`)
	if !strings.Contains(got, "emitEvent('bcv', [9,17,22])") || !strings.Contains(got, ">1Ki.17.22</ref>") || !strings.Contains(got, "emitEvent('bcv', [11,1,47])") || !strings.Contains(got, "emitEvent('bcv', [9,20,7])") || strings.Contains(got, "[11,17,22]") {
		t.Fatalf("kingdom = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/lexicons/LSJ.lexicon"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchLexiconEntry(path, "LSJ38137")
	if strings.Contains(live, "[11,17,22]") || !strings.Contains(live, "emitEvent('bcv', [9,17,22])") {
		t.Fatal("Liddell and Scott still opens 1Ki.17.22 as 1 Kings")
	}
}
