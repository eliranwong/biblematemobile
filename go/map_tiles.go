package mobileapp

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// OpenStreetMap refuses a tile when the request looks like an unnamed app.
// The desktop window asks from http://wails.localhost, and that address is
// refused. Android’s web view is refused for the same reason. The app asks
// in its own name, then gives the picture to the map.

const mapTileUserAgent = "BibleMate/1.0 (+https://biblemate.ai)"

const mapTileTTL = 7 * 24 * time.Hour

var mapTileClient = &http.Client{Timeout: 20 * time.Second}

func parseMapTile(path string) (z, x, y int, ok bool) {
	rest := strings.TrimPrefix(path, "/maptile/")
	if rest == path {
		return 0, 0, 0, false
	}
	parts := strings.Split(rest, "/")
	if len(parts) != 3 || !strings.HasSuffix(parts[2], ".png") {
		return 0, 0, 0, false
	}
	parts[2] = strings.TrimSuffix(parts[2], ".png")
	var err error
	if z, err = strconv.Atoi(parts[0]); err != nil {
		return 0, 0, 0, false
	}
	if x, err = strconv.Atoi(parts[1]); err != nil {
		return 0, 0, 0, false
	}
	if y, err = strconv.Atoi(parts[2]); err != nil {
		return 0, 0, 0, false
	}
	if z < 0 || z > 19 || x < 0 || y < 0 {
		return 0, 0, 0, false
	}
	limit := 1 << z
	if x >= limit || y >= limit {
		return 0, 0, 0, false
	}
	return z, x, y, true
}

func (a *App) mapTileFile(z, x, y int) string {
	return filepath.Join(a.cfg.DataDir, "map-tiles", strconv.Itoa(z), strconv.Itoa(x), strconv.Itoa(y)+".png")
}

func (a *App) mapTileBytes(ctx context.Context, z, x, y int) ([]byte, error) {
	fp := a.mapTileFile(z, x, y)
	if info, err := os.Stat(fp); err == nil && time.Since(info.ModTime()) < mapTileTTL {
		if b, err := os.ReadFile(fp); err == nil && len(b) > 8 && b[0] == 0x89 {
			return b, nil
		}
	}
	b, err := downloadMapTile(ctx, z, x, y)
	if err != nil {
		if stale, readErr := os.ReadFile(fp); readErr == nil && len(stale) > 8 && stale[0] == 0x89 {
			return stale, nil
		}
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(fp), 0o755); err == nil {
		tmp := fp + ".tmp"
		if writeErr := os.WriteFile(tmp, b, 0o644); writeErr == nil {
			_ = os.Rename(tmp, fp)
		}
	}
	return b, nil
}

func downloadMapTile(ctx context.Context, z, x, y int) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	url := fmt.Sprintf("https://tile.openstreetmap.org/%d/%d/%d.png", z, x, y)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", mapTileUserAgent)
	resp, err := mapTileClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.Header.Get("X-Blocked") != "" || resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tile %d/%d/%d refused", z, x, y)
	}
	if len(body) < 8 || body[0] != 0x89 || body[1] != 'P' {
		return nil, fmt.Errorf("tile %d/%d/%d is not a picture", z, x, y)
	}
	return body, nil
}

func (a *App) serveMapTile(w http.ResponseWriter, r *http.Request) bool {
	z, x, y, ok := parseMapTile(r.URL.Path)
	if !ok {
		return false
	}
	b, err := a.mapTileBytes(r.Context(), z, x, y)
	if err != nil || len(b) == 0 {
		http.Error(w, "tile unavailable", http.StatusBadGateway)
		return true
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=604800")
	_, _ = w.Write(b)
	return true
}
