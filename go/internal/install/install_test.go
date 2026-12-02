package install

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveAction(t *testing.T) {
	remote := []string{"abc"}
	cases := []struct {
		name   string
		exists bool
		force  bool
		record []string
		has    bool
		want   string
	}{
		{"missing", false, false, nil, false, "download"},
		{"force", true, true, remote, true, "download"},
		{"seed", true, false, nil, false, "seed"},
		{"same", true, false, remote, true, "skip"},
		{"newer", true, false, []string{"old"}, true, "upgrade"},
	}
	for _, tc := range cases {
		got := ResolveAction(tc.exists, tc.force, tc.record, tc.has, remote)
		if got != tc.want {
			t.Fatalf("%s: got %s want %s", tc.name, got, tc.want)
		}
	}
}

func TestGroupSplitArchives(t *testing.T) {
	blobs := []blob{
		{Path: "biblemate/data/vectors/encyclopedia.db.zip.part002", SHA: "b"},
		{Path: "biblemate/data/vectors/encyclopedia.db.zip.part001", SHA: "a"},
		{Path: "biblemate/data/bibles/NET.bible.zip", SHA: "n"},
		{Path: "biblemate/README.md", SHA: "r"},
	}
	got := groupArchives(blobs, dataPrefix)
	if len(got) != 2 {
		t.Fatalf("archives: %+v", got)
	}
	if got[0].ZipRel != "bibles/NET.bible.zip" || len(got[0].Parts) != 1 || got[0].Parts[0].SHA != "n" {
		t.Fatalf("net: %+v", got[0])
	}
	if got[1].ZipRel != "vectors/encyclopedia.db.zip" || len(got[1].Parts) != 2 {
		t.Fatalf("encyclopedia: %+v", got[1])
	}
	if got[1].Parts[0].SHA != "a" || got[1].Parts[1].SHA != "b" {
		t.Fatalf("part order: %+v", got[1].Parts)
	}
}

func TestManifestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	in := map[string]signature{
		"bibles/NET.bible.zip": {Parts: []string{"one", "two"}, List: true},
		"01/file.mp3":          {Parts: []string{"sha"}},
	}
	if err := saveManifest(dir, in); err != nil {
		t.Fatal(err)
	}
	out := loadManifest(dir)
	if !out["bibles/NET.bible.zip"].List || len(out["bibles/NET.bible.zip"].Parts) != 2 {
		t.Fatalf("archive: %+v", out["bibles/NET.bible.zip"])
	}
	if out["01/file.mp3"].List || out["01/file.mp3"].Parts[0] != "sha" {
		t.Fatalf("file: %+v", out["01/file.mp3"])
	}
}

func TestUnzipRefusesEscape(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "bad.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create("../outside.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("nope")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()
	dest := filepath.Join(dir, "out")
	if err := os.Mkdir(dest, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := unzip(zipPath, dest); err == nil {
		t.Fatal("zip slip was accepted")
	}
	if _, err := os.Stat(filepath.Join(dir, "outside.txt")); err == nil {
		t.Fatal("escaped file was written")
	}
}

func TestInstallZipReplacesFile(t *testing.T) {
	dir := t.TempDir()
	parent := filepath.Join(dir, "bibles")
	if err := os.Mkdir(parent, 0o755); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(parent, "NET.bible")
	if err := os.WriteFile(old, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(dir, "NET.bible.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create("NET.bible")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("new")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if err := installZip(zipPath, parent); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(old)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "new" {
		t.Fatalf("body %q", body)
	}
}

func TestWorkspaceKeepsNotes(t *testing.T) {
	if keepWorkspaceFile("notes/43_3_16.md", true) {
		t.Fatal("existing note would be replaced")
	}
	if !keepWorkspaceFile("notes/sample.md", false) {
		t.Fatal("a missing note can be added")
	}
	if keepWorkspaceFile("biblematedesktop.json", true) {
		t.Fatal("settings would be replaced")
	}
	if !keepWorkspaceFile(".agents/skills/study.md", true) {
		t.Fatal("agent files should update")
	}
}
