package mcp_tools

import (
	_ "embed"
	"encoding/json"
	"sync"
)

//go:embed mcp_data.json
var mcpDataJSON []byte

//go:embed prompts/system_tool_selection_full.md
var PromptFull string

//go:embed prompts/system_tool_selection_lite.md
var PromptLite string

//go:embed prompts/system_tool_selection_mini.md
var PromptMini string

//go:embed prompts/system_tool_selection_mini_web.md
var PromptMiniWeb string

type Data struct {
	Tools    map[string]string         `json:"tools"`
	Elements map[string]map[string]any `json:"elements"`
}

var (
	once sync.Once
	data Data
)

func Get() *Data {
	once.Do(func() {
		_ = json.Unmarshal(mcpDataJSON, &data)
	})
	return &data
}
