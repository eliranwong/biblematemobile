package mobileapp

import (
	"context"
	"encoding/base64"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// EventHandler receives backend events (ai:chunk, notes-sync, library-progress, deeplink, etc.)
type EventHandler func(name string, args ...any)

type eventBus struct {
	mu       sync.RWMutex
	handlers map[int]EventHandler
	nextID   int
}

func newEventBus() *eventBus {
	return &eventBus{handlers: map[int]EventHandler{}}
}

func (b *eventBus) subscribe(fn EventHandler) func() {
	b.mu.Lock()
	id := b.nextID
	b.nextID++
	b.handlers[id] = fn
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		delete(b.handlers, id)
		b.mu.Unlock()
	}
}

func (b *eventBus) emit(name string, args ...any) {
	b.mu.RLock()
	list := make([]EventHandler, 0, len(b.handlers))
	for _, fn := range b.handlers {
		list = append(list, fn)
	}
	b.mu.RUnlock()
	for _, fn := range list {
		fn(name, args...)
	}
}

func (a *App) SubscribeEvents(fn EventHandler) func() {
	if a.events == nil {
		a.events = newEventBus()
	}
	return a.events.subscribe(fn)
}

func (a *App) emit(name string, args ...any) {
	if a.events != nil {
		a.events.emit(name, args...)
	}
}

func (a *App) exportsDir() string {
	dir := filepath.Join(a.cfg.UserDir, "exports")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

func (a *App) uniqueExportPath(filename string) string {
	base := filepath.Base(strings.TrimSpace(filename))
	if base == "" || base == "." || base == ".." {
		base = "export.bin"
	}
	return filepath.Join(a.exportsDir(), base)
}

func (a *App) notifyExport(path string) {
	if path == "" {
		return
	}
	ext := strings.ToLower(filepath.Ext(path))
	mt := mime.TypeByExtension(ext)
	if mt == "" {
		mt = "application/octet-stream"
	}
	a.emit("mobile:export", map[string]any{
		"path":        path,
		"filename":    filepath.Base(path),
		"mimeType":    mt,
		"downloadUrl": "/exports/" + filepath.Base(path),
	})
}

func (a *App) StartupWithBaseDir(ctx context.Context, baseDir string) {
	a.baseDirOverride = strings.TrimSpace(baseDir)
	a.startup(ctx)
}

func (a *App) Shutdown(ctx context.Context) {
	a.shutdown(ctx)
}

// ImportNotesArchiveBytes imports notes from a base64-encoded .zip, .json, or .md file selected on mobile.
func (a *App) ImportNotesArchiveBytes(filename, base64Data string) (int, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(base64Data))
	if err != nil {
		return 0, err
	}
	n, err := a.notes.ImportFile(filepath.Base(filename), raw)
	if err == nil && n > 0 {
		a.onNotesDiskChange()
	}
	return n, err
}

func (a *App) SetMediaBaseURL(url string) {
	a.mediaBaseURL = strings.TrimRight(strings.TrimSpace(url), "/")
}

func (a *App) rewriteMediaURLs(html string) string {
	if a.mediaBaseURL == "" || html == "" {
		return html
	}
	for _, prefix := range []string{
		"/dbimage/",
		"/bookmedia/",
		"/bhs5_audio/",
		"/ognt_audio/",
		"/lxx_audio/",
		"/lxx_a_audio/",
		"/timelines/",
		"/audio/",
		"/podcast/",
	} {
		html = strings.ReplaceAll(html, `src="`+prefix, `src="`+a.mediaBaseURL+prefix)
		html = strings.ReplaceAll(html, `src='`+prefix, `src='`+a.mediaBaseURL+prefix)
	}
	return html
}

func (a *App) CheckAppUpdate() map[string]any {
	return map[string]any{
		"available": false,
		"state":     "current",
	}
}

func (a *App) ApplyAppUpdate() string {
	return ""
}
