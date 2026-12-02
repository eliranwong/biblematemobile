// Package mapimg draws an ordered journey on a tile mosaic.
// The caller supplies the tiles, so a missing network still leaves the route.
package mapimg

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
)

const tileSize = 256

// Stop is one place on the journey, in the order the line is drawn.
type Stop struct {
	Name string
	Lat  float64
	Lng  float64
}

// Pin is the pixel center of a numbered stop on the finished picture.
type Pin struct {
	X float64
	Y float64
	N int
}

// Result is the map picture and where each stop was drawn.
type Result struct {
	Image *image.RGBA
	Pins  []Pin
	Tiles bool
}

// Fetcher returns one map tile. A nil image or an error leaves that square blank.
type Fetcher func(z, x, y int) (image.Image, error)

// Render draws stops in order. The first stop is pin 1.
func Render(stops []Stop, fetch Fetcher) (Result, error) {
	img, pts, tiles, err := layout(stops, fetch)
	if err != nil {
		return Result{}, err
	}
	halo := color.RGBA{255, 255, 255, 255}
	route := color.RGBA{29, 78, 216, 255}
	for i := 1; i < len(pts); i++ {
		stroke(img, pts[i-1][0], pts[i-1][1], pts[i][0], pts[i][1], 5, halo)
	}
	for i := 1; i < len(pts); i++ {
		stroke(img, pts[i-1][0], pts[i-1][1], pts[i][0], pts[i][1], 2.6, route)
	}

	pins := make([]Pin, len(pts))
	for i, pt := range pts {
		n := i + 1
		r := pinRadius(n)
		disk(img, pt[0], pt[1], r+2, halo)
		disk(img, pt[0], pt[1], r, route)
		drawNumber(img, int(math.Round(pt[0])), int(math.Round(pt[1])), n, halo)
		pins[i] = Pin{X: pt[0], Y: pt[1], N: n}
	}
	return Result{Image: img, Pins: pins, Tiles: tiles}, nil
}

// RenderPlaces draws each place as a pin. from and to, when both point at
// different places, are joined by one straight line. The other places stay unconnected.
func RenderPlaces(places []Stop, from, to int, fetch Fetcher) (Result, error) {
	img, pts, tiles, err := layout(places, fetch)
	if err != nil {
		return Result{}, err
	}
	halo := color.RGBA{255, 255, 255, 255}
	route := color.RGBA{29, 78, 216, 255}
	if from >= 0 && to >= 0 && from < len(pts) && to < len(pts) && from != to {
		stroke(img, pts[from][0], pts[from][1], pts[to][0], pts[to][1], 5, halo)
		stroke(img, pts[from][0], pts[from][1], pts[to][0], pts[to][1], 2.6, route)
	}
	pinCol := color.RGBA{192, 57, 43, 255}
	pins := make([]Pin, len(pts))
	for i, pt := range pts {
		disk(img, pt[0], pt[1], 8, halo)
		disk(img, pt[0], pt[1], 6, pinCol)
		pins[i] = Pin{X: pt[0], Y: pt[1], N: i + 1}
	}
	return Result{Image: img, Pins: pins, Tiles: tiles}, nil
}

func layout(stops []Stop, fetch Fetcher) (*image.RGBA, [][2]float64, bool, error) {
	clean := make([]Stop, 0, len(stops))
	for _, s := range stops {
		if s.Lat >= -85 && s.Lat <= 85 && s.Lng >= -180 && s.Lng <= 180 {
			clean = append(clean, s)
		}
	}
	if len(clean) == 0 {
		return nil, nil, false, fmt.Errorf("add a place first")
	}
	if fetch == nil {
		fetch = func(int, int, int) (image.Image, error) { return nil, fmt.Errorf("no tiles") }
	}

	z, tx0, ty0, tx1, ty1 := frame(clean)
	width := (tx1 - tx0) * tileSize
	height := (ty1 - ty0) * tileSize
	if width < tileSize {
		width = tileSize
	}
	if height < tileSize {
		height = tileSize
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	paper := parchment()
	draw.Draw(img, img.Bounds(), paper, image.Point{}, draw.Src)

	tiles := false
	for ty := ty0; ty < ty1; ty++ {
		for tx := tx0; tx < tx1; tx++ {
			tile, err := fetch(z, tx, ty)
			if err != nil || tile == nil {
				continue
			}
			dest := image.Rect((tx-tx0)*tileSize, (ty-ty0)*tileSize, (tx-tx0+1)*tileSize, (ty-ty0+1)*tileSize)
			draw.Draw(img, dest, tile, tile.Bounds().Min, draw.Src)
			tiles = true
		}
	}

	pts := make([][2]float64, len(clean))
	for i, s := range clean {
		x, y := project(s.Lat, s.Lng, z)
		pts[i] = [2]float64{(x - float64(tx0)) * tileSize, (y - float64(ty0)) * tileSize}
	}
	return img, pts, tiles, nil
}

func frame(stops []Stop) (z, tx0, ty0, tx1, ty1 int) {
	lat0, lat1 := stops[0].Lat, stops[0].Lat
	lng0, lng1 := stops[0].Lng, stops[0].Lng
	for _, s := range stops[1:] {
		lat0 = math.Min(lat0, s.Lat)
		lat1 = math.Max(lat1, s.Lat)
		lng0 = math.Min(lng0, s.Lng)
		lng1 = math.Max(lng1, s.Lng)
	}
	dlat := math.Max(lat1-lat0, 0.35)
	dlng := math.Max(lng1-lng0, 0.35)
	lat0 = clamp(lat0-dlat*0.22, -85, 85)
	lat1 = clamp(lat1+dlat*0.22, -85, 85)
	lng0 = clamp(lng0-dlng*0.22, -180, 180)
	lng1 = clamp(lng1+dlng*0.22, -180, 180)

	z = 2
	tx0, ty0, tx1, ty1 = 0, 0, 1, 1
	for zoom := 11; zoom >= 2; zoom-- {
		west, north := project(lat1, lng0, zoom)
		east, south := project(lat0, lng1, zoom)
		if east < west {
			west, east = east, west
		}
		if south < north {
			north, south = south, north
		}
		x0 := int(math.Floor(west))
		y0 := int(math.Floor(north))
		x1 := int(math.Ceil(east))
		y1 := int(math.Ceil(south))
		limit := 1 << zoom
		if x0 < 0 {
			x0 = 0
		}
		if y0 < 0 {
			y0 = 0
		}
		if x1 > limit {
			x1 = limit
		}
		if y1 > limit {
			y1 = limit
		}
		if x1 <= x0 {
			x1 = x0 + 1
		}
		if y1 <= y0 {
			y1 = y0 + 1
		}
		z, tx0, ty0, tx1, ty1 = zoom, x0, y0, x1, y1
		tw, th := x1-x0, y1-y0
		if tw*th <= 30 && tw*tileSize <= 1400 && th*tileSize <= 1000 {
			break
		}
	}
	return z, tx0, ty0, tx1, ty1
}

func project(lat, lng float64, z int) (x, y float64) {
	n := math.Exp2(float64(z))
	x = (lng + 180) / 360 * n
	rad := lat * math.Pi / 180
	y = (1 - math.Log(math.Tan(rad)+1/math.Cos(rad))/math.Pi) / 2 * n
	return x, y
}

func parchment() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, tileSize, tileSize))
	base := color.RGBA{244, 239, 228, 255}
	grid := color.RGBA{226, 216, 196, 255}
	draw.Draw(img, img.Bounds(), &image.Uniform{base}, image.Point{}, draw.Src)
	for i := 0; i < tileSize; i += 32 {
		for p := 0; p < tileSize; p++ {
			img.SetRGBA(i, p, grid)
			img.SetRGBA(p, i, grid)
		}
	}
	return img
}

func stroke(img *image.RGBA, x0, y0, x1, y1, radius float64, col color.RGBA) {
	dx := x1 - x0
	dy := y1 - y0
	steps := int(math.Hypot(dx, dy))
	if steps < 1 {
		disk(img, x0, y0, radius, col)
		return
	}
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		disk(img, x0+dx*t, y0+dy*t, radius, col)
	}
}

func disk(img *image.RGBA, cx, cy, radius float64, col color.RGBA) {
	r := int(math.Ceil(radius))
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if float64(x*x+y*y) <= radius*radius {
				set(img, int(math.Round(cx))+x, int(math.Round(cy))+y, col)
			}
		}
	}
}

func set(img *image.RGBA, x, y int, col color.RGBA) {
	b := img.Bounds()
	if x < b.Min.X || y < b.Min.Y || x >= b.Max.X || y >= b.Max.Y {
		return
	}
	img.SetRGBA(x, y, col)
}

func pinRadius(n int) float64 {
	if n >= 100 {
		return 16
	}
	if n >= 10 {
		return 13
	}
	return 11
}

func drawNumber(img *image.RGBA, cx, cy, n int, col color.RGBA) {
	if n < 0 {
		n = 0
	}
	digits := []int{}
	if n == 0 {
		digits = []int{0}
	}
	for n > 0 {
		digits = append([]int{n % 10}, digits...)
		n /= 10
	}
	width := len(digits)*6 - 1
	x := cx - width/2
	y := cy - 3
	for _, d := range digits {
		blit(img, x, y, digitRows[d], col)
		x += 6
	}
}

func blit(img *image.RGBA, x, y int, rows [7]uint8, col color.RGBA) {
	for r, bits := range rows {
		for c := 0; c < 5; c++ {
			if bits&(1<<uint(4-c)) != 0 {
				set(img, x+c, y+r, col)
			}
		}
	}
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// 5×7 digits. Bit 4 of each row is the leftmost pixel.
var digitRows = [10][7]uint8{
	{0x0E, 0x11, 0x13, 0x15, 0x19, 0x11, 0x0E},
	{0x04, 0x0C, 0x04, 0x04, 0x04, 0x04, 0x0E},
	{0x0E, 0x11, 0x01, 0x02, 0x04, 0x08, 0x1F},
	{0x1E, 0x01, 0x01, 0x0E, 0x01, 0x01, 0x1E},
	{0x02, 0x06, 0x0A, 0x12, 0x1F, 0x02, 0x02},
	{0x1F, 0x10, 0x10, 0x1E, 0x01, 0x01, 0x1E},
	{0x0E, 0x10, 0x10, 0x1E, 0x11, 0x11, 0x0E},
	{0x1F, 0x01, 0x02, 0x04, 0x08, 0x08, 0x08},
	{0x0E, 0x11, 0x11, 0x0E, 0x11, 0x11, 0x0E},
	{0x0E, 0x11, 0x11, 0x0F, 0x01, 0x01, 0x0E},
}
