package install

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// CustomAccessResult reports whether a Developer Data Token can read accordbible/data_custom.
type CustomAccessResult struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

type catalogFile struct {
	Audio []audioModule `json:"audio"`
}

type verifyCacheEntry struct {
	result CustomAccessResult
	at     time.Time
}

var (
	verifyMu    sync.Mutex
	verifyCache = map[string]verifyCacheEntry{}
)

// VerifyCustomAccess checks whether token has read access to accordbible/data_custom.
func VerifyCustomAccess(ctx context.Context, token string) CustomAccessResult {
	token = strings.TrimSpace(token)
	if token == "" {
		return CustomAccessResult{OK: false}
	}
	verifyMu.Lock()
	if entry, ok := verifyCache[token]; ok && time.Since(entry.at) < 5*time.Minute {
		verifyMu.Unlock()
		return entry.result
	}
	verifyMu.Unlock()

	authCtx := WithToken(ctx, token)
	req, err := ghRequest(authCtx, http.MethodGet, "https://api.github.com/repos/"+customDataRepo)
	if err != nil {
		return CustomAccessResult{OK: false, Error: err.Error()}
	}
	resp, err := ghClient.Do(req)
	if err != nil {
		return CustomAccessResult{OK: false, Error: err.Error()}
	}
	defer resp.Body.Close()

	var res CustomAccessResult
	switch resp.StatusCode {
	case http.StatusOK:
		res = CustomAccessResult{OK: true}
	case http.StatusUnauthorized:
		res = CustomAccessResult{OK: false, Error: "Invalid or expired GitHub token."}
	case http.StatusForbidden:
		res = CustomAccessResult{OK: false, Error: "Token lacks Contents (Read-only) access."}
	case http.StatusNotFound:
		res = CustomAccessResult{OK: false, Error: "Repository not found or token lacks read access."}
	default:
		res = CustomAccessResult{OK: false, Error: fmt.Sprintf("GitHub returned %s", resp.Status)}
	}

	verifyMu.Lock()
	verifyCache[token] = verifyCacheEntry{result: res, at: time.Now()}
	verifyMu.Unlock()
	return res
}

func loadCachedCatalog(path string, markCustom bool) []audioModule {
	if path == "" {
		return nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var cf catalogFile
	if err := json.Unmarshal(raw, &cf); err != nil || len(cf.Audio) == 0 {
		return nil
	}
	if markCustom {
		for i := range cf.Audio {
			cf.Audio[i].Custom = true
		}
	}
	return cf.Audio
}

func saveCachedCatalog(path string, body []byte) {
	if path == "" || len(body) == 0 {
		return
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	_ = os.WriteFile(path, body, 0o644)
}

// RefreshPublicAudioCatalog fetches audio_catalog.json from biblematedata, falling back to local cache and built-in catalog.
func RefreshPublicAudioCatalog(ctx context.Context, dataDir string) []audioModule {
	cachePath := ""
	if dataDir != "" {
		cachePath = filepath.Join(dataDir, ".audio_catalog.json")
	}
	if ctx != nil {
		if body, err := fetchRepoFile(ctx, dataRepo, branchMain, "audio_catalog.json"); err == nil {
			var cf catalogFile
			if json.Unmarshal(body, &cf) == nil && len(cf.Audio) > 0 {
				saveCachedCatalog(cachePath, body)
				return cf.Audio
			}
		}
	}
	if cached := loadCachedCatalog(cachePath, false); len(cached) > 0 {
		return cached
	}
	out := make([]audioModule, len(audioCatalog))
	copy(out, audioCatalog)
	return out
}

// RefreshCustomAudioCatalog fetches custom_catalog.json from accordbible/data_custom when token is valid.
func RefreshCustomAudioCatalog(ctx context.Context, customDir, token string) []audioModule {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil
	}
	cachePath := ""
	if customDir != "" {
		cachePath = filepath.Join(customDir, ".custom_catalog.json")
	}
	if ctx != nil {
		authCtx := WithToken(ctx, token)
		if body, err := fetchRepoFile(authCtx, customDataRepo, branchMain, "custom_catalog.json"); err == nil {
			var cf catalogFile
			if json.Unmarshal(body, &cf) == nil && len(cf.Audio) > 0 {
				for i := range cf.Audio {
					cf.Audio[i].Custom = true
				}
				saveCachedCatalog(cachePath, body)
				return cf.Audio
			}
		}
	}
	return loadCachedCatalog(cachePath, true)
}

// LoadAudioCatalog returns public audio modules plus custom private audio modules when token has valid access.
func LoadAudioCatalog(ctx context.Context, dataDir, customDir, token string) []audioModule {
	pub := RefreshPublicAudioCatalog(ctx, dataDir)
	token = strings.TrimSpace(token)
	if token == "" {
		return pub
	}
	if ctx != nil && !VerifyCustomAccess(ctx, token).OK {
		return pub
	}
	custom := RefreshCustomAudioCatalog(ctx, customDir, token)
	if len(custom) == 0 {
		return pub
	}
	out := make([]audioModule, 0, len(pub)+len(custom))
	out = append(out, pub...)
	out = append(out, custom...)
	return out
}

func audioTargetDirFor(dataDir, customDir string, item audioModule) string {
	if item.Custom && customDir != "" {
		return filepath.Join(customDir, "audio", "bibles", item.Module, item.Folder)
	}
	return audioTargetDir(dataDir, item)
}

// AudioByLabelWithCustom looks up an audio module across public and (when authorized) custom catalogs.
func AudioByLabelWithCustom(ctx context.Context, dataDir, customDir, token, label string) (audioModule, bool) {
	for _, item := range LoadAudioCatalog(ctx, dataDir, customDir, token) {
		if item.Label == label {
			return item, true
		}
	}
	return audioModule{}, false
}

func dirSizeBytes(dir string) int64 {
	var total int64
	_ = filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

// AudioChoicesWithCustom lists public audio choices and (when token is valid) custom audio choices.
func AudioChoicesWithCustom(ctx context.Context, dataDir, customDir, token string) []map[string]any {
	catalog := LoadAudioCatalog(ctx, dataDir, customDir, token)
	out := make([]map[string]any, 0, len(catalog))
	for _, item := range catalog {
		dir := audioTargetDirFor(dataDir, customDir, item)
		out = append(out, map[string]any{
			"label":     item.Label,
			"module":    item.Module,
			"installed": dirHasFiles(dir),
			"custom":    item.Custom,
		})
	}
	return out
}

func resolveAudioByLabelForDisk(ctx context.Context, dataDir, customDir, token, label string) (audioModule, bool) {
	item, ok := AudioByLabelWithCustom(ctx, dataDir, customDir, token, label)
	if !ok && customDir != "" {
		for _, c := range loadCachedCatalog(filepath.Join(customDir, ".custom_catalog.json"), true) {
			if c.Label == label {
				return c, true
			}
		}
	}
	return item, ok
}

// AudioSizeWithCustom returns the total disk size in bytes for a single installed audio package.
func AudioSizeWithCustom(ctx context.Context, dataDir, customDir, token, label string) int64 {
	item, ok := resolveAudioByLabelForDisk(ctx, dataDir, customDir, token, label)
	if !ok {
		return 0
	}
	dir := audioTargetDirFor(dataDir, customDir, item)
	if !dirHasFiles(dir) {
		return 0
	}
	return dirSizeBytes(dir)
}

// DeleteAudioWithCustom removes an installed audio package and returns the freed bytes.
func DeleteAudioWithCustom(ctx context.Context, dataDir, customDir, token, label string) (int64, error) {
	item, ok := resolveAudioByLabelForDisk(ctx, dataDir, customDir, token, label)
	if !ok {
		return 0, fmt.Errorf("unknown audio %s", label)
	}
	dir := audioTargetDirFor(dataDir, customDir, item)
	if !dirHasFiles(dir) {
		return 0, nil
	}
	freed := dirSizeBytes(dir)
	if err := os.RemoveAll(dir); err != nil {
		return 0, err
	}
	if item.Module != "Podcast" {
		parent := filepath.Dir(dir)
		if entries, err := os.ReadDir(parent); err == nil && len(entries) == 0 {
			_ = os.Remove(parent)
		}
	}
	return freed, nil
}

// ResolveBibleAudioLabelWithCustom picks the default audio catalog label for a Bible module across public and custom catalogs.
func ResolveBibleAudioLabelWithCustom(ctx context.Context, dataDir, customDir, token, bible string) string {
	switch bible {
	case "Podcast":
		return "Bible Podcast (English)"
	case "AHGB", "AHGB-Int", "AHGB-Par", "AHGB-Dis", "AHGB-Lin", "ORB", "OIB", "OPB", "ODB", "OLB", "OHGB", "OHGBi":
		return "AHGB (Hebrew & Greek; slow; verse-by-verse)"
	}
	if mod := septuagintAudioModule(bible); mod != "" {
		bible = mod
	}
	for _, item := range LoadAudioCatalog(ctx, dataDir, customDir, token) {
		if item.Module == bible {
			return item.Label
		}
	}
	return "NET (American accent; verse-by-verse)"
}

// EstimateAudioWithCustom estimates download size and required storage for a public or private audio package.
func EstimateAudioWithCustom(ctx context.Context, dataDir, customDir, token, label string) AudioEstimate {
	est := AudioEstimate{Label: label, EnoughSpace: true}
	item, ok := AudioByLabelWithCustom(ctx, dataDir, customDir, token, label)
	if !ok {
		est.Error = "unknown audio " + label
		return est
	}
	est.Module = item.Module
	dir := audioTargetDirFor(dataDir, customDir, item)
	est.Installed = dirHasFiles(dir)
	est.FreeBytes = diskFreeBytes(filepath.Dir(dir))
	if est.FreeBytes == 0 {
		est.FreeBytes = diskFreeBytes(dataDir)
	}

	reqCtx := ctx
	if item.Custom {
		reqCtx = WithToken(ctx, token)
	}
	blobs, err := listBlobs(reqCtx, item.Repo, branchMain)
	if err != nil {
		blobs, err = listBlobs(reqCtx, item.Repo, "master")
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

func syncCustomData(ctx context.Context, req Request, report *Report, emit func(Progress)) error {
	token := strings.TrimSpace(req.CustomToken)
	if token == "" {
		return nil
	}
	if !VerifyCustomAccess(ctx, token).OK {
		return nil
	}
	authCtx := WithToken(ctx, token)
	RefreshCustomAudioCatalog(ctx, req.CustomDir, token)

	blobs, err := listBlobs(authCtx, customDataRepo, branchMain)
	if err != nil {
		return err
	}
	archives := groupArchives(blobs, customDataPrefix)
	saveModuleCatalog(req.CustomDir, archives)
	manifest := loadManifest(req.CustomDir)

	// Check free storage before downloading pending custom archives.
	var pendingBytes, maxArchive int64
	for _, item := range archives {
		targetRel := strings.TrimSuffix(item.ZipRel, ".zip")
		if IsLegacyVectorArchive(targetRel) {
			continue
		}
		finalPath := filepath.Join(req.CustomDir, filepath.FromSlash(targetRel))
		_, statErr := os.Stat(finalPath)
		local := statErr == nil
		if req.SelectiveMode && !local {
			if cat, _, _ := ClassifyDataArchive(targetRel); cat != "" {
				continue
			}
		}
		remote := archiveSig(item.Parts)
		recorded, has := manifest[item.ZipRel]
		action := ResolveAction(local, false, recorded.Parts, has, remote.Parts)
		if action == "download" || action == "upgrade" {
			var sz int64
			for _, p := range item.Parts {
				sz += p.Size
			}
			pendingBytes += sz
			if sz > maxArchive {
				maxArchive = sz
			}
		}
	}
	if pendingBytes > 0 {
		// Unpacked SQLite files are roughly 2.5x compressed zip size; require at least pendingBytes + maxArchive.
		needed := pendingBytes*2 + maxArchive
		if free := diskFreeBytes(req.CustomDir); free > 0 && free < needed {
			return fmt.Errorf("not enough storage space for custom data: need ~%s, available %s", formatBytes(needed), formatBytes(free))
		}
	}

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
		finalPath := filepath.Join(req.CustomDir, filepath.FromSlash(targetRel))
		_, statErr := os.Stat(finalPath)
		local := statErr == nil
		if req.SelectiveMode && !local {
			if cat, _, _ := ClassifyDataArchive(targetRel); cat != "" {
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
				emit(Progress{Phase: "custom_data", Action: "skip", Index: i + 1, Total: total, Name: name})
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
		emit(Progress{Phase: "custom_data", Action: action, Index: i + 1, Total: total, Name: name, Message: verb + " " + name})
		if err := fetchArchive(authCtx, customDataRepo, branchMain, req.CustomDir, item, func(written, totalBytes int64) {
			emit(Progress{Phase: "custom_data", Action: action, Index: i + 1, Total: total, Name: name, Bytes: written, Size: totalBytes})
		}); err != nil {
			report.Errors = append(report.Errors, "custom/"+name+": "+err.Error())
			continue
		}
		manifest[item.ZipRel] = remote
		if err := saveManifest(req.CustomDir, manifest); err != nil {
			report.Errors = append(report.Errors, "custom/"+name+": "+err.Error())
			continue
		}
		dirty = false
		report.Changed++
	}
	if dirty {
		_ = saveManifest(req.CustomDir, manifest)
	}
	return nil
}
