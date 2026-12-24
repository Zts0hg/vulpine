package mcpconfig

import (
	"os"
	"path/filepath"
	"testing"
)

/* TestServiceMCPFileScope keeps personal definitions behind the grant check even when both paths open the same file. */
func TestServiceMCPFileScope(t *testing.T) {
	for _, alias := range []string{"home", "config link", "file link", "hard link"} {
		t.Run(alias, func(t *testing.T) {
			home, project := t.TempDir(), t.TempDir()
			writeConfig(t, home, `{"mcpServers":{"allowed":{"transport":"stdio","command":"one"},"private":{"transport":"stdio","command":"two","env_from":{"TOKEN":"PRIVATE_TOKEN"}}}}`)
			user, local := filepath.Join(home, ".vulpine"), filepath.Join(project, ".vulpine")
			switch alias {
			case "home":
				project = home
			case "config link":
				if err := os.Symlink(user, local); err != nil {
					t.Skip(err)
				}
			default:
				if err := os.Mkdir(local, 0700); err != nil {
					t.Fatal(err)
				}
				link := os.Symlink
				if alias == "hard link" {
					link = os.Link
				}
				if err := link(filepath.Join(user, "mcp.json"), filepath.Join(local, "mcp.json")); err != nil {
					t.Skip(err)
				}
			}
			if got := LoadService(home, project, nil); len(got.Servers) != 0 || len(got.Errors) != 0 {
				t.Errorf("ungranted personal file loaded, servers=%d errors=%v", len(got.Servers), got.Errors)
			}
			grants := []string{"allowed"}
			got := load(home, project, func(ref string) string {
				t.Errorf("resolved ungranted reference %q", ref)
				return ""
			}, &grants)
			if len(got.Servers) != 1 || got.Servers["allowed"].Scope != UserScope || len(got.Errors) != 0 {
				t.Errorf("granted file scope=%q servers=%d errors=%v", got.Servers["allowed"].Scope, len(got.Servers), got.Errors)
			}
			if ordinary := Load(home, project, nil); len(ordinary.Servers) != 2 || ordinary.Servers["private"].Scope != ProjectScope {
				t.Error("ordinary MCP discovery changed")
			}
		})
	}
}

/* TestServiceDistinctMCPFile preserves the complete project override even when filenames and server names match. */
func TestServiceDistinctMCPFile(t *testing.T) {
	home, project := t.TempDir(), t.TempDir()
	writeConfig(t, home, `{"mcpServers":{"shared":{"transport":"stdio","command":"personal"},"private":{"transport":"stdio","command":"private"}}}`)
	writeConfig(t, project, `{"mcpServers":{"shared":{"transport":"stdio","command":"project"}}}`)
	got := LoadService(home, project, []string{"shared"})
	if len(got.Servers) != 1 || got.Servers["shared"].Scope != ProjectScope || got.Servers["shared"].Definition.Command != "project" {
		t.Fatalf("unexpected project selection %+v", got)
	}
}
