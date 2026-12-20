package db

import (
	"encoding/base64"
	"os"
	"strings"
	"testing"

	"BibleMateMobile/internal/parser"
)

func TestSectionTitleStandsApart(t *testing.T) {
	got := finishCommentaryLinks(`不再見幽暗。<h>未來的君王</h>從前神使西布倫地`)
	if strings.Contains(got, "<h>") || !strings.Contains(got, `<p class="bm-section">未來的君王</p>`) || !strings.Contains(got, "不再見幽暗。") {
		t.Fatalf("heading = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/commentaries/c新標點和合本串珠.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 6, 12, 0, "eng")
	if strings.Contains(live, "<h>") || !strings.Contains(live, `<p class="bm-section">未來的君王</p>`) {
		t.Fatal("Joshua 12 still keeps the section title inside the verse")
	}
}

func TestHebrewPsalmCommentaryOpensEnglishVerse(t *testing.T) {
	kd := prepareVerseCommentary("/tmp/cKD.commentary", "cf. Ps. 77:21 and Psalm 54:8.", "eng", 1, 1)
	if !strings.Contains(kd, "bcv(19,77,20)") || !strings.Contains(kd, "bcv(19,54,6)") || !strings.Contains(kd, ">Ps. 77:21</ref>") {
		t.Fatalf("KD = %s", kd)
	}
	lange := prepareVerseCommentary("/tmp/cLange.commentary", "Psalm 60:14.", "eng", 1, 1)
	if !strings.Contains(lange, "bcv(19,60,12)") {
		t.Fatalf("Lange = %s", lange)
	}
	pulpit := prepareVerseCommentary("/tmp/cPulpit.commentary", "Psalm 3:9.", "eng", 1, 1)
	if !strings.Contains(pulpit, "bcv(19,3,8)") {
		t.Fatalf("Pulpit = %s", pulpit)
	}
	gill := prepareVerseCommentary("/tmp/cGill.commentary", "cf. Ps. 77:21.", "eng", 1, 1)
	if strings.Contains(gill, "bcv(19,77,") {
		t.Fatalf("Gill should keep the English count: %s", gill)
	}
}

func TestStoredCitationOpensTheVerse(t *testing.T) {
	isaiah := finishCommentaryLinks(`<a href='B:B:290 55:6'>賽 55:6</a>`)
	if strings.Contains(isaiah, "B:B:") || !strings.Contains(isaiah, `emitEvent('bcv', [23,55,6])`) || !strings.Contains(isaiah, ">賽 55:6</ref>") {
		t.Fatalf("isaiah = %s", isaiah)
	}
	corinth := finishCommentaryLinks(`<a href='530 15:32'>15:32</a>`)
	if !strings.Contains(corinth, `emitEvent('bcv', [46,15,32])`) {
		t.Fatalf("corinth = %s", corinth)
	}
	folded := finishCommentaryLinks(`<ref onclick="bcv(5,30,6)">Deu 30:6; <a href='ref://5.30.16;'>Deu 30:16</ref>`)
	if !strings.Contains(folded, `emitEvent('bcv', [5,30,6])`) || !strings.Contains(folded, `emitEvent('bcv', [5,30,16])`) || strings.Contains(folded, "ref://") {
		t.Fatalf("folded = %s", folded)
	}
	shifted := finishCommentaryLinks(`<ref onclick="bcv(42,9,51)">Luk 9:18; <a href='ref://42.9.29;'>Luk 9:29</ref>`)
	if !strings.Contains(shifted, `emitEvent('bcv', [42,9,18])`) || !strings.Contains(shifted, `emitEvent('bcv', [42,9,29])`) {
		t.Fatalf("shifted = %s", shifted)
	}
	home, _ := os.UserHomeDir()
	chain := home + "/biblemate/data_custom/commentaries/c新標點和合本串珠.commentary"
	if _, err := os.Stat(chain); err == nil {
		live := FetchCommentary(chain, 40, 5, 0, "eng")
		if strings.Contains(live, "B:B:") || !strings.Contains(live, `emitEvent('bcv', [23,55,6])`) {
			t.Fatal("Matthew 5 still leaves 賽 55:6 closed")
		}
	}
	greek := home + "/biblemate/data/commentaries/cCGrk.commentary"
	if _, err := os.Stat(greek); err == nil {
		live := FetchCommentary(greek, 41, 12, 0, "eng")
		if strings.Contains(live, "ref://") || !strings.Contains(live, `emitEvent('bcv', [5,30,16])`) {
			t.Fatal("Mark 12 still folds Deuteronomy 30:16 into 30:6")
		}
		live = FetchCommentary(greek, 41, 4, 0, "eng")
		if !strings.Contains(live, `emitEvent('bcv', [42,9,18])`) || !strings.Contains(live, `emitEvent('bcv', [42,9,29])`) {
			t.Fatal("Mark 4 still opens Luke 9:18 at 9:51")
		}
		live = FetchCommentary(greek, 45, 9, 0, "eng")
		if strings.Contains(live, "href='520") || !strings.Contains(live, `emitEvent('bcv', [45,2,3])`) {
			t.Fatal("Romans 9 still leaves Romans 2:3 closed")
		}
	}
}

func TestJpegPictureUsesTheStandardType(t *testing.T) {
	got := finishCommentaryLinks(`<img src="data:image/jpg;base64,abc" alt="Twin Themes">`)
	if strings.Contains(strings.ToLower(got), "image/jpg") || !strings.Contains(got, `data:image/jpeg;base64,abc`) {
		t.Fatalf("note = %s", got)
	}
	book := PrepareBookHTML(`<img src="data:image/JPG;base64,xyz" alt="map">`, false)
	if strings.Contains(strings.ToLower(book), "image/jpg") || !strings.Contains(book, "data:image/jpeg;base64,xyz") {
		t.Fatalf("book = %s", book)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/commentaries/cNNIBC.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 1, 1, 0, "eng")
	if strings.Contains(strings.ToLower(live), "data:image/jpg") || !strings.Contains(live, "data:image/jpeg") || !strings.Contains(live, "Twin Themes in the Bible") {
		t.Fatal("Genesis 1 still stores the picture as image/jpg")
	}
}

func TestStudyBibleEnglishIsBodyType(t *testing.T) {
	got := finishCommentaryLinks(`<p><grk>Matthew, Mark and Luke are usually known as the Synoptic Gospels.</p> Talitha <heb>)</span>`)
	if strings.Contains(strings.ToLower(got), "<grk") || strings.Contains(strings.ToLower(got), "<heb") || !strings.Contains(got, "Synoptic Gospels") || !strings.Contains(got, "Talitha") {
		t.Fatalf("english = %s", got)
	}
	kept := finishCommentaryLinks(`say, <grk>&tau;</span> and <heb>&#1514;</span>`)
	if !strings.Contains(kept, `<grk>&tau;`) || !strings.Contains(kept, `<heb>&#1514;`) {
		t.Fatalf("script = %s", kept)
	}
	paired := finishCommentaryLinks(`<grk>λόγος</grk> remains`)
	if !strings.Contains(paired, `<grk>λόγος</grk>`) {
		t.Fatalf("paired = %s", paired)
	}
	gnomon := prepareVerseCommentary("", `<p><grk>&Beta;&iota;&beta;&lambda;&omicron;&sigmaf;</span> the Book, or Roll</p>`, "eng", 40, 1)
	if !strings.Contains(gnomon, `<grk>&Beta;&iota;&beta;&lambda;&omicron;&sigmaf;</grk>`) || strings.Contains(gnomon, "</span>") || !strings.Contains(gnomon, "the Book, or Roll") {
		t.Fatalf("gnomon = %s", gnomon)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/commentaries/cDSB.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	homeG, _ := os.UserHomeDir()
	gpath := homeG + "/biblemate/data_custom/commentaries/cGnomon.commentary"
	if _, err := os.Stat(gpath); err == nil {
		matthew := FetchCommentary(gpath, 40, 1, 1, "eng")
		if !strings.Contains(matthew, `&sigmaf;</grk>`) || strings.Contains(matthew, `&sigmaf;</span>`) || !strings.Contains(matthew, "the Book, or Roll, of the Generation") {
			t.Fatal("Gnomon Matthew 1:1 left the Greek word open")
		}
	}
	live := FetchCommentary(path, 40, 0, 0, "eng")
	if strings.Contains(strings.ToLower(live), "<grk") || strings.Contains(strings.ToLower(live), "<heb") || !strings.Contains(live, "Synoptic Gospels") {
		t.Fatal("the Synoptic Gospels introduction is still in the Greek type")
	}
}

func TestWrappedStrongNumberOpensTheLexicon(t *testing.T) {
	got := finishCommentaryLinks(`biblos - <sup><ref onclick='lex("<num>G976")'><num>G976</ref></num></sup> Talitha <sup><num><num><num>G5008</num></num></num></sup>`)
	if strings.Contains(got, "<num>") || !strings.Contains(got, `emitEvent("lex", ["G976"])`) || !strings.Contains(got, ">G976</ref>") || !strings.Contains(got, `emitEvent("lex", ["G5008"])`) {
		t.Fatalf("strong = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/commentaries/cDSB.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 40, 1, 0, "eng")
	if strings.Contains(live, "<num>") || !strings.Contains(live, `emitEvent("lex", ["G976"])`) || !strings.Contains(live, "biblos") {
		t.Fatal("Matthew 1 did not open G976")
	}
	mark := FetchCommentary(path, 41, 5, 0, "eng")
	if !strings.Contains(mark, `emitEvent("lex", ["G5008"])`) || !strings.Contains(mark, "Talitha") || strings.Contains(mark, "<num>") {
		t.Fatal("Mark 5 did not open G5008")
	}
}

func TestOutlineLevelIndentsThePoint(t *testing.T) {
	got := finishCommentaryLinks(`<OK2.10.1.1.1.1><font color='1'><p><b>A. The Proclamation</b></p><OK3.10.1.1.1.1><font color='4'><p><b>1. The Moment</b></p>`)
	if strings.Contains(got, "<OK") || !strings.Contains(got, `<p class="bm-ok-2"><b>A. The Proclamation</b>`) || !strings.Contains(got, `<p class="bm-ok-3"><b>1. The Moment</b>`) {
		t.Fatalf("outline = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/commentaries/cBABE.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 1, 1, 0, "eng")
	if strings.Contains(live, "<OK") || !strings.Contains(live, `class="bm-ok-2"`) || !strings.Contains(live, `class="bm-ok-3"`) || !strings.Contains(live, "The Proclamation") {
		t.Fatalf("babe = %.400s", live)
	}
}

func TestCalvinItalicClosesOnTheWord(t *testing.T) {
	got := finishCommentaryLinks(`he has not used the term <hu>יצר</hu>, (<i>yatsar,<i>) which signifies to frame`)
	if strings.Contains(got, "yatsar,<i>") || !strings.Contains(got, "<i>yatsar,</i>") || !strings.Contains(got, ") which signifies") {
		t.Fatalf("yatsar = %s", got)
	}
	kept := finishCommentaryLinks(`<i>) <i>kat'</i>`)
	if !strings.Contains(kept, `<i>kat'</i>`) || strings.Contains(kept, `kat'</i></i>`) {
		t.Fatalf("greek = %s", kept)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cCalvin.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 1, 1, 1, "eng")
	if strings.Contains(live, "yatsar,<i>") || !strings.Contains(live, "<i>yatsar,</i>") || !strings.Contains(live, "which signifies to frame") {
		t.Fatalf("calvin = %.400s", live)
	}
	greek := finishCommentaryLinks(`the <i>Septuagint-<gu> περιδρύμετε</gu><i>; but this`)
	if strings.Contains(greek, "</gu><i>") || !strings.Contains(greek, "περιδρύμετε</gu></i>; but") {
		t.Fatalf("septuagint = %s", greek)
	}
	quaest := finishCommentaryLinks(`<i>(Quaest. in <ref onclick="bcv(4,20,1)">Num 20:1</ref><i>. ,)`)
	if strings.Contains(quaest, "</ref><i>") || !strings.Contains(quaest, "Num 20:1</ref></i>.") {
		t.Fatalf("quaest = %s", quaest)
	}
	word := finishCommentaryLinks(`<i>) that is, <i>Let us fear`)
	if !strings.Contains(word, "<i>Let us fear") || strings.Contains(word, "</i>Let") {
		t.Fatalf("word = %s", word)
	}
	jer := FetchCommentary(path, 24, 5, 0, "eng")
	if strings.Contains(jer, "</gu><i>") || !strings.Contains(jer, "περιδρύμετε</gu></i>") {
		t.Fatal("Calvin Jeremiah 5 still leaves the Septuagint italic open")
	}
	num := FetchCommentary(path, 4, 12, 0, "eng")
	if strings.Contains(num, "</ref><i>") || !strings.Contains(num, "Num 20:1</ref></i>") {
		t.Fatal("Calvin Numbers 12 still leaves the Quaestio italic open")
	}
}

func TestBrokenFileImageReleasesTheVerse(t *testing.T) {
	got := finishCommentaryLinks(`<p><img src="file:///C:/Users/VALUED<vid id="v44.7.4"></vid><ref onclick="bcv(44,7,4)">7:4</ref></p>`)
	if strings.Contains(got, "file://") || strings.Contains(got, "<img") || !strings.Contains(got, `<vid id="v44.7.4">`) || !strings.Contains(got, `emitEvent('bcv', [44,7,4])`) {
		t.Fatalf("verse = %s", got)
	}
	kept := finishCommentaryLinks(`<img src="file:///C:/chart.jpg" alt="chart">`)
	if !strings.Contains(kept, `src="file:///C:/chart.jpg"`) {
		t.Fatalf("picture = %s", kept)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/commentaries/cPopularNT.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 44, 7, 4, "eng")
	if strings.Contains(live, "file://") || !strings.Contains(live, `id="v44.7.4"`) {
		t.Fatalf("acts 7 = %.300s", live)
	}
}

func TestCalvinFrenchIsItalic(t *testing.T) {
	got := finishCommentaryLinks(`<p><tl> La terre estoit vuide</tl>.” — “The earth was empty.”</p>`)
	if strings.Contains(got, "<tl>") || !strings.Contains(got, "<i> La terre estoit vuide</i>") || !strings.Contains(got, "The earth was empty.") {
		t.Fatalf("french = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cCalvin.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 1, 1, 0, "eng")
	if strings.Contains(live, "<tl>") || !strings.Contains(live, "<i> La terre estoit vuide") || !strings.Contains(live, "ne servoit a rien</i>") {
		i := strings.Index(live, "terre")
		snippet := live
		if i > 20 {
			snippet = live[i-20:]
		}
		t.Fatalf("genesis french: %.220s", snippet)
	}
}

func TestLangeDiagramIsAnImage(t *testing.T) {
	got := repairImageDataTags(`<p><img src="data:image/png;base64,iVBORw0KGgo<num><num>H1</num></num>AAA="></p>`)
	if strings.Contains(got, "<num>") || !strings.Contains(got, "data:image/png;base64,iVBORw0KGgoH1AAA=") {
		t.Fatalf("diagram = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cLange.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 11, 6, 0, "eng")
	if strings.Contains(live, "<num>") || !strings.Contains(live, "data:image/png;base64,") {
		t.Fatalf("1 Kings 6 still has a broken picture")
	}
	i := strings.Index(live, "data:image/png;base64,")
	rest := live[i+len("data:image/png;base64,"):]
	end := strings.IndexAny(rest, `"'`)
	if end < 0 {
		t.Fatal("picture data did not close")
	}
	b64 := rest[:end]
	if pad := len(b64) % 4; pad != 0 {
		b64 += strings.Repeat("=", 4-pad)
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil || len(raw) < 8 || string(raw[:8]) != "\x89PNG\r\n\x1a\n" {
		t.Fatalf("1 Kings 6 picture: %v %d", err, len(raw))
	}
}

func TestBridgeDiagramKeepsThePicture(t *testing.T) {
	got := finishCommentaryLinks(`<img src="data:image/png;base64,AAAA<ref onclick='lex("<num>H6")'><num>H6</ref></num>BBBB=">`)
	if strings.Contains(got, "<ref") || strings.Contains(got, "<num>") || !strings.Contains(got, `data:image/png;base64,AAAAH6BBBB=`) {
		t.Fatalf("bridge = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/commentaries/cBridge.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 23, 0, 0, "eng")
	if strings.Contains(live, "<num>") || strings.Contains(live, `lex("`) {
		t.Fatal("Bridgeway Isaiah still spills the picture onto the page")
	}
	i := strings.Index(live, "data:image/png;base64,")
	if i < 0 {
		t.Fatal("Bridgeway Isaiah picture is missing")
	}
	rest := live[i+len("data:image/png;base64,"):]
	end := strings.IndexAny(rest, `"'`)
	if end < 0 {
		t.Fatal("Bridgeway picture data did not close")
	}
	b64 := rest[:end]
	if pad := len(b64) % 4; pad != 0 {
		b64 += strings.Repeat("=", 4-pad)
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil || len(raw) < 8 || string(raw[:8]) != "\x89PNG\r\n\x1a\n" {
		t.Fatalf("Bridgeway Isaiah picture: %v %d", err, len(raw))
	}
	constable := home + "/biblemate/data_custom/commentaries/cConstable.commentary"
	if _, err := os.Stat(constable); err != nil {
		return
	}
	exodus := FetchCommentary(constable, 2, 12, 0, "eng")
	if strings.Contains(exodus, "<num>") || strings.Contains(exodus, `lex("`) {
		t.Fatal("Constable Exodus 12 still spills the picture onto the page")
	}
	i = strings.Index(exodus, "data:image/png;base64,")
	if i < 0 {
		t.Fatal("Constable Exodus 12 picture is missing")
	}
	rest = exodus[i+len("data:image/png;base64,"):]
	end = strings.IndexAny(rest, `"'`)
	b64 = rest[:end]
	if pad := len(b64) % 4; pad != 0 {
		b64 += strings.Repeat("=", 4-pad)
	}
	raw, err = base64.StdEncoding.DecodeString(b64)
	if err != nil || len(raw) < 8 || string(raw[:8]) != "\x89PNG\r\n\x1a\n" {
		t.Fatalf("Constable Exodus 12 picture: %v %d", err, len(raw))
	}
}

func TestEnglishCommentaryOfferIsRemoved(t *testing.T) {
	in := "The claims are clear. Would you like me to do that next?"
	got := in
	for _, re := range aiFollowUpRes {
		got = re.ReplaceAllString(got, "")
	}
	if strings.Contains(got, "Would you like") || !strings.Contains(got, "The claims are clear.") {
		t.Fatalf("offer = %q", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cAIC.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 1, 1, 1, "eng")
	if strings.Contains(live, "Would you like") || !strings.Contains(live, "Literary Context") {
		tail := live
		if len(tail) > 180 {
			tail = tail[len(tail)-180:]
		}
		t.Fatalf("live: %s", tail)
	}
}

func TestChineseCommentaryOfferIsRemoved(t *testing.T) {
	in := "正文。\n\n---\n\n如果你愿意，我可以为你绘制一张图。"
	got := in
	for _, re := range aiFollowUpRes {
		got = re.ReplaceAllString(got, "")
	}
	if strings.Contains(got, "如果你愿意") || !strings.Contains(got, "正文") {
		t.Fatalf("offer = %q", got)
	}
	ask := "这节经文的深意。\n你要我继续吗？"
	for _, re := range aiFollowUpRes {
		ask = re.ReplaceAllString(ask, "")
	}
	if strings.Contains(ask, "你要我") || !strings.Contains(ask, "深意") {
		t.Fatalf("ask = %q", ask)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cAICSC.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 1, 1, 2, "zh")
	if strings.Contains(live, "如果你愿意") || !strings.Contains(live, "tohu") {
		t.Fatalf("live: %.200s", live)
	}
	askLive := FetchCommentary(path, 1, 1, 16, "zh")
	if strings.Contains(askLive, "你要我继续") || !strings.Contains(askLive, "环境管理") {
		t.Fatalf("ask live missing the note")
	}
}

func TestImpossibleVerseStaysText(t *testing.T) {
	got := finishCommentaryLinks(`See <ref onclick="bcv(1,84,14)">Genesis 84:14</ref> and <ref onclick="bcv(2,7,27)">Exod 7:27</ref> and <ref onclick="bcv(43,3,16)">John 3:16</ref>.`)
	if strings.Contains(got, "bcv(1,84,14)") || strings.Contains(got, "bcv(2,7,27)") || !strings.Contains(got, "Genesis 84:14") || !strings.Contains(got, "Exod 7:27") {
		t.Fatalf("missing verse = %s", got)
	}
	if !strings.Contains(got, "emitEvent('bcv', [43,3,16])") {
		t.Fatalf("john = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cAIC.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 1, 37, 15, "eng")
	if strings.Contains(live, "bcv(1,84,14)") || !strings.Contains(live, "Genesis 84:14") {
		t.Fatalf("live: %.180s", live)
	}
}

func TestIllustratorWordOpensLexicon(t *testing.T) {
	letter := rewriteSelfDictLinks(`<a href='dict://SELF.&#1488;'>&#1488;</a>`, "", "")
	if strings.Contains(letter, "dict://") || strings.Contains(letter, "emitEvent") || !strings.Contains(letter, "&#1488;") {
		t.Fatalf("single letter = %s", letter)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cBI.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	conn, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	var proverbs, isaiah string
	if err := conn.QueryRow("SELECT Scripture FROM Commentary WHERE Book=20 AND Chapter=1").Scan(&proverbs); err != nil {
		t.Fatal(err)
	}
	out := prepareVerseCommentary(path, proverbs, "eng", 20, 1)
	if strings.Contains(out, "dict://") || !strings.Contains(out, `emitEvent('lex', ['G3850'])`) {
		t.Fatalf("proverbs parable: %.400s", out)
	}
	if err := conn.QueryRow("SELECT Scripture FROM Commentary WHERE Book=23 AND Chapter=30").Scan(&isaiah); err != nil {
		t.Fatal(err)
	}
	hebrew := prepareVerseCommentary(path, isaiah, "eng", 23, 30)
	if strings.Contains(hebrew, "dict://") || !strings.Contains(hebrew, `BDB:::שֶׁבֶר`) {
		t.Fatalf("isaiah breach: %.400s", hebrew)
	}
}

func TestWhedonMemoryImages(t *testing.T) {
	got := rewriteLinkEvents(`<p><img src="memory:img199.png"></p>`)
	if !strings.Contains(got, `src="/dbimage/KIT/KIT_img199.png"`) || strings.Contains(got, "memory:") {
		t.Fatal(got)
	}
	home, _ := os.UserHomeDir()
	whedon := home + "/biblemate/data/commentaries/cWhedon.commentary"
	if _, err := os.Stat(whedon); err != nil {
		return
	}
	html := FetchCommentary(whedon, 10, 1, 0, "eng")
	if !strings.Contains(html, `/dbimage/KIT/KIT_img`) || strings.Contains(html, "memory:img") {
		t.Fatalf("Whedon image was not rewritten: %.200s", html)
	}
}

func TestCommentaryShortNamesOpenVerse(t *testing.T) {
	got := prepareVerseCommentary("cWesley.commentary", `Rom 14:11; Phi 2:10. 1Jo 2:27. 2Jo 1:1. 3Jo 1:11. Phm 1:10.`, "eng", 40, 1)
	for _, want := range []string{
		`bcv(45,14,11)`,
		`bcv(50,2,10)`,
		`bcv(62,2,27)`,
		`bcv(63,1,1)`,
		`bcv(64,1,11)`,
		`bcv(57,1,10)`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
}

func TestStoredCommentaryAddressOpensVerse(t *testing.T) {
	deu := finishCommentaryLinks(`<ref onclick="bcv(5,30,6)">Deu 30:6; <a href='ref://5.30.16;'>Deu 30:16</ref>`)
	if !strings.Contains(deu, `emitEvent('bcv', [5,30,6])`) || !strings.Contains(deu, `emitEvent('bcv', [5,30,16])`) || strings.Contains(deu, "ref://") {
		t.Fatal(deu)
	}
	rom := finishCommentaryLinks(`<a classb>' href='520 2:3'>Rom 2:3</a>`)
	if !strings.Contains(rom, `emitEvent('bcv', [45,2,3])`) || !strings.Contains(rom, ">Rom 2:3</ref>") || strings.Contains(rom, "classb") {
		t.Fatal(rom)
	}
	john := finishCommentaryLinks(`reading a href='690 5'>1Jh 5</a>`)
	if !strings.Contains(john, `emitEvent('bcv', [62,5,1])`) || strings.Contains(john, "href=") || !strings.Contains(john, ">1Jh 5</ref>") {
		t.Fatal(john)
	}
	psalm := finishCommentaryLinks(`singing <a href='19.115:-18'>Psa 115:-18</a>`)
	if !strings.Contains(psalm, `emitEvent('bcv', [19,115,1])`) || !strings.Contains(psalm, ">Psa 115:-18</ref>") {
		t.Fatal(psalm)
	}
	mark := repairMisnumberedFootnotes(`<a name="_ftnref16" id="_ftnref16"></a><sup><a href="#_ftn1" style="color:#4D80B3;">16</a></sup><a name="_ftn16" id="_ftn16"></a>`)
	if !strings.Contains(mark, `href="#_ftn16"`) || strings.Contains(mark, `href="#_ftn1"`) || !strings.Contains(mark, ">16</a>") {
		t.Fatalf("misnumbered footnote = %s", mark)
	}
	span := repairMisnumberedFootnotes(`<a name="_ftnref44" id="_ftnref44"></a></span><sup><a href="#_ftn13">44</a></sup><a name="_ftn44" id="_ftn44"></a>`)
	if !strings.Contains(span, `href="#_ftn44"`) || strings.Contains(span, `href="#_ftn13"`) || !strings.Contains(span, "</span><sup>") {
		t.Fatalf("spanned footnote = %s", span)
	}
	same := `<a name="_ftnref1" id="_ftnref1"></a><sup><a href="#_ftn1">1</a></sup>`
	if repairMisnumberedFootnotes(same) != same {
		t.Fatal("matching footnote number was changed")
	}
	absent := `<a name="_ftnref9" id="_ftnref9"></a><sup><a href="#_ftn1">9</a></sup>`
	if repairMisnumberedFootnotes(absent) != absent {
		t.Fatal("footnote without a note was changed")
	}
	note := finishCommentaryLinks(`<a name="_ftnref1" id="_ftnref1"></a><p><a href="../../lange-nt/mat/python/cmtx/26.htm#_ftnref1">[1]</a></p>`)
	if !strings.Contains(note, `href="#_ftnref1"`) || strings.Contains(note, ".htm#") {
		t.Fatal(note)
	}
	intro := finishCommentaryLinks(`<vid id="v34.0.0" onclick="bcv(34,0,0)">0</vid><a href='book://PHC.34'>Introduction</a>`)
	if !strings.Contains(intro, `href="#v34.0.0"`) || strings.Contains(intro, "book://") || !strings.Contains(intro, ">Introduction</a>") {
		t.Fatal(intro)
	}
	home, _ := os.UserHomeDir()
	greek := home + "/biblemate/data/commentaries/cCGrk.commentary"
	if _, err := os.Stat(greek); err == nil {
		live := FetchCommentary(greek, 41, 12, 0, "eng")
		if !strings.Contains(live, `emitEvent('bcv', [5,30,16])`) || strings.Contains(live, "ref://") {
			t.Fatalf("live deuteronomy missing, ref stays %v", strings.Contains(live, "ref://"))
		}
	}
	lange := home + "/biblemate/data/commentaries/cLange.commentary"
	if _, err := os.Stat(lange); err == nil {
		matthew := FetchCommentary(lange, 40, 27, 0, "eng")
		if !strings.Contains(matthew, `href="#_ftnref1"`) || strings.Contains(matthew, ".htm#") {
			t.Fatal("Lange footnote still points at a missing file")
		}
		samuel := FetchCommentary(lange, 10, 17, 24, "eng")
		if !strings.Contains(samuel, `id="_ftnref16"></a><sup><a href="#_ftn16"`) || strings.Contains(samuel, `id="_ftnref16"></a><sup><a href="#_ftn1"`) {
			t.Fatalf("Lange 2 Samuel 17 footnote 16 still opens footnote 1: %.180s", samuel)
		}
		samuel19 := FetchCommentary(lange, 10, 19, 1, "eng")
		if !strings.Contains(samuel19, `id="_ftnref44"></a></span><sup><a href="#_ftn44"`) || strings.Contains(samuel19, `id="_ftnref44"></a></span><sup><a href="#_ftn13"`) {
			t.Fatalf("Lange 2 Samuel 19 footnote 44 still opens footnote 13")
		}
	}
	phc := home + "/biblemate/data/commentaries/cPHC.commentary"
	if _, err := os.Stat(phc); err == nil {
		nahum := FetchCommentary(phc, 34, 1, 0, "eng")
		if !strings.Contains(nahum, `href="#v34.0.0"`) || strings.Contains(nahum, "book://") {
			t.Fatal("PHC introduction still points at a missing book")
		}
	}
}

func TestCHPHeadingClosesBold(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cCHP.commentary"
	if _, err := os.Stat(path); err != nil {
		t.Skip("CHP commentary not installed")
	}
	html := FetchCommentary(path, 10, 1, 18, "eng")
	if !strings.Contains(html, "THE SONG OF THE BOW</b>") {
		t.Fatalf("heading bold still open: %.180s", html)
	}
	if strings.Contains(html, "THE SONG OF THE BOW</i>") {
		t.Fatal("heading still closes italic before bold")
	}
}

func TestVincentBareRefsOpen(t *testing.T) {
	got := prepareVerseCommentary("", `See <ref>Joh 19:39</ref> and <ref>Joh 1:19-24</ref>.`, "eng", 0, 0)
	if !strings.Contains(got, `emitEvent('bcv', [43,19,39])`) || !strings.Contains(got, `emitEvent('bcv', [43,1,19])`) {
		t.Fatalf("bare refs: %s", got)
	}
	if !strings.Contains(got, ">Joh 19:39</ref>") || !strings.Contains(got, ">Joh 1:19-24</ref>") {
		t.Fatalf("labels: %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cVincent.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 43, 3, 1, "eng")
	if strings.Contains(live, "<ref>Joh") || !strings.Contains(live, `emitEvent('bcv', [43,`) {
		t.Fatalf("Vincent John 3: %.240s", live)
	}
}

func TestCommentaryTransliterationCloses(t *testing.T) {
	got := prepareVerseCommentary("", `<i>David (<lat>ish</span></i> - a husband) and <lat>beli</lat>`, "eng", 0, 0)
	if !strings.Contains(got, `<lat>ish</lat>`) || strings.Contains(got, `<lat>ish</span>`) {
		t.Fatalf("span close = %s", got)
	}
	if !strings.Contains(got, `<lat>beli</lat>`) {
		t.Fatalf("closed lat = %s", got)
	}
	syriac := prepareVerseCommentary("", `(Syr. <lat>wa</span>-<lat>(<sup>e</sup>kad ke)set[a4wa4)</span>) <i>in porticu quatuor cubitis</i>`, "eng", 11, 7)
	if !strings.Contains(syriac, `<lat>wa</lat>`) || !strings.Contains(syriac, `<lat>(<sup>e</sup>kad ke)set[a4wa4)</lat>`) || strings.Contains(syriac, "</span>") || !strings.Contains(syriac, "in porticu quatuor cubitis") {
		t.Fatalf("syriac = %s", syriac)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cKD.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 11, 7, 0, "eng")
	if !strings.Contains(live, `<lat>(<sup>e</sup>kad ke)set[a4wa4)</lat>`) || strings.Contains(live, `<lat>(<sup>e</sup>kad ke)set[a4wa4)</span>`) || !strings.Contains(live, "in porticu quatuor cubitis") {
		t.Fatal("Keil left the Syriac word open")
	}
}

func TestLangeUnderscoreRefsOpen(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cLange.commentary"
	if _, err := os.Stat(path); err != nil {
		t.Skip("Lange commentary not installed")
	}
	live := FetchCommentary(path, 10, 22, 0, "eng")
	if !strings.Contains(live, `onclick="bcv(19,57,5)">Psa_57:5</ref>`) {
		t.Fatal("Lange 2 Samuel 22 did not link Psa_57:5")
	}
}

func TestCommentaryIntroductionIsNotNumberedZero(t *testing.T) {
	got := prepareVerseCommentary("", `<vid id="v10.1.0" onclick="bcv(10,1,0)">0</vid><p>An Amalekite comes to David</p><vid id="v10.1.1" onclick="bcv(10,1,1)">1</vid>`, "eng", 0, 0)
	if strings.Contains(got, ">0</vid>") || !strings.Contains(got, `id="v10.1.0"`) || !strings.Contains(got, ">1</vid>") {
		t.Fatalf("intro marker = %s", got)
	}
	if !strings.Contains(got, "An Amalekite comes to David") {
		t.Fatalf("introduction removed: %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cClarke.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 10, 1, 0, "eng")
	if strings.Contains(live, ">0</vid>") || !strings.Contains(live, "An Amalekite") {
		t.Fatal("Clarke 2 Samuel 1 still shows the introduction as verse 0")
	}
}

func TestSameChapterVerseOpens(t *testing.T) {
	got := prepareVerseCommentary("", `from vs. 28. vs. 5 -8. Konig vs. Smend. ver.12 and vv.27. (verse 22). Hom. Il. vii., ver. 305. Act. v. ver. 51. See verse 3. (Verses 35, 36.) See verses 6 and 16. Ver. 26, 20:11. (vv. 6, 7.) recall Absalom, vv. 1-20. In Verr. vv. 46. verse22. <ref onclick="bcv(43,3,2)">Ver. 2</ref>`, "eng", 43, 3)
	for _, want := range []string{"[43,3,22]", "[43,3,3]", "[43,3,35]", "[43,3,36]", "[43,3,6]", "[43,3,16]", "[43,3,26]", "[43,3,7]", "[43,3,1]", "[43,3,12]", "[43,3,27]", "[43,3,28]", "[43,3,5]"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[43,3,305]") || strings.Contains(got, "[43,3,51]") || strings.Contains(got, "[43,3,20]") || strings.Contains(got, "[43,3,46]") || strings.Contains(got, "[43,3,8]") || strings.Count(got, "[43,3,22]") != 1 || !strings.Contains(got, "vs. Smend") {
		t.Fatalf("wrong citation linked: %s", got)
	}
	if strings.Contains(got, `">Ver. 2</ref></ref>`) || strings.Count(got, ">Ver. 2</ref>") != 1 {
		t.Fatalf("existing Ver. 2 wrapped twice: %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cPulpit.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 43, 3, 0, "eng")
	if !strings.Contains(live, `emitEvent('bcv', [43,3,22])`) || !strings.Contains(live, ">verse 22</ref>") {
		t.Fatal("Pulpit John 3 left verse 22 unlinked")
	}
	clarke := home + "/biblemate/data/commentaries/cClarke.commentary"
	if _, err := os.Stat(clarke); err == nil {
		absalom := FetchCommentary(clarke, 10, 14, 0, "eng")
		if !strings.Contains(absalom, `emitEvent('bcv', [10,14,1])`) || !strings.Contains(absalom, ">vv. 1-20</ref>") {
			t.Fatal("Clarke 2 Samuel 14 left vv. 1-20 unlinked")
		}
	}
}

func TestSameBookChapterOpens(t *testing.T) {
	got := prepareVerseCommentary("", `chap.6 and ch.17:16. See chaps. 1:19-2:1. (chap. 7.). In chapters 10 and 17. See chap. 13:26, 27. (chaps. 15., 16.) (ch. 8-10.) Ch 6:19 - 7:12. chapter52. <b>Chapter 8</b> Book II, chap. 1. b. 7:, ch. 7. l. 2. ch. 10. The end. chap. 52.`, "eng", 43, 3)
	for _, want := range []string{"[43,7,1]", "[43,10,1]", "[43,17,1]", "[43,13,26]", "[43,13,27]", "[43,15,1]", "[43,16,1]", "[43,8,1]", "[43,6,19]", "[43,7,12]", "[43,1,19]", "[43,2,1]", "[43,6,1]", "[43,17,16]"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, ">Chapter 8</ref>") || strings.Contains(got, ">chap. 1</ref>") || strings.Contains(got, ">ch. 7</ref>") || strings.Contains(got, ">ch. 10</ref>") || strings.Contains(got, "[43,52,") || strings.Contains(got, ">7</ref>:12") || strings.Contains(got, ">2</ref>:1") {
		t.Fatalf("heading or other work linked: %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cLange.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 43, 3, 0, "eng")
	if !strings.Contains(live, `emitEvent('bcv', [43,10,1])`) || !strings.Contains(live, `emitEvent('bcv', [43,17,1])`) {
		t.Fatal("Lange John 3 left chapters 10 and 17 unlinked")
	}
}

func TestRomanChapterOpens(t *testing.T) {
	got := prepareVerseCommentary("", `interpretation of chap. viii, later. indicated in chap. vii. (note, chap. xxiii, 1,) recorded in chap. x cannot.`, "eng", 10, 10)
	for _, want := range []string{"[10,8,1]", "[10,7,1]", "[10,23,1]", "[10,10,1]"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if !strings.Contains(got, ">chap. xxiii, 1</ref>") {
		t.Fatalf("verse label: %s", got)
	}
	named := prepareVerseCommentary("", `vision by Ezekiel, (chap. xli,) and Nehemiah chap. iii are listed.`, "eng", 11, 6)
	if !strings.Contains(named, "[26,41,1]") || !strings.Contains(named, "[16,3,1]") || strings.Contains(named, "[11,41,") {
		t.Fatalf("named book: %s", named)
	}
	work := prepareVerseCommentary("", `Kenrick, Phoenicia, chap. vi; Aristotle (i, chap. ix) read.`, "eng", 18, 1)
	if strings.Contains(work, "[18,6,") || strings.Contains(work, "[18,9,") {
		t.Fatalf("other work linked: %s", work)
	}
	short := prepareVerseCommentary("", `depends upon chap. xli later`, "eng", 11, 6)
	if strings.Contains(short, "[11,41,") {
		t.Fatalf("1 Kings has no chapter 41: %s", short)
	}
}

func TestLegacyFontColorInCommentary(t *testing.T) {
	got := applyLegacyFontColors(`<font color='3'><b>GENESIS 1</b></font><font color='4'>note</font>`)
	if !strings.Contains(got, `<font color='brown'>`) || !strings.Contains(got, `<font color='navy'>`) {
		t.Fatalf("light = %s", got)
	}
	dark := ApplyStudyDark(got)
	if !strings.Contains(dark, `<font color='pink'>`) || !strings.Contains(dark, `<font color='lightskyblue'>`) {
		t.Fatalf("dark = %s", dark)
	}
}

func TestCommentaryMarkerBeforeRuleStaysWithNote(t *testing.T) {
	raw := `<vid id="v43.3.1"></vid><hr><p>Nicodemus</p><vid id="v43.3.2"></vid><hr><p>by night</p>`
	got := commentarySectionsForVerse(raw, 43, 3, 1)
	if !strings.Contains(got, "Nicodemus") || strings.Contains(got, "by night") {
		t.Fatalf("section = %s", got)
	}
}

func TestCommentarySectionsForVerse(t *testing.T) {
	raw := `<vid id="v10.1.1" onclick="bcv(10,1,1)"></vid> intro<hr><vid id="v10.1.2" onclick="bcv(10,1,2)"></vid><vid id="v10.1.3" onclick="bcv(10,1,3)"></vid> the note<hr><vid id="v10.1.4"></vid> later`
	got := commentarySectionsForVerse(raw, 10, 1, 2)
	if !strings.Contains(got, "the note") || strings.Contains(got, "later") || strings.Contains(got, "intro") {
		t.Fatalf("section = %s", got)
	}
}

func TestCommentaryKeepsTheFootnoteTheVerseCites(t *testing.T) {
	raw := `<vid id="v43.3.1"></vid> Pharisees <a href="#fn54" name="ft54"><sup>54</sup></a><hr><p><a href="#ft54" name="fn54"><sup>54</sup></a> etymology of the term</p><hr><vid id="v43.3.2"></vid> by night`
	got := commentarySectionsForVerse(raw, 43, 3, 1)
	if !strings.Contains(got, "Pharisees") || !strings.Contains(got, "etymology of the term") || strings.Contains(got, "by night") {
		t.Fatalf("footnote section = %s", got)
	}
	other := commentarySectionsForVerse(raw, 43, 3, 2)
	if strings.Contains(other, "etymology") || !strings.Contains(other, "by night") {
		t.Fatalf("verse 2 took verse 1's note: %s", other)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cCalvin.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 43, 3, 1, "eng")
	if !strings.Contains(live, "etymology of the term") || !strings.Contains(live, `href="#fn54"`) {
		t.Fatal("Calvin John 3:1 dropped footnote 54")
	}
}

func TestCommentarySectionsForVersesKeepsSharedNoteOnce(t *testing.T) {
	raw := `<vid id="v10.1.1"></vid> intro<hr><vid id="v10.1.2"></vid><vid id="v10.1.3"></vid> the note<hr><vid id="v10.1.4"></vid> later`
	got := commentarySectionsForVerses(raw, 10, 1, []int{2, 3})
	if strings.Count(got, "the note") != 1 || strings.Contains(got, "later") || strings.Contains(got, "intro") {
		t.Fatalf("section = %s", got)
	}
}

func TestGluedSeeCitationOpensTheVerse(t *testing.T) {
	got := prepareVerseCommentary("cAICTC.commentary", `植物為食（參1:30）。族譜（見10:5, 10:31）。简体（参1:30，见10:5）。意見1:2 stays.`, "tc", 1, 1)
	for _, want := range []string{`emitEvent('bcv', [1,1,30])`, `>1:30</ref>`, `emitEvent('bcv', [1,10,5])`, `emitEvent('bcv', [1,10,31])`, `（參`, `（見`, `（参`, `，见`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, `bcv', [1,1,2]`) {
		t.Fatalf("a word was linked: %s", got)
	}
	prose := prepareVerseCommentary("cAICTC.commentary", `緊接著在1:27。與2:7。到了3:3。如5:5。約壹1:7。尼希米1:11。列下25:1。与1:29。`, "tc", 1, 1)
	for _, want := range []string{
		`emitEvent('bcv', [1,1,27])`, `emitEvent('bcv', [1,2,7])`, `emitEvent('bcv', [1,3,3])`, `emitEvent('bcv', [1,5,5])`,
		`emitEvent('bcv', [62,1,7])`, `emitEvent('bcv', [16,1,11])`, `emitEvent('bcv', [12,25,1])`, `emitEvent('bcv', [1,1,29])`,
	} {
		if !strings.Contains(prose, want) {
			t.Fatalf("missing %s in %s", want, prose)
		}
	}
	if strings.Contains(prose, "在1:27") || strings.Contains(prose, "与1:29") {
		t.Fatalf("glued citation stayed plain: %s", prose)
	}
	more := prepareVerseCommentary("cAICTC.commentary", `對比17:11。及10:5。能暗示貪婪（腓立比1:21）。`, "tc", 1, 1)
	for _, want := range []string{`emitEvent('bcv', [1,17,11])`, `emitEvent('bcv', [1,10,5])`, `emitEvent('bcv', [50,1,21])`} {
		if !strings.Contains(more, want) {
			t.Fatalf("missing %s in %s", want, more)
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	path := home + "/biblemate/data/commentaries/cAICTC.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 1, 1, 29, "tc")
	if !strings.Contains(live, `emitEvent('bcv', [1,1,30])`) || strings.Contains(live, "參1:30") {
		t.Fatalf("live Genesis 1:29 see-citation: %.240s", live)
	}
	at := FetchCommentary(path, 1, 1, 26, "tc")
	if !strings.Contains(at, `emitEvent('bcv', [1,1,27])`) || strings.Contains(at, "在1:27") {
		t.Fatalf("live Genesis 1:26 at-citation: %.240s", at)
	}
	phil := FetchCommentary(path, 59, 4, 13, "tc")
	if !strings.Contains(phil, `emitEvent('bcv', [50,1,21])`) {
		t.Fatalf("live James 4:13 Philippians: %.240s", phil)
	}
}

func TestShuSuffixOpensItsOwnBook(t *testing.T) {
	got := repairImpossibleVerseLinks(`**腓立比<ref onclick="bcv(6,2,3,2,4)">書 2:3-4</ref>；（參<ref onclick="bcv(6,24,2)">書 24:2</ref>）；（參賽<ref onclick="bcv(6,35,5,35,6)">書 35:5</ref>）；（參拿鴻<ref onclick="bcv(6,1,3)">書 1:3</ref>）；（參米迦<ref onclick="bcv(6,5,2)">書 5:2</ref>）`)
	for _, want := range []string{`bcv(50,2,3,2,4)`, `bcv(6,24,2)`, `bcv(23,35,5,35,6)`, `bcv(34,1,3)`, `bcv(33,5,2)`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, `bcv(6,2,3`) || strings.Contains(got, `bcv(6,35,`) || strings.Contains(got, `bcv(6,1,3)`) || strings.Contains(got, `bcv(6,5,2)`) {
		t.Fatalf("book still opens Joshua: %s", got)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	path := home + "/biblemate/data/commentaries/cAICTC.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 1, 13, 9, "tc")
	if !strings.Contains(live, `emitEvent('bcv', [50,2,3`) || strings.Contains(live, `emitEvent('bcv', [6,2,3`) {
		t.Fatalf("live Genesis 13:9 Philippians: %.300s", live)
	}
	isa := FetchCommentary(path, 2, 4, 7, "tc")
	if !strings.Contains(isa, `emitEvent('bcv', [23,35,5`) {
		t.Fatalf("live Exodus 4:7 Isaiah: %.300s", isa)
	}
}

func TestHebrewsShortName(t *testing.T) {
	got := prepareVerseCommentary("cAICTC.commentary", `因信心而得應許（希 11:11）。被建立（參希10:24）。與希 12:2。再創 1:1。參 1林 7:7。1 王 7:2。1撒 14:49。`, "tc", 1, 18)
	for _, want := range []string{
		`emitEvent('bcv', [58,11,11])`, `emitEvent('bcv', [58,10,24])`, `emitEvent('bcv', [58,12,2])`,
		`emitEvent('bcv', [46,7,7])`, `emitEvent('bcv', [11,7,2])`, `emitEvent('bcv', [9,14,49])`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, wrong := range []string{`[1,11,11]`, `[1,10,24]`, `[1,12,2]`, `[1,7,7]`, `[1,7,2]`, `[1,14,49]`} {
		if strings.Contains(got, wrong) {
			t.Fatalf("opened Genesis %s in %s", wrong, got)
		}
	}
	if strings.Contains(linkAIBookTitles("再創 1:1。"), `>再創 1:1</ref>`) {
		t.Fatal("再創 was linked")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	path := home + "/biblemate/data/commentaries/cAICTC.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 1, 18, 12, "tc")
	if !strings.Contains(live, `emitEvent('bcv', [58,11,11])`) || strings.Contains(live, `emitEvent('bcv', [1,11,11])`) {
		t.Fatalf("live Genesis 18:12 Hebrews: %.300s", live)
	}
	peter := prepareVerseCommentary("cAICTC.commentary", `屬靈恩賜（參 1彼 4:10）。信仰的敗壞（參 1 林 15:33）。`, "tc", 47, 7)
	if !strings.Contains(peter, `emitEvent('bcv', [60,4,10])`) || !strings.Contains(peter, `emitEvent('bcv', [46,15,33])`) || strings.Contains(peter, `[47,4,10]`) {
		t.Fatalf("numbered books: %s", peter)
	}
	livePeter := FetchCommentary(path, 46, 12, 17, "tc")
	if !strings.Contains(livePeter, `emitEvent('bcv', [60,4,10])`) || strings.Contains(livePeter, `emitEvent('bcv', [46,4,10])`) {
		t.Fatalf("live 1 Corinthians 12:17: %.300s", livePeter)
	}
}

func TestNumberedKingsAndChronicles(t *testing.T) {
	got := prepareVerseCommentary("cAICTC.commentary", `（參 1列 18:12）。（參 2列王 25:9）。（參 1歷 2:16）。（1 历 23:16）。`, "tc", 24, 37)
	for _, want := range []string{`emitEvent('bcv', [11,18,12])`, `emitEvent('bcv', [12,25,9])`, `emitEvent('bcv', [13,2,16])`, `emitEvent('bcv', [13,23,16])`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, wrong := range []string{`[24,18,12]`, `[24,25,9]`, `[24,2,16]`, `[24,23,16]`} {
		if strings.Contains(got, wrong) {
			t.Fatalf("opened Jeremiah %s in %s", wrong, got)
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	path := home + "/biblemate/data/commentaries/cAICTC.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 12, 2, 17, "tc")
	if !strings.Contains(live, `emitEvent('bcv', [11,18,12])`) || strings.Contains(live, `emitEvent('bcv', [12,18,12])`) {
		t.Fatalf("live 2 Kings 2:17: %.300s", live)
	}
}

func TestBookStemWithoutShu(t *testing.T) {
	got := prepareVerseCommentary("cAICTC.commentary", `（參但以理 1:7）。（瑪拉基 3:1）。（羅馬8:26）。（雅各 1:25）。（士師 6:12）。`, "tc", 42, 8)
	for _, want := range []string{`emitEvent('bcv', [27,1,7])`, `emitEvent('bcv', [39,3,1])`, `emitEvent('bcv', [45,8,26])`, `emitEvent('bcv', [59,1,25])`, `emitEvent('bcv', [7,6,12])`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, wrong := range []string{`[42,1,7]`, `[42,3,1]`, `[42,8,26]`, `[42,1,25]`, `[42,6,12]`} {
		if strings.Contains(got, wrong) {
			t.Fatalf("opened Luke %s in %s", wrong, got)
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	path := home + "/biblemate/data/commentaries/cAICTC.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 1, 41, 45, "tc")
	if !strings.Contains(live, `emitEvent('bcv', [27,1,7])`) || strings.Contains(live, `emitEvent('bcv', [1,1,7])`) {
		t.Fatalf("live Genesis 41:45 Daniel: %.300s", live)
	}
}

func TestInstalledCommentaries(t *testing.T) {
	kept := applyAIVerseRe("約書亞記第十五章第29節", 6, 15, aiZhVerseRe, true)
	if strings.Contains(kept, "<ref") {
		t.Fatalf("chapter-and-verse was linked: %s", kept)
	}
	titled := linkAIBookTitles("見《列王記下》2:1和《創世記》1:1–2:3")
	if !strings.Contains(titled, `bcv(12,2,1)`) || !strings.Contains(titled, `>《列王記下》2:1</ref>`) || !strings.Contains(titled, `bcv(1,1,1)`) || !strings.Contains(titled, `>《創世記》1:1–2:3</ref>`) {
		t.Fatalf("book title link: %s", titled)
	}
	english := linkAIBookTitles("# Commentary - John 3:16\n# Commentary - 1Kgs 3:4\nPsalm\u202f68:18 and 1\u202fKgs\u202f11:4. in 1:1. Hebrew 1:1.")
	if !strings.Contains(english, `bcv(43,3,16)`) || !strings.Contains(english, `>John 3:16</ref>`) || !strings.Contains(english, `bcv(11,3,4)`) || !strings.Contains(english, `bcv(19,68,18)`) || !strings.Contains(english, `bcv(11,11,4)`) || strings.Contains(english, `>in 1:1</ref>`) || strings.Contains(english, `>Hebrew 1:1</ref>`) {
		t.Fatalf("plain English book: %s", english)
	}
	plain := linkAIBookTitles("見詩篇 19:1（創 1:28），約翰福音 1:1-3。再創 1:1。约 3:16。诗篇 19:1。參伯記 1:20。約翰 12:40。何西阿 13:14。彌迦 3:12。耶利米 31:31。出埃及 34:6。哈巴谷 2:4。歷下 32:25。歷上 26:1。约伯记 1:1。歷史上的故事。")
	note := LinkPlainBookTitles(`<p>見約翰 12:40。歷史上的故事。<ref onclick="bcv(43,3,16)">John 3:16</ref></p>`)
	if !strings.Contains(note, `bcv(43,12,40)`) || strings.Contains(note, `歷史上</ref>`) || strings.Count(note, `bcv(43,3,16)`) != 1 {
		t.Fatalf("note titles = %s", note)
	}
	short := linkAIBookTitles("列王记下 2:3。约壹 1:7。斯帖记 4:11。列上 22:17。列下 8:22。阿摩司 1:1。以斯帖 2:7。尼希米 1:11。哥前 11:23。哥后 9:7。以弗所 1:7。撒母耳上 30:24。徒行 16:24。阿摩司書 1:2。瑪太福音 25:35。智慧篇 13:1。默示錄 8:1。")
	if !strings.Contains(short, `bcv(12,2,3)`) || !strings.Contains(short, `bcv(62,1,7)`) || !strings.Contains(short, `bcv(17,4,11)`) || !strings.Contains(short, `bcv(11,22,17)`) || !strings.Contains(short, `bcv(12,8,22)`) || !strings.Contains(short, `bcv(30,1,1)`) || !strings.Contains(short, `bcv(17,2,7)`) || !strings.Contains(short, `bcv(16,1,11)`) || !strings.Contains(short, `bcv(46,11,23)`) || !strings.Contains(short, `bcv(47,9,7)`) || !strings.Contains(short, `bcv(49,1,7)`) || !strings.Contains(short, `bcv(9,30,24)`) || !strings.Contains(short, `bcv(44,16,24)`) || !strings.Contains(short, `>阿摩司書 1:2</ref>`) || !strings.Contains(short, `bcv(40,25,35)`) || !strings.Contains(short, `bcv(89,13,1)`) || !strings.Contains(short, `bcv(66,8,1)`) {
		t.Fatalf("short Chinese books = %s", short)
	}
	if !strings.Contains(plain, `bcv(19,19,1)`) || !strings.Contains(plain, `>詩篇 19:1</ref>`) || !strings.Contains(plain, `bcv(1,1,28)`) || !strings.Contains(plain, `bcv(43,1,1)`) || !strings.Contains(plain, `>約翰福音 1:1-3</ref>`) || !strings.Contains(plain, `bcv(43,3,16)`) || !strings.Contains(plain, `>约 3:16</ref>`) || !strings.Contains(plain, `>诗篇 19:1</ref>`) || strings.Contains(plain, `>再創 1:1</ref>`) || !strings.Contains(plain, `bcv(18,1,20)`) || !strings.Contains(plain, `bcv(43,12,40)`) || !strings.Contains(plain, `bcv(28,13,14)`) || !strings.Contains(plain, `bcv(33,3,12)`) || !strings.Contains(plain, `bcv(24,31,31)`) || !strings.Contains(plain, `bcv(2,34,6)`) || !strings.Contains(plain, `bcv(35,2,4)`) || !strings.Contains(plain, `bcv(14,32,25)`) || !strings.Contains(plain, `bcv(13,26,1)`) || !strings.Contains(plain, `>约伯记 1:1</ref>`) || strings.Contains(plain, `歷史上</ref>`) {
		t.Fatalf("plain Chinese book: %s", plain)
	}
	home, _ := os.UserHomeDir()
	barnes := home + "/biblemate/data/commentaries/cBarnes.commentary"
	aic := home + "/biblemate/data/commentaries/cAIC.commentary"
	if _, err := os.Stat(barnes); err != nil {
		t.Skip("commentaries not installed")
	}
	html := FetchCommentary(barnes, 10, 1, 2, "eng")
	if html == "" || !strings.Contains(html, `id="v10.1.2"`) || !strings.Contains(html, `emitEvent('bcv'`) {
		t.Fatalf("Barnes 2 Samuel 1:2 missing: %.180s", html)
	}
	if strings.Contains(html, `id="v10.1.4"`) && !strings.Contains(html, `id="v10.1.2"`) {
		t.Fatalf("wrong Barnes section: %.180s", html)
	}
	ex21 := FetchCommentary(aic, 2, 21, 27, "eng")
	if strings.Contains(ex21, "If you wish") || strings.Contains(ex21, "Would you like me to") || strings.TrimSpace(ex21) == "" {
		t.Fatalf("AIC Exodus 21:27 still ends with the offer: %.160s", ex21)
	}
	ai := FetchCommentary(aic, 43, 3, 16, "eng")
	if !strings.HasPrefix(strings.TrimSpace(ai), "# Commentary") {
		t.Fatalf("AIC did not stay markdown: %.120s", ai)
	}
	if !strings.Contains(ai, `Commentary - <ref onclick="emitEvent('bcv', [43,3,16]); return false;">John 3:16</ref>`) {
		t.Fatalf("AIC title was not linked: %.180s", ai)
	}
	psalm := FetchCommentary(aic, 12, 6, 19, "eng")
	if !strings.Contains(psalm, `emitEvent('bcv', [19,68,18])`) || !strings.Contains(psalm, "68:18") {
		t.Fatalf("AIC Psalm 68:18 was not linked: %.220s", psalm)
	}
	if strings.Contains(ai, "If you’d like") || strings.Contains(ai, "If you'd like") || strings.Contains(ai, "Certainly") || strings.Contains(ai, "Alright") {
		t.Fatalf("AIC offer was not removed: %.160s", ai)
	}
	if !strings.Contains(ai, "Literary Context") {
		t.Fatalf("AIC lost the commentary: %.160s", ai)
	}
	gen := FetchCommentary(aic, 1, 1, 4, "eng")
	if !strings.Contains(gen, `emitEvent('bcv', [1,1,3])`) || !strings.Contains(gen, ">v. 3</ref>") {
		t.Fatalf("AIC v. 3 was not linked: %.200s", gen)
	}
	intro := FetchCommentary(aic, 1, 1, 3, "eng")
	if !strings.Contains(intro, `emitEvent('bcv', [1,1,1])`) || !strings.Contains(intro, ">1:1</ref>") || !strings.Contains(intro, `emitEvent('bcv', [1,1,2])`) {
		t.Fatalf("AIC same-book 1:1 was not linked: %.220s", intro)
	}
	tc := home + "/biblemate/data/commentaries/cAICTC.commentary"
	if _, err := os.Stat(tc); err == nil {
		zh := FetchCommentary(tc, 43, 3, 16, "tc")
		if strings.Contains(zh, "以下是對") || strings.Contains(zh, "好的，") || !strings.Contains(zh, "經文上下文") {
			t.Fatalf("Chinese AIC offer was not removed: %.160s", zh)
		}
		zhGen := FetchCommentary(tc, 1, 1, 4, "tc")
		if !strings.Contains(zhGen, `emitEvent('bcv', [1,1,3])`) || !strings.Contains(zhGen, ">第3節</ref>") {
			t.Fatalf("Chinese AIC verse mark was not linked: %.200s", zhGen)
		}
		zhSpan := FetchCommentary(tc, 1, 2, 10, "tc")
		if !strings.Contains(zhSpan, `emitEvent('bcv', [1,2,11])`) || !strings.Contains(zhSpan, ">第11–14節</ref>") {
			t.Fatalf("Chinese AIC verse span was not linked: %.200s", zhSpan)
		}
		zhTitle := FetchCommentary(tc, 1, 1, 3, "tc")
		if !strings.Contains(zhTitle, `emitEvent('bcv', [1,1,3])`) || !strings.Contains(zhTitle, ">《創世記》1:3</ref>") {
			t.Fatalf("Chinese book title was not linked: %.200s", zhTitle)
		}
		if !strings.Contains(zhTitle, `emitEvent('bcv', [1,1,4])`) || !strings.Contains(zhTitle, ">1:4-5</ref>") || !strings.Contains(zhTitle, `emitEvent('bcv', [1,1,14])`) || !strings.Contains(zhTitle, ">1:14-18</ref>") {
			t.Fatalf("Chinese AIC verse range was not linked: %.220s", zhTitle)
		}
		num := FetchCommentary(tc, 4, 31, 20, "tc")
		if strings.Contains(num, "如果你需要") || strings.TrimSpace(num) == "" {
			t.Fatalf("Chinese Numbers 31:20 still ends with the offer: %.160s", num)
		}
		chr := FetchCommentary(tc, 14, 36, 1, "tc")
		if strings.Contains(chr, "如果您需要") || !strings.Contains(chr, "堅守信心") {
			t.Fatalf("Chinese 2 Chronicles 36:1 still ends with the offer: %.160s", chr)
		}
		psalm50 := FetchCommentary(tc, 19, 50, 6, "tc")
		if strings.Contains(psalm50, "如果你願意") || strings.Contains(psalm50, "💡") || strings.TrimSpace(psalm50) == "" {
			t.Fatalf("Chinese Psalm 50:6 still ends with the offer: %.160s", psalm50)
		}
		zhJohn := FetchCommentary(tc, 43, 3, 16, "tc")
		if !strings.Contains(zhJohn, `註釋 - <ref onclick="emitEvent('bcv', [43,3,16]); return false;">約 3:16</ref>`) {
			t.Fatalf("Chinese title was not linked: %.180s", zhJohn)
		}
		scPath := home + "/biblemate/data/commentaries/cAICSC.commentary"
		if _, err := os.Stat(scPath); err == nil {
			sc := FetchCommentary(scPath, 1, 1, 1, "sc")
			if !strings.Contains(sc, `注释 - <ref onclick="emitEvent('bcv', [1,1,1]); return false;">创 1:1</ref>`) {
				t.Fatalf("Simplified title was not linked: %.180s", sc)
			}
			scChr := FetchCommentary(scPath, 14, 36, 1, "sc")
			if strings.Contains(scChr, "如果您需要") || !strings.Contains(scChr, "坚守信心") {
				t.Fatalf("Simplified 2 Chronicles 36:1 still ends with the offer: %.160s", scChr)
			}
		}
	}
	if !strings.Contains(ai, "emitEvent('bcv'") {
		t.Fatal("AIC verse links were not rewritten")
	}
}

func TestManWordIsNotThePrayer(t *testing.T) {
	and := finishCommentaryLinks(`fallen <ref onclick="bcv(『Man』,1,2)">Man 1:2</ref> d, He`)
	if !strings.Contains(and, "fallen and, He") || strings.Contains(and, "『Man』") || strings.Contains(and, "emitEvent") {
		t.Fatalf("and: %s", and)
	}
	against := finishCommentaryLinks(`as <ref onclick="bcv(『Man』,1,1)">Man 1:1</ref> st, A`)
	if !strings.Contains(against, "as against, A") || strings.Contains(against, "『Man』") {
		t.Fatalf("against: %s", against)
	}
	man := finishCommentaryLinks(`the first <ref onclick="bcv(『Man』,1,2)">Man 1:2</ref>. as an <ref onclick="bcv(『Man』,1,12)">Man 1:12</ref>Delilah`)
	if !strings.Contains(man, "the first Man. as an Man Delilah") || strings.Contains(man, "[85,") {
		t.Fatalf("man: %s", man)
	}
	prayer := finishCommentaryLinks(`<i><ref onclick="bcv(『Man』,1,1)">Man 1:1-3</ref></i>`)
	if !strings.Contains(prayer, `emitEvent('bcv', [85,1,1])`) || !strings.Contains(prayer, ">Man 1:1-3</ref>") {
		t.Fatalf("prayer: %s", prayer)
	}
}

func TestBareVerseStaysInTheOpenBook(t *testing.T) {
	tim := finishCommentaryLinks(`<vid id="v47.11.1"></vid>see on <ref onclick="bcv(『Tim』,4,2)">4:2</ref> and <ref onclick="bcv(『Tim』,8,22)">(8:22)</ref>`)
	if !strings.Contains(tim, `emitEvent('bcv', [47,4,2])`) || !strings.Contains(tim, `emitEvent('bcv', [47,8,22])`) || strings.Contains(tim, "[54,") {
		t.Fatalf("timothy: %s", tim)
	}
	deut := finishCommentaryLinks(`<vid id="v56.2.1"></vid><ref onclick="bcv(『Dt』,26,18)">26:18</ref>`)
	if !strings.Contains(deut, `emitEvent('bcv', [5,26,18])`) || strings.Contains(deut, "[56,") {
		t.Fatalf("deuteronomy: %s", deut)
	}
	ezek := finishCommentaryLinks(`<vid id="v41.12.1"></vid><ref onclick="bcv(『Ez.』,44,15)">44:15</ref>`)
	if !strings.Contains(ezek, `emitEvent('bcv', [26,44,15])`) {
		t.Fatalf("ezekiel: %s", ezek)
	}
	john := finishCommentaryLinks(`<vid id="v45.1.1"></vid><ref onclick="bcv(『Jo.』,12,23)">23</ref>`)
	if !strings.Contains(john, `emitEvent('bcv', [43,12,23])`) || strings.Contains(john, "[45,12,23]") {
		t.Fatalf("john: %s", john)
	}
	baruch := finishCommentaryLinks(`<vid id="v40.6.1"></vid><ref onclick="bcv(『Bar』,6,7)">Bar 6:7</ref> <ref onclick="bcv(『Wis』,5,27)">Wis 5:27</ref>`)
	if strings.Contains(baruch, "[40,") || strings.Contains(baruch, "[1,") || strings.Contains(baruch, "[89,") || !strings.Contains(baruch, "Bar 6:7") || !strings.Contains(baruch, "Wis 5:27") {
		t.Fatalf("out of range: %s", baruch)
	}
}

func TestHebrewGlossItalicStopsBeforeTheExplanation(t *testing.T) {
	got := finishCommentaryLinks(`<i><heb>word</heb></i><i> is here the rod with which God smites Job. If God would only remove his pain.`)
	if !strings.Contains(got, "Job.</i>") || !strings.Contains(got, "</i> If God") {
		t.Fatalf("italic gloss: %s", got)
	}
	kept := finishCommentaryLinks(`<i><heb>word</heb></i><i>gloss</i> stays upright.`)
	if !strings.Contains(kept, "<i>gloss</i>") {
		t.Fatalf("short italic: %s", kept)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	path := home + "/biblemate/data/commentaries/cKD.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 18, 9, 34, "eng")
	explain := strings.Index(live, "If God would only remove")
	rod := strings.Index(live, "is here the rod")
	if explain < 0 || rod < 0 {
		return
	}
	if strings.LastIndex(live[:explain], "</i>") < rod {
		t.Fatal("Job 9 still keeps the explanation in italic")
	}
}

func TestJohnChapterRangeOpensEachChapter(t *testing.T) {
	got := linkCitationContinuations(parser.NewVerseParser("eng").ParseText("cf. Jn. 7–8–9 and Jn. 17. Jn. 24 stays."))
	for _, want := range []string{"bcv(43,7,1)", "bcv', [43,8,1]", "bcv', [43,9,1]", "bcv(43,17,1)"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "bcv(43,24") || strings.Contains(got, "[43,7,8]") {
		t.Fatalf("john range: %s", got)
	}
}

func TestHebrewItalicGlossStopsBeforeTheExplanation(t *testing.T) {
	got := finishCommentaryLinks(`<i><heb>word</heb></i><i> is here the rod with which God smites Job; comp. <ref onclick="bcv(18,13,21)">Job 13:21</ref>. If God would only remove his pain.`)
	if !strings.Contains(got, "comp.</i>") || !strings.Contains(got, "If God would only remove") || strings.Contains(got, "<i> If God") {
		t.Fatalf("italic gloss: %s", got)
	}
	kept := finishCommentaryLinks(`<i><heb>word</heb></i><i>short gloss</i> stays upright.`)
	if !strings.Contains(kept, "<i>short gloss</i>") {
		t.Fatalf("short italic: %s", kept)
	}
}

func TestHebrewGlossStopsBeforeTheExplanation(t *testing.T) {
	paren := finishCommentaryLinks(`<b><heb>word</heb></b><b>, a participle), if thou walkest. The reference stands.`)
	if !strings.Contains(paren, "participle)</b>") || !strings.Contains(paren, "</b>, if thou walkest") {
		t.Fatalf("paren: %s", paren)
	}
	quote := finishCommentaryLinks(`<b><heb>word</heb></b><b>: &#147;only according to the mouth of Jehovah,&#148; i.e., for no other reason.`)
	if !strings.Contains(quote, "”</b>") || !strings.Contains(quote, "</b> i.e.") {
		t.Fatalf("quote: %s", quote)
	}
	sentence := finishCommentaryLinks(`<b><heb>word</heb></b><b> are the Levites still remaining after the enumeration of the priests. We might certainly regard the expression as wider.`)
	if !strings.Contains(sentence, "priests.</b>") || !strings.Contains(sentence, "</b> We might") {
		t.Fatalf("sentence: %s", sentence)
	}
	kept := finishCommentaryLinks(`<b><heb>word</heb></b><b>man</b> stays upright after.`)
	if !strings.Contains(kept, "<b>man</b>") {
		t.Fatalf("short gloss: %s", kept)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	path := home + "/biblemate/data/commentaries/cKD.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 11, 6, 12, "eng")
	if !strings.Contains(live, "participle)</b>") || !strings.Contains(live, "if thou walkest") {
		t.Fatal("1 Kings 6 still keeps the explanation in bold")
	}
}

func TestEmptyHebrewMarkerDoesNotSwallowTheNote(t *testing.T) {
	got := finishCommentaryLinks(`cited as <heb><hu></heb>2), who in the first page of Matt. began inserting breathings.`)
	if strings.Contains(strings.ToLower(got), "<hu>") || !strings.Contains(got, "as 2), who in the first page") {
		t.Fatalf("empty marker: %s", got)
	}
	kept := finishCommentaryLinks(`the word <hu>שֵׁבֶט</hu> remains`)
	if !strings.Contains(kept, "<hu>שֵׁבֶט</hu>") {
		t.Fatalf("kept marker: %s", kept)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	path := home + "/biblemate/data/commentaries/cGCT.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	conn, err := OpenReadOnly(path)
	if err != nil {
		return
	}
	var scripture string
	if err := conn.QueryRow("SELECT Scripture FROM Commentary WHERE Book=? AND Chapter=? LIMIT 1", 42, 6).Scan(&scripture); err != nil || scripture == "" {
		return
	}
	live := finishCommentaryLinks(scripture)
	if strings.Contains(strings.ToLower(live), "<heb><hu></heb>") || !strings.Contains(live, "first page of Matt") {
		t.Fatal("Luke 6 still leaves the empty Hebrew marker open")
	}
}

func TestSiegeHeadingIsNotATransliteration(t *testing.T) {
	raw := `<p><lat><hr><vid id="v5.20.11"></vid> <p><lat>Instructions Concerning Sieges. - Deuteronomy 20. <i><lat>shoterim</span></i> stayed.`
	got := finishCommentaryLinks(raw)
	if strings.Contains(got, "<lat><hr") || strings.Contains(got, "<lat>Instructions") || !strings.Contains(got, "<hr>") || !strings.Contains(got, "Instructions Concerning Sieges.") || !strings.Contains(got, "<lat>shoterim") {
		t.Fatalf("siege heading: %s", got)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	path := home + "/biblemate/data/commentaries/cKD.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 5, 20, 10, "eng")
	if strings.Contains(live, "<lat>Instructions") || strings.Contains(live, "<lat><hr") || !strings.Contains(live, "Instructions Concerning Sieges.") {
		t.Fatal("Deuteronomy 20 still marks the siege heading as a transliteration")
	}
}

func TestLongTransliterationClosesBeforeTheNextSentence(t *testing.T) {
	phrase := "he&#772; charis tou Kuriou Ie&#772;sou Christou kai he&#772; agape&#772; tou theou kai he&#772; Koin&#233;o&#772;nia tou hagiou pneumatos meta panto&#772;n humo&#772;n"
	if len(phrase) <= 160 || len(phrase) > 180 {
		t.Fatalf("phrase length %d", len(phrase))
	}
	got := closeLanguageSpans(`<i><lat>` + phrase + `</span></i>). The blessing stands.`)
	if !strings.Contains(got, phrase+"</lat>") || strings.Contains(got, "</span>") || !strings.Contains(got, "The blessing stands.") {
		t.Fatalf("blessing: %s", got)
	}
	later := closeLanguageSpans(`<lat>` + strings.Repeat("word ", 40) + `</span> stays.`)
	if !strings.Contains(later, "</span>") || strings.Contains(later, "</lat>") {
		t.Fatalf("later span: %s", later)
	}
}

func TestCrossedGreekTagDoesNotSwallowTheNote(t *testing.T) {
	got := closeLanguageSpans(`<gu>,</grk> and <grk><gu>τοὺς</grk> to the people`)
	if strings.Contains(got, "<gu>") || !strings.Contains(got, "<grk>,</grk>") || !strings.Contains(got, "<grk>τοὺς</grk>") || !strings.Contains(got, "and") {
		t.Fatalf("crossed greek: %s", got)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	path := home + "/biblemate/data/commentaries/cEGNT.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 58, 10, 1, "eng")
	if strings.Contains(live, "<gu>") || !strings.Contains(live, "τοὺς") || !strings.Contains(live, "and") {
		t.Fatalf("hebrews 10 greek tag: gu=%v tous=%v", strings.Contains(live, "<gu>"), strings.Contains(live, "τοὺς"))
	}
}

func TestSplitBibleLinksOpenTheNamedBook(t *testing.T) {
	isa := finishCommentaryLinks(`<ref onclick="bcv(9,51,17)"><a href='bible://1Sa.51.1'>Isa 51</ref>:17</a>`)
	if !strings.Contains(isa, `emitEvent('bcv', [23,51,17])`) || !strings.Contains(isa, ">Isa 51:17</ref>") || strings.Contains(isa, "bible://") {
		t.Fatalf("isaiah: %s", isa)
	}
	echo := finishCommentaryLinks(`<ref onclick="bcv(9,21,4)"><a href='bible://1Sa.21.1'>Isa 21</ref>:4</a>"><ref onclick="bcv(9,21,1)"><a href='bible://1Sa.2.1'>Isa. 2</ref>1</a>:4</a>`)
	if strings.Count(echo, "emitEvent('bcv'") != 1 || !strings.Contains(echo, `emitEvent('bcv', [23,21,4])`) || strings.Contains(echo, "Isa. 2") {
		t.Fatalf("echo: %s", echo)
	}
	plainEcho := finishCommentaryLinks(`fulfilled of <ref onclick="bcv(9,1,3)"><a href='bible://1Sa.1.1'>Isa 1</ref>:3</a>"><ref onclick="bcv(9,1,1)">Isa. 1</ref>:3</a> (the Nativity)`)
	if strings.Count(plainEcho, "emitEvent('bcv'") != 1 || !strings.Contains(plainEcho, `emitEvent('bcv', [23,1,3])`) || strings.Contains(plainEcho, "Isa. 1") || strings.Contains(plainEcho, "bible://") {
		t.Fatalf("plain echo: %s", plainEcho)
	}
	repeated := finishCommentaryLinks(`<i> e.g.</i> <ref onclick="bcv(9,11,1)"><a href='bible://1Sa.11.1'>Isa 11</ref>:1</a>"><ref onclick="bcv(9,11,1)"><a href='bible://1Sa.1.1'>Isa. 1</ref>1</a>:1</a>, <ref onclick="bcv(9,60,3)"><a href='bible://1Sa.60.1'>Isa 60</ref>:3</a>">60:3</a>.`)
	if strings.Contains(repeated, "bible://") || strings.Contains(repeated, "60:3</a>") || !strings.Contains(repeated, `emitEvent('bcv', [23,11,1])`) || !strings.Contains(repeated, `emitEvent('bcv', [23,60,3])`) || !strings.Contains(repeated, ">Isa 60:3</ref>.") {
		t.Fatalf("repeated: %s", repeated)
	}
	acts := finishCommentaryLinks(`and <ref onclick="bcv(44,16,13)">Act 16:13</ref>">16:13: but comp.`)
	if strings.Contains(acts, `16:13</ref>">`) || !strings.Contains(acts, ">Act 16:13</ref>: but comp.") {
		t.Fatalf("acts tail: %s", acts)
	}
	glued := finishCommentaryLinks(`<ref onclick="bcv(52,5,2)">1 Th 5:2</ref>"><ref onclick="bcv(53,2,1)">2 Thes. 2:1-12</ref>.`)
	if strings.Contains(glued, `</ref>"><ref`) || !strings.Contains(glued, ">1 Th 5:2</ref><ref") || !strings.Contains(glued, ">2 Thes. 2:1-12</ref>.") {
		t.Fatalf("glued: %s", glued)
	}
	span := finishCommentaryLinks(`idols (<ref onclick="bcv(46,10,19)">1 Co 10:19-33</ref>">10:19-33). In that case`)
	if strings.Contains(span, `</ref>">`) || !strings.Contains(span, ">1 Co 10:19-33</ref>). In that case") {
		t.Fatalf("span: %s", span)
	}
	missing := finishCommentaryLinks(`<ref onclick="bcv(9,44,33)"><a href='bible://1Sa.44.1'>Isa 44</ref>:33</a></a>`)
	if strings.Contains(missing, "bible://") || strings.Contains(missing, "emitEvent") || strings.Contains(missing, "<ref") || !strings.Contains(missing, "Isa 44:33") {
		t.Fatalf("missing verse: %s", missing)
	}
	chapter := finishCommentaryLinks(`cites <ref onclick="bcv(9,53,1)"><a href='bible://1Sa.5.1'>Isa 5</ref>3</a>`)
	if !strings.Contains(chapter, `emitEvent('bcv', [23,53,1])`) || !strings.Contains(chapter, ">Isa 53</ref>") {
		t.Fatalf("chapter: %s", chapter)
	}
	isaVerse := finishCommentaryLinks(`<ref onclick="bcv(9,21,1)"><a href='bible://1Sa.2.1'>Isa. 2</ref>1</a>:4`)
	if !strings.Contains(isaVerse, `emitEvent('bcv', [23,21,4])`) || !strings.Contains(isaVerse, ">Isa. 21:4</ref>") || strings.Contains(isaVerse, "Isa. 2</") {
		t.Fatalf("isaiah 21:4: %s", isaVerse)
	}
	matthew := finishCommentaryLinks(`cf <ref onclick="bcv(40,11,5)">5</ref>:19 and <ref onclick="bcv(40,5,23)">23</ref>:16-22 and <ref onclick="bcv(45,11,9)">9</ref>:30-10:21`)
	if !strings.Contains(matthew, `emitEvent('bcv', [40,5,19])`) || !strings.Contains(matthew, ">5:19</ref>") || strings.Contains(matthew, "[40,11,5]") || !strings.Contains(matthew, `emitEvent('bcv', [40,23,16])`) || !strings.Contains(matthew, ">23:16-22</ref>") || !strings.Contains(matthew, `emitEvent('bcv', [45,9,30])`) || !strings.Contains(matthew, ">9:30-10:21</ref>") {
		t.Fatalf("matthew 5:19: %s", matthew)
	}
	enoch := finishCommentaryLinks(`Baruch <ref onclick="bcv(42,8,6)">6</ref>:5`)
	if strings.Contains(enoch, "[42,6,5]") || !strings.Contains(enoch, "[42,8,6]") {
		t.Fatalf("baruch: %s", enoch)
	}
	inherited := finishCommentaryLinks(`<ref onclick="bcv(41,4,1)">Mk 4:1</ref> comes to <ref onclick="bcv(40,8,4)">4</ref>:35 and <ref onclick="bcv(1,25,24)">Gen. 25:24</ref>; comp <ref onclick="bcv(42,1,29)">29</ref>:21`)
	if !strings.Contains(inherited, `emitEvent('bcv', [41,4,35])`) || !strings.Contains(inherited, ">4:35</ref>") || strings.Contains(inherited, ">4</ref>:35") || !strings.Contains(inherited, `emitEvent('bcv', [1,29,21])`) || !strings.Contains(inherited, ">29:21</ref>") {
		t.Fatalf("inherited book: %s", inherited)
	}
	digits := finishCommentaryLinks(`<ref onclick="bcv(14,5,12)">2Ch 5:12</ref>; <ref onclick="bcv(14,35,1)">2Ch 35:1</ref>:5. <ref onclick="bcv(43,5,44)">Joh 5:44</ref>; <ref onclick="bcv(43,12,4)">Joh 12:4</ref>:3)`)
	if !strings.Contains(digits, `emitEvent('bcv', [14,35,15])`) || !strings.Contains(digits, ">2Ch 35:15</ref>") || strings.Contains(digits, "35:1</ref>") || !strings.Contains(digits, `emitEvent('bcv', [43,12,43])`) || !strings.Contains(digits, ">Joh 12:43</ref>") {
		t.Fatalf("split digits: %s", digits)
	}
	keptDigits := finishCommentaryLinks(`<ref onclick="bcv(24,2,20)">Jer 2:20</ref>, <ref onclick="bcv(24,2,3)">2:3</ref>:1, <ref onclick="bcv(24,2,6)">2:6</ref>`)
	if strings.Contains(keptDigits, "[24,2,31]") || !strings.Contains(keptDigits, ">2:3</ref>:1") {
		t.Fatalf("jeremiah chapter stayed a verse: %s", keptDigits)
	}
	pair := finishCommentaryLinks(`of Sodom <ref onclick="bcv(1,18,20)">Gen 18:20</ref>:21 and <ref onclick="bcv(23,1,2)">Isa 1:2</ref>:3`)
	if !strings.Contains(pair, ">Gen 18:20-21</ref>") || !strings.Contains(pair, `emitEvent('bcv', [1,18,20])`) || strings.Contains(pair, "Gen 18:20</ref>") || !strings.Contains(pair, ">Isa 1:2-3</ref>") || !strings.Contains(pair, `emitEvent('bcv', [23,1,2])`) {
		t.Fatalf("adjacent range: %s", pair)
	}
	enochVerse := finishCommentaryLinks(`<ref onclick="bcv(18,25,5)">Job 25:5</ref> See also Enoch <ref onclick="bcv(59,1,41)">41</ref>:8`)
	if strings.Contains(enochVerse, "[18,41,8]") || strings.Contains(enochVerse, "[59,1,41]") || !strings.Contains(enochVerse, "Enoch 41:8") {
		t.Fatalf("enoch stayed a bible verse: %s", enochVerse)
	}
	chapterTail := finishCommentaryLinks(`see <ref onclick="bcv(40,9,1)">ch. 9</ref>:36 and <ref onclick="bcv(42,18,1)">chap. 18</ref>:34`)
	if !strings.Contains(chapterTail, `emitEvent('bcv', [40,9,36])`) || !strings.Contains(chapterTail, ">ch. 9:36</ref>") || !strings.Contains(chapterTail, `emitEvent('bcv', [42,18,34])`) || strings.Contains(chapterTail, ">ch. 9</ref>") {
		t.Fatalf("chapter tail: %s", chapterTail)
	}
	missingChapter := finishCommentaryLinks(`<ref onclick="bcv(43,25,1)">ch. 25</ref>:6`)
	if strings.Contains(missingChapter, "[43,25") || strings.Contains(missingChapter, "bcv(43,25") || !strings.Contains(missingChapter, "ch. 25:6") {
		t.Fatalf("missing chapter: %s", missingChapter)
	}
	crossChapter := finishCommentaryLinks(`<ref onclick="bcv(41,2,23)">Mk 2:23-3</ref>:6`)
	if !strings.Contains(crossChapter, `emitEvent('bcv', [41,2,23])`) || !strings.Contains(crossChapter, ">Mk 2:23-3:6</ref>") || strings.Contains(crossChapter, "Mk 2:23-3</ref>") {
		t.Fatalf("cross chapter: %s", crossChapter)
	}
	openSpan := finishCommentaryLinks(`<ref onclick="bcv(41,11,1)">Mk 11-16</ref>:8 and <ref onclick="bcv(58,9,23)">23-10</ref>:22`)
	if !strings.Contains(openSpan, `emitEvent('bcv', [41,11,1])`) || !strings.Contains(openSpan, ">Mk 11-16:8</ref>") || strings.Contains(openSpan, "Mk 11-16</ref>") || !strings.Contains(openSpan, `emitEvent('bcv', [58,9,23])`) || !strings.Contains(openSpan, ">23-10:22</ref>") {
		t.Fatalf("open span: %s", openSpan)
	}
	plainRange := finishCommentaryLinks(`<ref onclick="bcv(40,8,1)">8:1-9</ref>:34 <ref onclick="bcv(43,7,53)">7:53-8</ref>:11`)
	if !strings.Contains(plainRange, `emitEvent('bcv', [40,8,1])`) || !strings.Contains(plainRange, ">8:1-9:34</ref>") || strings.Contains(plainRange, "8:1-9</ref>") || !strings.Contains(plainRange, `emitEvent('bcv', [43,7,53])`) || !strings.Contains(plainRange, ">7:53-8:11</ref>") {
		t.Fatalf("plain range: %s", plainRange)
	}
	john := finishCommentaryLinks(`1 <ref onclick="bcv(43,2,1)"><a href='bible://Joh.2.1'>John 2:1</ref>2</a>`)
	if !strings.Contains(john, `emitEvent('bcv', [62,2,12])`) || !strings.Contains(john, ">1 John 2:12</ref>") {
		t.Fatalf("john: %s", john)
	}
	zech := finishCommentaryLinks(`<ref onclick="bcv(38,13,1)">Zech <a href='bible://Mar.1.13'>13</ref>:1</a>`)
	if !strings.Contains(zech, `emitEvent('bcv', [38,13,1])`) || !strings.Contains(zech, ">Zech 13:1</ref>") || strings.Contains(zech, "bible://") {
		t.Fatalf("zechariah: %s", zech)
	}
	zechRange := finishCommentaryLinks(`<ref onclick="bcv(38,12,10)">Zech <a href='bible://Luk.23.12'>12</ref>:10-14</a>`)
	if !strings.Contains(zechRange, `emitEvent('bcv', [38,12,10])`) || !strings.Contains(zechRange, ">Zech 12:10-14</ref>") || strings.Contains(zechRange, "bible://") {
		t.Fatalf("zechariah range: %s", zechRange)
	}
	splitVerse := finishCommentaryLinks(`<ref onclick="bcv(9,51,17)"><a href='bible://1Sa.51.1'>Isa 51</ref>:17</a>"><ref onclick="bcv(9,51,1)"><a href='bible://1Sa.51.1'>Isa. 51</ref>:1</a>7</a>`)
	if strings.Count(splitVerse, "emitEvent('bcv'") != 1 || !strings.Contains(splitVerse, `emitEvent('bcv', [23,51,17])`) || strings.Contains(splitVerse, "Isa. 51") || strings.Contains(splitVerse, "bible://") {
		t.Fatalf("split verse echo: %s", splitVerse)
	}
	joined := finishCommentaryLinks(`<ref onclick="bcv(9,51,1)"><a href='bible://1Sa.51.1'>Isa. 51</ref>:1</a>7</a>`)
	if !strings.Contains(joined, `emitEvent('bcv', [23,51,17])`) || !strings.Contains(joined, `>Isa. 51:17</ref>`) || strings.Contains(joined, "[23,51,1]") || strings.Contains(joined, "7</a>") {
		t.Fatalf("joined verse: %s", joined)
	}
	isaRange := finishCommentaryLinks(`<ref onclick="bcv(9,35,1)"><a href='bible://1Sa.35.1'>Isa 35</ref>:1-7</a>"><ref onclick="bcv(9,35,1)"><a href='bible://1Sa.35.1'>Isa. 35</ref>:1</a>-7</a>`)
	if strings.Count(isaRange, "emitEvent('bcv'") != 1 || !strings.Contains(isaRange, `emitEvent('bcv', [23,35,1])`) || !strings.Contains(isaRange, ">Isa 35:1-7</ref>") {
		t.Fatalf("isaiah range: %s", isaRange)
	}
	isaSpan := finishCommentaryLinks(`<ref onclick="bcv(9,40,1)"><a href='bible://1Sa.40.1'>Isa 40-6</ref>6</a>:"><ref onclick="bcv(9,40,1)"><a href='bible://1Sa.40.1'>Isa. 40</ref>-6</a>6</a>`)
	if strings.Count(isaSpan, "emitEvent('bcv'") != 1 || !strings.Contains(isaSpan, `emitEvent('bcv', [23,40,1])`) || !strings.Contains(isaSpan, ">Isa 40-66</ref>") {
		t.Fatalf("isaiah span: %s", isaSpan)
	}
	wrapped := finishCommentaryLinks(`<ref onclick="bcv(60,1,1)">1</ref> <ref onclick="bcv(43,3,1)"><a href='bible://Joh.3.1'>John 3</ref>:2</a>`)
	if !strings.Contains(wrapped, `emitEvent('bcv', [62,3,2])`) || !strings.Contains(wrapped, ">1 John 3:2</ref>") || strings.Contains(wrapped, "bible://") {
		t.Fatalf("wrapped john: %s", wrapped)
	}
	wrappedVerse := finishCommentaryLinks(`<ref onclick="bcv(47,5,1)">1</ref> <ref onclick="bcv(43,2,2)"><a href='bible://Joh.2.2'>John 2:2</ref>9</a>`)
	if !strings.Contains(wrappedVerse, `emitEvent('bcv', [62,2,29])`) || !strings.Contains(wrappedVerse, ">1 John 2:29</ref>") {
		t.Fatalf("wrapped john verse: %s", wrappedVerse)
	}
	psalm := finishCommentaryLinks(`<a href=.bible://Psa.89.14'>89:14</a>`)
	if !strings.Contains(psalm, `emitEvent('bcv', [19,89,14])`) || !strings.Contains(psalm, ">89:14</ref>") || strings.Contains(psalm, "bible://") {
		t.Fatalf("psalm: %s", psalm)
	}
	hebrew := finishCommentaryLinks(`<ref onclick="bcv(43,10,18)">10:18, and especially <a href='bible://Heb.1.2'>Heb. 1:2</ref>`)
	if !strings.Contains(hebrew, `emitEvent('bcv', [43,10,18])`) || !strings.Contains(hebrew, ">10:18</ref>") || !strings.Contains(hebrew, `emitEvent('bcv', [58,1,2])`) || !strings.Contains(hebrew, ">Heb. 1:2</ref>") || strings.Contains(hebrew, "bible://") {
		t.Fatalf("hebrews: %s", hebrew)
	}
	philemon := finishCommentaryLinks(`<ref onclick="bcv(57,13,1)">Philemon <a href='bible://Col.1.13'>13</ref></a>`)
	if !strings.Contains(philemon, `emitEvent('bcv', [57,1,13])`) || !strings.Contains(philemon, ">Philemon 13</ref>") {
		t.Fatalf("philemon: %s", philemon)
	}
	sirach := finishCommentaryLinks(`<ref onclick="bcv(『Sir』,7,15)">Sir 7:15</ref> <ref onclick="bcv(『1Ma』,4,28)">1Ma 4:28</ref> <ref onclick="bcv(『Wis』,7,7)">Wis 7:7</ref> <ref onclick="bcv(『Dt』,24,1)">Dt 24:1-4</ref> <ref onclick="bcv(『Jo.』,4,22)">Jo. 4:22</ref> <ref onclick="bcv(『Ez.』,48,1)">Ez. 48:1</ref> <ref onclick="bcv(『The』,1,1)">The 1:1</ref> <ref onclick="bcv(『3Ma』,5,1)">3Ma 5:1</ref> <ref onclick="bcv(『4Ma』,16,2)">4Ma 16:2</ref> <ref onclick="bcv(『Bar』,6,43)">Bar 6:43</ref>`)
	if !strings.Contains(sirach, `emitEvent('bcv', [87,7,15])`) || !strings.Contains(sirach, `emitEvent('bcv', [81,4,28])`) || !strings.Contains(sirach, `emitEvent('bcv', [89,7,7])`) || !strings.Contains(sirach, `emitEvent('bcv', [5,24,1])`) || !strings.Contains(sirach, `emitEvent('bcv', [43,4,22])`) || !strings.Contains(sirach, `emitEvent('bcv', [26,48,1])`) || !strings.Contains(sirach, "The 1:1") || strings.Contains(sirach, "『The』") || !strings.Contains(sirach, `emitEvent('bcv', [83,5,1])`) || !strings.Contains(sirach, `emitEvent('bcv', [84,16,2])`) || !strings.Contains(sirach, "Bar 6:43") || strings.Contains(sirach, "『Bar』") {
		t.Fatalf("bracket books: %s", sirach)
	}
	sameBook := finishCommentaryLinks(`<vid id="v46.1.1"></vid><ref onclick="bcv(『Int』,6,1)">(6:1-11)</ref> <ref onclick="bcv(『Int』,21,15)">(21:15)</ref> at the end of 2 Cor. <ref onclick="bcv(『The』,13,14)">(13:14)</ref> once in Philippians <ref onclick="bcv(『The』,2,10)">(2:10)</ref>`)
	if !strings.Contains(sameBook, `emitEvent('bcv', [46,6,1])`) || !strings.Contains(sameBook, "(21:15)") || strings.Contains(sameBook, "『Int』") || strings.Contains(sameBook, "[46,21,15]") || !strings.Contains(sameBook, `emitEvent('bcv', [47,13,14])`) || !strings.Contains(sameBook, `emitEvent('bcv', [50,2,10])`) || strings.Contains(sameBook, "[46,2,10]") {
		t.Fatalf("same book: %s", sameBook)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cICCNT.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 43, 1, 0, "eng")
	if !strings.Contains(live, `emitEvent('bcv', [23,51,17])`) || strings.Contains(live, "bible://") || strings.Contains(live, "51:1</ref>7") || !strings.Contains(live, `emitEvent('bcv', [43,15,27])`) || strings.Contains(live, ">15</ref>:27") {
		t.Fatal("ICCNT John 1 still opens Isaiah as 1 Samuel")
	}
	matthewFifteen := FetchCommentary(path, 40, 15, 0, "eng")
	if !strings.Contains(matthewFifteen, ">Mk 11-16:8</ref>") || strings.Contains(matthewFifteen, "Mk 11-16</ref>") {
		t.Fatal("ICCNT Mark 11-16:8 stayed split")
	}
	romansThree := FetchCommentary(path, 45, 3, 0, "eng")
	if !strings.Contains(romansThree, ">23-10:22</ref>") || strings.Contains(romansThree, ">23-10</ref>") {
		t.Fatal("ICCNT Hebrews 9:23-10:22 stayed split")
	}
	matthewFive := FetchCommentary(path, 40, 5, 0, "eng")
	if !strings.Contains(matthewFive, ">23:16-22</ref>") || strings.Contains(matthewFive, ">23</ref>:16") {
		t.Fatal("ICCNT Matthew 23:16-22 stayed split")
	}
	romansEleven := FetchCommentary(path, 45, 11, 0, "eng")
	if !strings.Contains(romansEleven, ">9:30-10:21</ref>") || strings.Contains(romansEleven, ">9</ref>:30") {
		t.Fatal("ICCNT Romans 9:30-10:21 stayed split")
	}
	matthewIntro := FetchCommentary(path, 40, 1, 0, "eng")
	if !strings.Contains(matthewIntro, ">Mk 2:23-3:6</ref>") || strings.Contains(matthewIntro, "Mk 2:23-3</ref>") {
		t.Fatal("ICCNT Mark 2:23-3:6 stayed split")
	}
	matthewNine := FetchCommentary(path, 40, 9, 0, "eng")
	if !strings.Contains(matthewNine, ">8:1-9:34</ref>") || strings.Contains(matthewNine, "8:1-9</ref>") {
		t.Fatal("ICCNT Matthew 8:1-9:34 stayed split")
	}
	johnEight := FetchCommentary(path, 43, 8, 0, "eng")
	if !strings.Contains(johnEight, ">7:53-8:11</ref>") || strings.Contains(johnEight, "7:53-8</ref>") {
		t.Fatal("ICCNT John 7:53-8:11 stayed split")
	}
	matthewEight := FetchCommentary(path, 40, 8, 0, "eng")
	if !strings.Contains(matthewEight, `emitEvent('bcv', [41,4,35])`) || strings.Contains(matthewEight, ">4</ref>:35") {
		t.Fatal("ICCNT 4:35 stayed Matthew 8:4")
	}
	lukeOne := FetchCommentary(path, 42, 1, 0, "eng")
	if !strings.Contains(lukeOne, `emitEvent('bcv', [1,29,21])`) || strings.Contains(lukeOne, ">29</ref>:21") {
		t.Fatal("ICCNT Genesis 29:21 stayed Luke")
	}
	barnes := home + "/biblemate/data/commentaries/cBarnes.commentary"
	if _, err := os.Stat(barnes); err == nil {
		jonah := FetchCommentary(barnes, 32, 1, 0, "eng")
		if !strings.Contains(jonah, ">Gen 18:20-21</ref>") || strings.Contains(jonah, "Gen 18:20</ref>:21") {
			t.Fatal("Barnes Genesis 18:20-21 stayed split")
		}
		psalm := FetchCommentary(barnes, 19, 42, 0, "eng")
		if !strings.Contains(psalm, ">2Ch 35:15</ref>") || strings.Contains(psalm, "2Ch 35:1</ref>") {
			t.Fatal("Barnes 2 Chronicles 35:15 stayed split")
		}
	}
	pulpit := home + "/biblemate/data/commentaries/cPulpit.commentary"
	if _, err := os.Stat(pulpit); err == nil {
		exodus := FetchCommentary(pulpit, 2, 23, 0, "eng")
		if !strings.Contains(exodus, ">Joh 12:43</ref>") || strings.Contains(exodus, "Joh 12:4</ref>") {
			t.Fatal("Pulpit John 12:43 stayed split")
		}
	}
	greek := home + "/biblemate/data/commentaries/cGCT.commentary"
	if _, err := os.Stat(greek); err == nil {
		greekMatthew := FetchCommentary(greek, 40, 10, 0, "eng")
		if !strings.Contains(greekMatthew, `emitEvent('bcv', [40,9,36])`) || !strings.Contains(greekMatthew, ">ch. 9:36</ref>") || strings.Contains(greekMatthew, ">ch. 9</ref>:36") {
			t.Fatal("GCT Matthew 10 still opens ch. 9 at verse 1")
		}
	}
	mark := FetchCommentary(path, 42, 23, 0, "eng")
	if !strings.Contains(mark, `emitEvent('bcv', [38,12,10])`) || !strings.Contains(mark, ">Zech 12:10-14</ref>") {
		t.Fatal("ICCNT Zechariah 12:10-14 stayed split")
	}
	corinthians := FetchCommentary(path, 46, 2, 0, "eng")
	if !strings.Contains(corinthians, `emitEvent('bcv', [62,2,29])`) || strings.Contains(corinthians, "bible://Joh") {
		t.Fatal("ICCNT 1 John 2:29 stayed stored as John")
	}
	philippians := FetchCommentary(path, 50, 2, 0, "eng")
	if !strings.Contains(philippians, `emitEvent('bcv', [58,1,2])`) || !strings.Contains(philippians, ">Heb. 1:2</ref>") {
		t.Fatal("ICCNT Hebrews 1:2 stayed inside the John citation")
	}
	romans := FetchCommentary(path, 45, 1, 0, "eng")
	if !strings.Contains(romans, `bcv(66,14,6)`) && !strings.Contains(romans, `[66,14,6]`) {
		t.Fatal("ICCNT Apoc. 14:6 did not open Revelation")
	}
	henry := home + "/biblemate/data/commentaries/cHenry.commentary"
	if _, err := os.Stat(henry); err == nil {
		john := FetchCommentary(henry, 43, 6, 0, "eng")
		if !strings.Contains(john, "89,16,20") {
			t.Fatal("Henry Wisd. 16:20 did not open Wisdom")
		}
	}
	benson := FetchCommentary(home+"/biblemate/data/commentaries/cBenson.commentary", 11, 3, 0, "eng")
	if !strings.Contains(benson, `emitEvent('bcv', [89,7,7])`) || strings.Contains(benson, "『Wis』") {
		t.Fatal("Benson Wisdom 7:7 stayed abbreviated")
	}
}

func TestIllustratorRangeKeepsSharedNoteOnce(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cBI.commentary"
	if _, err := os.Stat(path); err != nil {
		t.Skip("Biblical Illustrator is not installed")
	}
	one := FetchCommentary(path, 43, 3, 1, "eng")
	two := FetchCommentary(path, 43, 3, 2, "eng")
	span := FetchCommentarySpan(path, 43, 3, []int{1, 2}, "eng")
	if one == "" || two == "" || span == "" {
		t.Fatal("John 3 commentary was empty")
	}
	if len(span) >= len(one)+len(two)-500 {
		t.Fatalf("shared note was repeated: span %d, verse 1 %d, verse 2 %d", len(span), len(one), len(two))
	}
}

func TestChapterListOpensChapters(t *testing.T) {
	p := parser.NewVerseParser("eng")
	got := linkCitationContinuations(p.ParseText("Gen 1, 3, 4 and Isa 36 and 37. Isaiah 1:17, 18. Rev 20 and 21. Psalms 2, 45. Isaiah 40-66. See Gen. 20, 16. Psalms 18 and 2 Samuel 22. Romans 5 and 1 Corinthians 15. Rev. 14, 16, 19."))
	for _, want := range []string{
		`bcv(1,1,1)`, `bcv', [1,3,1]`, `bcv', [1,4,1]`,
		`bcv(23,36,1)`, `bcv', [23,37,1]`,
		`bcv(23,1,17)`, `bcv', [23,1,18]`,
		`bcv(66,20,1)`, `bcv', [66,21,1]`,
		`bcv', [19,45,1]`, `bcv', [23,66,1]`,
		`bcv', [1,20,16]`, `2 Samuel`, `1 Corinthians`,
		`bcv', [66,16,1]`, `bcv', [66,19,1]`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, bad := range []string{"[1,1,3]", "[1,1,4]", "[66,20,21]", "[1,16,1]", "[19,2,1]", "[45,1,1]", "[66,14,16]"} {
		if strings.Contains(got, bad) {
			t.Fatalf("opened %s in %s", bad, got)
		}
	}
}

func TestDoubledSuperscriptClosesTheTransliteration(t *testing.T) {
	got := finishCommentaryLinks(`<i><lat>y<sup>e</sup>hova&#770;h<//sup></i> is used. <lat>Sh<sup>e</sup>owl<//sup>.</p> From <i>Analysis</i><//i></b>`)
	if strings.Contains(got, "<//") || !strings.Contains(got, `<lat>y<sup>e</sup>hova&#770;h</lat></i> is used.`) || !strings.Contains(got, `<lat>Sh<sup>e</sup>owl</lat>.</p>`) || !strings.Contains(got, `</i></i>`) {
		t.Fatalf("barnes = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cBarnes.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	conn, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	var scripture string
	if err := conn.QueryRow("SELECT Scripture FROM Commentary WHERE Scripture LIKE '%<//sup>%' LIMIT 1").Scan(&scripture); err != nil {
		t.Fatal(err)
	}
	live := prepareVerseCommentary(path, scripture, "eng", 12, 18)
	if strings.Contains(live, "<//") || !strings.Contains(live, "</lat>") {
		t.Fatalf("live Barnes = %.240s", live)
	}
}

func TestWindowsQuotesBecomeQuotationMarks(t *testing.T) {
	got := finishCommentaryLinks(`He said &#147;Come&#148; and it&#146;s done&#151;now&#133; &#134; SYROPH&#140;NICIAN Hor&#156;`)
	koine := repairWindowsPunctuation(`a common <i>Koin&#233;[28928]&#154;</i> idiom <heb>&#1505;&#154;</heb>`)
	if strings.Contains(koine, "]&#154;") || !strings.Contains(koine, "Koin&#233;[28928]</i>") || !strings.Contains(koine, "&#1505;&#154;") {
		t.Fatalf("koine = %s", koine)
	}
	if strings.Contains(got, "&#") || !strings.Contains(got, "\u201cCome\u201d") || !strings.Contains(got, "it\u2019s") || !strings.Contains(got, "\u2014") || !strings.Contains(got, "\u2026") || !strings.Contains(got, "†") || !strings.Contains(got, "SYROPHŒNICIAN") || !strings.Contains(got, "Horœ") {
		t.Fatalf("quotes = %s", got)
	}
	raw := finishCommentaryLinks("a\u0093b\u0085c\u0086d")
	if strings.Contains(raw, "\u0093") || !strings.Contains(raw, "\u201c") || !strings.Contains(raw, "\u2026") || !strings.Contains(raw, "†") {
		t.Fatalf("raw = %q", raw)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cBarnes.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	conn, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	var html string
	if err := conn.QueryRow(`SELECT substr(Scripture, max(instr(Scripture, '&#147;') - 10, 1), 80) FROM Commentary WHERE Scripture LIKE '%&#147;%' LIMIT 1`).Scan(&html); err != nil {
		t.Fatal(err)
	}
	out := finishCommentaryLinks(html)
	if strings.Contains(out, "&#147;") || !strings.Contains(out, "\u201c") {
		t.Fatalf("Barnes quotation = %s", out)
	}
}

func TestRobertsonDiaeresisShows(t *testing.T) {
	got := finishCommentaryLinks(`Earthly (<i><lat>cho&#139;kos</span></i>) (<i><lat>no&#139;</span></i>) <i><lat>pro&#772;&#139;s</span></i> <heb>&#1505;</heb>`)
	if strings.Contains(got, "&#139;") || !strings.Contains(got, "cho\u00efkos") || !strings.Contains(got, "no\u00ef") || !strings.Contains(got, "pro&#772;\u00efs") || !strings.Contains(got, "&#1505;") {
		t.Fatalf("diaeresis = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cRob.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	conn, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	var html string
	if err := conn.QueryRow(`SELECT Scripture FROM Commentary WHERE Book=46 AND Chapter=15`).Scan(&html); err != nil {
		t.Fatal(err)
	}
	live := finishCommentaryLinks(html)
	if strings.Contains(live, "&#139;") || !strings.Contains(live, "cho\u00efkos") || !strings.Contains(live, "cho\u00efkoi") {
		t.Fatal("1 Corinthians 15 still hides the diaeresis in choïkos")
	}
}

func TestStoredLettersBesideControlsShow(t *testing.T) {
	got := finishCommentaryLinks(`never again &#162;o falter. magi&#162; power. that i&#162; is. not t&#162; destroy. progress b&#162; the same. price &#162;5. La&#137;rt. a&#137;nis Mino&#137;. aganât¢ <heb>&#154;</heb>`)
	if strings.Contains(got, "&#162;o") || strings.Contains(got, "magi&#162;") || strings.Contains(got, "i&#162;") || strings.Contains(got, "t&#162;") || strings.Contains(got, "b&#162;") || strings.Contains(got, "&#137;") || !strings.Contains(got, "again to falter") || !strings.Contains(got, "magic power") || !strings.Contains(got, "that it is") || !strings.Contains(got, "not to destroy") || !strings.Contains(got, "progress be the same") || !strings.Contains(got, "&#162;5") || !strings.Contains(got, "La\u00ebrt.") || !strings.Contains(got, "a\u00ebnis") || !strings.Contains(got, "Mino\u00eb.") || !strings.Contains(got, "aganât¢") || !strings.Contains(got, "&#154;") {
		t.Fatalf("letters = %s", got)
	}
	home, _ := os.UserHomeDir()
	bi := home + "/biblemate/data/commentaries/cBI.commentary"
	if _, err := os.Stat(bi); err == nil {
		conn, err := OpenReadOnly(bi)
		if err != nil {
			t.Fatal(err)
		}
		var html string
		if err := conn.QueryRow(`SELECT Scripture FROM Commentary WHERE Book=12 AND Chapter=4`).Scan(&html); err != nil {
			t.Fatal(err)
		}
		live := finishCommentaryLinks(html)
		if strings.Contains(live, "&#162;") || !strings.Contains(live, "again to falter") {
			t.Fatal("Biblical Illustrator 2 Kings 4 still hides the letter t")
		}
	}
	gill := home + "/biblemate/data/commentaries/cGill.commentary"
	if _, err := os.Stat(gill); err != nil {
		return
	}
	conn, err := OpenReadOnly(gill)
	if err != nil {
		t.Fatal(err)
	}
	var html string
	if err := conn.QueryRow(`SELECT Scripture FROM Commentary WHERE Book=8 AND Chapter=1`).Scan(&html); err != nil {
		t.Fatal(err)
	}
	live := finishCommentaryLinks(html)
	if strings.Contains(live, "&#137;") || !strings.Contains(live, "La\u00ebrt.") {
		t.Fatal("Gill Ruth 1 still hides the diaeresis in Laërt.")
	}
}

func TestBibleAttributeOpensThePrintedBook(t *testing.T) {
	sir := finishCommentaryLinks(`his works marvellous” (<a bible='280 48:13-14'>Sir 48:13-14</a>).`)
	if strings.Contains(sir, "<a bible=") || !strings.Contains(sir, `emitEvent('bcv', [87,48,13])`) || !strings.Contains(sir, ">Sir 48:13-14</ref>") {
		t.Fatalf("sirach = %s", sir)
	}
	macc := finishCommentaryLinks(`<a bible='462 4:33'>1Ma 4:33</a> <a bible='464 10:2-3'>2Ma 10:2-3</a> <a bible='270 4:10'>Wis 4:10</a> <a bible='468 9:24'>2Es 9:24</a> <a bible='320 6:43'>Bar 6:43</a>`)
	if !strings.Contains(macc, `emitEvent('bcv', [81,4,33])`) || !strings.Contains(macc, `emitEvent('bcv', [82,10,2])`) || !strings.Contains(macc, `emitEvent('bcv', [89,4,10])`) || !strings.Contains(macc, `emitEvent('bcv', [77,9,24])`) || !strings.Contains(macc, `emitEvent('bcv', [79,1,43])`) || strings.Contains(macc, "<a bible=") {
		t.Fatalf("deuterocanon = %s", macc)
	}
	kept := finishCommentaryLinks(`John 14, 15</ref>,, <a bible='16 14:16'>16</a>`)
	if !strings.Contains(kept, `<a bible='16 14:16'>16</a>`) {
		t.Fatalf("bare chapter number was rewritten: %s", kept)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cBI.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 12, 13, 0, "eng")
	if strings.Contains(live, "<a bible=") || !strings.Contains(live, `emitEvent('bcv', [87,48,13])`) || !strings.Contains(live, ">Sir 48:13-14</ref>") {
		t.Fatal("Bible Illustrator 2 Kings 13 left Sirach 48 unlinked")
	}
}

func TestSapientiaCitationOpensWisdom(t *testing.T) {
	got := prepareVerseCommentary("", `rare in the Lxx (Sap. 11:21, 19:18) but common in Paul`, "eng", 45, 1)
	if !strings.Contains(got, `bcv(89,11,21)`) || !strings.Contains(got, `bcv', [89,19,18]`) || !strings.Contains(got, ">Sap. 11:21</ref>") || !strings.Contains(got, ">19:18</ref>") {
		t.Fatalf("sapientia = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cICCNT.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 41, 13, 0, "eng")
	if !strings.Contains(live, `bcv(89,1,5)`) || !strings.Contains(live, ">Sap. 1:5</ref>") {
		t.Fatal("ICC Mark 13 left Sap. 1:5 unlinked")
	}
}

func TestColonHyphenCitationOpensThePassage(t *testing.T) {
	law := prepareVerseCommentary("", `contained in <ref>Exo 20:-23</ref>., as is evident from <ref onclick="bcv(2,24,5)">Exo 24:5</ref>`, "eng", 58, 9)
	if !strings.Contains(law, `emitEvent('bcv', [2,20,1])`) || !strings.Contains(law, ">Exo 20:-23</ref>") || !strings.Contains(law, `emitEvent('bcv', [2,24,5])`) {
		t.Fatalf("exodus = %s", law)
	}
	temple := prepareVerseCommentary("", `whose vision bore a great resemblance to this, <ref>Eze 40:-43</ref>.`, "eng", 66, 11)
	if !strings.Contains(temple, `emitEvent('bcv', [26,40,1])`) || !strings.Contains(temple, ">Eze 40:-43</ref>") {
		t.Fatalf("ezekiel = %s", temple)
	}
	service := prepareVerseCommentary("", `<ref onclick="bcv(45,9,4)">Rom 9:4</ref>; <a href='44.26:-7'>Act 26:-7</a>; <ref onclick="bcv(45,12,1)">Rom 12:1</ref>`, "eng", 50, 3)
	if !strings.Contains(service, `emitEvent('bcv', [44,26,7])`) || !strings.Contains(service, ">Act 26:-7</ref>") || strings.Contains(service, "href=") {
		t.Fatalf("acts 26 = %s", service)
	}
	journeys := prepareVerseCommentary("", `From <a href='44.16:-28'>Act 16:-28</a>, we learn that he accompanied St. Paul`, "eng", 55, 4)
	if !strings.Contains(journeys, `emitEvent('bcv', [44,16,1])`) || !strings.Contains(journeys, ">Act 16:-28</ref>") || strings.Contains(journeys, "href=") {
		t.Fatalf("acts 16 = %s", journeys)
	}
	promises := prepareVerseCommentary("", `the promises in <a href='43.14:-16'>Joh 14:-16</a>.`, "eng", 44, 1)
	if !strings.Contains(promises, `emitEvent('bcv', [43,14,1])`) || strings.Contains(promises, "href=") {
		t.Fatalf("john = %s", promises)
	}
	discourse := prepareVerseCommentary("", `as indicated by our Lord? (<a href='40.24:-25'>Mat 24:-25</a>.)`, "eng", 44, 7)
	if !strings.Contains(discourse, `emitEvent('bcv', [40,24,1])`) || strings.Contains(discourse, "href=") {
		t.Fatalf("matthew = %s", discourse)
	}
	hallel := prepareVerseCommentary("", `concluded by singing <a href='19.115:-18'>Psa 115:-18</a>.`, "eng", 42, 2)
	if !strings.Contains(hallel, `emitEvent('bcv', [19,115,18])`) || strings.Contains(hallel, "href=") {
		t.Fatalf("psalm = %s", hallel)
	}
	mortal := prepareVerseCommentary("", `The son of </b>Man 1:-1 :e., mortal man. Dost thou see as feebly as ?Man 1:-1 :e., with the same eye.`, "eng", 18, 10)
	if strings.Contains(mortal, "Man 1:-1") || !strings.Contains(mortal, "son of </b>man, i.e., mortal man") || !strings.Contains(mortal, "as man, i.e., with") {
		t.Fatalf("man = %s", mortal)
	}
	greek := prepareVerseCommentary("", `Cf. <ref onclick="bcv(45,2,1)">Rom 2:1</ref>; <a classb>' href='520 2:3'>Rom 2:3</a>; reading a href='690 5'>1Jh 5</a> and in <i>a href='690 1'>1Jh 1</a>`, "eng", 45, 9)
	if strings.Contains(greek, "href=") || strings.Contains(greek, "classb") || !strings.Contains(greek, `emitEvent('bcv', [45,2,3])`) || !strings.Contains(greek, ">Rom 2:3</ref>") || !strings.Contains(greek, `emitEvent('bcv', [62,5,1])`) || !strings.Contains(greek, ">1Jh 5</ref>") || !strings.Contains(greek, `emitEvent('bcv', [62,1,1])`) || !strings.Contains(greek, "<i>") {
		t.Fatalf("cambridge = %s", greek)
	}
	home, _ := os.UserHomeDir()
	benson := home + "/biblemate/data/commentaries/cBenson.commentary"
	if _, err := os.Stat(benson); err != nil {
		return
	}
	liveLaw := FetchCommentary(benson, 58, 9, 0, "eng")
	if !strings.Contains(liveLaw, `emitEvent('bcv', [2,20,1])`) || !strings.Contains(liveLaw, ">Exo 20:-23</ref>") {
		t.Fatal("Benson Hebrews 9 left Exodus 20-23 unlinked")
	}
	bi := home + "/biblemate/data/commentaries/cBI.commentary"
	liveActs := FetchCommentary(bi, 55, 4, 0, "eng")
	if !strings.Contains(liveActs, `emitEvent('bcv', [44,16,1])`) || strings.Contains(liveActs, "44.16:-28") {
		t.Fatal("Bible Illustrator left Acts 16-28 unlinked")
	}
	jfb := home + "/biblemate/data/commentaries/cJFB.commentary"
	liveMan := FetchCommentary(jfb, 18, 10, 0, "eng")
	if strings.Contains(liveMan, "Man 1:-1") || !strings.Contains(liveMan, "man, i.e.") {
		t.Fatal("JFB Job 10 still shows Man 1:-1")
	}
	greekPath := home + "/biblemate/data/commentaries/cCGrk.commentary"
	liveJohn := FetchCommentary(greekPath, 62, 1, 0, "eng")
	if strings.Contains(liveJohn, "a href='690") || !strings.Contains(liveJohn, `emitEvent('bcv', [62,5,1])`) || !strings.Contains(liveJohn, ">1Jh 5</ref>") {
		t.Fatal("Cambridge Greek left 1 John 5 unlinked")
	}
}

func TestCommentaryAbbreviationsReadAsWords(t *testing.T) {
	gloss := prepareVerseCommentary("", `<b>thy bloods</b> - i:e., blood-guiltiness. <b>He read</b> - i:e caused to be read. <b>Uzza</b> - i:e, Gera.`, "eng", 10, 1)
	if strings.Contains(gloss, "i:e") || !strings.Contains(gloss, "i.e., blood-guiltiness") || !strings.Contains(gloss, "i.e. caused") || !strings.Contains(gloss, "i.e., Gera") {
		t.Fatalf("gloss = %s", gloss)
	}
	son := prepareVerseCommentary("", `serve in the presence of his ?Song of Solomon 7 as I have served in thy father's presence`, "eng", 10, 16)
	if strings.Contains(son, "Song of Solomon") || !strings.Contains(son, "his son? as I have served") {
		t.Fatalf("son = %s", son)
	}
	he := prepareVerseCommentary("", `And where is ?Hebrews 4 why is it that ye have left the man`, "eng", 2, 2)
	if strings.Contains(he, "Hebrews") || !strings.Contains(he, "where is he? why") {
		t.Fatalf("he = %s", he)
	}
	judas := prepareVerseCommentary("", `Why did Peter recover from his fall, and not ?Judges 1. Because their sins differed`, "eng", 40, 26)
	if strings.Contains(judas, "Judges") || !strings.Contains(judas, "not Judas? 1. Because") {
		t.Fatalf("judas = %s", judas)
	}
	am := prepareVerseCommentary("", `But who say ye that I ?Amos 1. A question of conscience`, "eng", 42, 9)
	if strings.Contains(am, "Amos") || !strings.Contains(am, "that I am? 1. A question") {
		t.Fatalf("am = %s", am)
	}
	home, _ := os.UserHomeDir()
	jfb := home + "/biblemate/data/commentaries/cJFB.commentary"
	if _, err := os.Stat(jfb); err != nil {
		return
	}
	live := FetchCommentary(jfb, 10, 1, 0, "eng")
	if strings.Contains(live, "i:e") || !strings.Contains(live, "i.e., blood-guiltiness") {
		t.Fatal("JFB 2 Samuel 1 still shows i:e")
	}
	lange := home + "/biblemate/data/commentaries/cLange.commentary"
	liveSon := FetchCommentary(lange, 10, 16, 0, "eng")
	if strings.Contains(liveSon, "?Song of Solomon 7") || !strings.Contains(liveSon, "his son? as I have served") {
		t.Fatal("Lange 2 Samuel 16 still hides the word son")
	}
	act := prepareVerseCommentary("", `a double error in this ?Acts 1 st, In that they offered females`, "eng", 9, 6)
	if strings.Contains(act, "?Acts") || !strings.Contains(act, "this act? 1st,") {
		t.Fatalf("act = %s", act)
	}
	is := prepareVerseCommentary("", `Who do men say that the Son of man ?Isaiah 14 And they said`, "eng", 40, 16)
	if strings.Contains(is, "?Isaiah") || !strings.Contains(is, "Son of man is? 14 And they") {
		t.Fatalf("is = %s", is)
	}
	acts := prepareVerseCommentary("", `according to thy mighty ?Acts 25 Let me go over`, "eng", 5, 3)
	if strings.Contains(acts, "?Acts") || !strings.Contains(acts, "mighty acts? 25 Let me") {
		t.Fatalf("acts = %s", acts)
	}
	song := prepareVerseCommentary("", `Is it our boast, and joy, and ?Song of Solomon 3. The infatuation`, "eng", 23, 52)
	if strings.Contains(song, "Song of Solomon") || !strings.Contains(song, "joy, and song? 3.") {
		t.Fatalf("song = %s", song)
	}
	heb := prepareVerseCommentary("", `these long-time enemies of the ?Hebrews 3. The present Hebrew text`, "eng", 36, 1)
	if strings.Contains(heb, "?Hebrews") || !strings.Contains(heb, "enemies of the Hebrews? 3.") {
		t.Fatalf("heb = %s", heb)
	}
	phc := home + "/biblemate/data/commentaries/cPHC.commentary"
	liveSong := FetchCommentary(phc, 23, 52, 0, "eng")
	if strings.Contains(liveSong, "?Song of Solomon") || !strings.Contains(liveSong, "joy, and song? 3.") {
		t.Fatal("the Gospel homily still hides the word song")
	}
	whedon := home + "/biblemate/data/commentaries/cWhedon.commentary"
	liveHeb := FetchCommentary(whedon, 36, 1, 0, "eng")
	if strings.Contains(liveHeb, "?Hebrews") || !strings.Contains(liveHeb, "enemies of the Hebrews? 3.") {
		t.Fatal("Whedon Zephaniah 1 still hides Hebrews")
	}
	codes := prepareVerseCommentary("", `lsr&amp;#181;l &amp;c; &amp;frac15; &amp;Aelig; &amp;LDQUO;Titles&amp;RDQUO; &amp;nbsp;`, "eng", 1, 1)
	if strings.Contains(codes, "&amp;#") || strings.Contains(codes, "&amp;frac") || strings.Contains(codes, "&amp;Aelig") || strings.Contains(codes, "&amp;LDQUO") || strings.Contains(codes, "&amp;RDQUO") || strings.Contains(codes, "&amp;nbsp") || !strings.Contains(codes, "&#181;") || !strings.Contains(codes, "&amp;c;") || !strings.Contains(codes, "&frac15;") || !strings.Contains(codes, "&AElig;") || !strings.Contains(codes, "&ldquo;Titles&rdquo;") || !strings.Contains(codes, "&nbsp;") {
		t.Fatalf("codes = %s", codes)
	}
	anf := home + "/biblemate/data_custom/commentaries/cANF.commentary"
	if _, err := os.Stat(anf); err == nil {
		liveCodes := FetchCommentary(anf, 40, 2, 0, "eng")
		if strings.Contains(liveCodes, "&amp;#181;") || !strings.Contains(liveCodes, "&#181;") {
			t.Fatal("Ante-Nicene Fathers still shows the character code")
		}
	}
	escaped := prepareVerseCommentary("", `Trench, &amp;amp; Co. <gu>de&amp;lt; pro&amp;gt;</gu>`, "eng", 1, 1)
	if strings.Contains(escaped, "&amp;amp;") || strings.Contains(escaped, "&amp;lt;") || strings.Contains(escaped, "&amp;gt;") || !strings.Contains(escaped, "Trench, &amp; Co.") || !strings.Contains(escaped, "de&lt; pro&gt;") {
		t.Fatalf("escaped = %s", escaped)
	}
	phcJohn := FetchCommentary(phc, 43, 1, 0, "eng")
	if strings.Contains(phcJohn, "&amp;amp;") || !strings.Contains(phcJohn, "Trench, &amp; Co.") {
		t.Fatal("the publisher name still shows a doubled ampersand")
	}
	calvin := home + "/biblemate/data/commentaries/cCalvin.commentary"
	liveGreek := FetchCommentary(calvin, 1, 47, 0, "eng")
	if strings.Contains(liveGreek, "&amp;lt;") || !strings.Contains(liveGreek, "de&lt;") {
		t.Fatal("Calvin Genesis 47 still shows a doubled bracket")
	}
	title := `<i>Psalms in Hebrew, with a Critical, Exegetical, and Philological Commentary.<i>)`
	italic := prepareVerseCommentary("", `<i>yatsar,<i>) which signifies `+title+` <i>Acts. 1 <i>Tim.</i> continues`, "eng", 1, 1)
	if strings.Contains(italic, "<i>yatsar,<i>") || strings.Contains(italic, "Commentary.<i>") || !strings.Contains(italic, "<i>yatsar,</i>)") || !strings.Contains(italic, "Commentary.</i>)") || !strings.Contains(italic, "<i>Acts. 1 </i><i>Tim.</i> continues") {
		t.Fatalf("italic = %s", italic)
	}
	liveItalic := FetchCommentary(calvin, 19, 105, 0, "eng")
	if strings.Contains(liveItalic, "Philological Commentary.<i>") || !strings.Contains(liveItalic, "Philological Commentary.</i>") {
		t.Fatal("Calvin Psalm 105 still leaves the book title italic open")
	}
}

func TestStrayBoldDoesNotSwallowTheParagraph(t *testing.T) {
	lead := prepareVerseCommentary("", `references. <b></p><p>Fell to </b><b> the earth </b>`, "eng", 10, 1)
	if !strings.Contains(lead, "<b></p><p>Fell to </b>") {
		t.Fatalf("lead = %s", lead)
	}
	number := prepareVerseCommentary("", `<b></p><p><b>1</b>. The strange composure`, "eng", 18, 20)
	if strings.Contains(number, "<b></p><p><b>1</b>") || !strings.Contains(number, "<p><b>1</b>. The strange composure") {
		t.Fatalf("number = %s", number)
	}
	title := prepareVerseCommentary("", `<b> EXCURSUS No. VIII.</p><p><b> BEHEMOTH AND LEVIATHAN.</b></p><p>The word behemoth`, "eng", 18, 1)
	if strings.Contains(title, "VIII.</p>") || !strings.Contains(title, "VIII.</b></p>") || !strings.Contains(title, "<p>The word behemoth") {
		t.Fatalf("title = %s", title)
	}
	section := prepareVerseCommentary("", `<b> SECTION 2. —<b> PRIESTLY.</b><p>This chapter contains`, "eng", 3, 16)
	if strings.Contains(section, "—<b>") || !strings.Contains(section, "<b> SECTION 2. — PRIESTLY.</b><p>This chapter contains") {
		t.Fatalf("section = %s", section)
	}
	home, _ := os.UserHomeDir()
	whedon := home + "/biblemate/data/commentaries/cWhedon.commentary"
	if _, err := os.Stat(whedon); err != nil {
		return
	}
	live := FetchCommentary(whedon, 18, 20, 0, "eng")
	if strings.Contains(live, "<b></p><p><b>1</b>. The strange composure") || !strings.Contains(live, "<p><b>1</b>. The strange composure") {
		t.Fatal("Whedon Job 20 still opens bold across the paragraph")
	}
	lev := FetchCommentary(whedon, 3, 16, 0, "eng")
	if strings.Contains(lev, "SECTION 2. —<b>") || !strings.Contains(lev, "SECTION 2. — PRIESTLY.</b>") {
		t.Fatal("Whedon Leviticus 16 still leaves the section heading open")
	}
}

func TestBoldHeadingEndsAtTheCrossedItalic(t *testing.T) {
	got := finishCommentaryLinks(`<b>Verse 26. Seven days (<ref onclick="bcv(2,29,37)">Exod 29:37</ref> </i> next`)
	if !strings.Contains(got, "</ref> </b></i>") || strings.Contains(got, "</b></b>") {
		t.Fatalf("verse = %s", got)
	}
	kept := finishCommentaryLinks(`<b>He says <i>love</i> and stays bold</b>`)
	if strings.Contains(kept, "love</b>") || !strings.Contains(kept, "<i>love</i> and stays bold</b>") {
		t.Fatalf("kept = %s", kept)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cJFB.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 26, 43, 0, "eng")
	low := strings.ToLower(live)
	if strings.Count(low, "<b>")+strings.Count(low, "<b ") != strings.Count(low, "</b>") {
		t.Fatal("JFB Ezekiel 43 still leaves a bold heading open")
	}
	if !strings.Contains(live, "altar (</b></i>") || !strings.Contains(live, "accept you</b></i>") {
		t.Fatal("JFB Ezekiel 43 no longer ends the verse heading at the italic")
	}
}

func TestItalicPhraseEndsBeforeTheNextOne(t *testing.T) {
	title := finishCommentaryLinks(`<i>de Fuga in Pers. 2; <i>adv. Marc</i>. v. 12)`)
	if !strings.Contains(title, "<i>de Fuga in Pers. 2; </i><i>adv. Marc</i>") || strings.Contains(title, "2; <i>adv") {
		t.Fatalf("titles = %s", title)
	}
	kept := finishCommentaryLinks(`<i>) <i>kat'</i>`)
	if !strings.Contains(kept, "<i>kat'</i>") || strings.Contains(kept, "kat'</i></i>") {
		t.Fatalf("greek = %s", kept)
	}
	quote := finishCommentaryLinks(`<i>Ye are My witnesses</p><p>What is a witness?`)
	if strings.Contains(quote, "witnesses</p>") || !strings.Contains(quote, "witnesses</i></p><p>What") {
		t.Fatalf("witnesses = %s", quote)
	}
	across := finishCommentaryLinks(`<i>across</p><p>the page</i>`)
	if strings.Contains(across, "</i></p>") || !strings.Contains(across, "<i>across</p><p>the page</i>") {
		t.Fatalf("across = %s", across)
	}
	peter := finishCommentaryLinks(`<b>The Second Epistle General<br>of<br>PETER/b></p><p>Introduction</p>`)
	if strings.Contains(peter, "PETER/b>") || !strings.Contains(peter, "PETER</b></p><p>Introduction") {
		t.Fatalf("peter = %s", peter)
	}
	home, _ := os.UserHomeDir()
	greek := home + "/biblemate/data/commentaries/cCGrk.commentary"
	if _, err := os.Stat(greek); err == nil {
		live := FetchCommentary(greek, 47, 1, 0, "eng")
		if strings.Contains(live, "Pers. 2; <i>adv") || !strings.Contains(live, "Pers. 2; </i><i>adv. Marc</i>") {
			t.Fatal("Cambridge Greek 2 Corinthians 1 still leaves the first title italic open")
		}
	}
	bi := home + "/biblemate/data/commentaries/cBI.commentary"
	if _, err := os.Stat(bi); err == nil {
		live := FetchCommentary(bi, 23, 43, 0, "eng")
		if strings.Contains(live, "witnesses</p>") || !strings.Contains(live, "witnesses</i>") {
			t.Fatal("Biblical Illustrator Isaiah 43 still leaves the witness line italic")
		}
	}
	bracket := finishCommentaryLinks(`<p><b>1.</b> <i>] In the chapter <i>villages, </i>next`)
	if strings.Contains(bracket, "<i>]") || !strings.Contains(bracket, "] In the chapter") || !strings.Contains(bracket, "<i>villages, </i>") {
		t.Fatalf("bracket = %s", bracket)
	}
	keptBracket := finishCommentaryLinks(`<lat>word</lat><i>]</i>`)
	if !strings.Contains(keptBracket, "<i>]</i>") {
		t.Fatalf("kept bracket = %s", keptBracket)
	}
	german := finishCommentaryLinks(`<i>Der 1</a> <i>Thess.-Brief</i>`)
	if strings.Contains(german, "</a>") || !strings.Contains(german, "<i>Der 1</i>") || !strings.Contains(german, "<i>Thess.-Brief</i>") {
		t.Fatalf("german = %s", german)
	}
	cell := finishCommentaryLinks(`<td><b><ref onclick="bcv(53,3,17)">2Th 3:17</ref></td><td><b>Final Greeting</b></td>`)
	if !strings.Contains(cell, "</b></td>") || !strings.Contains(cell, "<b>Final Greeting</b>") {
		t.Fatalf("cell = %s", cell)
	}
	keptCell := finishCommentaryLinks(`<b>across</td>the row</b>`)
	if strings.Contains(keptCell, "</b></td>") || !strings.Contains(keptCell, "<b>across</td>the row</b>") {
		t.Fatalf("kept cell = %s", keptCell)
	}
	calvin := home + "/biblemate/data/commentaries/cCalvin.commentary"
	if _, err := os.Stat(calvin); err == nil {
		acts := FetchCommentary(calvin, 44, 14, 0, "eng")
		if strings.Contains(acts, "<i>]") || !strings.Contains(acts, "] In the chapter") {
			t.Fatal("Calvin Acts 14 still opens italic on the bracket")
		}
	}
	if _, err := os.Stat(greek); err == nil {
		thess := FetchCommentary(greek, 53, 1, 0, "eng")
		if strings.Contains(thess, "Der 1</a>") || !strings.Contains(thess, "Der 1</i>") {
			t.Fatal("Cambridge Greek 2 Thessalonians 1 still closes the title with an anchor")
		}
	}
	ivp := home + "/biblemate/data_custom/commentaries/cIVPNTC.commentary"
	if _, err := os.Stat(ivp); err == nil {
		outline := FetchCommentary(ivp, 53, 0, 0, "eng")
		if !strings.Contains(outline, "</b></td>") || !strings.Contains(outline, "Final Greeting</b>") {
			t.Fatal("IVP 2 Thessalonians outline still leaves the reference bold")
		}
	}
	egnt := home + "/biblemate/data/commentaries/cEGNT.commentary"
	if _, err := os.Stat(egnt); err == nil {
		live := FetchCommentary(egnt, 61, 1, 0, "eng")
		if strings.Contains(live, "PETER/b>") || !strings.Contains(live, "PETER</b>") {
			t.Fatal("Expositor’s Greek Testament 2 Peter still leaves the introduction bold")
		}
	}
}

func TestNestedVerseLinkCloses(t *testing.T) {
	dash := finishCommentaryLinks(`（<a href="javascript:void(0)" onclick="cr(10,2,16)">-<a href="javascript:void(0)" onclick="cr(10,2,17)">17</a>）誤會神的愛`)
	if !strings.Contains(dash, `emitEvent('cr', [10,2,16])`) || !strings.Contains(dash, `emitEvent('cr', [10,2,17])`) || !strings.Contains(dash, ">2:16-</a>") || !strings.Contains(dash, ">17</a>）誤會神的愛") || strings.Contains(dash, ">-<") {
		t.Fatalf("dash = %s", dash)
	}
	kept := finishCommentaryLinks(`<a href="javascript:void(0)" onclick="cr(530,1,20)"><a href="javascript:void(0)" onclick="cr(530,1,20)">林前 1:20b</a></a>`)
	if strings.Count(kept, `emitEvent('cr', [530,1,20])`) != 2 || !strings.Contains(kept, ">林前 1:20b</a></a>") {
		t.Fatalf("kept = %s", kept)
	}
	isaiah := finishCommentaryLinks(`（<a href='B:290 <a href="javascript:void(0)" onclick="cr(290,53,1)">53:1</a> 下-<a href="javascript:void(0)" onclick="cr(290,53,3)">3</a'>>1下-3</a>）（二）基督釘十字架`)
	if strings.Contains(isaiah, "href='B:") || !strings.Contains(isaiah, `emitEvent('cr', [290,53,1])`) || !strings.Contains(isaiah, `emitEvent('cr', [290,53,3])`) || !strings.Contains(isaiah, ">53:1</a>") || !strings.Contains(isaiah, ">3</a>") || !strings.Contains(isaiah, "）（二）基督釘十字架") {
		t.Fatalf("isaiah = %s", isaiah)
	}
	home, _ := os.UserHomeDir()
	recovery := home + "/biblemate/data_custom/commentaries/c聖經恢復本串珠.commentary"
	if _, err := os.Stat(recovery); err == nil {
		gen := FetchCommentary(recovery, 1, 3, 0, "eng")
		if strings.Contains(gen, ">-<") || !strings.Contains(gen, ">2:16-</a>") || !strings.Contains(gen, "）誤會神的愛") {
			t.Fatal("Recovery Version Genesis 3 still leaves the note inside the verse link")
		}
		isa := FetchCommentary(recovery, 23, 53, 0, "eng")
		if strings.Contains(isa, "href='B:") || !strings.Contains(isa, `emitEvent('cr', [290,53,1])`) || !strings.Contains(isa, "）（二）基督釘十字架") {
			t.Fatal("Recovery Version Isaiah 53 still swallows the verse links")
		}
	}
}

func TestLangeSectionRuleShows(t *testing.T) {
	got := finishCommentaryLinks(`<a href='book://Lange.23'>Introduction</a><hr1><p>I. THE THREEFOLD INTRODUCTION</p>`)
	if strings.Contains(got, "<hr1>") || !strings.Contains(got, ">Introduction</a><hr><p>I. THE THREEFOLD INTRODUCTION</p>") {
		t.Fatalf("rule = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cLange.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 23, 1, 0, "eng")
	if strings.Contains(live, "<hr1>") || !strings.Contains(live, ">Introduction</a><hr>") || !strings.Contains(live, "I. THE THREEFOLD INTRODUCTION") {
		t.Fatal("Lange Isaiah still hides the line under Introduction")
	}
}

func TestRevelationRuleShows(t *testing.T) {
	got := finishCommentaryLinks(`a parting formula).<br><br<hr>`)
	if strings.Contains(got, "<br<hr>") || !strings.Contains(got, "<br><hr>") {
		t.Fatalf("rule = %s", got)
	}
	home, _ := os.UserHomeDir()
	for _, name := range []string{"cGCT.commentary", "cEGNT.commentary"} {
		path := home + "/biblemate/data/commentaries/" + name
		if _, err := os.Stat(path); err != nil {
			continue
		}
		live := FetchCommentary(path, 66, 22, 0, "eng")
		if strings.Contains(live, "<br<hr>") || !strings.Contains(live, "<br><hr>") {
			t.Fatalf("%s Revelation 22 still hides the rule", name)
		}
	}
}

func TestThemeNumberShowsItsName(t *testing.T) {
	got := finishCommentaryLinks(`God, <i>living</i> — <a href='javascript:void(0)' onclick='searchThirdDictionary("DBT", "1080-God, living and self-sustaining")'>1080</a>`)
	if strings.Contains(got, "searchThirdDictionary") || !strings.Contains(got, `title="1080. God, living and self-sustaining">1080</span>`) {
		t.Fatalf("theme = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/commentaries/cDBT.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 1, 1, 0, "eng")
	if strings.Contains(live, "searchThirdDictionary") || !strings.Contains(live, `title="1080. God, living and self-sustaining"`) {
		t.Fatal("Dictionary of Bible Themes still calls a missing dictionary for 1080")
	}
}

func TestBareVerseAnchorOpensTheSameBook(t *testing.T) {
	got := finishCommentaryLinks(`<vid id="v46.13.2" onclick="bcv(46,13,2)"></vid> note on <a 12:27</a>.`)
	if strings.Contains(got, "<a 12:") || !strings.Contains(got, `emitEvent('bcv', [46,12,27])`) || !strings.Contains(got, ">12:27</ref>.") {
		t.Fatalf("verse = %s", got)
	}
	plain := finishCommentaryLinks(`note on <a 12:27</a>.`)
	if strings.Contains(plain, "<a ") || !strings.Contains(plain, "note on 12:27.") {
		t.Fatalf("plain = %s", plain)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cCGrk.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 46, 13, 0, "eng")
	if strings.Contains(live, "<a 12:27") || !strings.Contains(live, `emitEvent('bcv', [46,12,27])`) || !strings.Contains(live, ">12:27</ref>") {
		t.Fatal("Cambridge Greek 1 Corinthians 13 still hides the note on 12:27")
	}
}

func TestItalicCitationEndsBeforeTheNextTitle(t *testing.T) {
	phil := finishCommentaryLinks(`<i><ref onclick="bcv(50,4,1)">Phil 4</ref>., p. 150. <i>Instit. Orat.</i> 6:3`)
	if !strings.Contains(phil, "p. 150. </i><i>Instit. Orat.</i>") || strings.Contains(phil, "150. <i>Instit") {
		t.Fatalf("phil = %s", phil)
	}
	tim := finishCommentaryLinks(`<i><ref onclick="bcv(44,1,1)">Acts 1</ref> <i>Tim.</i> and tell us`)
	if !strings.Contains(tim, "</ref> </i><i>Tim.</i> and tell us") {
		t.Fatalf("tim = %s", tim)
	}
	kept := finishCommentaryLinks(`<i>) Because see <ref onclick="bcv(10,6,14)">2Sam 6:14</ref> the <i>Jews </i>at their festivals`)
	if strings.Contains(kept, "the </i><i>Jews") || !strings.Contains(kept, "the <i>Jews </i>") {
		t.Fatalf("jews = %s", kept)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cCGrk.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 53, 3, 0, "eng")
	if strings.Contains(live, "Latin, <i>Instit") || !strings.Contains(live, "</i><i>Instit. Orat.</i>") {
		t.Fatal("Cambridge Greek 2 Thessalonians 3 still leaves the Demosthenes citation italic")
	}
	titus := FetchCommentary(path, 56, 1, 0, "eng")
	if !strings.Contains(titus, "</i><i>Tim.</i>") || strings.Contains(titus, "</ref> <i>Tim.") {
		t.Fatal("Cambridge Greek Titus 1 still leaves 1 Timothy’s sentence italic")
	}
}

func TestUnderlineEndsBeforeTheVerseRule(t *testing.T) {
	got := finishCommentaryLinks(`<u>默西亞來臨爲止。見<a href="javascript:void(0)">迦4:4</a>。<vid id="v88.14.10"></vid><hr><u><b>14:10</b></u>此段`)
	if !strings.Contains(got, "。</u><vid") || !strings.Contains(got, "<u><b>14:10</b></u>此段") {
		t.Fatalf("tob = %s", got)
	}
	kept := finishCommentaryLinks(`<u>quote</p><hr><vid id="v46.10.23"></vid><u><b>10:23</b></u>`)
	if strings.Contains(kept, "</u><hr>") || !strings.Contains(kept, "quote</u></p>") {
		t.Fatalf("barnes = %s", kept)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/commentaries/c思高聖經注釋.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 88, 14, 0, "eng")
	if strings.Contains(live, "弗1:10</a>。<vid") || !strings.Contains(live, "</u><vid") {
		t.Fatal("Sigao Tobit 14 still leaves the Messiah line underlined")
	}
}

func TestNameUnderlineClosesBeforeTheSentence(t *testing.T) {
	got := finishCommentaryLinks(`<u>耶穌<u>又安慰他們`)
	if strings.Contains(got, "耶穌<u>") || !strings.Contains(got, "<u>耶穌</u>又安慰他們") {
		t.Fatalf("name = %s", got)
	}
	nested := finishCommentaryLinks(`<u>给<u>亚伦</u>穿上圣衣</u>`)
	if !strings.Contains(nested, "<u>给<u>亚伦</u>穿上圣衣</u>") {
		t.Fatalf("nested = %s", nested)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/commentaries/c思高聖經注釋.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 43, 14, 0, "eng")
	low := strings.ToLower(live)
	if strings.Contains(live, "耶穌<u>") || strings.Count(low, "<u>") != strings.Count(low, "</u>") {
		t.Fatal("Sigao John 14 still leaves the name underline open")
	}
}

func TestSmallNoteEndsBeforeTheVerseRule(t *testing.T) {
	got := finishCommentaryLinks(`<small>〔有古卷在此有「要按我們的律法審問，<vid id="v44.21.29"></vid><hr><ref>21:29</ref>`)
	if !strings.Contains(got, "審問，</small>") || strings.Count(strings.ToLower(got), "<small") != strings.Count(strings.ToLower(got), "</small>") {
		t.Fatalf("open = %s", got)
	}
	kept := finishCommentaryLinks(`<small>〔原文作「橔」〕</small>必發<hr>`)
	if strings.Count(kept, "</small>") != 1 || !strings.Contains(kept, "〔原文作「橔」〕</small>必發") {
		t.Fatalf("kept = %s", kept)
	}
	wrapped := finishCommentaryLinks(`<small>note<vid id="v1.1.1"></vid><hr>tail</small>`)
	if strings.Count(strings.ToLower(wrapped), "</small>") != 1 || !strings.Contains(wrapped, "<hr>tail</small>") {
		t.Fatalf("wrapped = %s", wrapped)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/commentaries/c新標點和合本串珠.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 44, 21, 0, "eng")
	if strings.Count(strings.ToLower(live), "<small") != strings.Count(strings.ToLower(live), "</small>") || strings.Contains(live, "審問，<vid") {
		t.Fatal("Acts 21 still leaves the variant note open")
	}
}

func TestBoldTitleClosesBeforeTheNextParagraph(t *testing.T) {
	got := repairStrayBold(`<b> COMMENTARY ON THE NEW TESTAMENT.<p>Intended for Popular Use`)
	if !strings.Contains(got, "TESTAMENT.</b><p>Intended") {
		t.Fatalf("title = %s", got)
	}
	kept := repairStrayBold(`<b>THE SONG<p>of the bow</b>`)
	if strings.Contains(kept, "SONG</b>") || !strings.Contains(kept, "<b>THE SONG<p>of the bow</b>") {
		t.Fatalf("kept = %s", kept)
	}
	self := repairStrayBold(`<b>THE VISIT OF THE MAGI<p/>Recorded by St Matthew only.`)
	if !strings.Contains(self, "MAGI</b><p/>Recorded") {
		t.Fatalf("magi = %s", self)
	}
}

func TestBoldBeforeTheVerseRuleDoesNotRunOn(t *testing.T) {
	leaked := prepareVerseCommentary("", `<b><hr><vid id="v23.5.5"></vid> <p><b>5:5</b></p><p>The vineyard stays.</p>`, "eng", 23, 5)
	if strings.Contains(strings.ToLower(leaked), "<b><hr") || !strings.Contains(leaked, "<b>5:5</b>") || !strings.Contains(leaked, "The vineyard stays.") {
		t.Fatalf("rule = %s", leaked)
	}
	kept := prepareVerseCommentary("", `<b><hr>Woe</b> next`, "eng", 23, 5)
	if !strings.Contains(kept, "<b><hr>Woe</b>") || !strings.Contains(kept, " next") {
		t.Fatalf("kept = %s", kept)
	}
	plain := prepareVerseCommentary("", `<p><i><vid id="v24.49.7"></vid><hr><p>The subject stays plain. <i>Septuagint</i>`, "eng", 24, 49)
	if strings.Contains(strings.ToLower(plain), "<i><vid") || strings.Contains(strings.ToLower(plain), "<i><hr") || !strings.Contains(plain, "The subject stays plain.") || !strings.Contains(plain, "<i>Septuagint</i>") {
		t.Fatalf("plain = %s", plain)
	}
	keptItalic := prepareVerseCommentary("", `<i><hr>Woe</i> next`, "eng", 24, 49)
	if !strings.Contains(keptItalic, "<i><hr>Woe</i>") || !strings.Contains(keptItalic, " next") {
		t.Fatalf("kept italic = %s", keptItalic)
	}
	bkc := prepareVerseCommentary("", `<p><b><vid id="v26.23.4"></vid><hr><ref onclick="bcv(26,23,4)"><u><b>23:4</b></u></ref><br><p>After describing their character`, "eng", 26, 23)
	if strings.Contains(strings.ToLower(bkc), "<b><vid") || !strings.Contains(bkc, "<b>23:4</b>") || !strings.Contains(bkc, "After describing their character") {
		t.Fatalf("bkc = %s", bkc)
	}
	home, _ := os.UserHomeDir()
	kd := home + "/biblemate/data/commentaries/cKD.commentary"
	if _, err := os.Stat(kd); err != nil {
		return
	}
	live := FetchCommentary(kd, 23, 5, 0, "eng")
	low := strings.ToLower(live)
	opens := strings.Count(low, "<b>") + strings.Count(low, "<b ")
	closes := strings.Count(low, "</b>")
	if strings.Contains(low, "<b><hr") || opens-closes > 1 || !strings.Contains(live, "<b>5:5</b>") {
		t.Fatalf("Isaiah 5 bold still runs on: open %d close %d", opens, closes)
	}
	bkcPath := home + "/biblemate/data_custom/commentaries/cBKC.commentary"
	if _, err := os.Stat(bkcPath); err != nil {
		return
	}
	ezekiel := FetchCommentary(bkcPath, 26, 23, 0, "eng")
	ez := strings.ToLower(ezekiel)
	ezOpen := strings.Count(ez, "<b>") + strings.Count(ez, "<b ")
	ezClose := strings.Count(ez, "</b>")
	if strings.Contains(ez, "<b><vid") || ezOpen != ezClose || !strings.Contains(ezekiel, "<b>23:4</b>") || !strings.Contains(ezekiel, "After describing their character") {
		t.Fatalf("Ezekiel 23 bold still runs on: open %d close %d", ezOpen, ezClose)
	}
	ivp := home + "/biblemate/data_custom/commentaries/cIVPBBC.commentary"
	if _, err := os.Stat(ivp); err == nil {
		jer := strings.ToLower(FetchCommentary(ivp, 24, 49, 0, "eng"))
		if strings.Contains(jer, "<i><vid") || strings.Contains(jer, "<i><hr") {
			t.Fatal("Jeremiah 49 still opens italic across the verse rule")
		}
	}
}

func TestUnderlineEndsWithTheSummary(t *testing.T) {
	raw := `<u><span style='color:green;text-transform:uppercase'><ref onclick="bcv(46,9,15)">1Co 9:15</ref>. The glorying.</p><p>The next paragraph stays plain.`
	got := prepareVerseCommentary("", raw, "eng", 46, 9)
	plain := strings.Index(got, "The next paragraph")
	if plain < 0 || strings.LastIndex(got[:plain], "</u>") < 0 {
		t.Fatalf("summary = %s", got)
	}
	kept := prepareVerseCommentary("", `<u>word</u> stays.`, "eng", 46, 9)
	if strings.Count(kept, "</u>") != 1 || !strings.Contains(kept, "<u>word</u>") {
		t.Fatalf("kept = %s", kept)
	}
	home, _ := os.UserHomeDir()
	barnes := home + "/biblemate/data/commentaries/cBarnes.commentary"
	if _, err := os.Stat(barnes); err != nil {
		return
	}
	live := strings.ToLower(FetchCommentary(barnes, 46, 9, 0, "eng"))
	if strings.Count(live, "<u>") != strings.Count(live, "</u>") || strings.Contains(live, "glorying,</u>") {
		t.Fatalf("1 Corinthians 9 underline still open: open %d close %d", strings.Count(live, "<u>"), strings.Count(live, "</u>"))
	}
}

func TestStyledSpanEndsAtTheParagraph(t *testing.T) {
	byline := prepareVerseCommentary("", `<SPAN STYLE="FONT-VARIANT: SMALL-CAPS" LANG="EN-US"> REV. ALFRED PLUMMER, M.A., D.D.</p> <p>THIS volume has no such ambition`, "eng", 42, 1)
	if strings.Contains(byline, "D.D.</p>") || !strings.Contains(byline, "D.D.</span></p>") || strings.Contains(byline, "THIS volume</span>") {
		t.Fatalf("byline = %s", byline)
	}
	kept := prepareVerseCommentary("", `<span style="font-variant:small-caps">S. LUKE.</span></p><p>Next`, "eng", 42, 1)
	if strings.Count(kept, "</span>") != 1 {
		t.Fatalf("kept = %s", kept)
	}
	home, _ := os.UserHomeDir()
	icc := home + "/biblemate/data/commentaries/cICCNT.commentary"
	if _, err := os.Stat(icc); err != nil {
		return
	}
	live := FetchCommentary(icc, 42, 1, 0, "eng")
	if !strings.Contains(live, "D.D.</span></p>") || strings.Contains(live, "D.D.</p>") {
		t.Fatal("Luke's introduction still keeps the small capitals open")
	}
}

func TestFileListNoiseIsLeftOut(t *testing.T) {
	nt := `read by 'Aleph (') 001-splitFiles.sh 002-renameONTChapters.sh 003-remove-trailer.sh convertCommentaryToMarvelBible.py file.csv file.json file0 file1 file2 min. Copt.`
	ot := `evil 001-splitFiles.sh 002-renameOTChapters.sh 003-remove-trailer.sh convertCommentaryToMarvelBible.py file.csv file.json file0 file10 in the sight`
	got := prepareVerseCommentary("", nt+" "+ot, "eng", 44, 11)
	if strings.Contains(got, "001-splitFiles.sh") || strings.Contains(got, "file.json") || strings.Contains(got, "file10") || !strings.Contains(got, "Aleph (')") || !strings.Contains(got, "min. Copt.") || !strings.Contains(got, "evil") || !strings.Contains(got, "in the sight") {
		t.Fatalf("noise = %s", got)
	}
	stars := `<p style="text-align:center;">* 001-splitFiles.sh 002-renameONTChapters.sh 003-remove-trailer.sh convertCommentaryToMarvelBible.py file.csv file.json file0 file9 *</p><p>The note continues.</p>`
	gotStars := prepareVerseCommentary("", stars, "eng", 26, 21)
	if strings.Contains(gotStars, "*") || strings.Contains(gotStars, "001-splitFiles") || !strings.Contains(gotStars, "The note continues.") {
		t.Fatalf("star paragraph = %s", gotStars)
	}
	listing := `001-splitFiles.sh 002-renameONTChapters.sh 003-remove-trailer.sh convertCommentaryToMarvelBible.py file.csv file.json file0 file9`
	shapes := []string{
		`<p>care for it.</p><p><i>* ` + listing + ` *</i></p><p>What is thrown</p>`,
		`Assur-bani-pal 668<p/>* ` + listing + ` *<p/>Destruction of Nineveh`,
		`<p><div align="center"><b>* ` + listing + ` *</p><p></b></div>There can be no doubt`,
		`<p>smite upon thy thigh!</p><p></i>* ` + listing + ` *</p><p><i>It shall not be</p>`,
		`Discourse.]</font>.<br><br>* ` + listing + ` *<br><br>BUT have we never`,
		`in accordance with B* D ` + listing + ` min. The Received`,
	}
	for _, shape := range shapes {
		gotShape := prepareVerseCommentary("", shape, "eng", 26, 21)
		if strings.Contains(gotShape, "001-splitFiles") || strings.Contains(gotShape, "* *") || strings.Contains(gotShape, ">*</") {
			t.Fatalf("star shape = %s", gotShape)
		}
	}
	kept := prepareVerseCommentary("", shapes[5], "eng", 26, 21)
	if !strings.Contains(kept, "B*") || !strings.Contains(kept, "min. The Received") {
		t.Fatalf("manuscript mark = %s", kept)
	}
	home, _ := os.UserHomeDir()
	jfb := home + "/biblemate/data/commentaries/cJFB.commentary"
	if _, err := os.Stat(jfb); err != nil {
		return
	}
	live := FetchCommentary(jfb, 44, 11, 0, "eng")
	if strings.Contains(live, "001-splitFiles.sh") || strings.Contains(live, "convertCommentaryToMarvelBible.py") || !strings.Contains(live, "is read by") {
		t.Fatal("JFB Acts 11 still shows the conversion file list")
	}
	whedon := home + "/biblemate/data/commentaries/cWhedon.commentary"
	if _, err := os.Stat(whedon); err != nil {
		return
	}
	poem := FetchCommentary(whedon, 26, 21, 0, "eng")
	if strings.Contains(poem, "001-splitFiles") || strings.Contains(poem, ">*</p>") || !strings.Contains(poem, "thou son of man") {
		t.Fatal("Whedon Ezekiel 21 still shows the file-list paragraph")
	}
}

func TestDottedChapterOpensTheChapter(t *testing.T) {
	home, _ := os.UserHomeDir()
	barnes := home + "/biblemate/data/commentaries/cBarnes.commentary"
	if _, err := os.Stat(barnes); err != nil {
		t.Skip("commentaries not installed")
	}
	live := FetchCommentary(barnes, 10, 1, 18, "eng")
	if !strings.Contains(live, `bcv(19,44,1)`) || !strings.Contains(live, `bcv(1,49,1)`) {
		t.Fatalf("Barnes 2 Samuel 1:18 chapter cites missing")
	}
}

func TestDottedPeriodVerseOpensTheVerse(t *testing.T) {
	home, _ := os.UserHomeDir()
	henry := home + "/biblemate/data/commentaries/cHenry.commentary"
	barnes := home + "/biblemate/data/commentaries/cBarnes.commentary"
	if _, err := os.Stat(henry); err != nil {
		t.Skip("commentaries not installed")
	}
	job := FetchCommentary(henry, 18, 37, 21, "eng")
	isaiah := FetchCommentary(barnes, 23, 62, 4, "eng")
	if !strings.Contains(job, `bcv(2,15,11)`) || !strings.Contains(isaiah, `bcv(23,1,1)`) {
		t.Fatalf("spaced period verses missing")
	}
}

func TestGillNumbOpensNumbers(t *testing.T) {
	home, _ := os.UserHomeDir()
	gill := home + "/biblemate/data/commentaries/cGill.commentary"
	if _, err := os.Stat(gill); err != nil {
		t.Skip("commentaries not installed")
	}
	psalm := FetchCommentary(gill, 19, 14, 7, "eng")
	isaiah := FetchCommentary(gill, 23, 1, 6, "eng")
	if !strings.Contains(psalm, `bcv(4,25,12)`) || !strings.Contains(isaiah, `bcv(7,6,38)`) {
		t.Fatalf("Gill Numb or Judges roman cite missing")
	}
}

func TestGillSingleRomanChapter(t *testing.T) {
	home, _ := os.UserHomeDir()
	gill := home + "/biblemate/data/commentaries/cGill.commentary"
	if _, err := os.Stat(gill); err != nil {
		t.Skip("commentaries not installed")
	}
	chronicles := FetchCommentary(gill, 13, 5, 6, "eng")
	psalm := FetchCommentary(gill, 19, 118, 22, "eng")
	zechariah := FetchCommentary(gill, 38, 7, 12, "eng")
	if !strings.Contains(chronicles, `bcv(28,1,1)`) || !strings.Contains(psalm, `bcv(33,5,2)`) || !strings.Contains(zechariah, `bcv(23,5,6)`) {
		t.Fatalf("hos %v mic %v isa %v", strings.Contains(chronicles, `bcv(28,1,1)`), strings.Contains(psalm, `bcv(33,5,2)`), strings.Contains(zechariah, `bcv(23,5,6)`))
	}
}

func TestGillDottedRegAndLuc(t *testing.T) {
	home, _ := os.UserHomeDir()
	gill := home + "/biblemate/data/commentaries/cGill.commentary"
	if _, err := os.Stat(gill); err != nil {
		t.Skip("commentaries not installed")
	}
	kings := FetchCommentary(gill, 11, 20, 34, "eng")
	luke := FetchCommentary(gill, 41, 16, 12, "eng")
	ezekiel := FetchCommentary(gill, 26, 37, 25, "eng")
	if !strings.Contains(kings, `bcv(9,20,33)`) || !strings.Contains(luke, `bcv(42,24,13)`) || !strings.Contains(ezekiel, `bcv(37,2,23)`) {
		t.Fatalf("kings %v luke %v hagg %v", strings.Contains(kings, `bcv(9,20,33)`), strings.Contains(luke, `bcv(42,24,13)`), strings.Contains(ezekiel, `bcv(37,2,23)`))
	}
}

func TestRomanChapterContinuation(t *testing.T) {
	got := prepareVerseCommentary("", "Matt. i. 17. and xxiii. 36. Gen. x. 21. &amp; xiv. 13. Lev. xiv. 4. &amp; xxxvii. 4. Herod. iii. 96; vii. 27.", "eng", 40, 1)
	for _, want := range []string{
		`bcv(40,1,17)`,
		`emitEvent('bcv', [40,23,36])`,
		`bcv(1,10,21)`,
		`emitEvent('bcv', [1,14,13])`,
		`bcv(3,14,4)`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, `bcv(3,37,`) || strings.Contains(got, `[3,37,`) || strings.Contains(got, "vii. 27</ref>") {
		t.Fatalf("false continuation: %s", got)
	}
}

func TestSameBookRomanChapter(t *testing.T) {
	job := prepareVerseCommentary("", `Sept. in ch. xlii. 17.`, "eng", 18, 19)
	jer := prepareVerseCommentary("", `on ch. xiv. 8, observes`, "eng", 24, 17)
	heb := prepareVerseCommentary("", `see ch. iii. 131 and ch. v. 8`, "eng", 58, 12)
	if !strings.Contains(job, `emitEvent('bcv', [18,42,17])`) || !strings.Contains(jer, `emitEvent('bcv', [24,14,8])`) || strings.Contains(heb, `bcv(`) {
		t.Fatalf("roman chapter job=%s jer=%s heb=%s", job, jer, heb)
	}
	home, _ := os.UserHomeDir()
	gill := home + "/biblemate/data/commentaries/cGill.commentary"
	if _, err := os.Stat(gill); err != nil {
		return
	}
	live := FetchCommentary(gill, 18, 19, 26, "eng")
	if !strings.Contains(live, `emitEvent('bcv', [18,42,17])`) && !strings.Contains(live, `bcv(18,42,17)`) {
		t.Fatal("Gill Job 19:26 did not open Job 42:17")
	}
}

func TestFullNameChapterOpensTheChapter(t *testing.T) {
	home, _ := os.UserHomeDir()
	barnes := home + "/biblemate/data/commentaries/cBarnes.commentary"
	if _, err := os.Stat(barnes); err != nil {
		t.Skip("commentaries not installed")
	}
	live := FetchCommentary(barnes, 23, 66, 7, "eng")
	if !strings.Contains(live, `bcv(44,2,1)`) && !strings.Contains(live, `emitEvent('bcv', [44,2,1])`) {
		t.Fatal("Barnes Isaiah 66:7 did not open Acts 2")
	}
}

func TestParentVerseMarkOpensTheVerse(t *testing.T) {
	got := prepareVerseCommentary("", `executing it (v. 1-20). II. Absalom (v. 21-39).`, "eng", 10, 13)
	plain := prepareVerseCommentary("", `extract from Curtius (v. 1), which follows`, "eng", 23, 47)
	if !strings.Contains(got, `emitEvent('bcv', [10,13,1])`) || !strings.Contains(got, `emitEvent('bcv', [10,13,21])`) || strings.Contains(plain, `bcv`) {
		t.Fatalf("parent verse got=%s plain=%s", got, plain)
	}
	home, _ := os.UserHomeDir()
	henry := home + "/biblemate/data/commentaries/cHenry.commentary"
	if _, err := os.Stat(henry); err != nil {
		return
	}
	live := FetchCommentary(henry, 10, 13, 0, "eng")
	if !strings.Contains(live, `emitEvent('bcv', [10,13,1])`) && !strings.Contains(live, `bcv(10,13,1)`) {
		t.Fatal("Henry 2 Samuel 13 did not open verse 1")
	}
}

func TestCommaVerseMarkOpensTheVerse(t *testing.T) {
	got := prepareVerseCommentary("", `recovered by his father, v. 7`, "eng", 12, 14)
	name := prepareVerseCommentary("", `Life of Tiberius, v. 27`, "eng", 19, 119)
	play := prepareVerseCommentary("", `Aristophan vespae, v. 9`, "eng", 19, 119)
	if !strings.Contains(got, `emitEvent('bcv', [12,14,7])`) || strings.Contains(name, `bcv`) || strings.Contains(play, `bcv`) {
		t.Fatalf("comma verse got=%s name=%s play=%s", got, name, play)
	}
	home, _ := os.UserHomeDir()
	henry := home + "/biblemate/data/commentaries/cHenry.commentary"
	if _, err := os.Stat(henry); err != nil {
		return
	}
	live := FetchCommentary(henry, 12, 14, 15, "eng")
	if !strings.Contains(live, `emitEvent('bcv', [12,14,7])`) && !strings.Contains(live, `bcv(12,14,7)`) {
		t.Fatal("Henry 2 Kings 14:15 did not open verse 7")
	}
}

func TestEntityDashRangeStaysOneLink(t *testing.T) {
	home, _ := os.UserHomeDir()
	lange := home + "/biblemate/data/commentaries/cLange.commentary"
	if _, err := os.Stat(lange); err != nil {
		t.Skip("commentaries not installed")
	}
	live := FetchCommentary(lange, 12, 13, 1, "eng")
	if (!strings.Contains(live, `bcv(23,40,29)`) && !strings.Contains(live, `emitEvent('bcv', [23,40,29])`)) || !strings.Contains(live, "40:29–31") {
		t.Fatal("Lange 2 Kings 13:1 did not keep Isaiah 40:29–31 together")
	}
}

func TestCommentarySameBookCueOpensThatVerse(t *testing.T) {
	got := prepareVerseCommentary("", `Cf. 6:51, 10:11, 15 and at 17:5 and see on 3:16`, "eng", 43, 1)
	for _, want := range []string{"[43,6,51]", "[43,10,11]", "[43,10,15]", "[43,17,5]", "[43,3,16]"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	romans := prepareVerseCommentary("", `See Rom. 8:28 and 10:19`, "eng", 43, 1)
	if strings.Contains(romans, "[43,10,19]") || !strings.Contains(romans, "[45,8,28]") || !strings.Contains(romans, "[45,10,19]") {
		t.Fatalf("romans = %s", romans)
	}
	plain := prepareVerseCommentary("", `upon 3:16 and that 1:1 and at 99:1`, "eng", 43, 1)
	if strings.Contains(plain, "[43,3,16]") || strings.Contains(plain, "[43,1,1]") || strings.Contains(plain, "[43,99,1]") {
		t.Fatalf("plain words were linked: %s", plain)
	}
}
