package tts

import (
	"archive/tar"
	"compress/bzip2"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// ModelDownloadProgress reports progress while an on-demand Linux TTS model
// is being downloaded or extracted.
type ModelDownloadProgress struct {
	Accent     string `json:"accent"`
	Label      string `json:"label"`
	Stage      string `json:"stage"` // "downloading", "extracting", "done", "error"
	BytesDone  int64  `json:"bytesDone"`
	BytesTotal int64  `json:"bytesTotal"`
	Percent    int    `json:"percent"`
	Error      string `json:"error,omitempty"`
}

type linuxModelSpec struct {
	Accent    string
	Label     string
	IsTarBz2  bool
	TarURL    string
	TargetDir string
	Files     []struct {
		Name string
		URL  string
	}
}

var linuxModels = map[string]linuxModelSpec{
	"american": {
		Accent: "american",
		Label:  "American English",
		Files: []struct {
			Name string
			URL  string
		}{
			{
				Name: "en_US-lessac-high.onnx.json",
				URL:  "https://huggingface.co/rhasspy/piper-voices/resolve/v1.0.0/en/en_US/lessac/high/en_US-lessac-high.onnx.json",
			},
			{
				Name: "en_US-lessac-high.onnx",
				URL:  "https://huggingface.co/rhasspy/piper-voices/resolve/v1.0.0/en/en_US/lessac/high/en_US-lessac-high.onnx",
			},
		},
	},
	"british": {
		Accent: "british",
		Label:  "British English",
		Files: []struct {
			Name string
			URL  string
		}{
			{
				Name: "en_GB-cori-high.onnx.json",
				URL:  "https://huggingface.co/rhasspy/piper-voices/resolve/v1.0.0/en/en_GB/cori/high/en_GB-cori-high.onnx.json",
			},
			{
				Name: "en_GB-cori-high.onnx",
				URL:  "https://huggingface.co/rhasspy/piper-voices/resolve/v1.0.0/en/en_GB/cori/high/en_GB-cori-high.onnx",
			},
		},
	},
	"mandarin": {
		Accent: "mandarin",
		Label:  "Mandarin Chinese",
		Files: []struct {
			Name string
			URL  string
		}{
			{
				Name: "zh_CN-huayan-medium.onnx.json",
				URL:  "https://huggingface.co/rhasspy/piper-voices/resolve/v1.0.0/zh/zh_CN/huayan/medium/zh_CN-huayan-medium.onnx.json",
			},
			{
				Name: "zh_CN-huayan-medium.onnx",
				URL:  "https://huggingface.co/rhasspy/piper-voices/resolve/v1.0.0/zh/zh_CN/huayan/medium/zh_CN-huayan-medium.onnx",
			},
		},
	},
	"cantonese": {
		Accent:    "cantonese",
		Label:     "Cantonese",
		IsTarBz2:  true,
		TarURL:    "https://github.com/k2-fsa/sherpa-onnx/releases/download/tts-models/vits-cantonese-hf-xiaomaiiwn.tar.bz2",
		TargetDir: "vits-cantonese-hf-xiaomaiiwn",
	},
	"hebrew": {
		Accent: "hebrew",
		Label:  "Hebrew",
		Files: []struct {
			Name string
			URL  string
		}{
			{
				Name: "he_IL-saspeech-medium.onnx.json",
				URL:  "https://huggingface.co/rhasspy/piper-voices/resolve/main/he/he_IL/saspeech/medium/he_IL-saspeech-medium.onnx.json",
			},
			{
				Name: "he_IL-saspeech-medium.onnx",
				URL:  "https://huggingface.co/rhasspy/piper-voices/resolve/main/he/he_IL/saspeech/medium/he_IL-saspeech-medium.onnx",
			},
		},
	},
	"greek": {
		Accent: "greek",
		Label:  "Greek",
		Files: []struct {
			Name string
			URL  string
		}{
			{
				Name: "el_GR-rapunzelina-medium.onnx.json",
				URL:  "https://huggingface.co/rhasspy/piper-voices/resolve/main/el/el_GR/rapunzelina/medium/el_GR-rapunzelina-medium.onnx.json",
			},
			{
				Name: "el_GR-rapunzelina-medium.onnx",
				URL:  "https://huggingface.co/rhasspy/piper-voices/resolve/main/el/el_GR/rapunzelina/medium/el_GR-rapunzelina-medium.onnx",
			},
		},
	},
}

var (
	dlMu       sync.Mutex
	dlInFlight = map[string]*sync.Mutex{}
)

func accentMutex(accent string) *sync.Mutex {
	dlMu.Lock()
	defer dlMu.Unlock()
	m, ok := dlInFlight[accent]
	if !ok {
		m = &sync.Mutex{}
		dlInFlight[accent] = m
	}
	return m
}

var ttsHTTPClient = &http.Client{
	Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		ResponseHeaderTimeout: 30 * time.Second,
		IdleConnTimeout:       30 * time.Second,
	},
}

func linuxSearchDirs(ttsDirs []string) []string {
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
	return searchDirs
}

// HasLinuxModel reports whether a neural voice model for accent ("american",
// "british", "mandarin", "cantonese", "hebrew", or "greek") is already installed in searchDirs.
func HasLinuxModel(searchDirs []string, accent string) bool {
	switch strings.ToLower(strings.TrimSpace(accent)) {
	case "american", "british":
		return HasExactPiperModel(searchDirs, accent)
	case "mandarin":
		return FindBestPiperChineseModel(searchDirs, "mandarin") != ""
	case "cantonese":
		dir, _ := FindBestSherpaCantoneseModel(searchDirs)
		return dir != ""
	case "hebrew", "greek":
		return FindBestPiperOriginalModel(searchDirs, accent) != ""
	default:
		return false
	}
}

// EnsureLinuxModel checks on Linux whether the neural TTS model for accent is
// installed; if missing (and the matching TTS binary is available), it downloads
// the model into targetDir on demand while reporting progress via onProgress.
// On non-Linux platforms, it is a no-op and returns nil.
func EnsureLinuxModel(ctx context.Context, accent string, ttsDirs []string, targetDir string, onProgress func(ModelDownloadProgress)) error {
	if runtime.GOOS != "linux" {
		return nil
	}
	key := strings.ToLower(strings.TrimSpace(accent))
	spec, ok := linuxModels[key]
	if !ok || targetDir == "" {
		return nil
	}

	searchDirs := linuxSearchDirs(ttsDirs)
	if HasLinuxModel(searchDirs, key) {
		return nil
	}

	// Only download neural models if the corresponding engine binary is installed;
	// otherwise let SpeakEnglish/SpeakChinese fall back immediately to espeak-ng.
	if key == "cantonese" {
		if findSherpaBinary(searchDirs) == "" {
			return nil
		}
	} else {
		if findPiperBinary(searchDirs) == "" {
			return nil
		}
	}

	mu := accentMutex(key)
	mu.Lock()
	defer mu.Unlock()

	// Re-check after acquiring lock in case another click already downloaded it.
	if HasLinuxModel(searchDirs, key) {
		return nil
	}

	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return err
	}

	emit := func(p ModelDownloadProgress) {
		if onProgress != nil {
			onProgress(p)
		}
	}

	if ctx == nil {
		ctx = context.Background()
	}

	if spec.IsTarBz2 {
		err := downloadAndExtractTarBz2(ctx, spec, targetDir, emit)
		if err != nil {
			emit(ModelDownloadProgress{Accent: spec.Accent, Label: spec.Label, Stage: "error", Error: err.Error()})
			fmt.Fprintf(os.Stderr, "[TTS] failed to download %s model: %v\n", spec.Label, err)
			return err
		}
		emit(ModelDownloadProgress{Accent: spec.Accent, Label: spec.Label, Stage: "done", Percent: 100})
		return nil
	}

	for _, f := range spec.Files {
		dst := filepath.Join(targetDir, f.Name)
		if fileExists(dst) {
			continue
		}
		// Only stream progress events for the main .onnx payload (json is ~5 KB).
		var fileEmit func(done, total int64)
		if strings.HasSuffix(f.Name, ".onnx") {
			fileEmit = func(done, total int64) {
				pct := 0
				if total > 0 {
					pct = int(done * 100 / total)
					if pct > 100 {
						pct = 100
					}
				}
				emit(ModelDownloadProgress{
					Accent:     spec.Accent,
					Label:      spec.Label,
					Stage:      "downloading",
					BytesDone:  done,
					BytesTotal: total,
					Percent:    pct,
				})
			}
		}
		if err := downloadFileAtomic(ctx, f.URL, dst, fileEmit); err != nil {
			emit(ModelDownloadProgress{Accent: spec.Accent, Label: spec.Label, Stage: "error", Error: err.Error()})
			fmt.Fprintf(os.Stderr, "[TTS] failed to download %s (%s): %v\n", spec.Label, f.Name, err)
			return err
		}
	}

	emit(ModelDownloadProgress{Accent: spec.Accent, Label: spec.Label, Stage: "done", Percent: 100})
	return nil
}

func downloadFileAtomic(ctx context.Context, rawURL, dst string, onBytes func(done, total int64)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "BibleMateAI")

	resp, err := ttsHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d for %s", resp.StatusCode, rawURL)
	}

	tmpPath := dst + ".part"
	f, err := os.Create(tmpPath)
	if err != nil {
		return err
	}
	cleanup := true
	defer func() {
		_ = f.Close()
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	total := resp.ContentLength
	var done int64
	buf := make([]byte, 64*1024)
	lastEmit := time.Time{}
	if onBytes != nil {
		onBytes(0, total)
	}
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := f.Write(buf[:n]); wErr != nil {
				return wErr
			}
			done += int64(n)
			if onBytes != nil && time.Since(lastEmit) >= 250*time.Millisecond {
				onBytes(done, total)
				lastEmit = time.Now()
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
	}
	if onBytes != nil {
		onBytes(done, total)
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, dst); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func downloadAndExtractTarBz2(ctx context.Context, spec linuxModelSpec, targetDir string, emit func(ModelDownloadProgress)) error {
	archivePath := filepath.Join(targetDir, spec.TargetDir+".tar.bz2")
	defer os.Remove(archivePath)

	err := downloadFileAtomic(ctx, spec.TarURL, archivePath, func(done, total int64) {
		pct := 0
		if total > 0 {
			pct = int(done * 100 / total)
			if pct > 100 {
				pct = 100
			}
		}
		emit(ModelDownloadProgress{
			Accent:     spec.Accent,
			Label:      spec.Label,
			Stage:      "downloading",
			BytesDone:  done,
			BytesTotal: total,
			Percent:    pct,
		})
	})
	if err != nil {
		return err
	}

	emit(ModelDownloadProgress{
		Accent:  spec.Accent,
		Label:   spec.Label,
		Stage:   "extracting",
		Percent: 100,
	})

	stageDir, err := os.MkdirTemp(targetDir, ".tmp-"+spec.TargetDir+"-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stageDir)

	if err := extractTarBz2(archivePath, stageDir); err != nil {
		return err
	}

	// Find extracted model directory (either stageDir/<TargetDir> or stageDir itself).
	srcDir := filepath.Join(stageDir, spec.TargetDir)
	if !dirExists(srcDir) {
		srcDir = stageDir
	}
	finalDir := filepath.Join(targetDir, spec.TargetDir)
	_ = os.RemoveAll(finalDir)
	return os.Rename(srcDir, finalDir)
}

func extractTarBz2(archivePath, destDir string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()

	tr := tar.NewReader(bzip2.NewReader(f))
	cleanDest := filepath.Clean(destDir) + string(filepath.Separator)

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		rel := filepath.Clean(hdr.Name)
		if rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
			continue
		}
		// Skip macOS metadata entries if any.
		parts := strings.Split(rel, string(filepath.Separator))
		skip := false
		for _, part := range parts {
			if isHiddenOrMacOSMeta(part) {
				skip = true
				break
			}
		}
		if skip {
			continue
		}

		outPath := filepath.Join(destDir, rel)
		if !strings.HasPrefix(filepath.Clean(outPath)+string(filepath.Separator), cleanDest) && filepath.Clean(outPath) != filepath.Clean(destDir) {
			continue
		}

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(outPath, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
				return err
			}
			out, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(out, tr)
			closeErr := out.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
		}
	}
	return nil
}
