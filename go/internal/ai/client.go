package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type StreamRequest struct {
	Backend     string    `json:"backend"` // openai, anthropic, gemini, ollama, groq, xai, deepseek, mistral, openrouter, custom
	Model       string    `json:"model"`
	Endpoint    string    `json:"endpoint"`
	APIKey      string    `json:"api_key"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens"`
	Temperature float64   `json:"temperature"`
}

type Client struct {
	mu       sync.Mutex
	cancel   context.CancelFunc
	sessions map[string]string
}

func NewClient() *Client {
	return &Client{}
}

func (c *Client) Cancel() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cancel != nil {
		c.cancel()
		c.cancel = nil
	}
}

func (c *Client) session(backend string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.sessions == nil {
		return ""
	}
	return c.sessions[backend]
}

func (c *Client) rememberSession(backend, id string) {
	if backend == "" || id == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.sessions == nil {
		c.sessions = map[string]string{}
	}
	c.sessions[backend] = id
}

// ClearSession forgets a resumed CLI conversation so the next prompt starts fresh.
func (c *Client) ClearSession(backend string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.sessions, backend)
}

func (c *Client) StreamChat(parentCtx context.Context, req StreamRequest, onChunk func(string)) (string, error) {
	c.Cancel()
	ctx, cancel := context.WithCancel(parentCtx)
	c.mu.Lock()
	c.cancel = cancel
	c.mu.Unlock()
	defer c.Cancel()

	if req.MaxTokens <= 0 {
		req.MaxTokens = 4096
	}
	backend := strings.ToLower(strings.TrimSpace(req.Backend))
	if backend == "" || backend == "default" {
		backend = "openai"
	}

	switch backend {
	case "anthropic":
		return streamAnthropic(ctx, req, onChunk)
	case "gemini", "googleai", "genai":
		return streamGemini(ctx, req, onChunk)
	case "ollama":
		return streamOllama(ctx, req, onChunk)
	default:
		return streamOpenAICompat(ctx, backend, req, onChunk)
	}
}

func resolveOpenAIEndpointAndModel(backend, endpoint, model string) (string, string) {
	if endpoint != "" {
		if !strings.HasSuffix(endpoint, "/chat/completions") {
			endpoint = strings.TrimRight(endpoint, "/") + "/chat/completions"
		}
		return endpoint, model
	}
	switch backend {
	case "groq":
		if model == "" {
			model = "llama-3.3-70b-versatile"
		}
		return "https://api.groq.com/openai/v1/chat/completions", model
	case "xai":
		if model == "" {
			model = "grok-3-latest"
		}
		return "https://api.x.ai/v1/chat/completions", model
	case "deepseek":
		if model == "" {
			model = "deepseek-chat"
		}
		return "https://api.deepseek.com/chat/completions", model
	case "mistral":
		if model == "" {
			model = "mistral-large-latest"
		}
		return "https://api.mistral.ai/v1/chat/completions", model
	case "openrouter":
		if model == "" {
			model = "openai/gpt-4o-mini"
		}
		return "https://openrouter.ai/api/v1/chat/completions", model
	default:
		if model == "" {
			model = "gpt-4o-mini"
		}
		return "https://api.openai.com/v1/chat/completions", model
	}
}

func streamOpenAICompat(ctx context.Context, backend string, req StreamRequest, onChunk func(string)) (string, error) {
	endpoint, model := resolveOpenAIEndpointAndModel(backend, req.Endpoint, req.Model)
	payload := map[string]any{
		"model":       model,
		"messages":    req.Messages,
		"max_tokens":  req.MaxTokens,
		"temperature": req.Temperature,
		"stream":      true,
	}
	body, _ := json.Marshal(payload)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if req.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+req.APIKey)
	}

	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(b))
	}

	var full strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var evt struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if json.Unmarshal([]byte(data), &evt) == nil && len(evt.Choices) > 0 {
			chunk := evt.Choices[0].Delta.Content
			if chunk != "" {
				full.WriteString(chunk)
				onChunk(chunk)
			}
		}
	}
	return full.String(), scanner.Err()
}

func streamAnthropic(ctx context.Context, req StreamRequest, onChunk func(string)) (string, error) {
	model := req.Model
	if model == "" {
		model = "claude-3-7-sonnet-latest"
	}
	var sysPrompt string
	var msgs []Message
	for _, m := range req.Messages {
		if m.Role == "system" {
			sysPrompt = m.Content
		} else {
			msgs = append(msgs, m)
		}
	}
	payload := map[string]any{
		"model":       model,
		"max_tokens":  req.MaxTokens,
		"temperature": req.Temperature,
		"messages":    msgs,
		"stream":      true,
	}
	if sysPrompt != "" {
		payload["system"] = sysPrompt
	}
	body, _ := json.Marshal(payload)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", req.APIKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(b))
	}

	var full strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		var evt struct {
			Type  string `json:"type"`
			Delta struct {
				Text string `json:"text"`
			} `json:"delta"`
		}
		if json.Unmarshal([]byte(data), &evt) == nil && evt.Delta.Text != "" {
			full.WriteString(evt.Delta.Text)
			onChunk(evt.Delta.Text)
		}
	}
	return full.String(), scanner.Err()
}

func streamGemini(ctx context.Context, req StreamRequest, onChunk func(string)) (string, error) {
	model := req.Model
	if model == "" {
		model = "gemini-2.5-flash"
	}
	var contents []map[string]any
	var sysInstr string
	for _, m := range req.Messages {
		if m.Role == "system" {
			sysInstr = m.Content
			continue
		}
		role := "user"
		if m.Role == "assistant" {
			role = "model"
		}
		contents = append(contents, map[string]any{
			"role":  role,
			"parts": []map[string]string{{"text": m.Content}},
		})
	}
	payload := map[string]any{
		"contents": contents,
		"generationConfig": map[string]any{
			"temperature":     req.Temperature,
			"maxOutputTokens": req.MaxTokens,
		},
	}
	if sysInstr != "" {
		payload["systemInstruction"] = map[string]any{"parts": []map[string]string{{"text": sysInstr}}}
	}
	body, _ := json.Marshal(payload)
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:streamGenerateContent?alt=sse&key=%s", model, req.APIKey)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(b))
	}

	var full strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		var evt struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}
		if json.Unmarshal([]byte(data), &evt) == nil && len(evt.Candidates) > 0 {
			for _, p := range evt.Candidates[0].Content.Parts {
				if p.Text != "" {
					full.WriteString(p.Text)
					onChunk(p.Text)
				}
			}
		}
	}
	return full.String(), scanner.Err()
}

func streamOllama(ctx context.Context, req StreamRequest, onChunk func(string)) (string, error) {
	endpoint := req.Endpoint
	if endpoint == "" {
		endpoint = "http://localhost:11434/api/chat"
	}
	model := req.Model
	if model == "" {
		model = "llama3.2"
	}
	payload := map[string]any{
		"model":    model,
		"messages": req.Messages,
		"stream":   true,
	}
	body, _ := json.Marshal(payload)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var full strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		var evt struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(scanner.Bytes(), &evt) == nil && evt.Message.Content != "" {
			full.WriteString(evt.Message.Content)
			onChunk(evt.Message.Content)
		}
	}
	return full.String(), scanner.Err()
}

// StreamWorkspaceCLI runs one of the four signed-in CLIs in the BibleMate
// workspace and streams parsed events. persona and skill are optional ("Auto"
// leaves the choice to the workspace instructions).
func (c *Client) StreamWorkspaceCLI(parentCtx context.Context, workspaceDir, backend, prompt, persona, skill string, onEvent func(kind, content string)) error {
	id, err := NormalizeBackend(backend)
	if err != nil {
		return err
	}
	bin := LookupCLI(id)
	if bin == "" {
		return fmt.Errorf("%s CLI (%s) was not found. Install it, sign in, and try again", backendLabel(id), id)
	}
	c.Cancel()
	ctx, cancel := context.WithCancel(parentCtx)
	c.mu.Lock()
	c.cancel = cancel
	c.mu.Unlock()
	defer c.Cancel()

	// Grok and Claude keep the typed text as the request. Their workspace
	// guidance goes to --rules and --append-system-prompt. A leading slash
	// command then stays a slash command. The other CLIs take one prompt.
	launchPrompt := ComposeAgentPrompt(workspaceDir, id, persona, skill, prompt)
	rules := ""
	if id == "grok" || id == "claude" {
		rules = AgentInstructions(workspaceDir, id, persona, skill)
		launchPrompt = prompt
	}
	promptFile := ""
	if id == "grok" {
		f, ferr := os.CreateTemp("", "biblemate-grok-*.txt")
		if ferr != nil {
			return ferr
		}
		if _, ferr = f.WriteString(launchPrompt); ferr != nil {
			f.Close()
			os.Remove(f.Name())
			return ferr
		}
		f.Close()
		promptFile = f.Name()
		defer os.Remove(promptFile)
	}
	args, stdin, err := PlanWorkspaceLaunch(id, workspaceDir, launchPrompt, c.session(id), promptFile, rules)
	if err != nil {
		return err
	}
	finalPath := ""
	if id == "codex" {
		dir, derr := os.MkdirTemp("", "biblemate-codex-final-")
		if derr != nil {
			return derr
		}
		defer os.RemoveAll(dir)
		finalPath = filepath.Join(dir, "final-message.md")
		args = insertCodexOutput(args, finalPath)
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = workspaceDir
	cmd.Env = agentCommandEnv()
	if id == "grok" {
		cmd.Env = append(cmd.Env, "GROK_DISABLE_AUTOUPDATER=1")
	}
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		return err
	}

	onEvent("log", "starting "+id+"\n")
	var agyState *agyLiveState
	if id == "agy" {
		resumeID := c.session(id)
		floor := 0
		if resumeID != "" {
			if maxIdx := maxAgyStepIndex(resumeID, agyDataDirs()); maxIdx >= 0 {
				floor = maxIdx + 1
			}
		}
		agyState = &agyLiveState{resume: resumeID, floor: floor}
		go watchAgyLive(ctx, agyState, onEvent)
	}
	board := &thoughtBoard{text: map[string]string{}, pending: map[string]string{}}
	emit := func(kind, content string) {
		switch kind {
		case "thinking_item":
			itemID, text, _ := strings.Cut(content, "\n")
			onEvent("replace_thinking", board.set(itemID, text, false))
		case "pending_message":
			itemID, text, _ := strings.Cut(content, "\n")
			onEvent("replace_thinking", board.set(itemID, text, true))
		default:
			onEvent(kind, content)
		}
	}
	if stderr != nil {
		go func() {
			sc := bufio.NewScanner(stderr)
			for sc.Scan() {
				line := strings.TrimSpace(sc.Text())
				if line != "" {
					emit("log", line+"\n")
				}
			}
		}()
	}

	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 128*1024), 4*1024*1024)
	sawStream := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "{") {
			emit("text", line+"\n")
			continue
		}
		var obj map[string]any
		if json.Unmarshal([]byte(line), &obj) != nil {
			emit("text", line+"\n")
			continue
		}
		if sid := sessionIDFromEvent(obj); sid != "" {
			c.rememberSession(id, sid)
			if agyState != nil {
				agyState.note(obj)
			}
		} else if agyState != nil {
			agyState.note(obj)
		}
		evType, _ := obj["type"].(string)
		// Partial chunks already built the reply. The later assistant
		// message repeats that same text, so it is not appended again.
		if evType == "assistant" && sawStream {
			continue
		}
		if evType == "stream_event" {
			sawStream = true
		}
		parseStreamJSONEvent(obj, emit)
	}
	err = cmd.Wait()
	if finalPath != "" {
		if raw, rerr := os.ReadFile(finalPath); rerr == nil {
			final := strings.TrimSpace(string(raw))
			if final != "" {
				if left := board.dropMatching(final); left != "" {
					onEvent("replace_thinking", left)
				} else {
					onEvent("replace_thinking", "")
				}
				onEvent("replace_text", final)
			}
		}
	}
	return err
}

// insertCodexOutput asks Codex to write the finished reply to path.
// Progress messages stay in the JSONL stream; this file is the answer.
func insertCodexOutput(args []string, path string) []string {
	out := make([]string, 0, len(args)+2)
	for i, arg := range args {
		if arg == "-" && i == len(args)-1 {
			out = append(out, "-o", path, "-")
			return out
		}
		out = append(out, arg)
	}
	return append(args, "-o", path)
}

type thoughtBoard struct {
	order   []string
	text    map[string]string
	pending map[string]string
}

func (b *thoughtBoard) set(id, text string, pending bool) string {
	if id == "" {
		id = "thought"
	}
	if _, ok := b.text[id]; !ok {
		b.order = append(b.order, id)
	}
	b.text[id] = text
	if pending {
		b.pending[id] = text
	}
	return b.joined()
}

func (b *thoughtBoard) dropMatching(final string) string {
	final = strings.TrimSpace(final)
	for id, text := range b.pending {
		if strings.TrimSpace(text) == final {
			delete(b.text, id)
			delete(b.pending, id)
		}
	}
	return b.joined()
}

func (b *thoughtBoard) joined() string {
	var parts []string
	for _, id := range b.order {
		text := strings.TrimSpace(b.text[id])
		if text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "\n\n")
}

func codexItemID(item map[string]any, fallback string) string {
	if id, _ := item["id"].(string); id != "" {
		return id
	}
	return fallback
}

func eventText(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []any:
		var parts []string
		for _, part := range t {
			if s, ok := part.(string); ok && s != "" {
				parts = append(parts, s)
				continue
			}
			if text := eventText(part); text != "" {
				parts = append(parts, text)
			}
		}
		return strings.Join(parts, "\n")
	case map[string]any:
		for _, key := range []string{"text", "content", "output", "message", "summary"} {
			if s, ok := t[key].(string); ok && s != "" {
				return s
			}
		}
		for _, key := range []string{"text", "content", "output", "summary"} {
			if text := eventText(t[key]); text != "" {
				return text
			}
		}
		return ""
	default:
		return ""
	}
}

func toolDetail(v any) string {
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	m, ok := v.(map[string]any)
	if !ok {
		return ""
	}
	for _, key := range []string{"command", "cmd", "CommandLine", "query", "Query", "path", "Path", "file_path", "target_file", "pattern", "description", "toolSummary", "prompt", "Prompt"} {
		if s, ok := m[key].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func parseStreamJSONEvent(obj map[string]any, onEvent func(kind, content string)) {
	evType, _ := obj["type"].(string)
	if evType == "" {
		evType, _ = obj["event"].(string)
	}

	// Grok streaming-json: text and thought live in data, not in a text field.
	switch evType {
	case "text":
		if data, ok := obj["data"].(string); ok && data != "" {
			onEvent("text", data)
			return
		}
	case "thought":
		if data, ok := obj["data"].(string); ok && data != "" {
			onEvent("thinking", data)
			return
		}
	case "tool_call":
		name, _ := obj["toolName"].(string)
		if name == "" {
			name, _ = obj["title"].(string)
		}
		if name == "" {
			name = "tool"
		}
		detail := toolDetail(obj["rawInput"])
		line := "Executing: " + name
		if detail != "" {
			line += " — " + detail
		}
		onEvent("tool", line)
		onEvent("log", line+"\n")
		return
	case "tool_call_update":
		out := eventText(obj["rawOutput"])
		if out == "" {
			out = eventText(obj["content"])
		}
		if out != "" {
			onEvent("tool_output", out)
		}
		return
	case "error":
		msg, _ := obj["message"].(string)
		if msg == "" {
			msg = eventText(obj["error"])
		}
		if msg != "" {
			onEvent("log", "error: "+msg+"\n")
			onEvent("error", msg)
		}
		return
	case "end", "turn.completed", "thread.started", "turn.started":
		onEvent("log", evType+"\n")
		return
	case "stream_event":
		if inner, ok := obj["event"].(map[string]any); ok {
			parseStreamJSONEvent(inner, onEvent)
		}
		return
	case "content_block_start":
		if block, ok := obj["content_block"].(map[string]any); ok {
			if kind, _ := block["type"].(string); kind == "tool_use" {
				name, _ := block["name"].(string)
				if name == "" {
					name = "tool"
				}
				onEvent("tool", "Using tool: "+name)
				onEvent("log", "tool "+name+"\n")
			}
		}
		return
	}

	// Antigravity stream-json wraps each step.
	if evType == "step_update" {
		step, _ := obj["step_update"].(map[string]any)
		if step == nil {
			return
		}
		stepType, _ := step["step_type"].(string)
		switch stepType {
		case "agent_response":
			if d, _ := step["text_delta"].(string); d != "" {
				onEvent("text", d)
			}
			if d, _ := step["thinking_delta"].(string); d != "" {
				onEvent("thinking", d)
			} else if t := eventText(step["thinking"]); t != "" {
				onEvent("thinking", t+"\n\n")
			} else if t := eventText(step["thought"]); t != "" {
				onEvent("thinking", t+"\n\n")
			}
		case "tool":
			name, _ := step["tool_name"].(string)
			if name == "" {
				name = "tool"
			}
			info, _ := step["tool_info"].(map[string]any)
			var detail string
			if info != nil {
				detail = toolDetail(info["parameters"])
			}
			state, _ := step["state"].(string)
			line := name
			if state != "" {
				line += " (" + state + ")"
			}
			if detail != "" {
				line += " — " + detail
			}
			onEvent("tool", line)
			onEvent("log", "tool "+line+"\n")
			if info != nil {
				if out := eventText(info["output"]); out != "" {
					onEvent("tool_output", out)
				}
			}
		}
		return
	}
	if evType == "result" {
		if res, ok := obj["result"].(map[string]any); ok {
			if resp, _ := res["response"].(string); resp != "" {
				onEvent("replace_text", resp)
			}
			if status, _ := res["status"].(string); status != "" && status != "SUCCESS" {
				errText, _ := res["error"].(string)
				if errText == "" {
					errText = status
				}
				onEvent("error", errText)
			}
			onEvent("log", "antigravity finished\n")
			return
		}
	}

	// Direct thinking / thought fields
	if th, ok := obj["thinking"].(string); ok && th != "" {
		onEvent("thinking", th+"\n\n")
	}
	if th, ok := obj["thought"].(string); ok && th != "" {
		onEvent("thinking", th+"\n\n")
	}

	// Claude stream-json assistant or delta messages
	if evType == "" {
		evType, _ = obj["type"].(string)
	}
	if evType == "assistant" {
		if msg, ok := obj["message"].(map[string]any); ok {
			if parts, ok := msg["content"].([]any); ok {
				for _, p := range parts {
					pm, _ := p.(map[string]any)
					pt, _ := pm["type"].(string)
					switch pt {
					case "thinking":
						if t, _ := pm["thinking"].(string); t != "" {
							onEvent("thinking", t+"\n\n")
						}
					case "tool_use":
						name, _ := pm["name"].(string)
						onEvent("tool", fmt.Sprintf("Using tool: %s", name))
					case "text":
						if t, _ := pm["text"].(string); t != "" {
							onEvent("text", t)
						}
					}
				}
				return
			}
		}
	}

	if evType == "content_block_delta" {
		if delta, ok := obj["delta"].(map[string]any); ok {
			dt, _ := delta["type"].(string)
			if dt == "thinking_delta" {
				if t, _ := delta["thinking"].(string); t != "" {
					onEvent("thinking", t)
				}
				return
			}
			if dt == "text_delta" {
				if t, _ := delta["text"].(string); t != "" {
					onEvent("text", t)
				}
				return
			}
		}
	}

	if evType == "result" {
		if res, ok := obj["result"].(string); ok && res != "" {
			onEvent("replace_text", res)
			return
		}
	}

	// Codex JSONL wraps each item in item.started, item.updated, or item.completed.
	if item, ok := obj["item"].(map[string]any); ok {
		it, _ := item["type"].(string)
		text := eventText(item["text"])
		if text == "" {
			text = eventText(item["content"])
		}
		if text == "" {
			text = eventText(item["summary"])
		}
		phase := stringField(item, "phase", "channel")
		if phase == "" {
			phase = stringField(obj, "phase", "channel")
		}
		switch it {
		case "reasoning", "agent_reasoning":
			if text != "" {
				onEvent("thinking_item", codexItemID(item, "reasoning")+"\n"+text)
			}
			return
		case "agent_message":
			if text == "" {
				return
			}
			if phase == "final_answer" || phase == "final" {
				onEvent("replace_text", text)
				return
			}
			// Current Codex builds omit the message phase, so this line is
			// progress until the final-message file arrives.
			onEvent("pending_message", codexItemID(item, "message")+"\n"+text)
			return
		}
		switch it {
		case "todo_list":
			var lines []string
			if items, ok := item["items"].([]any); ok {
				for _, todo := range items {
					m, _ := todo.(map[string]any)
					if m == nil {
						continue
					}
					mark := " "
					if done, _ := m["completed"].(bool); done {
						mark = "x"
					}
					text, _ := m["text"].(string)
					lines = append(lines, "- ["+mark+"] "+text)
				}
			}
			if len(lines) > 0 {
				onEvent("tool", strings.Join(lines, "\n"))
			}
			return
		case "command_execution", "exec_command", "tool_call", "function_call", "mcp_tool_call", "web_search", "file_change", "collab_tool_call":
			detail := eventText(item["command"])
			if detail == "" {
				detail = eventText(item["query"])
			}
			if detail == "" {
				detail = toolDetail(item["arguments"])
			}
			if detail == "" {
				detail = toolDetail(item["input"])
			}
			if it == "file_change" {
				if changes, ok := item["changes"].([]any); ok && len(changes) > 0 {
					var lines []string
					for _, change := range changes {
						m, _ := change.(map[string]any)
						if m == nil {
							continue
						}
						kind, _ := m["kind"].(string)
						if kind == "" {
							kind = "update"
						}
						path, _ := m["path"].(string)
						lines = append(lines, kind+": "+path)
					}
					if len(lines) > 0 {
						detail = strings.Join(lines, "\n")
					}
				}
			}
			if detail == "" {
				detail = it
			}
			onEvent("tool", it+": "+detail)
			out := eventText(item["aggregated_output"])
			if out == "" {
				out = eventText(item["output"])
			}
			if out != "" {
				onEvent("tool_output", out)
			}
			onEvent("log", it+" "+detail+"\n")
			return
		}
	}

	if t, ok := obj["text"].(string); ok && t != "" {
		onEvent("text", t)
	} else if c, ok := obj["content"].(string); ok && c != "" {
		onEvent("text", c)
	}
}
