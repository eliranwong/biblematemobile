package mobileapp

import (
	"context"
	"testing"
)

func TestParseMapTile(t *testing.T) {
	z, x, y, ok := parseMapTile("/maptile/8/150/100.png")
	if !ok || z != 8 || x != 150 || y != 100 {
		t.Fatalf("got %d %d %d %v", z, x, y, ok)
	}
	if _, _, _, ok := parseMapTile("/maptile/8/999/100.png"); ok {
		t.Fatal("x past the zoom limit")
	}
	if _, _, _, ok := parseMapTile("/maptile/../etc/passwd"); ok {
		t.Fatal("path outside the tile grid")
	}
	if _, _, _, ok := parseMapTile("/dbimage/8/150/100.png"); ok {
		t.Fatal("other media path")
	}
}

func TestDownloadMapTileIsAPicture(t *testing.T) {
	b, err := downloadMapTile(context.Background(), 8, 150, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) < 100 || b[0] != 0x89 || b[1] != 'P' {
		t.Fatalf("not a png (%d bytes)", len(b))
	}
}
