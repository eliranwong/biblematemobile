package mobileapp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"BibleMateMobile/internal/ai"

	"github.com/gorilla/websocket"
)

var directPersonas = []ai.AgentPersona{
	{Name: "Auto", Description: "Balanced Bible study assistant"},
	{Name: "Biblical Scholar", Description: "Historical-grammatical exegesis, context, and cross-references"},
	{Name: "Original Languages", Description: "Hebrew (BHS5) & Greek (OGNT) morphology, lexical nuance, and syntax"},
	{Name: "Pastoral Devotional", Description: "Clear theological reflection and practical application"},
	{Name: "Sermon Prep", Description: "Structured outline, key themes, illustrations, and teaching points"},
}

func directAgentCatalog() ai.AgentCatalog {
	return ai.AgentCatalog{
		Backend:  "direct",
		Personas: directPersonas,
		Skills:   []string{"Auto"},
		Commands: []string{"/bible", "/commentary", "/lexicon", "/search", "/summary", "/analysis", "/testimony"},
	}
}

func directPersonaPrompt(persona string) string {
	for _, p := range directPersonas {
		if strings.EqualFold(p.Name, persona) && p.Name != "Auto" {
			return fmt.Sprintf("You are BibleMate AI acting in the '%s' role (%s). Ground your answers in Scripture, cite book/chapter/verse references clearly, and be accurate with Hebrew/Greek terms.", p.Name, p.Description)
		}
	}
	return "You are BibleMate AI, a knowledgeable Bible study assistant. Ground your answers in Scripture, cite book/chapter/verse references clearly, and help the user study deeply."
}

func (a *App) hasRemoteAgent() (string, string) {
	s := a.cfg.GetSettings()
	base := strings.TrimRight(strings.TrimSpace(s.RemoteAgentURL), "/")
	tok := strings.TrimSpace(s.RemoteAgentToken)
	return base, tok
}

func remoteRPC[T any](ctx context.Context, baseURL, token, method string, args ...any) (T, error) {
	return remoteRPCWithTimeout[T](ctx, 20*time.Second, baseURL, token, method, args...)
}

func remoteRPCWithTimeout[T any](ctx context.Context, timeout time.Duration, baseURL, token, method string, args ...any) (T, error) {
	var zero T
	payload, err := json.Marshal(map[string]any{"args": args})
	if err != nil {
		return zero, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/rpc/"+method, bytes.NewReader(payload))
	if err != nil {
		return zero, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return zero, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return zero, err
	}
	var env struct {
		Result T      `json:"result"`
		Error  string `json:"error"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return zero, fmt.Errorf("remote %s invalid response (%d): %s", method, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if env.Error != "" {
		return zero, fmt.Errorf("%s", env.Error)
	}
	if resp.StatusCode >= 400 {
		return zero, fmt.Errorf("remote %s HTTP %d", method, resp.StatusCode)
	}
	return env.Result, nil
}

func remoteEventsWSURL(baseURL, token string) (string, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		u.Scheme = "wss"
	default:
		u.Scheme = "ws"
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/events"
	if token != "" {
		q := u.Query()
		q.Set("token", token)
		u.RawQuery = q.Encode()
	}
	return u.String(), nil
}

func (a *App) streamDirectAI(streamID, prompt, persona string) error {
	s := a.cfg.GetSettings()
	backend := strings.TrimSpace(s.AiBackend)
	if backend == "" {
		backend = "gemini"
	}
	if strings.TrimSpace(s.ApiKey) == "" && backend != "ollama" {
		errMsg := "Configure your AI Provider & API Key in Settings (or set a Remote Agent Server URL)."
		a.emit("workspace:event", map[string]string{"id": streamID, "kind": "error", "content": errMsg})
		a.emit("workspace:event", map[string]string{"id": streamID, "kind": "done", "content": errMsg})
		return fmt.Errorf("%s", errMsg)
	}

	req := ai.StreamRequest{
		Backend:     backend,
		Model:       s.AiModel,
		Endpoint:    s.ApiEndpoint,
		APIKey:      s.ApiKey,
		MaxTokens:   s.MaxTokens,
		Temperature: s.Temperature,
		Messages: []ai.Message{
			{Role: "system", Content: directPersonaPrompt(persona)},
			{Role: "user", Content: prompt},
		},
	}

	_, err := a.aiClient.StreamChat(a.ctx, req, func(chunk string) {
		a.emit("workspace:event", map[string]string{
			"id":      streamID,
			"kind":    "text",
			"content": chunk,
		})
	})
	errStr := ""
	if err != nil {
		errStr = err.Error()
	}
	a.emit("workspace:event", map[string]string{
		"id":      streamID,
		"kind":    "done",
		"content": errStr,
	})
	return err
}

func (a *App) streamRemoteAgent(streamID, baseURL, token, backend, prompt, persona, skill string) error {
	wsURL, err := remoteEventsWSURL(baseURL, token)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.remoteCancelMu.Lock()
	if a.remoteCancel != nil {
		a.remoteCancel()
	}
	a.remoteCancel = cancel
	a.remoteCancelMu.Unlock()
	defer func() {
		cancel()
		a.remoteCancelMu.Lock()
		a.remoteCancel = nil
		a.remoteCancelMu.Unlock()
	}()

	headers := http.Header{}
	if token != "" {
		headers.Set("Authorization", "Bearer "+token)
	}
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, wsURL, headers)
	if err != nil {
		errStr := fmt.Sprintf("Remote Agent connection failed: %v", err)
		a.emit("workspace:event", map[string]string{"id": streamID, "kind": "done", "content": errStr})
		return err
	}
	defer conn.Close()

	var sawDone atomic.Bool
	doneCh := make(chan struct{})
	go func() {
		defer close(doneCh)
		for {
			var msg struct {
				Event string `json:"event"`
				Args  []struct {
					ID      string `json:"id"`
					Kind    string `json:"kind"`
					Content string `json:"content"`
				} `json:"args"`
			}
			if err := conn.ReadJSON(&msg); err != nil {
				return
			}
			if msg.Event != "workspace:event" || len(msg.Args) == 0 {
				continue
			}
			ev := msg.Args[0]
			if ev.ID != streamID {
				continue
			}
			if ev.Kind == "done" {
				sawDone.Store(true)
			}
			a.emit("workspace:event", map[string]string{
				"id":      ev.ID,
				"kind":    ev.Kind,
				"content": ev.Content,
			})
			if ev.Kind == "done" {
				return
			}
		}
	}()

	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()

	_, rpcErr := remoteRPCWithTimeout[any](ctx, 0, baseURL, token, "StreamWorkspacePrompt", streamID, backend, prompt, persona, skill)
	if rpcErr != nil {
		if !sawDone.Swap(true) {
			a.emit("workspace:event", map[string]string{"id": streamID, "kind": "done", "content": rpcErr.Error()})
		}
		return rpcErr
	}
	select {
	case <-doneCh:
	case <-time.After(2 * time.Second):
	case <-ctx.Done():
	}
	if !sawDone.Swap(true) {
		a.emit("workspace:event", map[string]string{"id": streamID, "kind": "done", "content": ""})
	}
	return nil
}
