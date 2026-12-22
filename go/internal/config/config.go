package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"BibleMateMobile/internal/db"
)

type HighlightStyle struct {
	Label  string `json:"label"`
	Swatch string `json:"swatch"`
	Light  string `json:"light"`
	Dark   string `json:"dark"`
}

var HighlightPalette = map[string]HighlightStyle{
	"yellow": {
		Label:  "Key Verse",
		Swatch: "#eab308",
		Light:  "background-color: #fef08a; color: #1f2937;",
		Dark:   "background-color: rgba(234, 179, 8, 0.28); color: #fef9c3;",
	},
	"green": {
		Label:  "Promise",
		Swatch: "#22c55e",
		Light:  "background-color: #bbf7d0; color: #1f2937;",
		Dark:   "background-color: rgba(34, 197, 94, 0.25); color: #dcfce7;",
	},
	"blue": {
		Label:  "Doctrine",
		Swatch: "#3b82f6",
		Light:  "background-color: #bfdbfe; color: #1f2937;",
		Dark:   "background-color: rgba(59, 130, 246, 0.28); color: #dbeafe;",
	},
	"pink": {
		Label:  "Prayer",
		Swatch: "#ec4899",
		Light:  "background-color: #fbcfe8; color: #1f2937;",
		Dark:   "background-color: rgba(236, 72, 153, 0.28); color: #fce7f3;",
	},
}

var CommentaryNames = map[string]string{
	"Barnes":  "Notes on the Old and New Testaments (Barnes) [26 vol.]",
	"Benson":  "Commentary on the Old and New Testaments (Benson) [5 vol.]",
	"BI":      "Biblical Illustrator (Exell) [58 vol.]",
	"Brooks":  "Complete Summary of the Bible (Brooks) [2 vol.]",
	"Calvin":  "John Calvin's Commentaries (Calvin) [22 vol.]",
	"Clarke":  "Commentary on the Bible (Clarke) [6 vol.]",
	"CBSC":    "Cambridge Bible for Schools and Colleges (Cambridge) [57 vol.]",
	"CECNT":   "Critical And Exegetical Commentary on the NT (Meyer) [20 vol.]",
	"CGrk":    "Cambridge Greek Testament for Schools and Colleges (Cambridge) [21 vol.]",
	"CHP":     "Church Pulpit Commentary (Nisbet) [12 vol.]",
	"CPBST":   "College Press Bible Study Textbook Series (College) [59 vol.]",
	"EBC":     "Expositor's Bible Commentary (Nicoll) [49 vol.]",
	"ECER":    "Commentary for English Readers (Ellicott) [8 vol.]",
	"EGNT":    "Expositor's Greek New Testament (Nicoll) [5 vol.]",
	"GCT":     "Greek Testament Commentary (Alford) [4 vol.]",
	"Gill":    "Exposition of the Entire Bible (Gill) [9 vol.]",
	"Henry":   "Exposition of the Old and New Testaments (Henry) [6 vol.]",
	"HH":      "Horæ Homileticæ (Simeon) [21 vol.]",
	"ICCNT":   "International Critical Commentary, NT (1896-1929) [16 vol.]",
	"JFB":     "Jamieson, Fausset, and Brown Commentary (JFB) [6 vol.]",
	"KD":      "Commentary on the Old Testament (Keil & Delitzsch) [10 vol.]",
	"Lange":   "Commentary on the Holy Scriptures: Critical, Doctrinal, and Homiletical (Lange) [25 vol.]",
	"MacL":    "Expositions of Holy Scripture (MacLaren) [32 vol.]",
	"PHC":     "Preacher's Complete Homiletical Commentary (Exell) [37 vol.]",
	"Pulpit":  "Pulpit Commentary (Spence) [23 vol.]",
	"Rob":     "Word Pictures in the New Testament (Robertson) [6 vol.]",
	"Spur":    "Spurgeon's Expositions on the Bible (Spurgeon) [3 vol.]",
	"Vincent": "Word Studies in the New Testament (Vincent) [4 vol.]",
	"Wesley":  "John Wesley's Notes on the Whole Bible (Wesley) [3 vol.]",
	"Whedon":  "Commentary on the Old and New Testaments (Whedon) [14 vol.]",
}

var Topics = map[string]string{
	"HIT": "Hitchcock's New and Complete Analysis of the Bible",
	"NAV": "Nave's Topical Bible",
	"TCR": "Thompson Chain References",
	"TOR": "Torrey's New Topical Textbook",
	"TOP": "Topical Bible",
}

var Dictionaries = map[string]string{
	"AMT": "American Tract Society Dictionary",
	"BBD": "Bridgeway Bible Dictionary",
	"BMC": "Freeman's Handbook of Bible Manners and Customs",
	"BUC": "Buck's A Theological Dictionary",
	"CBA": "Companion Bible Appendices",
	"DRE": "Dictionary Of Religion And Ethics",
	"EAS": "Easton's Illustrated Bible Dictionary",
	"FAU": "Fausset's Bible Dictionary",
	"FOS": "Bullinger's Figures of Speech",
	"HBN": "Hitchcock's Bible Names Dictionary",
	"MOR": "Morrish's Concise Bible Dictionary",
	"PMD": "Poor Man's Dictionary",
	"SBD": "Smith's Bible Dictionary",
	"USS": "Annals of the World",
	"VNT": "Vine's Expository Dictionary of New Testament Words",
}

var Encyclopedias = map[string]string{
	"DAC": "Hasting's Dictionary of the Apostolic Church",
	"DCG": "Hasting's Dictionary Of Christ And The Gospels",
	"HAS": "Hasting's Dictionary of the Bible",
	"ISB": "International Standard Bible Encyclopedia",
	"KIT": "Kitto's Cyclopedia of Biblical Literature",
	"MSC": "McClintock & Strong's Cyclopedia of Biblical Literature",
}

type ResourceEntry struct {
	Abb   string `json:"abb"`
	Title string `json:"title"`
	Path  string `json:"path"`
}

// ScreenPos is a button's distance from the lower right of the window.
type ScreenPos struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type UserSettings struct {
	FontSize                   int               `json:"font_size"`
	LineHeight                 float64           `json:"line_height"`
	MaxReadingWidth            int               `json:"max_reading_width"`
	PrimaryColor               string            `json:"primary_color"`
	SecondaryColor             string            `json:"secondary_color"`
	NegativeColor              string            `json:"negative_color"`
	HighlightLabels            map[string]string `json:"highlight_labels,omitempty"`
	Avatar                     string            `json:"avatar"`
	CustomToken                string            `json:"custom_token"`
	PrimaryBible               string            `json:"primary_bible"`
	SecondaryBible             string            `json:"secondary_bible"`
	FavoriteCommentary         string            `json:"favorite_commentary"`
	FavoriteCommentaries       []string          `json:"favorite_commentaries"`
	FavoriteTool               string            `json:"favorite_tool"`
	FavoriteEncyclopedia       string            `json:"favorite_encyclopedia"`
	FavoriteBook               string            `json:"favorite_book"`
	FavoriteLexicon            string            `json:"favorite_lexicon"`
	HebrewLexicon              string            `json:"hebrew_lexicon"`
	GreekLexicon               string            `json:"greek_lexicon"`
	OpbOtTrans1                string            `json:"opb_ot_trans1"`
	OpbOtTrans2                string            `json:"opb_ot_trans2"`
	OpbNtTrans1                string            `json:"opb_nt_trans1"`
	OpbNtTrans2                string            `json:"opb_nt_trans2"`
	OdbOtTrans                 string            `json:"odb_ot_trans"`
	OdbNtTrans                 string            `json:"odb_nt_trans"`
	ArlxxParTrans1             string            `json:"arlxx_par_trans1"`
	ArlxxParTrans2             string            `json:"arlxx_par_trans2"`
	ArlxxParATrans1            string            `json:"arlxx_par_a_trans1"`
	ArlxxParATrans2            string            `json:"arlxx_par_a_trans2"`
	VerseComparisonMode        string            `json:"verse_comparison_mode"`
	VerseComparisonBibles      []string          `json:"verse_comparison_bibles"`
	ChapterComparisonMode      string            `json:"chapter_comparison_mode"`
	ChapterComparisonBibles    []string          `json:"chapter_comparison_bibles"`
	CompareChapterVerseByVerse bool              `json:"compare_chapter_verse_by_verse"`
	CompareChapterDiff         bool              `json:"compare_chapter_diff"`
	MultitoolLast              any               `json:"multitool_last"`
	MultitoolCustomPresets     map[string]any    `json:"multitool_custom_presets"`
	MultitoolCols              int               `json:"multitool_cols"`
	MultitoolHeightScale       float64           `json:"multitool_height_scale"`
	Bookmarks                  []map[string]any  `json:"bookmarks"`
	ReadingHistory             []map[string]any  `json:"reading_history"`
	VerseHighlights            map[string]string `json:"verse_highlights"`
	ReadingPlanCompleted       []int             `json:"reading_plan_completed"`
	AiBackend                  string            `json:"ai_backend"`
	AiModel                    string            `json:"ai_model"`
	WorkspaceBackend           string            `json:"workspace_backend"`
	ApiEndpoint                string            `json:"api_endpoint"`
	ApiKey                     string            `json:"api_key"`
	RemoteAgentURL             string            `json:"remote_agent_url"`
	RemoteAgentToken           string            `json:"remote_agent_token"`
	UiLanguage                 string            `json:"ui_language"`
	DarkMode                   bool              `json:"dark_mode"`
	HoverTooltip               bool              `json:"hover_tooltip"`
	LxxPairMinConf             int               `json:"lxx_pair_min_conf"`
	LxxShowMappedWords         bool              `json:"lxx_show_mapped_words"`
	ReverseInterlinear         bool              `json:"reverse_interlinear"`
	BiggerInterlinear          bool              `json:"bigger_interlinear"`
	ShowAhgbBibles             bool              `json:"show_ahgb_bibles"`
	ShowArlxxBibles            bool              `json:"show_arlxx_bibles"`
	ShowArlxxABibles           bool              `json:"show_arlxx_a_bibles"`
	Notes                      bool              `json:"notes"`
	Sync                       bool              `json:"sync"`
	BibleTargetArea            int               `json:"bible_target_area"`
	SearchCaseSensitivity      bool              `json:"search_case_sensitivity"`
	SearchMode                 int               `json:"search_mode"`
	TopSimilarEntries          int               `json:"top_similar_entries"`
	TopSimilarVerses           int               `json:"top_similar_verses"`
	DefaultNumberOfTabs1       int               `json:"default_number_of_tabs1"`
	DefaultNumberOfTabs2       int               `json:"default_number_of_tabs2"`
	LayoutSwapButton           bool              `json:"layout_swap_button"`
	LayoutSwapButtonPos        *ScreenPos        `json:"layout_swap_button_pos,omitempty"`
	BibleSelectButton          bool              `json:"bible_select_button"`
	BibleSelectButtonPos       *ScreenPos        `json:"bible_select_button_pos,omitempty"`
	SelectionActionBar         bool              `json:"selection_action_bar"`
	EnglishAccent              string            `json:"english_accent"`
	ChineseAccent              string            `json:"chinese_accent"`
	ShowTabs                   bool              `json:"show_tabs"`
	ShowFocusButton            bool              `json:"show_focus_button"`
	CheckLibraryOnLaunch       bool              `json:"check_library_on_launch"`
	CheckAppOnLaunch           bool              `json:"check_app_on_launch"`
	LoopAudio                  bool              `json:"loop_audio"`
	LoopPodcast                bool              `json:"loop_podcast"`
	KeepAudioPlaying           bool              `json:"keep_audio_playing"`
	MediaRate                  float64           `json:"media_rate"`
	PromptEngineering          bool              `json:"prompt_engineering"`
	UseAgent                   bool              `json:"use_agent"`
	AutoScroll                 bool              `json:"auto_scroll"`
	AutoToolSelection          bool              `json:"auto_tool_selection"`
	ChatModeReview             bool              `json:"chat_mode_review"`
	MaxTokens                  int               `json:"max_tokens"`
	Temperature                float64           `json:"temperature"`
	Layout                     int               `json:"layout"` // 1=Bible, 2=Both, 3=Tools
	DataDirOverride            string            `json:"data_dir_override"`
	DeveloperDataToken         string            `json:"developer_data_token"`
	ReplaceAudio               bool              `json:"replace_audio"`
	EnableLocalHTTPAPI         bool              `json:"enable_local_http_api"`
	HTTPPort                   int               `json:"http_port"`
	VersesLimit                int               `json:"verses_limit"`
	CacheBibleSearch           bool              `json:"cache_bible_search"`
	SimpleBibleMenu            bool              `json:"simple_bible_menu"`
	CompareChapterInBibleArea  bool              `json:"compare_chapter_in_bible_area"`
	DefaultTool                string            `json:"default_tool"`
	GoogleClientID             string            `json:"google_client_id"`
	GoogleClientSecret         string            `json:"google_client_secret"`
	GoogleRedirectURI          string            `json:"google_redirect_uri"`
	OllamaServer               string            `json:"ollama_server"`
	Shortcuts                  map[string]string `json:"shortcuts"`
	TabsState                  map[string]any    `json:"tabs_state"`
}

func DefaultUserSettings() UserSettings {
	return UserSettings{
		FontSize:                100,
		LineHeight:              1.6,
		MaxReadingWidth:         0,
		PrimaryColor:            "#827e67",
		SecondaryColor:          "#b8b158",
		NegativeColor:           "#ff384f",
		PrimaryBible:            "NET",
		SecondaryBible:          "KJV",
		FavoriteCommentary:      "AIC",
		FavoriteCommentaries:    []string{},
		FavoriteTool:            "Xrefs",
		FavoriteEncyclopedia:    "ISB",
		FavoriteLexicon:         "Morphology",
		HebrewLexicon:           "TBESH",
		GreekLexicon:            "TBESG",
		OpbOtTrans1:             "KJV",
		OpbOtTrans2:             "NET",
		OpbNtTrans1:             "KJV",
		OpbNtTrans2:             "NET",
		OdbOtTrans:              "NET",
		OdbNtTrans:              "NET",
		ArlxxParTrans1:          "ABT-LXX-L",
		ArlxxParTrans2:          "ABT-LXX",
		ArlxxParATrans1:         "ABT-LXX-L-a",
		ArlxxParATrans2:         "ABT-LXX-a",
		VerseComparisonMode:     "default",
		VerseComparisonBibles:   []string{},
		ChapterComparisonMode:   "default",
		ChapterComparisonBibles: []string{},
		MultitoolCustomPresets:  map[string]any{},
		MultitoolCols:           2,
		MultitoolHeightScale:    1.0,
		Bookmarks:               []map[string]any{},
		ReadingHistory:          []map[string]any{},
		VerseHighlights:         map[string]string{},
		ReadingPlanCompleted:    []int{},
		AiBackend:               "openai",
		AiModel:                 "",
		WorkspaceBackend:        "agy",
		UiLanguage:              "eng",
		DarkMode:                true,
		HoverTooltip:            false,
		LxxPairMinConf:          50,
		LxxShowMappedWords:      false,
		ReverseInterlinear:      false,
		BiggerInterlinear:       false,
		ShowAhgbBibles:          true,
		ShowArlxxBibles:         false,
		ShowArlxxABibles:        false,
		Notes:                   true,
		Sync:                    true,
		SearchMode:              1,
		TopSimilarEntries:       20,
		TopSimilarVerses:        20,
		DefaultNumberOfTabs1:    3,
		DefaultNumberOfTabs2:    3,
		LayoutSwapButton:        false,
		BibleSelectButton:       false,
		SelectionActionBar:      true,
		ShowTabs:                true,
		ShowFocusButton:         true,
		CheckLibraryOnLaunch:    true,
		CheckAppOnLaunch:        true,
		LoopAudio:               true,
		LoopPodcast:             true,
		KeepAudioPlaying:        false,
		MediaRate:               1,
		PromptEngineering:       true,
		UseAgent:                true,
		AutoScroll:              true,
		MaxTokens:               8192,
		Temperature:             0.3,
		Layout:                  2,
		EnableLocalHTTPAPI:      false,
		HTTPPort:                33355,
		VersesLimit:             2000,
		CacheBibleSearch:        true,
		SimpleBibleMenu:         true,
		DefaultTool:             "Agents",
		Shortcuts:               map[string]string{},
		TabsState:               map[string]any{},
	}
}

type Manager struct {
	mu           sync.RWMutex
	UserDir      string
	DataDir      string
	CustomDir    string
	NotesDir     string
	SettingsPath string
	Settings     UserSettings

	Bibles             map[string]ResourceEntry
	BiblesCustom       map[string]ResourceEntry
	Clauses            map[string]string
	ClausesCustom      map[string]string
	ClausesLXX         map[string]string
	Commentaries       map[string]ResourceEntry
	CommentariesCustom map[string]ResourceEntry
	Lexicons           map[string]string
	LexiconsCustom     map[string]string
	Audio              map[string]string
	AudioCustom        map[string]string
	Podcasts           map[string]string
}

func NewManager() *Manager {
	userDir := strings.TrimSpace(os.Getenv("BIBLEMATE_HOME"))
	if userDir == "" {
		home, _ := os.UserHomeDir()
		userDir = filepath.Join(home, "biblemate")
	}
	return NewManagerWithBaseDir(userDir)
}

func NewManagerWithBaseDir(userDir string) *Manager {
	dataDir := filepath.Join(userDir, "data")
	customDir := filepath.Join(userDir, "data_custom")
	notesDir := filepath.Join(userDir, "notes")
	_ = os.MkdirAll(userDir, 0755)
	_ = os.MkdirAll(filepath.Join(dataDir, "bibles"), 0755)
	_ = os.MkdirAll(filepath.Join(dataDir, "audio", "bibles"), 0755)
	_ = os.MkdirAll(customDir, 0755)
	_ = os.MkdirAll(notesDir, 0755)

	m := &Manager{
		UserDir:            userDir,
		DataDir:            dataDir,
		CustomDir:          customDir,
		NotesDir:           notesDir,
		SettingsPath:       filepath.Join(userDir, "biblematedesktop.json"),
		Settings:           DefaultUserSettings(),
		Bibles:             map[string]ResourceEntry{},
		BiblesCustom:       map[string]ResourceEntry{},
		Clauses:            map[string]string{},
		ClausesCustom:      map[string]string{},
		ClausesLXX:         map[string]string{},
		Commentaries:       map[string]ResourceEntry{},
		CommentariesCustom: map[string]ResourceEntry{},
		Lexicons:           map[string]string{},
		LexiconsCustom:     map[string]string{},
		Audio:              map[string]string{},
		AudioCustom:        map[string]string{},
		Podcasts:           map[string]string{},
	}
	m.LoadSettings()
	if m.Settings.DataDirOverride != "" {
		if info, err := os.Stat(m.Settings.DataDirOverride); err == nil && info.IsDir() {
			m.DataDir = m.Settings.DataDirOverride
		}
	}
	m.ScanResources()
	return m
}

func (m *Manager) LoadSettings() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if raw, err := os.ReadFile(m.SettingsPath); err == nil {
		_ = json.Unmarshal(raw, &m.Settings)
		fillMissingMenuToggles(raw, &m.Settings)
		sanitizeBibleFields(&m.Settings)
	} else {
		_ = m.saveSettingsLocked()
	}
}

// bibleCode reads a version abbreviation out of a saved Bible field.
// An older version menu stored the whole group, so history could keep
// {"label":"Original languages","options":[{"value":"OLB"}]} and the row
// then opened as "[object Object]".
func bibleCode(v any) string {
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t)
	case map[string]any:
		if s, ok := t["value"].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
		opts, _ := t["options"].([]any)
		for _, opt := range opts {
			if code := bibleCode(opt); code != "" {
				return code
			}
		}
	}
	return ""
}

// RenameBible maps the retired original-language names onto the readers that
// now keep their own verse text. OHGB and OHGBi are not opened as databases.
func RenameBible(abb string) string {
	switch strings.TrimSpace(abb) {
	case "ORB", "OHGB":
		return "AHGB"
	case "OIB", "OHGBi":
		return "AHGB-Int"
	case "OPB":
		return "AHGB-Par"
	case "ODB":
		return "AHGB-Dis"
	case "OLB":
		return "AHGB-Lin"
	case "LXX":
		return "ARLXX"
	case "LXX-a":
		return "ARLXX-a"
	case "LXX-int", "LXX-Int", "ARLXX-int":
		return "ARLXX-Int"
	case "LXX-int-a", "LXX-Int-a", "ARLXX-int-a":
		return "ARLXX-Int-a"
	case "ARLXX-par":
		return "ARLXX-Par"
	case "ARLXX-par-a":
		return "ARLXX-Par-a"
	default:
		return strings.TrimSpace(abb)
	}
}

// IsOriginalReader reports a Hebrew and Greek reader stored under data/original.
func IsOriginalReader(abb string) bool {
	switch RenameBible(abb) {
	case "AHGB", "AHGB-Int", "AHGB-Par", "AHGB-Dis", "AHGB-Lin":
		return true
	default:
		return false
	}
}

// IsSeptuagintReader reports an Accord Rahlfs Septuagint file in data/original.
func IsSeptuagintReader(abb string) bool {
	switch RenameBible(abb) {
	case "ARLXX", "ARLXX-a", "ARLXX-Int", "ARLXX-Int-a", "ARLXX-Par", "ARLXX-Par-a":
		return true
	default:
		return false
	}
}

// SeptuagintAudioModule is the verse-audio folder for a Septuagint reader.
// The audio libraries are still named LXX and LXX-a. LXX1 uses the main
// recording and LXX2 uses the alternate recording.
func SeptuagintAudioModule(abb string) string {
	switch strings.ToLower(strings.TrimSpace(abb)) {
	case "lxx1", "lxx1i":
		return "LXX"
	case "lxx2", "lxx2i":
		return "LXX-a"
	}
	if !IsSeptuagintReader(abb) {
		return ""
	}
	if strings.HasSuffix(strings.ToLower(RenameBible(abb)), "-a") {
		return "LXX-a"
	}
	return "LXX"
}

// LiteralSeptuagint pairs the literal English Septuagint with its recording.
// The Bible file is ABT-LXX-L. The audio folder is ABT-LXX-literal.
func LiteralSeptuagint(abb string) (audio, text string, ok bool) {
	switch strings.TrimSpace(abb) {
	case "ABT-LXX-L", "ABT-LXX-literal":
		return "ABT-LXX-literal", "ABT-LXX-L", true
	case "ABT-LXX-L-a", "ABT-LXX-literal-a":
		return "ABT-LXX-literal-a", "ABT-LXX-L-a", true
	default:
		return "", "", false
	}
}

// IsOriginalChapter reports a chapter whose HTML lives in data/original.
func IsOriginalChapter(abb string) bool {
	return IsOriginalReader(abb) || IsSeptuagintReader(abb)
}

func renameBibleList(list []string) []string {
	if list == nil {
		return nil
	}
	out := make([]string, len(list))
	for i, name := range list {
		out[i] = RenameBible(name)
	}
	return out
}

func renameBibleLabel(label, code string) string {
	if strings.Contains(label, "[object Object]") {
		return strings.Replace(label, "[object Object]", code, 1)
	}
	for _, pair := range [][2]string{
		{"OHGBi", "AHGB-Int"},
		{"OHGB", "AHGB"},
		{"ORB", "AHGB"},
		{"OIB", "AHGB-Int"},
		{"OPB", "AHGB-Par"},
		{"ODB", "AHGB-Dis"},
		{"OLB", "AHGB-Lin"},
		{"LXX-int-a", "ARLXX-Int-a"},
		{"LXX-int", "ARLXX-Int"},
		{"LXX-a", "ARLXX-a"},
		{"LXX", "ARLXX"},
	} {
		if label == pair[0] || strings.HasPrefix(label, pair[0]+" ") {
			return pair[1] + label[len(pair[0]):]
		}
	}
	return label
}

func fixBibleRow(row map[string]any) {
	code := RenameBible(bibleCode(row["bible"]))
	if code != "" {
		row["bible"] = code
	}
	if title, ok := row["title"].(string); ok && IsOriginalReader(title) {
		row["title"] = RenameBible(title)
	}
	if code == "" {
		return
	}
	if label, ok := row["label"].(string); ok {
		row["label"] = renameBibleLabel(label, code)
	}
}

// fillMissingMenuToggles turns AHGB on when a saved file has no choice yet.
// A bool that is absent unmarshals as false, which would hide that group.
// ARLXX and ARLXX-a stay off until a saved true turns them on.
// Sync stays on until a saved false turns it off.
func fillMissingMenuToggles(raw []byte, s *UserSettings) {
	var present map[string]json.RawMessage
	if json.Unmarshal(raw, &present) != nil {
		return
	}
	if _, ok := present["show_ahgb_bibles"]; !ok {
		s.ShowAhgbBibles = true
	}
	if _, ok := present["sync"]; !ok {
		s.Sync = true
	}
	if _, ok := present["show_tabs"]; !ok {
		s.ShowTabs = true
	}
}

func sanitizeBibleFields(s *UserSettings) {
	if s.ArlxxParTrans1 == "" && s.ArlxxParTrans2 == "" || s.ArlxxParTrans1 == "ABT-LXX" && s.ArlxxParTrans2 == "ABT-LXX-L" {
		s.ArlxxParTrans1 = "ABT-LXX-L"
		s.ArlxxParTrans2 = "ABT-LXX"
	}
	if s.ArlxxParTrans1 == "" {
		s.ArlxxParTrans1 = "ABT-LXX-L"
	}
	if s.ArlxxParTrans2 == "" {
		s.ArlxxParTrans2 = "ABT-LXX"
	}
	if s.ArlxxParATrans1 == "" && s.ArlxxParATrans2 == "" || s.ArlxxParATrans1 == "ABT-LXX-a" && s.ArlxxParATrans2 == "ABT-LXX-L-a" {
		s.ArlxxParATrans1 = "ABT-LXX-L-a"
		s.ArlxxParATrans2 = "ABT-LXX-a"
	}
	if s.ArlxxParATrans1 == "" {
		s.ArlxxParATrans1 = "ABT-LXX-L-a"
	}
	if s.ArlxxParATrans2 == "" {
		s.ArlxxParATrans2 = "ABT-LXX-a"
	}
	s.PrimaryBible = RenameBible(s.PrimaryBible)
	s.SecondaryBible = RenameBible(s.SecondaryBible)
	s.VerseComparisonBibles = renameBibleList(s.VerseComparisonBibles)
	s.ChapterComparisonBibles = renameBibleList(s.ChapterComparisonBibles)
	for _, row := range s.ReadingHistory {
		fixBibleRow(row)
	}
	for _, row := range s.Bookmarks {
		fixBibleRow(row)
	}
	if s.TabsState == nil {
		return
	}
	for _, key := range []string{"area1", "area2"} {
		tabs, ok := s.TabsState[key].([]any)
		if !ok {
			continue
		}
		for _, tab := range tabs {
			if row, ok := tab.(map[string]any); ok {
				fixBibleRow(row)
			}
		}
	}
}

func (m *Manager) SaveSettings(s UserSettings) error {
	sanitizeBibleFields(&s)
	m.mu.Lock()
	defer m.mu.Unlock()
	s = keepGoogleCreds(m.SettingsPath, m.Settings, s)
	m.Settings = s
	if s.DataDirOverride != "" {
		if info, err := os.Stat(s.DataDirOverride); err == nil && info.IsDir() {
			m.DataDir = s.DataDirOverride
		}
	}
	return m.saveSettingsLocked()
}

func (m *Manager) saveSettingsLocked() error {
	raw, err := json.MarshalIndent(m.Settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.SettingsPath, raw, 0644)
}

func (m *Manager) GetSettings() UserSettings {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.Settings
}

// GoogleCredsFromFile reads the client id and secret saved in the settings file.
// A settings window that is already open may not have the values typed into the file.
func (m *Manager) GoogleCredsFromFile() (string, string) {
	raw, err := os.ReadFile(m.SettingsPath)
	if err != nil {
		return "", ""
	}
	var disk UserSettings
	if json.Unmarshal(raw, &disk) != nil {
		return "", ""
	}
	return strings.TrimSpace(disk.GoogleClientID), strings.TrimSpace(disk.GoogleClientSecret)
}

// GoogleRedirectFromFile reads a loopback redirect saved beside the client id.
func (m *Manager) GoogleRedirectFromFile() string {
	raw, err := os.ReadFile(m.SettingsPath)
	if err != nil {
		return ""
	}
	var disk UserSettings
	if json.Unmarshal(raw, &disk) != nil {
		return ""
	}
	return strings.TrimSpace(disk.GoogleRedirectURI)
}

// keepGoogleCreds keeps a credential that this process never loaded.
// Clearing a value that is already in memory is saved as empty.
func keepGoogleCreds(path string, current, next UserSettings) UserSettings {
	diskID, diskSecret, diskRedirect := "", "", ""
	if raw, err := os.ReadFile(path); err == nil {
		var disk UserSettings
		if json.Unmarshal(raw, &disk) == nil {
			diskID = strings.TrimSpace(disk.GoogleClientID)
			diskSecret = strings.TrimSpace(disk.GoogleClientSecret)
			diskRedirect = strings.TrimSpace(disk.GoogleRedirectURI)
		}
	}
	if strings.TrimSpace(next.GoogleClientID) == "" && strings.TrimSpace(current.GoogleClientID) == "" {
		next.GoogleClientID = diskID
	}
	if strings.TrimSpace(next.GoogleClientSecret) == "" && strings.TrimSpace(current.GoogleClientSecret) == "" {
		next.GoogleClientSecret = diskSecret
	}
	if strings.TrimSpace(next.GoogleRedirectURI) == "" && strings.TrimSpace(current.GoogleRedirectURI) == "" {
		next.GoogleRedirectURI = diskRedirect
	}
	return next
}

var skipOrigBiblesRe = regexp.MustCompile(`(MOB|MIB|MAB|MTB|MPB)\.bible$`)

func (m *Manager) ScanResources() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.Bibles = scanBibles(filepath.Join(m.DataDir, "bibles"))
	m.BiblesCustom = scanBibles(filepath.Join(m.CustomDir, "bibles"))
	m.Clauses = scanExtMap(filepath.Join(m.DataDir, "clauses"), ".clause")
	m.ClausesCustom = scanExtMap(filepath.Join(m.CustomDir, "clauses"), ".clause")
	m.ClausesLXX = scanExtMap(filepath.Join(m.DataDir, "clauses_lxx"), ".clause")
	m.Commentaries = scanCommentaries(filepath.Join(m.DataDir, "commentaries"))
	m.CommentariesCustom = scanCommentaries(filepath.Join(m.CustomDir, "commentaries"))
	m.Lexicons = scanExtMap(filepath.Join(m.DataDir, "lexicons"), ".lexicon")
	m.LexiconsCustom = scanExtMap(filepath.Join(m.CustomDir, "lexicons"), ".lexicon")
	m.Audio = scanAudio(filepath.Join(m.DataDir, "audio", "bibles"))
	m.AudioCustom = scanAudio(filepath.Join(m.CustomDir, "audio", "bibles"))
	m.Podcasts = scanPodcasts(filepath.Join(m.DataDir, "podcast"))
}

func scanBibles(dir string) map[string]ResourceEntry {
	out := map[string]ResourceEntry{}
	add := func(f string) {
		if skipOrigBiblesRe.MatchString(f) {
			return
		}
		info, err := os.Stat(f)
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return
		}
		abb := strings.TrimSuffix(filepath.Base(f), ".bible")
		title := getBibleTitle(f, abb)
		out[abb] = ResourceEntry{Abb: abb, Title: title, Path: f}
	}
	// A copy under others fills in when the main file is missing or empty.
	// A real file in the main folder replaces that copy.
	others, _ := filepath.Glob(filepath.Join(dir, "others", "*.bible"))
	for _, f := range others {
		add(f)
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.bible"))
	if err != nil {
		return out
	}
	for _, f := range files {
		add(f)
	}
	return out
}

func getBibleTitle(dbPath, fallback string) string {
	conn, err := db.OpenReadOnly(dbPath)
	if err != nil {
		return fallback
	}
	var title string
	if err := conn.QueryRow("SELECT Title FROM Details LIMIT 1").Scan(&title); err != nil {
		return fallback
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return fallback
	}
	return title
}

func scanCommentaries(dir string) map[string]ResourceEntry {
	out := map[string]ResourceEntry{}
	files, err := filepath.Glob(filepath.Join(dir, "*.commentary"))
	if err != nil {
		return out
	}
	for _, f := range files {
		base := filepath.Base(f)
		if len(base) <= len(".commentary")+1 {
			continue
		}
		if info, statErr := os.Stat(f); statErr != nil || info.Size() == 0 {
			continue
		}
		abb := strings.TrimSuffix(base[1:], ".commentary")
		title := CommentaryNames[abb]
		if title == "" {
			if conn, err := db.OpenReadOnly(f); err == nil {
				_ = conn.QueryRow("SELECT Title FROM Details LIMIT 1").Scan(&title)
			}
		}
		if title == "" {
			title = abb
		}
		out[abb] = ResourceEntry{Abb: abb, Title: title, Path: f}
	}
	return out
}

func scanExtMap(dir, ext string) map[string]string {
	out := map[string]string{}
	files, err := filepath.Glob(filepath.Join(dir, "*"+ext))
	if err != nil {
		return out
	}
	for _, f := range files {
		abb := strings.TrimSuffix(filepath.Base(f), ext)
		out[abb] = f
	}
	return out
}

func scanAudio(dir string) map[string]string {
	out := map[string]string{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "BHS5" || e.Name() == "OGNT" {
			continue
		}
		out[e.Name()] = filepath.Join(dir, e.Name(), "default")
	}
	return out
}

func scanPodcasts(dir string) map[string]string {
	out := map[string]string{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	for _, e := range entries {
		if e.IsDir() {
			out[e.Name()] = filepath.Join(dir, e.Name())
		}
	}
	return out
}

func (m *Manager) IsCustomAuthorized() bool {
	return true // Desktop owner has direct local access to data_custom
}

func (m *Manager) GetBibleVersionList(custom bool) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	set := map[string]bool{}
	for _, orig := range []string{"AHGB", "AHGB-Int", "AHGB-Par", "AHGB-Dis", "AHGB-Lin", "ARLXX", "ARLXX-a", "ARLXX-Int", "ARLXX-Int-a", "ARLXX-Par", "ARLXX-Par-a"} {
		if _, err := os.Stat(m.GetOriginalDBPath(orig)); err == nil {
			set[orig] = true
		}
	}
	for k := range m.Bibles {
		if IsOriginalReader(k) {
			continue
		}
		set[k] = true
	}
	if custom {
		for k := range m.BiblesCustom {
			if IsOriginalReader(k) {
				continue
			}
			set[k] = true
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (m *Manager) GetBiblePath(abb string, custom bool) string {
	switch abb {
	case "BHS5", "OGNT":
		abb = "AHGB"
	default:
		abb = RenameBible(abb)
	}
	if _, text, ok := LiteralSeptuagint(abb); ok {
		abb = text
	}
	switch abb {
	case "AHGB", "AHGB-Int", "AHGB-Par", "AHGB-Dis", "AHGB-Lin":
		p := m.GetOriginalDBPath(abb)
		if _, err := os.Stat(p); err == nil {
			return p
		}
		return ""
	case "ARLXX", "ARLXX-a", "ARLXX-Int", "ARLXX-Int-a", "ARLXX-Par", "ARLXX-Par-a":
		p := m.GetOriginalDBPath(abb)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if custom {
		if e, ok := m.BiblesCustom[abb]; ok {
			return e.Path
		}
	}
	if e, ok := m.Bibles[abb]; ok {
		return e.Path
	}
	return ""
}

func (m *Manager) GetOriginalDBPath(abb string) string {
	return filepath.Join(m.DataDir, "original", abb+".bible")
}

func (m *Manager) GetBibleVersionName(abb string, custom bool) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if custom {
		if e, ok := m.BiblesCustom[abb]; ok {
			return e.Title
		}
	}
	if e, ok := m.Bibles[abb]; ok {
		return e.Title
	}
	if title := getBibleTitle(m.GetOriginalDBPath(abb), ""); title != "" {
		return title
	}
	switch abb {
	case "ARLXX":
		return "Accord Rahlfs Septuagint"
	case "ARLXX-a":
		return "Accord Rahlfs Septuagint [alternate]"
	case "ARLXX-Int":
		return "Accord Rahlfs Septuagint (Interlinear Edition)"
	case "ARLXX-Int-a":
		return "Accord Rahlfs Septuagint [alternate] (Interlinear Edition)"
	case "ARLXX-Par":
		return "Accord Rahlfs Septuagint (Parallel Edition)"
	case "ARLXX-Par-a":
		return "Accord Rahlfs Septuagint [alternate] (Parallel Edition)"
	}
	return abb
}

func (m *Manager) GetClauseVersionList(custom bool) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	set := map[string]bool{}
	for k := range m.Clauses {
		set[k] = true
	}
	if custom {
		for k := range m.ClausesCustom {
			set[k] = true
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (m *Manager) LXXClauseLists() (main []string, alternate []string) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for name := range m.ClausesLXX {
		if strings.HasSuffix(strings.ToLower(name), "-a") {
			alternate = append(alternate, name)
		} else {
			main = append(main, name)
		}
	}
	sort.Strings(main)
	sort.Strings(alternate)
	return main, alternate
}

func (m *Manager) GetLXXClausePath(abb string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.ClausesLXX[abb]
}

func (m *Manager) GetClausePath(abb string, custom bool) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if custom {
		if p, ok := m.ClausesCustom[abb]; ok {
			return p
		}
	}
	return m.Clauses[abb]
}

// ClausePathOr returns the clause file for abb. When that Bible has no clause
// file, it returns the fallback file, matching the web parallel reader.
func (m *Manager) ClausePathOr(abb, fallback string, custom bool) string {
	if p := m.GetClausePath(abb, custom); p != "" {
		return p
	}
	return m.GetClausePath(fallback, custom)
}

func (m *Manager) GetCommentaryList(custom bool) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	set := map[string]bool{}
	for k := range m.Commentaries {
		set[k] = true
	}
	if custom {
		for k := range m.CommentariesCustom {
			set[k] = true
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (m *Manager) GetCommentaryPath(abb string, custom bool) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if custom {
		if e, ok := m.CommentariesCustom[abb]; ok {
			return e.Path
		}
	}
	if e, ok := m.Commentaries[abb]; ok {
		return e.Path
	}
	return ""
}

func (m *Manager) GetCommentaryName(abb string, custom bool) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if custom {
		if e, ok := m.CommentariesCustom[abb]; ok {
			return e.Title
		}
	}
	if e, ok := m.Commentaries[abb]; ok {
		return e.Title
	}
	return abb
}

func (m *Manager) GetLexiconList(custom bool) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	set := map[string]bool{}
	for k := range m.Lexicons {
		set[k] = true
	}
	if custom {
		for k := range m.LexiconsCustom {
			set[k] = true
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (m *Manager) GetLexiconPath(abb string, custom bool) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if custom {
		if p, ok := m.LexiconsCustom[abb]; ok {
			return p
		}
	}
	return m.Lexicons[abb]
}

func (m *Manager) DiscoverBooks(custom bool) map[string]string {
	books := map[string]string{}
	scanDir := func(dir string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".book") {
				continue
			}
			if name == "Bible_Promises.book" || name == "Harmonies_and_Parallels.book" {
				continue
			}
			books[strings.TrimSuffix(name, ".book")] = filepath.Join(dir, name)
		}
	}
	scanDir(filepath.Join(m.DataDir, "books"))
	if custom {
		scanDir(filepath.Join(m.CustomDir, "books"))
	}
	return books
}

// ReferenceBookNames lists the reference books on disk, in alphabetical order.
func (m *Manager) ReferenceBookNames(custom bool) []string {
	booksMap := m.DiscoverBooks(custom)
	bookNames := make([]string, 0, len(booksMap))
	for k := range booksMap {
		bookNames = append(bookNames, k)
	}
	sort.Slice(bookNames, func(i, j int) bool {
		return strings.ToLower(bookNames[i]) < strings.ToLower(bookNames[j])
	})
	return bookNames
}

func (m *Manager) ResolveDB(filename string, custom bool) string {
	if custom {
		p := filepath.Join(m.CustomDir, filename)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return filepath.Join(m.DataDir, filename)
}

func (m *Manager) GetDefaultBible(lang string) string {
	switch lang {
	case "tc":
		return "CUV"
	case "sc":
		return "CUVs"
	default:
		return "NET"
	}
}
