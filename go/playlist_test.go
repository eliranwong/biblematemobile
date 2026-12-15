package mobileapp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSplitPlaylistCarriageReturn(t *testing.T) {
	raw := "Galatians_0_An_Overview.mp3\rGalatians_1_Paul_s_Gospel.mp3\rGalatians_6_Restoration_and_Grace.mp3\r"
	lines := splitPlaylist(raw)
	if len(lines) != 3 {
		t.Fatalf("expected 3 tracks, got %d (%v)", len(lines), lines)
	}
	v, title := parsePodcastFile(lines[1])
	if v != 1 || title != "Paul's Gospel" {
		t.Fatalf("unexpected chapter parse: %d %q", v, title)
	}
	v0, overview := parsePodcastFile(lines[0])
	if v0 != 0 || overview != "An Overview" {
		t.Fatalf("unexpected overview parse: %d %q", v0, overview)
	}
}

func TestRuthPlaylistTabs(t *testing.T) {
	raw := "Ruth_0_Overview.mp3\t\t\t\tRuth_3_Ruth_and_Boaz.mp3\nRuth_1_Naomi_and_Ruth.mp3\t\t\tRuth_4_Boaz_Redeems_Ruth.mp3\nRuth_2_Ruth_s_Gleaning_and_Boaz_s_Kindness.mp3\n"
	lines := splitPlaylist(raw)
	if len(lines) != 5 {
		t.Fatalf("expected 5 Ruth tracks, got %d (%v)", len(lines), lines)
	}
	got := resolvePlaylistFiles(lines, []string{
		"08_Ruth.m3u",
		"Ruth_0_Overview.mp3",
		"Ruth_1_Naomi_and_Ruth.mp3",
		"Ruth_2_Ruth_s_Gleaning_and_Boaz_s_Kindness.mp3",
		"Ruth_3_Ruth_and_Boaz.mp3",
		"Ruth_4_Boaz_Redeems_Ruth.mp3",
	})
	if len(got) != 5 || got[0] != "Ruth_0_Overview.mp3" || got[1] != "Ruth_3_Ruth_and_Boaz.mp3" {
		t.Fatalf("ruth files = %v", got)
	}
}

func TestPlaylistSkipsRevisedDuplicate(t *testing.T) {
	listed := []string{"Daniel_02-Nebuchadnezzar_s_Dream_and_Daniel_s_Interpretation.mp3"}
	got := resolvePlaylistFiles(listed, []string{
		listed[0],
		"Daniel_02_Nebuchadnezzar_s_Dream_and_Daniel_s_Interpretation_revised.mp3",
	})
	if len(got) != 1 || got[0] != listed[0] {
		t.Fatalf("daniel chapter 2 = %v", got)
	}
	missing := resolvePlaylistFiles(listed, []string{
		"Daniel_02_Nebuchadnezzar_s_Dream_and_Daniel_s_Interpretation_revised.mp3",
	})
	if len(missing) != 1 || !strings.Contains(missing[0], "revised") {
		t.Fatalf("missing playlist file should use the recording on disk: %v", missing)
	}
}

func TestFirstSamuelCovenantIsChapterTwenty(t *testing.T) {
	v, title := parsePodcastFile("1_Samuel_10_Jonathan_and_David_s_Covenant.mp3")
	if v != 20 || title != "Jonathan and David's Covenant" {
		t.Fatalf("covenant = %d %q", v, title)
	}
	anoint, _ := parsePodcastFile("1_Samuel_10_Saul_s_Anointing_and_Public_Choosing.mp3")
	if anoint != 10 {
		t.Fatalf("anointing = %d", anoint)
	}
	got := resolvePlaylistFiles(
		[]string{"1_Samuel_10_Jonathan_and_David_s_Covenant.mp3"},
		[]string{
			"1_Samuel_10_Jonathan_and_David_s_Covenant.mp3",
			"1_Samuel_10_Saul_s_Anointing_and_Public_Choosing.mp3",
		},
	)
	if len(got) != 2 || got[1] != "1_Samuel_10_Saul_s_Anointing_and_Public_Choosing.mp3" {
		t.Fatalf("both chapters should be listed: %v", got)
	}
}

func TestDanielHyphenChapter(t *testing.T) {
	v, title := parsePodcastFile("Daniel_06-Daniel_and_the_Lions_Den.mp3")
	if v != 6 || title != "Daniel and the Lions Den" {
		t.Fatalf("lions = %d %q", v, title)
	}
	v, title = parsePodcastFile("Daniel_02-Nebuchadnezzar_s_Dream_and_Daniel_s_Interpretation.mp3")
	if v != 2 || title != "Nebuchadnezzar's Dream and Daniel's Interpretation" {
		t.Fatalf("dream = %d %q", v, title)
	}
	v, _ = parsePodcastFile("Daniel_01_Faith_Wisdom_and_Royal_Favor.mp3")
	if v != 1 {
		t.Fatalf("chapter 1 = %d", v)
	}
	v, title = parsePodcastFile("Daniel_00_Overview.mp3")
	if v != 0 || title != "Overview" {
		t.Fatalf("overview = %d %q", v, title)
	}
}

func TestSingleChapterPodcast(t *testing.T) {
	v, title := parsePodcastFile("Obadiah_A_Prophecy_of_Doom_and_Restoration.mp3")
	if v != 1 || title != "Obadiah A Prophecy of Doom and Restoration" {
		t.Fatalf("obadiah = %d %q", v, title)
	}
	v, title = parsePodcastFile("57_Philemon_Paul_to_Philemon.mp3")
	if v != 1 || title != "Philemon Paul to Philemon" {
		t.Fatalf("philemon = %d %q", v, title)
	}
	v, title = parsePodcastFile("Jude_A_Letter_of_Warning_and_Encouragement.mp3")
	if v != 1 || !strings.Contains(title, "Warning") {
		t.Fatalf("jude = %d %q", v, title)
	}
	v, title = parsePodcastFile("Jeremiah_An_Overview.mp3")
	if v != 0 || title != "Jeremiah An Overview" {
		t.Fatalf("jeremiah overview = %d %q", v, title)
	}
}

func TestPodcastFolderDoesNotPrefixMatch(t *testing.T) {
	folders := map[string]string{
		"01_Genesis": "/gen",
		"10_2Samuel": "/sam",
		"11_1Kings":  "/kings",
	}
	folder, dir := podcastFolderForBook(folders, 1)
	if folder != "01_Genesis" || dir != "/gen" {
		t.Fatalf("book 1 resolved to %s %s", folder, dir)
	}
	folder, dir = podcastFolderForBook(folders, 10)
	if folder != "10_2Samuel" || dir != "/sam" {
		t.Fatalf("book 10 resolved to %s %s", folder, dir)
	}
}

func TestChapterAudioSelectionGroupsWords(t *testing.T) {
	verses := chapterAudioSelection([]string{"NET_1_1_10.mp3", "NET_1_1_2.mp3", "NET_1_1_1.mp3"})
	if len(verses) != 3 || verses[0].Verse != 1 || verses[1].Verse != 2 || verses[2].Verse != 10 {
		t.Fatalf("verse order: %+v", verses)
	}
	words := chapterAudioSelection([]string{
		"lex_BHS5_1_1_1_9.mp3",
		"BHS5_1_1_1_2.mp3",
		"BHS5_1_1_1_1.mp3",
		"BHS5_1_1_2_1.mp3",
	})
	if len(words) != 2 || words[0].Verse != 1 || len(words[0].Files) != 2 || words[0].Files[0] != "BHS5_1_1_1_1.mp3" {
		t.Fatalf("word group: %+v", words)
	}
	if words[1].Verse != 2 || len(words[1].Files) != 1 {
		t.Fatalf("second verse: %+v", words)
	}
}

func TestInstalledBHS5GroupsByVerse(t *testing.T) {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, "biblemate", "data", "audio", "bibles", "BHS5", "default", "1_1")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Skip("BHS5 audio not installed")
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	got := chapterAudioSelection(names)
	if len(got) < 30 || len(got) > 40 {
		t.Fatalf("Genesis 1 should be one row per verse, got %d from %d files", len(got), len(names))
	}
	if len(got[0].Files) < 2 {
		t.Fatalf("verse 1 should keep its word clips: %+v", got[0])
	}
}

func TestParseAudioFileName(t *testing.T) {
	n, ok := parseAudioFileName("NET_1_1_10.mp3")
	if !ok || n.word || n.verse != 10 {
		t.Fatalf("verse file: %+v ok=%v", n, ok)
	}
	n, ok = parseAudioFileName("NET_1_1_2.mp3")
	if !ok || n.verse != 2 {
		t.Fatalf("verse 2 sorted as %d", n.verse)
	}
	n, ok = parseAudioFileName("BHS5_10_1_10_160654.mp3")
	if !ok || !n.word || n.verse != 10 || n.seq != 160654 {
		t.Fatalf("word file: %+v ok=%v", n, ok)
	}
}
