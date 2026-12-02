package mapimg

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func TestRouteUsesTilesAndDrawsTheLine(t *testing.T) {
	tile := image.NewRGBA(image.Rect(0, 0, tileSize, tileSize))
	draw.Draw(tile, tile.Bounds(), &image.Uniform{color.RGBA{200, 30, 30, 255}}, image.Point{}, draw.Src)
	calls := 0
	res, err := Render([]Stop{
		{Name: "Jerusalem", Lat: 31.777, Lng: 35.235},
		{Name: "Damascus", Lat: 33.513, Lng: 36.292},
	}, func(z, x, y int) (image.Image, error) {
		calls++
		if z < 2 || z > 11 {
			t.Fatalf("zoom %d", z)
		}
		return tile, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls == 0 || calls > 30 {
		t.Fatalf("tiles %d", calls)
	}
	if !res.Tiles || len(res.Pins) != 2 {
		t.Fatalf("tiles %v pins %d", res.Tiles, len(res.Pins))
	}
	b := res.Image.Bounds()
	for _, p := range res.Pins {
		if p.X < 0 || p.Y < 0 || p.X >= float64(b.Dx()) || p.Y >= float64(b.Dy()) {
			t.Fatalf("pin outside %+v in %v", p, b)
		}
	}
	// Damascus is north of Jerusalem, so it sits higher on the page.
	if res.Pins[1].Y >= res.Pins[0].Y {
		t.Fatalf("north pin should be higher: %+v", res.Pins)
	}
	corner := res.Image.RGBAAt(1, 1)
	if corner.R < 150 {
		t.Fatalf("corner %+v", corner)
	}
	if blues(res.Image) < 40 {
		t.Fatalf("route pixels %d", blues(res.Image))
	}
}

func TestRouteWithoutTiles(t *testing.T) {
	res, err := Render([]Stop{
		{Lat: 31.7, Lng: 35.2},
		{Lat: 32.5, Lng: 35.8},
		{Lat: 31.7, Lng: 35.2},
	}, func(z, x, y int) (image.Image, error) {
		return nil, errOffline
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Tiles {
		t.Fatal("tiles were reported without a tile")
	}
	if len(res.Pins) != 3 || res.Pins[2].N != 3 {
		t.Fatalf("pins %+v", res.Pins)
	}
	corner := res.Image.RGBAAt(1, 1)
	if corner.R < 180 || corner.G < 180 {
		t.Fatalf("parchment %+v", corner)
	}
	if blues(res.Image) < 20 {
		t.Fatal("the route was not drawn")
	}
}

func TestPlacesDrawOneLine(t *testing.T) {
	places := []Stop{
		{Name: "Jerusalem", Lat: 31.777, Lng: 35.235},
		{Name: "Damascus", Lat: 33.513, Lng: 36.292},
		{Name: "Joppa", Lat: 32.05, Lng: 34.75},
	}
	plain, err := RenderPlaces(places, -1, -1, func(int, int, int) (image.Image, error) {
		return nil, errOffline
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(plain.Pins) != 3 {
		t.Fatalf("pins %d", len(plain.Pins))
	}
	if blues(plain.Image) != 0 {
		t.Fatalf("a map without From and To drew a line: %d", blues(plain.Image))
	}
	lined, err := RenderPlaces(places, 0, 1, func(int, int, int) (image.Image, error) {
		return nil, errOffline
	})
	if err != nil {
		t.Fatal(err)
	}
	if blues(lined.Image) < 20 {
		t.Fatalf("the From–To line was not drawn: %d", blues(lined.Image))
	}
	reds := 0
	b := lined.Image.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := lined.Image.RGBAAt(x, y)
			if c.R > 160 && c.G < 90 && c.B < 80 {
				reds++
			}
		}
	}
	if reds < 30 {
		t.Fatalf("pins %d", reds)
	}
}

func TestRejectsEmpty(t *testing.T) {
	if _, err := Render(nil, nil); err == nil {
		t.Fatal("expected an error")
	}
	if _, err := Render([]Stop{{Lat: 120, Lng: 10}}, nil); err == nil {
		t.Fatal("expected an error for a place off the map")
	}
}

var errOffline = errString("offline")

type errString string

func (e errString) Error() string { return string(e) }

func blues(img *image.RGBA) int {
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.B > 180 && c.R < 80 && c.G < 140 {
				n++
			}
		}
	}
	return n
}
