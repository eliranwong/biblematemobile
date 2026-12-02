package ai

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestParsePersonas(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "agents.md")
	body := "# AI Team\n\n## Passionate Evangelist\nSpeak plainly.\n### Role\nPreacher\n\n## Context Analyst\nTrace the setting.\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	got := ParsePersonas(path)
	if len(got) != 3 || got[0].Name != "Auto" || got[1].Name != "Passionate Evangelist" {
		t.Fatalf("personas = %#v", got)
	}
	if !strings.Contains(got[1].Description, "Speak plainly") || strings.Contains(got[1].Description, "Preacher") {
		t.Fatalf("description = %q", got[1].Description)
	}
}

func TestStreamEventsFromEachCLI(t *testing.T) {
	var kinds []string
	on := func(kind, content string) {
		if content == "" {
			t.Fatalf("empty %s", kind)
		}
		kinds = append(kinds, kind+":"+content)
	}
	parseStreamJSONEvent(map[string]any{"type": "thought", "data": "weighing the verse"}, on)
	parseStreamJSONEvent(map[string]any{"type": "text", "data": "The verse says"}, on)
	parseStreamJSONEvent(map[string]any{"type": "tool_call", "toolName": "bash", "rawInput": map[string]any{"command": "rg love"}}, on)
	parseStreamJSONEvent(map[string]any{
		"event": "step_update",
		"step_update": map[string]any{
			"step_type":      "agent_response",
			"text_delta":     "In the beginning",
			"thinking_delta": "opening line",
		},
	}, on)
	parseStreamJSONEvent(map[string]any{
		"type": "item.completed",
		"item": map[string]any{"type": "reasoning", "text": []any{map[string]any{"text": "the author is Paul"}}},
	}, on)
	parseStreamJSONEvent(map[string]any{
		"type": "item.completed",
		"item": map[string]any{
			"type":    "reasoning",
			"id":      "rs1",
			"summary": []any{map[string]any{"type": "summary_text", "text": "weighing the Greek"}},
		},
	}, on)
	parseStreamJSONEvent(map[string]any{
		"type": "stream_event",
		"event": map[string]any{
			"type":  "content_block_delta",
			"delta": map[string]any{"type": "thinking_delta", "thinking": "partial thought"},
		},
	}, on)
	parseStreamJSONEvent(map[string]any{
		"type":          "content_block_start",
		"content_block": map[string]any{"type": "tool_use", "name": "read_file"},
	}, on)
	joined := strings.Join(kinds, "\n")
	for _, want := range []string{"thinking:weighing the verse", "text:The verse says", "tool:Executing: bash", "text:In the beginning", "thinking:opening line", "thinking_item:reasoning\nthe author is Paul", "thinking_item:rs1\nweighing the Greek", "thinking:partial thought", "tool:Using tool: read_file"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %s in %s", want, joined)
		}
	}
}

func TestPlanWorkspaceLaunch(t *testing.T) {
	args, stdin, err := PlanWorkspaceLaunch("codex", "/ws", "hello", "", "", "")
	if err != nil || stdin != "hello" || !containsArg(args, "exec") || containsArg(args, "resume") || !containsArg(args, "show_raw_agent_reasoning=true") {
		t.Fatalf("codex args=%v stdin=%q err=%v", args, stdin, err)
	}
	args, stdin, err = PlanWorkspaceLaunch("codex", "/ws", "hello", "sess", "", "")
	if err != nil || stdin != "hello" || !containsArg(args, "resume") {
		t.Fatalf("codex resume args=%v err=%v", args, err)
	}

	args, stdin, err = PlanWorkspaceLaunch("grok", "/ws", "hello", "sess", "/tmp/p.txt", "follow the skills")
	if err != nil || stdin != "" || !containsArg(args, "--prompt-file") || !containsArg(args, "--resume") || !containsArg(args, "streaming-messages-json") || !containsArg(args, "--rules") {
		t.Fatalf("grok args=%v err=%v", args, err)
	}
	if _, _, err := PlanWorkspaceLaunch("grok", "/ws", "hello", "", "", ""); err == nil {
		t.Fatal("grok without a prompt file should fail")
	}

	args, _, err = PlanWorkspaceLaunch("claude", "/ws", "hello", "", "", "follow the skills")
	if err != nil || len(args) < 2 || args[len(args)-2] != "--" || args[len(args)-1] != "hello" || !containsArg(args, "--append-system-prompt") {
		t.Fatalf("claude args=%v err=%v", args, err)
	}
	args, _, err = PlanWorkspaceLaunch("agy", "/ws", "hello", "conv", "", "")
	if err != nil || !containsArg(args, "--conversation") || !containsArg(args, "conv") {
		t.Fatalf("agy args=%v err=%v", args, err)
	}
	if _, _, err := PlanWorkspaceLaunch("gemini_api", "/ws", "hello", "", "", ""); err == nil {
		t.Fatal("gemini api backend should be rejected")
	}
}

func TestAgyLiveStateReadsNestedConversation(t *testing.T) {
	state := &agyLiveState{}
	state.note(map[string]any{
		"type": "step_update",
		"step_update": map[string]any{
			"conversation_id": "main-1",
			"subagent_info": map[string]any{
				"conversation_id": "sub-9",
				"role":            "researcher",
			},
		},
	})
	main, _, _, subs := state.snapshot()
	if main != "main-1" || subs["sub-9"] != "researcher" {
		t.Fatalf("main=%s subs=%v", main, subs)
	}
	if got := sessionIDFromEvent(map[string]any{"type": "step_update", "step_update": map[string]any{"conversation_id": "main-1"}}); got != "main-1" {
		t.Fatalf("session = %s", got)
	}
}

func TestListMarkdownCommands(t *testing.T) {
	dir := t.TempDir()
	commands := filepath.Join(dir, "commands")
	if err := os.Mkdir(commands, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(commands, "daily-read.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(commands, "Bible.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := listMarkdownCommands(commands, filepath.Join(dir, "missing"))
	if len(got) != 2 || got[0] != "Bible" || got[1] != "daily-read" {
		t.Fatalf("commands = %#v", got)
	}
}

func TestComposeAgentPromptIncludesSkill(t *testing.T) {
	got := ComposeAgentPrompt("/tmp/missing", "claude", "Auto", "bible", "> John 3:16\n\nExplain the quote.")
	if !strings.Contains(got, ".claude/skills/bible/SKILL.md") || !strings.Contains(got, "> John 3:16") {
		t.Fatalf("prompt = %s", got)
	}
	if !strings.Contains(got, "biblemate/2026-06-21-22-09-00_hope_theological_study.md") {
		t.Fatal("workspace file rules were missing")
	}
	if strings.Contains(got, "Adopt this persona") {
		t.Fatal("Auto should not force a persona")
	}
}

func TestAgentCommandEnvIncludesInstallDirs(t *testing.T) {
	env := agentCommandEnv()
	var path string
	for _, entry := range env {
		if strings.HasPrefix(entry, "PATH=") {
			path = entry
			break
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{filepath.Join(home, ".local", "bin"), filepath.Join(home, ".grok", "bin")} {
		if !strings.Contains(path, dir) {
			t.Fatalf("PATH missing %s: %s", dir, path)
		}
	}
}

func TestAgyTranscriptThinking(t *testing.T) {
	dir := t.TempDir()
	logs := filepath.Join(dir, "brain", "conv-1", ".system_generated", "logs")
	if err := os.MkdirAll(logs, 0o755); err != nil {
		t.Fatal(err)
	}
	body := `{"type":"PLANNER_RESPONSE","step_index":2,"thinking":"weigh the verse","tool_calls":[{"name":"view_file","args":{"path":"John.txt"}}]}` + "\n"
	if err := os.WriteFile(filepath.Join(logs, "transcript.jsonl"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	steps := readAgyTranscript("conv-1", []string{dir}, 0)
	if len(steps) != 1 || steps[0].Thinking != "weigh the verse" || !strings.Contains(steps[0].Tool, "view_file") || !strings.Contains(steps[0].Tool, "John.txt") {
		t.Fatalf("steps = %#v", steps)
	}
	if later := readAgyTranscript("conv-1", []string{dir}, 3); len(later) != 0 {
		t.Fatalf("older step leaked: %#v", later)
	}
}

func TestAgyDatabaseThinking(t *testing.T) {
	dir := t.TempDir()
	conv := filepath.Join(dir, "conversations")
	if err := os.MkdirAll(conv, 0o755); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(conv, "conv-9.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE steps (idx INTEGER, status TEXT, step_type INTEGER, step_payload BLOB)`); err != nil {
		t.Fatal(err)
	}
	payload := protoLenField(20, append(append(
		protoLenField(3, []byte("check the lexicon")),
		protoLenField(1, []byte("the gloss is love"))...,
	), protoLenField(7, append(
		protoLenField(2, []byte("bash")),
		protoLenField(3, []byte(`{"command":"rg love"}`))...,
	))...))
	if _, err := db.Exec(`INSERT INTO steps (idx, status, step_type, step_payload) VALUES (4, 'ok', 15, ?)`, payload); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO steps (idx, status, step_type, step_payload) VALUES (1, 'ok', 15, ?)`, protoLenField(20, protoLenField(3, []byte("old turn")))); err != nil {
		t.Fatal(err)
	}
	db.Close()

	thinking, response, tools := parsePlannerPayload(payload)
	if thinking != "check the lexicon" || response != "the gloss is love" || len(tools) != 1 || tools[0].Name != "bash" {
		t.Fatalf("payload = %q %q %#v", thinking, response, tools)
	}
	steps := readAgyDBSteps("conv-9", []string{dir}, 2)
	if len(steps) != 1 || steps[0].Thinking != "check the lexicon" || !strings.Contains(steps[0].Tool, "bash") || !strings.Contains(steps[0].Tool, "rg love") {
		t.Fatalf("db steps = %#v", steps)
	}
	if maxAgyStepIndex("conv-9", []string{dir}) != 4 {
		t.Fatalf("max = %d", maxAgyStepIndex("conv-9", []string{dir}))
	}
	merged := mergeAgySteps(steps, []agyStep{{Index: 4, Thinking: "check the lexicon in full", Tool: ""}})
	if len(merged) != 1 || merged[0].Thinking != "check the lexicon in full" || !strings.Contains(merged[0].Tool, "bash") {
		t.Fatalf("merged = %#v", merged)
	}
}

func protoLenField(field int, payload []byte) []byte {
	key := appendVarint(nil, uint64(field<<3|2))
	size := appendVarint(nil, uint64(len(payload)))
	return append(append(key, size...), payload...)
}

func appendVarint(dst []byte, val uint64) []byte {
	for val >= 0x80 {
		dst = append(dst, byte(val)|0x80)
		val >>= 7
	}
	return append(dst, byte(val))
}

func TestCodexFinalDropsMatchingProgress(t *testing.T) {
	board := &thoughtBoard{text: map[string]string{}, pending: map[string]string{}}
	board.set("r1", "checking the lexicon", false)
	board.set("m1", "John 3:16 means love.", true)
	left := board.dropMatching("John 3:16 means love.")
	if left != "checking the lexicon" {
		t.Fatalf("left = %q", left)
	}
}

func containsArg(args []string, want string) bool {
	for _, arg := range args {
		if arg == want {
			return true
		}
	}
	return false
}
