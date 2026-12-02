package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
