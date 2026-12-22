package mobileapp

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"BibleMateMobile/internal/ai"
	"BibleMateMobile/internal/ai/mcp_tools"
	"BibleMateMobile/internal/api"
	"BibleMateMobile/internal/config"
	"BibleMateMobile/internal/db"
	"BibleMateMobile/internal/deeplink"
	"BibleMateMobile/internal/export"
	"BibleMateMobile/internal/i18n"
	"BibleMateMobile/internal/install"
	"BibleMateMobile/internal/notes"
	"BibleMateMobile/internal/parser"
	"BibleMateMobile/internal/staticdata"
	"BibleMateMobile/internal/tts"

	"github.com/skip2/go-qrcode"
)

// EncodeQR returns a PNG data URL for a passage address a phone can open.
func (a *App) EncodeQR(text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	png, err := qrcode.Encode(text, qrcode.Medium, 256)
	if err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
}

type App struct {
	ctx             context.Context
	cfg             *config.Manager
	apiEngine       *api.Engine
	notes           *notes.Store
	drive           *notes.Syncer
	syncMu          sync.Mutex
	syncTimer       *time.Timer
	aiClient        *ai.Client
	linkMu          sync.Mutex
	pendingLink     *deeplink.Link
	frontendReady   bool
	mediaBaseURL    string
	libraryMu       sync.Mutex
	libraryRun      sync.Mutex
	libraryCancel   context.CancelFunc
	printMu         sync.Mutex
	printSeq        uint64
	printDocs       map[string]string
	events          *eventBus
	baseDirOverride string
	remoteCancelMu  sync.Mutex
	remoteCancel    context.CancelFunc
}

func NewApp() *App {
	return NewAppWithBaseDir("")
}

func NewAppWithBaseDir(baseDir string) *App {
	var cfg *config.Manager
	if strings.TrimSpace(baseDir) != "" {
		cfg = config.NewManagerWithBaseDir(strings.TrimSpace(baseDir))
	} else {
		cfg = config.NewManager()
	}
	app := &App{
		cfg:             cfg,
		apiEngine:       api.NewEngine(cfg),
		notes:           notes.NewStore(cfg.NotesDir),
		aiClient:        ai.NewClient(),
		events:          newEventBus(),
		baseDirOverride: strings.TrimSpace(baseDir),
	}
	app.drive = notes.NewSyncer(app.notes)
	app.useDriveCreds()
	db.SetBibleSearchCacheMax(2)
	db.SetBibleSearchCacheEnabled(cfg.GetSettings().CacheBibleSearch)
	return app
}

func (a *App) useDriveCreds() {
	if a.drive == nil {
		return
	}
	s := a.cfg.GetSettings()
	id := strings.TrimSpace(s.GoogleClientID)
	secret := strings.TrimSpace(s.GoogleClientSecret)
	if id == "" || secret == "" {
		diskID, diskSecret := a.cfg.GoogleCredsFromFile()
		if id == "" {
			id = diskID
		}
		if secret == "" {
			secret = diskSecret
		}
	}
	a.drive.UseCredentials(id, secret)
	redirect := strings.TrimSpace(s.GoogleRedirectURI)
	if redirect == "" {
		redirect = a.cfg.GoogleRedirectFromFile()
	}
	a.drive.UseRedirect(redirect)
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.AcceptDeepLinkArgs(os.Args)
	go a.watchNoteSync()
}

// AcceptDeepLink opens a biblemate:// link in this window.
func (a *App) AcceptDeepLink(raw string) {
	link, ok := deeplink.Parse(raw)
	if !ok {
		return
	}
	a.linkMu.Lock()
	ctx := a.ctx
	ready := a.frontendReady && ctx != nil
	if !ready {
		a.pendingLink = &link
	}
	a.linkMu.Unlock()
	if ctx == nil {
		return
	}
	if ready {
		a.emit("deeplink", link)
	}
}

// AcceptDeepLinkArgs scans process arguments for a BibleMate link.
func (a *App) AcceptDeepLinkArgs(args []string) {
	for _, arg := range args {
		if deeplink.LooksLike(arg) {
			a.AcceptDeepLink(arg)
		}
	}
}

// TakePendingDeepLink returns a link that arrived before the window was ready.
func (a *App) TakePendingDeepLink() *deeplink.Link {
	a.linkMu.Lock()
	defer a.linkMu.Unlock()
	a.frontendReady = true
	link := a.pendingLink
	a.pendingLink = nil
	return link
}

func (a *App) shutdown(ctx context.Context) {
	a.libraryMu.Lock()
	if a.libraryCancel != nil {
		a.libraryCancel()
	}
	a.libraryMu.Unlock()
	a.aiClient.Cancel()
	db.CloseAll()
}

// PrepareLibrary checks ~/biblemate on launch. Missing libraries are
// downloaded and libraries GitHub has replaced are upgraded.
func (a *App) PrepareLibrary() install.Report {
	return a.runLibrary(install.Request{})
}

// ListBibleAudio lists the recordings that can be installed.
func (a *App) ListBibleAudio() []map[string]any {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	s := a.cfg.GetSettings()
	return install.AudioChoicesWithCustom(ctx, a.cfg.DataDir, a.cfg.CustomDir, s.DeveloperDataToken)
}

// VerifyDeveloperDataToken checks whether the provided (or saved) Fine-grained PAT can read accordbible/data_custom.
func (a *App) VerifyDeveloperDataToken(token string) install.CustomAccessResult {
	if token == "" {
		token = a.cfg.GetSettings().DeveloperDataToken
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	return install.VerifyCustomAccess(ctx, token)
}

// ResolveBibleAudioLabel returns the default audio catalog label for a Bible or Podcast.
func (a *App) ResolveBibleAudioLabel(bible string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	s := a.cfg.GetSettings()
	return install.ResolveBibleAudioLabelWithCustom(ctx, a.cfg.DataDir, a.cfg.CustomDir, s.DeveloperDataToken, bible)
}

// EstimateBibleAudio returns download size, required space, and free disk space for an audio package.
func (a *App) EstimateBibleAudio(label string) install.AudioEstimate {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	s := a.cfg.GetSettings()
	return install.EstimateAudioWithCustom(ctx, a.cfg.DataDir, a.cfg.CustomDir, s.DeveloperDataToken, label)
}

// InstallBibleAudio downloads one recording, optionally overwriting existing audio files.
func (a *App) InstallBibleAudio(label string) install.Report {
	s := a.cfg.GetSettings()
	report := a.runLibrary(install.Request{AudioLabel: label, ReplaceAudio: s.ReplaceAudio})
	a.cfg.ScanResources()
	return report
}

// GetBibleAudioSize returns the installed size in bytes for one audio package.
func (a *App) GetBibleAudioSize(label string) int64 {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	s := a.cfg.GetSettings()
	return install.AudioSizeWithCustom(ctx, a.cfg.DataDir, a.cfg.CustomDir, s.DeveloperDataToken, label)
}

// DeleteBibleAudio removes an installed audio package and rescans local resources.
func (a *App) DeleteBibleAudio(label string) map[string]any {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	s := a.cfg.GetSettings()
	freed, err := install.DeleteAudioWithCustom(ctx, a.cfg.DataDir, a.cfg.CustomDir, s.DeveloperDataToken, label)
	a.cfg.ScanResources()
	out := map[string]any{"freedBytes": freed}
	if err != nil {
		out["error"] = err.Error()
	}
	return out
}

func (a *App) runLibrary(req install.Request) install.Report {
	a.libraryMu.Lock()
	if a.libraryCancel != nil {
		a.libraryCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.libraryCancel = cancel
	a.libraryMu.Unlock()
	defer cancel()
	a.libraryRun.Lock()
	defer a.libraryRun.Unlock()

	req.UserDir = a.cfg.UserDir
	req.DataDir = a.cfg.DataDir
	req.CustomDir = a.cfg.CustomDir
	req.CustomToken = a.cfg.GetSettings().DeveloperDataToken
	req.SelectiveMode = true
	req.BeforeReplace = func() { db.CloseAll() }
	req.Progress = func(p install.Progress) {
		a.emit("library-progress", p)
	}
	report := install.Prepare(ctx, req)
	a.cfg.ScanResources()
	return report
}

// ListInstallableModules returns all dynamically discovered Bibles, Commentaries,
// or Books from the public GitHub data repo (and accordbible/data_custom when a
// Developer Data Token is configured) merged with locally installed modules.
func (a *App) ListInstallableModules(category string, refresh bool) []install.ModuleInfo {
	token := strings.TrimSpace(a.cfg.GetSettings().DeveloperDataToken)
	list := install.ListModulesWithCustom(context.Background(), a.cfg.DataDir, a.cfg.CustomDir, token, category, refresh)
	if list == nil {
		return []install.ModuleInfo{}
	}
	return list
}

// InstallDataModule downloads and extracts a single Bible, Commentary, or Book
// module on demand into ~/biblemate/data/ (or ~/biblemate/data_custom/ when custom
// is true or automatically resolved from custom catalog), emitting "module-progress".
func (a *App) InstallDataModule(category, name string, custom bool) (string, error) {
	req := install.Request{
		UserDir:     a.cfg.UserDir,
		DataDir:     a.cfg.DataDir,
		CustomDir:   a.cfg.CustomDir,
		CustomToken: a.cfg.GetSettings().DeveloperDataToken,
		Progress: func(p install.Progress) {
			a.emit("module-progress", p)
		},
	}
	path, err := install.InstallModuleWithCustom(context.Background(), req, category, name, custom)
	if err == nil {
		a.cfg.ScanResources()
	}
	return path, err
}

// DeleteDataModule deletes a locally installed optional Bible, Commentary, or Book
// module (public or custom) to free storage space and rescans resources.
func (a *App) DeleteDataModule(category, name string, custom bool) (int64, error) {
	db.CloseAll()
	freed, err := install.DeleteModuleWithCustom(a.cfg.DataDir, a.cfg.CustomDir, category, name, custom)
	a.cfg.ScanResources()
	return freed, err
}

// --- Settings & Resources ---

func (a *App) GetMediaBaseURL() string {
	return a.mediaBaseURL
}

func (a *App) GetSettings() config.UserSettings {
	return a.cfg.GetSettings()
}

func (a *App) DefaultSettings() config.UserSettings {
	return config.DefaultUserSettings()
}

func (a *App) SaveSettings(s config.UserSettings) error {
	err := a.cfg.SaveSettings(s)
	db.SetBibleSearchCacheEnabled(s.CacheBibleSearch)
	a.cfg.ScanResources()
	a.useDriveCreds()
	return err
}

func (a *App) RescanResources() map[string]any {
	a.cfg.ScanResources()
	return a.GetResources()
}

func (a *App) GetResources() map[string]any {
	custom := a.cfg.IsCustomAuthorized()
	bibles := a.cfg.GetBibleVersionList(custom)
	bibleNames := make(map[string]string, len(bibles))
	for _, b := range bibles {
		bibleNames[b] = a.cfg.GetBibleVersionName(b, custom)
	}
	comms := a.cfg.GetCommentaryList(custom)
	commNames := make(map[string]string, len(comms))
	for _, c := range comms {
		commNames[c] = a.cfg.GetCommentaryName(c, custom)
	}
	bookNames := a.cfg.ReferenceBookNames(custom)

	audioList := make([]string, 0, len(a.cfg.Audio))
	for k := range a.cfg.Audio {
		audioList = append(audioList, k)
	}
	sort.Strings(audioList)

	podcastList := make([]string, 0, len(a.cfg.Podcasts))
	for k := range a.cfg.Podcasts {
		podcastList = append(podcastList, k)
	}
	sort.Strings(podcastList)
	lxxClauses, lxxClausesA := a.cfg.LXXClauseLists()

	return map[string]any{
		"bibles":           bibles,
		"bible_names":      bibleNames,
		"clauses":          a.cfg.GetClauseVersionList(custom),
		"clauses_lxx":      lxxClauses,
		"clauses_lxx_a":    lxxClausesA,
		"commentaries":     comms,
		"commentary_names": commNames,
		"lexicons":         a.cfg.GetLexiconList(custom),
		"books":            bookNames,
		"topics":           config.Topics,
		"dictionaries":     config.Dictionaries,
		"encyclopedias":    config.Encyclopedias,
		"audio":            audioList,
		"podcasts":         podcastList,
		"data_dir":         a.cfg.DataDir,
		"data_available":   len(bibles) > 5,
	}
}

func (a *App) GetTranslations() i18n.TranslationBundle {
	return i18n.Bundle()
}

func (a *App) GetHighlightPalette() map[string]config.HighlightStyle {
	return config.HighlightPalette
}

func (a *App) GetBooksData() parser.BooksData {
	return parser.GetBooksData()
}

// --- Bible Reading & Search ---

func (a *App) GetLXXHebrewPairs(book, chapter, minConf int) []db.LXXPair {
	return db.LXXHebrewPairs(a.cfg.DataDir, book, chapter, minConf)
}

// GetReverseInterlinear returns the original form for each tagged word in a translation chapter.
// AHGB, ARLXX, and ARLXX-a instead return the English gloss. Other original-folder Bibles return nothing.
func (a *App) GetReverseInterlinear(bible string, book, chapter int) []db.RevGloss {
	bible = config.RenameBible(bible)
	custom := a.cfg.IsCustomAuthorized()
	switch bible {
	case "AHGB":
		prefix := "wh"
		if book > 39 {
			prefix = "w"
		}
		return glossOrEmpty(db.ReverseInterlinearGlosses(a.cfg.ResolveDB("morphology.sqlite", custom), book, chapter, prefix, "Translation", ""))
	case "ARLXX":
		return glossOrEmpty(db.ReverseInterlinearGlosses(a.cfg.ResolveDB("morphologyLXX.sqlite", custom), book, chapter, "wl", "RefinedTranslation", "main"))
	case "ARLXX-a":
		return glossOrEmpty(db.ReverseInterlinearGlosses(a.cfg.ResolveDB("morphologyLXX.sqlite", custom), book, chapter, "wl", "RefinedTranslation", "alternate"))
	}
	if !a.reverseInterlinearBible(bible) {
		return []db.RevGloss{}
	}
	words := db.ReverseInterlinearWords(
		a.cfg.ResolveDB("morphology.sqlite", custom),
		a.cfg.ResolveDB("morphologyLXX.sqlite", custom),
		book, chapter,
	)
	if words == nil {
		return []db.RevGloss{}
	}
	return words
}

func glossOrEmpty(words []db.RevGloss) []db.RevGloss {
	if words == nil {
		return []db.RevGloss{}
	}
	return words
}

func (a *App) reverseInterlinearBible(bible string) bool {
	bible = config.RenameBible(bible)
	if config.IsOriginalReader(bible) || config.IsSeptuagintReader(bible) || bible == "BHS5" || bible == "OGNT" {
		return false
	}
	path := a.cfg.GetBiblePath(bible, a.cfg.IsCustomAuthorized())
	if path == "" {
		return false
	}
	original := filepath.Clean(filepath.Join(a.cfg.DataDir, "original"))
	rel, err := filepath.Rel(original, filepath.Clean(path))
	if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return true
}

func (a *App) GetLXXMappedVerse(book, chapter, verse int, fromLXX, alternate bool, minConf int) db.LXXMappedVerse {
	return db.MapLXXVerse(a.cfg.DataDir, book, chapter, verse, fromLXX, alternate, minConf)
}

func (a *App) GetLXXVerseAlign(book, chapter, verse int, fromLXX, alternate bool) []db.LXXAlignRow {
	s := a.cfg.GetSettings()
	custom := a.cfg.IsCustomAuthorized()
	rows := db.LXXVerseAlign(
		a.cfg.DataDir,
		a.cfg.ResolveDB("morphology.sqlite", custom),
		a.cfg.ResolveDB("morphologyLXX.sqlite", custom),
		book, chapter, verse, fromLXX, alternate, s.LxxPairMinConf,
	)
	if rows == nil {
		return []db.LXXAlignRow{}
	}
	return rows
}

// fillChapterTranslations writes the chosen clause or verse translations into
// AHGB-Dis, AHGB-Par, and ARLXX-Par. The chapter on screen and a Word export
// use the same text.
func (a *App) fillChapterTranslations(bible string, b, c int, content string) string {
	s := a.cfg.GetSettings()
	custom := a.cfg.IsCustomAuthorized()
	if bible == "AHGB-Dis" && strings.Contains(content, "<trans></trans>") {
		transMod := s.OdbOtTrans
		if b >= 40 {
			transMod = s.OdbNtTrans
		}
		biblePath := a.cfg.GetBiblePath(transMod, custom)
		if biblePath == "" {
			biblePath = a.cfg.GetBiblePath("NET", custom)
		}
		content = db.WrapDiscourseTranslation(db.InjectOriginalDiscourseVerses(content, biblePath, b, c))
	}
	if bible == "AHGB-Par" && strings.Contains(content, "<trans1></trans1><trans2></trans2>") {
		t1Mod, t2Mod := s.OpbOtTrans1, s.OpbOtTrans2
		if b >= 40 {
			t1Mod, t2Mod = s.OpbNtTrans1, s.OpbNtTrans2
		}
		content = db.InjectOriginalParallelClauses(content, a.cfg.ClausePathOr(t1Mod, "KJV", custom), a.cfg.ClausePathOr(t2Mod, "NET", custom), b, c)
	}
	if (bible == "ARLXX-Par" || bible == "ARLXX-Par-a") && strings.Contains(content, "<trans1></trans1><trans2></trans2>") {
		t1, t2 := s.ArlxxParTrans1, s.ArlxxParTrans2
		if t1 == "" {
			t1 = "ABT-LXX-L"
		}
		if t2 == "" {
			t2 = "ABT-LXX"
		}
		if bible == "ARLXX-Par-a" {
			t1, t2 = s.ArlxxParATrans1, s.ArlxxParATrans2
			if t1 == "" {
				t1 = "ABT-LXX-L-a"
			}
			if t2 == "" {
				t2 = "ABT-LXX-a"
			}
		}
		content = db.InjectLXXParallelClauses(content, a.cfg.GetLXXClausePath(t1), a.cfg.GetLXXClausePath(t2), b, c)
	}
	return content
}

func (a *App) GetBibleChapterHTML(bible string, b, c int) string {
	s := a.cfg.GetSettings()
	custom := a.cfg.IsCustomAuthorized()
	bible = config.RenameBible(bible)
	var dbPath string
	if config.IsOriginalChapter(bible) {
		dbPath = a.cfg.GetOriginalDBPath(bible)
	} else {
		dbPath = a.cfg.GetBiblePath(bible, custom)
		if dbPath == "" && bible != "" {
			if installedPath, err := a.InstallDataModule("bibles", bible, false); err == nil && installedPath != "" {
				dbPath = installedPath
			}
		}
	}
	if dbPath == "" {
		return ""
	}
	content, err := db.GetBibleChapter(dbPath, b, c)
	if err != nil {
		return fmt.Sprintf("Error: %v", err)
	}
	content = parser.OpenBibleSchemeLinks(parser.RevealKetiv(parser.ShowHiddenMarks(parser.KeepWordSpaces(content))))
	if !config.IsOriginalChapter(bible) {
		content = parser.NormalizeChapterBreaks(content)
	}
	content = a.fillChapterTranslations(bible, b, c, content)
	content = parser.AddBibleWordTooltips(content, bible)

	palette := map[string][2]string{}
	for k, v := range config.HighlightPalette {
		palette[k] = [2]string{v.Light, v.Dark}
	}
	content = parser.ApplyVerseHighlightsHTML(content, b, c, s.VerseHighlights, s.DarkMode, palette)
	if s.Notes {
		content = parser.MarkChapterNotesHTML(content, b, c, a.notes.GetChapterNotesVerses(b, c))
	}
	return content
}

func (a *App) lookupDBPath(filename string) string {
	dbPath := filepath.Join(a.cfg.DataDir, "lookup", filename)
	if a.cfg.IsCustomAuthorized() {
		customPath := filepath.Join(a.cfg.CustomDir, "lookup", filename)
		if _, err := os.Stat(customPath); err == nil {
			dbPath = customPath
		}
	}
	return dbPath
}

// LookupEnglishWord resolves an English word, biblical name, or short phrase
// against ~/biblemate/data/lookup/english.sqlite.
func (a *App) LookupEnglishWord(word string) db.WordNetLookupResult {
	dbPath := a.lookupDBPath("english.sqlite")
	res, err := db.LookupEnglishWord(dbPath, word)
	if err != nil {
		return db.WordNetLookupResult{Query: strings.TrimSpace(word), Entries: []db.WordNetEntry{}}
	}
	return res
}

// SpeakEnglish pronounces an English word or phrase offline when running on desktop/preview.
// On native Android/iOS, the frontend uses the native OS TTS Capacitor plugin directly.
func (a *App) SpeakEnglish(text, accent string) tts.SpeakResult {
	if strings.TrimSpace(accent) == "" {
		accent = a.cfg.GetSettings().EnglishAccent
	}
	dirs := []string{}
	if a.cfg.IsCustomAuthorized() && a.cfg.CustomDir != "" {
		dirs = append(dirs, filepath.Join(a.cfg.CustomDir, "tts"))
	}
	if a.cfg.DataDir != "" {
		dirs = append(dirs, filepath.Join(a.cfg.DataDir, "tts"))
	}
	return tts.SpeakEnglish(text, accent, dirs)
}

// LookupChineseWord resolves a Traditional or Simplified Chinese word/character
// against ~/biblemate/data/lookup/chinese.sqlite (MOEDict + CC-CEDICT) and
// biblical names in ~/biblemate/data/lookup/english.sqlite.
func (a *App) LookupChineseWord(word string) db.ChineseLookupResult {
	dbPath := a.lookupDBPath("chinese.sqlite")
	res, err := db.LookupChineseWord(dbPath, word)
	if err != nil {
		res = db.ChineseLookupResult{Query: strings.TrimSpace(word), Moedict: []db.ChineseMoedictEntry{}, Cedict: []db.ChineseCedictEntry{}}
	}
	enPath := a.lookupDBPath("english.sqlite")
	if names := db.LookupBibleNamesByChinese(enPath, word); len(names) > 0 {
		res.BibleNames = names
		res.Missing = false
	}
	return res
}

// SpeakChinese pronounces a Chinese word or phrase offline in Mandarin or Cantonese.
func (a *App) SpeakChinese(text, accent string) tts.SpeakResult {
	if strings.TrimSpace(accent) == "" {
		accent = a.cfg.GetSettings().ChineseAccent
	}
	dirs := []string{}
	if a.cfg.IsCustomAuthorized() && a.cfg.CustomDir != "" {
		dirs = append(dirs, filepath.Join(a.cfg.CustomDir, "tts"))
	}
	if a.cfg.DataDir != "" {
		dirs = append(dirs, filepath.Join(a.cfg.DataDir, "tts"))
	}
	return tts.SpeakChinese(text, accent, dirs)
}

// LookupOriginalWord resolves a Hebrew or Greek word against morphology.sqlite and morphologyLXX.sqlite.
func (a *App) LookupOriginalWord(word string) db.OriginalLookupResult {
	custom := a.cfg.IsCustomAuthorized()
	morphPath := a.cfg.ResolveDB("morphology.sqlite", custom)
	lxxPath := a.cfg.ResolveDB("morphologyLXX.sqlite", custom)
	res, err := db.LookupOriginalWord(morphPath, lxxPath, word)
	if err != nil {
		return db.OriginalLookupResult{Query: strings.TrimSpace(word), Entries: []db.OriginalWordEntry{}}
	}
	return res
}

// WarmOriginalLookup pre-warms the Hebrew/Greek morphology lookup index in the background.
func (a *App) WarmOriginalLookup() {
	custom := a.cfg.IsCustomAuthorized()
	morphPath := a.cfg.ResolveDB("morphology.sqlite", custom)
	lxxPath := a.cfg.ResolveDB("morphologyLXX.sqlite", custom)
	db.WarmOriginalIndex(morphPath, lxxPath)
}

// GetWordStudy builds a comprehensive original-language Word Study report for a Strong's/Lexical ID or Hebrew/Greek word.
func (a *App) GetWordStudy(query string) db.WordStudyReport {
	custom := a.cfg.IsCustomAuthorized()
	morphPath := a.cfg.ResolveDB("morphology.sqlite", custom)
	lxxPath := a.cfg.ResolveDB("morphologyLXX.sqlite", custom)
	mapPath := a.cfg.ResolveDB("mapping_BHSA_LXX.sqlite", custom)
	rep, err := db.GetWordStudy(morphPath, lxxPath, mapPath, query)
	if err != nil {
		return db.WordStudyReport{Query: strings.TrimSpace(query)}
	}
	return rep
}

// SpeakOriginal pronounces a Hebrew ("hebrew") or Greek ("greek") word or phrase offline.
func (a *App) SpeakOriginal(text, lang string) tts.SpeakResult {
	dirs := []string{}
	if a.cfg.IsCustomAuthorized() && a.cfg.CustomDir != "" {
		dirs = append(dirs, filepath.Join(a.cfg.CustomDir, "tts"))
	}
	if a.cfg.DataDir != "" {
		dirs = append(dirs, filepath.Join(a.cfg.DataDir, "tts"))
	}
	return tts.SpeakOriginal(text, lang, dirs)
}

// GetBibleWordNote returns the word card for an LXX or SBL Greek word.
func (a *App) GetBibleWordNote(bible, path string) string {
	bible = strings.TrimSpace(bible)
	path = strings.TrimSpace(path)
	if bible == "" || path == "" {
		return ""
	}
	named := config.RenameBible(bible)
	dbPath := a.cfg.GetBiblePath(named, a.cfg.IsCustomAuthorized())
	note := db.LinkSBLStrong(db.ReadWordNote(dbPath, path))
	if note == "" {
		return ""
	}
	audio := db.WordNoteAudioHTML(a.cfg.DataDir, named, path)
	if audio == "" {
		return note
	}
	return a.rewriteMediaURLs(note + audio)
}

// GetParsingDescription returns the short gloss for a Septuagint parsing code.
func (a *App) GetParsingDescription(bible, code string) string {
	code = strings.TrimSpace(code)
	if code == "" {
		return ""
	}
	custom := a.cfg.IsCustomAuthorized()
	seen := map[string]bool{}
	try := func(name string) string {
		dbPath := a.cfg.GetBiblePath(config.RenameBible(name), custom)
		if dbPath == "" || seen[dbPath] {
			return ""
		}
		seen[dbPath] = true
		return db.ParsingDescription(dbPath, code)
	}
	if desc := try(bible); desc != "" {
		return desc
	}
	for _, alt := range []string{"LXX2i", "LXX1i", "LXX2", "LXX1"} {
		if desc := try(alt); desc != "" {
			return desc
		}
	}
	return ""
}

func (a *App) GetBibleChapterVerses(bible string, b, c int) []db.VerseRow {
	dbPath := a.cfg.GetBiblePath(bible, a.cfg.IsCustomAuthorized())
	if dbPath == "" {
		return nil
	}
	verses, _ := db.GetBibleChapterVerses(dbPath, b, c)
	s := a.cfg.GetSettings()
	noted := map[string]bool{}
	if s.Notes && a.notes != nil {
		for _, verse := range a.notes.GetChapterNotesVerses(b, c) {
			noted[verse] = true
		}
	}
	for i := range verses {
		text := parser.PresentVerseHTML(verses[i].Text, bible)
		if noted[fmt.Sprint(verses[i].Verse)] {
			text += fmt.Sprintf(` <ref class="bm-note-mark" onclick="note(%d,%d,%d)">📝</ref>`, b, c, verses[i].Verse)
		}
		verses[i].Text = text
	}
	return verses
}

func (a *App) GetBibleBookList(bible string) []int {
	dbPath := a.cfg.GetBiblePath(bible, a.cfg.IsCustomAuthorized())
	books, _ := db.GetBibleBookList(dbPath)
	return books
}

func (a *App) GetBibleChapterList(bible string, b int) []int {
	dbPath := a.cfg.GetBiblePath(bible, a.cfg.IsCustomAuthorized())
	chaps, _ := db.GetBibleChapterList(dbPath, b)
	return chaps
}

func (a *App) GetStudyArticle(bible string, book int) string {
	return db.FetchStudyArticle(a.cfg.GetBiblePath(bible, a.cfg.IsCustomAuthorized()), book)
}

func (a *App) HasStudyArticle(bible string, book int) bool {
	return db.HasStudyArticle(a.cfg.GetBiblePath(bible, a.cfg.IsCustomAuthorized()), book)
}

func (a *App) GetBibleVerseList(bible string, b, c int) []int {
	dbPath := a.cfg.GetBiblePath(bible, a.cfg.IsCustomAuthorized())
	verses, _ := db.GetBibleVerseList(dbPath, b, c)
	return verses
}

// VerseCompareRow is one translation in a verse comparison. HTML is plain for the
// first row and a word diff against that row for the rest.
type VerseCompareRow struct {
	Bible   string `json:"bible"`
	Text    string `json:"text"`
	HTML    string `json:"html"`
	Chapter int    `json:"chapter"`
	Verse   int    `json:"verse"`
}

func (a *App) CompareVerse(bibles []string, b, c, v int) []VerseCompareRow {
	seen := map[string]bool{}
	var rows []VerseCompareRow
	var base string
	custom := a.cfg.IsCustomAuthorized()
	s := a.cfg.GetSettings()
	sourceLXX := len(bibles) > 0 && db.LXXBible(bibles[0])
	for _, bible := range bibles {
		if bible == "" || seen[bible] || len(rows) >= 6 {
			continue
		}
		seen[bible] = true
		path := a.cfg.GetBiblePath(bible, custom)
		if path == "" {
			continue
		}
		cc, cv := c, v
		if b >= 1 && b <= 39 && db.LXXBible(bible) != sourceLXX {
			lxxName := bible
			if sourceLXX {
				lxxName = bibles[0]
			}
			mapped := db.MapLXXVerse(a.cfg.DataDir, b, c, v, sourceLXX, db.LXXAlternate(lxxName), s.LxxPairMinConf)
			if mapped.Chapter > 0 {
				cc, cv = mapped.Chapter, mapped.Verse
			}
		}
		text := db.GetBibleVersePlain(path, b, cc, cv)
		if text == "" {
			continue
		}
		row := VerseCompareRow{Bible: bible, Text: text, Chapter: cc, Verse: cv}
		if base == "" {
			base = text
			row.HTML = parser.WordDiffHTML(text, text)
		} else {
			row.HTML = parser.WordDiffHTML(base, text)
		}
		rows = append(rows, row)
	}
	if rows == nil {
		rows = []VerseCompareRow{}
	}
	return rows
}

func (a *App) GetMorphologyBreakdown(query string, books []int, chapter int, bible string) []db.MorphCount {
	morphFile := "morphology.sqlite"
	source := ""
	if strings.HasPrefix(strings.TrimSpace(query), "L") {
		morphFile = "morphologyLXX.sqlite"
		source = "main"
		if db.LXXAlternate(bible) {
			source = "alternate"
		}
	}
	morphDB := a.cfg.ResolveDB(morphFile, a.cfg.IsCustomAuthorized())
	return db.MorphologyBreakdownIn(morphDB, query, books, chapter, source)
}

func (a *App) SearchBible(query string, bibles []string, bookFilter []int, mode int, caseSensitive bool) db.BibleSearchResponse {
	return a.searchBible(query, bibles, bookFilter, mode, caseSensitive, a.cfg.GetSettings().VersesLimit)
}

// SearchBibleAll returns every match, for an export that ignores the verse display limit.
func (a *App) SearchBibleAll(query string, bibles []string, bookFilter []int, mode int, caseSensitive bool) db.BibleSearchResponse {
	return a.searchBible(query, bibles, bookFilter, mode, caseSensitive, -1)
}

func (a *App) searchBible(query string, bibles []string, bookFilter []int, mode int, caseSensitive bool, limit int) db.BibleSearchResponse {
	s := a.cfg.GetSettings()
	custom := a.cfg.IsCustomAuthorized()
	var paths []string
	for _, b := range bibles {
		if p := a.cfg.GetBiblePath(b, custom); p != "" {
			paths = append(paths, p)
		}
	}
	if len(paths) == 0 {
		if p := a.cfg.GetBiblePath(s.PrimaryBible, custom); p != "" {
			paths = append(paths, p)
		}
	}
	if db.IsMorphologyQuery(query) {
		morphFile := "morphology.sqlite"
		source := ""
		if strings.HasPrefix(strings.TrimSpace(query), "L") {
			morphFile = "morphologyLXX.sqlite"
			source = db.LXXMorphSource(bibles)
		}
		morphDB := a.cfg.ResolveDB(morphFile, custom)
		refs, _ := db.MorphologyRefsIn(morphDB, query, bookFilter, 0, 0, source)
		resp := db.LoadIndexedVerses(paths, refs, s.UiLanguage, limit)
		db.AttachMorphologyHits(&resp, morphDB, query, source)
		return resp
	}
	if refs, ok, _ := db.IndexEntryRefs(filepath.Join(a.cfg.DataDir, "data", "biblePeople.data"), filepath.Join(a.cfg.DataDir, "indexes2.sqlite"), query, s.UiLanguage, 0); ok {
		return db.LoadIndexedVerses(paths, refs, s.UiLanguage, limit)
	}
	return db.SearchBibleContent(query, paths, bookFilter, mode, s.TopSimilarVerses, caseSensitive, limit, s.UiLanguage, true, a.lookupDBPath("english.sqlite"), nil)
}

// --- Tooltips ---

func (a *App) GetTooltipData(word string) *db.TooltipData {
	s := a.cfg.GetSettings()
	custom := a.cfg.IsCustomAuthorized()
	hebPath := a.cfg.GetLexiconPath(s.HebrewLexicon, custom)
	grkPath := a.cfg.GetLexiconPath(s.GreekLexicon, custom)
	morphDB := a.cfg.ResolveDB("morphology.sqlite", custom)
	morphLXXDB := a.cfg.ResolveDB("morphologyLXX.sqlite", custom)

	var bnPath string
	if strings.HasPrefix(word, "bn,") {
		parts := strings.SplitN(word, ",", 6)
		if len(parts) >= 2 {
			bnPath = a.cfg.GetBiblePath(parts[1], custom)
		}
	}
	avail := map[string]bool{"__audio_checked": true}
	for _, l := range a.cfg.GetLexiconList(custom) {
		avail[l] = true
	}
	for _, mod := range []string{"BHS5", "OGNT", "LXX", "LXX-a"} {
		dir := filepath.Join(a.cfg.DataDir, "audio", "bibles", mod, "default")
		if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
			avail["__audio:"+mod] = true
		}
	}
	td := db.GetTooltipDataWithLXX(word, hebPath, grkPath, s.HebrewLexicon, s.GreekLexicon, morphDB, morphLXXDB, bnPath, avail)
	if td != nil {
		td.Description += db.LXXPartnerHTML(a.cfg.DataDir, word, i18n.Get(s.UiLanguage, "Hebrew"), i18n.Get(s.UiLanguage, "Septuagint"), s.LxxPairMinConf, morphDB, morphLXXDB, avail)
		td.Description = a.rewriteMediaURLs(td.Description)
	}
	return td
}

// --- Study Tools & Reference Search ---

func (a *App) CommentaryPassages(query string) []map[string]int {
	p := parser.NewVerseParser(a.cfg.GetSettings().UiLanguage)
	var out []map[string]int
	for _, r := range p.CommentaryTargets(query) {
		out = append(out, map[string]int{"b": r[0], "c": r[1], "v": r[2]})
	}
	return out
}

func (a *App) GetCommentary(module string, b, c, v int) string {
	return a.commentaryHTML(module, b, c, []int{v})
}

func (a *App) GetCommentarySpan(module string, b, c int, verses []int) string {
	return a.commentaryHTML(module, b, c, verses)
}

func (a *App) commentaryHTML(module string, b, c int, verses []int) string {
	s := a.cfg.GetSettings()
	dbPath := a.cfg.GetCommentaryPath(module, a.cfg.IsCustomAuthorized())
	if dbPath == "" && strings.TrimSpace(module) != "" {
		if installedPath, err := a.InstallDataModule("commentaries", module, false); err == nil && installedPath != "" {
			dbPath = installedPath
		}
	}
	if dbPath == "" {
		return ""
	}
	html := db.FetchCommentarySpan(dbPath, b, c, verses, s.UiLanguage)
	if s.DarkMode {
		html = db.ApplyStudyDark(html)
	}
	return html
}

func (a *App) GetMorphology(b, c, v int, bible string) []db.MorphWord {
	custom := a.cfg.IsCustomAuthorized()
	if db.LXXBible(bible) {
		morphDB := a.cfg.ResolveDB("morphologyLXX.sqlite", custom)
		source := "main"
		if db.LXXAlternate(bible) {
			source = "alternate"
		}
		return db.FetchMorphologySource(morphDB, b, c, v, source)
	}
	morphDB := a.cfg.ResolveDB("morphology.sqlite", custom)
	return db.FetchMorphology(morphDB, b, c, v)
}

func (a *App) GetXrefs(bible string, b, c, v int, query string) map[string]any {
	return a.xrefQuery(bible, b, c, v, query, false)
}

func (a *App) GetXrefsAll(bible string, b, c, v int, query string) map[string]any {
	return a.xrefQuery(bible, b, c, v, query, true)
}

func (a *App) xrefQuery(bible string, b, c, v int, query string, all bool) map[string]any {
	s := a.cfg.GetSettings()
	lang := s.UiLanguage
	p := parser.NewVerseParser(lang)
	query = strings.TrimSpace(query)
	if query == "" {
		query = p.BcvToVerseReference(parser.VerseRef{Book: b, Chapter: c, Verse: v}, false)
	}
	custom := a.cfg.IsCustomAuthorized()
	xrefDB := filepath.Join(a.cfg.DataDir, "cross-reference.sqlite")
	inputRefs := p.ExtractExhaustiveReferences(query)
	if len(inputRefs) == 0 {
		return map[string]any{"raw": "", "query": query, "verses": []db.SearchVerseResult{}}
	}
	var pieces []string
	for _, r := range inputRefs {
		info := strings.TrimSpace(db.FetchXrefs(xrefDB, r[0], r[1], r[2]))
		if info == "" {
			continue
		}
		src := p.BcvToVerseReference(parser.VerseRef{Book: r[0], Chapter: r[1], Verse: r[2]}, false)
		pieces = append(pieces, src+"; "+info)
	}
	if len(pieces) == 0 {
		return map[string]any{"raw": "", "query": query, "verses": []db.SearchVerseResult{}}
	}
	joined := strings.Join(pieces, "; ")
	expanded := p.ExtractExhaustiveReferences(joined)
	var groups [][][3]int
	for _, piece := range pieces {
		if refs := p.ExtractExhaustiveReferences(piece); len(refs) > 0 {
			groups = append(groups, refs)
		}
	}
	dbPath := a.cfg.GetBiblePath(bible, custom)
	// A citation such as Matthew 23:14 is in the cross-reference list and missing from the NET.
	// Count the verses that Bible contains, so the chart matches the list.
	bookCounts, chapterCounts := db.CitedVerseCounts(dbPath, groups)
	limit := s.VersesLimit
	if limit <= 0 {
		limit = 2000
	}
	show := expanded
	limited := false
	if !all && len(expanded) > limit {
		show = expanded[:limit]
		limited = true
	}
	abb := strings.TrimSuffix(filepath.Base(dbPath), ".bible")
	verses := db.MarkLeadingSources(db.FetchVersesByRef(dbPath, abb, lang, show), inputRefs)
	return map[string]any{
		"raw": joined, "query": query, "verses": verses, "limit_reached": limited,
		"book_counts": bookCounts, "chapter_counts": chapterCounts,
	}
}

func (a *App) GetCRBooks() map[string]int {
	books := staticdata.Get().CRBooks
	if books == nil {
		return map[string]int{}
	}
	return books
}

func (a *App) GetTSKE(b, c, v int) string {
	return a.treasuryVerse(b, c, v)
}

func (a *App) GetTreasury(query string) string {
	s := a.cfg.GetSettings()
	p := parser.NewVerseParser(s.UiLanguage)
	targets := p.CommentaryTargets(query)
	if len(targets) == 0 {
		return ""
	}
	multiple := len(targets) > 1 || targets[0][2] == 0
	var parts []string
	for _, t := range targets {
		verses := []int{t[2]}
		if t[2] == 0 {
			n := parser.GetVersesCount(t[0], t[1])
			verses = make([]int, 0, n)
			for v := 1; v <= n; v++ {
				verses = append(verses, v)
			}
		}
		for _, v := range verses {
			body := a.treasuryVerse(t[0], t[1], v)
			if strings.TrimSpace(body) == "" {
				continue
			}
			if multiple {
				ref := p.BcvToVerseReference(parser.VerseRef{Book: t[0], Chapter: t[1], Verse: v}, false)
				parts = append(parts, "<h2>"+ref+"</h2>"+body)
			} else {
				parts = append(parts, body)
			}
		}
	}
	return strings.Join(parts, "<hr>")
}

func (a *App) treasuryVerse(b, c, v int) string {
	s := a.cfg.GetSettings()
	xrefDB := filepath.Join(a.cfg.DataDir, "cross-reference.sqlite")
	raw := db.FetchTSKE(xrefDB, b, c, v)
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	p := parser.NewVerseParser(s.UiLanguage)
	html := db.PrepareStudyHTML(p.ParseText(raw))
	if s.DarkMode {
		html = db.ApplyStudyDark(html)
	}
	return html
}

func (a *App) presentStudy(html string) string {
	if a.cfg.GetSettings().DarkMode {
		html = db.ApplyStudyDark(html)
	}
	return a.rewriteMediaURLs(html)
}

func (a *App) GetLexiconEntry(lexicon, topic string) string {
	p := a.cfg.GetLexiconPath(lexicon, a.cfg.IsCustomAuthorized())
	return a.presentStudy(db.FetchLexiconEntry(p, topic))
}

func (a *App) ListLexiconTopics(lexicon, prefix string, offset, limit int) []db.LexiconHit {
	p := a.cfg.GetLexiconPath(lexicon, a.cfg.IsCustomAuthorized())
	return db.ListLexiconTopics(p, prefix, offset, limit)
}

func (a *App) SearchLexiconTopics(lexicon, query string, offset, limit int) []db.LexiconHit {
	p := a.cfg.GetLexiconPath(lexicon, a.cfg.IsCustomAuthorized())
	return db.SearchLexiconTopics(p, query, offset, limit)
}

// CollectionSearch is a topic list. Similar is true when none of the titles matched
// and the rows were chosen by meaning, so the page can ask which one to open.
type CollectionSearch struct {
	Entries []db.CollectionEntry `json:"entries"`
	Similar bool                 `json:"similar"`
}

func (a *App) GetCollectionList(table, query string) CollectionSearch {
	collDB := filepath.Join(a.cfg.DataDir, "collections3.sqlite")
	list := db.FetchCollectionList(collDB, table, query)
	if list == nil {
		list = []db.CollectionEntry{}
	}
	if len(list) > 0 || strings.TrimSpace(query) == "" {
		return CollectionSearch{Entries: list}
	}
	table = db.SafeCollectionTable(table)
	if table == "" {
		return CollectionSearch{Entries: list}
	}
	top := a.cfg.GetSettings().TopSimilarEntries
	if top <= 0 {
		top = 5
	}
	hits := db.SearchStudyFuzzy(db.StudyTitlesPath(a.cfg.DataDir, "collection.db"), table, a.lookupDBPath("english.sqlite"), query, top)
	keys := make([]string, 0, len(hits))
	for _, hit := range hits {
		keys = append(keys, hit.Path)
	}
	found := db.FetchCollectionByKeys(collDB, table, keys)
	if found == nil {
		found = []db.CollectionEntry{}
	}
	return CollectionSearch{Entries: found, Similar: len(found) > 0}
}

func (a *App) ListCollectionTopics(table, query string) []db.CollectionTopic {
	return db.ListCollectionTopics(filepath.Join(a.cfg.DataDir, "collections3.sqlite"), table, query)
}

func (a *App) GetCollectionVerses(table, key, bible string) map[string]any {
	return a.collectionVerses(table, key, bible, false)
}

// GetCollectionVersesAll returns every verse in the article, past the display limit.
func (a *App) GetCollectionVersesAll(table, key, bible string) map[string]any {
	return a.collectionVerses(table, key, bible, true)
}

func (a *App) collectionVerses(table, key, bible string, all bool) map[string]any {
	s := a.cfg.GetSettings()
	if bible == "" {
		bible = s.PrimaryBible
	}
	coll := filepath.Join(a.cfg.DataDir, "collections3.sqlite")
	topic, passages := db.FetchCollectionEntry(coll, table, key)
	p := parser.NewVerseParser(s.UiLanguage)
	allRefs := p.ExpandRefs(p.ExtractAllReferences(passages, true))
	biblePath := a.cfg.GetBiblePath(bible, a.cfg.IsCustomAuthorized())
	// A range such as Luke 23:17-23 includes a verse the NET does not have.
	// Count the verses that Bible actually contains, so the chart matches the list.
	bookCounts, chapterCounts := db.CountPresentVerses(biblePath, allRefs)
	refs := allRefs
	limit := s.VersesLimit
	limited := false
	if !all && limit > 0 && len(refs) > limit {
		refs = refs[:limit]
		limited = true
	}
	verses := db.FetchVersesByRef(biblePath, bible, s.UiLanguage, refs)
	if verses == nil {
		verses = []db.SearchVerseResult{}
	}
	return map[string]any{
		"topic":          db.PlainStudyText(topic),
		"key":            key,
		"verses":         verses,
		"limit_reached":  limited,
		"book_counts":    bookCounts,
		"chapter_counts": chapterCounts,
	}
}

func (a *App) GetDictionaryEntry(path string) string {
	return a.presentStudy(db.FetchDataEntry(filepath.Join(a.cfg.DataDir, "data", "dictionary.data"), "Dictionary", path))
}

func (a *App) SearchDictionary(query string) []string {
	return db.SearchDataEntries(filepath.Join(a.cfg.DataDir, "data", "dictionary.data"), "Dictionary", query, 150)
}

// StudySearch is a title list. Similar is true when no title matched and the
// hits were ranked by meaning.
type StudySearch struct {
	Hits    []db.StudyHit `json:"hits"`
	Similar bool          `json:"similar"`
}

func (a *App) studyTitleOrSimilar(dbPath, table, query string, limit int) StudySearch {
	hits := db.SearchStudyTitles(dbPath, table, query, limit)
	if hits == nil {
		hits = []db.StudyHit{}
	}
	if len(hits) > 0 || strings.TrimSpace(query) == "" {
		return StudySearch{Hits: hits}
	}
	top := a.cfg.GetSettings().TopSimilarEntries
	if top <= 0 {
		top = 5
	}
	similar := db.SearchStudyFuzzy(dbPath, table, a.lookupDBPath("english.sqlite"), query, top)
	if len(similar) == 0 {
		similar = db.SearchStudyContentFallback(a.cfg.DataDir, dbPath, table, query, top)
	}
	if similar == nil {
		similar = []db.StudyHit{}
	}
	return StudySearch{Hits: similar, Similar: len(similar) > 0}
}

func (a *App) ListDictionaryTitles(offset, limit int) []db.StudyHit {
	return db.ListStudyTitles(db.StudyTitlesPath(a.cfg.DataDir, "dictionary.db"), "Dictionary", offset, limit)
}

func (a *App) SearchDictionaryTitles(query string, limit int) StudySearch {
	return a.studyTitleOrSimilar(db.StudyTitlesPath(a.cfg.DataDir, "dictionary.db"), "Dictionary", query, limit)
}

func (a *App) ListEncyclopediaTitles(table string, offset, limit int) []db.StudyHit {
	return db.ListStudyTitles(db.StudyTitlesPath(a.cfg.DataDir, "encyclopedia.db"), table, offset, limit)
}

func (a *App) SearchEncyclopediaTitles(table, query string, limit int) StudySearch {
	return a.studyTitleOrSimilar(db.StudyTitlesPath(a.cfg.DataDir, "encyclopedia.db"), table, query, limit)
}

func (a *App) SearchEXLBTitles(kind, query string, limit int) StudySearch {
	kind = strings.ToLower(strings.TrimSpace(kind))
	switch kind {
	case "exlbt", "exlbp", "exlbl":
	default:
		return StudySearch{Hits: []db.StudyHit{}}
	}
	path, table := db.EXLBVectorPath(a.cfg.DataDir, kind, a.cfg.GetSettings().UiLanguage)
	return a.studyTitleOrSimilar(path, table, query, limit)
}

func (a *App) ListEXLBTitles(kind string, offset, limit int) []db.StudyHit {
	kind = strings.ToLower(strings.TrimSpace(kind))
	switch kind {
	case "exlbt", "exlbp", "exlbl":
	default:
		return nil
	}
	path, table := db.EXLBVectorPath(a.cfg.DataDir, kind, a.cfg.GetSettings().UiLanguage)
	return db.ListStudyTitles(path, table, offset, limit)
}

func (a *App) GetEncyclopediaEntry(table, path string) string {
	return a.presentStudy(db.FetchDataEntry(filepath.Join(a.cfg.DataDir, "data", "encyclopedia.data"), table, path))
}

func (a *App) SearchEncyclopedia(table, query string) []string {
	return db.SearchDataEntries(filepath.Join(a.cfg.DataDir, "data", "encyclopedia.data"), table, query, 150)
}

type LocationArticle struct {
	HTML string  `json:"html"`
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lng  float64 `json:"lng"`
}

func (a *App) GetLocationPoints(paths []string) []db.LocationPin {
	s := a.cfg.GetSettings()
	info := "exlbli"
	if s.UiLanguage == "tc" || s.UiLanguage == "sc" {
		info += "_" + s.UiLanguage
	}
	return db.FetchLocationPoints(filepath.Join(a.cfg.DataDir, "data", "exlb3.data"), info, paths)
}

func (a *App) GetLocationArticle(path string) LocationArticle {
	s := a.cfg.GetSettings()
	article, info := "exlbl", "exlbli"
	if s.UiLanguage == "tc" || s.UiLanguage == "sc" {
		article += "_" + s.UiLanguage
		info += "_" + s.UiLanguage
	}
	dbPath := filepath.Join(a.cfg.DataDir, "data", "exlb3.data")
	html := db.FetchDataEntry(dbPath, article, path)
	name, lat, lng := db.FetchLocationPoint(dbPath, info, path)
	if lat != 0 || lng != 0 {
		earth := fmt.Sprintf("https://earth.google.com/web/@%.6f,%.6f,654a,1336d,35y,0h,0t,0r", lat, lng)
		html = db.AddGoogleEarthLink(html, earth, s.UiLanguage)
	}
	return LocationArticle{HTML: a.presentStudy(db.StripLocationChrome(html)), Name: name, Lat: lat, Lng: lng}
}

func (a *App) GetEXLBEntry(table, path string) string {
	s := a.cfg.GetSettings()
	if s.UiLanguage == "tc" || s.UiLanguage == "sc" {
		table += "_" + s.UiLanguage
	}
	return a.presentStudy(db.FetchDataEntry(filepath.Join(a.cfg.DataDir, "data", "exlb3.data"), table, path))
}

func (a *App) SearchEXLB(table, query string) []string {
	s := a.cfg.GetSettings()
	if s.UiLanguage == "tc" || s.UiLanguage == "sc" {
		table += "_" + s.UiLanguage
	}
	return db.SearchDataEntries(filepath.Join(a.cfg.DataDir, "data", "exlb3.data"), table, query, 150)
}

type MapPlace struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lng  float64 `json:"lng"`
}

func placesForLanguage(lang string) map[string]staticdata.LocationTuple {
	sd := staticdata.Get()
	switch lang {
	case "tc":
		return sd.BibleLocationsTC
	case "sc":
		return sd.BibleLocationsSC
	default:
		return sd.BibleLocations
	}
}

func mapPlace(id string, t staticdata.LocationTuple) (MapPlace, bool) {
	if len(t) < 3 {
		return MapPlace{}, false
	}
	name, _ := t[0].(string)
	lat, ok1 := asFloat(t[1])
	lng, ok2 := asFloat(t[2])
	if !ok1 || !ok2 {
		return MapPlace{}, false
	}
	return MapPlace{ID: id, Name: name, Lat: lat, Lng: lng}, true
}

func asFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case jsonNumber:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

// jsonNumber is a tiny alias so encoding/json.Number can be accepted without importing it twice.
type jsonNumber interface{ Float64() (float64, error) }

func (a *App) ListMapPlaces() []MapPlace {
	locs := placesForLanguage(a.cfg.GetSettings().UiLanguage)
	out := make([]MapPlace, 0, len(locs))
	for id, tuple := range locs {
		if place, ok := mapPlace(id, tuple); ok {
			out = append(out, place)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

func (a *App) SearchMapLocations(query string) []MapPlace {
	s := a.cfg.GetSettings()
	locs := placesForLanguage(s.UiLanguage)
	query = strings.TrimSpace(query)
	out := []MapPlace{}
	if query == "" {
		return out
	}
	addID := func(id string) {
		if p, ok := mapPlace(id, locs[id]); ok {
			out = append(out, p)
		}
	}
	if strings.Contains(strings.ToUpper(query), "BL") && !strings.Contains(query, ":") {
		for _, part := range strings.FieldsFunc(query, func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
			id := strings.ToUpper(strings.TrimSpace(part))
			if strings.HasPrefix(id, "BL") {
				addID(id)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	p := parser.NewVerseParser(s.UiLanguage)
	refs := p.ExtractAllReferences(query, false)
	if len(refs) > 0 {
		// "John 3" names a chapter. The places in that chapter are not all in verse 1.
		if !strings.Contains(query, ":") && !strings.Contains(query, "：") {
			for i := range refs {
				if refs[i].EndChapter == 0 || refs[i].EndChapter == refs[i].Chapter {
					refs[i].Verse = 0
					refs[i].EndVerse = 0
				}
			}
		}
		ids := db.LocationIDsForRefs(filepath.Join(a.cfg.DataDir, "indexes2.sqlite"), s.UiLanguage, refs)
		for _, id := range ids {
			addID(id)
		}
		return out
	}
	return matchNamedPlaces(locs, query)
}

// matchNamedPlaces finds places by name. One name returns every match, up to 40.
// A comma-separated list returns the closest name for each part, so "Jerusalem, Bethlehem" keeps both cities.
func matchNamedPlaces(locs map[string]staticdata.LocationTuple, query string) []MapPlace {
	parts := strings.Split(query, ",")
	if len(parts) <= 1 {
		lq := strings.ToLower(strings.TrimSpace(query))
		var out []MapPlace
		for id, t := range locs {
			place, ok := mapPlace(id, t)
			if !ok {
				continue
			}
			if strings.Contains(strings.ToLower(place.Name), lq) || strings.EqualFold(id, query) {
				out = append(out, place)
			}
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
		if len(out) > 40 {
			out = out[:40]
		}
		return out
	}
	var out []MapPlace
	seen := map[string]bool{}
	for _, part := range parts {
		place := bestNamedPlace(locs, part)
		if place.ID == "" || seen[place.ID] {
			continue
		}
		seen[place.ID] = true
		out = append(out, place)
	}
	return out
}

func bestNamedPlace(locs map[string]staticdata.LocationTuple, query string) MapPlace {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return MapPlace{}
	}
	var exact MapPlace
	var contains MapPlace
	containsLen := int(^uint(0) >> 1)
	for id, t := range locs {
		place, ok := mapPlace(id, t)
		if !ok {
			continue
		}
		name := strings.ToLower(place.Name)
		if name == q || strings.EqualFold(id, strings.TrimSpace(query)) {
			exact = place
			break
		}
		if strings.Contains(name, q) && len(place.Name) < containsLen {
			contains = place
			containsLen = len(place.Name)
		}
	}
	if exact.ID != "" {
		return exact
	}
	return contains
}

func (a *App) ResolveReference(query string) map[string]int {
	refs := a.FindReferences(query)
	if len(refs) == 0 {
		return map[string]int{}
	}
	return refs[0]
}

func (a *App) FindReferences(query string) []map[string]int {
	s := a.cfg.GetSettings()
	found := parser.NewVerseParser(s.UiLanguage).ExtractAllReferences(query, false)
	if len(found) == 0 {
		if ref, ok := parser.NavigationLine(s.UiLanguage, query); ok {
			found = []parser.VerseRef{ref}
		}
	}
	out := []map[string]int{}
	for _, r := range found {
		if r.Book <= 0 || r.Chapter < 0 {
			continue
		}
		v := r.Verse
		if v < 0 {
			v = 1
		}
		out = append(out, map[string]int{"b": r.Book, "c": r.Chapter, "v": v})
	}
	return out
}

func (a *App) GetScopeVocabulary(book, chapter int, bible string) db.ScopeVocabulary {
	s := a.cfg.GetSettings()
	custom := a.cfg.IsCustomAuthorized()
	if bible == "" {
		bible = s.PrimaryBible
	}
	name := config.RenameBible(bible)
	morphDB := a.cfg.ResolveDB("morphology.sqlite", custom)
	source := ""
	if db.LXXBible(name) {
		morphDB = a.cfg.ResolveDB("morphologyLXX.sqlite", custom)
		source = "main"
		if db.LXXAlternate(name) {
			source = "alternate"
		}
	}
	return db.FetchScopeVocabulary(
		morphDB,
		a.cfg.ResolveDB("tagged_translations.sqlite", custom),
		bible, s.UiLanguage, book, chapter, source,
	)
}

func (a *App) GetScopeIndex(book, chapter int) map[string][]db.StudyChip {
	s := a.cfg.GetSettings()
	return db.FetchScopeChips(filepath.Join(a.cfg.DataDir, "indexes2.sqlite"), s.UiLanguage, book, chapter)
}

func (a *App) GetScopeIndexSection(book, chapter int, section string) []db.StudyChip {
	s := a.cfg.GetSettings()
	return db.FetchScopeSection(filepath.Join(a.cfg.DataDir, "indexes2.sqlite"), s.UiLanguage, book, chapter, section)
}

func (a *App) ListPeople() []db.FamilyPerson {
	s := a.cfg.GetSettings()
	return db.ListPeople(filepath.Join(a.cfg.DataDir, "data", "biblePeople.data"), s.UiLanguage)
}

func (a *App) GetScopePeopleGraph(book, chapter int) db.ScopePeopleGraph {
	s := a.cfg.GetSettings()
	return db.FetchScopePeopleGraph(filepath.Join(a.cfg.DataDir, "data", "biblePeople.data"), s.UiLanguage, book, chapter)
}

func (a *App) GetFamilyGraph(personID int) db.FamilyGraph {
	s := a.cfg.GetSettings()
	return db.FetchFamilyGraph(filepath.Join(a.cfg.DataDir, "data", "biblePeople.data"), s.UiLanguage, personID)
}

func (a *App) GetLocations() map[string]staticdata.LocationTuple {
	s := a.cfg.GetSettings()
	sd := staticdata.Get()
	switch s.UiLanguage {
	case "tc":
		return sd.BibleLocationsTC
	case "sc":
		return sd.BibleLocationsSC
	default:
		return sd.BibleLocations
	}
}

func (a *App) ListBibleNames() []staticdata.BibleName {
	return staticdata.ListBibleNames()
}

func (a *App) SearchBibleNames(query string) []db.StudyHit {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil
	}
	lq := strings.ToLower(query)
	var hits []db.StudyHit
	for _, n := range staticdata.ListBibleNames() {
		if strings.Contains(strings.ToLower(n.Name), lq) || strings.Contains(strings.ToLower(n.Meaning), lq) {
			hits = append(hits, db.StudyHit{Path: n.Name, Title: n.Meaning})
			if len(hits) >= 20 {
				break
			}
		}
	}
	return hits
}

func (a *App) GetBibleNames(query string) map[string]string {
	q := strings.TrimSpace(query)
	out := map[string]string{}
	lq := strings.ToLower(q)
	for _, n := range staticdata.ListBibleNames() {
		if lq == "" || strings.Contains(strings.ToLower(n.Name), lq) || strings.Contains(strings.ToLower(n.Meaning), lq) {
			out[n.Name] = n.Meaning
		}
	}
	return out
}

func (a *App) GetPeopleRelationships(query string) []db.PeopleRelation {
	s := a.cfg.GetSettings()
	return db.FetchPeopleRelationships(filepath.Join(a.cfg.DataDir, "data", "biblePeople.data"), query, s.UiLanguage)
}

func (a *App) GetIndexes(b, c, v int) map[string]string {
	s := a.cfg.GetSettings()
	return db.FetchIndexes(filepath.Join(a.cfg.DataDir, "indexes2.sqlite"), b, c, v, s.UiLanguage)
}

func (a *App) GetIndexSection(b, c, v int, section string) string {
	s := a.cfg.GetSettings()
	return db.FetchIndexSection(filepath.Join(a.cfg.DataDir, "indexes2.sqlite"), s.UiLanguage, b, c, v, section)
}

func (a *App) GetVerseIndexSection(b, c, v int, section string) []db.StudyChip {
	s := a.cfg.GetSettings()
	return db.FetchVerseIndexSection(filepath.Join(a.cfg.DataDir, "indexes2.sqlite"), s.UiLanguage, b, c, v, section)
}

func (a *App) GetChapterCollections(b, c int) map[string][]db.CollectionTopic {
	return db.FetchChapterCollections(filepath.Join(a.cfg.DataDir, "collections3.sqlite"), b, c)
}

func (a *App) GetVerseCollections(b, c, v int) map[string][]db.CollectionTopic {
	return db.FetchVerseCollections(filepath.Join(a.cfg.DataDir, "collections3.sqlite"), b, c, v)
}

func (a *App) GetBookAnalysis(b int) []string {
	s := a.cfg.GetSettings()
	fn := "book_analysis.data"
	if s.UiLanguage == "tc" || s.UiLanguage == "sc" {
		fn = fmt.Sprintf("book_analysis_%s.data", s.UiLanguage)
	}
	return db.FetchBookAnalysis(filepath.Join(a.cfg.DataDir, "data", fn), b)
}

func (a *App) GetChapterSummary(b, c int) string {
	s := a.cfg.GetSettings()
	fn := "chapter_summary.data"
	if s.UiLanguage == "tc" || s.UiLanguage == "sc" {
		fn = fmt.Sprintf("chapter_summary_%s.data", s.UiLanguage)
	}
	return db.FetchChapterSummary(filepath.Join(a.cfg.DataDir, "data", fn), b, c)
}

func (a *App) outlineBookPath(kind string) string {
	name := "Bible_Promises.book"
	if strings.EqualFold(kind, "parallels") {
		name = "Harmonies_and_Parallels.book"
	}
	return filepath.Join(a.cfg.DataDir, "books", name)
}

func (a *App) GetOutlineChapters(kind string) []db.BookChapter {
	return db.FetchBookChapters(a.outlineBookPath(kind))
}

func (a *App) GetOutlineChapter(kind string, rowID int) string {
	return db.FetchBookContent(a.outlineBookPath(kind), rowID, a.cfg.GetSettings().DarkMode)
}

func (a *App) ListReferenceBooks() []string {
	return a.cfg.ReferenceBookNames(a.cfg.IsCustomAuthorized())
}

func (a *App) GetBookChapters(bookName string) []db.BookChapter {
	books := a.cfg.DiscoverBooks(a.cfg.IsCustomAuthorized())
	p := books[bookName]
	if p == "" {
		return nil
	}
	return db.FetchBookChapters(p)
}

func (a *App) SearchBook(bookName, query string) []db.BookHit {
	books := a.cfg.DiscoverBooks(a.cfg.IsCustomAuthorized())
	return db.SearchBookChapters(books[bookName], query, 0)
}

func (a *App) GetBookContent(bookName string, rowID int) string {
	books := a.cfg.DiscoverBooks(a.cfg.IsCustomAuthorized())
	p := books[bookName]
	if p == "" {
		return ""
	}
	return a.rewriteMediaURLs(db.FetchBookContent(p, rowID, a.cfg.GetSettings().DarkMode))
}

func (a *App) GetChronology(query string) []staticdata.BibleEvent {
	all := staticdata.Get().BibleEvents
	lq := strings.ToLower(strings.TrimSpace(query))
	out := make([]staticdata.BibleEvent, 0, len(all))
	for _, ev := range all {
		if lq != "" && !strings.Contains(strings.ToLower(ev.Year), lq) &&
			!strings.Contains(strings.ToLower(ev.Event), lq) &&
			!strings.Contains(strings.ToLower(ev.Reference), lq) {
			continue
		}
		ev.Linked = parser.CitesVerse(ev.Reference)
		out = append(out, ev)
	}
	return out
}

func (a *App) GetTimelines() map[string][]string {
	return staticdata.Get().BibleTimelines
}

func (a *App) GetReadingPlan() map[string][]string {
	return staticdata.Get().Readings
}

func (a *App) GetReadingDay(day int) []parser.ReadingPassage {
	if day < 1 {
		day = 1
	}
	if day > 365 {
		day = 365
	}
	raws := staticdata.Get().Readings[fmt.Sprint(day)]
	if len(raws) == 0 {
		return []parser.ReadingPassage{}
	}
	return parser.ParseReadingLine(raws[0], a.cfg.GetSettings().UiLanguage)
}

type AudioTrack struct {
	Verse int      `json:"verse"`
	Label string   `json:"label"`
	Text  string   `json:"text"`
	URL   string   `json:"url"`
	Clips []string `json:"clips,omitempty"`
}

func (a *App) GetAudioFiles(version string, b, c int) []AudioTrack {
	version = config.RenameBible(version)
	textBible := version
	if config.IsOriginalReader(version) {
		version = "AHGB"
		textBible = "AHGB"
	} else if audio := config.SeptuagintAudioModule(version); audio != "" {
		version = audio
	} else if audio, text, ok := config.LiteralSeptuagint(version); ok {
		version = audio
		textBible = text
	}
	var dir string
	if version == "BHS5" || version == "OGNT" {
		dir = filepath.Join(a.cfg.DataDir, "audio", "bibles", version, "default")
	} else {
		dir = a.cfg.Audio[version]
		if dir == "" {
			dir = a.cfg.AudioCustom[version]
		}
		if dir == "" && (version == "LXX" || version == "LXX-a") {
			dir = filepath.Join(a.cfg.DataDir, "audio", "bibles", version, "default")
		}
	}
	if dir == "" {
		return nil
	}
	// A citation of 1 Esdras is book 76. These files, and their recordings, keep it at book 77.
	if biblePath := a.cfg.GetBiblePath(textBible, a.cfg.IsCustomAuthorized()); biblePath != "" {
		if fb, fc, ok := db.StoredEsdrasChapter(biblePath, b, c); ok {
			b, c = fb, fc
		}
	}
	bookDir := filepath.Join(dir, fmt.Sprintf("%d_%d", b, c))
	entries, err := os.ReadDir(bookDir)
	if err != nil {
		return nil
	}
	verseTexts := map[int]string{}
	if biblePath := a.cfg.GetBiblePath(textBible, a.cfg.IsCustomAuthorized()); biblePath != "" {
		if rows, err := db.GetBibleChapterVerses(biblePath, b, c); err == nil {
			for _, r := range rows {
				verseTexts[r.Verse] = parser.PresentVerseHTML(r.Text, textBible)
			}
		}
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	chapterDir := fmt.Sprintf("%d_%d", b, c)
	var out []AudioTrack
	for _, group := range chapterAudioSelection(names) {
		clips := make([]string, 0, len(group.Files))
		for _, name := range group.Files {
			clips = append(clips, mediaURL(a.mediaBaseURL, "audio", version, chapterDir, name))
		}
		if len(clips) == 0 {
			continue
		}
		track := AudioTrack{
			Verse: group.Verse,
			Label: group.Files[0],
			Text:  verseTexts[group.Verse],
			URL:   clips[0],
		}
		if len(clips) > 1 {
			track.Clips = clips
		}
		out = append(out, track)
	}
	return out
}

func (a *App) GetPodcastFilesByBook(b int) []AudioTrack {
	folder, dir := podcastFolderForBook(a.cfg.Podcasts, b)
	if dir == "" {
		return nil
	}
	var files []string
	if m3u, err := filepath.Glob(filepath.Join(dir, "*.m3u")); err == nil && len(m3u) > 0 {
		if raw, err := os.ReadFile(m3u[0]); err == nil {
			files = splitPlaylist(string(raw))
		}
	}
	var onDisk []string
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			if !e.IsDir() && isAudioName(e.Name()) {
				onDisk = append(onDisk, e.Name())
			}
		}
	}
	if len(files) == 0 {
		files = onDisk
	} else {
		files = resolvePlaylistFiles(files, onDisk)
	}
	var out []AudioTrack
	for _, fn := range files {
		verse, title := parsePodcastFile(fn)
		out = append(out, AudioTrack{
			Verse: verse,
			Label: fn,
			Text:  title,
			URL:   mediaURL(a.mediaBaseURL, "podcast", folder, filepath.Base(fn)),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Verse != out[j].Verse {
			return out[i].Verse < out[j].Verse
		}
		return out[i].Label < out[j].Label
	})
	return out
}

// --- API Query Engine ---

func (a *App) ExecuteAPIQuery(query string) string {
	s := a.cfg.GetSettings()
	return a.apiEngine.Execute(query, s.UiLanguage, a.cfg.IsCustomAuthorized())
}

// --- Notes & Notepad ---

func (a *App) GetNote(b, c, v int) string {
	return a.notes.GetNote(b, c, v)
}

func (a *App) SaveNote(b, c, v int, content string) error {
	err := a.notes.SaveNote(b, c, v, content)
	if err == nil {
		a.scheduleNoteSync()
	}
	return err
}

// NotesSyncStatus reports whether notes can copy to the user's Google Drive.
func (a *App) NotesSyncStatus() notes.SyncStatus {
	a.useDriveCreds()
	return a.drive.Status()
}

// ConnectGoogleDrive opens the browser so the user can sign in, then syncs.
func (a *App) ConnectGoogleDrive() notes.SyncStatus {
	a.useDriveCreds()
	authURL, err := a.drive.BeginLogin()
	if err != nil {
		st := a.drive.Status()
		st.Message = err.Error()
		return st
	}
	a.emit("mobile:open-url", authURL)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if err := a.drive.FinishLogin(ctx); err != nil {
		st := a.drive.Status()
		st.Message = err.Error()
		return st
	}
	report := a.drive.Sync(context.Background())
	a.emitNoteSync(report)
	st := a.drive.Status()
	if report.Error != "" {
		st.Message = report.Error
	}
	return st
}

// SyncNotesNow copies local notes with Google Drive.
func (a *App) SyncNotesNow() notes.SyncReport {
	a.useDriveCreds()
	report := a.drive.Sync(context.Background())
	a.emitNoteSync(report)
	return report
}

func (a *App) scheduleNoteSync() {
	a.useDriveCreds()
	if a.drive == nil || !a.drive.Connected() {
		return
	}
	a.syncMu.Lock()
	defer a.syncMu.Unlock()
	if a.syncTimer != nil {
		a.syncTimer.Stop()
	}
	a.syncTimer = time.AfterFunc(2*time.Second, func() {
		report := a.drive.Sync(context.Background())
		a.emitNoteSync(report)
	})
}

func (a *App) watchNoteSync() {
	time.Sleep(3 * time.Second)
	a.useDriveCreds()
	if a.drive != nil && a.drive.Connected() {
		a.emitNoteSync(a.drive.Sync(context.Background()))
	}
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for range tick.C {
		a.useDriveCreds()
		if a.drive != nil && a.drive.Connected() {
			a.emitNoteSync(a.drive.Sync(context.Background()))
		}
	}
}

func (a *App) emitNoteSync(report notes.SyncReport) {
	if report.Uploaded == 0 && report.Downloaded == 0 && report.Removed == 0 && report.Conflicts == 0 && report.Error == "" {
		return
	}
	a.emit("notes-sync", report)
}

func (a *App) onNotesDiskChange() {
	if a.notes != nil {
		a.notes.RebuildIndex()
	}
	a.scheduleNoteSync()
	a.emit("notes-updated", true)
}

func (a *App) GetChapterNotesVerses(b, c int) []string {
	return a.notes.GetChapterNotesVerses(b, c)
}

func (a *App) HasBookNote(b int) bool {
	return a.notes.HasBookNote(b)
}

func (a *App) GetNotepad() string {
	return a.notes.GetNotepad()
}

func (a *App) SaveNotepad(content string) error {
	err := a.notes.SaveNotepad(content)
	if err == nil {
		a.onNotesDiskChange()
	}
	return err
}

func (a *App) ListTopicNotes() []notes.TopicNote {
	return a.notes.ListTopicNotes()
}

func (a *App) GetTopicNote(name string) string {
	return a.notes.GetTopicNote(name)
}

func (a *App) SaveTopicNote(name, content string) error {
	err := a.notes.SaveTopicNote(name, content)
	if err == nil {
		a.onNotesDiskChange()
	}
	return err
}

func (a *App) DeleteTopicNote(name string) error {
	err := a.notes.DeleteTopicNote(name)
	if err == nil {
		a.onNotesDiskChange()
	}
	return err
}

// LinkNoteHTML turns verse references in rendered note HTML into Bible links.
func (a *App) LinkNoteHTML(html string) string {
	if strings.TrimSpace(html) == "" {
		return ""
	}
	lang := a.cfg.GetSettings().UiLanguage
	if lang == "" {
		lang = "eng"
	}
	return db.LinkNoteText(lang, html)
}

func (a *App) SearchNotes(query string) []notes.NoteHit {
	return a.notes.SearchText(query, 40)
}

func (a *App) ListAllNotes() []string {
	return a.notes.ListAllNotes()
}

// ChapterExport is the text, Markdown, and spreadsheet forms of one chapter.
type ChapterExport struct {
	Title    string     `json:"title"`
	Markdown string     `json:"markdown"`
	Text     string     `json:"text"`
	Headers  []string   `json:"headers"`
	Rows     [][]string `json:"rows"`
	Sheet    string     `json:"sheet"`
}

// GetChapterExport builds the same chapter files the web reader offers.
func (a *App) GetChapterExport(bible string, b, c int) ChapterExport {
	bible = config.RenameBible(bible)
	lang := a.cfg.GetSettings().UiLanguage
	if lang == "" {
		lang = "eng"
	}
	ref := parser.NewVerseParser(lang).BcvToVerseReference(parser.VerseRef{Book: b, Chapter: c, Verse: 1}, true)
	title := fmt.Sprintf("%s (%s)", ref, bible)
	out := ChapterExport{
		Title:   title,
		Headers: []string{"Reference", bible},
		Rows:    [][]string{},
		Sheet:   ref,
	}
	custom := a.cfg.IsCustomAuthorized()
	var dbPath string
	if config.IsOriginalChapter(bible) {
		dbPath = a.cfg.GetOriginalDBPath(bible)
	} else {
		dbPath = a.cfg.GetBiblePath(bible, custom)
		if dbPath == "" && bible != "" {
			if installedPath, err := a.InstallDataModule("bibles", bible, false); err == nil && installedPath != "" {
				dbPath = installedPath
			}
		}
	}
	raw := ""
	if dbPath != "" {
		raw, _ = db.GetBibleChapter(dbPath, b, c)
		raw = parser.RevealKetiv(parser.ShowHiddenMarks(raw))
		raw = a.fillChapterTranslations(bible, b, c, raw)
		verses, _ := db.GetBibleChapterVerses(dbPath, b, c)
		var text strings.Builder
		text.WriteString("# " + title + "\n\n")
		for _, v := range verses {
			plain := parser.StripHTML(v.Text)
			fmt.Fprintf(&text, "[%d] %s\n", v.Verse, plain)
			out.Rows = append(out.Rows, []string{fmt.Sprintf("%s:%d", ref, v.Verse), plain})
		}
		out.Text = strings.TrimSpace(text.String())
	}
	body := parser.ChapterHTMLToMarkdown(raw)
	if body == "" {
		out.Markdown = out.Text
	} else {
		out.Markdown = "# " + title + "\n\n" + body
	}
	if out.Text == "" {
		out.Text = out.Markdown
	}
	return out
}

// --- Native File Export ---

func (a *App) ExportNotesZip() (string, error) {
	var buf bytes.Buffer
	n, err := a.notes.WriteBackup(&buf)
	if err != nil {
		return "", err
	}
	if n == 0 {
		return "", fmt.Errorf("no notes to export")
	}
	path := a.uniqueExportPath("biblemate_notes.zip")
	if err := os.WriteFile(path, buf.Bytes(), 0644); err != nil {
		return "", err
	}
	a.notifyExport(path)
	return path, nil
}

func (a *App) ImportNotesArchive() (int, error) {
	return 0, fmt.Errorf("use ImportNotesArchiveBytes on mobile")
}

func (a *App) ExportTimeline(name string) (string, error) {
	src, err := timelineImagePath(a.cfg.DataDir, name)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return "", err
	}
	path := a.uniqueExportPath(filepath.Base(src))
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	a.notifyExport(path)
	return path, nil
}

func timelineImagePath(dataDir, name string) (string, error) {
	name = strings.TrimSpace(name)
	base := filepath.Base(name)
	if name == "" || base != name || base == "." || strings.Contains(name, "..") {
		return "", fmt.Errorf("unknown timeline")
	}
	return filepath.Join(dataDir, "books", "Timelines", base), nil
}

func (a *App) ExportTXT(defaultName, content string) (string, error) {
	if !strings.HasSuffix(defaultName, ".txt") {
		defaultName += ".txt"
	}
	path := a.uniqueExportPath(defaultName)
	if err := export.SaveTXT(path, content); err != nil {
		return "", err
	}
	a.notifyExport(path)
	return path, nil
}

func (a *App) ExportMarkdown(defaultName, content string) (string, error) {
	defaultName = strings.TrimSpace(defaultName)
	isTopic := strings.HasPrefix(defaultName, "topics/") || strings.HasPrefix(defaultName, "topics\\") || strings.EqualFold(defaultName, "notepad.md")
	defaultName = filepath.Base(defaultName)
	if defaultName == "" || defaultName == "." {
		defaultName = "notepad.md"
	} else if !strings.HasSuffix(strings.ToLower(defaultName), ".md") {
		defaultName += ".md"
	}
	notesDir := filepath.Join(a.cfg.UserDir, "notes")
	if isTopic {
		notesDir = filepath.Join(notesDir, "topics")
	}
	_ = os.MkdirAll(notesDir, 0o755)
	path := filepath.Join(notesDir, defaultName)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", err
	}
	if strings.HasPrefix(filepath.Clean(path), filepath.Clean(a.cfg.NotesDir)) {
		a.onNotesDiskChange()
	}
	a.notifyExport(path)
	return path, nil
}

func (a *App) ExportDOCX(defaultName, content string) (string, error) {
	if !strings.HasSuffix(defaultName, ".docx") {
		defaultName += ".docx"
	}
	path := a.uniqueExportPath(defaultName)
	if err := export.SaveDOCX(path, content); err != nil {
		return "", err
	}
	a.notifyExport(path)
	return path, nil
}

func (a *App) ExportXLSX(defaultName string, headers []string, rows [][]string, sheetName string) (string, error) {
	if !strings.HasSuffix(defaultName, ".xlsx") {
		defaultName += ".xlsx"
	}
	path := a.uniqueExportPath(defaultName)
	if err := export.SaveXLSX(path, headers, rows, sheetName); err != nil {
		return "", err
	}
	a.notifyExport(path)
	return path, nil
}

// --- AI & MCP Tools ---

func (a *App) GetMCPTools() *mcp_tools.Data {
	return mcp_tools.Get()
}

func (a *App) StreamAIChat(streamID string, messages []ai.Message) (string, error) {
	s := a.cfg.GetSettings()
	req := ai.StreamRequest{
		Backend:     s.AiBackend,
		Model:       s.AiModel,
		Endpoint:    s.ApiEndpoint,
		APIKey:      s.ApiKey,
		Messages:    messages,
		MaxTokens:   s.MaxTokens,
		Temperature: s.Temperature,
	}
	full, err := a.aiClient.StreamChat(a.ctx, req, func(chunk string) {
		a.emit("ai:chunk", map[string]string{
			"id":    streamID,
			"chunk": chunk,
		})
	})
	a.emit("ai:done", map[string]any{
		"id":    streamID,
		"error": fmt.Sprintf("%v", err),
	})
	return full, err
}

func (a *App) CancelAIChat() {
	a.aiClient.Cancel()
	a.remoteCancelMu.Lock()
	cancel := a.remoteCancel
	a.remoteCancelMu.Unlock()
	if cancel != nil {
		cancel()
	}
	if base, tok := a.hasRemoteAgent(); base != "" {
		go func() {
			ctx, c := context.WithTimeout(context.Background(), 5*time.Second)
			defer c()
			_, _ = remoteRPC[any](ctx, base, tok, "CancelAIChat")
		}()
	}
}

func (a *App) GetWorkspaceBackends() map[string]string {
	return ai.AvailableWorkspaceBackends(a.cfg.UserDir)
}

func (a *App) GetAgentBackends() []ai.AgentBackend {
	local := ai.AgentBackends()
	if base, tok := a.hasRemoteAgent(); base != "" {
		ctx, cancel := context.WithTimeout(a.ctx, 8*time.Second)
		defer cancel()
		if remote, err := remoteRPC[[]ai.AgentBackend](ctx, base, tok, "GetAgentBackends"); err == nil && len(remote) > 0 {
			for i := range local {
				for _, r := range remote {
					if r.ID == local[i].ID && r.Available {
						local[i].Available = true
					}
				}
			}
		}
	}
	return local
}

func (a *App) GetAgentCatalog(backend string) ai.AgentCatalog {
	if ai.LookupCLI(backend) == "" {
		if base, tok := a.hasRemoteAgent(); base != "" {
			ctx, cancel := context.WithTimeout(a.ctx, 8*time.Second)
			defer cancel()
			if cat, err := remoteRPC[ai.AgentCatalog](ctx, base, tok, "GetAgentCatalog", backend); err == nil {
				return cat
			}
		}
	}
	return ai.LoadAgentCatalog(a.cfg.UserDir, backend)
}

func (a *App) ClearAgentSession(backend string) {
	a.aiClient.ClearSession(backend)
	if base, tok := a.hasRemoteAgent(); base != "" {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_, _ = remoteRPC[any](ctx, base, tok, "ClearAgentSession", backend)
		}()
	}
}

// RunAgentLookup answers a workspace slash command from the local database
// scripts. Direct is false when the text should be sent to a CLI.
func (a *App) RunAgentLookup(query string) ai.AgentLookup {
	text, direct, err := a.aiClient.RunLocalRetriever(a.ctx, a.cfg.UserDir, query)
	if !direct {
		return ai.AgentLookup{}
	}
	if err != nil {
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			text = "The lookup timed out."
		case errors.Is(err, context.Canceled):
			if strings.TrimSpace(text) == "" {
				text = "Stopped."
			}
		default:
			if strings.TrimSpace(text) == "" {
				text = err.Error()
			}
		}
	}
	if strings.TrimSpace(text) == "" {
		text = "(no output)"
	}
	return ai.AgentLookup{Direct: true, Text: text}
}

func (a *App) StreamWorkspacePrompt(streamID, backend, prompt, persona, skill string) error {
	if ai.LookupCLI(backend) == "" {
		if base, tok := a.hasRemoteAgent(); base != "" {
			return a.streamRemoteAgent(streamID, base, tok, backend, prompt, persona, skill)
		}
	}
	err := a.aiClient.StreamWorkspaceCLI(a.ctx, a.cfg.UserDir, backend, prompt, persona, skill, func(kind, content string) {
		a.emit("workspace:event", map[string]string{
			"id":      streamID,
			"kind":    kind,
			"content": content,
		})
	})
	a.onNotesDiskChange()
	errStr := ""
	if err != nil && !errors.Is(err, context.Canceled) {
		errStr = err.Error()
	}
	a.emit("workspace:event", map[string]string{
		"id":      streamID,
		"kind":    "done",
		"content": errStr,
	})
	return err
}

func (a *App) SetFullscreen(on bool) {
	a.emit("mobile:fullscreen", on)
}

func (a *App) OpenExternalURL(url string) {
	a.emit("mobile:open-url", url)
}

func (a *App) PrintHTML(html string) error {
	if strings.TrimSpace(html) == "" {
		return nil
	}
	if a.mediaBaseURL == "" {
		return fmt.Errorf("local print server is not running")
	}
	a.printMu.Lock()
	if a.printDocs == nil {
		a.printDocs = map[string]string{}
	}
	a.printSeq++
	token := fmt.Sprintf("p%d", a.printSeq)
	a.printDocs[token] = html
	if len(a.printDocs) > 10 {
		for k := range a.printDocs {
			if k != token {
				delete(a.printDocs, k)
				if len(a.printDocs) <= 10 {
					break
				}
			}
		}
	}
	a.printMu.Unlock()
	a.emit("mobile:open-url", a.mediaBaseURL+"/print/"+token)
	return nil
}

func (a *App) getPrintHTML(token string) (string, bool) {
	a.printMu.Lock()
	defer a.printMu.Unlock()
	if a.printDocs == nil {
		return "", false
	}
	html, ok := a.printDocs[token]
	return html, ok
}
