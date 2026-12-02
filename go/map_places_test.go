package mobileapp

import (
	"encoding/base64"
	"strings"
	"testing"

	"BibleMateMobile/internal/config"
	"BibleMateMobile/internal/staticdata"
)

func TestEncodeQRIsPNG(t *testing.T) {
	app := &App{}
	data := app.EncodeQR("https://web.biblemate.ai/?bbt=NET&bb=43&bc=3&bv=16")
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(data, prefix) {
		t.Fatalf("qr = %.40s", data)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(data, prefix))
	if err != nil || len(raw) < 8 || string(raw[:8]) != "\x89PNG\r\n\x1a\n" {
		t.Fatalf("not a png: %v len %d", err, len(raw))
	}
	if app.EncodeQR("  ") != "" {
		t.Fatal("blank text should not encode")
	}
}

func englishApp(t *testing.T) *App {
	t.Helper()
	app := &App{cfg: config.NewManager()}
	app.cfg.Settings.UiLanguage = "eng"
	return app
}

func TestListMapPlacesIncludesJerusalem(t *testing.T) {
	app := englishApp(t)
	places := app.ListMapPlaces()
	if len(places) < 1000 {
		t.Fatalf("expected the full place catalog, got %d", len(places))
	}
	found := false
	for _, place := range places {
		if place.Name == "Jerusalem" && place.Lat != 0 {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("Jerusalem is missing from the distance list")
	}
}

func TestSearchMapLocationsChapter(t *testing.T) {
	app := englishApp(t)
	places := app.SearchMapLocations("John 3")
	names := map[string]bool{}
	for _, place := range places {
		names[place.Name] = true
	}
	for _, want := range []string{"Judaea", "Aenon", "Salim", "Jordan"} {
		if !names[want] {
			t.Fatalf("John 3 missing %s in %+v", want, places)
		}
	}
	if len(app.SearchMapLocations("John 3:1")) != 0 {
		t.Fatal("John 3:1 has no indexed places")
	}
	journey := app.SearchMapLocations("Genesis 20:1")
	if len(journey) < 3 || journey[0].ID != "BL661" || journey[1].ID != "BL1090" || journey[2].ID != "BL459" {
		t.Fatalf("Genesis 20:1 order = %+v", journey)
	}
}

func TestMatchNamedPlacesComma(t *testing.T) {
	locs := map[string]staticdata.LocationTuple{
		"BL1": {"Jerusalem", 31.7, 35.2},
		"BL2": {"Bethlehem", 31.7, 35.2},
		"BL3": {"New Jerusalem", 0.0, 0.0},
	}
	got := matchNamedPlaces(locs, "Jerusalem, Bethlehem")
	if len(got) != 2 {
		t.Fatalf("expected Jerusalem and Bethlehem, got %+v", got)
	}
	names := map[string]bool{}
	for _, place := range got {
		names[place.Name] = true
	}
	if !names["Jerusalem"] || !names["Bethlehem"] {
		t.Fatalf("missing a city: %+v", got)
	}
	all := matchNamedPlaces(locs, "Jerusalem")
	if len(all) != 2 {
		t.Fatalf("a single name should keep every match, got %+v", all)
	}
}
