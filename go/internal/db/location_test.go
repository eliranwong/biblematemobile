package db

import (
	"os"
	"strings"
	"testing"
)

func TestJerusalemLocationPoint(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/data/exlb3.data"
	if _, err := os.Stat(path); err != nil {
		t.Skip("location database not installed")
	}
	name, lat, lng := FetchLocationPoint(path, "exlbli", "BL636")
	if name != "Jerusalem" || lat < 31 || lat > 32 || lng < 35 || lng > 36 {
		t.Fatalf("Jerusalem = %s %.4f %.4f", name, lat, lng)
	}
	pins := FetchLocationPoints(path, "exlbli", []string{"BL636", "nope", "BL636"})
	if len(pins) != 1 || pins[0].Name != "Jerusalem" {
		t.Fatalf("pins = %+v", pins)
	}
	if _, lat, lng := FetchLocationPoint(path, "exlbl", "BL636"); lat != 0 || lng != 0 {
		t.Fatal("article table was accepted as a coordinate table")
	}
	raw := `<ref onclick="openHtmlImage('exlbl/BL636.png')"><img src="photos.png" alt="Small Map"></ref><p>Jerusalem</p>`
	clean := StripLocationChrome(raw)
	if strings.Contains(clean, "openHtmlImage") || strings.Contains(clean, "photos.png") || !strings.Contains(clean, "Jerusalem") {
		t.Fatalf("cleaned = %s", clean)
	}
}

func TestGoogleEarthLinkLanguages(t *testing.T) {
	earth := "https://earth.google.com/web/@31.777444,35.234935,654a,1336d,35y,0h,0t,0r"
	eng := AddGoogleEarthLink(`<ref>Click HERE for a Live Google Map</ref>`, earth, "eng")
	if !strings.Contains(eng, ">Google Map</ref>") || !strings.Contains(eng, ">Google Earth</ref>") || !strings.Contains(eng, earth) {
		t.Fatalf("english = %s", eng)
	}
	tc := AddGoogleEarthLink(`<ref>點擊此處查看即時 Google 地圖</ref>`, earth, "tc")
	if !strings.Contains(tc, ">Google 地圖</ref>") || !strings.Contains(tc, ">Google 地球</ref>") || strings.Contains(tc, "點擊此處") {
		t.Fatalf("traditional = %s", tc)
	}
	sc := AddGoogleEarthLink(`<ref>点击此处查看即时 Google 地图</ref>`, earth, "sc")
	if !strings.Contains(sc, ">Google 地图</ref>") || !strings.Contains(sc, ">Google 地球</ref>") || strings.Contains(sc, "点击此处") {
		t.Fatalf("simplified = %s", sc)
	}
	if got := AddGoogleEarthLink(`<p>no map</p>`, earth, "tc"); got != `<p>no map</p>` {
		t.Fatalf("unchanged = %s", got)
	}
}
