package notes

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDecideKeepsTheSideThatChanged(t *testing.T) {
	local := noteSide{present: true, content: "local", when: time.Now()}
	remote := noteSide{present: true, content: "remote", when: time.Now().Add(-time.Hour)}
	last := contentHash("remote")
	got := decide(local, remote, last)
	if !got.upload || got.content != "local" || got.conflict != "" {
		t.Fatalf("local edit should upload: %+v", got)
	}

	last = contentHash("local")
	got = decide(local, remote, last)
	if !got.writeSet || got.write != "remote" || got.upload {
		t.Fatalf("remote edit should download: %+v", got)
	}
}

func TestDecideArchivesTheOlderCopy(t *testing.T) {
	older := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	newer := older.Add(time.Hour)
	got := decide(
		noteSide{present: true, content: "desk", when: newer},
		noteSide{present: true, content: "web", when: older},
		contentHash("original"),
	)
	if got.content != "desk" || got.conflict != "web" || !got.upload {
		t.Fatalf("newer local copy should win: %+v", got)
	}
	got = decide(
		noteSide{present: true, content: "desk", when: older},
		noteSide{present: true, content: "web", when: newer},
		contentHash("original"),
	)
	if got.write != "web" || got.conflict != "desk" || got.upload {
		t.Fatalf("newer Drive copy should win: %+v", got)
	}
}

func TestDecideDeletesOnlyTheUnchangedSide(t *testing.T) {
	body := "verse note"
	hash := contentHash(body)
	got := decide(noteSide{}, noteSide{present: true, content: body}, hash)
	if !got.deleteRemote {
		t.Fatalf("a local delete should remove the Drive note: %+v", got)
	}
	got = decide(noteSide{present: true, content: body}, noteSide{}, hash)
	if !got.writeSet || got.write != "" {
		t.Fatalf("a Drive delete should remove the local note: %+v", got)
	}
}

type memDrive struct {
	files map[string]remoteFile
	seq   int
}

func (m *memDrive) List(context.Context) ([]remoteFile, error) {
	var out []remoteFile
	for _, f := range m.files {
		out = append(out, f)
	}
	return out, nil
}

func (m *memDrive) Get(_ context.Context, id string) (string, error) {
	return m.files[id].Content, nil
}

func (m *memDrive) Put(_ context.Context, id, name, body string) (string, error) {
	if id == "" {
		m.seq++
		id = "id-" + name
	}
	prev := m.files[id]
	mod := time.Now().UTC()
	if !prev.Modified.IsZero() {
		mod = prev.Modified
	}
	m.files[id] = remoteFile{ID: id, Name: name, Content: body, Modified: mod}
	return id, nil
}

func (m *memDrive) Delete(_ context.Context, id string) error {
	delete(m.files, id)
	return nil
}

func TestDesktopGoogleCredentialsComeFirst(t *testing.T) {
	prev := loadWebCreds
	loadWebCreds = func() oauthCreds { return oauthCreds{ID: "web-id", Secret: "web-secret"} }
	t.Cleanup(func() { loadWebCreds = prev })

	syncer := NewSyncer(NewStore(t.TempDir()))
	st := syncer.Status()
	if !st.Configured || strings.Contains(st.Message, "biblematedesktop.json") {
		t.Fatalf("web config should still sign in: %+v", st)
	}
	syncer.UseCredentials("desktop-id", "desktop-secret")
	if got := syncer.Status(); !got.Configured || strings.Contains(got.Message, "biblemateweb.config") {
		t.Fatalf("desktop settings should configure sign-in: %+v", got)
	}
	loadWebCreds = func() oauthCreds { return oauthCreds{} }
	syncer.UseCredentials("", "")
	st = syncer.Status()
	if st.Configured || !strings.Contains(st.Message, "biblematedesktop.json") {
		t.Fatalf("missing credentials should name the desktop settings file: %+v", st)
	}
	if got := resolveOAuthCreds(oauthCreds{ID: " desk ", Secret: " secret "}, oauthCreds{ID: "web", Secret: "web"}); got.ID != "desk" || got.Secret != "secret" {
		t.Fatalf("desktop pair should win: %+v", got)
	}
}

func TestGoogleSignInUsesTheWebRedirect(t *testing.T) {
	if got, err := signInRedirect(""); err != nil || got != defaultGoogleRedirect {
		t.Fatalf("default redirect = %q %v", got, err)
	}
	if _, err := signInRedirect("https://web.biblemate.ai/auth"); err == nil {
		t.Fatal("a public redirect cannot receive the desktop sign-in")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	redirect := fmt.Sprintf("http://127.0.0.1:%d/auth", port)

	prev := loadWebCreds
	loadWebCreds = func() oauthCreds { return oauthCreds{} }
	t.Cleanup(func() { loadWebCreds = prev })
	syncer := NewSyncer(NewStore(t.TempDir()))
	syncer.UseCredentials("desktop-id", "desktop-secret")
	syncer.UseRedirect(redirect)
	authURL, err := syncer.BeginLogin()
	t.Cleanup(func() {
		if syncer.server != nil {
			_ = syncer.server.Close()
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(authURL, url.QueryEscape(redirect)) || strings.Contains(authURL, "/callback") {
		t.Fatalf("sign-in address = %s", authURL)
	}
}

func TestSignInReleasesThePort(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	redirect := fmt.Sprintf("http://127.0.0.1:%d/auth", port)

	prev := loadWebCreds
	loadWebCreds = func() oauthCreds { return oauthCreds{} }
	t.Cleanup(func() { loadWebCreds = prev })
	syncer := NewSyncer(NewStore(t.TempDir()))
	syncer.UseCredentials("desktop-id", "desktop-secret")
	syncer.UseRedirect(redirect)

	if _, err := syncer.BeginLogin(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := syncer.FinishLogin(ctx); err == nil || err.Error() != signInGaveUp {
		t.Fatalf("giving up: %v", err)
	}
	if !portIsFree(t, port) {
		t.Fatal("giving up left the sign-in port in use")
	}

	if _, err := syncer.BeginLogin(); err != nil {
		t.Fatal(err)
	}
	resp, err := http.Get(redirect)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if err := syncer.FinishLogin(context.Background()); err == nil || err.Error() != signInNoCode {
		t.Fatalf("missing code: %v", err)
	}
	if !portIsFree(t, port) {
		t.Fatal("a sign-in without a code left the port in use")
	}
}

func portIsFree(t *testing.T, port int) bool {
	t.Helper()
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return false
	}
	ln.Close()
	return true
}

func TestSyncDownloadsAWebNoteAndUploadsALocalOne(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	if err := store.SaveNote(43, 3, 16, "from desktop"); err != nil {
		t.Fatal(err)
	}
	drive := &memDrive{files: map[string]remoteFile{
		"web": {ID: "web", Name: "1_1_1.json", Content: `{"verse_id":"1_1_1","content":"from web"}`, Modified: time.Now()},
	}}
	syncer := NewSyncer(store)
	report := syncer.syncWith(context.Background(), drive)
	if report.Error != "" {
		t.Fatal(report.Error)
	}
	if report.Uploaded != 1 || report.Downloaded != 1 {
		t.Fatalf("report: %+v", report)
	}
	if got := store.GetNote(1, 1, 1); got != "from web" {
		t.Fatalf("web note: %q", got)
	}
	if _, ok := drive.files["id-43_3_16.json"]; !ok {
		t.Fatalf("desktop note was not uploaded: %#v", drive.files)
	}
	again := syncer.syncWith(context.Background(), drive)
	if again.Uploaded != 0 || again.Downloaded != 0 || again.Error != "" {
		t.Fatalf("second sync should be quiet: %+v", again)
	}
	if _, err := os.Stat(filepath.Join(dir, ".drive-sync.json")); err != nil {
		t.Fatal(err)
	}
}

func TestSyncTopicNotesAndNotepad(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	if err := store.SaveNotepad("global pad"); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveTopicNote("faith", "# Faith\nHebrews 11"); err != nil {
		t.Fatal(err)
	}
	// Simulate an external agent writing a verse note directly on disk.
	if err := os.WriteFile(filepath.Join(dir, "1_1_1.md"), []byte("agent verse note"), 0644); err != nil {
		t.Fatal(err)
	}
	drive := &memDrive{files: map[string]remoteFile{
		"rem-grace": {ID: "rem-grace", Name: "topic_grace.json", Content: `{"topic":"grace","content":"from drive"}`, Modified: time.Now()},
	}}
	syncer := NewSyncer(store)
	report := syncer.syncWith(context.Background(), drive)
	if report.Error != "" {
		t.Fatal(report.Error)
	}
	if report.Uploaded != 3 || report.Downloaded != 1 {
		t.Fatalf("unexpected report: %+v", report)
	}
	if got := store.GetTopicNote("grace"); got != "from drive" {
		t.Fatalf("expected downloaded topic grace, got %q", got)
	}
	if _, ok := drive.files["id-topic_notepad.json"]; !ok {
		t.Fatalf("notepad not uploaded: %#v", drive.files)
	}
	if _, ok := drive.files["id-topic_faith.json"]; !ok {
		t.Fatalf("topic faith not uploaded: %#v", drive.files)
	}
	idx := drive.files["id-bible_index.json"].Content
	if strings.Contains(idx, "notepad") || strings.Contains(idx, "faith") || !strings.Contains(idx, "1_1_1") {
		t.Fatalf("bible_index.json should contain only verse notes, got %s", idx)
	}
}
