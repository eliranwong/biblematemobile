package notes

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const driveScope = "https://www.googleapis.com/auth/drive.appdata"

// SyncStatus tells the notes screen whether Google Drive can be used.
type SyncStatus struct {
	Configured bool   `json:"configured"`
	Connected  bool   `json:"connected"`
	Message    string `json:"message"`
	LastSync   string `json:"last_sync"`
	Conflicts  int    `json:"conflicts"`
}

// SyncReport is one pass over the local notes and the Drive copies.
type SyncReport struct {
	Uploaded   int    `json:"uploaded"`
	Downloaded int    `json:"downloaded"`
	Removed    int    `json:"removed"`
	Conflicts  int    `json:"conflicts"`
	Error      string `json:"error"`
}

type remoteFile struct {
	ID       string
	Name     string
	Modified time.Time
	Content  string
}

type driveAPI interface {
	List(ctx context.Context) ([]remoteFile, error)
	Get(ctx context.Context, id string) (string, error)
	Put(ctx context.Context, id, name, body string) (string, error)
	Delete(ctx context.Context, id string) error
}

type syncState struct {
	Files    map[string]string `json:"files"`
	LastSync time.Time         `json:"last_sync"`
}

type oauthCreds struct {
	ID     string
	Secret string
}

const (
	credsHint    = "Add google_client_id and google_client_secret in ~/biblemate/biblematedesktop.json."
	credsMissing = "Google sign-in is not configured in ~/biblemate/biblematedesktop.json"
	// The web app's OAuth client is a Web client. Google accepts only the
	// redirect addresses listed for it, which the setup guide sets to this one.
	defaultGoogleRedirect = "http://127.0.0.1:33355/auth"
	redirectBusy          = "Google sign-in listens on http://127.0.0.1:33355/auth. Stop biblemateweb, or anything else using port 33355, and try again."
	redirectRejected      = "Google sign-in only accepts a loopback address such as http://127.0.0.1:33355/auth."
	signInNoCode          = "Google did not return a sign-in code."
	signInGaveUp          = "Google sign-in was not finished, so port 33355 is free again."
)

type oauthToken struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	Expiry       time.Time `json:"expiry"`
}

// Syncer keeps the verse notes in the same Google Drive app folder the web app uses.
type Syncer struct {
	store    *Store
	client   *http.Client
	mu       sync.Mutex
	desktop  oauthCreds
	creds    oauthCreds
	fixedURI string
	token    *oauthToken
	state    syncState
	redirect string
	login    chan string
	server   *http.Server
	listener net.Listener
}

func NewSyncer(store *Store) *Syncer {
	s := &Syncer{
		store:  store,
		client: &http.Client{Timeout: 30 * time.Second},
		state:  syncState{Files: map[string]string{}},
	}
	s.loadToken()
	s.loadState()
	return s
}

// UseCredentials stores the Google client from the desktop settings file.
// An empty pair leaves sign-in to biblemateweb.config.
func (s *Syncer) UseCredentials(id, secret string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.desktop = oauthCreds{ID: strings.TrimSpace(id), Secret: strings.TrimSpace(secret)}
}

// UseRedirect stores a loopback address already listed on the Google client.
// An empty value uses http://127.0.0.1:33355/auth.
func (s *Syncer) UseRedirect(raw string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fixedURI = strings.TrimSpace(raw)
}

func signInRedirect(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return defaultGoogleRedirect, nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.Hostname() == "" || u.Port() == "" || u.Path == "" || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("%s", redirectRejected)
	}
	host := strings.ToLower(u.Hostname())
	if host != "127.0.0.1" && host != "localhost" {
		return "", fmt.Errorf("%s", redirectRejected)
	}
	return u.Scheme + "://" + u.Host + u.Path, nil
}

func (s *Syncer) refreshCredsLocked() {
	s.creds = resolveOAuthCreds(s.desktop, loadWebCreds())
}

func resolveOAuthCreds(desktop, web oauthCreds) oauthCreds {
	desktop.ID = strings.TrimSpace(desktop.ID)
	desktop.Secret = strings.TrimSpace(desktop.Secret)
	if desktop.ID != "" && desktop.Secret != "" {
		return desktop
	}
	web.ID = strings.TrimSpace(web.ID)
	web.Secret = strings.TrimSpace(web.Secret)
	return web
}

func (s *Syncer) Status() SyncStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshCredsLocked()
	st := SyncStatus{
		Configured: s.creds.ID != "" && s.creds.Secret != "",
		Connected:  s.token != nil && s.token.RefreshToken != "",
		Conflicts:  s.countConflicts(),
	}
	if !st.Configured {
		st.Message = credsHint
	} else if !st.Connected {
		st.Message = "Sign in once. Notes stay on this computer and copy to your Google Drive when you are online."
	} else if s.state.LastSync.IsZero() {
		st.Message = "Signed in. Notes will sync with Google Drive."
	} else {
		st.Message = "Last sync " + s.state.LastSync.Local().Format("Jan 2 15:04")
		st.LastSync = s.state.LastSync.Format(time.RFC3339)
	}
	return st
}

func (s *Syncer) Connected() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshCredsLocked()
	return s.token != nil && s.token.RefreshToken != "" && s.creds.ID != ""
}

// BeginLogin opens a local page for Google to return to and gives back the sign-in address.
func (s *Syncer) BeginLogin() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshCredsLocked()
	if s.creds.ID == "" || s.creds.Secret == "" {
		return "", fmt.Errorf("%s", credsMissing)
	}
	if s.listener != nil {
		_ = s.listener.Close()
		s.listener = nil
	}
	if s.server != nil {
		_ = s.server.Close()
		s.server = nil
	}
	redirect, err := signInRedirect(s.fixedURI)
	if err != nil {
		return "", err
	}
	u, err := url.Parse(redirect)
	if err != nil {
		return "", err
	}
	ln, err := net.Listen("tcp", u.Host)
	if err != nil {
		if redirect == defaultGoogleRedirect {
			return "", fmt.Errorf("%s", redirectBusy)
		}
		return "", fmt.Errorf("Google sign-in listens on %s. That address is already in use.", redirect)
	}
	s.redirect = redirect
	s.login = make(chan string, 1)
	mux := http.NewServeMux()
	mux.HandleFunc(u.Path, s.onCallback)
	s.server = &http.Server{Handler: mux}
	s.listener = ln
	go s.server.Serve(ln)
	state := randomState()
	q := url.Values{}
	q.Set("client_id", s.creds.ID)
	q.Set("redirect_uri", s.redirect)
	q.Set("response_type", "code")
	q.Set("scope", driveScope)
	q.Set("access_type", "offline")
	q.Set("prompt", "consent")
	q.Set("state", state)
	return "https://accounts.google.com/o/oauth2/v2/auth?" + q.Encode(), nil
}

func (s *Syncer) onCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		select {
		case s.login <- "":
		default:
		}
		http.Error(w, signInNoCode, http.StatusBadRequest)
		return
	}
	select {
	case s.login <- code:
	default:
	}
	_, _ = io.WriteString(w, "BibleMate is signed in. You can close this window.")
}

// closeLoginServer stops the page that receives Google's return, so port 33355
// is free for biblemateweb again. Shutdown lets that page finish its reply.
func (s *Syncer) closeLoginServer() {
	s.mu.Lock()
	ln := s.listener
	srv := s.server
	s.listener = nil
	s.server = nil
	s.mu.Unlock()
	if ln != nil {
		_ = ln.Close()
	}
	if srv == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

// FinishLogin waits for the browser to return and stores the refresh token.
func (s *Syncer) FinishLogin(ctx context.Context) error {
	s.mu.Lock()
	ch := s.login
	redirect := s.redirect
	creds := s.creds
	s.mu.Unlock()
	if ch == nil {
		return fmt.Errorf("sign-in has not started")
	}
	var code string
	select {
	case <-ctx.Done():
		s.closeLoginServer()
		return fmt.Errorf("%s", signInGaveUp)
	case code = <-ch:
	}
	s.closeLoginServer()
	if code == "" {
		return fmt.Errorf("%s", signInNoCode)
	}
	tok, err := exchangeCode(ctx, s.client, creds, redirect, code)
	if err != nil {
		return err
	}
	s.mu.Lock()
	if tok.RefreshToken == "" && s.token != nil {
		tok.RefreshToken = s.token.RefreshToken
	}
	s.token = tok
	s.mu.Unlock()
	return s.saveToken()
}

// Sync copies notes to and from Drive. Local files stay readable when the network is down.
func (s *Syncer) Sync(ctx context.Context) SyncReport {
	if !s.Connected() {
		st := s.Status()
		return SyncReport{Error: st.Message}
	}
	api, err := newGoogleDrive(ctx, s)
	if err != nil {
		return SyncReport{Error: err.Error()}
	}
	return s.syncWith(ctx, api)
}

func (s *Syncer) syncWith(ctx context.Context, api driveAPI) SyncReport {
	local := s.store.Snapshot()
	remote, err := api.List(ctx)
	if err != nil {
		return SyncReport{Error: err.Error()}
	}
	s.mu.Lock()
	state := s.state
	if state.Files == nil {
		state.Files = map[string]string{}
	}
	s.mu.Unlock()

	byName := map[string]remoteFile{}
	var indexFile remoteFile
	var haveIndex bool
	for _, f := range remote {
		if f.Name == "bible_index.json" {
			indexFile = f
			haveIndex = true
			continue
		}
		if id, ok := remoteNoteID(f.Name); ok {
			byName[id] = f
		}
	}
	ids := map[string]bool{}
	for id := range local {
		ids[id] = true
	}
	for id := range byName {
		ids[id] = true
	}
	for id := range state.Files {
		ids[id] = true
	}

	report := SyncReport{}
	next := map[string]string{}
	index := map[string]bool{}
	for id := range ids {
		loc, haveLocal := local[id]
		rem, haveRemote := byName[id]
		var body string
		if haveRemote {
			body, err = api.Get(ctx, rem.ID)
			if err != nil {
				report.Error = err.Error()
				return report
			}
			body = noteContent(body)
		}
		act := decide(noteSide{present: haveLocal, content: loc.Content, when: loc.Mod}, noteSide{present: haveRemote, content: body, when: rem.Modified}, state.Files[id])
		if act.conflict != "" {
			if err := s.store.SaveConflict(id, act.conflict); err != nil {
				report.Error = err.Error()
				return report
			}
			report.Conflicts++
		}
		if act.writeSet {
			if err := s.store.PutNote(id, act.write); err != nil {
				report.Error = err.Error()
				return report
			}
			if act.write == "" {
				report.Removed++
			} else {
				report.Downloaded++
			}
		}
		if act.deleteRemote && haveRemote {
			if err := api.Delete(ctx, rem.ID); err != nil {
				report.Error = err.Error()
				return report
			}
			report.Removed++
			haveRemote = false
		}
		if act.upload {
			var payload []byte
			if slug, ok := parseTopicID(id); ok {
				payload, _ = json.Marshal(map[string]string{"topic": slug, "content": act.content})
			} else {
				payload, _ = json.Marshal(map[string]string{"verse_id": id, "content": act.content})
			}
			fileID := ""
			if haveRemote {
				fileID = rem.ID
			}
			if _, err := api.Put(ctx, fileID, remoteNoteName(id), string(payload)); err != nil {
				report.Error = err.Error()
				return report
			}
			report.Uploaded++
		}
		if act.hash != "" {
			next[id] = act.hash
			if _, _, _, ok := parseNoteID(id); ok {
				index[id] = true
			}
		}
	}
	indexBody, _ := json.Marshal(index)
	indexID := ""
	if haveIndex {
		indexID = indexFile.ID
	}
	if _, err := api.Put(ctx, indexID, "bible_index.json", string(indexBody)); err != nil {
		report.Error = err.Error()
		return report
	}
	s.mu.Lock()
	s.state.Files = next
	s.state.LastSync = time.Now().UTC()
	s.mu.Unlock()
	_ = s.saveState()
	return report
}

func remoteNoteID(fileName string) (string, bool) {
	if !strings.HasSuffix(fileName, ".json") {
		return "", false
	}
	base := strings.TrimSuffix(fileName, ".json")
	if _, _, _, ok := parseNoteID(base); ok {
		return base, true
	}
	if strings.HasPrefix(base, "topic_") {
		slug := strings.TrimPrefix(base, "topic_")
		if slug == "notepad" {
			return "notepad", true
		}
		if norm, err := normalizeTopicSlug(slug); err == nil && norm != "notepad" {
			return "topic:" + norm, true
		}
	}
	return "", false
}

func remoteNoteName(id string) string {
	if slug, ok := parseTopicID(id); ok {
		return "topic_" + slug + ".json"
	}
	return id + ".json"
}

type noteSide struct {
	present bool
	content string
	when    time.Time
}

type action struct {
	write        string
	writeSet     bool
	upload       bool
	content      string
	deleteRemote bool
	conflict     string
	hash         string
}

// decide picks one copy when the note on this computer and the note on Drive differ.
// A change on only one side wins. When both changed, the later one becomes the note
// people read, and the other is kept as a conflict.
func decide(local, remote noteSide, last string) action {
	localHash := ""
	if local.present {
		localHash = contentHash(local.content)
	}
	remoteHash := ""
	if remote.present {
		remoteHash = contentHash(remote.content)
	}
	if localHash == remoteHash {
		return action{hash: localHash}
	}
	localChanged := localHash != last
	remoteChanged := remoteHash != last
	if remoteChanged && !localChanged {
		if !remote.present {
			return action{writeSet: true}
		}
		return action{write: remote.content, writeSet: true, hash: remoteHash}
	}
	if localChanged && !remoteChanged {
		if !local.present {
			return action{deleteRemote: true}
		}
		return action{upload: true, content: local.content, hash: localHash}
	}
	if !local.present && remote.present {
		return action{conflict: remote.content, deleteRemote: true}
	}
	if local.present && !remote.present {
		return action{upload: true, content: local.content, hash: localHash}
	}
	localWins := !local.when.Before(remote.when)
	if localWins {
		return action{upload: true, content: local.content, hash: localHash, conflict: remote.content}
	}
	return action{write: remote.content, writeSet: true, hash: remoteHash, conflict: local.content}
}

func contentHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func noteContent(raw string) string {
	var obj map[string]string
	if json.Unmarshal([]byte(raw), &obj) == nil {
		if content, ok := obj["content"]; ok {
			return content
		}
	}
	return raw
}

func (s *Syncer) countConflicts() int {
	entries, err := os.ReadDir(filepath.Join(s.store.NotesDir, "conflicts"))
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() {
			n++
		}
	}
	return n
}

func (s *Syncer) tokenPath() string {
	return filepath.Join(s.store.NotesDir, ".drive-token.json")
}

func (s *Syncer) statePath() string {
	return filepath.Join(s.store.NotesDir, ".drive-sync.json")
}

func (s *Syncer) loadToken() {
	raw, err := os.ReadFile(s.tokenPath())
	if err != nil {
		return
	}
	var tok oauthToken
	if json.Unmarshal(raw, &tok) == nil && tok.RefreshToken != "" {
		s.token = &tok
	}
}

func (s *Syncer) saveToken() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := json.MarshalIndent(s.token, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.tokenPath(), raw, 0600)
}

func (s *Syncer) loadState() {
	raw, err := os.ReadFile(s.statePath())
	if err != nil {
		return
	}
	var st syncState
	if json.Unmarshal(raw, &st) == nil && st.Files != nil {
		s.state = st
	}
}

func (s *Syncer) saveState() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.statePath(), raw, 0600)
}

var (
	clientIDRe     = regexp.MustCompile(`(?m)^config\.google_client_id="(.*)"\s*$`)
	clientSecretRe = regexp.MustCompile(`(?m)^config\.google_client_secret="(.*)"\s*$`)
)

var loadWebCreds = readWebCreds

func readWebCreds() oauthCreds {
	home, err := os.UserHomeDir()
	if err != nil {
		return oauthCreds{}
	}
	raw, err := os.ReadFile(filepath.Join(home, "biblemate", "biblemateweb.config"))
	if err != nil {
		return oauthCreds{}
	}
	id := firstMatch(clientIDRe, string(raw))
	secret := firstMatch(clientSecretRe, string(raw))
	return oauthCreds{ID: id, Secret: secret}
}

func firstMatch(re *regexp.Regexp, text string) string {
	m := re.FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	return m[1]
}

func randomState() string {
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func exchangeCode(ctx context.Context, client *http.Client, creds oauthCreds, redirect, code string) (*oauthToken, error) {
	form := url.Values{}
	form.Set("code", code)
	form.Set("client_id", creds.ID)
	form.Set("client_secret", creds.Secret)
	form.Set("redirect_uri", redirect)
	form.Set("grant_type", "authorization_code")
	return postToken(ctx, client, form)
}

func refreshToken(ctx context.Context, client *http.Client, creds oauthCreds, refresh string) (*oauthToken, error) {
	form := url.Values{}
	form.Set("refresh_token", refresh)
	form.Set("client_id", creds.ID)
	form.Set("client_secret", creds.Secret)
	form.Set("grant_type", "refresh_token")
	tok, err := postToken(ctx, client, form)
	if err != nil {
		return nil, err
	}
	if tok.RefreshToken == "" {
		tok.RefreshToken = refresh
	}
	return tok, nil
}

func postToken(ctx context.Context, client *http.Client, form url.Values) (*oauthToken, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode >= 300 {
		return nil, fmt.Errorf("Google sign-in failed: %s", strings.TrimSpace(string(raw)))
	}
	var payload struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	if payload.AccessToken == "" {
		return nil, fmt.Errorf("Google did not return an access token")
	}
	exp := time.Now().Add(time.Duration(payload.ExpiresIn) * time.Second)
	if payload.ExpiresIn == 0 {
		exp = time.Now().Add(30 * time.Minute)
	}
	return &oauthToken{AccessToken: payload.AccessToken, RefreshToken: payload.RefreshToken, Expiry: exp}, nil
}
