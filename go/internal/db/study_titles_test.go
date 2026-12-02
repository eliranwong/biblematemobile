package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSearchStudyTitlesAaron(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/vectors/dictionary.db"
	if _, err := os.Stat(path); err != nil {
		t.Skip("dictionary index not installed")
	}
	hits := SearchStudyTitles(path, "Dictionary", "Aaron", 8)
	if len(hits) == 0 || hits[0].Title != "Aaron" {
		t.Fatalf("expected Aaron first, got %+v", hits)
	}
	found := false
	for _, h := range hits {
		if h.Path == "EAS9" {
			found = true
		}
		if strings.Contains(h.Title, "Aaronites") && hits[0].Title != "Aaron" {
			t.Fatalf("longer title outranked the exact name: %+v", hits)
		}
	}
	if !found {
		t.Fatalf("EAS9 missing: %+v", hits)
	}
	if got := SearchStudyTitles(path, "not_a_table", "Aaron", 5); len(got) != 0 {
		t.Fatalf("unknown table returned %+v", got)
	}
	sa := SearchStudyTitles(path, "Dictionary", "sa", 0)
	foundSabbath := false
	for _, hit := range sa {
		if hit.Title == "Sabbath" {
			foundSabbath = true
			break
		}
	}
	if len(sa) < 100 || !foundSabbath {
		t.Fatalf("sa search dropped Sabbath: %d hits", len(sa))
	}
}

func TestSearchStudyTitlesTrailingComma(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dict.db")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Dictionary (path TEXT, entry TEXT)`); err != nil {
		t.Fatal(err)
	}
	rows := []struct{ path, entry string }{
		{"FAU1", "Meat"},
		{"FAU2", "Meat offering"},
		{"ISB1", "A"},
		{"ISB2", "Aaron"},
		{"ISB3", "Abi-Albon"},
		{"ISB4", "Accad; Accadians"},
	}
	for _, row := range rows {
		if _, err := conn.Exec(`INSERT INTO Dictionary (path, entry) VALUES (?, ?)`, row.path, row.entry); err != nil {
			t.Fatal(err)
		}
	}
	_ = conn.Close()
	meat := SearchStudyTitles(path, "Dictionary", "MEAT,", 5)
	if len(meat) != 1 || meat[0].Title != "Meat" || meat[0].Path != "FAU1" {
		t.Fatalf("MEAT, = %+v", meat)
	}
	letter := SearchStudyTitles(path, "Dictionary", "A,", 5)
	if len(letter) != 1 || letter[0].Title != "A" {
		t.Fatalf("A, = %+v", letter)
	}
	albon := SearchStudyTitles(path, "Dictionary", "ABI-ALBON,", 5)
	if len(albon) != 1 || albon[0].Title != "Abi-Albon" {
		t.Fatalf("ABI-ALBON, = %+v", albon)
	}
	accad := SearchStudyTitles(path, "Dictionary", "ACCAD,", 5)
	if len(accad) != 1 || accad[0].Title != "Accad; Accadians" {
		t.Fatalf("ACCAD, = %+v", accad)
	}
	home, _ := os.UserHomeDir()
	live := home + "/biblemate/data/vectors/encyclopedia.db"
	if _, err := os.Stat(live); err != nil {
		return
	}
	got := SearchStudyTitles(live, "ISB", "MEAT,", 5)
	if len(got) != 1 || got[0].Title != "Meat" || got[0].Path != "ISBE5836" {
		t.Fatalf("live MEAT, = %+v", got)
	}
}

func TestSearchStudyTitlesPunctuation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "enc.db")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE ISB (path TEXT, entry TEXT)`); err != nil {
		t.Fatal(err)
	}
	rows := []struct{ path, entry string }{
		{"ISBE743", "Armor; Arms"},
		{"HAS3437", "Locust"},
		{"HAS1", "Charger"},
		{"ISBE289", "Ah; Aha"},
		{"ISBE290", "Ah Aha"},
		{"ISBE171", "Adam, in the Old Testament and the Apocrypha"},
		{"HAS689", "Babel, Tower Of"},
		{"HAS4676", "River Of Egypt"},
		{"HAS10", "Man, Son of"},
		{"HAS11", "Son, Man of"},
	}
	for _, row := range rows {
		if _, err := conn.Exec(`INSERT INTO ISB (path, entry) VALUES (?, ?)`, row.path, row.entry); err != nil {
			t.Fatal(err)
		}
	}
	_ = conn.Close()
	armor := SearchStudyTitles(path, "ISB", "ARMOR, ARMS", 5)
	if len(armor) != 1 || armor[0].Path != "ISBE743" {
		t.Fatalf("ARMOR, ARMS = %+v", armor)
	}
	locust := SearchStudyTitles(path, "ISB", "Locust (8)", 5)
	if len(locust) != 1 || locust[0].Title != "Locust" {
		t.Fatalf("Locust (8) = %+v", locust)
	}
	charger := SearchStudyTitles(path, "ISB", "Charger; House", 5)
	if len(charger) != 1 || charger[0].Title != "Charger" {
		t.Fatalf("Charger; House = %+v", charger)
	}
	if got := SearchStudyTitles(path, "ISB", "AH, AHA", 5); len(got) != 0 {
		t.Fatalf("two Ah Aha articles opened: %+v", got)
	}
	adam := SearchStudyTitles(path, "ISB", "ADAM IN THE OLD TESTAMENT AND THE APOCRYPHA", 5)
	if len(adam) != 1 || adam[0].Path != "ISBE171" {
		t.Fatalf("Adam = %+v", adam)
	}
	babel := SearchStudyTitles(path, "ISB", "Tower of Babel", 5)
	if len(babel) != 1 || babel[0].Path != "HAS689" {
		t.Fatalf("Tower of Babel = %+v", babel)
	}
	river := SearchStudyTitles(path, "ISB", "Egypt [River of]", 5)
	if len(river) != 1 || river[0].Path != "HAS4676" {
		t.Fatalf("Egypt [River of] = %+v", river)
	}
	if got := SearchStudyTitles(path, "ISB", "Man of Son", 5); len(got) != 0 {
		t.Fatalf("two reversed titles opened: %+v", got)
	}
	home, _ := os.UserHomeDir()
	live := home + "/biblemate/data/vectors/encyclopedia.db"
	if _, err := os.Stat(live); err != nil {
		return
	}
	liveArmor := SearchStudyTitles(live, "ISB", "ARMOR, ARMS", 5)
	if len(liveArmor) != 1 || liveArmor[0].Path != "ISBE743" || liveArmor[0].Title != "Armor; Arms" {
		t.Fatalf("live Armor = %+v", liveArmor)
	}
	liveBabel := SearchStudyTitles(live, "HAS", "Tower of Babel", 5)
	if len(liveBabel) != 1 || liveBabel[0].Path != "HAS689" || liveBabel[0].Title != "Babel, Tower Of" {
		t.Fatalf("live Tower of Babel = %+v", liveBabel)
	}
	liveRiver := SearchStudyTitles(live, "HAS", "Egypt [River of]", 5)
	if len(liveRiver) != 1 || liveRiver[0].Path != "HAS4676" {
		t.Fatalf("live River of Egypt = %+v", liveRiver)
	}
}

func TestSearchStudyTitlesKeepsEveryMatch(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dict.db")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Dictionary (path TEXT, entry TEXT)`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 45; i++ {
		if _, err := conn.Exec(`INSERT INTO Dictionary (path, entry) VALUES (?, ?)`, "P"+string(rune('A'+i%26)), "Sa"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := conn.Exec(`INSERT INTO Dictionary (path, entry) VALUES ('S1', 'Sabbath')`); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
	all := SearchStudyTitles(path, "Dictionary", "sa", 0)
	if len(all) != 46 {
		t.Fatalf("expected every title, got %d", len(all))
	}
	if len(SearchStudyTitles(path, "Dictionary", "sa", 40)) != 40 {
		t.Fatal("an explicit limit should still apply")
	}
}

func TestChineseNameIndex(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/vectors/exlbn.db"
	if _, err := os.Stat(path); err != nil {
		t.Skip("name index not installed")
	}
	all := NameIndex(path, "exlbn_tc", "")
	if len(all) < 2000 {
		t.Fatalf("traditional names = %d", len(all))
	}
	if all["大衛"] != "摯愛，親愛" {
		t.Fatalf("大衛 = %q", all["大衛"])
	}
	if got := NameIndex(path, "exlbn_tc", "摯愛"); got["大衛"] != "摯愛，親愛" {
		t.Fatalf("meaning search = %q", got["大衛"])
	}
	if NameMeaning("瑪他尼雅", "瑪他尼雅 -") != "" {
		t.Fatalf("empty gloss = %q", NameMeaning("瑪他尼雅", "瑪他尼雅 -"))
	}
}

func TestChineseTopicIndexFile(t *testing.T) {
	home, _ := os.UserHomeDir()
	data := home + "/biblemate/data"
	path, table := EXLBVectorPath(data, "exlbt", "tc")
	if table != "exlbt_tc" || !strings.HasSuffix(path, "/vectors/exlbt_tc.db") {
		t.Fatalf("topic index: %s %s", path, table)
	}
	people, peopleTable := EXLBVectorPath(data, "exlbp", "tc")
	if peopleTable != "exlbp_tc" || !strings.HasSuffix(people, "/vectors/exlbp.db") {
		t.Fatalf("people index: %s %s", people, peopleTable)
	}
	eng, engTable := EXLBVectorPath(data, "exlbt", "eng")
	if engTable != "exlbt" || !strings.HasSuffix(eng, "/vectors/exlbt.db") {
		t.Fatalf("english topics: %s %s", eng, engTable)
	}
	if _, err := os.Stat(path); err != nil {
		t.Skip("Chinese topic index not installed")
	}
	hits := SearchStudyTitles(path, table, "神是愛", 5)
	if len(hits) == 0 || !strings.Contains(hits[0].Title, "神是愛") {
		t.Fatalf("expected 神是愛, got %+v", hits)
	}
	listed := ListStudyTitles(path, table, 0, 5)
	if len(listed) == 0 || listed[0].Title == "" {
		t.Fatalf("empty Chinese topic list: %+v", listed)
	}
}
