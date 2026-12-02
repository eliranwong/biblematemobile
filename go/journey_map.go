package mobileapp

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"BibleMateMobile/internal/mapimg"

)

// JourneyPin is the pixel center of one numbered stop on the exported picture.
type JourneyPin struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	N int     `json:"n"`
}

// JourneyPicture is the map under the labels the window draws on top.
type JourneyPicture struct {
	PNG    string       `json:"png"`
	Width  int          `json:"width"`
	Height int          `json:"height"`
	Pins   []JourneyPin `json:"pins"`
	Tiles  bool         `json:"tiles"`
}

// RenderMapPicture draws the places on the search map. fromID and toID, when
// both are among those places, are joined by one line. Tiles are used when the
// network answers.
func (a *App) RenderMapPicture(places []MapPlace, fromID, toID string) (JourneyPicture, error) {
	if len(places) > 1200 {
		places = places[:1200]
	}
	points := make([]mapimg.Stop, 0, len(places))
	from, to := -1, -1
	for _, p := range places {
		if p.Lat < -85 || p.Lat > 85 || p.Lng < -180 || p.Lng > 180 {
			continue
		}
		if p.ID == fromID {
			from = len(points)
		}
		if p.ID == toID {
			to = len(points)
		}
		points = append(points, mapimg.Stop{Name: p.Name, Lat: p.Lat, Lng: p.Lng})
	}
	client := &http.Client{Timeout: 12 * time.Second}
	res, err := mapimg.RenderPlaces(points, from, to, func(z, x, y int) (image.Image, error) {
		return a.fetchOSMTile(client, z, x, y)
	})
	if err != nil {
		return JourneyPicture{}, err
	}
	return pictureFrom(res)
}

// RenderJourneyMap draws the stops in order. Map tiles are used when the
// network answers; otherwise the route is drawn on a plain background.
func (a *App) RenderJourneyMap(stops []MapPlace) (JourneyPicture, error) {
	if len(stops) > 80 {
		stops = stops[:80]
	}
	points := make([]mapimg.Stop, 0, len(stops))
	for _, s := range stops {
		points = append(points, mapimg.Stop{Name: s.Name, Lat: s.Lat, Lng: s.Lng})
	}
	client := &http.Client{Timeout: 12 * time.Second}
	res, err := mapimg.Render(points, func(z, x, y int) (image.Image, error) {
		return a.fetchOSMTile(client, z, x, y)
	})
	if err != nil {
		return JourneyPicture{}, err
	}
	return pictureFrom(res)
}

func pictureFrom(res mapimg.Result) (JourneyPicture, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, res.Image); err != nil {
		return JourneyPicture{}, err
	}
	pins := make([]JourneyPin, len(res.Pins))
	for i, p := range res.Pins {
		pins[i] = JourneyPin{X: p.X, Y: p.Y, N: p.N}
	}
	b := res.Image.Bounds()
	return JourneyPicture{
		PNG:    base64.StdEncoding.EncodeToString(buf.Bytes()),
		Width:  b.Dx(),
		Height: b.Dy(),
		Pins:   pins,
		Tiles:  res.Tiles,
	}, nil
}

func (a *App) fetchOSMTile(client *http.Client, z, x, y int) (image.Image, error) {
	url := fmt.Sprintf("https://tile.openstreetmap.org/%d/%d/%d.png", z, x, y)
	req, err := http.NewRequestWithContext(a.ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "BibleMateAI/1.0 (desktop; journey map)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil, fmt.Errorf("tile %s", resp.Status)
	}
	img, _, err := image.Decode(io.LimitReader(resp.Body, 1<<20))
	return img, err
}

// SavePNG writes a picture the window has already composed. An empty path
// means the save dialog was cancelled.
func (a *App) SavePNG(defaultName, payload string) (string, error) {
	payload = strings.TrimSpace(payload)
	if i := strings.Index(payload, ","); strings.HasPrefix(payload, "data:") && i >= 0 {
		payload = payload[i+1:]
	}
	payload = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == ' ' {
			return -1
		}
		return r
	}, payload)
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return "", err
	}
	if len(raw) < 8 || raw[0] != 0x89 {
		return "", fmt.Errorf("not a png")
	}
	path := a.uniqueExportPath(cleanPNGName(defaultName))
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		return "", err
	}
	a.notifyExport(path)
	return path, nil
}

func cleanPNGName(name string) string {
	name = strings.TrimSpace(filepath.Base(name))
	if name == "" || name == "." || name == ".." {
		name = "journey.png"
	}
	if !strings.HasSuffix(strings.ToLower(name), ".png") {
		name += ".png"
	}
	return name
}
