package db

import (
	"os"
	"strings"
	"testing"
)

func TestPsalm151OpensInTheSeptuagint(t *testing.T) {
	home, _ := os.UserHomeDir()
	lxx := home + "/biblemate/data/bibles/ABT-LXX.bible"
	if _, err := os.Stat(lxx); err != nil {
		t.Skip("Septuagint is not installed")
	}
	html, err := GetBibleChapter(lxx, 86, 1)
	if err != nil || !strings.Contains(html, `id="v86.1.1"`) || strings.Contains(html, `id="v19.151.1"`) || !strings.Contains(html, "David") {
		t.Fatalf("Psalm 151 did not open Psalms 151: err=%v html=%.180s", err, html)
	}
	ownPsalm, err := GetBibleChapter(lxx, 19, 151)
	if err != nil || !strings.Contains(ownPsalm, `id="v19.151.1"`) {
		t.Fatalf("Psalms 151 itself was retargeted: %.120s", ownPsalm)
	}
	plain := GetBibleVersePlain(lxx, 86, 1, 1)
	if !strings.Contains(plain, "David") {
		t.Fatalf("Psalm 151:1 = %q", plain)
	}
	net := home + "/biblemate/data/bibles/NET.bible"
	if _, err := os.Stat(net); err != nil {
		return
	}
	empty, err := GetBibleChapter(net, 86, 1)
	if err != nil || empty != "" {
		t.Fatalf("NET should not invent Psalm 151: err=%v html=%.80s", err, empty)
	}
}

func TestFirstEsdrasOpensInTheSeptuagint(t *testing.T) {
	home, _ := os.UserHomeDir()
	lxx := home + "/biblemate/data/bibles/ABT-LXX.bible"
	if _, err := os.Stat(lxx); err != nil {
		t.Skip("Septuagint is not installed")
	}
	html, err := GetBibleChapter(lxx, 76, 1)
	if err != nil || !strings.Contains(html, "Josiah") || !strings.Contains(html, `id="v76.1.1"`) {
		t.Fatalf("1 Esdras did not open: err=%v html=%.180s", err, html)
	}
	plain := GetBibleVersePlain(lxx, 76, 1, 1)
	if !strings.Contains(plain, "Josiah") {
		t.Fatalf("1 Esdras 1:1 = %q", plain)
	}
	nrsv := home + "/biblemate/data/bibles/NRSV.bible"
	if _, err := os.Stat(nrsv); err != nil {
		return
	}
	own, err := GetBibleChapter(nrsv, 76, 1)
	if err != nil || !strings.Contains(own, "1 Esdras") || strings.Contains(own, "second scroll of the prophet Ezra") {
		t.Fatalf("NRSV 1 Esdras was replaced: err=%v html=%.180s", err, own)
	}
}

func TestPsalm151OpensWhereTheEnglishFileKeepsIt(t *testing.T) {
	home, _ := os.UserHomeDir()
	ceb := home + "/biblemate/data/bibles/CEB.bible"
	if _, err := os.Stat(ceb); err != nil {
		t.Skip("CEB is not installed")
	}
	html, err := GetBibleChapter(ceb, 86, 1)
	if err != nil || !strings.Contains(html, "smallest") {
		t.Fatalf("CEB Psalm 151 = err %v %.180s", err, html)
	}
	solomon, err := GetBibleChapter(ceb, 90, 1)
	if err != nil || !strings.Contains(solomon, "smallest") {
		t.Fatalf("CEB book 90 should still be that psalm: %.120s", solomon)
	}
	lxx := home + "/biblemate/data/bibles/ABT-LXX.bible"
	ps, err := GetBibleChapter(lxx, 86, 1)
	if err != nil || !strings.Contains(ps, `id="v86.1.1"`) || strings.Contains(ps, "utterly distressed") {
		t.Fatalf("Septuagint Psalm 151 became Psalms of Solomon: %.160s", ps)
	}
	man, err := GetBibleChapter(lxx, 85, 1)
	if err != nil || !strings.Contains(man, "Manasseh") || !strings.Contains(man, `id="v85.1.1"`) {
		t.Fatalf("Prayer of Manasseh = err %v %.180s", err, man)
	}
	own, err := GetBibleChapter(ceb, 85, 1)
	if err != nil || !strings.Contains(own, "righteous children") {
		t.Fatalf("CEB Prayer of Manasseh was replaced: %.160s", own)
	}
}

func TestGreekEstherOpensInTheSeptuagint(t *testing.T) {
	home, _ := os.UserHomeDir()
	lxx := home + "/biblemate/data/bibles/ABT-LXX.bible"
	if _, err := os.Stat(lxx); err != nil {
		t.Skip("Septuagint is not installed")
	}
	html, err := GetBibleChapter(lxx, 192, 1)
	if err != nil || !strings.Contains(html, "Mordecai") || !strings.Contains(strings.ToLower(html), "dream") || !strings.Contains(html, `id="v192.1.1"`) {
		t.Fatalf("Greek Esther = err %v %.180s", err, html)
	}
	net := home + "/biblemate/data/bibles/NET.bible"
	empty, err := GetBibleChapter(net, 192, 1)
	if err != nil || empty != "" {
		t.Fatalf("NET should not invent Greek Esther: %.80s", empty)
	}
	heb, err := GetBibleChapter(net, 17, 1)
	if err != nil || !strings.Contains(heb, "Ahasuerus") {
		t.Fatalf("NET Esther was replaced: %.160s", heb)
	}
}

func TestPrayerOfAzariahOpensInTheSeptuagint(t *testing.T) {
	home, _ := os.UserHomeDir()
	lxx := home + "/biblemate/data/bibles/ABT-LXX.bible"
	if _, err := os.Stat(lxx); err != nil {
		t.Skip("Septuagint is not installed")
	}
	html, err := GetBibleChapter(lxx, 72, 1)
	if err != nil || !strings.Contains(html, "Azariah") || !strings.Contains(html, "Hananiah") || !strings.Contains(html, `id="v72.1.26"`) || !strings.Contains(html, `id="v72.1.52"`) {
		t.Fatalf("Prayer of Azariah = err %v %.180s", err, html)
	}
	verse := GetBibleVersePlain(lxx, 72, 1, 26)
	if !strings.Contains(verse, "Blessed") {
		t.Fatalf("verse 26 = %q", verse)
	}
	if GetBibleVersePlain(lxx, 72, 1, 1) != "" {
		t.Fatal("Greek verse 1 should stay empty")
	}
	ceb := home + "/biblemate/data/bibles/CEB.bible"
	own, err := GetBibleChapter(ceb, 72, 1)
	if err != nil || !strings.Contains(own, "Shadrach") {
		t.Fatalf("CEB Prayer of Azariah was replaced: %.160s", own)
	}
	net := home + "/biblemate/data/bibles/NET.bible"
	empty, err := GetBibleChapter(net, 72, 1)
	if err != nil || empty != "" {
		t.Fatalf("NET should not invent the prayer: %.80s", empty)
	}
}

func TestSeptuagintListsTheStoredFallbacks(t *testing.T) {
	home, _ := os.UserHomeDir()
	lxx := home + "/biblemate/data/bibles/ABT-LXX.bible"
	if _, err := os.Stat(lxx); err != nil {
		t.Skip("Septuagint is not installed")
	}
	books, err := GetBibleBookList(lxx)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range []int{72, 85, 86, 192} {
		if !hasBook(books, b) {
			t.Fatalf("Septuagint list dropped book %d", b)
		}
	}
	if hasBook(books, 76) {
		t.Fatal("Septuagint listed 1 Esdras twice: book 76 and the stored book 77")
	}
	if !hasBook(books, 77) {
		t.Fatal("Septuagint list dropped the stored 1 Esdras")
	}
	chapters, err := GetBibleChapterList(lxx, 72)
	if err != nil || len(chapters) != 1 || chapters[0] != 1 {
		t.Fatalf("Azariah chapters = %v %v", chapters, err)
	}
	verses, err := GetBibleVerseList(lxx, 72, 1)
	if err != nil || len(verses) == 0 || verses[0] != 26 || !hasBook(verses, 52) || !hasBook(verses, 88) || hasBook(verses, 1) {
		t.Fatalf("Azariah verses = %v %v", verses, err)
	}
	esdras, err := GetBibleChapterList(lxx, 76)
	if err != nil || len(esdras) != 9 || esdras[0] != 1 || esdras[8] != 9 {
		t.Fatalf("1 Esdras chapters = %v %v", esdras, err)
	}
	net := home + "/biblemate/data/bibles/NET.bible"
	protestant, err := GetBibleBookList(net)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range []int{72, 76, 85, 86, 192} {
		if hasBook(protestant, b) {
			t.Fatalf("NET invented book %d", b)
		}
	}
	ceb := home + "/biblemate/data/bibles/CEB.bible"
	own, err := GetBibleVerseList(ceb, 72, 1)
	if err != nil || !hasBook(own, 1) {
		t.Fatalf("CEB Prayer of Azariah verses = %v %v", own, err)
	}
}

func hasBook(list []int, n int) bool {
	for _, b := range list {
		if b == n {
			return true
		}
	}
	return false
}
