package notes

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"BibleMateMobile/internal/parser"
)

var noteIDRe = regexp.MustCompile(`^(\d+)_(\d+)_(\d+)$`)

type Store struct {
	mu       sync.RWMutex
	NotesDir string
	Index    map[string]bool
}

func NewStore(notesDir string) *Store {
	_ = os.MkdirAll(notesDir, 0755)
	s := &Store{
		NotesDir: notesDir,
		Index:    map[string]bool{},
	}
	s.RebuildIndex()
	return s
}

func (s *Store) noteKey(b, c, v int) string {
	return fmt.Sprintf("%d_%d_%d", b, c, v)
}

func (s *Store) notePath(b, c, v int) string {
	return filepath.Join(s.NotesDir, fmt.Sprintf("%d_%d_%d.md", b, c, v))
}

func (s *Store) RebuildIndex() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rebuildLocked()
}

func (s *Store) rebuildLocked() {
	s.Index = map[string]bool{}
	entries, err := os.ReadDir(s.NotesDir)
	if err != nil {
		return
	}
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() && strings.HasSuffix(name, ".md") && name != "notepad.md" {
			key := strings.TrimSuffix(name, ".md")
			if len(strings.Split(key, "_")) == 3 {
				s.Index[key] = true
			}
		}
	}
}

func (s *Store) GetChapterNotesVerses(b, c int) []string {
	s.RebuildIndex()
	s.mu.RLock()
	defer s.mu.RUnlock()
	prefix := fmt.Sprintf("%d_%d_", b, c)
	var out []string
	for k := range s.Index {
		if strings.HasPrefix(k, prefix) {
			out = append(out, strings.TrimPrefix(k, prefix))
		}
	}
	return out
}

func (s *Store) HasBookNote(b int) bool {
	s.RebuildIndex()
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Index[fmt.Sprintf("%d_0_0", b)]
}

func (s *Store) GetNote(b, c, v int) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	raw, err := os.ReadFile(s.notePath(b, c, v))
	if err != nil {
		// Fallback to legacy .json note if present
		jsonPath := filepath.Join(s.NotesDir, fmt.Sprintf("%d_%d_%d.json", b, c, v))
		if jraw, jerr := os.ReadFile(jsonPath); jerr == nil {
			var obj map[string]string
			if json.Unmarshal(jraw, &obj) == nil {
				return obj["content"]
			}
		}
		return ""
	}
	return string(raw)
}

func (s *Store) SaveNote(b, c, v int, content string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := s.noteKey(b, c, v)
	p := s.notePath(b, c, v)
	if strings.TrimSpace(content) == "" {
		delete(s.Index, key)
		_ = os.Remove(p)
		return nil
	}
	s.Index[key] = true
	return os.WriteFile(p, []byte(content), 0644)
}

func (s *Store) GetNotepad() string {
	return s.GetTopicNote("notepad")
}

func (s *Store) SaveNotepad(content string) error {
	return s.SaveTopicNote("notepad", content)
}

// TopicNote describes either notepad.md or a file inside ~/biblemate/notes/topics/.
type TopicNote struct {
	Name    string `json:"name"`
	Title   string `json:"title"`
	RelPath string `json:"rel_path"`
	Snippet string `json:"snippet"`
}

func (s *Store) TopicsDir() string {
	return filepath.Join(s.NotesDir, "topics")
}

func normalizeTopicSlug(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	name = strings.TrimPrefix(name, "topic:")
	name = strings.ReplaceAll(name, "\\", "/")
	name = strings.TrimPrefix(name, "notes/topics/")
	name = strings.TrimPrefix(name, "topics/")
	name = strings.TrimSuffix(name, ".md")
	name = strings.TrimSuffix(name, ".MD")
	name = strings.TrimSpace(name)
	if name == "" || strings.EqualFold(name, "notepad") {
		return "notepad", nil
	}
	if strings.Contains(name, "/") || strings.Contains(name, "..") || strings.HasPrefix(name, ".") {
		return "", fmt.Errorf("invalid topic note name")
	}
	for _, r := range name {
		if r < 32 || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|' {
			return "", fmt.Errorf("invalid topic note name")
		}
	}
	return name, nil
}

func (s *Store) topicPathLocked(slug string) string {
	if slug == "notepad" {
		return filepath.Join(s.NotesDir, "notepad.md")
	}
	return filepath.Join(s.TopicsDir(), slug+".md")
}

func topicSnippet(raw []byte) string {
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return ""
	}
	s := strings.Join(fields, " ")
	runes := []rune(s)
	if len(runes) > 90 {
		return string(runes[:90]) + "…"
	}
	return s
}

// ListTopicNotes returns notepad.md followed by every .md file in ~/biblemate/notes/topics/.
func (s *Store) ListTopicNotes() []TopicNote {
	s.mu.RLock()
	defer s.mu.RUnlock()
	notepadRaw, _ := os.ReadFile(s.topicPathLocked("notepad"))
	out := []TopicNote{{
		Name:    "notepad",
		Title:   "Notepad",
		RelPath: "notepad.md",
		Snippet: topicSnippet(notepadRaw),
	}}
	entries, err := os.ReadDir(s.TopicsDir())
	if err != nil {
		return out
	}
	var topics []TopicNote
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(name), ".md") || strings.HasPrefix(name, ".") {
			continue
		}
		slug := name[:len(name)-3]
		if _, err := normalizeTopicSlug(slug); err != nil || slug == "notepad" {
			continue
		}
		raw, _ := os.ReadFile(filepath.Join(s.TopicsDir(), name))
		topics = append(topics, TopicNote{
			Name:    slug,
			Title:   slug,
			RelPath: "topics/" + name,
			Snippet: topicSnippet(raw),
		})
	}
	sort.Slice(topics, func(i, j int) bool {
		return strings.ToLower(topics[i].Title) < strings.ToLower(topics[j].Title)
	})
	return append(out, topics...)
}

func (s *Store) GetTopicNote(name string) string {
	slug, err := normalizeTopicSlug(name)
	if err != nil {
		return ""
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	raw, err := os.ReadFile(s.topicPathLocked(slug))
	if err != nil {
		return ""
	}
	return string(raw)
}

func (s *Store) SaveTopicNote(name, content string) error {
	slug, err := normalizeTopicSlug(name)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if slug != "notepad" {
		if err := os.MkdirAll(s.TopicsDir(), 0755); err != nil {
			return err
		}
	}
	return os.WriteFile(s.topicPathLocked(slug), []byte(content), 0644)
}

func (s *Store) DeleteTopicNote(name string) error {
	slug, err := normalizeTopicSlug(name)
	if err != nil {
		return err
	}
	if slug == "notepad" {
		return s.SaveTopicNote("notepad", "")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	err = os.Remove(s.topicPathLocked(slug))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func parseTopicID(id string) (string, bool) {
	if id == "notepad" {
		return "notepad", true
	}
	if strings.HasPrefix(id, "topic:") {
		slug, err := normalizeTopicSlug(strings.TrimPrefix(id, "topic:"))
		if err == nil && slug != "notepad" {
			return slug, true
		}
	}
	return "", false
}

func parseNoteID(id string) (int, int, int, bool) {
	m := noteIDRe.FindStringSubmatch(id)
	if m == nil {
		return 0, 0, 0, false
	}
	b, _ := strconv.Atoi(m[1])
	c, _ := strconv.Atoi(m[2])
	v, _ := strconv.Atoi(m[3])
	if b < 1 || b > 132 || c < 0 || v < 0 {
		return 0, 0, 0, false
	}
	return b, c, v, true
}

// LocalNote is one verse note as stored on this computer.
type LocalNote struct {
	ID      string
	Content string
	Mod     time.Time
}

// Snapshot reads every verse note, notepad.md, and topic notes from disk.
func (s *Store) Snapshot() map[string]LocalNote {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rebuildLocked()
	out := map[string]LocalNote{}
	addFile := func(id, path string) {
		raw, err := os.ReadFile(path)
		if err != nil || strings.TrimSpace(string(raw)) == "" {
			return
		}
		info, _ := os.Stat(path)
		mod := time.Time{}
		if info != nil {
			mod = info.ModTime()
		}
		out[id] = LocalNote{ID: id, Content: string(raw), Mod: mod}
	}
	for key := range s.Index {
		b, c, v, ok := parseNoteID(key)
		if !ok {
			continue
		}
		addFile(key, s.notePath(b, c, v))
	}
	addFile("notepad", s.topicPathLocked("notepad"))
	if entries, err := os.ReadDir(s.TopicsDir()); err == nil {
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(strings.ToLower(name), ".md") || strings.HasPrefix(name, ".") {
				continue
			}
			slug := name[:len(name)-3]
			if _, err := normalizeTopicSlug(slug); err != nil || slug == "notepad" {
				continue
			}
			addFile("topic:"+slug, filepath.Join(s.TopicsDir(), name))
		}
	}
	return out
}

// PutNote writes a verse or topic note from a sync. An empty body removes it.
func (s *Store) PutNote(id, content string) error {
	if slug, ok := parseTopicID(id); ok {
		s.mu.Lock()
		defer s.mu.Unlock()
		p := s.topicPathLocked(slug)
		if strings.TrimSpace(content) == "" {
			err := os.Remove(p)
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if slug != "notepad" {
			if err := os.MkdirAll(s.TopicsDir(), 0755); err != nil {
				return err
			}
		}
		return os.WriteFile(p, []byte(content), 0644)
	}
	b, c, v, ok := parseNoteID(id)
	if !ok {
		return fmt.Errorf("not a verse note: %s", id)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(content) == "" {
		delete(s.Index, s.noteKey(b, c, v))
		_ = os.Remove(s.notePath(b, c, v))
		return nil
	}
	s.writeNoteLocked(b, c, v, content)
	return nil
}

// SaveConflict keeps a copy that was not chosen, so a sync does not throw it away.
func (s *Store) SaveConflict(id, content string) error {
	if strings.TrimSpace(content) == "" {
		return nil
	}
	dir := filepath.Join(s.NotesDir, "conflicts")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	safeID := strings.NewReplacer(":", "_", "/", "_", "\\", "_").Replace(id)
	name := fmt.Sprintf("%s-%s.md", safeID, time.Now().UTC().Format("20060102-150405"))
	return os.WriteFile(filepath.Join(dir, name), []byte(content), 0644)
}

func (s *Store) writeNoteLocked(b, c, v int, content string) {
	key := s.noteKey(b, c, v)
	if strings.TrimSpace(content) == "" {
		return
	}
	if os.WriteFile(s.notePath(b, c, v), []byte(content), 0644) == nil {
		s.Index[key] = true
	}
}

// WriteBackup packs every saved note. Markdown is the desktop copy. JSON matches the web export, with verse_id and content.
func (s *Store) WriteBackup(w io.Writer) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	zw := zip.NewWriter(w)
	n := 0
	entries, err := os.ReadDir(s.NotesDir)
	if err != nil {
		_ = zw.Close()
		return 0, err
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || strings.Contains(name, "..") {
			continue
		}
		id := strings.TrimSuffix(name, ".md")
		keep := name == "notepad.md" || (strings.HasSuffix(name, ".md") && noteIDRe.MatchString(id))
		if !keep {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(s.NotesDir, name))
		if err != nil {
			continue
		}
		f, err := zw.Create(name)
		if err != nil {
			_ = zw.Close()
			return n, err
		}
		if _, err := f.Write(raw); err != nil {
			_ = zw.Close()
			return n, err
		}
		n++
		if name == "notepad.md" {
			continue
		}
		payload, _ := json.Marshal(map[string]string{"verse_id": id, "content": string(raw)})
		jf, err := zw.Create(id + ".json")
		if err != nil {
			_ = zw.Close()
			return n, err
		}
		_, _ = jf.Write(payload)
	}
	if topicEntries, err := os.ReadDir(s.TopicsDir()); err == nil {
		for _, e := range topicEntries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(strings.ToLower(name), ".md") || strings.HasPrefix(name, ".") {
				continue
			}
			slug := name[:len(name)-3]
			if _, err := normalizeTopicSlug(slug); err != nil || slug == "notepad" {
				continue
			}
			raw, err := os.ReadFile(filepath.Join(s.TopicsDir(), name))
			if err != nil {
				continue
			}
			f, err := zw.Create("topics/" + name)
			if err != nil {
				_ = zw.Close()
				return n, err
			}
			if _, err := f.Write(raw); err != nil {
				_ = zw.Close()
				return n, err
			}
			n++
		}
	}
	return n, zw.Close()
}

// ImportFile reads a desktop markdown note, a web JSON note, or a zip of either.
func (s *Store) ImportFile(filename string, data []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	base := strings.ToLower(filepath.Base(filename))
	var n int
	var err error
	switch {
	case strings.HasSuffix(base, ".zip"):
		n, err = s.importZipLocked(data)
	case strings.HasSuffix(base, ".json"):
		n, err = s.importJSONLocked(filepath.Base(filename), data)
	case strings.HasSuffix(base, ".md"):
		n, err = s.importMDLocked(filepath.Base(filename), data)
	default:
		err = fmt.Errorf("use a .zip, .json, or .md note file")
	}
	s.rebuildLocked()
	return n, err
}

func (s *Store) importZipLocked(data []byte) (int, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return 0, err
	}
	seen := map[string]bool{}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		name := filepath.Base(f.Name)
		if name == "" || name == "bible_index.json" || strings.Contains(f.Name, "..") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		raw, err := io.ReadAll(io.LimitReader(rc, 8<<20))
		rc.Close()
		if err != nil {
			continue
		}
		lower := strings.ToLower(name)
		normZipPath := strings.ReplaceAll(f.Name, "\\", "/")
		var added int
		if strings.HasSuffix(lower, ".json") {
			added, _ = s.importJSONLocked(name, raw)
		} else if strings.HasSuffix(lower, ".md") {
			if strings.HasPrefix(normZipPath, "topics/") {
				if slug, err := normalizeTopicSlug(strings.TrimPrefix(normZipPath, "topics/")); err == nil && slug != "notepad" {
					if os.MkdirAll(s.TopicsDir(), 0755) == nil && os.WriteFile(s.topicPathLocked(slug), raw, 0644) == nil {
						added = 1
					}
				}
			} else {
				added, _ = s.importMDLocked(name, raw)
			}
		}
		if added > 0 {
			seen[strings.TrimSuffix(strings.TrimSuffix(name, ".json"), ".md")] = true
		}
	}
	return len(seen), nil
}

func (s *Store) importJSONLocked(name string, data []byte) (int, error) {
	var obj map[string]string
	if json.Unmarshal(data, &obj) != nil {
		return 0, nil
	}
	id := obj["verse_id"]
	if id == "" {
		id = strings.TrimSuffix(name, filepath.Ext(name))
	}
	b, c, v, ok := parseNoteID(id)
	if !ok {
		return 0, nil
	}
	before := s.Index[s.noteKey(b, c, v)]
	s.writeNoteLocked(b, c, v, obj["content"])
	if s.Index[s.noteKey(b, c, v)] && !before {
		return 1, nil
	}
	if strings.TrimSpace(obj["content"]) != "" {
		return 1, nil
	}
	return 0, nil
}

func (s *Store) importMDLocked(name string, data []byte) (int, error) {
	if name == "notepad.md" {
		if err := os.WriteFile(filepath.Join(s.NotesDir, "notepad.md"), data, 0644); err != nil {
			return 0, err
		}
		return 1, nil
	}
	b, c, v, ok := parseNoteID(strings.TrimSuffix(name, filepath.Ext(name)))
	if !ok {
		return 0, nil
	}
	s.writeNoteLocked(b, c, v, string(data))
	if strings.TrimSpace(string(data)) == "" {
		return 0, nil
	}
	return 1, nil
}

type NoteHit struct {
	Key     string `json:"key"`
	Snippet string `json:"snippet"`
}

func (s *Store) SearchText(query string, limit int) []NoteHit {
	query = strings.TrimSpace(query)
	if parser.QueryTooShort(query) {
		return nil
	}
	if limit <= 0 {
		limit = 40
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	needle := strings.ToLower(query)
	entries, err := os.ReadDir(s.NotesDir)
	if err != nil {
		return nil
	}
	var out []NoteHit
	for _, e := range entries {
		if len(out) >= limit {
			break
		}
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(name), ".md") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(s.NotesDir, name))
		if err != nil {
			continue
		}
		text := string(raw)
		idx := strings.Index(strings.ToLower(text), needle)
		if idx < 0 {
			continue
		}
		key := strings.TrimSuffix(name, ".md")
		if key != "notepad" && !noteIDRe.MatchString(key) {
			continue
		}
		out = append(out, NoteHit{Key: key, Snippet: noteSnippet(text, idx, len(query))})
	}
	if topicEntries, err := os.ReadDir(s.TopicsDir()); err == nil {
		for _, e := range topicEntries {
			if len(out) >= limit {
				break
			}
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(strings.ToLower(name), ".md") || strings.HasPrefix(name, ".") {
				continue
			}
			slug := name[:len(name)-3]
			if _, err := normalizeTopicSlug(slug); err != nil || slug == "notepad" {
				continue
			}
			raw, err := os.ReadFile(filepath.Join(s.TopicsDir(), name))
			if err != nil {
				continue
			}
			text := string(raw)
			idx := strings.Index(strings.ToLower(text), needle)
			if idx < 0 {
				continue
			}
			out = append(out, NoteHit{Key: "topic:" + slug, Snippet: noteSnippet(text, idx, len(query))})
		}
	}
	return out
}

func noteSnippet(text string, idx, width int) string {
	runes := []rune(text)
	bytePos := 0
	startRune := 0
	for i, r := range runes {
		if bytePos >= idx {
			startRune = i
			break
		}
		bytePos += len(string(r))
		startRune = i
	}
	from := startRune - 36
	if from < 0 {
		from = 0
	}
	to := startRune + width + 48
	if to > len(runes) {
		to = len(runes)
	}
	snip := strings.Join(strings.Fields(string(runes[from:to])), " ")
	if from > 0 {
		snip = "…" + snip
	}
	if to < len(runes) {
		snip += "…"
	}
	return snip
}

func (s *Store) ListAllNotes() []string {
	s.RebuildIndex()
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]string, 0, len(s.Index))
	for k := range s.Index {
		out = append(out, k)
	}
	return out
}
