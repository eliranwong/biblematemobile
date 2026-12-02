package ai

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// AgentBackend is one signed-in CLI the Agents panel can run.
type AgentBackend struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Available bool   `json:"available"`
}

// AgentPersona is a heading from the workspace agents file.
type AgentPersona struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// AgentCatalog is the persona, skill, and slash-command lists for one CLI's workspace folder.
type AgentCatalog struct {
	Backend  string         `json:"backend"`
	Personas []AgentPersona `json:"personas"`
	Skills   []string       `json:"skills"`
	Commands []string       `json:"commands"`
}

// AgentBackends reports the four CLIs, in a stable order. A backend is available
// when its executable is on PATH or under ~/.local/bin. The Gemini API-key
// workspace is intentionally absent.
func AgentBackends() []AgentBackend {
	specs := []AgentBackend{
		{ID: "agy", Label: "Antigravity"},
		{ID: "claude", Label: "Claude Code"},
		{ID: "grok", Label: "Grok Build"},
		{ID: "codex", Label: "Codex"},
	}
	for i := range specs {
		specs[i].Available = LookupCLI(specs[i].ID) != ""
	}
	return specs
}

// AvailableWorkspaceBackends keeps the older map shape: installed CLI id to label.
func AvailableWorkspaceBackends(string) map[string]string {
	out := map[string]string{}
	for _, b := range AgentBackends() {
		if b.Available {
			out[b.ID] = b.Label
		}
	}
	return out
}

// cliSearchDirs are the places a GUI app must look because it does not inherit
// a login shell's PATH. Order prefers the newest nvm Node install last so a
// name on PATH still wins in LookupCLI.
func cliSearchDirs() []string {
	dirs := []string{"/opt/homebrew/bin", "/usr/local/bin"}
	home, err := os.UserHomeDir()
	if err != nil {
		return dirs
	}
	dirs = append([]string{
		filepath.Join(home, ".local", "bin"),
		filepath.Join(home, ".grok", "bin"),
	}, dirs...)
	nvm := filepath.Join(home, ".nvm", "versions", "node")
	entries, err := os.ReadDir(nvm)
	if err != nil {
		return dirs
	}
	var versions []string
	for _, entry := range entries {
		if entry.IsDir() {
			versions = append(versions, entry.Name())
		}
	}
	sort.Strings(versions)
	if len(versions) > 0 {
		dirs = append(dirs, filepath.Join(nvm, versions[len(versions)-1], "bin"))
	}
	return dirs
}

// LookupCLI finds a signed-in agent executable.
func LookupCLI(name string) string {
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	for _, dir := range cliSearchDirs() {
		p := filepath.Join(dir, name)
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
			return p
		}
	}
	return ""
}

// agentCommandEnv adds the CLI install folders to PATH so a GUI-launched
// process can still find node and the agent tools.
func agentCommandEnv() []string {
	path := os.Getenv("PATH")
	var prefix []string
	seen := map[string]bool{}
	for _, dir := range cliSearchDirs() {
		if seen[dir] {
			continue
		}
		seen[dir] = true
		prefix = append(prefix, dir)
	}
	joined := strings.Join(prefix, string(os.PathListSeparator)) + string(os.PathListSeparator) + path
	env := os.Environ()
	for i, entry := range env {
		if strings.HasPrefix(entry, "PATH=") {
			env[i] = "PATH=" + joined
			return env
		}
	}
	return append(env, "PATH="+joined)
}

// NormalizeBackend accepts the four CLI ids. Anything else, including the
// Gemini API-key backend, is rejected.
func NormalizeBackend(backend string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(backend)) {
	case "", "agy", "antigravity":
		return "agy", nil
	case "claude":
		return "claude", nil
	case "grok":
		return "grok", nil
	case "codex":
		return "codex", nil
	default:
		return "", fmt.Errorf("unknown agent backend %q", backend)
	}
}

func backendLabel(id string) string {
	for _, b := range AgentBackends() {
		if b.ID == id {
			return b.Label
		}
	}
	return id
}

func agentFolder(backend string) string {
	switch backend {
	case "claude":
		return ".claude"
	case "grok":
		return ".grok"
	case "codex":
		return ".codex"
	default:
		return ".agents"
	}
}

// LoadAgentCatalog reads personas and skills from the backend's workspace folder.
func LoadAgentCatalog(workspace, backend string) AgentCatalog {
	id, err := NormalizeBackend(backend)
	if err != nil {
		id = "agy"
	}
	folder := agentFolder(id)
	root := filepath.Join(workspace, folder)
	return AgentCatalog{
		Backend:  id,
		Personas: ParsePersonas(filepath.Join(root, "agents.md")),
		Skills:   listSkills(filepath.Join(root, "skills")),
		Commands: listMarkdownCommands(filepath.Join(root, "commands"), filepath.Join(root, "workflows")),
	}
}

// ParsePersonas reads level-2 headings from an agents file. Auto is always first.
func ParsePersonas(path string) []AgentPersona {
	personas := []AgentPersona{{
		Name:        "Auto",
		Description: "Choose the persona that fits the task.",
	}}
	raw, err := os.ReadFile(path)
	if err != nil {
		return personas
	}
	sections := strings.Split("\n"+string(raw), "\n## ")
	for _, sec := range sections {
		sec = strings.TrimSpace(sec)
		if sec == "" {
			continue
		}
		lines := strings.Split(sec, "\n")
		title := strings.TrimSpace(strings.SplitN(lines[0], "---", 2)[0])
		if title == "" || strings.HasPrefix(title, "#") {
			continue
		}
		var desc []string
		for _, line := range lines[1:] {
			if strings.HasPrefix(line, "###") || strings.TrimSpace(line) == "---" {
				break
			}
			desc = append(desc, line)
		}
		personas = append(personas, AgentPersona{
			Name:        title,
			Description: strings.TrimSpace(strings.Join(desc, "\n")),
		})
	}
	return personas
}

// listMarkdownCommands reads slash-command names from command and workflow folders.
// A file named daily-read.md is the command /daily-read.
func listMarkdownCommands(dirs ...string) []string {
	seen := map[string]struct{}{}
	var names []string
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || strings.HasPrefix(name, ".") || !strings.HasSuffix(strings.ToLower(name), ".md") {
				continue
			}
			cmd := strings.TrimSuffix(name, filepath.Ext(name))
			if cmd == "" {
				continue
			}
			key := strings.ToLower(cmd)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			names = append(names, cmd)
		}
	}
	sort.Strings(names)
	if names == nil {
		names = []string{}
	}
	return names
}

func listSkills(dir string) []string {
	skills := []string{"Auto"}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return skills
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return append(skills, names...)
}

func personaDescription(path, name string) string {
	for _, persona := range ParsePersonas(path) {
		if persona.Name == name {
			return persona.Description
		}
	}
	return ""
}

// AgentInstructions is the workspace guidance for one turn.
// Grok receives it as --rules and Claude as an appended system prompt, so the
// text the user typed stays the request and a leading slash command stays a command.
func AgentInstructions(workspace, backend, persona, skill string) string {
	id, err := NormalizeBackend(backend)
	if err != nil {
		id = "agy"
	}
	folder := agentFolder(id)
	var b strings.Builder
	b.WriteString("You are BibleMate Agents, working in the BibleMate workspace. ")
	b.WriteString("Follow " + folder + "/agents.md and the skills under " + folder + "/skills/. ")
	b.WriteString("When a passage is quoted below, treat that quotation as the text the user is looking at. ")
	b.WriteString("Retrieve any other scripture you cite with the local bible skill instead of quoting it from memory.")
	if persona != "" && !strings.EqualFold(persona, "Auto") {
		b.WriteString("\n\nAdopt this persona: " + persona)
		if desc := personaDescription(filepath.Join(workspace, folder, "agents.md"), persona); desc != "" {
			b.WriteString("\n")
			b.WriteString(desc)
		}
	} else {
		b.WriteString(" You have access to the personas listed in " + folder + "/agents.md. Rotate them as the study moves from one question to the next.")
	}
	if skill != "" && !strings.EqualFold(skill, "Auto") {
		b.WriteString("\n\nUse the skill `" + skill + "`. Read `" + folder + "/skills/" + skill + "/SKILL.md` and follow it before you answer.")
		b.WriteString(" Do not answer scripture from memory. Retrieve verses with `python3 " + folder + "/skills/bible/bible_retriever.py`.")
	}
	b.WriteString("\n\nThe working directory is the workspace root. Save files with relative paths only. ")
	b.WriteString("Save study output under biblemate/, with a timestamp prefix from `python3 -c \"import datetime; print(datetime.datetime.now().strftime('%Y-%m-%d-%H-%M-%S'))\"` and a short name ending in .md. ")
	b.WriteString("Example: biblemate/2026-06-21-22-09-00_hope_theological_study.md. ")
	b.WriteString("Do not say a file was saved unless you wrote it in this session, and do not write outside this workspace. ")
	switch id {
	case "grok", "codex":
		b.WriteString("Save generated images with `" + folder + "/skills/image/image_placer.py` into images/. ")
		b.WriteString("Do not call the other BibleMate CLIs.")
	case "claude":
		b.WriteString("Do not call the other BibleMate CLIs.")
	default:
		b.WriteString("Save generated images under images/.")
	}
	return b.String()
}

// ComposeAgentPrompt turns the user's text, plus an optional persona and skill,
// into the prompt handed to a CLI that takes one blob. Quoted passages stay in the user text.
func ComposeAgentPrompt(workspace, backend, persona, skill, user string) string {
	instructions := AgentInstructions(workspace, backend, persona, skill)
	if strings.TrimSpace(user) == "" {
		return instructions
	}
	return instructions + "\n\n" + user
}

// PlanWorkspaceLaunch builds the CLI arguments used by the web workspace apps.
// Grok reads the prompt from promptFile. Codex reads it from stdin.
// rules is appended for Grok (--rules) and Claude (--append-system-prompt).
// The returned stdin is empty unless the backend is Codex.
func PlanWorkspaceLaunch(backend, workspace, prompt, session, promptFile, rules string) (args []string, stdin string, err error) {
	id, err := NormalizeBackend(backend)
	if err != nil {
		return nil, "", err
	}
	switch id {
	case "claude":
		args = []string{
			"-p",
			"--verbose",
			"--output-format", "stream-json",
			"--include-partial-messages",
			"--permission-mode", "bypassPermissions",
			"--system-prompt-snapshot", "off",
		}
		if strings.TrimSpace(rules) != "" {
			args = append(args, "--append-system-prompt", rules)
		}
		if session != "" {
			args = append(args, "--resume", session)
		}
		args = append(args, "--", prompt)
	case "grok":
		if promptFile == "" {
			return nil, "", fmt.Errorf("grok prompt file is missing")
		}
		// streaming-messages-json is the format that honors partial thoughts.
		// streaming-json ignores --include-partial-messages on current Grok builds.
		args = []string{
			"--prompt-file", promptFile,
			"--cwd", workspace,
			"--output-format", "streaming-messages-json",
			"--include-partial-messages",
			"--always-approve",
			"--no-plan",
		}
		if strings.TrimSpace(rules) != "" {
			args = append(args, "--rules", rules)
		}
		if session != "" {
			args = append(args, "--resume", session)
		}
	case "codex":
		// show_raw_agent_reasoning puts the monologue in the JSONL. Without it
		// the CLI stores reasoning as an encrypted blob and the panel stays empty.
		args = []string{
			"-C", workspace,
			"-s", "danger-full-access",
			"-a", "never",
			"--search",
			"-c", "show_raw_agent_reasoning=true",
		}
		if session != "" {
			args = append(args, "exec", "resume", "--skip-git-repo-check", "--trust", "--json", session, "-")
		} else {
			args = append(args, "exec", "--skip-git-repo-check", "--trust", "--json", "-")
		}
		stdin = prompt
	default:
		args = []string{
			"-p", prompt,
			"--output-format", "stream-json",
			"--dangerously-skip-permissions",
			"--disable-slash-commands",
		}
		if session != "" {
			args = append(args, "--conversation", session)
		}
	}
	return args, stdin, nil
}

func sessionIDFromEvent(obj map[string]any) string {
	if id := stringField(obj, "session_id", "sessionId", "conversation_id", "conversationId", "thread_id"); id != "" {
		return id
	}
	if step, ok := obj["step_update"].(map[string]any); ok {
		if id := stringField(step, "conversation_id", "conversationId"); id != "" {
			return id
		}
	}
	return ""
}

func stringField(obj map[string]any, keys ...string) string {
	for _, key := range keys {
		if s, ok := obj[key].(string); ok && strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}
