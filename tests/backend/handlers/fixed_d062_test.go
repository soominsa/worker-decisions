package handlers_test

// D-062 (REQ-07-124): a project's Notion/Slack MCP servers and tokens go into its chat
// sessions' MCP config only, never into other kinds of sessions.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"claude-remote/config"
	"claude-remote/db/dbtest"
	"claude-remote/handlers"
	"claude-remote/models"
	"claude-remote/workspace"
)

type fixedD062Tokens struct{ tok string }

func (f fixedD062Tokens) AccessToken(p string) (string, bool, error) {
	if p == "test/a" {
		return f.tok, true, nil
	}
	return "", false, nil
}
func (fixedD062Tokens) ResourceURL() string { return "https://mcp.example/mcp" }

func TestFixed_D062_IntegrationsChatOnly(t *testing.T) {
	dir := t.TempDir()
	d, err := dbtest.Open(t, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	projects := filepath.Join(dir, "projects")
	os.MkdirAll(projects, 0o755)
	global := filepath.Join(dir, "global-mcp-servers.json")
	os.WriteFile(global, []byte(`{"mcpServers":{"global-server":{"command":"global-cmd"}}}`), 0o644)
	cfg := &config.Config{Interop: config.InteropConfig{SigningKeyPath: filepath.Join(dir, "test.key")},
		Claude: config.ClaudeConfig{MCPConfig: global}, Workspaces: []config.Workspace{{Name: "test", Path: projects}}}
	h, err := handlers.NewInteropHandler(cfg, dir, d, workspace.NewResolver(cfg.Workspaces))
	if err != nil {
		t.Fatal(err)
	}
	h.SetNotionTokens(fixedD062Tokens{"tok-N"})
	h.SetSlackTokens(fixedD062Tokens{"tok-S"})
	read := func(chat bool) string {
		var names []string // the chat-only choice is made by the caller (claude.ProcessManager); a non-chat, non-task session passes none
		if chat {
			names = models.ChatIntegrations
		}
		p, _, err := h.GetMergedMCPConfigForSession(context.Background(), "test/a", names, false)
		if err != nil {
			t.Fatal(err)
		}
		defer os.Remove(p)
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if c := read(true); !strings.Contains(c, "tok-N") || !strings.Contains(c, "tok-S") {
		t.Errorf("chat session lacks the integrations: %s", c)
	}
	if c := read(false); strings.Contains(c, "tok-N") || strings.Contains(c, "tok-S") {
		t.Errorf("non-chat session got an integration token: %s", c)
	}
}
