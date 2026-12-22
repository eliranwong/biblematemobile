package install

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// ModuleInfo describes an installable/deletable Bible, Commentary, or Book module
// discovered dynamically from the GitHub data repository.
type ModuleInfo struct {
	Category  string `json:"category"`  // "bibles", "commentaries", "books"
	Name      string `json:"name"`      // e.g. "ESV", "cCBSC", "Easton"
	TargetRel string `json:"targetRel"` // e.g. "bibles/ESV.bible"
	ZipRel    string `json:"zipRel"`    // e.g. "bibles/ESV.bible.zip"
	SizeBytes int64  `json:"sizeBytes"` // compressed download size or local file size
	Installed bool   `json:"installed"`
	Core      bool   `json:"core,omitempty"`
	Custom    bool   `json:"custom,omitempty"`
}

type cachedModuleEntry struct {
	Category  string `json:"category"`
	Name      string `json:"name"`
	TargetRel string `json:"targetRel"`
	ZipRel    string `json:"zipRel"`
	Parts     []blob `json:"parts"`
	SizeBytes int64  `json:"sizeBytes"`
}

var (
	modInstallMu   sync.Mutex
	modInstallLock = map[string]*sync.Mutex{}
)

func moduleLock(key string) *sync.Mutex {
	modInstallMu.Lock()
	defer modInstallMu.Unlock()
	m, ok := modInstallLock[key]
	if !ok {
		m = &sync.Mutex{}
		modInstallLock[key] = m
	}
	return m
}

func isStarterBible(name string) bool {
	switch strings.ToUpper(strings.TrimSpace(name)) {
	case "NET", "KJV":
		return true
	}
	return false
}

func isStarterCommentary(name string) bool {
	switch strings.ToUpper(strings.TrimSpace(name)) {
	case "AIC", "CAIC":
		return true
	}
	return false
}

// ClassifyDataArchive determines whether a data archive (targetRel like
// "bibles/ESV.bible") belongs to a selective/on-demand module category.
// Returns (category, moduleName, isOptional).
func ClassifyDataArchive(targetRel string) (category, name string, optional bool) {
	rel := filepath.ToSlash(strings.TrimPrefix(targetRel, "/"))
	switch {
	case strings.HasPrefix(rel, "bibles/") && strings.HasSuffix(strings.ToLower(rel), ".bible"):
		base := strings.TrimPrefix(rel, "bibles/")
		if strings.Contains(base, "/") {
			return "", "", false
		}
		name = strings.TrimSuffix(base, filepath.Ext(base))
		return "bibles", name, !isStarterBible(name)
	case strings.HasPrefix(rel, "commentaries/") && strings.HasSuffix(strings.ToLower(rel), ".commentary"):
		base := strings.TrimPrefix(rel, "commentaries/")
		if strings.Contains(base, "/") {
			return "", "", false
		}
		name = strings.TrimSuffix(base, filepath.Ext(base))
		return "commentaries", name, !isStarterCommentary(name)
	case strings.HasPrefix(rel, "books/") && strings.HasSuffix(strings.ToLower(rel), ".book"):
		base := strings.TrimPrefix(rel, "books/")
		if strings.Contains(base, "/") {
			return "", "", false
		}
		name = strings.TrimSuffix(base, filepath.Ext(base))
		return "books", name, true
	default:
		return "", "", false
	}
}

// IsLegacyVectorArchive reports whether an archive belongs to the retired
// vectors/ directory (replaced by study_titles.sqlite + offline Smart Search).
func IsLegacyVectorArchive(targetRel string) bool {
	rel := filepath.ToSlash(strings.TrimPrefix(targetRel, "/"))
	return strings.HasPrefix(rel, "vectors/")
}

func moduleCatalogPath(dataDir string) string {
	return filepath.Join(dataDir, "module_catalog.json")
}

func saveModuleCatalog(dataDir string, archives []archive) {
	if dataDir == "" || len(archives) == 0 {
		return
	}
	var entries []cachedModuleEntry
	for _, item := range archives {
		targetRel := strings.TrimSuffix(item.ZipRel, ".zip")
		cat, name, _ := ClassifyDataArchive(targetRel)
		if cat == "" || name == "" {
			continue
		}
		var sz int64
		for _, p := range item.Parts {
			sz += p.Size
		}
		entries = append(entries, cachedModuleEntry{
			Category:  cat,
			Name:      name,
			TargetRel: targetRel,
			ZipRel:    item.ZipRel,
			Parts:     item.Parts,
			SizeBytes: sz,
		})
	}
	if len(entries) == 0 {
		return
	}
	_ = os.MkdirAll(dataDir, 0o755)
	if raw, err := json.Marshal(entries); err == nil {
		_ = os.WriteFile(moduleCatalogPath(dataDir), raw, 0o644)
	}
}

func loadModuleCatalog(dataDir string) []cachedModuleEntry {
	if dataDir == "" {
		return nil
	}
	raw, err := os.ReadFile(moduleCatalogPath(dataDir))
	if err != nil {
		return nil
	}
	var entries []cachedModuleEntry
	if json.Unmarshal(raw, &entries) != nil {
		return nil
	}
	return entries
}

// RefreshModuleCatalog fetches the current GitHub data tree and caches all
// discoverable Bibles, Commentaries, and Books into module_catalog.json.
func RefreshModuleCatalog(ctx context.Context, dataDir string) ([]cachedModuleEntry, error) {
	blobs, err := listBlobs(ctx, dataRepo, branchMain)
	if err != nil {
		return loadModuleCatalog(dataDir), err
	}
	archives := groupArchives(blobs, dataPrefix)
	saveModuleCatalog(dataDir, archives)
	return loadModuleCatalog(dataDir), nil
}

// ListModules returns all known modules in category ("bibles", "commentaries",
// "books", or "" for all), merging the cached/remote GitHub catalog with locally
// installed files.
func ListModules(ctx context.Context, dataDir, category string, refresh bool) []ModuleInfo {
	catFilter := strings.ToLower(strings.TrimSpace(category))
	var catalog []cachedModuleEntry
	if refresh {
		catalog, _ = RefreshModuleCatalog(ctx, dataDir)
	} else {
		catalog = loadModuleCatalog(dataDir)
		if len(catalog) == 0 && ctx != nil {
			catalog, _ = RefreshModuleCatalog(ctx, dataDir)
		}
	}

	byKey := map[string]ModuleInfo{}
	for _, e := range catalog {
		if catFilter != "" && e.Category != catFilter {
			continue
		}
		_, _, optional := ClassifyDataArchive(e.TargetRel)
		localPath := filepath.Join(dataDir, filepath.FromSlash(e.TargetRel))
		info, err := os.Stat(localPath)
		installed := err == nil && !info.IsDir()
		sz := e.SizeBytes
		if installed && info.Size() > 0 {
			sz = info.Size()
		}
		k := e.Category + "/" + strings.ToLower(e.Name)
		byKey[k] = ModuleInfo{
			Category:  e.Category,
			Name:      e.Name,
			TargetRel: e.TargetRel,
			ZipRel:    e.ZipRel,
			SizeBytes: sz,
			Installed: installed,
			Core:      !optional,
		}
	}

	// Also include locally installed files even when offline or not in remote catalog.
	scanCats := []struct {
		cat string
		ext string
	}{
		{"bibles", ".bible"},
		{"commentaries", ".commentary"},
		{"books", ".book"},
	}
	for _, sc := range scanCats {
		if catFilter != "" && sc.cat != catFilter {
			continue
		}
		dir := filepath.Join(dataDir, sc.cat)
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, de := range entries {
			if de.IsDir() || !strings.HasSuffix(strings.ToLower(de.Name()), sc.ext) {
				continue
			}
			name := strings.TrimSuffix(de.Name(), filepath.Ext(de.Name()))
			k := sc.cat + "/" + strings.ToLower(name)
			if existing, ok := byKey[k]; ok {
				existing.Installed = true
				if fi, err := de.Info(); err == nil && fi.Size() > 0 {
					existing.SizeBytes = fi.Size()
				}
				byKey[k] = existing
				continue
			}
			targetRel := sc.cat + "/" + de.Name()
			_, _, optional := ClassifyDataArchive(targetRel)
			var sz int64
			if fi, err := de.Info(); err == nil {
				sz = fi.Size()
			}
			byKey[k] = ModuleInfo{
				Category:  sc.cat,
				Name:      name,
				TargetRel: targetRel,
				ZipRel:    targetRel + ".zip",
				SizeBytes: sz,
				Installed: true,
				Core:      !optional,
			}
		}
	}

	out := make([]ModuleInfo, 0, len(byKey))
	for _, m := range byKey {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Category != out[j].Category {
			return out[i].Category < out[j].Category
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

// InstallModule downloads and extracts a single module (Bible, Commentary, or Book)
// on demand from GitHub into req.DataDir, updating manifest.json.
func InstallModule(ctx context.Context, req Request, category, name string) (string, error) {
	cat := strings.ToLower(strings.TrimSpace(category))
	name = strings.TrimSpace(name)
	if req.DataDir == "" || cat == "" || name == "" {
		return "", fmt.Errorf("invalid module request")
	}

	lockKey := cat + "/" + strings.ToLower(name)
	mu := moduleLock(lockKey)
	mu.Lock()
	defer mu.Unlock()

	findEntry := func(entries []cachedModuleEntry) (cachedModuleEntry, bool) {
		for _, e := range entries {
			if e.Category != cat {
				continue
			}
			if strings.EqualFold(e.Name, name) || (cat == "commentaries" && strings.EqualFold(e.Name, "c"+name)) {
				return e, true
			}
		}
		return cachedModuleEntry{}, false
	}

	catalog := loadModuleCatalog(req.DataDir)
	entry, ok := findEntry(catalog)
	if !ok {
		refreshed, err := RefreshModuleCatalog(ctx, req.DataDir)
		if err != nil && len(refreshed) == 0 {
			return "", fmt.Errorf("could not reach GitHub to download %s: %w", name, err)
		}
		entry, ok = findEntry(refreshed)
		if !ok {
			return "", fmt.Errorf("module %s/%s not found in catalog", cat, name)
		}
	}

	finalPath := filepath.Join(req.DataDir, filepath.FromSlash(entry.TargetRel))
	if info, err := os.Stat(finalPath); err == nil && !info.IsDir() {
		return finalPath, nil
	}

	emit := func(p Progress) {
		if req.Progress != nil {
			req.Progress(p)
		}
	}

	item := archive{ZipRel: entry.ZipRel, Parts: entry.Parts}
	emit(Progress{
		Phase:   "module",
		Action:  "download",
		Name:    entry.Name,
		Message: "Downloading " + entry.Name + "…",
		Size:    entry.SizeBytes,
	})
	if err := fetchArchive(ctx, dataRepo, branchMain, req.DataDir, item, func(written, totalBytes int64) {
		if totalBytes <= 0 {
			totalBytes = entry.SizeBytes
		}
		emit(Progress{
			Phase:   "module",
			Action:  "download",
			Name:    entry.Name,
			Message: "Downloading " + entry.Name + "…",
			Bytes:   written,
			Size:    totalBytes,
		})
	}); err != nil {
		emit(Progress{Phase: "module", Action: "error", Name: entry.Name, Message: err.Error()})
		return "", err
	}

	manifest := loadManifest(req.DataDir)
	manifest[entry.ZipRel] = archiveSig(entry.Parts)
	_ = saveManifest(req.DataDir, manifest)

	emit(Progress{Phase: "module", Action: "done", Name: entry.Name, Message: entry.Name + " ready"})
	return finalPath, nil
}

// DeleteModule deletes a locally installed optional Bible, Commentary, or Book
// file to free storage space and removes its entry from manifest.json.
func DeleteModule(dataDir, category, name string) (int64, error) {
	cat := strings.ToLower(strings.TrimSpace(category))
	name = strings.TrimSpace(name)
	if dataDir == "" || cat == "" || name == "" {
		return 0, fmt.Errorf("invalid module delete request")
	}
	var ext string
	switch cat {
	case "bibles":
		ext = ".bible"
	case "commentaries":
		ext = ".commentary"
	case "books":
		ext = ".book"
	default:
		return 0, fmt.Errorf("unsupported module category %q", cat)
	}
	targetRel := cat + "/" + name + ext
	if _, _, optional := ClassifyDataArchive(targetRel); !optional {
		return 0, fmt.Errorf("%s is a core starter module and cannot be deleted", name)
	}

	fullPath := filepath.Join(dataDir, filepath.FromSlash(targetRel))
	info, err := os.Stat(fullPath)
	if err != nil {
		return 0, fmt.Errorf("%s is not installed", name)
	}
	freed := info.Size()
	if err := os.Remove(fullPath); err != nil {
		return 0, err
	}
	// Clean up SQLite WAL/SHM sidecars if any
	_ = os.Remove(fullPath + "-wal")
	_ = os.Remove(fullPath + "-shm")

	manifest := loadManifest(dataDir)
	delete(manifest, targetRel+".zip")
	_ = saveManifest(dataDir, manifest)
	return freed, nil
}

// RefreshCustomModuleCatalog fetches the private accordbible/data_custom tree
// using token and caches discoverable Bibles/Commentaries/Books into
// customDir/module_catalog.json.
func RefreshCustomModuleCatalog(ctx context.Context, customDir, token string) ([]cachedModuleEntry, error) {
	token = strings.TrimSpace(token)
	if customDir == "" || token == "" {
		return loadModuleCatalog(customDir), nil
	}
	authCtx := WithToken(ctx, token)
	blobs, err := listBlobs(authCtx, customDataRepo, branchMain)
	if err != nil {
		return loadModuleCatalog(customDir), err
	}
	archives := groupArchives(blobs, customDataPrefix)
	saveModuleCatalog(customDir, archives)
	return loadModuleCatalog(customDir), nil
}

// ListModulesWithCustom merges public modules from dataDir with private/custom
// modules from customDir (when token is valid or custom modules are already installed).
func ListModulesWithCustom(ctx context.Context, dataDir, customDir, token, category string, refresh bool) []ModuleInfo {
	out := ListModules(ctx, dataDir, category, refresh)
	token = strings.TrimSpace(token)
	if customDir == "" {
		return out
	}

	catFilter := strings.ToLower(strings.TrimSpace(category))
	var customCatalog []cachedModuleEntry
	if token != "" {
		if refresh {
			customCatalog, _ = RefreshCustomModuleCatalog(ctx, customDir, token)
		} else {
			customCatalog = loadModuleCatalog(customDir)
			if len(customCatalog) == 0 && ctx != nil {
				customCatalog, _ = RefreshCustomModuleCatalog(ctx, customDir, token)
			}
		}
	}

	byKey := map[string]ModuleInfo{}
	for _, e := range customCatalog {
		if catFilter != "" && e.Category != catFilter {
			continue
		}
		localPath := filepath.Join(customDir, filepath.FromSlash(e.TargetRel))
		info, err := os.Stat(localPath)
		installed := err == nil && !info.IsDir()
		sz := e.SizeBytes
		if installed && info.Size() > 0 {
			sz = info.Size()
		}
		k := e.Category + "/" + strings.ToLower(e.Name)
		byKey[k] = ModuleInfo{
			Category:  e.Category,
			Name:      e.Name,
			TargetRel: e.TargetRel,
			ZipRel:    e.ZipRel,
			SizeBytes: sz,
			Installed: installed,
			Core:      false,
			Custom:    true,
		}
	}

	// Include locally installed custom modules even when offline.
	scanCats := []struct {
		cat string
		ext string
	}{
		{"bibles", ".bible"},
		{"commentaries", ".commentary"},
		{"books", ".book"},
	}
	for _, sc := range scanCats {
		if catFilter != "" && sc.cat != catFilter {
			continue
		}
		entries, err := os.ReadDir(filepath.Join(customDir, sc.cat))
		if err != nil {
			continue
		}
		for _, de := range entries {
			if de.IsDir() || !strings.HasSuffix(strings.ToLower(de.Name()), sc.ext) {
				continue
			}
			name := strings.TrimSuffix(de.Name(), filepath.Ext(de.Name()))
			k := sc.cat + "/" + strings.ToLower(name)
			if existing, ok := byKey[k]; ok {
				existing.Installed = true
				if fi, err := de.Info(); err == nil && fi.Size() > 0 {
					existing.SizeBytes = fi.Size()
				}
				byKey[k] = existing
				continue
			}
			targetRel := sc.cat + "/" + de.Name()
			var sz int64
			if fi, err := de.Info(); err == nil {
				sz = fi.Size()
			}
			byKey[k] = ModuleInfo{
				Category:  sc.cat,
				Name:      name,
				TargetRel: targetRel,
				ZipRel:    targetRel + ".zip",
				SizeBytes: sz,
				Installed: true,
				Core:      false,
				Custom:    true,
			}
		}
	}

	for _, m := range byKey {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Category != out[j].Category {
			return out[i].Category < out[j].Category
		}
		if strings.ToLower(out[i].Name) != strings.ToLower(out[j].Name) {
			return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
		}
		return !out[i].Custom && out[j].Custom
	})
	return out
}

// InstallModuleWithCustom downloads a single module from either the public
// biblematedata repo or (when custom is true, or as an automatic fallback when
// a Developer Data Token is configured) the private accordbible/data_custom repo.
func InstallModuleWithCustom(ctx context.Context, req Request, category, name string, custom bool) (string, error) {
	if !custom {
		p, err := InstallModule(ctx, req, category, name)
		if err == nil || strings.TrimSpace(req.CustomToken) == "" || req.CustomDir == "" {
			return p, err
		}
		// Automatic fallback: if a module wasn't in the public catalog (e.g. a custom Bible),
		// try installing from accordbible/data_custom.
	}

	cat := strings.ToLower(strings.TrimSpace(category))
	name = strings.TrimSpace(name)
	token := strings.TrimSpace(req.CustomToken)
	if req.CustomDir == "" || token == "" || cat == "" || name == "" {
		return "", fmt.Errorf("developer data token is required to download custom module %s", name)
	}

	lockKey := "custom:" + cat + "/" + strings.ToLower(name)
	mu := moduleLock(lockKey)
	mu.Lock()
	defer mu.Unlock()

	findEntry := func(entries []cachedModuleEntry) (cachedModuleEntry, bool) {
		for _, e := range entries {
			if e.Category != cat {
				continue
			}
			if strings.EqualFold(e.Name, name) || (cat == "commentaries" && strings.EqualFold(e.Name, "c"+name)) {
				return e, true
			}
		}
		return cachedModuleEntry{}, false
	}

	catalog := loadModuleCatalog(req.CustomDir)
	entry, ok := findEntry(catalog)
	if !ok {
		refreshed, err := RefreshCustomModuleCatalog(ctx, req.CustomDir, token)
		if err != nil && len(refreshed) == 0 {
			return "", fmt.Errorf("could not reach GitHub custom data for %s: %w", name, err)
		}
		entry, ok = findEntry(refreshed)
		if !ok {
			return "", fmt.Errorf("custom module %s/%s not found", cat, name)
		}
	}

	finalPath := filepath.Join(req.CustomDir, filepath.FromSlash(entry.TargetRel))
	if info, err := os.Stat(finalPath); err == nil && !info.IsDir() {
		return finalPath, nil
	}

	emit := func(p Progress) {
		if req.Progress != nil {
			req.Progress(p)
		}
	}

	authCtx := WithToken(ctx, token)
	item := archive{ZipRel: entry.ZipRel, Parts: entry.Parts}
	emit(Progress{
		Phase:   "module",
		Action:  "download",
		Name:    entry.Name,
		Message: "Downloading " + entry.Name + "…",
		Size:    entry.SizeBytes,
	})
	if err := fetchArchive(authCtx, customDataRepo, branchMain, req.CustomDir, item, func(written, totalBytes int64) {
		if totalBytes <= 0 {
			totalBytes = entry.SizeBytes
		}
		emit(Progress{
			Phase:   "module",
			Action:  "download",
			Name:    entry.Name,
			Message: "Downloading " + entry.Name + "…",
			Bytes:   written,
			Size:    totalBytes,
		})
	}); err != nil {
		emit(Progress{Phase: "module", Action: "error", Name: entry.Name, Message: err.Error()})
		return "", err
	}

	manifest := loadManifest(req.CustomDir)
	manifest[entry.ZipRel] = archiveSig(entry.Parts)
	_ = saveManifest(req.CustomDir, manifest)

	emit(Progress{Phase: "module", Action: "done", Name: entry.Name, Message: entry.Name + " ready"})
	return finalPath, nil
}

// DeleteModuleWithCustom deletes either a public optional module from dataDir
// or a custom module from customDir.
func DeleteModuleWithCustom(dataDir, customDir, category, name string, custom bool) (int64, error) {
	if !custom {
		return DeleteModule(dataDir, category, name)
	}
	cat := strings.ToLower(strings.TrimSpace(category))
	name = strings.TrimSpace(name)
	if customDir == "" || cat == "" || name == "" {
		return 0, fmt.Errorf("invalid custom module delete request")
	}
	var ext string
	switch cat {
	case "bibles":
		ext = ".bible"
	case "commentaries":
		ext = ".commentary"
	case "books":
		ext = ".book"
	default:
		return 0, fmt.Errorf("unsupported module category %q", cat)
	}
	targetRel := cat + "/" + name + ext
	fullPath := filepath.Join(customDir, filepath.FromSlash(targetRel))
	info, err := os.Stat(fullPath)
	if err != nil {
		return 0, fmt.Errorf("%s is not installed", name)
	}
	freed := info.Size()
	if err := os.Remove(fullPath); err != nil {
		return 0, err
	}
	_ = os.Remove(fullPath + "-wal")
	_ = os.Remove(fullPath + "-shm")

	manifest := loadManifest(customDir)
	delete(manifest, targetRel+".zip")
	_ = saveManifest(customDir, manifest)
	return freed, nil
}
