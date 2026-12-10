package mobilecore

import (
	"os"
	"path/filepath"
	"sync"

	mobileapp "BibleMateMobile"
)

var (
	mu     sync.Mutex
	server *mobileapp.Server
)

// StartServer starts the embedded BibleMate Go HTTP + WebSocket engine on 127.0.0.1
// using baseDir (e.g. /storage/emulated/0/Documents/biblemate on Android or
// app Documents/biblemate on iOS) and returns the base URL (e.g. http://127.0.0.1:54321).
func StartServer(baseDir string) (string, error) {
	mu.Lock()
	defer mu.Unlock()
	if server != nil {
		return server.BaseURL, nil
	}
	// Android/iOS sandboxes do not set TMPDIR, causing os.TempDir() to fall back
	// to /tmp or /data/local/tmp which are not writable by Play Store apps.
	if baseDir != "" {
		tmpDir := filepath.Join(baseDir, ".tmp")
		if err := os.MkdirAll(tmpDir, 0o755); err == nil {
			_ = os.Setenv("TMPDIR", tmpDir)
		}
	}
	srv, err := mobileapp.StartServer(baseDir, "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	server = srv
	return srv.BaseURL, nil
}

// StopServer cleanly shuts down the embedded Go server and closes SQLite pools.
func StopServer() {
	mu.Lock()
	defer mu.Unlock()
	if server != nil {
		server.Stop()
		server = nil
	}
}

// AcceptDeepLink forwards an incoming biblemate:// URL from Android/iOS into the running engine.
func AcceptDeepLink(rawURL string) {
	mu.Lock()
	s := server
	mu.Unlock()
	if s != nil && s.App != nil {
		s.App.AcceptDeepLink(rawURL)
	}
}
