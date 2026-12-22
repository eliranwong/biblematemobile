package install

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Progress is one step the window can show while libraries are checked.
type Progress struct {
	Phase   string `json:"phase"`
	Action  string `json:"action"`
	Index   int    `json:"index"`
	Total   int    `json:"total"`
	Name    string `json:"name"`
	Message string `json:"message"`
	Bytes   int64  `json:"bytes"`
	Size    int64  `json:"size"`
}

// Report is the outcome of one library check.
type Report struct {
	Changed int      `json:"changed"`
	Seeded  int      `json:"seeded"`
	Skipped int      `json:"skipped"`
	Errors  []string `json:"errors"`
	Offline bool     `json:"offline"`
	Missing bool     `json:"missing"`
	Message string   `json:"message"`
}

// Request describes where libraries live and which part to run.
type Request struct {
	UserDir       string
	DataDir       string
	CustomDir     string
	BeforeReplace func()
	Progress      func(Progress)
	// AudioLabel, when set, installs only that Bible audio.
	AudioLabel string
	// ReplaceAudio, when true, overwrites existing audio files during download.
	ReplaceAudio bool
	// SelectiveMode, when true (used on Mobile), installs Core + starter Bibles/
	// Commentaries on bulk sync and skips uninstalled optional Bibles/Commentaries/
	// Books so they can be downloaded on demand.
	SelectiveMode bool
	// CustomToken, when set and valid, enables accordbible/data_custom and private audio sync.
	CustomToken string
}

type audioModule struct {
	Label  string `json:"label"`
	Module string `json:"module"`
	Repo   string `json:"repo"`
	Folder string `json:"folder"`
	Custom bool   `json:"custom,omitempty"`
}

// DefaultAudio is empty; Bible audio and podcasts are downloaded on demand.
var DefaultAudio []string

var audioCatalog = []audioModule{
	{Label: "Bible Podcast (English)", Module: "Podcast", Repo: podcastRepo, Folder: ""},
	{Label: "ASV (American accent; verse-by-verse)", Module: "ASV", Repo: "eliranwong/MP3_AmericanStandardVersion_american", Folder: "default"},
	{Label: "BBE (British accent; verse-by-verse)", Module: "BBE", Repo: "eliranwong/MP3_BibleInBasicEnglish_british", Folder: "default"},
	{Label: "BHS5 (Hebrew; word-by-word)", Module: "BHS5", Repo: "eliranwong/MP3_BHS5_word-by-word", Folder: "default"},
	{Label: "BSB (American accent; verse-by-verse)", Module: "BSB", Repo: "eliranwong/MP3_BereanStudyBible_american", Folder: "default"},
	{Label: "BSB (British accent; verse-by-verse)", Module: "BSB", Repo: "eliranwong/MP3_BereanStudyBible_british", Folder: "default"},
	{Label: "CUV (Cantonese; verse-by-verse)", Module: "CUV", Repo: "eliranwong/MP3_ChineseUnionVersion_cantonese", Folder: "default"},
	{Label: "CUVs (Mandarin; verse-by-verse)", Module: "CUVs", Repo: "eliranwong/MP3_ChineseUnionVersion_mandarin", Folder: "default"},
	{Label: "ERV (British accent; verse-by-verse)", Module: "ERV", Repo: "eliranwong/MP3_EnglishRevisedVersion_british", Folder: "default"},
	{Label: "ISV (American accent; verse-by-verse)", Module: "ISV", Repo: "eliranwong/MP3_InternationalStandardVersion_american", Folder: "default"},
	{Label: "ISV (British accent; verse-by-verse)", Module: "ISV", Repo: "eliranwong/MP3_InternationalStandardVersion_british", Folder: "default"},
	{Label: "KJV (American accent; verse-by-verse)", Module: "KJV", Repo: "eliranwong/MP3_KingJamesVersion_american", Folder: "default"},
	{Label: "KJV (British accent; verse-by-verse)", Module: "KJV", Repo: "eliranwong/MP3_KingJamesVersion_british", Folder: "default"},
	{Label: "LEB (American accent; verse-by-verse)", Module: "LEB", Repo: "eliranwong/MP3_LexhamEnglishBible_american", Folder: "default"},
	{Label: "LEB (British accent; verse-by-verse)", Module: "LEB", Repo: "eliranwong/MP3_LexhamEnglishBible_british", Folder: "default"},
	{Label: "LXX (Greek Septuagint; verse + word)", Module: "LXX", Repo: "eliranwong/MP3_LXX-main", Folder: "default"},
	{Label: "LXX-a (Greek Septuagint Alternate; verse + word)", Module: "LXX-a", Repo: "eliranwong/MP3_LXX-alternate", Folder: "default"},
	{Label: "NET (American accent; verse-by-verse)", Module: "NET", Repo: "eliranwong/MP3_NewEnglishTranslation_american", Folder: "default"},
	{Label: "NET (British accent; verse-by-verse)", Module: "NET", Repo: "eliranwong/MP3_NewEnglishTranslation_british", Folder: "default"},
	{Label: "OGNT (Greek; word-by-word)", Module: "OGNT", Repo: "eliranwong/MP3_OpenGNT_word-by-word", Folder: "default"},
	{Label: "AHGB (Hebrew & Greek; fast; verse-by-verse)", Module: "AHGB", Repo: "eliranwong/MP3_OpenHebrewGreekBible_fast", Folder: "default"},
	{Label: "AHGB (Hebrew & Greek; slow; verse-by-verse)", Module: "AHGB", Repo: "eliranwong/MP3_OpenHebrewGreekBible_slow", Folder: "default"},
	{Label: "SBLGNT (Greek; fast; verse-by-verse)", Module: "SBLGNT", Repo: "eliranwong/MP3_SBLGNT_fast", Folder: "default"},
	{Label: "SBLGNT (Greek; slow; verse-by-verse)", Module: "SBLGNT", Repo: "eliranwong/MP3_SBLGNT_slow", Folder: "default"},
	{Label: "WEB (British accent; verse-by-verse)", Module: "WEB", Repo: "eliranwong/MP3_WebEnglishBible_british", Folder: "default"},
	{Label: "WLC (Hebrew; fast; verse-by-verse)", Module: "WLC", Repo: "eliranwong/MP3_WLC_fast", Folder: "default"},
	{Label: "WLC (Hebrew; slow; verse-by-verse)", Module: "WLC", Repo: "eliranwong/MP3_WLC_slow", Folder: "default"},
}

func AudioByLabel(label string) (audioModule, bool) {
	for _, item := range audioCatalog {
		if item.Label == label {
			return item, true
		}
	}
	return audioModule{}, false
}

func audioTargetDir(dataDir string, item audioModule) string {
	if item.Module == "Podcast" {
		return filepath.Join(dataDir, "podcast")
	}
	return filepath.Join(dataDir, "audio", "bibles", item.Module, item.Folder)
}

// AudioEstimate describes the download size and available storage for an audio module.
type AudioEstimate struct {
	Label         string `json:"label"`
	Module        string `json:"module"`
	DownloadBytes int64  `json:"downloadBytes"`
	RequiredBytes int64  `json:"requiredBytes"`
	FreeBytes     int64  `json:"freeBytes"`
	EnoughSpace   bool   `json:"enoughSpace"`
	Installed     bool   `json:"installed"`
	Error         string `json:"error,omitempty"`
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

// ResolveBibleAudioLabel picks the default audio catalog label for a Bible module.
func ResolveBibleAudioLabel(bible string) string {
	switch bible {
	case "Podcast":
		return "Bible Podcast (English)"
	case "AHGB", "AHGB-Int", "AHGB-Par", "AHGB-Dis", "AHGB-Lin", "ORB", "OIB", "OPB", "ODB", "OLB", "OHGB", "OHGBi":
		return "AHGB (Hebrew & Greek; slow; verse-by-verse)"
	}
	if mod := septuagintAudioModule(bible); mod != "" {
		bible = mod
	}
	for _, item := range audioCatalog {
		if item.Module == bible {
			return item.Label
		}
	}
	return "NET (American accent; verse-by-verse)"
}

func septuagintAudioModule(abb string) string {
	switch strings.TrimSpace(abb) {
	case "ARLXX", "ARLXX-Int", "ARLXX-Par", "LXX", "LXX-int", "LXX-Int", "LXX1", "LXX1i":
		return "LXX"
	case "ARLXX-a", "ARLXX-Int-a", "ARLXX-Par-a", "LXX-a", "LXX-int-a", "LXX-Int-a", "LXX2", "LXX2i":
		return "LXX-a"
	default:
		return ""
	}
}

// EstimateAudio calculates the download size, required space, and free disk space.
func EstimateAudio(ctx context.Context, dataDir, label string) AudioEstimate {
	est := AudioEstimate{Label: label, EnoughSpace: true}
	item, ok := AudioByLabel(label)
	if !ok {
		est.Error = "unknown audio " + label
		return est
	}
	est.Module = item.Module
	dir := audioTargetDir(dataDir, item)
	est.Installed = dirHasFiles(dir)
	est.FreeBytes = diskFreeBytes(dataDir)

	blobs, err := listBlobs(ctx, item.Repo, branchMain)
	if err != nil {
		blobs, err = listBlobs(ctx, item.Repo, "master")
	}
	if err != nil {
		est.Error = err.Error()
		return est
	}
	var total int64
	var maxZip int64
	for _, b := range blobs {
		if item.Module == "Podcast" {
			if strings.Contains(b.Path, "/") {
				total += b.Size
			}
		} else if strings.HasSuffix(b.Path, ".zip") {
			total += b.Size
			if b.Size > maxZip {
				maxZip = b.Size
			}
		}
	}
	est.DownloadBytes = total
	if item.Module == "Podcast" {
		est.RequiredBytes = total
	} else {
		est.RequiredBytes = total + maxZip
	}
	if est.FreeBytes > 0 {
		est.EnoughSpace = est.FreeBytes >= est.RequiredBytes
	}
	return est
}

// AudioChoices lists every Bible audio and podcast the app can install.
func AudioChoices(dataDir string) []map[string]any {
	out := make([]map[string]any, 0, len(audioCatalog))
	for _, item := range audioCatalog {
		dir := audioTargetDir(dataDir, item)
		out = append(out, map[string]any{
			"label":     item.Label,
			"module":    item.Module,
			"installed": dirHasFiles(dir),
		})
	}
	return out
}

// Prepare checks the libraries and installs or upgrades what GitHub has changed.
func Prepare(ctx context.Context, req Request) Report {
	if req.DataDir == "" {
		req.DataDir = filepath.Join(req.UserDir, "data")
	}
	if req.CustomDir == "" {
		req.CustomDir = filepath.Join(req.UserDir, "data_custom")
	}
	report := Report{}
	emit := func(p Progress) {
		if req.Progress != nil {
			req.Progress(p)
		}
	}
	if req.AudioLabel != "" {
		item, ok := AudioByLabelWithCustom(ctx, req.DataDir, req.CustomDir, req.CustomToken, req.AudioLabel)
		if !ok {
			report.Errors = []string{"unknown audio " + req.AudioLabel}
			report.Message = report.Errors[0]
			return report
		}
		emit(Progress{Phase: "audio", Action: "check", Name: item.Module, Message: "Checking " + item.Module + " storage…"})
		est := EstimateAudioWithCustom(ctx, req.DataDir, req.CustomDir, req.CustomToken, req.AudioLabel)
		if est.FreeBytes > 0 && !est.EnoughSpace {
			msg := fmt.Sprintf("Not enough storage space for %s: need %s, available %s.", item.Module, formatBytes(est.RequiredBytes), formatBytes(est.FreeBytes))
			report.Errors = []string{msg}
			report.Message = msg
			emit(Progress{Phase: "done", Message: report.Message})
			return report
		}
		if item.Module == "Podcast" {
			emit(Progress{Phase: "podcast", Action: "check", Message: "Checking the podcast…"})
			if err := syncPodcast(ctx, req, &report, emit); err != nil && ctx.Err() == nil {
				report.Errors = append(report.Errors, err.Error())
			}
		} else if err := syncAudio(ctx, req, item, req.ReplaceAudio, &report, emit); err != nil && ctx.Err() == nil {
			report.Errors = append(report.Errors, err.Error())
		}
		finish(&report, req.DataDir)
		emit(Progress{Phase: "done", Message: report.Message})
		return report
	}

	ensureFolders(req)
	emit(Progress{Phase: "databases", Action: "check", Message: "Checking Bible data…"})
	if err := syncData(ctx, req, &report, emit); err != nil {
		if ctx.Err() != nil {
			report.Message = "cancelled"
			return report
		}
		report.Offline = true
		report.Errors = append(report.Errors, err.Error())
	}
	if !report.Offline {
		RefreshPublicAudioCatalog(ctx, req.DataDir)
		emit(Progress{Phase: "workspace", Action: "check", Message: "Checking the agent workspace…"})
		if err := syncWorkspace(ctx, req, &report, emit); err != nil && ctx.Err() == nil {
			report.Errors = append(report.Errors, "workspace: "+err.Error())
		}
		if strings.TrimSpace(req.CustomToken) != "" && ctx.Err() == nil {
			emit(Progress{Phase: "custom_data", Action: "check", Message: "Checking custom data…"})
			if err := syncCustomData(ctx, req, &report, emit); err != nil && ctx.Err() == nil {
				report.Errors = append(report.Errors, "custom_data: "+err.Error())
			}
		}
	}
	finish(&report, req.DataDir)
	emit(Progress{Phase: "done", Message: report.Message})
	return report
}

func finish(report *Report, dataDir string) {
	report.Missing = !corePresent(dataDir)
	switch {
	case report.Offline && report.Missing:
		report.Message = "Bible data is not installed and GitHub could not be reached."
	case report.Offline:
		report.Message = "Could not check for updates. The data already on this computer will be used."
	case report.Missing:
		report.Message = "Bible data is still missing."
	case len(report.Errors) > 0:
		report.Message = "Some files could not be downloaded."
	case report.Changed > 0:
		report.Message = fmt.Sprintf("Updated %d files.", report.Changed)
	default:
		report.Message = "Library is up to date."
	}
}

func corePresent(dataDir string) bool {
	for _, rel := range []string{"bibles/NET.bible", "cross-reference.sqlite"} {
		info, err := os.Stat(filepath.Join(dataDir, filepath.FromSlash(rel)))
		if err == nil && !info.IsDir() {
			return true
		}
	}
	return false
}

func ensureFolders(req Request) {
	for _, name := range []string{"lexicons", "commentaries", "audio", "bibles", "books", "clauses", "lookup", "tts"} {
		_ = os.MkdirAll(filepath.Join(req.CustomDir, name), 0o755)
	}
	for _, name := range []string{"notes", "images", "export", "bibles"} {
		_ = os.MkdirAll(filepath.Join(req.UserDir, name), 0o755)
	}
	_ = os.MkdirAll(filepath.Join(req.DataDir, "lookup"), 0o755)
	_ = os.MkdirAll(filepath.Join(req.DataDir, "tts"), 0o755)
}

func syncData(ctx context.Context, req Request, report *Report, emit func(Progress)) error {
	blobs, err := listBlobs(ctx, dataRepo, branchMain)
	if err != nil {
		return err
	}
	archives := groupArchives(blobs, dataPrefix)
	saveModuleCatalog(req.DataDir, archives)
	manifest := loadManifest(req.DataDir)
	dirty := false
	total := len(archives)
	replaced := false
	for i, item := range archives {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		targetRel := strings.TrimSuffix(item.ZipRel, ".zip")
		if IsLegacyVectorArchive(targetRel) {
			report.Skipped++
			continue
		}
		finalPath := filepath.Join(req.DataDir, filepath.FromSlash(targetRel))
		_, statErr := os.Stat(finalPath)
		local := statErr == nil
		// In SelectiveMode (Mobile), skip optional Bibles/Commentaries/Books that
		// are not already installed locally — they are downloaded on demand.
		if req.SelectiveMode && !local {
			if _, _, optional := ClassifyDataArchive(targetRel); optional {
				report.Skipped++
				continue
			}
		}
		remote := archiveSig(item.Parts)
		recorded, has := manifest[item.ZipRel]
		action := ResolveAction(local, false, recorded.Parts, has, remote.Parts)
		name := targetRel
		switch action {
		case "skip":
			report.Skipped++
			if i%40 == 0 {
				emit(Progress{Phase: "databases", Action: "skip", Index: i + 1, Total: total, Name: name})
			}
			continue
		case "seed":
			manifest[item.ZipRel] = remote
			dirty = true
			report.Seeded++
			continue
		}
		if !replaced && req.BeforeReplace != nil {
			req.BeforeReplace()
			replaced = true
		}
		verb := "Downloading"
		if action == "upgrade" {
			verb = "Upgrading"
		}
		emit(Progress{Phase: "databases", Action: action, Index: i + 1, Total: total, Name: name, Message: verb + " " + name})
		if err := fetchArchive(ctx, dataRepo, branchMain, req.DataDir, item, func(written, totalBytes int64) {
			emit(Progress{Phase: "databases", Action: action, Index: i + 1, Total: total, Name: name, Bytes: written, Size: totalBytes})
		}); err != nil {
			report.Errors = append(report.Errors, name+": "+err.Error())
			continue
		}
		manifest[item.ZipRel] = remote
		if err := saveManifest(req.DataDir, manifest); err != nil {
			report.Errors = append(report.Errors, name+": "+err.Error())
			continue
		}
		dirty = false
		report.Changed++
	}
	if dirty {
		_ = saveManifest(req.DataDir, manifest)
	}
	return nil
}

func fetchArchive(ctx context.Context, repo, branch, dataRoot string, item archive, onBytes func(int64, int64)) error {
	tmp, err := os.CreateTemp("", "biblemate-*.zip")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	tmp.Close()
	defer os.Remove(tmpName)
	for i, part := range item.Parts {
		partFile := tmpName
		if i == 0 {
			if err := downloadTo(ctx, repo, branch, part.Path, partFile, onBytes); err != nil {
				return err
			}
			continue
		}
		extra, err := os.CreateTemp("", "biblemate-part-*")
		if err != nil {
			return err
		}
		extraName := extra.Name()
		extra.Close()
		if err := downloadTo(ctx, repo, branch, part.Path, extraName, onBytes); err != nil {
			os.Remove(extraName)
			return err
		}
		if err := appendFile(partFile, extraName); err != nil {
			os.Remove(extraName)
			return err
		}
		os.Remove(extraName)
	}
	parent := filepath.Dir(filepath.Join(dataRoot, filepath.FromSlash(strings.TrimSuffix(item.ZipRel, ".zip"))))
	return installZip(tmpName, parent)
}

func appendFile(dest, src string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dest, os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func syncPodcast(ctx context.Context, req Request, report *Report, emit func(Progress)) error {
	blobs, err := listBlobs(ctx, podcastRepo, branchMain)
	if err != nil {
		return err
	}
	var files []blob
	for _, item := range blobs {
		if strings.Contains(item.Path, "/") {
			files = append(files, item)
		}
	}
	root := filepath.Join(req.DataDir, "podcast")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	manifest := loadManifest(root)
	var mu sync.Mutex
	dirty := false
	type job struct {
		index  int
		item   blob
		action string
	}
	var jobs []job
	total := len(files)
	for i, item := range files {
		finalPath := filepath.Join(root, filepath.FromSlash(item.Path))
		_, statErr := os.Stat(finalPath)
		recorded, has := manifest[item.Path]
		action := ResolveAction(statErr == nil, false, recorded.Parts, has, []string{item.SHA})
		if action == "skip" {
			report.Skipped++
			continue
		}
		if action == "seed" {
			manifest[item.Path] = signature{Parts: []string{item.SHA}}
			dirty = true
			report.Seeded++
			continue
		}
		jobs = append(jobs, job{index: i + 1, item: item, action: action})
	}
	if dirty {
		_ = saveManifest(root, manifest)
	}
	if len(jobs) == 0 {
		return nil
	}
	if req.BeforeReplace != nil {
		req.BeforeReplace()
	}
	workers := 4
	if workers > len(jobs) {
		workers = len(jobs)
	}
	work := make(chan job)
	var wg sync.WaitGroup
	for n := 0; n < workers; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range work {
				if ctx.Err() != nil {
					return
				}
				finalPath := filepath.Join(root, filepath.FromSlash(job.item.Path))
				_ = os.MkdirAll(filepath.Dir(finalPath), 0o755)
				emit(Progress{Phase: "podcast", Action: job.action, Index: job.index, Total: total, Name: job.item.Path})
				tmp := finalPath + ".partial"
				err := downloadTo(ctx, podcastRepo, branchMain, job.item.Path, tmp, nil)
				if err == nil {
					err = os.Rename(tmp, finalPath)
				}
				os.Remove(tmp)
				mu.Lock()
				if err != nil {
					report.Errors = append(report.Errors, job.item.Path+": "+err.Error())
				} else {
					manifest[job.item.Path] = signature{Parts: []string{job.item.SHA}}
					dirty = true
					report.Changed++
				}
				mu.Unlock()
			}
		}()
	}
	for _, job := range jobs {
		select {
		case <-ctx.Done():
			close(work)
			wg.Wait()
			return ctx.Err()
		case work <- job:
		}
	}
	close(work)
	wg.Wait()
	mu.Lock()
	needSave := dirty
	mu.Unlock()
	if needSave {
		_ = saveManifest(root, manifest)
	}
	return nil
}

func syncWorkspace(ctx context.Context, req Request, report *Report, emit func(Progress)) error {
	blobs, err := listBlobs(ctx, workspaceRepo, branchMain)
	if err != nil {
		return err
	}
	var zipSHA string
	for _, item := range blobs {
		if item.Path == "manual_setup.zip" {
			zipSHA = item.SHA
			break
		}
	}
	if zipSHA == "" {
		return fmt.Errorf("manual_setup.zip was not found")
	}
	manifest := loadManifest(req.UserDir)
	recorded, has := manifest["manual_setup.zip"]
	_, markerErr := os.Stat(filepath.Join(req.UserDir, "AGENTS.md"))
	action := ResolveAction(markerErr == nil, false, recorded.Parts, has, []string{zipSHA})
	// AGENTS.md stands in for the unpacked workspace. An existing workspace
	// with no recorded version is accepted, then upgraded only when GitHub changes.
	if action == "seed" {
		manifest["manual_setup.zip"] = signature{Parts: []string{zipSHA}}
		if err := saveManifest(req.UserDir, manifest); err != nil {
			return err
		}
		report.Seeded++
		return nil
	}
	if action == "skip" {
		report.Skipped++
		return nil
	}
	emit(Progress{Phase: "workspace", Action: action, Index: 1, Total: 1, Name: "manual_setup.zip"})
	tmp, err := os.CreateTemp("", "biblemate-workspace-*.zip")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	tmp.Close()
	defer os.Remove(tmpName)
	if err := downloadTo(ctx, workspaceRepo, branchMain, "manual_setup.zip", tmpName, nil); err != nil {
		return err
	}
	if err := installWorkspace(tmpName, req.UserDir); err != nil {
		return err
	}
	manifest["manual_setup.zip"] = signature{Parts: []string{zipSHA}}
	if err := saveManifest(req.UserDir, manifest); err != nil {
		return err
	}
	report.Changed++
	return nil
}

func installWorkspace(zipPath, root string) error {
	stage, err := os.MkdirTemp("", "biblemate-workspace-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err := unzip(zipPath, stage); err != nil {
		return err
	}
	return walkCopy(stage, root, "")
}

func walkCopy(stage, root, rel string) error {
	src := stage
	if rel != "" {
		src = filepath.Join(stage, filepath.FromSlash(rel))
	}
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	dest := root
	if rel != "" {
		dest = filepath.Join(root, filepath.FromSlash(rel))
	}
	if info.IsDir() {
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		if rel != "" {
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return err
			}
		}
		for _, entry := range entries {
			next := entry.Name()
			if rel != "" {
				next = rel + "/" + entry.Name()
			}
			if err := walkCopy(stage, root, next); err != nil {
				return err
			}
		}
		return nil
	}
	_, statErr := os.Stat(dest)
	if !keepWorkspaceFile(rel, statErr == nil) {
		return nil
	}
	return replacePath(dest, src)
}

func syncAudio(ctx context.Context, req Request, item audioModule, force bool, report *Report, emit func(Progress)) error {
	if item.Custom {
		ctx = WithToken(ctx, req.CustomToken)
	}
	dir := audioTargetDirFor(req.DataDir, req.CustomDir, item)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	repoBranch := branchMain
	blobs, err := listBlobs(ctx, item.Repo, repoBranch)
	if err != nil {
		blobs, err = listBlobs(ctx, item.Repo, "master")
		if err != nil {
			return err
		}
		repoBranch = "master"
	}
	var zips []blob
	for _, file := range blobs {
		if strings.HasSuffix(file.Path, ".zip") {
			zips = append(zips, file)
		}
	}
	manifest := loadManifest(dir)
	// Self-heal manifests that were falsely seeded after a partial download.
	if !force && len(manifest) > 1 && countAudioEntries(dir) < len(manifest) {
		manifest = map[string]signature{}
	}
	// Only treat an unmanifested non-empty directory as a legacy pre-installed
	// library; once a manifest exists, any unrecorded zip must be downloaded.
	hadLegacy := len(manifest) == 0 && dirHasFiles(dir)
	dirty := false
	for i, file := range zips {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		recorded, has := manifest[file.Path]
		action := ResolveAction(hadLegacy || has, force, recorded.Parts, has, []string{file.SHA})
		if action == "skip" {
			report.Skipped++
			continue
		}
		if action == "seed" {
			manifest[file.Path] = signature{Parts: []string{file.SHA}}
			dirty = true
			report.Seeded++
			continue
		}
		if req.BeforeReplace != nil {
			req.BeforeReplace()
		}
		emit(Progress{Phase: "audio", Action: action, Index: i + 1, Total: len(zips), Name: item.Module + "/" + file.Path})
		tmp, err := os.CreateTemp("", "biblemate-audio-*.zip")
		if err != nil {
			report.Errors = append(report.Errors, file.Path+": "+err.Error())
			continue
		}
		tmpName := tmp.Name()
		tmp.Close()
		err = downloadTo(ctx, item.Repo, repoBranch, file.Path, tmpName, func(written, total int64) {
			emit(Progress{Phase: "audio", Action: action, Index: i + 1, Total: len(zips), Name: item.Module, Bytes: written, Size: total})
		})
		if err == nil {
			err = installZip(tmpName, dir)
		}
		os.Remove(tmpName)
		if err != nil {
			report.Errors = append(report.Errors, file.Path+": "+err.Error())
			continue
		}
		manifest[file.Path] = signature{Parts: []string{file.SHA}}
		_ = saveManifest(dir, manifest)
		dirty = false
		report.Changed++
	}
	if dirty {
		_ = saveManifest(dir, manifest)
	}
	return nil
}

func countAudioEntries(dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, entry := range entries {
		if entry.Name() != ManifestName && !strings.HasSuffix(entry.Name(), ".partial") {
			n++
		}
	}
	return n
}

func dirHasFiles(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if entry.Name() != ManifestName && !strings.HasSuffix(entry.Name(), ".partial") {
			return true
		}
	}
	return false
}
