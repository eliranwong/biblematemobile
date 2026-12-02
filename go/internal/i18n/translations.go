package i18n

import (
	_ "embed"
	"encoding/json"
	"sync"
)

//go:embed translations_data.json
var translationsJSON []byte

type TranslationBundle struct {
	Eng map[string]string `json:"eng"`
	TC  map[string]string `json:"tc"`
	SC  map[string]string `json:"sc"`
}

var (
	once   sync.Once
	bundle TranslationBundle
)

func load() {
	once.Do(func() {
		_ = json.Unmarshal(translationsJSON, &bundle)
		if bundle.Eng == nil {
			bundle.Eng = map[string]string{}
		}
		if bundle.TC == nil {
			bundle.TC = map[string]string{}
		}
		if bundle.SC == nil {
			bundle.SC = map[string]string{}
		}
	})
}

// Get returns the translated string for the given UI language ("eng", "tc", "sc").
func Get(lang, key string) string {
	load()
	switch lang {
	case "tc":
		if v, ok := bundle.TC[key]; ok {
			return v
		}
	case "sc":
		if v, ok := bundle.SC[key]; ok {
			return v
		}
	default:
		if v, ok := bundle.Eng[key]; ok {
			return v
		}
	}
	return key
}

// Bundle returns all translation maps for the frontend.
func Bundle() TranslationBundle {
	load()
	return bundle
}
