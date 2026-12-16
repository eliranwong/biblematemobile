package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"BibleMateMobile/internal/parser"
)

func TestNoteContinuesFollowingVerse(t *testing.T) {
	got := LinkNoteText("eng", "See John 3:16, 17 and 4:1. Genesis 1:1, 99 stays.")
	for _, want := range []string{`bcv(43,3,16)`, `emitEvent('bcv', [43,3,17])`, `emitEvent('bcv', [43,4,1])`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[1,1,99]") || strings.Contains(got, "bcv(1,1,99)") {
		t.Fatalf("missing verse was linked: %s", got)
	}
	zh := LinkNoteText("tc", "見約翰福音 3:16，17、18；4:1。撒上 17:45。林前 13:4。約一 1:7。")
	for _, want := range []string{`bcv(43,3,16)`, `emitEvent('bcv', [43,3,17])`, `emitEvent('bcv', [43,3,18])`, `emitEvent('bcv', [43,4,1])`, `bcv(9,17,45)`, `bcv(46,13,4)`, `bcv(62,1,7)`} {
		if !strings.Contains(zh, want) {
			t.Fatalf("missing %s in %s", want, zh)
		}
	}
}

func TestMissingFilePlaceholderIsLeftOff(t *testing.T) {
	chart := PrepareBookHTML(`<p><strong>TABLE OF ALPHABETS</strong></p><p><<<a class='ref' href='r<p%3EFile:C:\\\\.gif</p%3E'>File:C:\\.gif</a>>></p><p>NOTE ON TABLE OF ALPHABET</p>`, false)
	if strings.Contains(chart, "File:") || !strings.Contains(chart, "TABLE OF ALPHABETS") || !strings.Contains(chart, "NOTE ON TABLE OF ALPHABET") {
		t.Fatalf("alphabet chart: %s", chart)
	}
	modern := PrepareBookHTML(`<p>26. From a modern MS.</p><p><<<<a class='ref' href='r<p%3EFile:C:\\\\.gif</p%3E'>File:C:\\.gif</a>>>></p>`, false)
	if strings.Contains(modern, "File:") || !strings.Contains(modern, "modern MS") {
		t.Fatalf("modern manuscript: %s", modern)
	}
	caption := PrepareBookHTML(`<img src="data:image/jpeg;base64,QQ=="/><br /><br />[File: map1.jpg]`, false)
	if strings.Contains(caption, "[File:") || !strings.Contains(caption, "data:image/jpeg") {
		t.Fatalf("map caption: %s", caption)
	}
}

func TestPrepareBookHTML(t *testing.T) {
	in := `<!DOCTYPE html><html><head><style>p{color:red}</style><script>alert(1)</script></head><body><p onclick="harmony(0, 1)">Hi</p><font color='3'>x</font><a href="javascript:evil()">x</a><button onclick="doEvil()">no</button></body></html>`
	out := PrepareBookHTML(in, false)
	if strings.Contains(strings.ToLower(out), "<script") || strings.Contains(strings.ToLower(out), "<body") || strings.Contains(out, "javascript:") || strings.Contains(out, "doEvil") {
		t.Fatalf("unsafe fragment: %s", out)
	}
	if !strings.Contains(out, "emitEvent('harmony', [0, 1])") {
		t.Fatalf("harmony link not rewritten: %s", out)
	}
	if !strings.Contains(out, "p{color:red}") || !strings.Contains(out, "color='brown'") {
		t.Fatalf("styles or colors missing: %s", out)
	}
	dark := PrepareBookHTML(`<p><font color='4'>n</font></p>`, true)
	if !strings.Contains(dark, "color='lightskyblue'") {
		t.Fatalf("dark color = %s", dark)
	}
}

func TestWindowsPathAndMissingFilename(t *testing.T) {
	got := PrepareBookHTML(`<sup><a href="file:///C:/Junk/e-Sword.inst/Dev/x.htm" style="color:#2E78C2;">1</a></sup> <a href="file:///C:/Program%20Files/e-Sword/Graphics/McGee/genesischart.jpg">Genesis Chart</a> <a class='ref' href='r../../index.htm'>../../index.htm</a> <a href="ANF0506.HTM">Chapter I</a>`, false)
	if strings.Contains(got, "file://") || strings.Contains(got, "index.htm") || !strings.Contains(got, "<sup>1</sup>") || !strings.Contains(got, "Genesis Chart") || !strings.Contains(got, `href="ANF0506.HTM"`) || !strings.Contains(got, "Chapter I") {
		t.Fatalf("paths = %s", got)
	}
	home, _ := os.UserHomeDir()
	nut := home + "/biblemate/data_custom/books/Strongs - Greek in a Nutshell.book"
	if _, err := os.Stat(nut); err != nil {
		return
	}
	conn, err := OpenReadOnly(nut)
	if err != nil {
		t.Fatal(err)
	}
	var lesson7, lesson5 int
	if err := conn.QueryRow("SELECT rowid FROM Reference WHERE Chapter=? LIMIT 1", "08. Lesson 7").Scan(&lesson7); err != nil {
		t.Fatal(err)
	}
	if err := conn.QueryRow("SELECT rowid FROM Reference WHERE Chapter=? LIMIT 1", "06. Lesson 5 (Sections 57-70)").Scan(&lesson5); err != nil {
		t.Fatal(err)
	}
	live := FetchBookContent(nut, lesson7, false)
	if strings.Contains(live, "file://") || !strings.Contains(live, `emitEvent('book', ['Strongs - Greek in a Nutshell', '06. Lesson 5 (Sections 57-70)'])`) || !strings.Contains(live, "&sect; 61") {
		t.Fatalf("lesson 7 did not open section 61")
	}
	defined := FetchBookContent(nut, lesson5, false)
	if strings.Contains(defined, "file://") || !strings.Contains(defined, `id="bm-sec-61"`) {
		t.Fatal("lesson 5 is missing the section 61 heading")
	}
	talmud := home + "/biblemate/data_custom/books/Rodkinson - Babylonian Talmud.book"
	if _, err := os.Stat(talmud); err != nil {
		return
	}
	conn, err = OpenReadOnly(talmud)
	if err != nil {
		t.Fatal(err)
	}
	var sabbath int
	if err := conn.QueryRow("SELECT rowid FROM Reference WHERE Chapter=? LIMIT 1", "01-Sabbath-01").Scan(&sabbath); err != nil {
		t.Fatal(err)
	}
	page := FetchBookContent(talmud, sabbath, false)
	if strings.Contains(page, "index.htm") || strings.Contains(page, "cdshop") || !strings.Contains(page, "BABYLONIAN TALMUD") {
		t.Fatal("talmud header still shows missing filenames")
	}
	got = PrepareBookHTML(`transfer <a class='ref' href='r<p%3E\\\</p%3E'><p>\\\</p></a> of movable things. <a class='ref' href='r<p%3E\\\</p%3E'>G1</a> <a href="www.DoctorDaveT.com">www.DoctorDaveT.com</a>`, false)
	if strings.Contains(got, "p%3E") || strings.Contains(got, `\`) || !strings.Contains(got, "transfer") || !strings.Contains(got, "of movable things") || !strings.Contains(got, "G1") || !strings.Contains(got, `https://www.DoctorDaveT.com`) {
		t.Fatalf("export = %s", got)
	}
	note := PrepareBookHTML(`courses <a class='ref' href='r<p%3E\\\%27EndNote_Auto.1b%27</p%3E'>(1)</a> end. <p><a class='ref' href='r<p%3E\\\%27EndNote_Auto.1a%27</p%3E'>(1)</a> We may hence correct</p>`, false)
	if strings.Contains(note, "p%3E") || !strings.Contains(note, `href="#bm-en-1"`) || !strings.Contains(note, `id="bm-en-1"`) || !strings.Contains(note, "We may hence correct") {
		t.Fatalf("endnote = %s", note)
	}
	var transfer int
	if err := conn.QueryRow("SELECT rowid FROM Reference WHERE Chapter=? LIMIT 1", "01-Sabbath-10").Scan(&transfer); err != nil {
		t.Fatal(err)
	}
	line := FetchBookContent(talmud, transfer, false)
	if strings.Contains(line, "p%3E") || strings.Contains(line, `\`) || !strings.Contains(line, "constituting transfer") || !strings.Contains(line, "of movable things") {
		t.Fatal("talmud sentence still has the export mark")
	}
	josephus := home + "/biblemate/data_custom/books/Josephus - Library.book"
	if _, err := os.Stat(josephus); err != nil {
		return
	}
	conn, err = OpenReadOnly(josephus)
	if err != nil {
		t.Fatal(err)
	}
	var bio int
	if err := conn.QueryRow("SELECT rowid FROM Reference WHERE Content LIKE '%EndNote_Auto.1a%' LIMIT 1").Scan(&bio); err != nil {
		t.Fatal(err)
	}
	life := FetchBookContent(josephus, bio, false)
	if strings.Contains(life, "p%3E") || !strings.Contains(life, `href="#bm-en-1"`) || !strings.Contains(life, `id="bm-en-1"`) || !strings.Contains(life, "We may hence correct") {
		t.Fatal("josephus endnote did not open")
	}
}

func TestMarvelMapIsAPicture(t *testing.T) {
	got := PrepareBookHTML(`<p>Map: <ref onclick="openMarvelFile('books/Schlegel_The_Land_and_the_Bible/06.4-Mesha.jpg')">06.4-Mesha</ref></p>`, false)
	if strings.Contains(got, "openMarvelFile") || !strings.Contains(got, `src="/bookmedia/Schlegel_The_Land_and_the_Bible/06.4-Mesha.jpg"`) || !strings.Contains(got, `alt="06.4-Mesha"`) {
		t.Fatalf("map = %s", got)
	}
	blocked := PrepareBookHTML(`<ref onclick="openMarvelFile('books/../../secret.jpg')">x</ref>`, false)
	if strings.Contains(blocked, "/bookmedia/") || strings.Contains(blocked, "openMarvelFile") {
		t.Fatalf("blocked = %s", blocked)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/books/Schlegel_The_Land_and_the_Bible.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	conn, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	var id int
	if err := conn.QueryRow("SELECT rowid FROM Reference WHERE Content LIKE '%06.4-Mesha.jpg%' LIMIT 1").Scan(&id); err != nil {
		t.Fatal(err)
	}
	live := FetchBookContent(path, id, false)
	if strings.Contains(live, "openMarvelFile") || !strings.Contains(live, `src="/bookmedia/Schlegel_The_Land_and_the_Bible/06.4-Mesha.jpg"`) {
		t.Fatal("schlegel map was not shown")
	}
	pic := home + "/biblemate/data_custom/books/Schlegel_The_Land_and_the_Bible/06.4-Mesha.jpg"
	if _, err := os.Stat(pic); err != nil {
		t.Fatal("map file missing")
	}
}

func TestBibleTitleOpensThePassage(t *testing.T) {
	got := PrepareBookHTML(`<a href='javascript:void(0)' onclick='document.title="BIBLE:::Genesis 1-2"'>Genesis 1-2</a> Gene<ref onclick='document.title="BIBLE:::sis 47:13-26"'>sis 47:13-26</ref>`, false)
	if strings.Contains(got, "BIBLE:::") || strings.Contains(got, "javascript:") || strings.Contains(got, ">sis ") || !strings.Contains(got, `emitEvent("bcv", [1,1,1])`) || !strings.Contains(got, ">Genesis 1-2</a>") || !strings.Contains(got, `emitEvent('bcv', [1,47,13])`) || !strings.Contains(got, ">Genesis 47:13-26</ref>") {
		t.Fatalf("title = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/books/Graphics_Open_Bible_Stories.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	conn, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	var id int
	if err := conn.QueryRow("SELECT rowid FROM Reference WHERE Chapter=? LIMIT 1", "1. The Creation").Scan(&id); err != nil {
		t.Fatal(err)
	}
	live := FetchBookContent(path, id, false)
	if strings.Contains(live, "BIBLE:::") || !strings.Contains(live, `emitEvent("bcv", [1,1,1])`) || !strings.Contains(live, ">Genesis 1-2<") {
		t.Fatal("creation story did not open Genesis 1")
	}
}

func TestMinistryRefOpensTheVerse(t *testing.T) {
	got := PrepareBookHTML(`<h3><a href="ref:Mat.3.1-12" class="ref">Matthew 3:1-12</a>; <a href="ref:Joh.7.53-8:11" class="ref">John 7:53-8:11</a></h3>`, false)
	if strings.Contains(got, "ref:") || !strings.Contains(got, `emitEvent('bcv', [40,3,1])`) || !strings.Contains(got, ">Matthew 3:1-12</ref>") || !strings.Contains(got, `emitEvent('bcv', [43,7,53])`) || !strings.Contains(got, ">John 7:53-8:11</ref>") {
		t.Fatalf("ministry = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/books/the_ministry_of_jesus.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	conn, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	var id int
	if err := conn.QueryRow("SELECT rowid FROM Reference WHERE Chapter=? LIMIT 1", "John the Baptist Prepares the Way").Scan(&id); err != nil {
		t.Fatal(err)
	}
	live := FetchBookContent(path, id, false)
	if strings.Contains(live, `href="ref:`) || !strings.Contains(live, `emitEvent('bcv', [40,3,1])`) || !strings.Contains(live, `emitEvent('bcv', [41,1,1])`) || !strings.Contains(live, `emitEvent('bcv', [42,3,1])`) {
		t.Fatal("ministry chapter did not open Matthew, Mark, and Luke")
	}
}

func TestBookWebAddressOpensInBrowser(t *testing.T) {
	wiki := PrepareBookHTML(`<a href='http://en.wikipedia.org/wiki/May_30'>May 30</a>`, false)
	if !strings.Contains(wiki, `emitEvent('website', ['http://en.wikipedia.org/wiki/May_30'])`) || strings.Contains(wiki, "http://en.wikipedia.org") && strings.Contains(wiki, "href=") && !strings.Contains(wiki, `href="#"`) {
		t.Fatalf("wikipedia = %s", wiki)
	}
	if strings.Contains(wiki, `href='http://`) || strings.Contains(wiki, `href="http://`) {
		t.Fatalf("wikipedia still navigates the window: %s", wiki)
	}
	ccel := PrepareBookHTML(`<a href="http://www.ccel.org/fathers2/NPNF1-01/TOC.htm">NPNF</a>`, false)
	if !strings.Contains(ccel, `emitEvent('website', ['http://www.ccel.org/fathers2/NPNF1-01/TOC.htm'])`) || strings.Contains(ccel, `href="http://`) {
		t.Fatalf("ccel = %s", ccel)
	}
	sentence := PrepareBookHTML(`<a href="http://on.is" style="color:#2E78C2">on</a>`, false)
	if strings.Contains(sentence, "http://") || strings.Contains(sentence, "website") || !strings.Contains(sentence, ">on</a>") {
		t.Fatalf("sentence fragment = %s", sentence)
	}
	query := PrepareBookHTML(`<a href="https://door43.org/a?b=1&amp;c=2">x</a>`, false)
	if !strings.Contains(query, `emitEvent('website', ['https://door43.org/a?b=1&amp;c=2'])`) {
		t.Fatalf("query = %s", query)
	}
	path := os.Getenv("HOME") + "/biblemate/data/books/Eusebuis - Early Church History - 10 vols.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	var live string
	for _, ch := range FetchBookChapters(path) {
		html := FetchBookContent(path, ch.ID, false)
		if strings.Contains(html, "newadvent.org") {
			live = html
			break
		}
	}
	if live == "" || strings.Contains(live, `href="http://www.newadvent.org`) || strings.Contains(live, `href='http://www.newadvent.org`) || !strings.Contains(live, `emitEvent('website', ['http://www.newadvent.org`) {
		t.Fatalf("eusebius link: %.400s", live)
	}
}

func TestFathersContentsOpenTheHeading(t *testing.T) {
	same := `<p><a href="ANF0506.HTM">Chapter I.-Thales; His Physics and Theology.</a></p><p>Chapter I.-Thales; His Physics and Theology.</p>`
	out := linkLocalPageTargets("", 0, same)
	if strings.Contains(out, "ANF0506.HTM") || !strings.Contains(out, `emitEvent('page', ['bm-pg-1'])`) || !strings.Contains(out, `<span id="bm-pg-1"></span>Chapter I.-Thales`) {
		t.Fatalf("same chapter = %s", out)
	}
	short := linkLocalPageTargets("", 0, `<p><a href="ANF0506.HTM">Book I.</a></p>`)
	if strings.Contains(short, "ANF0506") || strings.Contains(short, "emitEvent") || !strings.Contains(short, "Book I.") {
		t.Fatalf("short label = %s", short)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "SampleFathers.book")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Reference (Chapter TEXT, Content TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO Reference (Chapter, Content) VALUES (?, ?), (?, ?)`,
		"15.01.01 Part 1", `<p><a href="ANF0507.HTM">Chapter XII.-Xenophanes; His Scepticism; His Notions of God and Nature.</a></p>`,
		"15.01.02 Part 2", `<p>Chapter XII.-Xenophanes; His Scepticism; His Notions of God and Nature.</p>`,
	); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	jumped := FetchBookContent(path, 1, false)
	if strings.Contains(jumped, "ANF0507.HTM") || !strings.Contains(jumped, `emitEvent('book', ['SampleFathers', '15.01.02 Part 2'])`) {
		t.Fatalf("other chapter = %s", jumped)
	}
	path = os.Getenv("HOME") + "/biblemate/data/books/Nicene fathers vol 05.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	var live string
	for _, ch := range FetchBookChapters(path) {
		if ch.Title == "15.01.01 Refutation Book I Part 1" {
			live = FetchBookContent(path, ch.ID, false)
			break
		}
	}
	if live == "" || strings.Contains(live, `href="ANF`) || !strings.Contains(live, `emitEvent('page', ['bm-pg-1'])`) || !strings.Contains(live, `emitEvent('book', ['Nicene fathers vol 05', '15.01.02 Refutation Book I Part 2'])`) {
		t.Fatalf("live fathers contents: %.500s", live)
	}
}

func TestHenryOpensOnTheActsChapter(t *testing.T) {
	got := PrepareBookHTML(`<a class='ref' href='rtw://cmt.c7?tid=4795'>Acts 13</a> or <a class='ref' href='rtw://cmt.c7?tid=4800'>14</a>`, false)
	if !strings.Contains(got, `emitEvent('commentary', ['Henry', 'Acts 13', 44, 13])`) || !strings.Contains(got, `emitEvent('commentary', ['Henry', 'Acts 14', 44, 14])`) || strings.Contains(got, "tw://") {
		t.Fatalf("henry = %s", got)
	}
	path := os.Getenv("HOME") + "/biblemate/data_custom/books/Maps_Pauls_Missionary_Journeys.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	var live string
	for _, ch := range FetchBookChapters(path) {
		if ch.Title == "Pauls First Journey" {
			live = FetchBookContent(path, ch.ID, false)
			break
		}
	}
	if live == "" || !strings.Contains(live, `emitEvent('commentary', ['Henry', 'Acts 13', 44, 13])`) || !strings.Contains(live, `emitEvent('commentary', ['Henry', 'Acts 14', 44, 14])`) || strings.Contains(live, "tw://") {
		t.Fatalf("journey = %.500s", live)
	}
}

func TestTemplePassageOpensTheVerse(t *testing.T) {
	got := PrepareBookHTML(`<a href="r../bible.htm?passage=John+20:28">John</a> <a href="r../bible.htm?passage=Luke+23:4,14">Luke</a> <a href="r../bible.htm?passage=Esth+1">The book of Esther</a> <a href="rredirect.htm?url=http://www.christiananswers.net/q-abr/abr-a002.html">More...</a> <a href="redirect.htm?url=../details/showbread.htm">Showbread</a>`, false)
	if !strings.Contains(got, `emitEvent('bcv', [43,20,28])`) || !strings.Contains(got, ">John</a>") || !strings.Contains(got, `emitEvent('bcv', [42,23,4])`) || !strings.Contains(got, `emitEvent('bcv', [17,1,1])`) {
		t.Fatalf("passages = %s", got)
	}
	if !strings.Contains(got, `emitEvent('website', ['http://www.christiananswers.net/q-abr/abr-a002.html'])`) || strings.Contains(got, "showbread.htm") || strings.Contains(got, "redirect.htm") || !strings.Contains(got, "Showbread") {
		t.Fatalf("redirect = %s", got)
	}
	path := os.Getenv("HOME") + "/biblemate/data_custom/books/3-D_Bible.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	var live string
	for _, ch := range FetchBookChapters(path) {
		if ch.Title == "The Entrance" {
			live = FetchBookContent(path, ch.ID, false)
			break
		}
	}
	if live == "" || !strings.Contains(live, `emitEvent('bcv', [43,20,28])`) || !strings.Contains(live, `emitEvent('bcv', [40,28,18])`) || strings.Contains(live, "bible.htm?passage") {
		t.Fatalf("entrance = %.400s", live)
	}
}

func TestDanielHeadingOpensTheChapter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "SampleDaniel.book")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Reference (Chapter TEXT, Content TEXT)`); err != nil {
		t.Fatal(err)
	}
	contents := `<p><a href="TP.htm"><span style="font-weight: 400">Title Page</span></a></p>` +
		`<p><a href="Dan_Int.htm"><span style="font-weight: 400">Introduction</span></a></p>` +
		`<p><a href="Dan_02.htm"><span style="font-weight: 400">Nebuchadnezzar's Dream</span></a></p>` +
		`<p><a href="Dan_04.htm"><span style="font-weight: 400">Nebuchadnezzar's Dream Vision, His Insanity and Restoration</span></a></p>` +
		`<p><a href="Dan_08.htm"><span style="font-weight: 400">The Vision of the Ram and He-Goat</span></a></p>`
	if _, err := conn.Exec(`INSERT INTO Reference (Chapter, Content) VALUES (?, ?), (?, ?), (?, ?), (?, ?), (?, ?)`,
		"01 - Forward", contents,
		"0 - Title", `<title>Gaebelein - The Prophet Daniel - Title Page</title><p>The Prophet Daniel</p>`,
		"03 - Chapter2", `<h4><b>Nebuchadnezzar's Dream </b></h4><p>The second chapter introduces the dream.</p>`,
		"06 - Chapter4", `<h4><b>Nebuchadnezzar&#39;s Dream Vision. His Insanity and Restoration </b></h4><p>Nebuchadnezzar's Dream is told again.</p>`,
		"11 - Chapter8", `<p><span style="font-weight:bold;">The Vision of the Ram and He-Goat </span></p>`,
	); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	got := FetchBookContent(path, 1, false)
	if !strings.Contains(got, `emitEvent('book', ['SampleDaniel', '0 - Title'])`) || !strings.Contains(got, ">Title Page</span></a>") {
		t.Fatalf("title page = %s", got)
	}
	if !strings.Contains(got, `emitEvent('book', ['SampleDaniel', '03 - Chapter2'])`) || !strings.Contains(got, ">Nebuchadnezzar's Dream</span></a>") {
		t.Fatalf("dream = %s", got)
	}
	if !strings.Contains(got, `emitEvent('book', ['SampleDaniel', '06 - Chapter4'])`) || !strings.Contains(got, "Dream Vision") {
		t.Fatalf("vision = %s", got)
	}
	if !strings.Contains(got, `emitEvent('book', ['SampleDaniel', '11 - Chapter8'])`) {
		t.Fatalf("ram = %s", got)
	}
	if strings.Contains(got, ">Introduction</span></a>") || !strings.Contains(got, ">Introduction</span>") {
		t.Fatalf("introduction = %s", got)
	}
	livePath := os.Getenv("HOME") + "/biblemate/data_custom/books/Prophet_Daniel.book"
	if _, err := os.Stat(livePath); err != nil {
		return
	}
	var live string
	for _, ch := range FetchBookChapters(livePath) {
		if ch.Title == "01 - Forward" {
			live = FetchBookContent(livePath, ch.ID, false)
			break
		}
	}
	if live == "" || !strings.Contains(live, `emitEvent('book', ['Prophet_Daniel', '0 - Title'])`) || !strings.Contains(live, `emitEvent('book', ['Prophet_Daniel', '03 - Chapter2'])`) || !strings.Contains(live, `emitEvent('book', ['Prophet_Daniel', '06 - Chapter4'])`) || !strings.Contains(live, `emitEvent('book', ['Prophet_Daniel', '11 - Chapter8'])`) || !strings.Contains(live, `emitEvent('book', ['Prophet_Daniel', '17 - Questions_and_Answers'])`) || strings.Contains(live, ">Introduction</span></a>") {
		t.Fatalf("daniel contents: %.600s", live)
	}
}

func TestGrammarHeadingOpensItsChapter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "SampleGrammar.book")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Reference (Chapter TEXT, Content TEXT)`); err != nil {
		t.Fatal(err)
	}
	intro := `<p><a class='dict' href='#j Hebrew Morphology Codes'>here in this document</a> <a href='#12'>12</a> <a href='#j Material'>Material</a> <a href='#j Introduction'>this chapter</a></p>`
	if _, err := conn.Exec(`INSERT INTO Reference (Chapter, Content) VALUES (?, ?), (?, ?)`,
		"Introduction", intro,
		"Hebrew Morphology Codes", `<p>codes</p>`,
	); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	out := FetchBookContent(path, 1, false)
	if !strings.Contains(out, `emitEvent('book', ['SampleGrammar', 'Hebrew Morphology Codes'])`) || !strings.Contains(out, "here in this document") {
		t.Fatalf("heading = %s", out)
	}
	if !strings.Contains(out, `href='#12'`) || !strings.Contains(out, `href='#j Material'`) || !strings.Contains(out, `href='#j Introduction'`) {
		t.Fatalf("notes were rewritten: %s", out)
	}
	if strings.Contains(out, `href='#j Hebrew Morphology Codes'`) {
		t.Fatalf("heading still a hash: %s", out)
	}
	livePath := os.Getenv("HOME") + "/biblemate/data/books/UnfoldindWord_Hebrew_Grammar.book"
	if _, err := os.Stat(livePath); err != nil {
		return
	}
	var live string
	for _, ch := range FetchBookChapters(livePath) {
		if ch.Title == "Introduction" {
			live = FetchBookContent(livePath, ch.ID, false)
			break
		}
	}
	if live == "" || strings.Contains(live, `href='#j Hebrew Morphology Codes'`) || !strings.Contains(live, `emitEvent('book', ['UnfoldindWord_Hebrew_Grammar', 'Hebrew Morphology Codes'])`) {
		t.Fatalf("live grammar heading: %.400s", live)
	}
}

func TestWarsContentsOpensTheChapter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "SampleWars.book")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Reference (Chapter TEXT, Content TEXT)`); err != nil {
		t.Fatal(err)
	}
	contents := `<p><span style="font-weight:bold;">The Wars</span></p><p><span style="font-weight:bold;">Preface</span></p><p><span style="font-weight:bold;">Book 1</span> - From the taking</p><p class="indent1"><span style="font-weight:bold;">Chapter 1</span> - How the city was taken.</p>`
	body := `<p><span style="font-weight:bold;">Chapter 2</span> stays in the narrative.</p>`
	if _, err := conn.Exec(`INSERT INTO Reference (Chapter, Content) VALUES (?, ?), (?, ?), (?, ?)`,
		"Contents", contents,
		"Preface", `<p>preface</p>`,
		"Book 1, Chapter 1", body,
	); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	out := FetchBookContent(path, 1, false)
	if !strings.Contains(out, `emitEvent('book', ['SampleWars', 'Preface'])`) || !strings.Contains(out, `emitEvent('book', ['SampleWars', 'Book 1, Chapter 1'])`) {
		t.Fatalf("contents = %s", out)
	}
	if strings.Contains(out, `emitEvent('book', ['SampleWars', 'The Wars'])`) || strings.Contains(out, `'>Book 1</ref>`) {
		t.Fatalf("title or book heading became a link: %s", out)
	}
	narrative := FetchBookContent(path, 3, false)
	if strings.Contains(narrative, "emitEvent") || !strings.Contains(narrative, ">Chapter 2</span>") {
		t.Fatalf("narrative = %s", narrative)
	}
	livePath := os.Getenv("HOME") + "/biblemate/data/books/wars_of_the_jews.book"
	if _, err := os.Stat(livePath); err != nil {
		return
	}
	var live string
	for _, ch := range FetchBookChapters(livePath) {
		if ch.Title == "Contents" {
			live = FetchBookContent(livePath, ch.ID, false)
			break
		}
	}
	if live == "" || !strings.Contains(live, `emitEvent('book', ['wars_of_the_jews', 'Preface'])`) || !strings.Contains(live, `emitEvent('book', ['wars_of_the_jews', 'Book 1, Chapter 1'])`) || strings.Contains(live, `'>The Wars Of The Jews</ref>`) {
		t.Fatalf("live wars contents: %.400s", live)
	}
}

func TestWorkChapterOpensItsPart(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "SampleCelsus.book")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Reference (Chapter TEXT, Content TEXT)`); err != nil {
		t.Fatal(err)
	}
	part1 := `<p><a href="ANF0455.HTM">Chapter I.</a></p><p><a href="ANF0455.HTM">Chapter XVI.</a></p><p><a href="ANF0455.HTM">Chapter XI.-The Rule of Veiling.</a></p><p><a href="ANF0455.HTM">Book II.</a></p><p style="margin-left:36pt;">Chapter I.</p><p>opens here</p>`
	if _, err := conn.Exec(`INSERT INTO Reference (Chapter, Content) VALUES (?, ?), (?, ?), (?, ?), (?, ?), (?, ?), (?, ?)`,
		"14.03.18 Against Celsus Book I Part 1", part1,
		"14.03.19 Against Celsus Book I Part 2", `<p style="margin-left:36pt;">Chapter XVI.</p><p>Chapter XI.-The Rule of Veiling.</p>`,
		"14.03.22 Against Celsus Book II Part 1", `<p style="margin-left:36pt;">Chapter XVI.</p><p>Book II.</p>`,
		"Other Work", `<p><a href="ANF0455.HTM">Chapter XVI.</a></p>`,
		"14.02.04 Instruct of Commodianus Pt 1", `<p><a href="ANF0438.HTM">XXXV. -Of the Tree of Life and Death.</a></p>`,
		"14.02.05 Instruct of Commodianus Pt 2", `<p>XXXV. -Of the Tree of Life and Death.</p>`,
	); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	out := FetchBookContent(path, 1, false)
	if !strings.Contains(out, `emitEvent('page', ['bm-wc-1'])`) || !strings.Contains(out, `id="bm-wc-1"`) || !strings.Contains(out, `emitEvent('book', ['SampleCelsus', '14.03.19 Against Celsus Book I Part 2'])`) || !strings.Contains(out, ">Chapter XI.-The Rule of Veiling.</ref>") || strings.Contains(out, ">Book II.</ref>") {
		t.Fatalf("part 1 = %s", out)
	}
	other := FetchBookContent(path, 4, false)
	if strings.Contains(other, "emitEvent('book'") {
		t.Fatalf("other work = %s", other)
	}
	pt := FetchBookContent(path, 5, false)
	if !strings.Contains(pt, `emitEvent('book', ['SampleCelsus', '14.02.05 Instruct of Commodianus Pt 2'])`) || !strings.Contains(pt, ">XXXV. -Of the Tree of Life and Death.</ref>") {
		t.Fatalf("pt = %s", pt)
	}
	livePath := os.Getenv("HOME") + "/biblemate/data/books/Nicene fathers vol 04.book"
	if _, err := os.Stat(livePath); err != nil {
		return
	}
	var live string
	for _, ch := range FetchBookChapters(livePath) {
		if ch.Title == "14.03.18 Against Celsus Book I Part 1" {
			live = FetchBookContent(livePath, ch.ID, false)
			break
		}
	}
	if live == "" || !strings.Contains(live, `emitEvent('page', ['bm-wc-1'])`) || !strings.Contains(live, ">Chapter I.</a>") || !strings.Contains(live, `emitEvent('book', ['Nicene fathers vol 04', '14.03.19 Against Celsus Book I Part 2'])`) || !strings.Contains(live, ">Chapter XVI.</ref>") {
		t.Fatalf("live celsus: %.400s", live)
	}
	var commod string
	for _, ch := range FetchBookChapters(livePath) {
		if ch.Title == "14.02.04 Instruct of Commodianus Pt 1" {
			commod = FetchBookContent(livePath, ch.ID, false)
			break
		}
	}
	if commod == "" || !strings.Contains(commod, `emitEvent('book', ['Nicene fathers vol 04', '14.02.05 Instruct of Commodianus Pt 2'])`) || !strings.Contains(commod, ">XXXV. -Of the Tree of Life and Death.</ref>") {
		t.Fatalf("live commodianus: %.400s", commod)
	}
}

func TestTreatiseIndexOpensOneChapter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "SampleTreatises.book")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Reference (Chapter TEXT, Content TEXT)`); err != nil {
		t.Fatal(err)
	}
	index := `<p><a href="ANF05109.HTM">VII</a></p><p><a href="ANF05109.HTM">XII</a></p><p><a href="ANF05109.HTM">XXII</a></p>`
	if _, err := conn.Exec(`INSERT INTO Reference (Chapter, Content) VALUES (?, ?), (?, ?), (?, ?), (?, ?), (?, ?)`,
		"15.14.00 Treatises of Cyprian Index", index,
		"15.14.07 Treatise VII On Mortality", `<p>seven</p>`,
		"15.14.12 Treatise XII Against Jews Part 1", `<p>part</p>`,
		"15.14.13 Treatise XII Against Jews Part 2", `<p>part</p>`,
		"15.09.01 Fragments of Hippolytus Pt. 1", `<p><a href="ANF0517.HTM">VII</a></p>`,
	); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	out := FetchBookContent(path, 1, false)
	if !strings.Contains(out, `emitEvent('book', ['SampleTreatises', '15.14.07 Treatise VII On Mortality'])`) || !strings.Contains(out, ">VII</ref>") || strings.Contains(out, "Treatise XII") || strings.Contains(out, ">XXII</ref>") {
		t.Fatalf("index = %s", out)
	}
	body := FetchBookContent(path, 5, false)
	if strings.Contains(body, "emitEvent('book'") {
		t.Fatalf("fragment = %s", body)
	}
	livePath := os.Getenv("HOME") + "/biblemate/data/books/Nicene fathers vol 05.book"
	if _, err := os.Stat(livePath); err != nil {
		return
	}
	var live string
	for _, ch := range FetchBookChapters(livePath) {
		if ch.Title == "15.14.00 Treatises of Cyprian Index" {
			live = FetchBookContent(livePath, ch.ID, false)
			break
		}
	}
	if live == "" || !strings.Contains(live, `emitEvent('book', ['Nicene fathers vol 05', '15.14.07 Treatise VII On Mortality'])`) || !strings.Contains(live, ">VII</ref>") || strings.Contains(live, "Treatise XII") {
		t.Fatalf("live cyprian: %.400s", live)
	}
}

func TestLetterIndexOpensTheChapter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "SampleLetters.book")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Reference (Chapter TEXT, Content TEXT)`); err != nil {
		t.Fatal(err)
	}
	index := `<p><a href="NPNF2062.HTM">Letter I. To Innocent.</a></p><p><a href="NPNF2062.HTM">Letter IV. To Florentius.</a></p><p><a href="NPNF2062.HTM">Letter XXII. Long.</a></p>`
	body := `<p>Letter I said</p><a href="NPNF2062.HTM">Letter IV. To Florentius.</a><p style="margin-left:72pt;">Letter IV</p>`
	vol := `<p style="margin-left:72pt;">Letter I</p><p style="margin-left:72pt;">Letter XXII</p>`
	if _, err := conn.Exec(`INSERT INTO Reference (Chapter, Content) VALUES (?, ?), (?, ?), (?, ?), (?, ?), (?, ?), (?, ?)`,
		"26.01.00 Index of Jerome Letters", index,
		"26.01.01 Letters I-III", body,
		"26.01.02 Letters IV-VII", `<p>four</p>`,
		"26.01.06 Letters XXII Part 1", `<p>part</p>`,
		"26.01.07 Letters XXII Part 2", `<p>part</p>`,
		"28.00.00 Post-Nicene Fathers Vol 8", vol,
	); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	out := FetchBookContent(path, 1, false)
	if !strings.Contains(out, `emitEvent('book', ['SampleLetters', '26.01.01 Letters I-III'])`) || !strings.Contains(out, `emitEvent('book', ['SampleLetters', '26.01.02 Letters IV-VII'])`) || strings.Contains(out, "XXII Part") {
		t.Fatalf("index = %s", out)
	}
	chapter := FetchBookContent(path, 2, false)
	if !strings.Contains(chapter, `emitEvent('book', ['SampleLetters', '26.01.02 Letters IV-VII'])`) || !strings.Contains(chapter, "Letter I said") || strings.Contains(chapter, ">Letter IV</ref>") {
		t.Fatalf("body = %s", chapter)
	}
	page := FetchBookContent(path, 6, false)
	if !strings.Contains(page, `emitEvent('book', ['SampleLetters', '26.01.01 Letters I-III'])`) || strings.Contains(page, ">Letter XXII</ref>") {
		t.Fatalf("volume = %s", page)
	}
	livePath := os.Getenv("HOME") + "/biblemate/data/books/Post-nicene fathers vol 06.book"
	if _, err := os.Stat(livePath); err != nil {
		return
	}
	var live string
	for _, ch := range FetchBookChapters(livePath) {
		if ch.Title == "26.01.00 Index of Jerome Letters" {
			live = FetchBookContent(livePath, ch.ID, false)
			break
		}
	}
	if live == "" || !strings.Contains(live, `emitEvent('book', ['Post-nicene fathers vol 06', '26.01.01 Letters I-III'])`) || !strings.Contains(live, ">Letter I. To Innocent.</ref>") || !strings.Contains(live, `emitEvent('book', ['Post-nicene fathers vol 06', '26.01.06 Letters XXII Part 1'])`) || strings.Contains(live, "Letters XXII Part 2") {
		t.Fatalf("live jerome: %.400s", live)
	}
	vol8 := os.Getenv("HOME") + "/biblemate/data/books/Post-nicene fathers vol 08.book"
	var eighth string
	for _, ch := range FetchBookChapters(vol8) {
		if ch.Title == "28.00.00 Post-Nicene Fathers Vol 8" {
			eighth = FetchBookContent(vol8, ch.ID, false)
			break
		}
	}
	if eighth == "" || !strings.Contains(eighth, `emitEvent('book', ['Post-nicene fathers vol 08', '28.02.01 Letter I-VI'])`) || !strings.Contains(eighth, ">Letter I</ref>") {
		t.Fatalf("live vol 8: %.400s", eighth)
	}
}

func TestIndentedContentsOpensOneChapter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "SampleFathers.book")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Reference (Chapter TEXT, Content TEXT)`); err != nil {
		t.Fatal(err)
	}
	toc := `<p style="margin-left:36pt;">Epistle to Diognetus</p><p style="margin-left:36pt;">Martyrdom</p><p style="margin-left:108pt;">Book I</p><p style="margin-left:36pt;">Preface</p><p style="margin-left:72pt;font-style:italic;">I. On the Pallium</p><p style="margin-left:72pt;font-style:italic;">II. On the Apparel of Women</p><p style="text-align:center;">LIFE OF CONSTANTINE</p><p style="text-align:center;">AMBROSE</p><p style="margin-left:36pt;font-size:13.5pt;font-weight:bold;">Gregory the Great</p><p style="margin-left:36pt;font-size:13.5pt;font-weight:bold;">St. Ambrose</p>`
	if _, err := conn.Exec(`INSERT INTO Reference (Chapter, Content) VALUES (?, ?), (?, ?), (?, ?), (?, ?), (?, ?), (?, ?), (?, ?), (?, ?), (?, ?), (?, ?), (?, ?), (?, ?), (?, ?), (?, ?)`,
		"1.00.01 Vol. 1 - Title & Contents", toc,
		"1.02.02 Mathetes - Epistle to Diognetus", `<p>letter</p>`,
		"1.03.03 Polycarp - Epistle Concering Martyrdom", `<p style="margin-left:36pt;">Epistle to Diognetus</p>`,
		"1.04.12 Ignatius - Martyrdom", `<p>death</p>`,
		"11.01.01 Augustin Book I Ch 1-9", `<p>one</p>`,
		"11.01.02 Augustine Book I Ch 10-18", `<p>two</p>`,
		"1.00.02 Vol. 1 - Preface", `<p>preface</p>`,
		"11.01.00 Translator's Preface", `<p>translator</p>`,
		`14.01.01 Tertullian "On the Pallium"`, `<p>cloak</p>`,
		"14.01.02 Womens Apparel Book 1", `<p>one</p>`,
		"14.01.03 Womens Apparel Book 2", `<p>two</p>`,
		"21.03.00 Life of Constantine", `<p>life</p>`,
		"30.01.00 Prolegomena to St. Ambrose", `<p>prolegomena</p>`,
		"33.01.00 Gregory the Great", `<p>gregory</p>`,
	); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	out := FetchBookContent(path, 1, false)
	if !strings.Contains(out, `emitEvent('book', ['SampleFathers', '1.02.02 Mathetes - Epistle to Diognetus'])`) || !strings.Contains(out, ">Epistle to Diognetus</ref>") {
		t.Fatalf("diognetus = %s", out)
	}
	if !strings.Contains(out, `emitEvent('book', ['SampleFathers', '14.01.01 Tertullian &#34;On the Pallium&#34;'])`) || !strings.Contains(out, ">I. On the Pallium</ref>") {
		t.Fatalf("pallium = %s", out)
	}
	if !strings.Contains(out, `emitEvent('book', ['SampleFathers', '21.03.00 Life of Constantine'])`) || !strings.Contains(out, ">LIFE OF CONSTANTINE</ref>") {
		t.Fatalf("constantine = %s", out)
	}
	if !strings.Contains(out, `emitEvent('book', ['SampleFathers', '33.01.00 Gregory the Great'])`) || !strings.Contains(out, ">Gregory the Great</ref>") {
		t.Fatalf("gregory = %s", out)
	}
	if strings.Contains(out, ">Martyrdom</ref>") || strings.Contains(out, ">Book I</ref>") || strings.Contains(out, ">Preface</ref>") || strings.Contains(out, ">II. On the Apparel of Women</ref>") || strings.Contains(out, ">AMBROSE</ref>") || strings.Contains(out, ">St. Ambrose</ref>") {
		t.Fatalf("ambiguous line = %s", out)
	}
	body := FetchBookContent(path, 3, false)
	if strings.Contains(body, "emitEvent") {
		t.Fatalf("body = %s", body)
	}
	livePath := os.Getenv("HOME") + "/biblemate/data/books/Ante-nicene fathers volume 1.book"
	if _, err := os.Stat(livePath); err != nil {
		return
	}
	var live string
	for _, ch := range FetchBookChapters(livePath) {
		if ch.Title == "1.00.01 Vol. 1 - Title & Contents" {
			live = FetchBookContent(livePath, ch.ID, false)
			break
		}
	}
	if live == "" || !strings.Contains(live, `emitEvent('book', ['Ante-nicene fathers volume 1', '1.02.02 Mathetes - Epistle to Diognetus'])`) || !strings.Contains(live, ">Martyrdom</p>") || strings.Contains(live, ">Martyrdom</ref>") {
		t.Fatalf("live ante-nicene: %.400s", live)
	}
	nicene := os.Getenv("HOME") + "/biblemate/data/books/Nicene fathers vol 01.book"
	var index string
	for _, ch := range FetchBookChapters(nicene) {
		if ch.Title == "11.00.00 Content, Life and Index" {
			index = FetchBookContent(nicene, ch.ID, false)
			break
		}
	}
	if !strings.Contains(index, `emitEvent('book', ['Nicene fathers vol 01', '11.02.01 Augustine Book II'])`) || !strings.Contains(index, `11.01.00 Translator\&#39;s Preface`) || !strings.Contains(index, ">Book I</p>") || strings.Contains(index, ">Book I</ref>") {
		t.Fatalf("live nicene: %.400s", index)
	}
	vol9 := os.Getenv("HOME") + "/biblemate/data/books/Nicene fathers vol 09.book"
	var ninth string
	for _, ch := range FetchBookChapters(vol9) {
		if ch.Title == "19.00.00 Nicene Fathers Vol IX" {
			ninth = FetchBookContent(vol9, ch.ID, false)
			break
		}
	}
	if ninth == "" || !strings.Contains(ninth, `emitEvent('book', ['Nicene fathers vol 09', '19.01.01 The Priesthood Book I'])`) || !strings.Contains(ninth, ">To Olympias</p>") || strings.Contains(ninth, ">To Olympias</ref>") || !strings.Contains(ninth, `emitEvent('book', ['Nicene fathers vol 09', '19.01.00 St. John Chrysostom'])`) || !strings.Contains(ninth, ">St. John Chrysostom</ref>") {
		t.Fatalf("live nicene 9: %.400s", ninth)
	}
	vol4 := os.Getenv("HOME") + "/biblemate/data/books/Nicene fathers vol 04.book"
	var fourth string
	for _, ch := range FetchBookChapters(vol4) {
		if ch.Title == "14.00.00 Vol IV Index and Notes" {
			fourth = FetchBookContent(vol4, ch.ID, false)
			break
		}
	}
	if fourth == "" || !strings.Contains(fourth, `emitEvent('book', ['Nicene fathers vol 04', '14.01.01 Tertullian &#34;On the Pallium&#34;'])`) || !strings.Contains(fourth, ">I. On the Pallium</ref>") || strings.Contains(fourth, ">II. On the Apparel of Women</ref>") {
		t.Fatalf("live nicene 4: %.500s", fourth)
	}
	anf1 := os.Getenv("HOME") + "/biblemate/data/books/Ante-nicene fathers volume 1.book"
	var notice string
	for _, ch := range FetchBookChapters(anf1) {
		if ch.Title == "1.00.01 Vol. 1 - Title & Contents" {
			notice = FetchBookContent(anf1, ch.ID, false)
			break
		}
	}
	if notice == "" || !strings.Contains(notice, `emitEvent('book', ['Ante-nicene fathers volume 1', '1.00.04 Vol. 1 - Introductory Notice'])`) || !strings.Contains(notice, ">Introductory Notice</ref>") {
		t.Fatalf("live introductory notice: %.300s", notice)
	}
	post := os.Getenv("HOME") + "/biblemate/data/books/Post-nicene fathers vol 01.book"
	var constantine string
	for _, ch := range FetchBookChapters(post) {
		if ch.Title == "21.00.00 Post--Nicene Fathers Vol 1" {
			constantine = FetchBookContent(post, ch.ID, false)
			break
		}
	}
	if constantine == "" || !strings.Contains(constantine, `emitEvent('book', ['Post-nicene fathers vol 01', '21.03.00 Life of Constantine'])`) || !strings.Contains(constantine, ">LIFE OF CONSTANTINE</ref>") {
		t.Fatalf("live constantine: %.300s", constantine)
	}
	ambroseBook := os.Getenv("HOME") + "/biblemate/data/books/Post-nicene fathers vol 10.book"
	var ambrose string
	for _, ch := range FetchBookChapters(ambroseBook) {
		if ch.Title == "30.00.00 Post-Nicene Fathers Vol 10" {
			ambrose = FetchBookContent(ambroseBook, ch.ID, false)
			break
		}
	}
	if ambrose == "" || strings.Contains(ambrose, ">AMBROSE</ref>") || strings.Contains(ambrose, ">St. Ambrose</ref>") {
		t.Fatalf("live ambrose: %.300s", ambrose)
	}
	socratesBook := os.Getenv("HOME") + "/biblemate/data/books/Post-nicene fathers vol 02.book"
	var socrates string
	for _, ch := range FetchBookChapters(socratesBook) {
		if ch.Title == "22.00.00 Post--Nicene Fathers Vol 2" {
			socrates = FetchBookContent(socratesBook, ch.ID, false)
			break
		}
	}
	if socrates == "" || !strings.Contains(socrates, `emitEvent('book', ['Post-nicene fathers vol 02', '22.01.00 Socrates Scholasticus'])`) || !strings.Contains(socrates, ">Socrates Scholasticus</ref>") {
		t.Fatalf("live socrates: %.300s", socrates)
	}
	creedBook := os.Getenv("HOME") + "/biblemate/data/books/Ante-nicene fathers volume 7.book"
	var creed string
	for _, ch := range FetchBookChapters(creedBook) {
		if ch.Title == "7.00.01 Vol. 7 - Title & Contents" {
			creed = FetchBookContent(creedBook, ch.ID, false)
			break
		}
	}
	if creed == "" || !strings.Contains(creed, `emitEvent('book', ['Ante-nicene fathers volume 7', '7.09.01 The Nicene Creed'])`) || !strings.Contains(creed, ">The Nicene Creed.</ref>") || strings.Contains(creed, ">Introductory Notice</ref>") {
		t.Fatalf("live creed: %.400s", creed)
	}
	if !strings.Contains(creed, `emitEvent('book', ['Ante-nicene fathers volume 7', '7.00.02 Vol. 7 - Translators'])`) || !strings.Contains(creed, ">Translators</ref>") {
		t.Fatalf("live translators: %.400s", creed)
	}
	vol1 := os.Getenv("HOME") + "/biblemate/data/books/Ante-nicene fathers volume 1.book"
	var apology string
	for _, ch := range FetchBookChapters(vol1) {
		if ch.Title == "1.00.01 Vol. 1 - Title & Contents" {
			apology = FetchBookContent(vol1, ch.ID, false)
			break
		}
	}
	if apology == "" || !strings.Contains(apology, `emitEvent('book', ['Ante-nicene fathers volume 1', '1.07.05 Justin Martyr - Second Apology'])`) || !strings.Contains(apology, ">The Second Apology</ref>") {
		t.Fatal("live Second Apology stayed text")
	}
	vol6 := os.Getenv("HOME") + "/biblemate/data/books/Ante-nicene fathers volume 6.book"
	var faith string
	for _, ch := range FetchBookChapters(vol6) {
		if ch.Title == "6.00.01 Vol. 6 - Title & Contents" {
			faith = FetchBookContent(vol6, ch.ID, false)
			break
		}
	}
	if faith == "" || !strings.Contains(faith, `emitEvent('book', ['Ante-nicene fathers volume 6', '6.01.02 Gregory - Writings - Declaration of Faith'])`) || !strings.Contains(faith, ">A Declaration of Faith</ref>") {
		t.Fatal("live Declaration of Faith stayed text")
	}
}

func TestHistoryContentsOpensTheChapter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "SampleHistory.book")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Reference (Chapter TEXT, Content TEXT)`); err != nil {
		t.Fatal(err)
	}
	toc := `<td><span style="font-weight: 700">TITLE PAGE</a></span></td><td><span style="font-weight: 700">CHAPTER 1</a></span></td><td>>CHAPTER 2</a></td><td>PREFACE THE EXODUS</a></td><td>THE WANDERINGS IN THE WILDERNESS</td>`
	if _, err := conn.Exec(`INSERT INTO Reference (Chapter, Content) VALUES (?, ?), (?, ?), (?, ?), (?, ?)`,
		"02 - Contents", toc,
		"0 - Title", `<p>title</p>`,
		"05 - Chapter1", `<p>CHAPTER 9</a></p>`,
		"06 - Chapter2", `<p>two</p>`,
	); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	out := FetchBookContent(path, 1, false)
	if !strings.Contains(out, `emitEvent('book', ['SampleHistory', '0 - Title'])`) || !strings.Contains(out, `emitEvent('book', ['SampleHistory', '05 - Chapter1'])`) || !strings.Contains(out, `emitEvent('book', ['SampleHistory', '06 - Chapter2'])`) || !strings.Contains(out, ">CHAPTER 2</ref>") {
		t.Fatalf("contents = %s", out)
	}
	if strings.Contains(out, ">CHAPTER 2</a>") || strings.Contains(out, "EXODUS</ref>") || strings.Contains(out, "WILDERNESS</ref>") {
		t.Fatalf("section heading linked = %s", out)
	}
	body := FetchBookContent(path, 3, false)
	if strings.Contains(body, "emitEvent") {
		t.Fatalf("chapter body = %s", body)
	}
	livePath := os.Getenv("HOME") + "/biblemate/data/books/OT_History1.book"
	if _, err := os.Stat(livePath); err != nil {
		return
	}
	var live string
	for _, ch := range FetchBookChapters(livePath) {
		if ch.Title == "02 - Contents" {
			live = FetchBookContent(livePath, ch.ID, false)
			break
		}
	}
	if live == "" || !strings.Contains(live, `emitEvent('book', ['OT_History1', '05 - Chapter1'])`) || !strings.Contains(live, `emitEvent('book', ['OT_History1', '0 - Title'])`) || !strings.Contains(live, `emitEvent('book', ['OT_History1', '01 - Preface'])`) || strings.Contains(live, "garden of Eden</ref>") {
		t.Fatalf("live history: %.400s", live)
	}
	vol2 := os.Getenv("HOME") + "/biblemate/data/books/OT_History2.book"
	var second string
	for _, ch := range FetchBookChapters(vol2) {
		if ch.Title == "02 - Contents" {
			second = FetchBookContent(vol2, ch.ID, false)
			break
		}
	}
	if !strings.Contains(second, `emitEvent('book', ['OT_History2', '10 - Chapter8'])`) || strings.Contains(second, "EXODUS</ref>") || strings.Contains(second, "WILDERNESS</ref>") {
		t.Fatalf("live history 2: %.400s", second)
	}
	vol3 := os.Getenv("HOME") + "/biblemate/data/books/OT_History3.book"
	var third string
	for _, ch := range FetchBookChapters(vol3) {
		if ch.Title == "02 - Contents" {
			third = FetchBookContent(vol3, ch.ID, false)
			break
		}
	}
	if !strings.Contains(third, `emitEvent('book', ['OT_History3', '11 - Chapter9'])`) || !strings.Contains(third, ">CHAPTER 9</ref>") || strings.Contains(third, ">CHAPTER 9</a>") {
		t.Fatalf("live history 3: %.400s", third)
	}
}

func TestLibraryContentsOpensOneChapter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "SampleLibrary.book")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Reference (Chapter TEXT, Content TEXT)`); err != nil {
		t.Fatal(err)
	}
	toc := `<p style="margin-left:36pt;">The Third Book</p><p style="margin-left:36pt;">The Fourth Book</p><p style="margin-left:36pt;">Not A Chapter</p>`
	if _, err := conn.Exec(`INSERT INTO Reference (Chapter, Content) VALUES (?, ?), (?, ?), (?, ?), (?, ?)`,
		"002. Table of Contents", toc,
		"073. Vol 01 - THE THIRD BOOK.", `<p>third</p>`,
		"080. Vol 01 - THE FOURTH BOOK", `<p style="margin-left:36pt;">The Third Book</p>`,
		"405. Vol 08 - THE FOURTH BOOK", `<p>fourth</p>`,
	); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	out := FetchBookContent(path, 1, false)
	if !strings.Contains(out, `emitEvent('book', ['SampleLibrary', '073. Vol 01 - THE THIRD BOOK.'])`) || !strings.Contains(out, ">The Third Book</ref>") {
		t.Fatalf("third book = %s", out)
	}
	if strings.Contains(out, "FOURTH BOOK") || !strings.Contains(out, ">The Fourth Book</p>") || !strings.Contains(out, ">Not A Chapter</p>") {
		t.Fatalf("ambiguous line = %s", out)
	}
	body := FetchBookContent(path, 3, false)
	if strings.Contains(body, "emitEvent") {
		t.Fatalf("body chapter = %s", body)
	}
	livePath := os.Getenv("HOME") + "/biblemate/data/books/Wesley - A Christian Library - Part 1.book"
	if _, err := os.Stat(livePath); err != nil {
		return
	}
	var live string
	for _, ch := range FetchBookChapters(livePath) {
		if ch.Title == "002. Table of Contents" {
			live = FetchBookContent(livePath, ch.ID, false)
			break
		}
	}
	if live == "" || !strings.Contains(live, `emitEvent('book', ['Wesley - A Christian Library - Part 1', '073. Vol 01 - THE THIRD BOOK.'])`) || !strings.Contains(live, ">The Homilies Of Macarius</p>") || !strings.Contains(live, ">Acts and Monuments of the Christian Martyrs, Part I</p>") {
		t.Fatalf("live wesley contents: %.300s", live)
	}
	part2 := os.Getenv("HOME") + "/biblemate/data/books/Wesley - A Christian Library - Part 2.book"
	if _, err := os.Stat(part2); err != nil {
		return
	}
	var second string
	for _, ch := range FetchBookChapters(part2) {
		if ch.Title == "0002. Table of Contents" {
			second = FetchBookContent(part2, ch.ID, false)
			break
		}
	}
	if second == "" || !strings.Contains(second, `emitEvent('book', ['Wesley - A Christian Library - Part 2', '0123. Vol 17 - Life of Matthew Hale'])`) || !strings.Contains(second, ">Life of Matthew Hale</ref>") {
		t.Fatalf("live wesley part 2: %.300s", second)
	}
}

func TestBookFootnoteJumpsToNote(t *testing.T) {
	in := `<p>says Nourrisson,<sup><a href="FOOTNOTE\FN1.HTM">1</a></sup> had left nothing.</p><p><sup>1 </sup>Nourrisson, <i>La philosophie</i>.</p>`
	out := PrepareBookHTML(in, false)
	if strings.Contains(out, "FOOTNOTE") || !strings.Contains(out, `emitEvent('bookfn', ['1'])`) {
		t.Fatalf("footnote link = %s", out)
	}
	if !strings.Contains(out, `<sup data-bm-fn="1">1 </sup>`) {
		t.Fatalf("footnote target = %s", out)
	}
	path := os.Getenv("HOME") + "/biblemate/data/books/Nicene fathers vol 01.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	chapters := FetchBookChapters(path)
	var prefaceID int
	for _, ch := range chapters {
		if strings.Contains(ch.Title, "Translator") {
			prefaceID = ch.ID
			break
		}
	}
	if prefaceID == 0 {
		t.Fatal("translator preface not found")
	}
	live := FetchBookContent(path, prefaceID, false)
	if strings.Contains(live, "FOOTNOTE\\FN") || !strings.Contains(live, `emitEvent('bookfn', ['1'])`) || !strings.Contains(live, `data-bm-fn="1"`) {
		t.Fatalf("live preface footnotes: %.300s", live)
	}
}

func TestPageFileFootnoteJumpsToNote(t *testing.T) {
	in := `<p>king,<sup><a href="NPNF1049.HTM">1</a></sup> the worshippers. <a href="NPNF2062.HTM">Letter I. To Innocent.</a></p><p><sup>1 </sup>Alaric.</p>`
	out := PrepareBookHTML(in, false)
	if strings.Contains(out, "NPNF1049") || !strings.Contains(out, `emitEvent('bookfn', ['1'])`) || !strings.Contains(out, `<sup data-bm-fn="1">1 </sup>`) {
		t.Fatalf("page footnote = %s", out)
	}
	if !strings.Contains(out, `href="NPNF2062.HTM"`) || strings.Contains(out, `bookfn', ['Letter`) {
		t.Fatalf("contents title = %s", out)
	}
	path := os.Getenv("HOME") + "/biblemate/data/books/Nicene fathers vol 03.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	var prefaceID int
	for _, ch := range FetchBookChapters(path) {
		if ch.Title == "13.01.00 Preface On the Trinity" {
			prefaceID = ch.ID
			break
		}
	}
	if prefaceID == 0 {
		t.Fatal("trinity preface not found")
	}
	live := FetchBookContent(path, prefaceID, false)
	if strings.Contains(live, "NPNF1049") || !strings.Contains(live, `emitEvent('bookfn', ['1'])`) || !strings.Contains(live, `data-bm-fn="1"`) {
		t.Fatalf("live trinity preface: %.400s", live)
	}
}

func TestAnteNiceneFootnoteJumpsToNote(t *testing.T) {
	in := `<p>Jesus Christ,<span style="color:#DA3737;"><sup>2</sup></span> who loved us. <span style="color:#DA3737;font-weight:bold;"><sup>3</sup></span></p>` +
		`<p style="text-align:center;font-weight:bold;text-decoration:underline ;">FOOTNOTES</p>` +
		`<p><span style="color:#DA3737;"><sup>2</sup></span> Cod. Sin. inserts and.</p>` +
		`<p><span style="color:#DA3737;"><sup>3</sup></span> A title note.</p>`
	out := PrepareBookHTML(in, false)
	if !strings.Contains(out, `emitEvent('bookfn', ['2'])`) || !strings.Contains(out, `emitEvent('bookfn', ['3'])`) || !strings.Contains(out, `<sup data-bm-fn="2">`) {
		t.Fatalf("ante footnote = %s", out)
	}
	if strings.Contains(out, `data-bm-fn="2"></sup></span></a>`) || strings.Contains(out, `bookfn', ['9']`) {
		t.Fatalf("note target linked = %s", out)
	}
	plain := `<p>Title<span style="color:#DA3737;"><sup>9</sup></span> and <span style="color:#DA3737;"><sup>1</sup></span></p><p>FOOTNOTES</p><p><span style="color:#DA3737;"><sup>1</sup></span> only.</p>`
	out = PrepareBookHTML(plain, false)
	if strings.Contains(out, `bookfn', ['9']`) || !strings.Contains(out, `bookfn', ['1']`) {
		t.Fatalf("unmatched number = %s", out)
	}
	two := `<p>A<span style="color:#DA3737;"><sup>1</sup></span></p><p>FOOTNOTES</p>` +
		`<p><span style="color:#DA3737;"><sup>1</sup></span> first.</p>` +
		`<p>B<span style="color:#DA3737;"><sup>1</sup></span></p><p>FOOTNOTES</p>` +
		`<p><span style="color:#DA3737;"><sup>1</sup></span> second.</p>`
	out = PrepareBookHTML(two, false)
	if !strings.Contains(out, `emitEvent('bookfn', ['1'])`) || !strings.Contains(out, `emitEvent('bookfn', ['1', '1'])`) || strings.Count(out, `data-bm-fn="1"`) != 2 {
		t.Fatalf("restarted number = %s", out)
	}
	path := os.Getenv("HOME") + "/biblemate/data/books/Ante-nicene fathers volume 1.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	var prefaceID int
	for _, ch := range FetchBookChapters(path) {
		if strings.Contains(ch.Title, "Vol. 1 - Preface") {
			prefaceID = ch.ID
			break
		}
	}
	if prefaceID == 0 {
		t.Fatal("ante-nicene preface not found")
	}
	live := FetchBookContent(path, prefaceID, false)
	if !strings.Contains(live, `emitEvent('bookfn', ['1'])`) || !strings.Contains(live, `data-bm-fn="1"`) || strings.Contains(live, `data-bm-fn="1"></sup></span></a>`) {
		t.Fatalf("live ante preface: %.400s", live)
	}
}

func TestBookChapterCommandOpensMap(t *testing.T) {
	in := `<em><ref onclick='document.title="BOOK:::Maps_NET:::OT1 - The_World_of_the_Patriarchs"'>OT1</ref></em>`
	out := PrepareBookHTML(in, false)
	if strings.Contains(out, "document.title") || !strings.Contains(out, `emitEvent('book', ['Maps_NET', 'OT1 - The_World_of_the_Patriarchs'])`) {
		t.Fatalf("map link = %s", out)
	}
	path := os.Getenv("HOME") + "/biblemate/data/books/Maps_NET.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	chapters := FetchBookChapters(path)
	var indexID int
	for _, ch := range chapters {
		if ch.Title == "Index" {
			indexID = ch.ID
			break
		}
	}
	if indexID == 0 {
		t.Fatal("map index not found")
	}
	live := FetchBookContent(path, indexID, false)
	if strings.Contains(live, "BOOK:::") || !strings.Contains(live, `emitEvent('book', ['Maps_NET', 'OT1 - The_World_of_the_Patriarchs'])`) {
		t.Fatalf("live map index: %.240s", live)
	}
}

func TestTheWordCitationOpensVerse(t *testing.T) {
	in := `<a href="tw://bible.*?id=66.2.0|_AUTODETECT_|" style="color:#2E78C2;">Ap. 2</a> <a href="tw://bible.*?id=31.1.2|_AUTODETECT_|">Ob. 1:2</a>`
	out := PrepareBookHTML(in, false)
	if strings.Contains(out, "tw://bible") || !strings.Contains(out, `emitEvent('bcv', [66,2,1])`) || !strings.Contains(out, `emitEvent('bcv', [31,1,2])`) || !strings.Contains(out, ">Ap. 2</ref>") {
		t.Fatalf("theword link = %s", out)
	}
	path := os.Getenv("HOME") + "/biblemate/data/books/Goodwin - Syntax of Moods - Tenses - Greek - Verb.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	var live string
	for _, ch := range FetchBookChapters(path) {
		html := FetchBookContent(path, ch.ID, false)
		if strings.Contains(html, "Ap. 2") && strings.Contains(html, "bcv") {
			live = html
			break
		}
	}
	if live == "" || strings.Contains(live, "tw://bible") || !strings.Contains(live, `emitEvent('bcv', [66,2,1])`) {
		t.Fatalf("live Goodwin citation missing: %.200s", live)
	}
}

func TestBookChaptersKeepStoredOrder(t *testing.T) {
	path := os.Getenv("HOME") + "/biblemate/data/books/OT_History4.book"
	if _, err := os.Stat(path); err != nil {
		t.Skip("reference book not installed")
	}
	chapters := FetchBookChapters(path)
	if len(chapters) < 3 || chapters[0].Title != "0 - Title" || chapters[0].ID >= chapters[1].ID {
		t.Fatalf("chapters = %+v", chapters[:3])
	}
	html := FetchBookContent(path, chapters[0].ID, false)
	if strings.Contains(strings.ToLower(html), "<!doctype") || strings.Contains(strings.ToLower(html), "<html") {
		t.Fatalf("full document leaked into the reader: %.200s", html)
	}
	if !strings.Contains(html, "Edersheim") && !strings.Contains(html, "Title") {
		t.Fatalf("body text missing: %.200s", html)
	}
}

func TestHistorySidebarOpensChapter(t *testing.T) {
	in := `<a href="tbh1_tp.htm" class="list-group-item">Title Page</a><a href="tbh1_01.htm">Chapter 1</a><a href="tbh1_23.htm">Chapter 23</a>`
	out := PrepareBookHTML(in, false)
	if strings.Contains(out, "tbh1_") || !strings.Contains(out, `emitEvent('book', ['OT_History1', '0 - Title'])`) || !strings.Contains(out, `emitEvent('book', ['OT_History1', '05 - Chapter1'])`) || !strings.Contains(out, `emitEvent('book', ['OT_History1', '27 - Chapter23'])`) {
		t.Fatalf("history nav = %s", out)
	}
	path := os.Getenv("HOME") + "/biblemate/data/books/OT_History1.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	var live string
	for _, ch := range FetchBookChapters(path) {
		if ch.Title == "22 - Chapter18" {
			live = FetchBookContent(path, ch.ID, false)
			break
		}
	}
	if live == "" || strings.Contains(live, "tbh1_") || !strings.Contains(live, `emitEvent('book', ['OT_History1', '02 - Contents'])`) {
		t.Fatalf("live history nav: %.240s", live)
	}
	if strings.Contains(live, "swartzentrover") || strings.Contains(live, "Site Navigation") || strings.Contains(live, "Get Flash") || !strings.Contains(live, "Tristram") {
		t.Fatal("Edersheim chapter 18 still shows the website chrome")
	}
}

func TestHistoryDropsSiteChrome(t *testing.T) {
	got := PrepareBookHTML(`<p>Joseph.</p><img border="0" src="http://www.swartzentrover.com/cotor/Bootstrap/img/sliderleft-shadow.png" width="100%"><p>See Tristram.</p><ul class="list-group"><span>Site Navigation</span><li><a href="http://www.swartzentrover.com">Home</a></li><li>Get Flash</li></ul><img src="data:image/png;base64,QQ==" alt="map">`, false)
	if strings.Contains(got, "swartzentrover") || strings.Contains(got, "Site Navigation") || strings.Contains(got, "Get Flash") {
		t.Fatalf("chrome stayed: %s", got)
	}
	if !strings.Contains(got, "Joseph.") || !strings.Contains(got, "See Tristram.") || !strings.Contains(got, "data:image/png") {
		t.Fatalf("chapter text: %s", got)
	}
}

func TestGeseniusSectionOpensChapter(t *testing.T) {
	out := linkGeseniusSections(`see § 6 n and § 93 and § 200`)
	if !strings.Contains(out, `emitEvent('book', ['Gesenius Hebrew Grammar', '06. 1.1 Sections 5-8'])`) || !strings.Contains(out, `emitEvent('book', ['Gesenius Hebrew Grammar', '21. 2.3 Section 93'])`) || !strings.Contains(out, "§ 200") || strings.Contains(out, "Section 200") {
		t.Fatalf("gesenius sections = %s", out)
	}
	path := os.Getenv("HOME") + "/biblemate/data/books/Gesenius Hebrew Grammar.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	chapters := FetchBookChapters(path)
	stored := map[string]bool{}
	for _, ch := range chapters {
		stored[ch.Title] = true
	}
	for _, title := range geseniusChapters {
		if !stored[title] {
			t.Fatalf("section chapter missing from the book: %q", title)
		}
	}
	var contentsID int
	for _, ch := range chapters {
		if ch.Title == "03. Contents" {
			contentsID = ch.ID
			break
		}
	}
	if contentsID == 0 {
		t.Fatal("contents chapter missing")
	}
	live := FetchBookContent(path, contentsID, false)
	if !strings.Contains(live, `emitEvent('book', ['Gesenius Hebrew Grammar', '06. 1.1 Sections 5-8'])`) || !strings.Contains(live, ">§ 5</ref>") {
		t.Fatalf("live contents: %.300s", live)
	}
}

func TestSplitBookNumberOpensTheNamedBook(t *testing.T) {
	got := finishCommentaryLinks(`(cf <ref onclick="bcv(43,1,1)">1</ref> Thess. 5:23). <ref onclick="bcv(43,1,1)">1</ref> Jn. 1:8. <ref onclick="bcv(40,1,1)">2</ref> Macc. 7:20. <ref onclick="bcv(43,1,1)">2</ref> Clem. 5:1. <ref onclick="bcv(43,1,16)">16</ref> Thess. 5:23. <ref onclick="bcv(5,9,1)">1</ref> Reg. 17:39. cf. 3 Reg. 13:33. 2 Reg. 32:30.`)
	if !strings.Contains(got, `emitEvent('bcv', [52,5,23])`) || !strings.Contains(got, ">1 Thess. 5:23</ref>") || !strings.Contains(got, `emitEvent('bcv', [62,1,8])`) || !strings.Contains(got, ">1 Jn. 1:8</ref>") || !strings.Contains(got, `emitEvent('bcv', [82,7,20])`) || !strings.Contains(got, "Clem. 5:1") || !strings.Contains(got, `emitEvent('bcv', [9,17,39])`) || !strings.Contains(got, ">1 Reg. 17:39</ref>") || !strings.Contains(got, `emitEvent('bcv', [11,13,33])`) || strings.Contains(got, "[10,32,30]") || !strings.Contains(got, "2 Reg. 32:30") {
		t.Fatalf("split book = %s", got)
	}
	if strings.Count(got, "Thess. 5:23") != 2 || !strings.Contains(got, `emitEvent('bcv', [43,1,16])`) {
		t.Fatalf("a real verse number was rewritten: %s", got)
	}
	home := os.Getenv("HOME")
	path := home + "/biblemate/data/commentaries/cICCNT.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 43, 1, 14, "eng")
	if strings.Contains(live, ">1</ref> Thess. 5:23") || !strings.Contains(live, `emitEvent('bcv', [52,5,23])`) {
		t.Fatal("John 1 still splits 1 Thessalonians 5:23")
	}
}

func TestBookNameBeforeVerseOpensThatBook(t *testing.T) {
	got := finishCommentaryLinks(`see also Sir. <ref onclick="bcv(40,13,17)">13:17</ref>. 1 Macc. <ref onclick="bcv(40,9,50)">9:50</ref>. Wisd. <ref onclick="bcv(41,14,25)">14:25</ref>. Tob. <ref onclick="bcv(45,1,10)">1:10</ref>. Apoc. Bar. <ref onclick="bcv(40,83,12)">83:12</ref>. cf. <ref onclick="bcv(40,4,11)">4:11</ref>. Sir. <ref onclick="bcv(59,15,11)">15:11-15</ref>. 1 Macc. <ref onclick="bcv(42,3,40)">3:40-57</ref>.`)
	for _, want := range []string{
		`emitEvent('bcv', [87,13,17])`, `>Sir. 13:17</ref>`,
		`emitEvent('bcv', [81,9,50])`, `>1 Macc. 9:50</ref>`,
		`emitEvent('bcv', [89,14,25])`, `>Wisd. 14:25</ref>`,
		`emitEvent('bcv', [88,1,10])`, `>Tob. 1:10</ref>`,
		`emitEvent('bcv', [40,4,11])`,
		`emitEvent('bcv', [87,15,11])`, `>Sir. 15:11-15</ref>`,
		`emitEvent('bcv', [81,3,40])`, `>1 Macc. 3:40-57</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[70,83,12]") || strings.Contains(got, "[40,9,50]") || strings.Contains(got, "[59,15,11]") || strings.Contains(got, "[42,3,40]") {
		t.Fatalf("wrong book stayed linked: %s", got)
	}
	ecc := finishCommentaryLinks(`Ecc <ref onclick="bcv(43,50,25)">50:25</ref>. Ecc <ref onclick="bcv(43,48,1)">48:1</ref>. (Ecc <ref onclick="bcv(43,3,7)">3:7</ref>)`)
	for _, want := range []string{
		`emitEvent('bcv', [87,50,25])`, `>Ecc. 50:25</ref>`,
		`emitEvent('bcv', [87,48,1])`, `>Ecc. 48:1</ref>`,
		`emitEvent('bcv', [43,3,7])`,
	} {
		if !strings.Contains(ecc, want) {
			t.Fatalf("missing %s in %s", want, ecc)
		}
	}
	if strings.Contains(ecc, "[87,3,7]") || strings.Contains(ecc, "[21,3,7]") {
		t.Fatalf("Ecclesiastes chapter stayed ambiguous: %s", ecc)
	}
	canon := finishCommentaryLinks(`(Mar <ref onclick="bcv(40,8,27)">8:27</ref>. the riot (Act <ref onclick="bcv(46,19,23)">19:23</ref>. <ref onclick="bcv(48,3,14)">Gal 3:14</ref>Gal <ref onclick="bcv(44,3,14)">3:14</ref>. Psa <ref onclick="bcv(65,132,3)">132:3</ref>. born in Gal <ref onclick="bcv(43,7,52)">7:52</ref>. Joel's Pro <ref onclick="bcv(44,2,28)">2:28</ref>. Jud <ref onclick="bcv(44,1,1)">1:1</ref>.`)
	for _, want := range []string{
		`emitEvent('bcv', [41,8,27])`, `>Mar. 8:27</ref>`,
		`emitEvent('bcv', [44,19,23])`, `>Act. 19:23</ref>`,
		`emitEvent('bcv', [48,3,14])`, `>Gal. 3:14</ref>`,
		`emitEvent('bcv', [19,132,3])`, `>Psa. 132:3</ref>`,
		`emitEvent('bcv', [65,1,1])`, `>Jud 1:1</ref>`,
	} {
		if !strings.Contains(canon, want) {
			t.Fatalf("missing %s in %s", want, canon)
		}
	}
	if strings.Contains(canon, "[40,8,27]") || strings.Contains(canon, "[46,19,23]") || strings.Contains(canon, "[44,3,14]") || strings.Contains(canon, "[65,132,3]") || strings.Contains(canon, "[48,7,52]") || strings.Contains(canon, "[20,2,28]") {
		t.Fatalf("canonical name outside the link = %s", canon)
	}
	home := os.Getenv("HOME")
	path := home + "/biblemate/data/commentaries/cGCT.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 40, 20, 0, "eng")
	if strings.Contains(live, "1 Macc. <ref") || !strings.Contains(live, `emitEvent('bcv', [81,9,50])`) || !strings.Contains(live, ">1 Macc. 9:50</ref>") {
		t.Fatal("Cambridge Greek Testament still opens 1 Maccabees 9:50 as Matthew")
	}
	egnt := home + "/biblemate/data/commentaries/cEGNT.commentary"
	if _, err := os.Stat(egnt); err != nil {
		return
	}
	james := FetchCommentary(egnt, 59, 1, 0, "eng")
	if strings.Contains(james, "Sir. <ref") || !strings.Contains(james, ">Sir. 15:11-15</ref>") || !strings.Contains(james, `emitEvent('bcv', [87,15,11])`) {
		t.Fatal("James 1 still opens Sirach 15:11-15 as James")
	}
}

func TestPlainMaccabeesNameOpensThatBook(t *testing.T) {
	got := PrepareBookHTML(`1 Maccabees 4:52-59; 2 Maccabees 10:1-8. 1 Maccabean revolt. 3 Maccabees 16:3.`, false)
	for _, want := range []string{
		`emitEvent('bcv', [81,4,52])`, `>1 Maccabees 4:52-59</ref>`,
		`emitEvent('bcv', [82,10,1])`, `>2 Maccabees 10:1-8</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "Maccabean</ref>") || strings.Contains(got, "[83,16,3]") {
		t.Fatalf("plain maccabees = %s", got)
	}
}

func TestPlainDeuterocanonNameOpensThatBook(t *testing.T) {
	got := PrepareBookHTML(`See Tobit 1:6-8, Sirach 34:27, Judith 12:7, Wisdom of Solomon 11:24, 1 Esdras 5:24, and 2 Esdras 3:7. Wisdom Text: 1Q26. Baruch wrote. Baruch 70:2. Baruch 4:1.`, false)
	for _, want := range []string{
		`emitEvent('bcv', [88,1,6])`, `>Tobit 1:6-8</ref>`,
		`emitEvent('bcv', [87,34,27])`, `>Sirach 34:27</ref>`,
		`emitEvent('bcv', [80,12,7])`, `>Judith 12:7</ref>`,
		`emitEvent('bcv', [89,11,24])`, `>Wisdom of Solomon 11:24</ref>`,
		`emitEvent('bcv', [76,5,24])`, `>1 Esdras 5:24</ref>`,
		`emitEvent('bcv', [77,3,7])`, `>2 Esdras 3:7</ref>`,
		`emitEvent('bcv', [70,4,1])`, `>Baruch 4:1</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "Text</ref>") || strings.Contains(got, "wrote</ref>") || strings.Contains(got, "[70,70,2]") {
		t.Fatalf("plain deuterocanon = %s", got)
	}
}

func TestEcclesiasticusCommaOpensSirach(t *testing.T) {
	got := finishCommentaryLinks(`the writer of Ecclesiasticus, 44:20, etc. See Ecclesiasticus, 7:36. Ecclesiasticus, 32:1-3. Ecclesiasticus, 99:1 stays.`)
	for _, want := range []string{
		`emitEvent('bcv', [87,44,20])`, `>Ecclesiasticus, 44:20</ref>`,
		`emitEvent('bcv', [87,7,36])`, `>Ecclesiasticus, 7:36</ref>`,
		`emitEvent('bcv', [87,32,1])`, `>Ecclesiasticus, 32:1-3</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[87,99,1]") || strings.Contains(got, ">Ecclesiasticus, 99:1</ref>") {
		t.Fatalf("Sirach has no chapter 99: %s", got)
	}
}

func TestAbbreviatedDeuterocanonOpensThatBook(t *testing.T) {
	got := finishCommentaryLinks(`see 1 Macc. 13:51, 2 Macc. 5:16, Ecclus. 48:1, Sir. 28:2, Wis. 2:24, Tob. 1:2, Sap. 16:13, Bar. 3:22, 1 Esd. 5:8, 2 Esd. 12:33, 4 Esd. 11:1, 3 Esd. 8:53, 3 Macc. 5:9, and 4 Macc. 4:5. Wis. 48:13 stays. Bar. 83:12 stays.`)
	for _, want := range []string{
		`emitEvent('bcv', [81,13,51])`, `>1 Macc. 13:51</ref>`,
		`emitEvent('bcv', [82,5,16])`, `>2 Macc. 5:16</ref>`,
		`emitEvent('bcv', [87,48,1])`, `>Ecclus. 48:1</ref>`,
		`emitEvent('bcv', [87,28,2])`, `>Sir. 28:2</ref>`,
		`emitEvent('bcv', [89,2,24])`, `>Wis. 2:24</ref>`,
		`emitEvent('bcv', [88,1,2])`, `>Tob. 1:2</ref>`,
		`emitEvent('bcv', [89,16,13])`, `>Sap. 16:13</ref>`,
		`emitEvent('bcv', [70,3,22])`, `>Bar. 3:22</ref>`,
		`emitEvent('bcv', [76,5,8])`, `>1 Esd. 5:8</ref>`,
		`emitEvent('bcv', [77,12,33])`, `>2 Esd. 12:33</ref>`,
		`emitEvent('bcv', [77,11,1])`, `>4 Esd. 11:1</ref>`,
		`emitEvent('bcv', [76,8,53])`, `>3 Esd. 8:53</ref>`,
		`emitEvent('bcv', [83,5,9])`, `>3 Macc. 5:9</ref>`,
		`emitEvent('bcv', [84,4,5])`, `>4 Macc. 4:5</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[89,48,13]") || strings.Contains(got, "[70,83,12]") || strings.Contains(got, "[15,12,33]") {
		t.Fatalf("abbrev deuterocanon = %s", got)
	}
	maccab := finishCommentaryLinks(`which (2 Maccab. 6:14) and 1 Maccab. 12:20 and 3 Maccab. 4:2.`)
	for _, want := range []string{
		`emitEvent('bcv', [82,6,14])`, `>2 Maccab. 6:14</ref>`,
		`emitEvent('bcv', [81,12,20])`, `>1 Maccab. 12:20</ref>`,
		`emitEvent('bcv', [83,4,2])`, `>3 Maccab. 4:2</ref>`,
	} {
		if !strings.Contains(maccab, want) {
			t.Fatalf("missing %s in %s", want, maccab)
		}
	}
}

func TestJudgesAbbreviationNotOpenedAsJude(t *testing.T) {
	got := finishCommentaryLinks(`used in this sense in <ref onclick="bcv(65,17,8)">Judg. 17:8</ref>. Comp. <ref onclick="bcv(65,6,22)">Judg. 6:22</ref>. <ref onclick="bcv(65,6,36)">Judg. 6:36-39</ref>. <ref onclick="bcv(65,6,36)">Judg. 6:36-40</ref>. <ref onclick="bcv(45,8,1)">Rom. 8:1</ref>. <ref onclick="bcv(65,99,1)">Judg. 99:1</ref>.`)
	for _, want := range []string{
		`emitEvent('bcv', [7,17,8])`, `>Judg. 17:8</ref>`,
		`emitEvent('bcv', [7,6,22])`, `>Judg. 6:22</ref>`,
		`emitEvent('bcv', [7,6,36])`, `>Judg. 6:36-39</ref>`,
		`emitEvent('bcv', [7,6,36])`, `>Judg. 6:36-40</ref>`,
		`emitEvent('bcv', [45,8,1])`, `>Rom. 8:1</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[65,17,8]") || strings.Contains(got, "[65,6,22]") || strings.Contains(got, "[65,6,36]") || strings.Contains(got, "[7,99,1]") {
		t.Fatalf("judges abbreviation = %s", got)
	}
}

func TestCitationStuckToTagOpens(t *testing.T) {
	got := finishCommentaryLinks(`<p>Baruch 3:14, 15.</p><b>By captivity - </b>1 Macc. 1:32 <i>Ecclus. 14:24</i> [Note 19: 1</a>1 Macc. 8:17.] <a bible='280 36:29'>Sirach 36:29</a> According to Baruch, 2:24, 25. Tobit, 1:2. Sirach, 7:17. Wisdom of Solomon, 7:25. Ecclus, 22:15.`)
	for _, want := range []string{
		`emitEvent('bcv', [70,3,14])`, `>Baruch 3:14</ref>`,
		`emitEvent('bcv', [81,1,32])`, `>1 Macc. 1:32</ref>`,
		`emitEvent('bcv', [87,14,24])`, `>Ecclus. 14:24</ref>`,
		`emitEvent('bcv', [81,8,17])`, `>1 Macc. 8:17</ref>`,
		`emitEvent('bcv', [87,36,29])`, `>Sirach 36:29</ref>`,
		`emitEvent('bcv', [70,2,24])`, `>Baruch, 2:24</ref>`,
		`emitEvent('bcv', [88,1,2])`, `>Tobit, 1:2</ref>`,
		`emitEvent('bcv', [87,7,17])`, `>Sirach, 7:17</ref>`,
		`emitEvent('bcv', [89,7,25])`, `>Wisdom of Solomon, 7:25</ref>`,
		`emitEvent('bcv', [87,22,15])`, `>Ecclus, 22:15</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "<a bible=") {
		t.Fatalf("attribute left behind: %s", got)
	}
}

func TestChronAndLanguageTagCitations(t *testing.T) {
	got := finishCommentaryLinks(`<gu>Ἰωάναν</gu> 2 Chron. 17:15 </heb>Exo. 19:5 </grk>1 Macc. 6:58 </grk>Wisd. 7:22 1 Chron. 6:7 2 Chron. 37:3 1 Chron. 5:29`)
	for _, want := range []string{
		`emitEvent('bcv', [14,17,15])`, `>2 Chron. 17:15</ref>`,
		`emitEvent('bcv', [2,19,5])`, `>Exo. 19:5</ref>`,
		`emitEvent('bcv', [81,6,58])`, `>1 Macc. 6:58</ref>`,
		`emitEvent('bcv', [89,7,22])`, `>Wisd. 7:22</ref>`,
		`emitEvent('bcv', [13,6,7])`, `>1 Chron. 6:7</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[14,37,3]") || strings.Contains(got, "[13,5,29]") {
		t.Fatalf("impossible chronicles = %s", got)
	}
}

func TestPhilemAndPssAbbreviations(t *testing.T) {
	got := finishCommentaryLinks(`Tisch. WH. RV. Philem. 1:1. and in Psa 17:8, Pss. 12:1-2 of the. Pss. 76:18 of the earlier.`)
	for _, want := range []string{
		`emitEvent('bcv', [57,1,1])`, `>Philem. 1:1</ref>`,
		`emitEvent('bcv', [19,12,1])`, `>Pss. 12:1-2</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[19,76,18]") {
		t.Fatalf("psalm verse that does not exist = %s", got)
	}
	verse := finishCommentaryLinks(`comp. <ref onclick="bcv(57,12,1)">Philem. 12</ref>. <ref onclick="bcv(50,24,1)">Phile. 24</ref>, <ref onclick="bcv(50,5,1)">Phile. 5</ref>, contrast <ref onclick="bcv(50,4,1)">Phile. 4</ref>. <ref onclick="bcv(57,1,24)">Philem. 24</ref>. <ref onclick="bcv(57,16,1)">Philemon 16</ref>. <ref onclick="bcv(57,10,1)">Philem. 10-12</ref>. <ref onclick="bcv(57,10,1)">Philem 10-17</ref>.`)
	for _, want := range []string{
		`emitEvent('bcv', [57,1,12])`, `>Philem. 12</ref>`,
		`emitEvent('bcv', [57,1,24])`, `>Phile. 24</ref>`,
		`emitEvent('bcv', [57,1,5])`, `>Phile. 5</ref>`,
		`emitEvent('bcv', [57,1,4])`, `>Phile. 4</ref>`,
		`emitEvent('bcv', [57,1,16])`, `>Philemon 16</ref>`,
		`emitEvent('bcv', [57,1,10])`, `>Philem. 10</ref>`,
		`emitEvent('bcv', [57,1,17])`, `>17</ref>`,
	} {
		if !strings.Contains(verse, want) {
			t.Fatalf("missing %s in %s", want, verse)
		}
	}
	if strings.Contains(verse, "[57,12,1]") || strings.Contains(verse, "[50,24,1]") || strings.Contains(verse, "[50,5,1]") || strings.Contains(verse, "[50,4,1]") || strings.Contains(verse, "[57,16,1]") || strings.Contains(verse, "[57,10,1]") {
		t.Fatalf("Philemon verse still opens another chapter: %s", verse)
	}
	englishIs := finishCommentaryLinks(`The next section in Mk. <ref onclick="bcv(23,1,35)">is 1:35-39</ref>. So <ref onclick="bcv(23,11,20)">is 11:20</ref>. The sequel to 7:14 <ref onclick="bcv(23,7,25)">is 7:25</ref>. cf. <ref onclick="bcv(23,7,14)">Is 7:14</ref>.`)
	for _, want := range []string{
		`emitEvent('bcv', [41,1,35])`, `>Mk. 1:35-39</ref>`,
		`is 11:20`, `is 7:25`,
		`emitEvent('bcv', [23,7,14])`, `>Is 7:14</ref>`,
	} {
		if !strings.Contains(englishIs, want) {
			t.Fatalf("missing %s in %s", want, englishIs)
		}
	}
	if strings.Contains(englishIs, "[23,1,35]") || strings.Contains(englishIs, "[23,11,20]") || strings.Contains(englishIs, "[23,7,25]") {
		t.Fatalf("English is still opens Isaiah: %s", englishIs)
	}
	he := finishCommentaryLinks(`compare He. 13:2. Cf. He. 6:1. he 13:2 stays. He 13:2 stays. He. 99:1 stays.`)
	for _, want := range []string{
		`emitEvent('bcv', [58,13,2])`, `>He. 13:2</ref>`,
		`emitEvent('bcv', [58,6,1])`, `>He. 6:1</ref>`,
	} {
		if !strings.Contains(he, want) {
			t.Fatalf("missing %s in %s", want, he)
		}
	}
	if strings.Contains(he, ">he 13:2</ref>") || strings.Contains(he, ">He 13:2</ref>") || strings.Contains(he, "[58,99,1]") {
		t.Fatalf("undotted he opened Hebrews: %s", he)
	}
	roman := finishCommentaryLinks(`I Cor. 7:19. I Pet. 1:2. I Thess. 1:8. I Sam. 21:5. Jn. 2:16. jn 2:16 stays. Cor. 11:30 stays.`)
	for _, want := range []string{
		`emitEvent('bcv', [46,7,19])`, `>I Cor. 7:19</ref>`,
		`emitEvent('bcv', [60,1,2])`, `>I Pet. 1:2</ref>`,
		`emitEvent('bcv', [52,1,8])`, `>I Thess. 1:8</ref>`,
		`emitEvent('bcv', [9,21,5])`, `>I Sam. 21:5</ref>`,
		`emitEvent('bcv', [43,2,16])`, `>Jn. 2:16</ref>`,
	} {
		if !strings.Contains(roman, want) {
			t.Fatalf("missing %s in %s", want, roman)
		}
	}
	if strings.Contains(roman, ">jn 2:16</ref>") || strings.Contains(roman, ">Cor. 11:30</ref>") {
		t.Fatalf("plain abbreviation opened a book: %s", roman)
	}
}

func TestShortLetterAbbreviations(t *testing.T) {
	got := finishCommentaryLinks(`1 P 1:7-8. 2 P 1:16. 1 S 23:21. 2 S 5:2. 1 p. 1:17. Lv 19:18. Jg 20:34. Ph 3:20. Ph 1:27. Ca 3:6. Mt. 11:2. Ga 3:1. Ex. 20:2. 1 T 3:14. 2 T 1:14.`)
	for _, want := range []string{
		`emitEvent('bcv', [60,1,7])`, `>1 P 1:7-8</ref>`,
		`emitEvent('bcv', [61,1,16])`, `>2 P 1:16</ref>`,
		`emitEvent('bcv', [9,23,21])`, `>1 S 23:21</ref>`,
		`emitEvent('bcv', [10,5,2])`, `>2 S 5:2</ref>`,
		`emitEvent('bcv', [60,1,17])`, `>1 p. 1:17</ref>`,
		`emitEvent('bcv', [3,19,18])`, `>Lv 19:18</ref>`,
		`emitEvent('bcv', [7,20,34])`, `>Jg 20:34</ref>`,
		`emitEvent('bcv', [50,3,20])`, `>Ph 3:20</ref>`,
		`emitEvent('bcv', [50,1,27])`, `>Ph 1:27</ref>`,
		`emitEvent('bcv', [22,3,6])`, `>Ca 3:6</ref>`,
		`emitEvent('bcv', [40,11,2])`, `>Mt. 11:2</ref>`,
		`emitEvent('bcv', [48,3,1])`, `>Ga 3:1</ref>`,
		`emitEvent('bcv', [2,20,2])`, `>Ex. 20:2</ref>`,
		`emitEvent('bcv', [54,3,14])`, `>1 T 3:14</ref>`,
		`emitEvent('bcv', [55,1,14])`, `>2 T 1:14</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	bel := finishCommentaryLinks(`the lions might devour Daniel (Bel 1:32). Sus. 5:28 stays.`)
	if !strings.Contains(bel, `emitEvent('bcv', [73,1,32])`) || !strings.Contains(bel, `>Bel 1:32</ref>`) || !strings.Contains(bel, `Sus. 5:28 stays`) || strings.Contains(bel, `>Sus. 5:28</ref>`) {
		t.Fatalf("Bel and Susanna = %s", bel)
	}
	plain := finishCommentaryLinks(`1 T 1:1 stays. 1 K 21:6 stays. Ex. 48:25 stays. Ex. 21:37 stays. Ob. 2:20 stays. jn 2:16 stays.`)
	for _, kept := range []string{"1 T 1:1 stays", "1 K 21:6 stays", "Ex. 48:25 stays", "Ex. 21:37 stays", "Ob. 2:20 stays", "jn 2:16 stays"} {
		if !strings.Contains(plain, kept) || strings.Contains(plain, ">"+kept[:len(kept)-6]+"</ref>") {
			t.Fatalf("%s was linked: %s", kept, plain)
		}
	}
}

func TestSirachChapterAndFourthEzra(t *testing.T) {
	got := finishCommentaryLinks(`Cf. Eccles. 48:18. Eccles. 35:13-18. Ecc 50:25. 4Ezr. 7:26. 4 Ezra 3:21. 4 Ezra 7:118. 1 Ezra 3:3. 4 Esr. 6:26. 4 Esr. 14:49.`)
	for _, want := range []string{
		`emitEvent('bcv', [87,48,18])`, `>Eccles. 48:18</ref>`,
		`emitEvent('bcv', [87,35,13])`, `>Eccles. 35:13-18</ref>`,
		`emitEvent('bcv', [87,50,25])`, `>Ecc 50:25</ref>`,
		`emitEvent('bcv', [77,7,26])`, `>4Ezr. 7:26</ref>`,
		`emitEvent('bcv', [77,3,21])`, `>4 Ezra 3:21</ref>`,
		`emitEvent('bcv', [77,7,118])`, `>4 Ezra 7:118</ref>`,
		`emitEvent('bcv', [76,3,3])`, `>1 Ezra 3:3</ref>`,
		`emitEvent('bcv', [77,6,26])`, `>4 Esr. 6:26</ref>`,
		`emitEvent('bcv', [77,14,49])`, `>4 Esr. 14:49</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	plain := finishCommentaryLinks(`Eccles. 2:20 stays. Ecc 3:7 stays. 2 Ezra 8:35 stays. 4 Ezra 17:1 stays. 2 Esr. 7:43 stays.`)
	for _, kept := range []string{"Eccles. 2:20 stays", "Ecc 3:7 stays", "2 Ezra 8:35 stays", "4 Ezra 17:1 stays", "2 Esr. 7:43 stays"} {
		if !strings.Contains(plain, kept) {
			t.Fatalf("%s was linked: %s", kept, plain)
		}
	}
	stored := finishCommentaryLinks(`<ref onclick="bcv(21,35,23)">Ecc 35:23</ref>. <ref onclick="bcv(21,31,5)">Ecc 31:5</ref>. <ref onclick="bcv(21,3,7)">Ecc 3:7</ref>.`)
	if !strings.Contains(stored, "87,35,23") || !strings.Contains(stored, "87,31,5") || !strings.Contains(stored, ">Ecc 35:23</ref>") || strings.Contains(stored, "21,35,23") || !strings.Contains(stored, "21,3,7") {
		t.Fatalf("stored Ecc chapter = %s", stored)
	}
}

func TestBaruchSixOpensTheEpistle(t *testing.T) {
	got := finishCommentaryLinks(`Cf. Bar. 6:61. Herodotus; Bar 6:43. <ref onclick="bcv(『Bar』,6,8)">Bar 6:8</ref>. <i>Ep. Jer</i> 66. <i>Ep. Jerem.</i> 70. comp. <i>ep. Jerem.</i> 9. Bar. 5:4.`)
	for _, want := range []string{
		`emitEvent('bcv', [79,1,61])`, `>Bar. 6:61</ref>`,
		`emitEvent('bcv', [79,1,43])`, `>Bar 6:43</ref>`,
		`emitEvent('bcv', [79,1,8])`, `>Bar 6:8</ref>`,
		`emitEvent('bcv', [79,1,66])`, `>66</ref>`,
		`emitEvent('bcv', [79,1,70])`, `>70</ref>`,
		`emitEvent('bcv', [79,1,9])`, `>9</ref>`,
		`emitEvent('bcv', [70,5,4])`, `>Bar. 5:4</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "『Bar』") || strings.Contains(got, "[70,6,") {
		t.Fatalf("Baruch 6 still points at Baruch: %s", got)
	}
}

func TestSongOfTheThreeOpensThatCanticle(t *testing.T) {
	got := finishCommentaryLinks(`Bless ye the Lord (Song of the Three Children, 37). Song of the Three Children, ver. <ref onclick="bcv(44,13,3)">3</ref>. Song of Three Child. 26. Song of the Three Holy Children 1:24. The Song of the Three Children is a noble expansion.`)
	for _, want := range []string{
		`emitEvent('bcv', [72,1,37])`, `>Song of the Three Children, 37</ref>`,
		`emitEvent('bcv', [72,1,3])`, `>3</ref>`,
		`emitEvent('bcv', [72,1,26])`, `>Song of Three Child. 26</ref>`,
		`emitEvent('bcv', [72,1,24])`, `>Song of the Three Holy Children 1:24</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[44,13,3]") || strings.Contains(got, ">The Song of the Three Children is a noble expansion.</ref>") {
		t.Fatalf("song citation = %s", got)
	}
}

func TestAdditionsToEstherDoesNotOpenRevelation(t *testing.T) {
	got := finishCommentaryLinks(`in <i>Addit. Esther</i>, <ref onclick="bcv(66,11,6)">11:6</ref> f., where the two dragons cry. Addit. Esth. 10:5 stays. Add. Esth. 16:11 stays.`)
	if strings.Contains(got, "[66,11,6]") || strings.Contains(got, ">11:6</ref>") || !strings.Contains(got, "11:6") || !strings.Contains(got, "Addit. Esth. 10:5 stays") || !strings.Contains(got, "Add. Esth. 16:11 stays") {
		t.Fatalf("additions to Esther = %s", got)
	}
}

func TestBelAndTheDragonOpensThatBook(t *testing.T) {
	got := finishCommentaryLinks(`Bel and the Dragon 31. Bel and the Dragon, ver. <ref onclick="bcv(44,11,42)">42</ref>. Bel and the Dragon ver. <ref onclick="bcv(44,2,22)">22</ref>. Bel and the Dragon v. <ref onclick="bcv(44,6,15)">15</ref>. The History of Bel and the Dragon is another book.`)
	for _, want := range []string{
		`emitEvent('bcv', [73,1,31])`, `>Bel and the Dragon 31</ref>`,
		`emitEvent('bcv', [73,1,42])`, `>42</ref>`,
		`emitEvent('bcv', [73,1,22])`, `>22</ref>`,
		`emitEvent('bcv', [73,1,15])`, `>15</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[44,11,42]") || strings.Contains(got, "[44,2,22]") || strings.Contains(got, "[44,6,15]") || strings.Contains(got, ">The History of Bel and the Dragon is another book.</ref>") {
		t.Fatalf("Bel and the Dragon = %s", got)
	}
}

func TestSusannaOpensThatBook(t *testing.T) {
	got := finishCommentaryLinks(`1 Chron. 20:3; Susannah 59. (Susanna, 59. Susannah ver. <ref onclick="bcv(44,1,6)">6</ref>. Sus. v. <ref onclick="bcv(44,1,14)">14</ref>. The History of Susanna is another title.`)
	for _, want := range []string{
		`emitEvent('bcv', [75,1,59])`, `>Susannah 59</ref>`,
		`emitEvent('bcv', [75,1,59])`, `>Susanna, 59</ref>`,
		`emitEvent('bcv', [75,1,6])`, `>6</ref>`,
		`emitEvent('bcv', [75,1,14])`, `>14</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[44,1,6]") || strings.Contains(got, "[44,1,14]") || strings.Contains(got, ">The History of Susanna is another title.</ref>") {
		t.Fatalf("Susanna = %s", got)
	}
}

func TestPrayerOfManassesAndSusannaVerse(t *testing.T) {
	stored := finishCommentaryLinks(`Prayer of Manasses, ver. <ref onclick="bcv(60,3,7)">7</ref>.`)
	if strings.Contains(stored, "[60,3,7]") || !strings.Contains(stored, `emitEvent('bcv', [85,1,7])`) {
		t.Fatalf("manasses ver = %s", stored)
	}
	got := linkCitationContinuations(parser.NewVerseParser("eng").ParseText(finishCommentaryLinks(`Story of Susanna, verses 55, 59. Hist. Susanna, verse 42. Prayer of Manasses 6. Or. Man. 4.`)))
	for _, want := range []string{
		`bcv(75,1,55)`, `emitEvent('bcv', [75,1,59])`,
		`bcv(75,1,42)`, `bcv(85,1,6)`, `bcv(85,1,4)`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
}

func TestCommentaryKeepsHebrewWordSpaces(t *testing.T) {
	got := prepareVerseCommentary("", `<heb>בְּ</heb><heb> </heb><heb>רֵאשִׁית</heb><br<`, "eng", 1, 1)
	if strings.Contains(got, "<heb> </heb>") || strings.Contains(got, "<br<") || !strings.Contains(got, "<heb>&nbsp;</heb>") || !strings.Contains(got, "<br><") {
		t.Fatalf("hebrew space = %s", got)
	}
}

func TestEmptyBooksStayText(t *testing.T) {
	got := finishCommentaryLinks(`cf. Jub. 1:5. 1 Enoch 1:9. Herm. 1:1. Ph. 3:21. Ph. 5:1 stays.`)
	if strings.Contains(got, "[113,") || strings.Contains(got, "[93,") || strings.Contains(got, "[105,") {
		t.Fatalf("empty book was linked: %s", got)
	}
	if !strings.Contains(got, `emitEvent('bcv', [50,3,21])`) || !strings.Contains(got, `>Ph. 3:21</ref>`) {
		t.Fatalf("Philippians = %s", got)
	}
	if strings.Contains(got, "[50,5,1]") {
		t.Fatalf("Philippians 5 was linked: %s", got)
	}
	stored := prepareVerseCommentary("", `(Jub. <ref onclick="bcv(60,5,6)">5:6</ref>). In Enoch <ref onclick="bcv(66,19,1)">19:1</ref>. Apoc. Bar. <ref onclick="bcv(66,2,1)">2:1</ref>. Apoc. Bar. v. <ref onclick="bcv(66,20,1)">1</ref>. Unlike <ref onclick="bcv(43,1,14)">John 1:14</ref>.`, "eng", 60, 3)
	if strings.Contains(stored, "60,5,6") || strings.Contains(stored, "66,19,1") || strings.Contains(stored, "66,2,1") || strings.Contains(stored, "66,20,1") || strings.Contains(stored, "70,2,1") || !strings.Contains(stored, "Jub. 5:6") || !strings.Contains(stored, "Enoch 19:1") || !strings.Contains(stored, "Apoc. Bar. 2:1") || !strings.Contains(stored, "Apoc. Bar. v. 1") || !strings.Contains(stored, "43,1,14") {
		t.Fatalf("jubilees = %s", stored)
	}
}

func TestPsalmsOfSolomonOpensThatBook(t *testing.T) {
	got := finishCommentaryLinks(`(Pss. Sol. 13:8). Ps. Sol. 17:27. Ps.Sol. 5:4. Ps.-Sol. 16:7. Pss.-Sol 13:3. Psalms of Solomon 2:35. Ps. Sol. 9:19 stays. <i>Ps. Sol.</i> 17:23 stays.`)
	for _, want := range []string{
		`emitEvent('bcv', [90,13,8])`, `>Pss. Sol. 13:8</ref>`,
		`emitEvent('bcv', [90,17,27])`, `>Ps. Sol. 17:27</ref>`,
		`emitEvent('bcv', [90,5,4])`, `>Ps.Sol. 5:4</ref>`,
		`emitEvent('bcv', [90,16,7])`, `>Ps.-Sol. 16:7</ref>`,
		`emitEvent('bcv', [90,13,3])`, `>Pss.-Sol 13:3</ref>`,
		`emitEvent('bcv', [90,2,35])`, `>Psalms of Solomon 2:35</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[90,9,19]") || strings.Contains(got, "[90,17,23]") || strings.Contains(got, "[22,5,4]") {
		t.Fatalf("Psalms of Solomon = %s", got)
	}
}

func TestNebOpensNehemiah(t *testing.T) {
	got := finishCommentaryLinks(`according to Neb. 13:4-9. comp. Neb. 13:25. (Neb. 1:11). (Neb. 5:5). Neb. 9:30. Neb. 8:19 stays. Neb. 6:21 stays. Neb. came up to punish.`)
	for _, want := range []string{
		`emitEvent('bcv', [16,13,4])`, `>Neb. 13:4-9</ref>`,
		`emitEvent('bcv', [16,13,25])`, `>Neb. 13:25</ref>`,
		`emitEvent('bcv', [16,1,11])`, `>Neb. 1:11</ref>`,
		`emitEvent('bcv', [16,5,5])`, `>Neb. 5:5</ref>`,
		`emitEvent('bcv', [16,9,30])`, `>Neb. 9:30</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[16,8,19]") || strings.Contains(got, "[16,6,21]") || strings.Contains(got, ">Neb. came up to punish.</ref>") {
		t.Fatalf("Neb = %s", got)
	}
}

func TestGluedBookNumberOpensThatBook(t *testing.T) {
	got := finishCommentaryLinks(`(1Ki 2:9). (1Ch 26:1). (2Sa 1:6). (1Co 10:12). (1Tim 1:9). (1Pet 1:20). (1Sam 15:22). (1Ki 99:1). chap. 22:17.`)
	for _, want := range []string{
		`emitEvent('bcv', [11,2,9])`, `>1Ki 2:9</ref>`,
		`emitEvent('bcv', [13,26,1])`, `>1Ch 26:1</ref>`,
		`emitEvent('bcv', [10,1,6])`, `>2Sa 1:6</ref>`,
		`emitEvent('bcv', [46,10,12])`, `>1Co 10:12</ref>`,
		`emitEvent('bcv', [54,1,9])`, `>1Tim 1:9</ref>`,
		`emitEvent('bcv', [60,1,20])`, `>1Pet 1:20</ref>`,
		`emitEvent('bcv', [9,15,22])`, `>1Sam 15:22</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[11,99,1]") || strings.Contains(got, ">chap. 22:17</ref>") {
		t.Fatalf("glued non-verse = %s", got)
	}
}

func TestPlainCanonicalCitationOpensThatVerse(t *testing.T) {
	got := finishCommentaryLinks(`see Rev. 2:26-3:21, 1 Jn. 2:28-4:17, Mat 19:4, Ps. 139:1, Le 16:30, Gen 11:10, Wisd. 15:7, Isaiah 13:1, and Proverbs 1:23. in 1:21, on 13:16, Cf. 5:1, chap. 22:17, Jud 1:13, He 11:1, Hist. Ecc 5:16, Isa. 73:9, Deuteronomy 7:57, Acts 5:44, 2 Kings 28:8, and 1 Thess. 1:13.`)
	for _, want := range []string{
		`emitEvent('bcv', [66,2,26])`, `>Rev. 2:26-3:21</ref>`,
		`emitEvent('bcv', [62,2,28])`, `>1 Jn. 2:28-4:17</ref>`,
		`emitEvent('bcv', [40,19,4])`, `>Mat 19:4</ref>`,
		`emitEvent('bcv', [19,139,1])`, `>Ps. 139:1</ref>`,
		`emitEvent('bcv', [3,16,30])`, `>Le 16:30</ref>`,
		`emitEvent('bcv', [1,11,10])`, `>Gen 11:10</ref>`,
		`emitEvent('bcv', [89,15,7])`, `>Wisd. 15:7</ref>`,
		`emitEvent('bcv', [23,13,1])`, `>Isaiah 13:1</ref>`,
		`emitEvent('bcv', [20,1,23])`, `>Proverbs 1:23</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	for _, stay := range []string{
		">in 1:21</ref>", ">on 13:16</ref>", ">Cf. 5:1</ref>", ">chap. 22:17</ref>",
		">Jud 1:13</ref>", ">He 11:1</ref>", ">Ecc 5:16</ref>", ">Isa. 73:9</ref>",
		">Deuteronomy 7:57</ref>", ">Acts 5:44</ref>", ">2 Kings 28:8</ref>", ">1 Thess. 1:13</ref>",
	} {
		if strings.Contains(got, stay) {
			t.Fatalf("linked %s in %s", stay, got)
		}
	}
}

func TestWindowsDashRangeStaysOneCitation(t *testing.T) {
	got := finishCommentaryLinks(`<p>Cant. 1:2&#150;5:1</p> the king Cant. 1:2&#150;5:1 and Cant. 1:2&#150;99:1 and Matt. 5:3&ndash;5.`)
	if strings.Count(got, `>Cant. 1:2–5:1</ref>`) != 2 || !strings.Contains(got, `emitEvent('bcv', [22,1,2])`) {
		t.Fatalf("range split: %s", got)
	}
	if strings.Contains(got, `>Cant. 1:2–99:1</ref>`) || !strings.Contains(got, `>Cant. 1:2</ref>–99:1`) {
		t.Fatalf("impossible range: %s", got)
	}
	if !strings.Contains(got, `emitEvent('bcv', [40,5,3])`) || !strings.Contains(got, `>Matt. 5:3&ndash;5</ref>`) {
		t.Fatalf("named dash: %s", got)
	}
}

func TestLexiconPlainCitationOpensThatVerse(t *testing.T) {
	got := PrepareStudyHTML(`cf. Sir. 1:3, Wis. 10:19, 2 Macc. 7:20, Jude 1:24, and Tobit 12:13. Psalm 70:20 stays. Macc. 4:16 stays.`)
	for _, want := range []string{
		`emitEvent('bcv', [87,1,3])`, `>Sir. 1:3</ref>`,
		`emitEvent('bcv', [89,10,19])`, `>Wis. 10:19</ref>`,
		`emitEvent('bcv', [82,7,20])`, `>2 Macc. 7:20</ref>`,
		`emitEvent('bcv', [65,1,24])`, `>Jude 1:24</ref>`,
		`emitEvent('bcv', [88,12,13])`, `>Tobit 12:13</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[19,70,20]") || strings.Contains(got, "[19,71,20]") || strings.Contains(got, ">Macc. 4:16</ref>") {
		t.Fatalf("lexicon citation = %s", got)
	}
}

func TestPlainMaccabeesListOpensThoseBooks(t *testing.T) {
	got := finishCommentaryLinks(`(1 Mac. 2:32-38; 2 Mac. <ref onclick="bcv(40,5,25)">Mat 5:25</ref>, <ref onclick="bcv(40,5,26)">Mat 5:26</ref>; <ref onclick="bcv(40,6,11)">Mat 6:11</ref>; <ref onclick="bcv(40,15,1)">Mat 15:1</ref>). (1 Mac. 2:41).`)
	for _, want := range []string{
		`emitEvent('bcv', [81,2,32])`, `>1 Mac. 2:32-38</ref>`,
		`emitEvent('bcv', [82,5,25])`, `>2 Mac. 5:25</ref>`,
		`emitEvent('bcv', [82,5,26])`, `>5:26</ref>`,
		`emitEvent('bcv', [82,6,11])`, `>6:11</ref>`,
		`emitEvent('bcv', [82,15,1])`, `>15:1</ref>`,
		`emitEvent('bcv', [81,2,41])`, `>1 Mac. 2:41</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[40,5,25]") || strings.Contains(got, "[40,15,1]") {
		t.Fatalf("macc list = %s", got)
	}
	esther := finishCommentaryLinks(`1 Macc. <ref onclick="bcv(43,6,27)">6:27-37</ref>, <ref onclick="bcv(17,5,10)">Est 5:10</ref>`)
	if strings.Contains(esther, "[81,5,10]") || strings.Contains(esther, "[82,5,10]") || !strings.Contains(esther, "[17,5,10]") {
		t.Fatalf("esther = %s", esther)
	}
	home := os.Getenv("HOME")
	path := home + "/biblemate/data/commentaries/cPulpit.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 2, 20, 0, "eng")
	if strings.Contains(live, "[40,15,1]") || !strings.Contains(live, `emitEvent('bcv', [82,15,1])`) || !strings.Contains(live, `emitEvent('bcv', [81,2,32])`) {
		t.Fatal("Exodus 20 still opens the Maccabees sabbath notes as Matthew")
	}
}

func TestMaccabeesLabelOpensThatBook(t *testing.T) {
	got := finishCommentaryLinks(`cf. 1 Macc. <ref onclick='bcv(27, 1, 20)'>Dan 1:20-24</ref>. 1 Maccabees <ref onclick='bcv(27, 1, 44)'>Dan 1:44-54</ref>. 1 Macc. <ref onclick='bcv(27, 1, 62)'>Dan 1:62-63</ref>. 1 Macc. <ref onclick="bcv(24,7,19)">Jer 7:19</ref>. or, Sir. <ref onclick='bcv(43, 4, 11)'>Joh 4:11</ref>.`)
	for _, want := range []string{
		`emitEvent('bcv', [81,1,20])`, `>1 Macc. 1:20-24</ref>`,
		`emitEvent('bcv', [81,1,44])`, `>1 Maccabees. 1:44-54</ref>`,
		`emitEvent('bcv', [81,1,62])`, `>1 Macc. 1:62-63</ref>`,
		`emitEvent('bcv', [81,7,19])`, `>1 Macc. 7:19</ref>`,
		`>Joh 4:11</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[27,1,44]") || strings.Contains(got, "[27,1,62]") || strings.Contains(got, "[24,7,19]") {
		t.Fatalf("macc = %s", got)
	}
	list := finishCommentaryLinks(`1 Maccabees 3 Esdr. <ref onclick="bcv(40,2,17)">Mat 2:17</ref>. Compare the story of Tobit. <ref onclick="bcv(1,3,7)">Genesis 3:7</ref>.`)
	if strings.Contains(list, "[76,2,17]") || !strings.Contains(list, "[40,2,17]") || !strings.Contains(list, `emitEvent('bcv', [88,3,7])`) || !strings.Contains(list, ">Tobit. 3:7</ref>") {
		t.Fatalf("list = %s", list)
	}
	home := os.Getenv("HOME")
	path := home + "/biblemate/data_custom/commentaries/cMacArthur.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 27, 11, 0, "eng")
	if strings.Contains(live, "[27,1,62]") || !strings.Contains(live, `emitEvent('bcv', [81,1,62])`) || !strings.Contains(live, ">1 Macc. 1:62-63</ref>") {
		t.Fatal("Daniel 11 still opens 1 Maccabees 1:62 as Daniel")
	}
	next := finishCommentaryLinks(`cf. 1 Macc. <ref onclick='bcv(27, 1, 20)'>Dan 1:20-24</ref>, <ref onclick='bcv(27, 8, 41)'>Dan 8:41-50</ref>, <ref onclick="bcv(24,49,6)">Jer 49:6</ref>.`)
	if !strings.Contains(next, `emitEvent('bcv', [81,1,41])`) || !strings.Contains(next, `>1:41-50</ref>`) || strings.Contains(next, "[27,8,41]") || !strings.Contains(next, "[24,49,6]") {
		t.Fatalf("continuation = %s", next)
	}
	daniel := FetchCommentary(path, 27, 8, 0, "eng")
	if strings.Contains(daniel, "[27,8,41]") || !strings.Contains(daniel, `emitEvent('bcv', [81,1,41])`) || !strings.Contains(daniel, ">1:41-50</ref>") {
		t.Fatal("Daniel 8 still opens 1 Maccabees 1:41 as Daniel")
	}
}

func TestEsdrasNumberOpensThatBook(t *testing.T) {
	got := finishCommentaryLinks(`cf. 1 Esd. <ref onclick="bcv(44,4,47)">4:47</ref>. 4 Esd. <ref onclick="bcv(52,7,28)">7:28</ref>. 4th Esd. <ref onclick="bcv(66,12,11)">12:11</ref>. 2 Esdr. <ref onclick="bcv(46,16,40)">16:40-44</ref>. 3 Esd. <ref onclick="bcv(58,4,53)">4:53</ref>. Esd. <ref onclick="bcv(44,9,47)">9:47</ref>. 4 Esdras <ref onclick="bcv(40,7,33)">7:33-35</ref>. 2 Esdras <ref onclick="bcv(59,18,9)">18:9</ref>.`)
	for _, want := range []string{
		`emitEvent('bcv', [76,4,47])`, `>1 Esd. 4:47</ref>`,
		`emitEvent('bcv', [77,7,28])`, `>4 Esd. 7:28</ref>`,
		`emitEvent('bcv', [77,12,11])`, `>4th Esd. 12:11</ref>`,
		`emitEvent('bcv', [77,16,40])`, `>2 Esdr. 16:40-44</ref>`,
		`emitEvent('bcv', [76,4,53])`, `>3 Esd. 4:53</ref>`,
		`emitEvent('bcv', [77,7,33])`, `>4 Esdras. 7:33-35</ref>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[44,4,47]") || strings.Contains(got, "[52,7,28]") || strings.Contains(got, "[40,7,33]") || strings.Contains(got, "[77,18,9]") || strings.Contains(got, "[76,9,47]") || strings.Contains(got, "[77,9,47]") || !strings.Contains(got, "Esd. 9:47") {
		t.Fatalf("esdras = %s", got)
	}
	plain := finishCommentaryLinks(`support in 3 Esdras 9:30. based on 4 Esdras 7:33. in 4th Esdras 4:35. 3 Esdras 16:3 stays.`)
	for _, want := range []string{
		`emitEvent('bcv', [76,9,30])`, `>3 Esdras 9:30</ref>`,
		`emitEvent('bcv', [77,7,33])`, `>4 Esdras 7:33</ref>`,
		`emitEvent('bcv', [77,4,35])`, `>4th Esdras 4:35</ref>`,
	} {
		if !strings.Contains(plain, want) {
			t.Fatalf("missing %s in %s", want, plain)
		}
	}
	if strings.Contains(plain, "[76,16,3]") || strings.Contains(plain, ">3 Esdras 16:3</ref>") {
		t.Fatalf("3 Esdras has no chapter 16: %s", plain)
	}
	split := finishCommentaryLinks(`cf <ref onclick="bcv(40,1,1)">1</ref> Esd 1:41, where the latter is used. <ref onclick="bcv(40,4,4)">4</ref> Mac 15:32. <ref onclick="bcv(40,28,1)">1</ref> Jn 3:23. <ref onclick="bcv(49,1,2)">2</ref> Esdras 14:22. <ref onclick="bcv(58,11,2)">2</ref>Ma 6:1. <ref onclick="bcv(45,15,2)">2</ref> Esdras 20:39.`)
	for _, want := range []string{
		`emitEvent('bcv', [76,1,41])`, `>1 Esd. 1:41</ref>`,
		`emitEvent('bcv', [84,15,32])`, `>4 Mac. 15:32</ref>`,
		`emitEvent('bcv', [62,3,23])`, `>1 Jn. 3:23</ref>`,
		`emitEvent('bcv', [77,14,22])`, `>2 Esdras. 14:22</ref>`,
		`emitEvent('bcv', [82,6,1])`, `>2 Ma. 6:1</ref>`,
	} {
		if !strings.Contains(split, want) {
			t.Fatalf("missing %s in %s", want, split)
		}
	}
	if strings.Contains(split, "[40,1,1]") || strings.Contains(split, "[40,4,4]") || strings.Contains(split, "[77,20,39]") || !strings.Contains(split, "Esdras 20:39") {
		t.Fatalf("split book number = %s", split)
	}
	short := finishCommentaryLinks(`Cf. Wis 5:15, 2 <ref onclick="bcv(17,7,35)">Es 7:35</ref>. <ref onclick="bcv(40,10,2)">2</ref> <ref onclick="bcv(17,6,25)">Es 6:25</ref>. in 4 <ref onclick="bcv(17,8,52)">Es 8:52</ref>. occurs in 3 <ref onclick="bcv(17,4,60)">Es 4:60</ref>. <ref onclick="bcv(40,15,1)">1</ref> <ref onclick="bcv(17,6,32)">Es 6:32</ref>. cf. <ref onclick="bcv(17,3,3)">Es 3:3</ref>.`)
	for _, want := range []string{
		`emitEvent('bcv', [77,7,35])`, `>2 Es. 7:35</ref>`,
		`emitEvent('bcv', [77,6,25])`, `>2 Es. 6:25</ref>`,
		`emitEvent('bcv', [77,8,52])`, `>4 Es. 8:52</ref>`,
		`emitEvent('bcv', [76,4,60])`, `>3 Es. 4:60</ref>`,
		`emitEvent('bcv', [76,6,32])`, `>1 Es. 6:32</ref>`,
		`emitEvent('bcv', [17,3,3])`, `>Es 3:3</ref>`,
	} {
		if !strings.Contains(short, want) {
			t.Fatalf("missing %s in %s", want, short)
		}
	}
	if strings.Contains(short, "[17,7,35]") || strings.Contains(short, "[17,6,25]") || strings.Contains(short, "[40,10,2]") || strings.Contains(short, "[17,8,52]") || strings.Contains(short, "[17,4,60]") || strings.Contains(short, "[17,6,32]") {
		t.Fatalf("numbered Es still opens Esther: %s", short)
	}
	ezra := finishCommentaryLinks(`Cf. 4 <ref onclick="bcv(15,7,28)">Ezra 7:28</ref>. 4 <ref onclick="bcv(15,12,32)">Ezra 12:32</ref>. once in LXX, 1 <ref onclick="bcv(15,3,3)">Ezra 3:3</ref>. LXX, 2 <ref onclick="bcv(15,8,35)">Ezra 8:35</ref>. in 4 <ref onclick="bcv(15,10,26)">Ezr 10:26</ref>. Thus 4 <ref onclick="bcv(15,6,28)">Ezr. 6:28</ref>.`)
	for _, want := range []string{
		`emitEvent('bcv', [77,7,28])`, `>4 Ezra. 7:28</ref>`,
		`emitEvent('bcv', [77,12,32])`, `>4 Ezra. 12:32</ref>`,
		`emitEvent('bcv', [76,3,3])`, `>1 Ezra. 3:3</ref>`,
		`emitEvent('bcv', [15,8,35])`, `>Ezra 8:35</ref>`,
		`emitEvent('bcv', [77,10,26])`, `>4 Ezr. 10:26</ref>`,
		`emitEvent('bcv', [77,6,28])`, `>4 Ezr. 6:28</ref>`,
	} {
		if !strings.Contains(ezra, want) {
			t.Fatalf("missing %s in %s", want, ezra)
		}
	}
	if strings.Contains(ezra, "[15,7,28]") || strings.Contains(ezra, "[15,12,32]") || strings.Contains(ezra, "[15,3,3]") || strings.Contains(ezra, "[15,10,26]") || strings.Contains(ezra, "[15,6,28]") {
		t.Fatalf("numbered Ezra still opens Ezra: %s", ezra)
	}
	home := os.Getenv("HOME")
	path := home + "/biblemate/data/commentaries/cEGNT.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 52, 3, 0, "eng")
	if strings.Contains(live, "[52,7,28]") || !strings.Contains(live, `emitEvent('bcv', [77,7,28])`) || !strings.Contains(live, ">4 Esd. 7:28</ref>") {
		t.Fatal("1 Thessalonians 3 still opens 4 Esdras 7:28 as 1 Thessalonians")
	}
	matthew := FetchCommentary(path, 40, 25, 0, "eng")
	if strings.Contains(matthew, "[40,7,33]") || !strings.Contains(matthew, `emitEvent('bcv', [77,7,33])`) || !strings.Contains(matthew, ">4 Esdras. 7:33-35</ref>") {
		t.Fatal("Matthew 25 still opens 4 Esdras 7:33 as Matthew")
	}
}

func TestEcclesiasticusAndThessaloniansOpen(t *testing.T) {
	got := finishCommentaryLinks(`Hist. Ecc <ref onclick="bcv(40,5,16)">5:16</ref>. Ecc <ref onclick="bcv(44,26,10)">26:10</ref>. <ref onclick="bcv(44,26,1)">1</ref> Esd. <ref onclick="bcv(44,4,62)">4:62</ref>. <ref onclick="bcv(47,2,2)">2:2</ref>Th <ref onclick="bcv(44,1,7)">1:7</ref>. Ecclesiastes <ref onclick="bcv(21,1,2)">1:2</ref>.`)
	if !strings.Contains(got, `emitEvent('bcv', [40,5,16])`) || !strings.Contains(got, "Hist. Ecc") || strings.Contains(got, "[87,5,16]") {
		t.Fatalf("church history was rewritten: %s", got)
	}
	if !strings.Contains(got, `emitEvent('bcv', [87,26,10])`) || !strings.Contains(got, ">Ecc. 26:10</ref>") || strings.Contains(got, "[44,26,10]") {
		t.Fatalf("ecclesiasticus = %s", got)
	}
	if !strings.Contains(got, `emitEvent('bcv', [76,4,62])`) || strings.Contains(got, "[44,4,62]") {
		t.Fatalf("esdras = %s", got)
	}
	if !strings.Contains(got, `emitEvent('bcv', [53,1,7])`) || !strings.Contains(got, ">2 Th. 1:7</ref>") || strings.Contains(got, "[47,2,2]") || strings.Contains(got, "[44,1,7]") {
		t.Fatalf("thessalonians = %s", got)
	}
	if !strings.Contains(got, `emitEvent('bcv', [21,1,2])`) || strings.Contains(got, "[87,1,2]") {
		t.Fatalf("ecclesiastes = %s", got)
	}
	home := os.Getenv("HOME")
	path := home + "/biblemate/data/commentaries/cEGNT.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 44, 24, 0, "eng")
	if strings.Contains(live, "[44,26,10]") || !strings.Contains(live, `emitEvent('bcv', [87,26,10])`) || strings.Contains(live, ">2:2</ref>Th") || !strings.Contains(live, `emitEvent('bcv', [53,1,7])`) || !strings.Contains(live, `emitEvent('bcv', [76,4,62])`) {
		t.Fatal("Acts 24 still leaves Ecclesiasticus, 2 Thessalonians, or 1 Esdras on the chapter under discussion")
	}
}

func TestJudCitationOpensJudeOrJudith(t *testing.T) {
	got := finishCommentaryLinks(`2Pet 1:1: Jud <ref onclick="bcv(40,1,1)">1:1</ref>. slung over the shoulder (Jud <ref onclick="bcv(40,13,10)">13:10</ref>. Joseph. Bell. Jud <ref onclick="bcv(40,1,6)">1:6</ref>. Adv. Jud <ref onclick="bcv(40,1,9)">1:9</ref>. Deut 7:14; Jud <ref onclick="bcv(49,17,2)">17:2</ref>.`)
	if !strings.Contains(got, `emitEvent('bcv', [65,1,1])`) || !strings.Contains(got, ">Jud 1:1</ref>") || !strings.Contains(got, `emitEvent('bcv', [80,13,10])`) || !strings.Contains(got, ">Jud 13:10</ref>") {
		t.Fatalf("jude/judith = %s", got)
	}
	if !strings.Contains(got, "Bell. Jud <ref") || !strings.Contains(got, "Adv. Jud <ref") || strings.Contains(got, "[7,17,2]") || strings.Contains(got, "[80,17,2]") {
		t.Fatalf("classical or judges was rewritten: %s", got)
	}
	home := os.Getenv("HOME")
	path := home + "/biblemate/data/commentaries/cEGNT.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 40, 10, 0, "eng")
	if strings.Contains(live, "Jud <ref") || !strings.Contains(live, `emitEvent('bcv', [80,13,10])`) || !strings.Contains(live, ">Jud 13:10</ref>") {
		t.Fatal("Expositor’s Greek Testament still opens Judith 13:10 as Matthew")
	}
}

func TestSplitMaccabeesOpensTheNumberedBook(t *testing.T) {
	got := finishCommentaryLinks(`<ref onclick="bcv(44,16,28)">16:28</ref>, <ref onclick="bcv(44,16,2)">2</ref> Macc <ref onclick="bcv(44,2,27)">2:27</ref>. <ref onclick="bcv(44,12,2)">2</ref> Macc. <ref onclick="bcv(44,2,22)">2:22</ref>. the author of 4 Mac <ref onclick="bcv(58,17,10)">(17:10)</ref>. <ref onclick="bcv(44,7,1)">1</ref> Esd. <ref onclick="bcv(44,9,47)">9:47</ref>. <ref onclick="bcv(44,14,1)">1</ref> Esdras <ref onclick="bcv(44,1,35)">1:35</ref>. <ref onclick="bcv(49,32,3)">3</ref> Kings <ref onclick="bcv(49,8,51)">8:51</ref>. <ref onclick="bcv(58,30,4)">4</ref> Kings <ref onclick="bcv(58,23,2)">23:2</ref>. <ref onclick="bcv(42,4,3)">3</ref> Maccab. <ref onclick="bcv(42,4,2)">4:2</ref>. <ref onclick="bcv(47,13,2)">2</ref> and <ref onclick="bcv(47,2,1)">2:1</ref>. <ref onclick="bcv(49,4,2)">2</ref>Ti <ref onclick="bcv(49,3,122)">3:122</ref>.`)
	for _, want := range []string{
		`emitEvent('bcv', [82,2,27])`, `>2 Macc. 2:27</ref>`,
		`emitEvent('bcv', [82,2,22])`, `>2 Macc. 2:22</ref>`,
		`emitEvent('bcv', [84,17,10])`, `>4 Mac. 17:10</ref>`,
		`emitEvent('bcv', [44,16,28])`,
		`emitEvent('bcv', [76,9,47])`, `>1 Esd. 9:47</ref>`,
		`emitEvent('bcv', [76,1,35])`, `>1 Esdras. 1:35</ref>`,
		`emitEvent('bcv', [11,8,51])`, `>3 Kings. 8:51</ref>`,
		`emitEvent('bcv', [12,23,2])`, `>4 Kings. 23:2</ref>`,
		`emitEvent('bcv', [83,4,2])`, `>3 Maccab. 4:2</ref>`,
		`emitEvent('bcv', [47,2,1])`, `>2</ref>Ti`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[44,2,27]") || strings.Contains(got, "[44,9,47]") || strings.Contains(got, "[49,8,51]") || strings.Contains(got, "[56,3,122]") {
		t.Fatalf("wrong book stayed linked: %s", got)
	}
	home := os.Getenv("HOME")
	path := home + "/biblemate/data/commentaries/cEGNT.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 44, 24, 0, "eng")
	if strings.Contains(live, ">2</ref> Macc") || !strings.Contains(live, `emitEvent('bcv', [82,2,27])`) || !strings.Contains(live, ">2 Macc. 2:27</ref>") || !strings.Contains(live, `emitEvent('bcv', [82,2,22])`) || !strings.Contains(live, `emitEvent('bcv', [82,10,5])`) || !strings.Contains(live, `emitEvent('bcv', [76,4,62])`) {
		t.Fatal("Expositor’s Greek Testament still opens 2 Maccabees or 1 Esdras as Acts")
	}
}

func TestRepeatedVerseLinkIsShownOnce(t *testing.T) {
	got := finishCommentaryLinks(`<ref onclick="bcv(2,16,35)">Exod 16:35</ref>Exo <ref onclick="bcv(40,16,35)">16:35</ref>. <ref onclick="bcv(45,1,2)">Rom 1:2</ref>Rom <ref onclick="bcv(40,1,2)">1:2</ref>Rom <ref onclick="bcv(40,1,2)">1:2</ref>. Enarr. in Psa <ref onclick="bcv(40,131,26)">131:26</ref>.`)
	if strings.Count(got, ">Exod 16:35</ref>") != 1 || strings.Count(got, ">Rom 1:2</ref>") != 1 || !strings.Contains(got, `emitEvent('bcv', [2,16,35])`) || !strings.Contains(got, `emitEvent('bcv', [45,1,2])`) || strings.Contains(got, "[40,16,35]") || strings.Contains(got, "Rom <ref") {
		t.Fatalf("repeated = %s", got)
	}
	if !strings.Contains(got, "Enarr. in Psa") || !strings.Contains(got, "131:26") {
		t.Fatalf("psalm sermon was removed: %s", got)
	}
	home := os.Getenv("HOME")
	path := home + "/biblemate/data/commentaries/cGCT.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 40, 15, 0, "eng")
	if strings.Contains(live, "Exo <ref") || !strings.Contains(live, `emitEvent('bcv', [2,16,35])`) || !strings.Contains(live, ">Exod 16:35</ref>") {
		t.Fatal("Cambridge Greek Testament still repeats Exodus 16:35")
	}
	short := finishCommentaryLinks(`<ref onclick="bcv(48,2,12)">2:12</ref>Gal <ref onclick="bcv(44,2,12)">2:12</ref> and <ref onclick="bcv(40,11,20)">11:20</ref>Mat <ref onclick="bcv(42,11,20)">11:20</ref>. <ref onclick="bcv(66,2,5)">2:5</ref>Rev <ref onclick="bcv(61,2,5)">2:5</ref>. <ref onclick="bcv(57,1,1)">Phlm 1:1</ref>Phm <ref onclick="bcv(48,1,1)">1:1</ref>. <ref onclick="bcv(13,1,11)">1Chr 1:11</ref>Ch <ref onclick="bcv(48,1,11)">1:11</ref>. <ref onclick="bcv(63,1,2)">2John 1:2</ref>Jo <ref onclick="bcv(66,1,2)">1:2</ref>.`)
	for _, want := range []string{`emitEvent('bcv', [48,2,12])`, ">Gal 2:12</ref>", `emitEvent('bcv', [40,11,20])`, ">Mat 11:20</ref>", `emitEvent('bcv', [66,2,5])`, ">Rev 2:5</ref>", ">Phlm 1:1</ref>", ">1Chr 1:11</ref>", ">2John 1:2</ref>"} {
		if !strings.Contains(short, want) {
			t.Fatalf("missing %s in %s", want, short)
		}
	}
	if strings.Contains(short, "[44,2,12]") || strings.Contains(short, "[42,11,20]") || strings.Contains(short, "[61,2,5]") || strings.Contains(short, "[48,1,1]") || strings.Contains(short, "[48,1,11]") || strings.Contains(short, "[66,1,2]") {
		t.Fatalf("second copy still opens the chapter under discussion: %s", short)
	}
	egnt := home + "/biblemate/data/commentaries/cEGNT.commentary"
	if _, err := os.Stat(egnt); err != nil {
		return
	}
	gal := FetchCommentary(egnt, 44, 15, 0, "eng")
	if strings.Contains(gal, ">2:12</ref>Gal") || !strings.Contains(gal, ">Gal 2:12</ref>") || !strings.Contains(gal, `emitEvent('bcv', [48,2,12])`) {
		t.Fatal("Acts 15 still repeats Galatians 2:12")
	}
	rev := FetchCommentary(egnt, 61, 3, 0, "eng")
	if strings.Contains(rev, ">2:5</ref>Rev") || !strings.Contains(rev, ">Rev 2:5</ref>") || !strings.Contains(rev, `emitEvent('bcv', [66,2,5])`) {
		t.Fatal("2 Peter 3 still repeats Revelation 2:5")
	}
}

func TestNamedBookBeforeVerseOpensThatBook(t *testing.T) {
	got := finishCommentaryLinks(`see Gen <ref onclick="bcv(40,28,16)">28:16-30</ref>. see Gen <ref onclick="bcv(58,25,31)">25:31-11</ref>. vos Gen <ref onclick="bcv(46,4,15)">1Co 4:15</ref>. Read <ref onclick="bcv(3,13,14)">Lev 13:14</ref>Lev <ref onclick="bcv(40,13,14)">13:14</ref>.`)
	if !strings.Contains(got, `emitEvent('bcv', [1,28,16])`) || !strings.Contains(got, ">28:16-30</ref>") || !strings.Contains(got, `emitEvent('bcv', [1,25,31])`) || !strings.Contains(got, `emitEvent('bcv', [46,4,15])`) || !strings.Contains(got, ">1Co 4:15</ref>") || strings.Contains(got, "[40,28,16]") || strings.Contains(got, "[40,13,14]") {
		t.Fatalf("named book = %s", got)
	}
	if strings.Count(got, ">Lev 13:14</ref>") != 1 {
		t.Fatalf("leviticus was repeated: %s", got)
	}
	home := os.Getenv("HOME")
	path := home + "/biblemate/data/commentaries/cGCT.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 40, 1, 0, "eng")
	if strings.Contains(live, "[40,28,16]") || !strings.Contains(live, `emitEvent('bcv', [1,28,16])`) {
		t.Fatal("Cambridge Greek Testament still opens Genesis 28:16 as Matthew")
	}
}

func TestCitationContinuationOpensSameBook(t *testing.T) {
	in := `<a onclick="bcv(27,2,4)">Dan 2:4</a> to 7:28; <a onclick="bcv(15,4,8)">Ezr 4:8</a> to 6:18, and 7:12-26. <a onclick="bcv(9,13,7)">1Sa 13:7</a> and 14:21 the text. <a onclick="bcv(1,11,14)">Gen 11:14</a> ff. and 10:25 ff. <a onclick="bcv(1,11,14)">Gen 11:14</a>, 26:28, 32:17. <a onclick="bcv(1,43,1)">Gen 43:1</a> ff., 44:1. <a onclick="bcv(23,13,8)">Isa 13:8</a> and 17:13 with Zaqeph, 17:12. <a onclick="bcv(19,18,1)">Ps 18:1</a>. On 1 K 11:8, 19:2 stays. <a onclick="bcv(1,1,1)">Gen 1:1</a> and 99:1 stays.`
	out := linkCitationContinuations(in)
	for _, want := range []string{
		`emitEvent('bcv', [27,7,28])`, `>to 7:28</ref>`,
		`emitEvent('bcv', [15,6,18])`, `emitEvent('bcv', [15,7,12])`, `>and 7:12-26</ref>`,
		`emitEvent('bcv', [9,14,21])`,
		`emitEvent('bcv', [1,10,25])`, `>ff. and 10:25</ref>`,
		`emitEvent('bcv', [1,26,28])`, `>26:28</ref>`,
		`emitEvent('bcv', [1,32,17])`, `>32:17</ref>`,
		`emitEvent('bcv', [1,44,1])`, `>44:1</ref>`,
		`emitEvent('bcv', [23,17,13])`, `emitEvent('bcv', [23,17,12])`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %s in %s", want, out)
		}
	}
	if strings.Contains(out, "[1,99,1]") || !strings.Contains(out, "and 99:1") || strings.Contains(out, "[19,19,2]") {
		t.Fatalf("invalid chapter was linked: %s", out)
	}
	sameChapter := linkCitationContinuations(`<ref onclick="bcv(23,1,17)">Isaiah 1:17</ref>, 18. <ref onclick="bcv(44,15,4)">Acts 15:4</ref>, 22. <ref onclick="bcv(48,3,24)">Gal. 3:24</ref>, 25, and translated. <ref onclick="bcv(42,2,36)">Luke 2:36</ref>, 37. <ref onclick="bcv(26,20,11)">Ezekiel 20:11</ref>, 13, and 21. <ref onclick="bcv(2,35,30)">Exod 35:30</ref>; 37:1. <ref onclick="bcv(1,1,1)">Gen 1:1</ref>, 99. <ref onclick="bcv(6,8,30)">Joshua 8:30</ref>, 9:1.`)
	for _, want := range []string{
		`emitEvent('bcv', [23,1,18])`,
		`emitEvent('bcv', [44,15,22])`,
		`emitEvent('bcv', [48,3,25])`,
		`emitEvent('bcv', [42,2,37])`,
		`emitEvent('bcv', [26,20,13])`,
		`emitEvent('bcv', [26,20,21])`,
		`emitEvent('bcv', [2,37,1])`,
	} {
		if !strings.Contains(sameChapter, want) {
			t.Fatalf("missing %s in %s", want, sameChapter)
		}
	}
	if strings.Contains(sameChapter, "[1,1,99]") || strings.Contains(sameChapter, "[6,8,9]") || !strings.Contains(sameChapter, "[6,9,1]") {
		t.Fatalf("bare number stole a chapter reference: %s", sameChapter)
	}
	compared := linkCitationContinuations(`<ref onclick="bcv(9,2,27)">1Sa 2:27</ref>, cf. 3:21. <ref onclick="bcv(40,22,23)">Mat 22:23</ref>. Cf. 21:45. <ref onclick="bcv(56,1,10)">Titus 1:10</ref>. See 6:20.`)
	if !strings.Contains(compared, `emitEvent('bcv', [9,3,21])`) || !strings.Contains(compared, `>cf. 3:21</ref>`) || !strings.Contains(compared, `emitEvent('bcv', [40,21,45])`) || !strings.Contains(compared, `>Cf. 21:45</ref>`) || strings.Contains(compared, "[56,6,20]") {
		t.Fatalf("compare note = %s", compared)
	}
	again := linkCitationContinuations(out)
	if strings.Count(again, `[27,7,28]`) != 1 {
		t.Fatalf("continuation linked twice: %s", again)
	}
	path := os.Getenv("HOME") + "/biblemate/data/books/Gesenius Hebrew Grammar.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	var rowID int
	for _, ch := range FetchBookChapters(path) {
		if ch.Title == "05. Introduction (Sections 1-4)" {
			rowID = ch.ID
			break
		}
	}
	if rowID == 0 {
		t.Fatal("Gesenius introduction missing")
	}
	live := FetchBookContent(path, rowID, false)
	if !strings.Contains(live, `emitEvent('bcv', [27,7,28])`) || !strings.Contains(live, `>to 7:28</ref>`) {
		t.Fatal("Daniel 7:28 stayed plain in Gesenius")
	}
	if !strings.Contains(live, `emitEvent('bcv', [9,14,21])`) {
		t.Fatal("1 Samuel 14:21 stayed plain in Gesenius")
	}
	rowID = 0
	for _, ch := range FetchBookChapters(path) {
		if ch.Title == "27. 3.1 Sections 113-116" {
			rowID = ch.ID
			break
		}
	}
	if rowID == 0 {
		t.Fatal("Gesenius section 113 missing")
	}
	list := FetchBookContent(path, rowID, false)
	if !strings.Contains(list, `emitEvent('bcv', [1,26,28])`) || !strings.Contains(list, `emitEvent('bcv', [1,32,17])`) {
		t.Fatal("Genesis 26:28 and 32:17 stayed plain in Gesenius")
	}
	rowID = 0
	for _, ch := range FetchBookChapters(path) {
		if ch.Title == "12. 2.2 Sections 38-49" {
			rowID = ch.ID
			break
		}
	}
	if rowID == 0 {
		t.Fatal("Gesenius section 38 missing")
	}
	zaqeph := FetchBookContent(path, rowID, false)
	if !strings.Contains(zaqeph, `emitEvent('bcv', [23,17,12])`) || !strings.Contains(zaqeph, `>17:12</ref>`) {
		t.Fatal("Isaiah 17:12 stayed plain after the Zaqeph note")
	}
}

func TestGeseniusSplitBookOpensRightBook(t *testing.T) {
	in := `<a onclick="emitEvent('bcv', [1,1,0]); return false;">1</a> S 11:11, <a onclick="emitEvent('bcv', [1,20,1]); return false;">1</a> K 3:26, <a onclick="emitEvent('bcv', [24,29,2]); return false;">2</a> Ch 16:15`
	out := linkGeseniusBookAbbreviations(in)
	if !strings.Contains(out, `emitEvent('bcv', [9,11,11])`) || !strings.Contains(out, `>1 S 11:11</ref>`) {
		t.Fatalf("Samuel = %s", out)
	}
	if !strings.Contains(out, `emitEvent('bcv', [11,3,26])`) || !strings.Contains(out, `emitEvent('bcv', [14,16,15])`) {
		t.Fatalf("Kings or Chronicles = %s", out)
	}
	if strings.Contains(out, "[1,1,0]") || strings.Contains(out, ">1</a>") {
		t.Fatalf("split numeral remained: %s", out)
	}
	plain := linkGeseniusBookAbbreviations(`e.g. 1 S 22:13 and 2 K 8:21, <p>1 S 14:30</p>, but Ecc 5:1 Ch 29:16 stays.`)
	if !strings.Contains(plain, `emitEvent('bcv', [9,22,13])`) || !strings.Contains(plain, `emitEvent('bcv', [12,8,21])`) || !strings.Contains(plain, `emitEvent('bcv', [9,14,30])`) {
		t.Fatalf("plain abbreviation = %s", plain)
	}
	if strings.Contains(plain, `emitEvent('bcv', [13,`) || strings.Contains(plain, ">1 Ch 29:16</ref>") {
		t.Fatalf("verse digit was read as a book number: %s", plain)
	}
	again := linkGeseniusBookAbbreviations(plain)
	if strings.Count(again, `emitEvent('bcv', [9,22,13])`) != 1 {
		t.Fatalf("plain abbreviation linked twice: %s", again)
	}
	path := os.Getenv("HOME") + "/biblemate/data/books/Gesenius Hebrew Grammar.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	var rowID int
	for _, ch := range FetchBookChapters(path) {
		if ch.Title == "26. 3.1 Sections 108-112" {
			rowID = ch.ID
			break
		}
	}
	if rowID == 0 {
		t.Fatal("Gesenius section chapter missing")
	}
	live := FetchBookContent(path, rowID, false)
	if !strings.Contains(live, `emitEvent('bcv', [9,11,11])`) || !strings.Contains(live, ">1 S 11:11</ref>") || strings.Contains(live, ">1</a> S ") {
		t.Fatalf("live 1 Samuel citation: %.240s", live)
	}
	var plainID int
	for _, ch := range FetchBookChapters(path) {
		if ch.Title == "27. 3.1 Sections 113-116" {
			plainID = ch.ID
			break
		}
	}
	if plainID == 0 {
		t.Fatal("Gesenius plain-citation chapter missing")
	}
	plainLive := FetchBookContent(path, plainID, false)
	if !strings.Contains(plainLive, `emitEvent('bcv', [9,22,13])`) || !strings.Contains(plainLive, ">1 S 22:13</ref>") {
		t.Fatalf("live plain 1 Samuel citation missing")
	}
}

func TestStoredSeptuagintTargetFollowsTheLabel(t *testing.T) {
	got := finishCommentaryLinks(`<ref onclick="bcv(19,21,23)">Psalms 21:23</ref>. <ref onclick="bcv(19,67,19)">Psalm 67:19</ref>. <ref onclick="bcv(27,3,98)">Daniel 3:98</ref>. <ref onclick="bcv(43,1,52)">John 1:52</ref>.`)
	for _, want := range []string{
		`emitEvent('bcv', [19,22,22])`, `>Psalms 21:23</ref>`,
		`emitEvent('bcv', [19,68,18])`, `>Psalm 67:19</ref>`,
		`emitEvent('bcv', [27,4,1])`, `>Daniel 3:98</ref>`,
		`John 1:52`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "[19,21,23]") || strings.Contains(got, "[19,67,19]") || strings.Contains(got, "[27,3,98]") || strings.Contains(got, "[43,1,52]") {
		t.Fatalf("stored target stayed impossible: %s", got)
	}
}

func TestCommentaryLabelWinsOverStoredTarget(t *testing.T) {
	got := prepareVerseCommentary("", `<ref onclick="bcv(16,3,4)">Neh 9:4</ref> <ref onclick="bcv(9,52,7)">Isaiah 52:7</ref>`, "eng", 0, 0)
	if !strings.Contains(got, `emitEvent('bcv', [16,9,4])`) || strings.Contains(got, "[16,3,4]") {
		t.Fatalf("Nehemiah = %s", got)
	}
	if !strings.Contains(got, `emitEvent('bcv', [23,52,7])`) || strings.Contains(got, "[9,52,7]") {
		t.Fatalf("Isaiah = %s", got)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/commentaries/cCGrk.commentary"
	if _, err := os.Stat(path); err != nil {
		return
	}
	live := FetchCommentary(path, 41, 11, 0, "eng")
	if !strings.Contains(live, `emitEvent('bcv', [16,9,4])`) || strings.Contains(live, "[16,3,4]") {
		t.Fatal("Cambridge Greek still opens Nehemiah 3:4 for a Nehemiah 9:4 label")
	}
}

func TestIsaiahChapterOpensIsaiah(t *testing.T) {
	got := finishCommentaryLinks(`revealed once and for all time in <ref onclick="bcv(9,53,1)">Isaiah 53</ref>. <ref onclick="bcv(65,1,4)">Jude 4</ref>. <ref onclick="bcv(63,1,8)">2 John 8</ref>.`)
	if !strings.Contains(got, `emitEvent('bcv', [23,53,1])`) || !strings.Contains(got, `>Isaiah 53</ref>`) || strings.Contains(got, "[9,53,1]") {
		t.Fatalf("Isaiah 53 = %s", got)
	}
	if !strings.Contains(got, `emitEvent('bcv', [65,1,4])`) || !strings.Contains(got, `>Jude 4</ref>`) {
		t.Fatalf("Jude = %s", got)
	}
	if !strings.Contains(got, `emitEvent('bcv', [63,1,8])`) || !strings.Contains(got, `>2 John 8</ref>`) {
		t.Fatalf("2 John = %s", got)
	}
}

func TestIsaiahSplitChapterDropsTheEcho(t *testing.T) {
	raw := `<ref onclick="bcv(9,53,1)"><a href='bible://1Sa.5.1'>Isa 5</ref>3</a>:"><ref onclick="bcv(9,5,1)">Isa. 5</ref>3</a>`
	got := finishCommentaryLinks(raw)
	if !strings.Contains(got, `emitEvent('bcv', [23,53,1])`) || !strings.Contains(got, `>Isa 53</ref>`) {
		t.Fatalf("primary = %s", got)
	}
	if strings.Contains(got, "[9,5,1]") || strings.Contains(got, "[23,5,1]") || strings.Contains(got, ">Isa. 5</ref>") || strings.Contains(got, "3</a>") {
		t.Fatalf("echo stayed: %s", got)
	}
}

func TestJudAbbreviationOpensJudges(t *testing.T) {
	raw := `Mi. 3:8, <ref onclick="bcv(65,3,10)">Jud. 3:10</ref>. Test. xii, <ref onclick="bcv(65,3,10)">Jud. 3:10</ref>. Judith, <ref onclick="bcv(65,8,2)">Jud. 8:2</ref>. <ref onclick="bcv(65,24,2)">Jud. 24:2</ref>.`
	got := linkCitationContinuations(parser.NewVerseParser("eng").ParseText(finishCommentaryLinks(raw)))
	if strings.Count(got, "7,3,10") != 1 {
		t.Fatalf("Jud. 3:10 = %s", got)
	}
	if strings.Contains(got, "65,3,10") || strings.Contains(got, "65,8,2") || strings.Contains(got, "7,8,2") || strings.Contains(got, "7,24,2") {
		t.Fatalf("Judith, the testament, or chapter 24 was moved: %s", got)
	}
	if !strings.Contains(got, "Test. xii, Jud. 3:10") || !strings.Contains(got, "Judith, Jud. 8:2") || !strings.Contains(got, "Jud. 24:2") {
		t.Fatalf("plain citations dropped: %s", got)
	}
}

func TestPeterAbbreviationOpensPeter(t *testing.T) {
	raw := `cf. P. <ref onclick="bcv(65,2,15)">2:15</ref>. P. <font size="-1" color="Navy">[<i>Note:</i> P. 2 Peter]</font> (<ref onclick="bcv(65,2,6)">2:6</ref>). (1 P. <ref onclick="bcv(65,5,8)">5:8</ref>). P. <ref onclick="bcv(65,1,5)">1:5</ref>. deficient for chap. <ref onclick="bcv(65,2,13)">2:13-16</ref>.`
	got := linkCitationContinuations(parser.NewVerseParser("eng").ParseText(finishCommentaryLinks(raw)))
	for _, want := range []string{"61,2,15", "61,2,6", "60,5,8", "61,1,5", "2:13-16"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "65,2,15") || strings.Contains(got, "65,2,6") || strings.Contains(got, "65,5,8") || strings.Contains(got, "61,2,13") || strings.Contains(got, "65,1,5") {
		t.Fatalf("Peter abbreviation moved the wrong verse: %s", got)
	}
}

func TestThreeJohnVerseOpens(t *testing.T) {
	raw := `<ref onclick="bcv(60,5,14)">1Pe 5:14</ref>; <ref onclick="bcv(64,15,1)">3Jo 15</ref>. (2 and <ref onclick="bcv(64,2,1)">3Jo 2</ref> Peter, and Jude).`
	got := linkCitationContinuations(parser.NewVerseParser("eng").ParseText(finishCommentaryLinks(raw)))
	if !strings.Contains(got, "64,1,15") || strings.Contains(got, "64,15,1") || strings.Contains(got, "64,1,2") {
		t.Fatalf("3Jo 15 = %s", got)
	}
	if !strings.Contains(got, "64,2,1") || !strings.Contains(got, ">3Jo 2</ref> Peter") {
		t.Fatalf("3 John, 2 Peter was split: %s", got)
	}
}

func TestRomanChapterCitesOpen(t *testing.T) {
	got := linkRomanChapterCites(`<sup>79 </sup>Rom. viii. 10. <sup>106 </sup>Matt. xviii. 10. <sup>114 </sup>1 John iii. 2. <sup>90 </sup>Gen. i. Rom. xiii. 11, 12. Matt. xix. 16-19. Vol. i. 2. Eccles. i. 18. Eccles. Hist., ii. 5.`)
	for _, want := range []string{"[45,8,10]", "[40,18,10]", "[62,3,2]", "[1,1,1]", "[45,13,11]", "[45,13,12]", "[40,19,16]", "[40,19,19]", "[21,1,18]"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, ">Vol.") || strings.Contains(got, "[21,2,5]") {
		t.Fatalf("volume title or church history was linked: %s", got)
	}
	kings := linkRomanChapterCites(`Kimchi in 1 Reg. vi. 7. Targum in 1 Reg. xix. 11. (1 Reg. xvii. 2) Vid. in 2 Reg. iv. 16.`)
	for _, want := range []string{"[9,6,7]", "[9,19,11]", "[9,17,2]"} {
		if !strings.Contains(kings, want) {
			t.Fatalf("missing %s in %s", want, kings)
		}
	}
	if strings.Contains(kings, "[10,4,16]") || !strings.Contains(kings, "[12,4,16]") {
		t.Fatalf("2 Reg. iv. 16 should open 2 Kings: %s", kings)
	}
	judges := linkRomanChapterCites(`Jarchi in Jud. v. 10. Targum in Jud. v. 19. Jud. i. 13. De Bell. Jud. iii. 10. Test. xii, Jud. iii. 10. Judith, Jud. viii. 2. Jud. l. 5. c. 2.`)
	if !strings.Contains(judges, "[7,5,10]") || !strings.Contains(judges, "[7,5,19]") || !strings.Contains(judges, "[65,1,13]") {
		t.Fatalf("Jud. should open Judges past chapter 1: %s", judges)
	}
	if strings.Contains(judges, "[7,3,10]") || strings.Contains(judges, "[7,8,2]") || strings.Contains(judges, "[7,50,") || strings.Contains(judges, "[65,5,") {
		t.Fatalf("classical or Jude chapter was moved: %s", judges)
	}
	apoc := linkRomanChapterCites(`Cod. Apoc. V.T. p. 547. Apoc. i. 5.`)
	if strings.Contains(apoc, "[66,5,1]") || strings.Contains(apoc, ">Apoc. V.</ref>") {
		t.Fatalf("apocrypha collection was linked: %s", apoc)
	}
	if !strings.Contains(apoc, "[66,1,5]") || !strings.Contains(apoc, ">Apoc. i. 5</ref>") {
		t.Fatalf("Apoc. i. 5: %s", apoc)
	}
	paral := finishCommentaryLinks(`1 Paral. 10:9. 2 Paral. 14:13. 1 Paral. 17:23. par. 12. 3`)
	for _, want := range []string{
		`emitEvent('bcv', [13,10,9])`, `>1 Paral. 10:9</ref>`,
		`emitEvent('bcv', [14,14,13])`, `>2 Paral. 14:13</ref>`,
		`emitEvent('bcv', [13,17,23])`, `>1 Paral. 17:23</ref>`,
	} {
		if !strings.Contains(paral, want) {
			t.Fatalf("missing %s in %s", want, paral)
		}
	}
	if strings.Contains(paral, ">par. 12") {
		t.Fatalf("prolegomena paragraph was linked: %s", paral)
	}
	page := prepareVerseCommentary("", `Kimchi in 1 Reg. vi. 7.`, "eng", 9, 1)
	if !strings.Contains(page, `bcv(9,6,7)`) && !strings.Contains(page, `[9,6,7]`) {
		t.Fatalf("commentary roman kingdoms = %s", page)
	}
	home, _ := os.UserHomeDir()
	wesley := home + "/biblemate/data/books/Wesley - A Christian Library - Part 2.book"
	if _, err := os.Stat(wesley); err == nil {
		html := FetchBookContent(wesley, 47, false)
		if !strings.Contains(html, "19,18,46") {
			t.Fatal("Psal. 18:46 did not open Psalm 18")
		}
	}
	song := home + "/biblemate/data/books/Post-nicene fathers vol 07.book"
	if _, err := os.Stat(song); err == nil {
		html := FetchBookContent(song, 18, false)
		if !strings.Contains(html, "22,3,1") {
			t.Fatal("Cant. 3:1 did not open the Song")
		}
		html = FetchBookContent(song, 3, false)
		if !strings.Contains(html, "21,7,29") {
			t.Fatal("Eccles. vii. 29 did not open Ecclesiastes")
		}
	}
	path := home + "/biblemate/data/books/Nicene fathers vol 01.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	var rowID int
	for _, ch := range FetchBookChapters(path) {
		if strings.Contains(ch.Title, "Augustine Book XIII Ch 14") {
			rowID = ch.ID
			break
		}
	}
	if rowID == 0 {
		t.Fatal("Augustine chapter missing")
	}
	live := FetchBookContent(path, rowID, false)
	if !strings.Contains(live, `emitEvent('bcv', [45,8,10])`) || !strings.Contains(live, ">Rom. viii. 10</ref>") {
		t.Fatal("Nicene Fathers left Romans 8:10 unlinked")
	}
}

func TestMislabeledBookLinksFollowTheLabel(t *testing.T) {
	in := `<a onclick="emitEvent('bcv', [43,1,14]); return false;">Jon 1:14</a> <a onclick="emitEvent('bcv', [43,5,2]); return false;">Joh 5:2</a> <a onclick="emitEvent('bcv', [9,30,12]); return false;">ISA 30:12</a> <a onclick="emitEvent('bcv', [14,20,20]); return false;">Job 2:2</a>`
	out := repairMislabeledVerseLinks(in)
	if !strings.Contains(out, `emitEvent('bcv', [32,1,14]); return false;">Jon 1:14</a>`) {
		t.Fatalf("Jonah = %s", out)
	}
	if !strings.Contains(out, `emitEvent('bcv', [43,5,2]); return false;">Joh 5:2</a>`) {
		t.Fatalf("John was rewritten: %s", out)
	}
	if !strings.Contains(out, `emitEvent('bcv', [23,30,12]); return false;">ISA 30:12</a>`) {
		t.Fatalf("Isaiah = %s", out)
	}
	if !strings.Contains(out, `emitEvent('bcv', [18,2,2]); return false;">Job 2:2</a>`) {
		t.Fatalf("Job = %s", out)
	}
	home := os.Getenv("HOME")
	ges := home + "/biblemate/data/books/Gesenius Hebrew Grammar.book"
	if _, err := os.Stat(ges); err == nil {
		var id int
		for _, ch := range FetchBookChapters(ges) {
			if ch.Title == "01. Preface & Corrections" {
				id = ch.ID
				break
			}
		}
		if id == 0 {
			t.Fatal("Gesenius preface missing")
		}
		live := FetchBookContent(ges, id, false)
		if !strings.Contains(live, `emitEvent('bcv', [32,1,14])`) || strings.Contains(live, `bcv', [43,1,14]); return false;">Jon 1:14`) {
			t.Fatal("live Jonah citation still opens John")
		}
	}
	uw := home + "/biblemate/data/books/UnfoldindWord_Hebrew_Grammar.book"
	if _, err := os.Stat(uw); err == nil {
		var id int
		for _, ch := range FetchBookChapters(uw) {
			if ch.Title == "Functions as a noun" {
				id = ch.ID
				break
			}
		}
		if id == 0 {
			t.Fatal("Unfolding Word chapter missing")
		}
		live := FetchBookContent(uw, id, false)
		if !strings.Contains(live, `emitEvent('bcv', [23,30,12])`) || strings.Contains(live, `bcv', [9,30,12]); return false;">ISA 30:12`) {
			t.Fatal("live Isaiah citation still opens 1 Samuel")
		}
	}
}

func TestWisdomAbbreviationOpens(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/books/Ante-nicene fathers volume 2.book"
	if _, err := os.Stat(path); err != nil {
		t.Skip("Ante-Nicene volume 2 is not installed")
	}
	html := FetchBookContent(path, 51, false)
	if !strings.Contains(html, "89,8,17") || !strings.Contains(html, "89,8,20") {
		t.Fatal("Wisd. 8:17, 20 did not open Wisdom")
	}
}

func TestFathersPeriodCitesOpen(t *testing.T) {
	home, _ := os.UserHomeDir()
	gal := home + "/biblemate/data/books/Nicene fathers vol 01.book"
	if _, err := os.Stat(gal); err != nil {
		t.Skip("Nicene fathers not installed")
	}
	html := FetchBookContent(gal, 46, false)
	if !strings.Contains(html, `bcv(48,5,2)`) {
		t.Fatal("Gal. 5:2 did not open Galatians")
	}
	tob := home + "/biblemate/data/books/Ante-nicene fathers volume 2.book"
	if _, err := os.Stat(tob); err != nil {
		return
	}
	html = FetchBookContent(tob, 7, false)
	if !strings.Contains(html, `bcv(88,3,8)`) {
		t.Fatal("Tob. 3:8 did not open Tobit")
	}
	jude := home + "/biblemate/data/books/Nicene fathers vol 04.book"
	if _, err := os.Stat(jude); err != nil {
		return
	}
	html = FetchBookContent(jude, 3, false)
	if !strings.Contains(html, `bcv(65,1,14)`) {
		t.Fatal("Jude 14 did not open verse 14")
	}
	galatians := home + "/biblemate/data/books/Nicene fathers vol 13.book"
	if _, err := os.Stat(galatians); err != nil {
		return
	}
	html = FetchBookContent(galatians, 4, false)
	if !strings.Contains(html, `emitEvent('bcv', [48,3,25])`) {
		t.Fatal("Gal. 3:24, 25 did not open verse 25")
	}
}

func TestGeseniusAlephSearch(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/books/Gesenius Hebrew Grammar.book"
	if _, err := os.Stat(path); err != nil {
		t.Skip("Gesenius not installed")
	}
	if len(SearchBookChapters(path, "א", 20)) == 0 {
		t.Fatal("a Hebrew letter should search Gesenius")
	}
	if got := SearchBookChapters(path, "a", 20); len(got) != 0 {
		t.Fatalf("a single English letter should be ignored: %d", len(got))
	}
}

func TestExactChapterParagraphOpensTheChapter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "SampleBurton.book")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Reference (Chapter TEXT, Content TEXT)`); err != nil {
		t.Fatal(err)
	}
	toc := `<p lang="es-MX">00.01 Preface</p><p lang="es-MX"><span style="color:#238554;font-weight:bold;">01.011</span> Present Indicative</p><p>02.043 Moods in Clauses of Result</p><p>You will need the Bibleworks font.</p>`
	if _, err := conn.Exec(`INSERT INTO Reference (Chapter, Content) VALUES (?, ?), (?, ?), (?, ?), (?, ?), (?, ?)`,
		"00 Title", toc,
		"00.01 Preface", `<p>preface</p>`,
		"01.011 Present Indicative", `<p>present</p>`,
		"02.043 Moods in Clauses of Result", `<p>one</p>`,
		"02.043 Moods in Clauses of Result", `<p>two</p>`,
	); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	out := FetchBookContent(path, 1, false)
	if !strings.Contains(out, `emitEvent('book', ['SampleBurton', '00.01 Preface'])`) || !strings.Contains(out, `emitEvent('book', ['SampleBurton', '01.011 Present Indicative'])`) {
		t.Fatalf("contents line = %s", out)
	}
	if strings.Contains(out, ">02.043 Moods in Clauses of Result</ref>") || strings.Contains(out, "Bibleworks font.</ref>") {
		t.Fatalf("ambiguous or prose line became a link: %s", out)
	}
	home, _ := os.UserHomeDir()
	livePath := home + "/biblemate/data/books/Burton - Syntax Moods and Tenses Greek NT.book"
	if _, err := os.Stat(livePath); err != nil {
		return
	}
	var live string
	for _, ch := range FetchBookChapters(livePath) {
		if ch.Title == "00 Burton - Syntax Moods & Tenses" {
			live = FetchBookContent(livePath, ch.ID, false)
			break
		}
	}
	if live == "" || !strings.Contains(live, `emitEvent('book', ['Burton - Syntax Moods and Tenses Greek NT', '00.01 Preface'])`) || !strings.Contains(live, `emitEvent('book', ['Burton - Syntax Moods and Tenses Greek NT', '01.011 Present Indicative'])`) || !strings.Contains(live, `emitEvent('book', ['Burton - Syntax Moods and Tenses Greek NT', '01.00  Tenses'])`) {
		t.Fatal("live Burton contents did not open the chapter")
	}
	if strings.Contains(live, ">02.043 Moods in Clauses of Result</ref>") || strings.Contains(live, "bwgrl installed</ref>") {
		t.Fatal("live Burton linked an ambiguous line or the font note")
	}
	goodwin := home + "/biblemate/data/books/Goodwin - Syntax of Moods - Tenses - Greek - Verb.book"
	if _, err := os.Stat(goodwin); err != nil {
		return
	}
	var title string
	for _, ch := range FetchBookChapters(goodwin) {
		if ch.Title == "0. Title" {
			title = FetchBookContent(goodwin, ch.ID, false)
			break
		}
	}
	if title == "" || !strings.Contains(title, `emitEvent('book', ['Goodwin - Syntax of Moods - Tenses - Greek - Verb', '1. General View of the Moods.'])`) || !strings.Contains(title, `emitEvent('book', ['Goodwin - Syntax of Moods - Tenses - Greek - Verb', '5. The Infinitive.'])`) || strings.Contains(title, ">2. The Tenses.</ref>") {
		t.Fatal("live Goodwin title page did not open the matching chapter")
	}
}

func TestBurtonSectionNumberOpensTheChapter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "BurtonSyntax.book")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Reference (Chapter TEXT, Content TEXT)`); err != nil {
		t.Fatal(err)
	}
	head := func(n string) string {
		return `<span style="font-size:12.5pt;color:#990000;font-weight:bold;">` + n + `</span>`
	}
	present := `see <blu><b>23</b></blu> and <span style="font-size:12.5pt;color:#2E78C2;font-weight:bold;">23</span> and <blu><b>8</b></blu> and <blu><b>7</b></blu> and <blu><b>30-31</b></blu> and <blu><b>40-41</b></blu>.` + head("8")
	if _, err := conn.Exec(`INSERT INTO Reference (Chapter, Content) VALUES (?, ?), (?, ?), (?, ?), (?, ?), (?, ?)`,
		"Present", present,
		"Imperfect", head("23"),
		"Later", head("30")+head("31"),
		"Split A", head("40"),
		"Split B", head("41"),
	); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	out := FetchBookContent(path, 1, false)
	if strings.Count(out, `emitEvent('book', ['BurtonSyntax', 'Imperfect'])`) != 2 || !strings.Contains(out, `emitEvent('book', ['BurtonSyntax', 'Later'])`) || !strings.Contains(out, `emitEvent('page', ['bm-pg-8'])`) || !strings.Contains(out, `id="bm-pg-8"`) {
		t.Fatalf("section cite = %s", out)
	}
	if !strings.Contains(out, `<blu><b>7</b></blu>`) || strings.Contains(out, ">7</b></blu></ref>") || strings.Contains(out, "Split A") || strings.Contains(out, "Split B") {
		t.Fatalf("missing or split section became a link: %s", out)
	}
	darkOut := FetchBookContent(path, 1, true)
	if strings.Count(darkOut, `emitEvent('book', ['BurtonSyntax', 'Imperfect'])`) != 2 || !strings.Contains(darkOut, `id="bm-pg-8"`) || !strings.Contains(darkOut, "#fca5a5") || !strings.Contains(darkOut, "#93c5fd") || strings.Contains(darkOut, "#990000") || strings.Contains(strings.ToLower(darkOut), "#2e78c2") {
		t.Fatalf("dark section cite = %s", darkOut)
	}
	other := filepath.Join(dir, "OtherSyntax.book")
	conn, err = sql.Open("sqlite", other)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Reference (Chapter TEXT, Content TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO Reference (Chapter, Content) VALUES (?, ?), (?, ?)`, "Present", present, "Imperfect", head("23")); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	plain := FetchBookContent(other, 1, false)
	if strings.Contains(plain, "emitEvent('book'") || strings.Contains(plain, "emitEvent('page'") {
		t.Fatalf("non-Burton book linked a section number: %s", plain)
	}
	home, _ := os.UserHomeDir()
	livePath := home + "/biblemate/data/books/Burton - Syntax Moods and Tenses Greek NT.book"
	if _, err := os.Stat(livePath); err != nil {
		return
	}
	var presentLive, imperfect string
	for _, ch := range FetchBookChapters(livePath) {
		switch ch.Title {
		case "01.011 Present Indicative":
			presentLive = FetchBookContent(livePath, ch.ID, false)
		case "01.012 Imperfect Indicative":
			imperfect = FetchBookContent(livePath, ch.ID, false)
		}
	}
	if presentLive == "" || !strings.Contains(presentLive, `emitEvent('book', ['Burton - Syntax Moods and Tenses Greek NT', '01.012 Imperfect Indicative'])`) || !strings.Contains(presentLive, `emitEvent('book', ['Burton - Syntax Moods and Tenses Greek NT', '01.013 Aorist Indicative'])`) || !strings.Contains(presentLive, `color:#2E78C2;font-weight:bold;">7</span>`) || strings.Contains(presentLive, `>7</span></ref>`) {
		t.Fatal("live Burton section 23 or 42 did not open its chapter")
	}
	if imperfect == "" || !strings.Contains(imperfect, `id="bm-pg-23"`) {
		t.Fatal("live Burton section 23 has no heading mark")
	}
}

func TestGoodwinSectionNumberOpensTheChapter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "GoodwinSyntax.book")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Reference (Chapter TEXT, Content TEXT)`); err != nil {
		t.Fatal(err)
	}
	moods := `<p>the potential indicative, see 243. see 6.</p><p>[*] 6. The subjunctive.</p><p>see 9 and see 113.</p><p>Il. xii. 243.</p><p>[*] 9. Ambiguous here.</p>`
	optative := `<p lang="el-GR">[*] <span style="" lang="el-GR">243. As the potential</span></p><p>See 6.</p>`
	other := `<p>[*] 9. Ambiguous there.</p>`
	if _, err := conn.Exec(`INSERT INTO Reference (Chapter, Content) VALUES (?, ?), (?, ?), (?, ?)`,
		"Moods", moods,
		"Optative", optative,
		"Other", other,
	); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	out := FetchBookContent(path, 1, false)
	if !strings.Contains(out, `emitEvent('book', ['GoodwinSyntax', 'Optative'])`) || !strings.Contains(out, `emitEvent('page', ['bm-pg-6'])`) || !strings.Contains(out, `id="bm-pg-6"`) {
		t.Fatalf("Goodwin section cite = %s", out)
	}
	if strings.Contains(out, ">see 9</ref>") || strings.Contains(out, ">see 113</ref>") || strings.Contains(out, ">243.</ref>") {
		t.Fatalf("ambiguous, missing, or line number became a link: %s", out)
	}
	opt := FetchBookContent(path, 2, false)
	if !strings.Contains(opt, `emitEvent('book', ['GoodwinSyntax', 'Moods'])`) || !strings.Contains(opt, `id="bm-pg-243"`) {
		t.Fatalf("section 6 did not open its chapter: %s", opt)
	}
	plainPath := filepath.Join(dir, "OtherMoods.book")
	conn, err = sql.Open("sqlite", plainPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Reference (Chapter TEXT, Content TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO Reference (Chapter, Content) VALUES (?, ?), (?, ?)`, "Moods", moods, "Optative", optative); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	plain := FetchBookContent(plainPath, 1, false)
	if strings.Contains(plain, "emitEvent('book'") || strings.Contains(plain, "emitEvent('page'") {
		t.Fatalf("non-Goodwin book linked a section: %s", plain)
	}
	home, _ := os.UserHomeDir()
	livePath := home + "/biblemate/data/books/Goodwin - Syntax of Moods - Tenses - Greek - Verb.book"
	if _, err := os.Stat(livePath); err != nil {
		return
	}
	var view, use string
	for _, ch := range FetchBookChapters(livePath) {
		switch ch.Title {
		case "1. General View of the Moods.":
			view = FetchBookContent(livePath, ch.ID, false)
		case "4. Use of the Moods":
			use = FetchBookContent(livePath, ch.ID, false)
		}
	}
	if view == "" || !strings.Contains(view, `emitEvent('book', ['Goodwin - Syntax of Moods - Tenses - Greek - Verb', '4. Use of the Moods'])`) || !strings.Contains(view, ">see 243</ref>") || strings.Contains(view, ">see 113</ref>") {
		t.Fatal("live Goodwin see 243 did not open the optative section")
	}
	if use == "" || !strings.Contains(use, `id="bm-pg-243"`) {
		t.Fatal("live Goodwin section 243 has no heading mark")
	}
}

func TestHomilyNumberOpensItsChapter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "SampleFathersHomily.book")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Reference (Chapter TEXT, Content TEXT)`); err != nil {
		t.Fatal(err)
	}
	toc := `<p style="margin-left:72pt;">Homily I</p><p style="margin-left:72pt;">Homily II</p><p>Homily IV</p><p style="margin-left:72pt;">Homily XVIII</p><p style="margin-left:72pt;">Tractate I</p><p style="margin-left:72pt;">Tractate V</p>`
	if _, err := conn.Exec(`INSERT INTO Reference (Chapter, Content) VALUES (?, ?), (?, ?), (?, ?), (?, ?), (?, ?), (?, ?), (?, ?), (?, ?), (?, ?)`,
		"Contents", toc,
		"Homily I Part 1", `<p>one</p>`,
		"Homily I Part 2", `<p>two</p>`,
		"Homily II", `<p>two</p>`,
		"Homily IV", `<p>four</p>`,
		"Homily XVII-XVIII", `<p>range</p>`,
		"Tractate I-II", `<p>tract</p>`,
		"Tractate V Part 1", `<p>five</p>`,
		"Tractate V Part 2", `<p>five</p>`,
	); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	out := FetchBookContent(path, 1, false)
	if !strings.Contains(out, `emitEvent('book', ['SampleFathersHomily', 'Homily II'])`) || !strings.Contains(out, `emitEvent('book', ['SampleFathersHomily', 'Homily IV'])`) || !strings.Contains(out, `emitEvent('book', ['SampleFathersHomily', 'Homily XVII-XVIII'])`) || !strings.Contains(out, `emitEvent('book', ['SampleFathersHomily', 'Tractate I-II'])`) || strings.Contains(out, ">Homily I</ref>") || strings.Contains(out, ">Tractate V</ref>") {
		t.Fatalf("homily line = %s", out)
	}
	home, _ := os.UserHomeDir()
	livePath := home + "/biblemate/data/books/Nicene fathers vol 09.book"
	if _, err := os.Stat(livePath); err != nil {
		return
	}
	var live string
	for _, ch := range FetchBookChapters(livePath) {
		if ch.Title == "19.00.00 Nicene Fathers Vol IX" {
			live = FetchBookContent(livePath, ch.ID, false)
			break
		}
	}
	if live == "" || !strings.Contains(live, `emitEvent('book', ['Nicene fathers vol 09', '19.05.03 Homily II'])`) || !strings.Contains(live, `emitEvent('book', ['Nicene fathers vol 09', '19.05.13 Homily XVII-XVIII'])`) || !strings.Contains(live, `emitEvent('book', ['Nicene fathers vol 09', '19.05.16 Homily XXI'])`) || strings.Contains(live, ">Homily I</ref>") {
		t.Fatal("live Nicene homily line did not open its chapter")
	}
	vol10 := home + "/biblemate/data/books/Nicene fathers vol 10.book"
	var xc string
	for _, ch := range FetchBookChapters(vol10) {
		if ch.Title == "110.00.00 Nicene Fathers Vol X" {
			xc = FetchBookContent(vol10, ch.ID, false)
			break
		}
	}
	if xc == "" || !strings.Contains(xc, `emitEvent('book', ['Nicene fathers vol 10', '110.01.56 Homily LXXXIX-XC'])`) {
		t.Fatal("live Homily XC did not open Homily LXXXIX-XC")
	}
	vol11 := home + "/biblemate/data/books/Nicene fathers vol 11.book"
	var split string
	for _, ch := range FetchBookChapters(vol11) {
		if ch.Title == "111.00.00 Nicene Fathers Vol XI" {
			split = FetchBookContent(vol11, ch.ID, false)
			break
		}
	}
	if split == "" || strings.Contains(split, ">Homily XXXII</ref>") {
		t.Fatal("Homily XXXII is stored twice and should stay text")
	}
	tractPath := home + "/biblemate/data/books/Nicene fathers vol 07.book"
	var tract string
	for _, ch := range FetchBookChapters(tractPath) {
		if ch.Title == "17.00.00 Nicenee Fathers Vol. VII" {
			tract = FetchBookContent(tractPath, ch.ID, false)
			break
		}
	}
	if tract == "" || !strings.Contains(tract, `emitEvent('book', ['Nicene fathers vol 07', '17.01.01 Tractate I-II'])`) || !strings.Contains(tract, ">Tractate I</ref>") {
		t.Fatal("live Tractate I did not open Tractate I-II")
	}
}

func TestGeseniusSplitCitationOpensTheVerse(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/books/Gesenius Hebrew Grammar.book"
	if _, err := os.Stat(path); err != nil {
		t.Skip("Gesenius not installed")
	}
	var preface, intro, isa, chron string
	for _, ch := range FetchBookChapters(path) {
		switch ch.Title {
		case "01. Preface & Corrections":
			preface = FetchBookContent(path, ch.ID, false)
		case "05. Introduction (Sections 1-4)":
			intro = FetchBookContent(path, ch.ID, false)
		case "34. 3.2 Sections 140-147":
			isa = FetchBookContent(path, ch.ID, false)
		case "35. 3.2 Sections 148-156":
			chron = FetchBookContent(path, ch.ID, false)
		}
	}
	if strings.Contains(preface, ">ed. 2</") || strings.Contains(preface, ">,</a>") || strings.Contains(preface, ">,</ref>") || !strings.Contains(preface, "ed. 2") {
		t.Fatalf("edition or comma link = %.200s", preface[strings.Index(preface, "ed. 2")-20:])
	}
	if !strings.Contains(intro, `emitEvent('bcv', [2,21,2])`) || strings.Contains(intro, `>21</a>:2`) || strings.Contains(intro, `>21</ref>:2`) {
		t.Fatal("Exodus 21:2 stayed split")
	}
	if !strings.Contains(isa, `emitEvent('bcv', [23,63,1])`) || strings.Contains(isa, ">Is 6</") {
		t.Fatal("Isaiah 63 stayed split")
	}
	if !strings.Contains(chron, `emitEvent('bcv', [13,29,3])`) || !strings.Contains(chron, ">1 Ch 29:3</ref>") {
		t.Fatal("1 Chronicles 29:3 stayed split")
	}
}

func TestStorySourceOpensTheChapter(t *testing.T) {
	got := PrepareBookHTML(`<i>A Bible story from: <a href='b1 Samuel 10'>1 Samuel 10</a>; <a href='b1 Samuel 15-19'>15-19</a>; <a href='b1 Thessalonians 4:13-5:11'>1 Thessalonians 4:13-5:11</a></i>`, false)
	if !strings.Contains(got, `emitEvent('bcv', [9,10,1])`) || !strings.Contains(got, `>1 Samuel 10</a>`) || !strings.Contains(got, `emitEvent('bcv', [9,15,1])`) || !strings.Contains(got, `>15-19</a>`) || !strings.Contains(got, `emitEvent('bcv', [52,4,13])`) || strings.Contains(got, `href='b`) {
		t.Fatalf("story source = %s", got)
	}
	kings := PrepareBookHTML(`<a href='b1 Kings 1-6'>1 Kings 1-6</a>; <a href='b1 Kings 1:11-12'>11-12</a> <a href='b1 John 1:5-10'>1 John 1:5-10</a>`, false)
	if !strings.Contains(kings, `emitEvent('bcv', [11,11,1])`) || strings.Contains(kings, `[11,1,11]`) || !strings.Contains(kings, `emitEvent('bcv', [62,1,5])`) {
		t.Fatalf("divided kingdom = %s", kings)
	}
	judges := PrepareBookHTML(`<a href='javascript:void(0)' onclick='document.title="BIBLE:::Judges 1-3"'>Judges 1-3</a>; <a href='javascript:void(0)' onclick='document.title="BIBLE:::Judges 1:6-8"'>6-8</a>`, false)
	if !strings.Contains(judges, `emitEvent("bcv", [7,6,1])`) || strings.Contains(judges, `[7,1,6]`) {
		t.Fatalf("deliverers = %s", judges)
	}
	wild := PrepareBookHTML(`<a href='javascript:void(0)' onclick='document.title="BIBLE:::Numbers 10-14"'>Numbers 10-14</a>; <a href='javascript:void(0)' onclick='document.title="BIBLE:::Numbers 10:20"'>20</a>; <a href='javascript:void(0)' onclick='document.title="BIBLE:::Numbers 10:27"'>27</a>`, false)
	if !strings.Contains(wild, `emitEvent("bcv", [4,20,1])`) || !strings.Contains(wild, `emitEvent("bcv", [4,27,1])`) || strings.Contains(wild, `[4,10,20]`) {
		t.Fatalf("wilderness = %s", wild)
	}
	messiah := PrepareBookHTML(`<a href='javascript:void(0)' onclick='document.title="BIBLE:::Genesis 1-3"'>Genesis 1-3</a>; <a href='javascript:void(0)' onclick='document.title="BIBLE:::Genesis 1:6"'>6</a>; <a href='javascript:void(0)' onclick='document.title="BIBLE:::Genesis 1:22"'>22</a>`, false)
	if !strings.Contains(messiah, `emitEvent("bcv", [1,6,1])`) || !strings.Contains(messiah, `emitEvent("bcv", [1,22,1])`) || strings.Contains(messiah, `[1,1,6]`) {
		t.Fatalf("messiah chapters = %s", messiah)
	}
	mark := PrepareBookHTML(`<a href='javascript:void(0)' onclick='document.title="BIBLE:::Mark 1:14-15"'>Mark 1:14-15</a>; <a href='javascript:void(0)' onclick='document.title="BIBLE:::Mark 1:35-39"'>35-39</a>`, false)
	if !strings.Contains(mark, `emitEvent("bcv", [41,1,35])`) {
		t.Fatalf("mark verses = %s", mark)
	}
	farmer := PrepareBookHTML(`<a href='javascript:void(0)' onclick='document.title="BIBLE:::Matthew 13:1-8"'>Matthew 13:1-8</a>; <a href='javascript:void(0)' onclick='document.title="BIBLE:::Matthew 13:18-23"'>18-23</a>`, false)
	if !strings.Contains(farmer, `emitEvent("bcv", [40,13,18])`) {
		t.Fatalf("farmer verses = %s", farmer)
	}
	isaiah := PrepareBookHTML(`<a href='javascript:void(0)' onclick='document.title="BIBLE:::Isaiah 35:3-5"'>35:3-5</a>; <a href='javascript:void(0)' onclick='document.title="BIBLE:::Isaiah 35:61"'>61</a>; <a href='javascript:void(0)' onclick='document.title="BIBLE:::Isaiah 35:53"'>53</a>`, false)
	if !strings.Contains(isaiah, `emitEvent("bcv", [23,35,3])`) || !strings.Contains(isaiah, `emitEvent("bcv", [23,61,1])`) || !strings.Contains(isaiah, `emitEvent("bcv", [23,53,1])`) || strings.Contains(isaiah, `[23,35,61]`) || strings.Contains(isaiah, `[23,35,53]`) {
		t.Fatalf("messiah isaiah = %s", isaiah)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/books/Graphics_Open_Bible_Stories.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	conn, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	var id int
	if err := conn.QueryRow("SELECT rowid FROM Reference WHERE Chapter LIKE '17. God%Covenant with David' LIMIT 1").Scan(&id); err != nil {
		t.Fatal(err)
	}
	live := FetchBookContent(path, id, false)
	if !strings.Contains(live, `emitEvent('bcv', [9,10,1])`) || !strings.Contains(live, `emitEvent('bcv', [10,5,1])`) || !strings.Contains(live, `emitEvent('bcv', [10,11,1])`) || strings.Contains(live, `href='b`) {
		t.Fatal("David story sources did not open")
	}
}

func TestJosephusFolderEndnoteOpensTheNote(t *testing.T) {
	got := PrepareBookHTML(`<A NAME="EndNote Ant 6.1b">(1) Dagon, a famous maritime god</A> <A HREF="New%20folder/EndNote%20Ant%206.1b">(1)</A>`, false)
	if !strings.Contains(got, `="#EndNote Ant 6.1b"`) || strings.Contains(got, "New%20folder") {
		t.Fatalf("folder note = %s", got)
	}
	swapped := PrepareBookHTML(`<A NAME="EndNote Ant 6.23b">(23) David's speech</A> <A HREF="New%20folder/EndNote%20Ant%206.23a">(23)</A>`, false)
	if !strings.Contains(swapped, `="#EndNote Ant 6.23b"`) || strings.Contains(swapped, "New%20folder") {
		t.Fatalf("swapped note = %s", swapped)
	}
	kept := PrepareBookHTML(`<A NAME="EndNote Ant Pre.1b">note</A><A HREF="#EndNote Ant Pre.1b">(1)</A>`, false)
	if strings.Count(kept, `#EndNote Ant Pre.1b`) != 1 {
		t.Fatalf("hash note = %s", kept)
	}
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data_custom/books/Josephus.book"
	if _, err := os.Stat(path); err != nil {
		return
	}
	conn, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	var id int
	if err := conn.QueryRow("SELECT rowid FROM Reference WHERE Chapter=? LIMIT 1", "08 - Antiquities - Book6").Scan(&id); err != nil {
		t.Fatal(err)
	}
	live := FetchBookContent(path, id, false)
	if !strings.Contains(live, `="#EndNote Ant 6.1b"`) || !strings.Contains(live, "famous maritime god") || strings.Contains(live, "New%20folder") {
		t.Fatal("Antiquities book 6 still points at the missing folder")
	}
}

func TestUnclosedBareRefDoesNotSwallowTheNote(t *testing.T) {
	got := prepareVerseCommentary("", `<ref>Joh 19:39</ref> <ref>only five thousand men, as is expressed, Jos 8:12. comparing Jos 8:9, with Jos 8:12`, "eng", 6, 8)
	for _, want := range []string{
		`emitEvent('bcv', [43,19,39])`,
		`emitEvent('bcv', [6,8,12])`,
		`emitEvent('bcv', [6,8,9])`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(strings.ToLower(got), "<ref>") {
		t.Fatalf("bare ref remained: %s", got)
	}
}

func TestZachariahStoredLinkOpensZechariah(t *testing.T) {
	got := prepareVerseCommentary("", `an O. T. one,-Zach. <ref onclick="bcv(44,12,10)">12:10</ref>`, "eng", 44, 2)
	if !strings.Contains(got, "38,12,10") || strings.Contains(got, "44,12,10") {
		t.Fatalf("acts zachariah = %s", got)
	}
	kept := prepareVerseCommentary("", `Zach. <ref onclick="bcv(18,2,5)">Job 2:5</ref>`, "eng", 18, 1)
	if !strings.Contains(kept, "18,2,5") || strings.Contains(kept, "38,2,5") {
		t.Fatalf("job beside the name = %s", kept)
	}
	macc := prepareVerseCommentary("", `1 Macc. <ref onclick="bcv(44,9,56)">9:56</ref> 2 Macc. <ref onclick="bcv(44,2,8)">2:8</ref>`, "eng", 44, 1)
	if !strings.Contains(macc, "81,9,56") || !strings.Contains(macc, "82,2,8") || strings.Contains(macc, "44,9,56") || strings.Contains(macc, "44,2,8") {
		t.Fatalf("maccabees = %s", macc)
	}
	sir := prepareVerseCommentary("", `Sir. <ref onclick="bcv(59,1,1)">1:1</ref>`, "eng", 59, 1)
	if !strings.Contains(sir, "87,1,1") || strings.Contains(sir, "59,1,1") {
		t.Fatalf("sirach = %s", sir)
	}
	rom := prepareVerseCommentary("", `Rom <ref onclick="bcv(44,8,9)">8:9</ref>`, "eng", 44, 16)
	if !strings.Contains(rom, "45,8,9") || strings.Contains(rom, "44,8,9") {
		t.Fatalf("romans = %s", rom)
	}
	psa := prepareVerseCommentary("", `Psa <ref onclick="bcv(44,88,20)">88:20</ref>`, "eng", 44, 1)
	if strings.Contains(psa, "19,88,20") {
		t.Fatalf("psalm verse = %s", psa)
	}
	ecc := prepareVerseCommentary("", `Ecc <ref onclick="bcv(40,9,12)">9:12</ref> Ecc <ref onclick="bcv(44,38,8)">38:8</ref>`, "eng", 40, 1)
	if !strings.Contains(ecc, "87,9,12") || !strings.Contains(ecc, "87,38,8") || strings.Contains(ecc, "21,9,12") {
		t.Fatalf("sirach = %s", ecc)
	}
	jud := prepareVerseCommentary("", `Jud <ref onclick="bcv(44,1,1)">1:1</ref> Jud <ref onclick="bcv(40,13,10)">13:10</ref> Jud <ref onclick="bcv(49,17,2)">17:2</ref>`, "eng", 44, 1)
	if !strings.Contains(jud, "65,1,1") || !strings.Contains(jud, "80,13,10") || !strings.Contains(jud, "7,17,2") || strings.Contains(jud, "7,13,10") {
		t.Fatalf("jud = %s", jud)
	}
	patr := prepareVerseCommentary("", `Test. of Twelve Patriarchs, Jud <ref onclick="bcv(55,21,8)">21:8</ref> See Test. Jud <ref onclick="bcv(65,1,25)">1:25</ref>`, "eng", 55, 2)
	if strings.Contains(patr, "7,21,8") || strings.Contains(patr, "65,21,8") || strings.Contains(patr, "65,1,25") || !strings.Contains(patr, "Jud 1:25") {
		t.Fatalf("patriarchs = %s", patr)
	}
	maccSplit := prepareVerseCommentary("", `<ref onclick="bcv(44,3,4)">4</ref> Macc. <ref onclick="bcv(44,3,15)">3:15</ref> <ref onclick="bcv(43,6,1)">1</ref> Macc. <ref onclick="bcv(43,6,27)">6:27-37</ref>`, "eng", 44, 1)
	if !strings.Contains(maccSplit, "84,3,15") || !strings.Contains(maccSplit, "81,6,27") || strings.Contains(maccSplit, "44,3,15") || strings.Contains(maccSplit, "43,6,27") {
		t.Fatalf("split maccabees = %s", maccSplit)
	}
	sol := prepareVerseCommentary("", `Ps. Sol. <ref onclick="bcv(50,9,9)">9:9</ref> Ps. Sol. <ref onclick="bcv(50,8,39)">8:39</ref> Ps. Sol. <ref onclick="bcv(50,3,13)">3:13-16</ref>`, "eng", 50, 2)
	if !strings.Contains(sol, "90,9,9") || strings.Contains(sol, "50,9,9") || strings.Contains(sol, "90,8,39") || strings.Contains(sol, "50,3,13") || strings.Contains(sol, "90,3,13") || !strings.Contains(sol, "Ps. Sol. 3:13-16") {
		t.Fatalf("psalms of solomon = %s", sol)
	}
	bar := prepareVerseCommentary("", `Baruch <ref onclick="bcv(44,4,18)">4:18</ref> Apoc. Baruch <ref onclick="bcv(43,13,32)">13:32</ref> Tob. <ref onclick="bcv(44,7,17)">7:17</ref>`, "eng", 43, 7)
	if !strings.Contains(bar, "70,4,18") || strings.Contains(bar, "44,4,18") || strings.Contains(bar, "43,13,32") || strings.Contains(bar, "44,7,17") || !strings.Contains(bar, "Baruch 13:32") || !strings.Contains(bar, "Tob. 7:17") {
		t.Fatalf("out of range = %s", bar)
	}
	wisd := prepareVerseCommentary("", `Wisd. <ref onclick="bcv(41,14,25)">14:25</ref> 4 Esd. <ref onclick="bcv(52,7,28)">7:28</ref>`, "eng", 41, 7)
	if !strings.Contains(wisd, "89,14,25") || !strings.Contains(wisd, "77,7,28") {
		t.Fatalf("wisdom = %s", wisd)
	}
	glued := prepareVerseCommentary("", `2Co <ref onclick="bcv(45,4,16)">4:16</ref> 2Jo <ref onclick="bcv(40,1,1)">1:1</ref> 4 Kings <ref onclick="bcv(59,9,28)">9:28</ref> 3 Kings <ref onclick="bcv(66,22,34)">22:34</ref> 2Ch <ref onclick="bcv(40,4,35)">4:35</ref> 1 P. <ref onclick="bcv(45,2,13)">2:13</ref> 1 Esd. <ref onclick="bcv(44,1,5)">1:5</ref> 3 Esd. <ref onclick="bcv(58,4,53)">4:53</ref> 1 C. <ref onclick="bcv(45,1,2)">1:2</ref>`, "eng", 45, 8)
	if !strings.Contains(glued, "47,4,16") || !strings.Contains(glued, "63,1,1") || !strings.Contains(glued, "12,9,28") || !strings.Contains(glued, "11,22,34") || strings.Contains(glued, "14,4,35") || strings.Contains(glued, "45,4,16") || !strings.Contains(glued, "60,2,13") || !strings.Contains(glued, "76,1,5") || !strings.Contains(glued, "76,4,53") || !strings.Contains(glued, "46,1,2") || strings.Contains(glued, "45,2,13") || strings.Contains(glued, "44,1,5") {
		t.Fatalf("glued names = %s", glued)
	}
	ibid := prepareVerseCommentary("", `<ref onclick="bcv(66,19,7)">19:7</ref> ib. <ref onclick="bcv(40,21,2)">21:2</ref> <ref onclick="bcv(62,1,5)">1:5</ref> ib. <ref onclick="bcv(43,3,9)">3:9</ref> <ref onclick="bcv(19,23,1)">23:1</ref> ib. <ref onclick="bcv(40,88,20)">88:20</ref>`, "eng", 40, 1)
	if !strings.Contains(ibid, "66,21,2") || !strings.Contains(ibid, "62,3,9") || strings.Contains(ibid, "40,21,2") || strings.Contains(ibid, "43,3,9") || strings.Contains(ibid, "19,88,20") {
		t.Fatalf("ibid = %s", ibid)
	}
	gosp := prepareVerseCommentary("", `<ref onclick="bcv(62,1,1)">1:1</ref> with Gosp. <ref onclick="bcv(62,1,1)">1:1</ref> Gosp. <ref onclick="bcv(62,3,17)">3:17</ref>`, "eng", 62, 1)
	if !strings.Contains(gosp, "62,1,1") || !strings.Contains(gosp, "43,1,1") || !strings.Contains(gosp, "43,3,17") || strings.Contains(gosp, "62,3,17") {
		t.Fatalf("gospel = %s", gosp)
	}
	other := prepareVerseCommentary("", `Gosp. <ref onclick="bcv(40,5,3)">5:3</ref>`, "eng", 40, 5)
	if strings.Contains(other, "43,5,3") || !strings.Contains(other, "40,5,3") {
		t.Fatalf("other gospel = %s", other)
	}
	classic := prepareVerseCommentary("", `Tertull. c. <ref onclick="bcv(41,4,7)">4:7</ref>. Hor. Epist. <ref onclick="bcv(40,1,16)">1:16</ref>. Euseb. Hist. Ecc <ref onclick="bcv(40,5,16)">5:16</ref>. Pausanias, v. <ref onclick="bcv(43,6,7)">7</ref>, <ref onclick="bcv(43,6,3)">3</ref>. Cicero, <i>in Verrem</i>, v. <ref onclick="bcv(43,11,39)">39</ref>.`, "eng", 42, 4)
	if strings.Contains(classic, "41,4,7") || strings.Contains(classic, "40,1,16") || strings.Contains(classic, "40,5,16") || strings.Contains(classic, "43,6,7") || strings.Contains(classic, "43,11,39") || !strings.Contains(classic, "Tertull. c. 4:7") || !strings.Contains(classic, "Hor. Epist. 1:16") || !strings.Contains(classic, "Pausanias, v. 7, 3") {
		t.Fatalf("classical = %s", classic)
	}
	jos := prepareVerseCommentary("", `Jos. B. J. v. <ref onclick="bcv(42,19,6)">6</ref>. <ref onclick="bcv(42,19,2)">2</ref>. Jos. Antt. v. <ref onclick="bcv(42,10,1)">1</ref>. <ref onclick="bcv(42,10,4)">4</ref>. Jos. B. J. <ref onclick="bcv(58,2,17)">2:17</ref>. Jos. B. J. ii. 21. 5),-of observation (<ref onclick="bcv(7,16,27)">Judg 16:27</ref>`, "eng", 42, 19)
	if strings.Contains(jos, "42,19,6") || strings.Contains(jos, "42,19,2") || strings.Contains(jos, "42,10,1") || strings.Contains(jos, "58,2,17") || !strings.Contains(jos, "Jos. B. J. v. 6. 2") || !strings.Contains(jos, "Jos. Antt. v. 1. 4") || !strings.Contains(jos, "7,16,27") {
		t.Fatalf("josephus = %s", jos)
	}
	vol := prepareVerseCommentary("", `Herod. v. <ref onclick="bcv(43,3,21)">21</ref>. Xen. Anab. v. <ref onclick="bcv(42,1,6)">6</ref>. <ref onclick="bcv(42,1,16)">16</ref>. Herod., v. <ref onclick="bcv(43,4,12)">12</ref>. Strom, v. <ref onclick="bcv(60,2,8)">8</ref>. Jude v. <ref onclick="bcv(45,16,24)">24</ref>.`, "eng", 43, 3)
	if strings.Contains(vol, "43,3,21") || strings.Contains(vol, "42,1,6") || strings.Contains(vol, "42,1,16") || strings.Contains(vol, "45,16,24") || strings.Contains(vol, "43,4,12") || strings.Contains(vol, "60,2,8") || !strings.Contains(vol, "Herod. v. 21") || !strings.Contains(vol, "Xen. Anab. v. 6. 16") || !strings.Contains(vol, "Herod., v. 12") || !strings.Contains(vol, "65,1,24") {
		t.Fatalf("volume = %s", vol)
	}
	more := prepareVerseCommentary("", `Josephus (B. J., v. <ref onclick="bcv(40,27,11)">11</ref>. Joseph., <i>Ant.</i>, ii., v. <ref onclick="bcv(42,8,2)">2</ref>. Euseb. H. E. v. <ref onclick="bcv(44,5,1)">1</ref>. Pliny, v. <ref onclick="bcv(44,11,18)">18</ref>. Diod. Sic. v. <ref onclick="bcv(44,28,12)">12</ref>. See Enoch v. <ref onclick="bcv(65,1,4)">4</ref>, quoted on ver. <ref onclick="bcv(65,1,15)">15</ref>.`, "eng", 40, 27)
	if strings.Contains(more, "40,27,11") || strings.Contains(more, "42,8,2") || strings.Contains(more, "44,5,1") || strings.Contains(more, "44,11,18") || strings.Contains(more, "44,28,12") || strings.Contains(more, "65,1,4") || !strings.Contains(more, "B. J., v. 11") || !strings.Contains(more, "ii., v. 2") || !strings.Contains(more, "H. E. v. 1") || !strings.Contains(more, "Diod. Sic. v. 12") || !strings.Contains(more, "65,1,15") {
		t.Fatalf("more volumes = %s", more)
	}
}
