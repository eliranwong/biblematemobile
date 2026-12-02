package ai

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// AgentLookup is the result of a slash command that the workspace answers
// from a local database script. Direct is false when the text should go to a CLI.
type AgentLookup struct {
	Direct bool   `json:"direct"`
	Text   string `json:"text"`
}

type retrieverSpec struct {
	command string
	script  string
}

// localRetrievers are the workspace skills that read ~/biblemate databases
// without calling a model. The command is what the user types after the slash.
// The script path is relative to .agents/skills.
var localRetrievers = []retrieverSpec{
	{command: "bible", script: "bible/bible_retriever.py"},
	{command: "commentary", script: "commentary/commentary_retriever.py"},
	{command: "xrefs", script: "xrefs/xrefs_retriever.py"},
	{command: "lexicon", script: "lexicon/lexicon_retriever.py"},
	{command: "morphology", script: "morphology/morphology_retriever.py"},
	{command: "interlinear", script: "interlinear/interlinear_retriever.py"},
	{command: "original", script: "original/original_retriever.py"},
	{command: "search", script: "search/search_retriever.py"},
	{command: "summary", script: "chapter-summary/chapter_summary_retriever.py"},
	{command: "chapter-summary", script: "chapter-summary/chapter_summary_retriever.py"},
	{command: "analysis", script: "book-analysis/book_analysis_retriever.py"},
	{command: "book-analysis", script: "book-analysis/book_analysis_retriever.py"},
	{command: "testimony", script: "testimony/testimony_retriever.py"},
}

// ParseDirectCommand recognizes a workspace lookup such as "/bible NET John 3:16".
// The command must be the first word. Anything else is left for the CLI.
func ParseDirectCommand(query string) (retrieverSpec, []string, bool) {
	fields := strings.Fields(strings.TrimSpace(query))
	if len(fields) == 0 || !strings.HasPrefix(fields[0], "/") {
		return retrieverSpec{}, nil, false
	}
	name := strings.ToLower(strings.TrimPrefix(fields[0], "/"))
	for _, spec := range localRetrievers {
		if spec.command == name {
			return spec, fields[1:], true
		}
	}
	return retrieverSpec{}, nil, false
}

// RunLocalRetriever runs a workspace database script when query is a slash lookup.
// direct is false when the query should be sent to a CLI instead.
func (c *Client) RunLocalRetriever(parent context.Context, workspace, query string) (string, bool, error) {
	spec, args, ok := ParseDirectCommand(query)
	if !ok {
		return "", false, nil
	}
	if parent == nil {
		parent = context.Background()
	}
	c.Cancel()
	ctx, cancel := context.WithTimeout(parent, 60*time.Second)
	c.mu.Lock()
	c.cancel = cancel
	c.mu.Unlock()
	defer c.Cancel()

	text, err := runRetriever(ctx, workspace, spec, args)
	return text, true, err
}

func runRetriever(ctx context.Context, workspace string, spec retrieverSpec, args []string) (string, error) {
	script := filepath.Join(workspace, ".agents", "skills", filepath.FromSlash(spec.script))
	if _, err := os.Stat(script); err != nil {
		return "", fmt.Errorf("the %s lookup is not in this workspace", spec.command)
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		if python, err = exec.LookPath("python"); err != nil {
			return "", fmt.Errorf("python3 is required to run the %s lookup", spec.command)
		}
	}
	cmdArgs := append([]string{script}, args...)
	cmd := exec.CommandContext(ctx, python, cmdArgs...)
	cmd.Dir = workspace
	cmd.Env = agentCommandEnv()
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err = cmd.Run()
	text := strings.TrimSpace(out.String())
	const max = 120000
	if len(text) > max {
		text = text[:max] + "\n\n… truncated"
	}
	if err != nil {
		if ctx.Err() != nil {
			return text, ctx.Err()
		}
		if text == "" {
			return "", fmt.Errorf("%s lookup failed: %w", spec.command, err)
		}
	}
	return text, nil
}
