package staticdata

import (
	_ "embed"
	"encoding/json"
	"sync"
)

//go:embed static_data.json
var staticDataJSON []byte

type BibleEvent struct {
	Year      string `json:"year"`
	Event     string `json:"event"`
	Reference string `json:"reference"`
	Linked    bool   `json:"linked"`
}

type LocationTuple []any // [name, lat, lng]

type Data struct {
	BibleEvents      []BibleEvent             `json:"bible_events"`
	BibleLocations   map[string]LocationTuple `json:"bible_locations"`
	BibleLocationsSC map[string]LocationTuple `json:"bible_locations_sc"`
	BibleLocationsTC map[string]LocationTuple `json:"bible_locations_tc"`
	BibleNames       map[string]string        `json:"bible_names"`
	BibleTimelines   map[string][]string      `json:"bible_timelines"`
	CRBooks          map[string]int           `json:"cr_books"`
	LexicalData      map[string][]string      `json:"lexical_data"`
	Readings         map[string][]string      `json:"readings"`
}

var (
	once sync.Once
	data Data
)

func Get() *Data {
	once.Do(func() {
		_ = json.Unmarshal(staticDataJSON, &data)
	})
	return &data
}
