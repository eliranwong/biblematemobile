package parser

import (
	"database/sql"
	"os"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestNormalizeChapterBreaks(t *testing.T) {
	in := `<verse><u><b>Title</b></u><br><br><vid>1</vid> text<br>more</verse> <verse><vid>2</vid> next<br>&emsp;&emsp;line</verse>`
	got := NormalizeChapterBreaks(in)
	if !strings.Contains(got, "Title</b></u><br><br><vid>1</vid> text<br>more") {
		t.Fatalf("line/paragraph breaks not preserved: %s", got)
	}
	if !strings.Contains(got, "next<br>&emsp;&emsp;line") {
		t.Fatalf("poetry indent lost its break: %s", got)
	}
	layers := NormalizeChapterBreaks(`<verse><vid>1</vid> <div class="int"><wform><grk>ἐν</grk></wform><br><wsbl>en</wsbl><br><wgloss>in;<br>at</wgloss></div></verse><br><verse><vid>2</vid> line<br>next</verse>`)
	if !strings.Contains(layers, "</wform><br><wsbl>en</wsbl><br><wgloss>in;<br>at</wgloss>") || !strings.Contains(layers, "</verse><br><verse>") || !strings.Contains(layers, "line<br>next") {
		t.Fatalf("interlinear/verse breaks not preserved: %s", layers)
	}
	bare := NormalizeChapterBreaks(`<vid id="v1.1.1">1</vid> <grk>ἐν</grk> <br><vid id="v1.1.2">2</vid> <grk>ἡ</grk>`)
	if !strings.Contains(bare, `<verse><vid id="v1.1.1">1</vid> <grk>ἐν</grk> </verse> <verse><vid id="v1.1.2">2</vid> <grk>ἡ</grk></verse>`) || strings.Contains(bare, "<br>") {
		t.Fatalf("bare verses: %s", bare)
	}
	clause := NormalizeChapterBreaks(`<div class='p'><funcinfo>Predicate</funcinfo><br><grk>Βίβλος</grk></div><br></verse>`)
	if !strings.Contains(clause, "</funcinfo><br><grk>Βίβλος</grk>") || !strings.Contains(clause, "</div><br>") {
		t.Fatalf("clause label break: %s", clause)
	}
	if NormalizeChapterBreaks(`</vid> <pb/><br>`) != "</vid> " {
		t.Fatal("page break after a verse number should be removed")
	}
	started := NormalizeChapterBreaks(`<verse><vid id="v43.3.15">15</vid> end.</verse> <verse><vid id="v43.3.16">16</vid> <pb/>For God</verse>`)
	if strings.Contains(started, "<pb") || !strings.Contains(started, "<br><br><verse><vid id=\"v43.3.16\">16</vid> For God") {
		t.Fatalf("verse paragraph: %s", started)
	}
	mid := NormalizeChapterBreaks(`<verse><vid>20</vid> animals. <pb/>But the man</verse>`)
	if strings.Contains(mid, "<pb") || !strings.Contains(mid, "animals. <br><br>But the man") {
		t.Fatalf("mid-verse paragraph: %s", mid)
	}
	psalm := NormalizeChapterBreaks(`<verse><u><b>BOOK I</b></u><br><u><b><x>230 1-41</x></b></u><br><br><vid>1</vid> Blessed</verse>`)
	if strings.Contains(psalm, "230") || strings.Contains(psalm, "<x>") || !strings.Contains(psalm, "BOOK I") || !strings.Contains(psalm, "Blessed") {
		t.Fatalf("psalm division code: %s", psalm)
	}
	nasb := NormalizeChapterBreaks(`<verse><vid>1</vid> one day. <<en id="wh65">p</en></verse> <verse><vid>2</vid> A second`)
	if strings.Contains(nasb, "<<") || strings.Contains(nasb, ">p</en>") || !strings.Contains(nasb, "day. <br><br></verse> <verse><vid>2</vid>") {
		t.Fatalf("nasb paragraph token: %s", nasb)
	}
	command := NormalizeChapterBreaks(`<verse><vid>13</vid> You shall not murder</en>. <pb</verse> <verse><vid>14</vid> You shall not commit adultery</en>. <pb/</verse>`)
	if strings.Contains(command, "<pb") || !strings.Contains(command, "murder</en>. <br><br></verse>") || !strings.Contains(command, "adultery</en>. <br><br></verse>") {
		t.Fatalf("unclosed paragraph mark: %s", command)
	}
	life := NormalizeChapterBreaks(`<verse><vid>14</vid> <en id="wh114741">of his life. <pb</en>/</verse>`)
	if strings.Contains(life, "<pb") || strings.Contains(life, "life. <pb") || !strings.Contains(life, "of his life. </en><br><br>") {
		t.Fatalf("paragraph mark inside the word: %s", life)
	}
	closed := AddBibleWordTooltips(`created. <<en id="wh2135">pb</en>/`, "NASB1995")
	if strings.Contains(closed, "<<") || strings.Contains(closed, "data-word=\"wh2135\"") || !strings.Contains(closed, "<pb/>") {
		t.Fatalf("nasb pb token: %s", closed)
	}
	nrsv := NormalizeChapterBreaks(`<u><b>(<x>230 42-72</x>)</b></u>`)
	if strings.Contains(nrsv, "230") || strings.Contains(nrsv, "()") || strings.Contains(nrsv, "<x>") {
		t.Fatalf("nrsv division code: %s", nrsv)
	}
	para := NormalizeChapterBreaks(`<u><b>(<x>50 1:9-18</x>)</b></u>`)
	if !strings.Contains(para, `onclick="bcv(5,1,9)">Deut 1:9–18</ref>`) || !strings.Contains(para, "(<ref") || strings.Contains(para, "<x>") {
		t.Fatalf("exodus parallel: %s", para)
	}
	luke := NormalizeChapterBreaks(`<x>490 3:23-38</x>`)
	if luke != `<ref onclick="bcv(42,3,23)">Luke 3:23–38</ref>` {
		t.Fatalf("luke genealogy: %s", luke)
	}
	mark := NormalizeChapterBreaks(`<x>480 8:31-9:1</x>`)
	if mark != `<ref onclick="bcv(41,8,31)">Mark 8:31–9:1</ref>` {
		t.Fatalf("mark range: %s", mark)
	}
	john := NormalizeChapterBreaks(`<x>500 18:39-19:16</x>`)
	if john != `<ref onclick="bcv(43,18,39)">John 18:39–19:16</ref>` {
		t.Fatalf("john range: %s", john)
	}
}

func TestCEVDParallelsLink(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/bibles/others/CEVD.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("CEVD is not installed")
	}
	conn, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	rows, err := conn.Query(`SELECT Book, Chapter, Scripture FROM Bible WHERE Scripture LIKE '%<x>%'`)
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
		got := NormalizeChapterBreaks(scripture)
		if strings.Contains(got, "<x>") || strings.Contains(got, "230 1-41") {
			left++
			if left < 4 {
				t.Errorf("book %d chapter %d still hides a parallel or a division code", book, chapter)
			}
		}
	}
	if left > 0 {
		t.Fatalf("%d chapters still have an x tag", left)
	}
}

func TestOpenBibleSchemeLinks(t *testing.T) {
	got := OpenBibleSchemeLinks(`(<a href='bible://1Sa.21.1'>21:1</a>)`)
	if !strings.Contains(got, `onclick="bcv(9,21,1); return false;"`) || strings.Contains(got, "bible://") {
		t.Fatalf("scheme link not opened: %s", got)
	}
	if !strings.Contains(got, ">21:1</a>") {
		t.Fatalf("link text lost: %s", got)
	}
	kings := OpenBibleSchemeLinks(`According To <A Href="Bible://1Ki 6:1">1 Kings 6:1</A>, It Was Only 331 Years.`)
	if strings.Contains(kings, "Bible://") || !strings.Contains(kings, `onclick="bcv(11,6,1); return false;"`) || !strings.Contains(kings, ">1 Kings 6:1</A>") {
		t.Fatalf("topical scheme: %s", kings)
	}
}

func TestKeepWordSpaces(t *testing.T) {
	got := KeepWordSpaces(`<heb>בְּ</heb><heb> </heb><heb>רֵאשִׁית</heb><br<`)
	if strings.Contains(got, "<heb> </heb>") || strings.Contains(got, "<br<") {
		t.Fatalf("space not kept: %s", got)
	}
	if !strings.Contains(got, "<heb>&nbsp;</heb>") || !strings.Contains(got, "<br><") {
		t.Fatalf("replacement missing: %s", got)
	}
	if KeepWordSpaces(`<heb></heb>`) != `<heb></heb>` {
		t.Fatal("an empty prefix tag should stay empty")
	}
}

func TestShowHiddenMarks(t *testing.T) {
	got := ShowHiddenMarks(`<heb id="wh67"><hide text='†'/></heb> <hide hide='－' /> <heb>בְּ</heb>`)
	if strings.Contains(got, "<hide") {
		t.Fatalf("hide tag still open: %s", got)
	}
	if !strings.Contains(got, `class="bm-restored">†</span>`) || !strings.Contains(got, `>－</span>`) {
		t.Fatalf("mark missing: %s", got)
	}
	if !strings.Contains(got, `<heb>בְּ</heb>`) {
		t.Fatalf("following word lost: %s", got)
	}
}

func TestRevealKetiv(t *testing.T) {
	got := RevealKetiv(`<heb><qere ketiv="הוצא">הַיְצֵ֣א</qere></heb><qere ketiv="">same</qere>`)
	if !strings.Contains(got, `הַיְצֵ֣א`) || !strings.Contains(got, `class="bm-ketiv" title="Ketiv">הוצא</sup>`) {
		t.Fatalf("written form missing: %s", got)
	}
	if strings.Contains(got, `title="Ketiv"></sup>`) || strings.Contains(got, `ketiv=`) {
		t.Fatalf("empty ketiv should stay quiet: %s", got)
	}
}

func TestMarkChapterNotesHTML(t *testing.T) {
	html := `<verse><vid id="v43.3.16" onclick="luV(16)">16</vid> For God</verse>` +
		`<verse><vid id="v43.3.17" onclick="luV(17)">17</vid> sent</verse>` +
		`<verse><vid id="v43.3.1" onclick="luV(1)">1</vid> now</verse>` +
		`<verse><vid id="v43.3.10" onclick="luV(10)">10</vid> later</verse>`
	got := MarkChapterNotesHTML(html, 43, 3, []string{"16", "1", "10", "0", "nope"})
	if !strings.Contains(got, `onclick="note(43,3,16)"`) || !strings.Contains(got, `onclick="note(43,3,1)"`) || !strings.Contains(got, `onclick="note(43,3,10)"`) {
		t.Fatalf("missing marks: %s", got)
	}
	if strings.Contains(got, `note(43,3,17)`) || strings.Contains(got, `note(43,3,0)`) {
		t.Fatalf("marked a verse without a note: %s", got)
	}
	if strings.Count(got, "bm-note-mark") != 3 {
		t.Fatalf("mark count: %s", got)
	}
	if MarkChapterNotesHTML(html, 43, 3, nil) != html {
		t.Fatal("empty note list should leave the chapter unchanged")
	}
}

func TestVerseHighlightCoversWrappedLines(t *testing.T) {
	in := `<verse><vid id="v19.23.1">1</vid> The Lord is my shepherd;<br>&emsp;I have all I need.</verse> <verse><vid id="v19.23.2">2</vid> next</verse>`
	palette := map[string][2]string{"yellow": {"background:yellow;", "background:gold;"}}
	got := ApplyVerseHighlightsHTML(in, 19, 23, map[string]string{"19.23.1": "yellow"}, false, palette)
	if !strings.Contains(got, "I have all I need.</span>") {
		t.Fatalf("wrapped line left out: %s", got)
	}
	if strings.Contains(got, "next</span>") || strings.Contains(got, ">2</vid> next</span>") {
		t.Fatalf("highlight spilled into the next verse: %s", got)
	}
	if !strings.Contains(got, "background:yellow;") {
		t.Fatalf("style missing: %s", got)
	}
}

func TestNASB1995ChapterDropsSplitParagraphTokens(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/bibles/NASB1995.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("NASB1995 not installed")
	}
	conn, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	rows, err := conn.Query(`SELECT Scripture FROM Verses WHERE Book=1 AND Chapter=1 ORDER BY Verse`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var b strings.Builder
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			t.Fatal(err)
		}
		b.WriteString("<verse>")
		b.WriteString(text)
		b.WriteString("</verse> ")
	}
	out := NormalizeChapterBreaks(b.String())
	if strings.Contains(out, "<<") || strings.Contains(out, ">p</en>") || strings.Contains(out, ">pb</en>") {
		t.Fatalf("split paragraph token survived: %s", out[strings.Index(out, "<<")-20:])
	}
	if !strings.Contains(out, "<br>") {
		t.Fatal("Genesis 1 lost its paragraph breaks")
	}
}

func TestNASB1995ExodusParagraphBreakShows(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/bibles/NASB1995.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("NASB1995 not installed")
	}
	conn, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	rows, err := conn.Query(`SELECT Scripture FROM Verses WHERE Book=2 AND Chapter=20 ORDER BY Verse`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var b strings.Builder
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			t.Fatal(err)
		}
		b.WriteString("<verse>")
		b.WriteString(text)
		b.WriteString("</verse> ")
	}
	out := NormalizeChapterBreaks(b.String())
	if strings.Contains(out, "<pb") || !strings.Contains(out, "murder") || !strings.Contains(out, "adultery") {
		t.Fatal("Exodus 20 still hides the paragraph break after murder")
	}
	if !strings.Contains(out, "murder</en>. <br>") {
		t.Fatalf("murder paragraph: %s", out[strings.Index(out, "murder")-10:strings.Index(out, "murder")+40])
	}
}
