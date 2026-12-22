package tts

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

type SpeakResult struct {
	Mode        string `json:"mode"`                  // "wav", "native", "web", "error"
	AudioBase64 string `json:"audioBase64,omitempty"` // WAV payload when mode == "wav"
	Lang        string `json:"lang,omitempty"`        // "en-US" or "en-GB"
	Engine      string `json:"engine,omitempty"`      // "piper", "say", "espeak-ng", "spd-say", "web"
	Voice       string `json:"voice,omitempty"`
	Error       string `json:"error,omitempty"`
}

var (
	activeMu  sync.Mutex
	activeCmd *exec.Cmd

	macVoicesOnce sync.Once
	macVoices     map[string]string // voice name -> locale (e.g. "Daniel" -> "en_GB")
)

func normalizeAccent(accent string) (string, string) {
	if strings.EqualFold(strings.TrimSpace(accent), "british") {
		return "british", "en-GB"
	}
	return "american", "en-US"
}

func stopActiveNative() {
	activeMu.Lock()
	defer activeMu.Unlock()
	if activeCmd != nil && activeCmd.Process != nil {
		_ = activeCmd.Process.Kill()
		activeCmd = nil
	}
}

func startNative(cmd *exec.Cmd) error {
	stopActiveNative()
	if err := cmd.Start(); err != nil {
		return err
	}
	activeMu.Lock()
	activeCmd = cmd
	activeMu.Unlock()
	go func(c *exec.Cmd) {
		_ = c.Wait()
		activeMu.Lock()
		if activeCmd == c {
			activeCmd = nil
		}
		activeMu.Unlock()
	}(cmd)
	return nil
}

func isHiddenOrMacOSMeta(name string) bool {
	return name == "__MACOSX" || strings.HasPrefix(name, ".")
}

func withBinDirEnv(cmd *exec.Cmd, binPath string) {
	if resolved, err := filepath.EvalSymlinks(binPath); err == nil && resolved != "" {
		binPath = resolved
	}
	dir := filepath.Dir(binPath)
	cmd.Dir = dir
	if runtime.GOOS == "linux" {
		parts := []string{dir}
		if siblingLib := filepath.Join(filepath.Dir(dir), "lib"); dirExists(siblingLib) {
			parts = append(parts, siblingLib)
		}
		if cur := os.Getenv("LD_LIBRARY_PATH"); cur != "" {
			parts = append(parts, cur)
		}
		newVal := "LD_LIBRARY_PATH=" + strings.Join(parts, ":")
		env := os.Environ()
		replaced := false
		for i, kv := range env {
			if strings.HasPrefix(kv, "LD_LIBRARY_PATH=") {
				env[i] = newVal
				replaced = true
				break
			}
		}
		if !replaced {
			env = append(env, newVal)
		}
		cmd.Env = env
	}
}

func dirExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

func isPiperTTSBinary(path string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--help")
	withBinDirEnv(cmd, path)
	out, err := cmd.CombinedOutput()
	if err != nil && len(out) == 0 {
		return false
	}
	return strings.Contains(string(out), "--model")
}

func findPiperBinary(dirs []string) string {
	names := []string{"piper", "piper-tts"}
	if runtime.GOOS == "windows" {
		names = []string{"piper.exe", "piper-tts.exe", "piper"}
	}
	candidates := []string{}
	seen := map[string]bool{}
	add := func(p string) {
		if p == "" || seen[p] {
			return
		}
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			seen[p] = true
			candidates = append(candidates, p)
		}
	}

	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		for _, name := range names {
			add(filepath.Join(dir, name))
			add(filepath.Join(dir, "piper", name))
			add(filepath.Join(dir, "bin", name))
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		for _, name := range names {
			add(filepath.Join(home, ".local", "bin", name))
		}
	}
	for _, name := range names {
		if p, err := exec.LookPath(name); err == nil {
			add(p)
		}
	}

	for _, p := range candidates {
		if isPiperTTSBinary(p) {
			return p
		}
	}
	return ""
}

func scorePiperModel(path, accent string) int {
	base := strings.ToLower(filepath.Base(path))
	if !strings.HasSuffix(base, ".onnx") {
		return -1
	}
	// Require an English voice model if clearly tagged with another language.
	isUS := strings.Contains(base, "en_us") || strings.Contains(base, "en-us")
	isGB := strings.Contains(base, "en_gb") || strings.Contains(base, "en-gb")
	isEN := isUS || isGB || strings.HasPrefix(base, "en_") || strings.HasPrefix(base, "en-")
	if !isEN {
		return 10
	}

	score := 100
	if accent == "british" {
		if isGB {
			score += 1000
		}
		switch {
		case strings.Contains(base, "cori"):
			score += 40
		case strings.Contains(base, "alba"):
			score += 35
		case strings.Contains(base, "alan"):
			score += 30
		case strings.Contains(base, "jenny_dioco"):
			score += 28
		case strings.Contains(base, "northern_english_male"):
			score += 25
		case strings.Contains(base, "semaine"):
			score += 20
		case strings.Contains(base, "aru"):
			score += 15
		}
	} else {
		if isUS {
			score += 1000
		}
		switch {
		case strings.Contains(base, "lessac"):
			score += 40
		case strings.Contains(base, "ryan"):
			score += 35
		case strings.Contains(base, "amy"):
			score += 30
		case strings.Contains(base, "libritts"):
			score += 25
		case strings.Contains(base, "kristin"):
			score += 20
		case strings.Contains(base, "joe"):
			score += 15
		}
	}

	switch {
	case strings.Contains(base, "high"):
		score += 300
	case strings.Contains(base, "medium"):
		score += 200
	case strings.Contains(base, "x_low"):
		score += 50
	case strings.Contains(base, "low"):
		score += 100
	}
	return score
}

// FindBestPiperModel scans candidate directories and picks the best matching
// American or British Piper .onnx voice model.
func FindBestPiperModel(dirs []string, accent string) string {
	accent, _ = normalizeAccent(accent)
	type cand struct {
		path  string
		score int
	}
	var cands []cand
	seen := map[string]bool{}

	scanDir := func(root string) {
		if root == "" {
			return
		}
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			return
		}
		_ = filepath.WalkDir(root, func(p string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if d.IsDir() {
				rel, _ := filepath.Rel(root, p)
				if rel != "." && (isHiddenOrMacOSMeta(d.Name()) || strings.Count(rel, string(filepath.Separator)) >= 2) {
					return filepath.SkipDir
				}
				return nil
			}
			if isHiddenOrMacOSMeta(d.Name()) {
				return nil
			}
			if strings.HasSuffix(strings.ToLower(d.Name()), ".onnx") && !seen[p] {
				seen[p] = true
				s := scorePiperModel(p, accent)
				if s > 0 {
					cands = append(cands, cand{path: p, score: s})
				}
			}
			return nil
		})
	}

	for _, dir := range dirs {
		scanDir(dir)
	}
	if len(cands) == 0 {
		return ""
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].path < cands[j].path
	})
	return cands[0].path
}

// HasExactPiperModel reports whether a Piper .onnx model matching the exact
// requested English accent ("american" -> en_US, "british" -> en_GB) is present.
func HasExactPiperModel(dirs []string, accent string) bool {
	accent, _ = normalizeAccent(accent)
	p := FindBestPiperModel(dirs, accent)
	if p == "" {
		return false
	}
	base := strings.ToLower(filepath.Base(p))
	if accent == "british" {
		return strings.Contains(base, "en_gb") || strings.Contains(base, "en-gb")
	}
	return strings.Contains(base, "en_us") || strings.Contains(base, "en-us")
}

func synthPiper(piperBin, modelPath, text string) ([]byte, error) {
	tmp, err := os.CreateTemp("", "bm-piper-*.wav")
	if err != nil {
		return nil, err
	}
	outPath := tmp.Name()
	_ = tmp.Close()
	defer os.Remove(outPath)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, piperBin, "--model", modelPath, "--output_file", outPath)
	withBinDirEnv(cmd, piperBin)
	cmd.Stdin = strings.NewReader(text + "\n")
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "[TTS] piper failed (%s): %v %s\n", piperBin, err, strings.TrimSpace(string(out)))
		return nil, err
	}
	return os.ReadFile(outPath)
}

func loadMacVoices() map[string]string {
	macVoicesOnce.Do(func() {
		macVoices = map[string]string{}
		out, err := exec.Command("say", "-v", "?").Output()
		if err != nil {
			return
		}
		for _, line := range strings.Split(string(out), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			// Find locale token like en_US or en_GB
			localeIdx := -1
			for i := 1; i < len(fields); i++ {
				if len(fields[i]) == 5 && fields[i][2] == '_' {
					localeIdx = i
					break
				}
			}
			if localeIdx > 0 {
				name := strings.Join(fields[:localeIdx], " ")
				macVoices[name] = fields[localeIdx]
			}
		}
	})
	return macVoices
}

func pickMacVoice(accent string) string {
	voices := loadMacVoices()
	if len(voices) == 0 {
		return ""
	}
	var preferred []string
	var wantLocale string
	if accent == "british" {
		wantLocale = "en_GB"
		preferred = []string{"Daniel", "Serena", "Kate", "Oliver", "Arthur", "Martha"}
	} else {
		wantLocale = "en_US"
		preferred = []string{"Samantha", "Ava", "Allison", "Alex", "Nicky", "Tom"}
	}
	for _, name := range preferred {
		if loc, ok := voices[name]; ok && loc == wantLocale {
			return name
		}
	}
	for name, loc := range voices {
		if loc == wantLocale {
			return name
		}
	}
	return ""
}

// SpeakEnglish synthesizes or speaks an English word/phrase offline using:
// 1. Piper (if binary + .onnx voice model is found in ttsDirs or system paths),
// 2. macOS `say` on Darwin,
// 3. `espeak-ng` / `spd-say` fallback on Linux, or
// 4. WebView speechSynthesis (`mode: "web"`) on Windows (WebView2 OneCore voices) / fallback.
func SpeakEnglish(text, accent string, ttsDirs []string) SpeakResult {
	text = strings.TrimSpace(text)
	accent, lang := normalizeAccent(accent)
	if text == "" {
		return SpeakResult{Mode: "error", Lang: lang, Error: "empty text"}
	}

	searchDirs := append([]string{}, ttsDirs...)
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		searchDirs = append(searchDirs,
			filepath.Join(home, ".local", "share", "piper"),
			filepath.Join(home, ".local", "share", "piper-voices"),
		)
	}
	if runtime.GOOS == "linux" {
		searchDirs = append(searchDirs, "/usr/share/piper-voices", "/usr/local/share/piper-voices")
	}

	// 1. Piper (primary on Linux, optional override on macOS/Windows if installed)
	if piperBin := findPiperBinary(searchDirs); piperBin != "" {
		if modelPath := FindBestPiperModel(searchDirs, accent); modelPath != "" {
			if wav, err := synthPiper(piperBin, modelPath, text); err == nil && len(wav) > 44 {
				return SpeakResult{
					Mode:        "wav",
					AudioBase64: base64.StdEncoding.EncodeToString(wav),
					Lang:        lang,
					Engine:      "piper",
					Voice:       filepath.Base(modelPath),
				}
			}
		}
	}

	// 2. macOS built-in `say`
	if runtime.GOOS == "darwin" {
		voice := pickMacVoice(accent)
		args := []string{}
		if voice != "" {
			args = append(args, "-v", voice)
		}
		args = append(args, text)
		if err := startNative(exec.Command("say", args...)); err == nil {
			return SpeakResult{
				Mode:   "native",
				Lang:   lang,
				Engine: "say",
				Voice:  voice,
			}
		}
	}

	// 3. Linux offline fallback (`espeak-ng` / `espeak` -> WAV, or `spd-say`)
	if runtime.GOOS == "linux" {
		voices := []string{"en-us", "en"}
		if accent == "british" {
			voices = []string{"en-gb", "en"}
		}
		if wav, eng, v := synthEspeak(voices, text); len(wav) > 44 {
			return SpeakResult{
				Mode:        "wav",
				AudioBase64: base64.StdEncoding.EncodeToString(wav),
				Lang:        lang,
				Engine:      eng,
				Voice:       v,
			}
		}
		if bin, err := exec.LookPath("spd-say"); err == nil {
			if err := startNative(exec.Command(bin, "-l", lang, text)); err == nil {
				return SpeakResult{
					Mode:   "native",
					Lang:   lang,
					Engine: "spd-say",
					Voice:  lang,
				}
			}
		}
	}

	// 4. Windows WebView2 OneCore speechSynthesis (or fallback)
	return SpeakResult{
		Mode:   "web",
		Lang:   lang,
		Engine: "web",
	}
}

func normalizeChineseAccent(accent string) (string, string) {
	if strings.EqualFold(strings.TrimSpace(accent), "cantonese") {
		return "cantonese", "zh-HK"
	}
	return "mandarin", "zh-CN"
}

func scorePiperChineseModel(path, accent string) int {
	base := strings.ToLower(filepath.Base(path))
	if !strings.HasSuffix(base, ".onnx") {
		return -1
	}
	isCantonese := strings.Contains(base, "zh_hk") || strings.Contains(base, "zh-hk") || strings.Contains(base, "yue")
	isMandarin := strings.Contains(base, "zh_cn") || strings.Contains(base, "zh-cn") || strings.Contains(base, "zh_tw") || strings.Contains(base, "zh-tw")
	if accent == "cantonese" {
		if !isCantonese {
			return -1
		}
	} else {
		if !isMandarin {
			return -1
		}
	}
	score := 1000
	switch {
	case strings.Contains(base, "high"):
		score += 300
	case strings.Contains(base, "medium"):
		score += 200
	case strings.Contains(base, "x_low"):
		score += 50
	case strings.Contains(base, "low"):
		score += 100
	}
	return score
}

func FindBestPiperChineseModel(dirs []string, accent string) string {
	accent, _ = normalizeChineseAccent(accent)
	type cand struct {
		path  string
		score int
	}
	var cands []cand
	seen := map[string]bool{}
	for _, root := range dirs {
		if root == "" {
			continue
		}
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			continue
		}
		_ = filepath.WalkDir(root, func(p string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if d.IsDir() {
				rel, _ := filepath.Rel(root, p)
				if rel != "." && (isHiddenOrMacOSMeta(d.Name()) || strings.Count(rel, string(filepath.Separator)) >= 2) {
					return filepath.SkipDir
				}
				return nil
			}
			if isHiddenOrMacOSMeta(d.Name()) {
				return nil
			}
			if strings.HasSuffix(strings.ToLower(d.Name()), ".onnx") && !seen[p] {
				seen[p] = true
				if s := scorePiperChineseModel(p, accent); s > 0 {
					cands = append(cands, cand{path: p, score: s})
				}
			}
			return nil
		})
	}
	if len(cands) == 0 {
		return ""
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].path < cands[j].path
	})
	return cands[0].path
}

func pickMacChineseVoice(accent string) string {
	voices := loadMacVoices()
	if len(voices) == 0 {
		return ""
	}
	if accent == "cantonese" {
		for _, name := range []string{"Sinji", "Sin-ji"} {
			if loc, ok := voices[name]; ok && loc == "zh_HK" {
				return name
			}
		}
		for name, loc := range voices {
			if loc == "zh_HK" {
				return name
			}
		}
		return ""
	}
	for _, name := range []string{"Tingting", "Ting-Ting", "Meijia", "Mei-Jia", "Li-mu", "Yu-shu"} {
		if loc, ok := voices[name]; ok && (loc == "zh_CN" || loc == "zh_TW") {
			return name
		}
	}
	for name, loc := range voices {
		if loc == "zh_CN" || loc == "zh_TW" {
			return name
		}
	}
	return ""
}

func findSherpaBinary(dirs []string) string {
	names := []string{"sherpa-onnx-offline-tts"}
	if runtime.GOOS == "windows" {
		names = []string{"sherpa-onnx-offline-tts.exe", "sherpa-onnx-offline-tts"}
	}
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		for _, name := range names {
			for _, sub := range []string{name, filepath.Join("sherpa-onnx", name), filepath.Join("bin", name)} {
				p := filepath.Join(dir, sub)
				if info, err := os.Stat(p); err == nil && !info.IsDir() {
					return p
				}
			}
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		for _, name := range names {
			p := filepath.Join(home, ".local", "bin", name)
			if info, err := os.Stat(p); err == nil && !info.IsDir() {
				return p
			}
		}
	}
	for _, name := range names {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

// FindBestSherpaCantoneseModel finds a sherpa-onnx VITS Cantonese model directory
// containing a *cantonese*.onnx (or yue*.onnx) file and tokens.txt.
func FindBestSherpaCantoneseModel(dirs []string) (dirPath, modelFile string) {
	seen := map[string]bool{}
	for _, root := range dirs {
		if root == "" {
			continue
		}
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			continue
		}
		_ = filepath.WalkDir(root, func(p string, d os.DirEntry, walkErr error) error {
			if walkErr != nil || dirPath != "" {
				return nil
			}
			if d.IsDir() {
				rel, _ := filepath.Rel(root, p)
				if rel != "." && (isHiddenOrMacOSMeta(d.Name()) || strings.Count(rel, string(filepath.Separator)) >= 2) {
					return filepath.SkipDir
				}
				return nil
			}
			if isHiddenOrMacOSMeta(d.Name()) {
				return nil
			}
			low := strings.ToLower(d.Name())
			if !strings.HasSuffix(low, ".onnx") || seen[p] {
				return nil
			}
			seen[p] = true
			parent := filepath.Dir(p)
			parentLow := strings.ToLower(filepath.Base(parent))
			if strings.Contains(low, "cantonese") || strings.Contains(low, "yue") || strings.Contains(parentLow, "cantonese") {
				if _, err := os.Stat(filepath.Join(parent, "tokens.txt")); err == nil {
					dirPath = parent
					modelFile = p
				}
			}
			return nil
		})
		if dirPath != "" {
			return dirPath, modelFile
		}
	}
	return "", ""
}

func synthSherpaVits(sherpaBin, modelDir, modelFile, text string) ([]byte, error) {
	tmp, err := os.CreateTemp("", "bm-sherpa-*.wav")
	if err != nil {
		return nil, err
	}
	outPath := tmp.Name()
	_ = tmp.Close()
	defer os.Remove(outPath)

	args := []string{
		"--vits-model=" + modelFile,
		"--vits-tokens=" + filepath.Join(modelDir, "tokens.txt"),
		"--output-filename=" + outPath,
	}
	if lex := filepath.Join(modelDir, "lexicon.txt"); fileExists(lex) {
		args = append(args, "--vits-lexicon="+lex)
	}
	if fst := filepath.Join(modelDir, "rule.fst"); fileExists(fst) {
		args = append(args, "--tts-rule-fsts="+fst)
	}
	args = append(args, text)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, sherpaBin, args...)
	withBinDirEnv(cmd, sherpaBin)
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "[TTS] sherpa-onnx failed (%s): %v %s\n", sherpaBin, err, strings.TrimSpace(string(out)))
		return nil, err
	}
	return os.ReadFile(outPath)
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

func synthEspeak(voices []string, text string) ([]byte, string, string) {
	for _, binName := range []string{"espeak-ng", "espeak"} {
		bin, err := exec.LookPath(binName)
		if err != nil {
			continue
		}
		for _, v := range voices {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			wav, runErr := exec.CommandContext(ctx, bin, "-v", v, "--stdout", text).Output()
			cancel()
			if runErr == nil && len(wav) > 44 {
				return wav, binName, v
			}
		}
	}
	return nil, "", ""
}

// SpeakChinese pronounces a Chinese word/phrase offline in Mandarin (zh-CN) or Cantonese (zh-HK).
func SpeakChinese(text, accent string, ttsDirs []string) SpeakResult {
	text = strings.TrimSpace(text)
	accent, lang := normalizeChineseAccent(accent)
	if text == "" {
		return SpeakResult{Mode: "error", Lang: lang, Error: "empty text"}
	}

	searchDirs := append([]string{}, ttsDirs...)
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		searchDirs = append(searchDirs,
			filepath.Join(home, ".local", "share", "piper"),
			filepath.Join(home, ".local", "share", "piper-voices"),
			filepath.Join(home, ".local", "share", "sherpa-onnx"),
		)
	}
	if runtime.GOOS == "linux" {
		searchDirs = append(searchDirs, "/usr/share/piper-voices", "/usr/local/share/piper-voices", "/usr/share/sherpa-onnx")
	}

	// 1. Sherpa-ONNX (primary neural Cantonese engine on Linux/desktop when installed)
	if accent == "cantonese" {
		if sherpaBin := findSherpaBinary(searchDirs); sherpaBin != "" {
			if modelDir, modelFile := FindBestSherpaCantoneseModel(searchDirs); modelDir != "" {
				if wav, err := synthSherpaVits(sherpaBin, modelDir, modelFile, text); err == nil && len(wav) > 44 {
					return SpeakResult{
						Mode:        "wav",
						AudioBase64: base64.StdEncoding.EncodeToString(wav),
						Lang:        lang,
						Engine:      "sherpa-onnx",
						Voice:       filepath.Base(modelDir),
					}
				}
			}
		}
	}

	// 2. Piper (primary neural Mandarin engine, or Cantonese if a community Piper model exists)
	if piperBin := findPiperBinary(searchDirs); piperBin != "" {
		if modelPath := FindBestPiperChineseModel(searchDirs, accent); modelPath != "" {
			if wav, err := synthPiper(piperBin, modelPath, text); err == nil && len(wav) > 44 {
				return SpeakResult{
					Mode:        "wav",
					AudioBase64: base64.StdEncoding.EncodeToString(wav),
					Lang:        lang,
					Engine:      "piper",
					Voice:       filepath.Base(modelPath),
				}
			}
		}
	}

	// 3. macOS built-in `say`
	if runtime.GOOS == "darwin" {
		voice := pickMacChineseVoice(accent)
		args := []string{}
		if voice != "" {
			args = append(args, "-v", voice)
		}
		args = append(args, text)
		if err := startNative(exec.Command("say", args...)); err == nil {
			return SpeakResult{
				Mode:   "native",
				Lang:   lang,
				Engine: "say",
				Voice:  voice,
			}
		}
	}

	// 4. Linux offline fallback (`espeak-ng` / `espeak` with Cantonese yue/zh-yue or Mandarin cmn/zh, then `spd-say`)
	if runtime.GOOS == "linux" {
		voices := []string{"cmn", "zh", "zh-cmn"}
		if accent == "cantonese" {
			voices = []string{"yue", "zh-yue"}
		}
		if wav, eng, v := synthEspeak(voices, text); len(wav) > 44 {
			return SpeakResult{
				Mode:        "wav",
				AudioBase64: base64.StdEncoding.EncodeToString(wav),
				Lang:        lang,
				Engine:      eng,
				Voice:       v,
			}
		}
		if bin, err := exec.LookPath("spd-say"); err == nil {
			spdLang := lang
			if accent == "cantonese" {
				spdLang = "yue"
			}
			if err := startNative(exec.Command(bin, "-l", spdLang, text)); err == nil {
				return SpeakResult{
					Mode:   "native",
					Lang:   lang,
					Engine: "spd-say",
					Voice:  spdLang,
				}
			}
		}
	}

	return SpeakResult{
		Mode:   "web",
		Lang:   lang,
		Engine: "web",
	}
}

func normalizeOriginalLang(lang string) (string, string) {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "hebrew", "he", "he-il", "he_il":
		return "hebrew", "he-IL"
	case "greek", "el", "el-gr", "el_gr":
		return "greek", "el-GR"
	default:
		return "", ""
	}
}

// PrepareOriginalForTTS cleans Biblical Hebrew (strips cantillation marks while keeping
// letters & niqqud) and polytonic Greek (converts polytonic accents/breathings to monotonic)
// so Modern Hebrew and Greek TTS voices pronounce words cleanly.
func PrepareOriginalForTTS(text, lang string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	normLang, _ := normalizeOriginalLang(lang)
	if normLang == "hebrew" {
		var b strings.Builder
		b.Grow(len(text))
		for _, r := range text {
			if (r >= 0x0591 && r <= 0x05AF) || r == 0x05C0 || r == 0x05C3 || r == 0x05C6 {
				continue
			}
			b.WriteRune(r)
		}
		return strings.TrimSpace(b.String())
	}
	if normLang == "greek" {
		decomp := norm.NFD.String(text)
		var b strings.Builder
		b.Grow(len(decomp))
		for _, r := range decomp {
			switch r {
			case 0x0300, 0x0342: // grave / perispomeni -> acute (tonos)
				b.WriteRune(0x0301)
			case 0x0313, 0x0314, 0x0345, 0x0306, 0x0304: // breathings, iota subscript, breve, macron -> drop
				continue
			default:
				if unicode.Is(unicode.Mn, r) && r != 0x0301 && r != 0x0308 {
					continue
				}
				b.WriteRune(r)
			}
		}
		return strings.TrimSpace(norm.NFC.String(b.String()))
	}
	return text
}

func scorePiperOriginalModel(path, lang string) int {
	base := strings.ToLower(filepath.Base(path))
	if !strings.HasSuffix(base, ".onnx") {
		return -1
	}
	if lang == "hebrew" {
		if !strings.Contains(base, "he_il") && !strings.Contains(base, "he-il") && !strings.HasPrefix(base, "he_") {
			return -1
		}
	} else if lang == "greek" {
		if !strings.Contains(base, "el_gr") && !strings.Contains(base, "el-gr") && !strings.HasPrefix(base, "el_") {
			return -1
		}
	} else {
		return -1
	}
	score := 1000
	switch {
	case strings.Contains(base, "high"):
		score += 300
	case strings.Contains(base, "medium"):
		score += 200
	case strings.Contains(base, "x_low"):
		score += 50
	case strings.Contains(base, "low"):
		score += 100
	}
	return score
}

// FindBestPiperOriginalModel scans candidate directories and picks the best
// Hebrew (he_IL) or Greek (el_GR) Piper .onnx voice model.
func FindBestPiperOriginalModel(dirs []string, lang string) string {
	normLang, _ := normalizeOriginalLang(lang)
	if normLang == "" {
		return ""
	}
	type cand struct {
		path  string
		score int
	}
	var cands []cand
	seen := map[string]bool{}

	scanDir := func(root string) {
		if root == "" {
			return
		}
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			return
		}
		_ = filepath.WalkDir(root, func(p string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if d.IsDir() {
				rel, _ := filepath.Rel(root, p)
				if rel != "." && (isHiddenOrMacOSMeta(d.Name()) || strings.Count(rel, string(filepath.Separator)) >= 2) {
					return filepath.SkipDir
				}
				return nil
			}
			if isHiddenOrMacOSMeta(d.Name()) {
				return nil
			}
			if strings.HasSuffix(strings.ToLower(d.Name()), ".onnx") && !seen[p] {
				seen[p] = true
				s := scorePiperOriginalModel(p, normLang)
				if s > 0 {
					cands = append(cands, cand{path: p, score: s})
				}
			}
			return nil
		})
	}
	for _, dir := range dirs {
		scanDir(dir)
	}
	if len(cands) == 0 {
		return ""
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].path < cands[j].path
	})
	return cands[0].path
}

func pickMacOriginalVoice(lang string) string {
	voices := loadMacVoices()
	if len(voices) == 0 {
		return ""
	}
	var wantLocale string
	var preferred []string
	if lang == "hebrew" {
		wantLocale = "he_IL"
		preferred = []string{"Carmit"}
	} else {
		wantLocale = "el_GR"
		preferred = []string{"Melina", "Nikos"}
	}
	for _, name := range preferred {
		if loc, ok := voices[name]; ok && loc == wantLocale {
			return name
		}
	}
	for name, loc := range voices {
		if loc == wantLocale {
			return name
		}
	}
	return ""
}

// SpeakOriginal pronounces a Hebrew ("hebrew") or Greek ("greek") word/phrase offline using:
// 1. Piper (he_IL / el_GR .onnx voice model),
// 2. macOS `say` (Carmit / Melina),
// 3. Linux `espeak-ng` / `spd-say` fallback, or
// 4. WebView speechSynthesis fallback.
func SpeakOriginal(text, lang string, ttsDirs []string) SpeakResult {
	normLang, bcp47 := normalizeOriginalLang(lang)
	if normLang == "" {
		return SpeakResult{Mode: "error", Error: "unsupported language"}
	}
	clean := PrepareOriginalForTTS(text, normLang)
	if clean == "" {
		return SpeakResult{Mode: "error", Lang: bcp47, Error: "empty text"}
	}

	searchDirs := append([]string{}, ttsDirs...)
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		searchDirs = append(searchDirs,
			filepath.Join(home, ".local", "share", "piper"),
			filepath.Join(home, ".local", "share", "piper-voices"),
		)
	}
	if runtime.GOOS == "linux" {
		searchDirs = append(searchDirs, "/usr/share/piper-voices", "/usr/local/share/piper-voices")
	}

	// 1. Piper (primary neural engine on Linux)
	if piperBin := findPiperBinary(searchDirs); piperBin != "" {
		if modelPath := FindBestPiperOriginalModel(searchDirs, normLang); modelPath != "" {
			if wav, err := synthPiper(piperBin, modelPath, clean); err == nil && len(wav) > 44 {
				return SpeakResult{
					Mode:        "wav",
					AudioBase64: base64.StdEncoding.EncodeToString(wav),
					Lang:        bcp47,
					Engine:      "piper",
					Voice:       filepath.Base(modelPath),
				}
			}
		}
	}

	// 2. macOS built-in `say`
	if runtime.GOOS == "darwin" {
		voice := pickMacOriginalVoice(normLang)
		args := []string{}
		if voice != "" {
			args = append(args, "-v", voice)
		}
		args = append(args, clean)
		if err := startNative(exec.Command("say", args...)); err == nil {
			return SpeakResult{
				Mode:   "native",
				Lang:   bcp47,
				Engine: "say",
				Voice:  voice,
			}
		}
	}

	// 3. Linux offline fallback (`espeak-ng` / `espeak`, then `spd-say`)
	if runtime.GOOS == "linux" {
		voices := []string{"el", "el-gr"}
		if normLang == "hebrew" {
			voices = []string{"he", "he-il"}
		}
		if wav, eng, v := synthEspeak(voices, clean); len(wav) > 44 {
			return SpeakResult{
				Mode:        "wav",
				AudioBase64: base64.StdEncoding.EncodeToString(wav),
				Lang:        bcp47,
				Engine:      eng,
				Voice:       v,
			}
		}
		if bin, err := exec.LookPath("spd-say"); err == nil {
			if err := startNative(exec.Command(bin, "-l", bcp47, clean)); err == nil {
				return SpeakResult{
					Mode:   "native",
					Lang:   bcp47,
					Engine: "spd-say",
					Voice:  bcp47,
				}
			}
		}
	}

	return SpeakResult{
		Mode:   "web",
		Lang:   bcp47,
		Engine: "web",
	}
}
