package mobileapp

import (
	"encoding/base64"
	"fmt"
	"html"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	goruntime "runtime"
	"sort"
	"strings"

	"BibleMateMobile/internal/parser"

)

// WorkspaceNode is one file or folder in the agent study tree.
type WorkspaceNode struct {
	ID       string          `json:"id"`
	Label    string          `json:"label"`
	Dir      bool            `json:"dir,omitempty"`
	Children []WorkspaceNode `json:"children,omitempty"`
}

// WorkspaceDoc is a file opened from that tree or from a link in an Agents reply.
// Path is relative to ~/biblemate when the file lives there.
type WorkspaceDoc struct {
	Kind  string `json:"kind"`
	Name  string `json:"name"`
	Text  string `json:"text"`
	Image string `json:"image"`
	Path  string `json:"path"`
}

func (a *App) ListWorkspaceFiles() []WorkspaceNode {
	nodes := listWorkspaceTree(a.cfg.UserDir)
	if nodes == nil {
		return []WorkspaceNode{}
	}
	return nodes
}

func (a *App) ReadWorkspaceFile(rel string) (WorkspaceDoc, error) {
	doc, err := readWorkspaceDoc(a.cfg.UserDir, rel)
	if err != nil {
		return WorkspaceDoc{}, err
	}
	doc.Path = filepath.ToSlash(rel)
	return doc, nil
}

// ReadAgentFileLink opens a path from an Agents reply in the same reader as the file tree.
// A relative path starts at ~/biblemate. An absolute path or a file URL names the file itself.
func (a *App) ReadAgentFileLink(href string) (WorkspaceDoc, error) {
	return readAgentFileLink(a.cfg.UserDir, href)
}

// AgentLink is what a pink link in an Agents reply should open.
type AgentLink struct {
	Kind     string `json:"kind"`
	Book     int    `json:"book"`
	Chapter  int    `json:"chapter"`
	Verse    int    `json:"verse"`
	URL      string `json:"url"`
	FileKind string `json:"file_kind"`
	Name     string `json:"name"`
	Text     string `json:"text"`
	Image    string `json:"image"`
	Path     string `json:"path"`
}

// ResolveAgentLink opens a scripture link in the Bible and a file link in the study reader.
func (a *App) ResolveAgentLink(href, label string) (AgentLink, error) {
	return resolveAgentLink(a.cfg.UserDir, href, label, a.cfg.GetSettings().UiLanguage)
}

func isNotesWorkspacePath(rel string) bool {
	clean := strings.TrimPrefix(strings.ReplaceAll(strings.TrimSpace(rel), "\\", "/"), "./")
	return clean == "notes" || strings.HasPrefix(clean, "notes/")
}

func (a *App) SaveWorkspaceFile(rel, content string) error {
	err := saveWorkspaceMarkdown(a.cfg.UserDir, rel, content)
	if err == nil && isNotesWorkspacePath(rel) {
		a.onNotesDiskChange()
	}
	return err
}

func (a *App) DeleteWorkspaceFile(rel string) error {
	err := deleteWorkspaceFile(a.cfg.UserDir, rel)
	if err == nil && isNotesWorkspacePath(rel) {
		a.onNotesDiskChange()
	}
	return err
}

func (a *App) RenameWorkspaceFile(oldRel, newRel string) (string, error) {
	next, err := renameWorkspaceFile(a.cfg.UserDir, oldRel, newRel)
	if err == nil && (isNotesWorkspacePath(oldRel) || isNotesWorkspacePath(next)) {
		a.onNotesDiskChange()
	}
	return next, err
}

func (a *App) RevealWorkspaceFile(rel string) error {
	full, err := workspaceFile(a.cfg.UserDir, rel)
	if err != nil {
		return err
	}
	if _, err := os.Stat(full); err != nil {
		return err
	}
	return revealInFileManager(full)
}

func (a *App) ExportWorkspaceFile(rel string) (string, error) {
	full, err := workspaceFile(a.cfg.UserDir, rel)
	if err != nil {
		home, _ := os.UserHomeDir()
		gotRel, gotFull, rerr := resolveAgentFile(a.cfg.UserDir, rel, home)
		if rerr != nil {
			return "", err
		}
		if gotRel != "" {
			full, err = workspaceFile(a.cfg.UserDir, gotRel)
			if err != nil {
				return "", err
			}
		} else {
			full = gotFull
		}
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return "", err
	}
	path := a.uniqueExportPath(filepath.Base(full))
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	a.notifyExport(path)
	return path, nil
}

func listWorkspaceTree(root string) []WorkspaceNode {
	var nodes []WorkspaceNode
	for _, folder := range []string{"biblemate", "bibles", "images", "export", "docs", "notes"} {
		full := filepath.Join(root, folder)
		info, err := os.Stat(full)
		if err != nil || !info.IsDir() {
			continue
		}
		if node, ok := workspaceNode(root, folder); ok {
			nodes = append(nodes, node)
		}
	}
	return nodes
}

func workspaceNode(root, rel string) (WorkspaceNode, bool) {
	full := filepath.Join(root, filepath.FromSlash(rel))
	info, err := os.Stat(full)
	if err != nil {
		return WorkspaceNode{}, false
	}
	name := filepath.Base(rel)
	if info.IsDir() {
		entries, err := os.ReadDir(full)
		if err != nil {
			return WorkspaceNode{}, false
		}
		var children []WorkspaceNode
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			childRel := filepath.ToSlash(filepath.Join(rel, entry.Name()))
			if child, ok := workspaceNode(root, childRel); ok {
				children = append(children, child)
			}
		}
		sortWorkspaceNodes(children, strings.HasPrefix(rel, "biblemate"))
		return WorkspaceNode{ID: filepath.ToSlash(rel), Label: name, Dir: true, Children: children}, true
	}
	if !workspaceFileVisible(rel) {
		return WorkspaceNode{}, false
	}
	return WorkspaceNode{ID: filepath.ToSlash(rel), Label: name}, true
}

func workspaceFileVisible(rel string) bool {
	rel = filepath.ToSlash(rel)
	base := strings.ToLower(filepath.Base(rel))
	top := rel
	if i := strings.IndexByte(rel, '/'); i >= 0 {
		top = rel[:i]
	}
	switch top {
	case "images":
		return strings.HasSuffix(base, ".png") || strings.HasSuffix(base, ".jpg") || strings.HasSuffix(base, ".jpeg") || strings.HasSuffix(base, ".md")
	case "export":
		return strings.HasSuffix(base, ".md") || strings.HasSuffix(base, ".docx")
	case "docs", "biblemate", "bibles", "notes":
		return strings.HasSuffix(base, ".md")
	default:
		return false
	}
}

func sortWorkspaceNodes(nodes []WorkspaceNode, reverse bool) {
	sort.SliceStable(nodes, func(i, j int) bool {
		if reverse {
			return nodes[i].Label > nodes[j].Label
		}
		return nodes[i].Label < nodes[j].Label
	})
}

func readWorkspaceDoc(root, rel string) (WorkspaceDoc, error) {
	full, err := workspaceFile(root, rel)
	if err != nil {
		return WorkspaceDoc{}, err
	}
	info, err := os.Stat(full)
	if err != nil || info.IsDir() {
		return WorkspaceDoc{}, fmt.Errorf("file not found")
	}
	if info.Size() > 12<<20 {
		return WorkspaceDoc{}, fmt.Errorf("file is too large to open here")
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return WorkspaceDoc{}, err
	}
	return docFromFile(full, data)
}

func docFromFile(full string, data []byte) (WorkspaceDoc, error) {
	name := filepath.Base(full)
	lower := strings.ToLower(name)
	doc := WorkspaceDoc{Name: name}
	switch {
	case strings.HasSuffix(lower, ".md"):
		doc.Kind = "md"
		doc.Text = string(data)
	case strings.HasSuffix(lower, ".png") || strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg"):
		mime := "image/jpeg"
		if strings.HasSuffix(lower, ".png") {
			mime = "image/png"
		}
		doc.Kind = "image"
		doc.Image = "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
	case strings.HasSuffix(lower, ".docx"):
		doc.Kind = "docx"
	default:
		return WorkspaceDoc{}, fmt.Errorf("this file cannot be opened here")
	}
	return doc, nil
}

var agentBibleSchemeRe = regexp.MustCompile(`(?i)bible://([1-3]?[A-Za-z]+)\.(\d+)\.(\d+)`)

func resolveAgentLink(root, href, label, lang string) (AgentLink, error) {
	for _, candidate := range agentLinkCandidates(href, label) {
		if looksLikeAgentFile(candidate) {
			continue
		}
		if b, c, v, ok := parseAgentVerse(candidate, lang); ok {
			return AgentLink{Kind: "bible", Book: b, Chapter: c, Verse: v}, nil
		}
	}
	raw := strings.TrimSpace(href)
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(raw, "//") {
		if strings.HasPrefix(raw, "//") {
			raw = "https:" + raw
		}
		return AgentLink{Kind: "url", URL: raw}, nil
	}
	for _, candidate := range []string{href, label} {
		if strings.TrimSpace(candidate) == "" || !looksLikeAgentFile(candidate) {
			continue
		}
		doc, err := readAgentFileLink(root, candidate)
		if err != nil {
			return AgentLink{}, err
		}
		return AgentLink{
			Kind: "file", FileKind: doc.Kind, Name: doc.Name, Text: doc.Text, Image: doc.Image, Path: doc.Path,
		}, nil
	}
	return AgentLink{}, fmt.Errorf("file not found")
}

func agentLinkCandidates(href, label string) []string {
	var out []string
	add := func(s string) {
		s = strings.TrimSpace(html.UnescapeString(s))
		s = strings.Trim(s, " \t\r\n\"'`()[]{}<>")
		if s == "" || s == "#" {
			return
		}
		out = append(out, s)
	}
	add(label)
	add(href)
	if decoded, err := url.PathUnescape(href); err == nil {
		add(decoded)
	}
	if u, err := url.Parse(strings.TrimSpace(href)); err == nil && u.Host != "" {
		if q := u.Query().Get("search"); q != "" {
			add(q)
		}
		if q := u.Query().Get("passage"); q != "" {
			add(q)
		}
		add(strings.ReplaceAll(strings.Trim(u.Path, "/"), "/", " "))
	}
	if m := agentBibleSchemeRe.FindStringSubmatch(href + " " + label); len(m) == 4 {
		add(m[1] + " " + m[2] + ":" + m[3])
	}
	return out
}

func parseAgentVerse(text, lang string) (book, chapter, verse int, ok bool) {
	text = strings.TrimSpace(text)
	if text == "" || len(text) > 240 {
		return 0, 0, 0, false
	}
	langs := []string{lang, "eng"}
	if lang == "" || lang == "eng" {
		langs = []string{"eng"}
	}
	for _, name := range langs {
		refs := parser.NewVerseParser(name).ExtractAllReferences(text, false)
		if len(refs) == 0 || refs[0].Book <= 0 || refs[0].Chapter <= 0 {
			continue
		}
		verse = refs[0].Verse
		if verse <= 0 {
			verse = 1
		}
		return refs[0].Book, refs[0].Chapter, verse, true
	}
	return 0, 0, 0, false
}

func looksLikeAgentFile(s string) bool {
	lower := strings.ToLower(strings.TrimSpace(s))
	if lower == "" {
		return false
	}
	if strings.Contains(lower, "://") && !strings.HasPrefix(lower, "file:") {
		return false
	}
	for _, ext := range []string{".md", ".markdown", ".png", ".jpg", ".jpeg", ".docx"} {
		if strings.HasSuffix(lower, ext) || strings.Contains(lower, ext+"?") || strings.Contains(lower, ext+"#") {
			return true
		}
	}
	return false
}

func readAgentFileLink(root, href string) (WorkspaceDoc, error) {
	home, _ := os.UserHomeDir()
	rel, full, err := resolveAgentFile(root, href, home)
	if err != nil {
		return WorkspaceDoc{}, err
	}
	if rel != "" {
		doc, err := readWorkspaceDoc(root, rel)
		if err != nil {
			return WorkspaceDoc{}, err
		}
		doc.Path = rel
		return doc, nil
	}
	info, err := os.Stat(full)
	if err != nil || info.IsDir() {
		return WorkspaceDoc{}, fmt.Errorf("file not found")
	}
	if info.Size() > 12<<20 {
		return WorkspaceDoc{}, fmt.Errorf("file is too large to open here")
	}
	if !agentFileKind(full) {
		return WorkspaceDoc{}, fmt.Errorf("this file cannot be opened here")
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return WorkspaceDoc{}, err
	}
	doc, err := docFromFile(full, data)
	if err != nil {
		return WorkspaceDoc{}, err
	}
	doc.Path = full
	return doc, nil
}

func agentFileKind(path string) bool {
	lower := strings.ToLower(path)
	return strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".png") || strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg") || strings.HasSuffix(lower, ".docx")
}

// resolveAgentFile turns a reply link into a workspace-relative path, or an absolute file.
// rel is set when the file is inside root. full is always the file to read.
func resolveAgentFile(root, href, home string) (rel, full string, err error) {
	href = strings.TrimSpace(html.UnescapeString(href))
	href = strings.Trim(href, `"'`)
	href = strings.ReplaceAll(href, "\\", "/")
	lower := strings.ToLower(href)
	if href == "" || strings.HasPrefix(href, "#") || strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(href, "//") {
		return "", "", fmt.Errorf("file not found")
	}
	if strings.HasPrefix(lower, "file:") {
		u, perr := url.Parse(href)
		if perr != nil || u.Path == "" {
			return "", "", fmt.Errorf("file not found")
		}
		href = u.Path
	} else if i := strings.IndexAny(href, "?#"); i >= 0 {
		href = href[:i]
	}
	if decoded, derr := url.PathUnescape(href); derr == nil {
		href = decoded
	}
	href = strings.TrimSpace(href)
	if href == "~" || strings.HasPrefix(href, "~/") {
		if home == "" {
			return "", "", fmt.Errorf("file not found")
		}
		if href == "~" {
			href = home
		} else {
			href = filepath.Join(home, href[2:])
		}
	}
	root = filepath.Clean(root)
	if filepath.IsAbs(href) {
		full = filepath.Clean(href)
		if rel, ok := pathInside(root, full); ok {
			return rel, full, nil
		}
		return "", full, nil
	}
	rel = strings.TrimPrefix(filepath.ToSlash(filepath.Clean(href)), "/")
	rel = strings.TrimPrefix(rel, "./")
	if rel == "" || rel == "." || rel == ".." || strings.HasPrefix(rel, "../") || strings.Contains(rel, "/../") {
		return "", "", fmt.Errorf("file not found")
	}
	full = filepath.Join(root, filepath.FromSlash(rel))
	rel, ok := pathInside(root, full)
	if !ok {
		return "", "", fmt.Errorf("file not found")
	}
	return rel, full, nil
}

func pathInside(root, full string) (string, bool) {
	root = filepath.Clean(root)
	full = filepath.Clean(full)
	if full == root {
		return "", false
	}
	sep := string(os.PathSeparator)
	if !strings.HasPrefix(full, root+sep) {
		return "", false
	}
	return filepath.ToSlash(strings.TrimPrefix(full, root+sep)), true
}

func saveWorkspaceMarkdown(root, rel, content string) error {
	if !workspaceEditable(rel) {
		return fmt.Errorf("this file cannot be edited")
	}
	full, err := workspaceFile(root, rel)
	if err != nil {
		return err
	}
	if !strings.HasSuffix(strings.ToLower(full), ".md") {
		return fmt.Errorf("only a markdown file can be edited")
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, []byte(content), 0o644)
}

func workspaceEditable(rel string) bool {
	rel = filepath.ToSlash(strings.TrimSpace(rel))
	if rel == "" || strings.Contains(rel, "..") {
		return false
	}
	base := strings.ToLower(filepath.Base(rel))
	if base == "readme.md" {
		return false
	}
	lower := strings.ToLower(rel)
	if lower == "docs" || strings.HasPrefix(lower, "docs/") {
		return false
	}
	if lower == "images/timelines" || strings.HasPrefix(lower, "images/timelines/") {
		return false
	}
	protected := map[string]bool{
		"biblemate": true, "bibles": true, "export": true, "export/md": true, "export/docx": true,
		"images": true, "notes": true,
	}
	if protected[lower] {
		return false
	}
	for _, root := range []string{"biblemate/", "bibles/", "export/", "images/", "notes/"} {
		if strings.HasPrefix(lower, root) && strings.HasSuffix(lower, ".md") {
			return true
		}
	}
	return false
}

func workspaceFile(root, rel string) (string, error) {
	rel = filepath.ToSlash(strings.TrimSpace(rel))
	rel = strings.TrimPrefix(rel, "/")
	if rel == "" || strings.Contains(rel, "..") || !workspaceFileVisible(rel) {
		return "", fmt.Errorf("file not found")
	}
	full := filepath.Join(root, filepath.FromSlash(rel))
	cleanRoot := filepath.Clean(root)
	cleanFull := filepath.Clean(full)
	if cleanFull != cleanRoot && !strings.HasPrefix(cleanFull, cleanRoot+string(os.PathSeparator)) {
		return "", fmt.Errorf("file not found")
	}
	return cleanFull, nil
}

func workspaceFileManageable(rel string) bool {
	rel = filepath.ToSlash(strings.TrimSpace(rel))
	if rel == "" || strings.Contains(rel, "..") {
		return false
	}
	base := strings.ToLower(filepath.Base(rel))
	if base == "readme.md" {
		return false
	}
	lower := strings.ToLower(rel)
	if lower == "docs" || strings.HasPrefix(lower, "docs/") {
		return false
	}
	if lower == "images/timelines" || strings.HasPrefix(lower, "images/timelines/") {
		return false
	}
	for _, root := range []string{"biblemate/", "bibles/", "export/", "images/", "notes/"} {
		if strings.HasPrefix(lower, root) && len(lower) > len(root) {
			return true
		}
	}
	return false
}

func deleteWorkspaceFile(root, rel string) error {
	if !workspaceFileManageable(rel) {
		return fmt.Errorf("this file cannot be deleted")
	}
	full, err := workspaceFile(root, rel)
	if err != nil {
		return err
	}
	info, err := os.Stat(full)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("folders cannot be deleted here")
	}
	return os.Remove(full)
}

func renameWorkspaceFile(root, oldRel, newRel string) (string, error) {
	if !workspaceFileManageable(oldRel) {
		return "", fmt.Errorf("this file cannot be renamed")
	}
	oldFull, err := workspaceFile(root, oldRel)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(oldFull)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", fmt.Errorf("folders cannot be renamed here")
	}
	cleanNew := filepath.ToSlash(strings.TrimSpace(newRel))
	cleanNew = strings.TrimPrefix(cleanNew, "/")
	if !strings.Contains(cleanNew, "/") {
		dir := filepath.ToSlash(filepath.Dir(filepath.ToSlash(strings.TrimSpace(oldRel))))
		if dir != "." && dir != "" {
			cleanNew = dir + "/" + cleanNew
		}
	}
	if !workspaceFileManageable(cleanNew) {
		return "", fmt.Errorf("invalid destination path")
	}
	newFull, err := workspaceFile(root, cleanNew)
	if err != nil {
		return "", err
	}
	if oldFull == newFull {
		return cleanNew, nil
	}
	if _, err := os.Stat(newFull); err == nil {
		return "", fmt.Errorf("a file with that name already exists")
	}
	if err := os.MkdirAll(filepath.Dir(newFull), 0o755); err != nil {
		return "", err
	}
	if err := os.Rename(oldFull, newFull); err != nil {
		return "", err
	}
	return cleanNew, nil
}

func revealInFileManager(full string) error {
	clean := filepath.Clean(full)
	switch goruntime.GOOS {
	case "darwin":
		return exec.Command("open", "-R", clean).Start()
	case "windows":
		return exec.Command("explorer", "/select,"+clean).Start()
	default:
		return exec.Command("xdg-open", filepath.Dir(clean)).Start()
	}
}
