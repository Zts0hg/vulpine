package slash

import (
	"os"
	"path/filepath"
	"testing"
)

/* TestServiceHomeProjectSkills verifies that only named personal skills are eligible when home is a repository. */
func TestServiceHomeProjectSkills(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(home, ".vulpine", "skills", "group", "allowed", "SKILL.md"), "allowed")
	writeFile(t, filepath.Join(home, ".claude", "skills", "private", "SKILL.md"), "private")
	writeFile(t, filepath.Join(home, ".vulpine", "commands", "other.md"), "personal command")
	for _, project := range []string{home, filepath.Join(t.TempDir(), "home-link")} {
		if project != home {
			if err := os.Symlink(home, project); err != nil {
				t.Skip(err)
			}
		}
		if got := NewServiceRegistry(work, project, home, nil).All(); len(got) != 0 {
			t.Errorf("ungranted commands loaded at %q: %d", project, len(got))
		}
		got := NewServiceRegistry(work, project, home, []string{"group:allowed"}).All()
		if len(got) != 1 || got[0].Source != SourceVulpineUser || got[0].Name != "group:allowed" {
			t.Errorf("expected only the named personal skill, got %+v", got)
		}
	}
}

/* TestServiceSkillFileScope exercises linked commands and nested skills in both supported configuration directories. */
func TestServiceSkillFileScope(t *testing.T) {
	for _, alias := range []string{"config link", "skill link", "command link", "hard link", "grant link", "grant directory", "alias of granted skill"} {
		t.Run(alias, func(t *testing.T) {
			home, project, work := t.TempDir(), t.TempDir(), t.TempDir()
			user := filepath.Join(home, ".vulpine")
			local := filepath.Join(project, ".claude")
			private := filepath.Join(user, "skills", "private", "SKILL.md")
			writeFile(t, private, "private")
			writeFile(t, filepath.Join(home, ".claude", "skills", "group", "allowed", "SKILL.md"), "allowed")
			writeFile(t, filepath.Join(project, ".vulpine", "skills", "shared", "SKILL.md"), "shared")
			writeFile(t, filepath.Join(project, ".vulpine", "commands", "run.md"), "project command")
			source, target := private, filepath.Join(local, "skills", "group", "alias", "SKILL.md")
			link := os.Symlink
			switch alias {
			case "config link":
				source, target = user, local
			case "command link":
				source, target = filepath.Join(user, "commands", "private.md"), filepath.Join(local, "commands", "group", "alias.md")
				writeFile(t, source, "private command")
			case "hard link":
				link = os.Link
			case "grant link":
				target = filepath.Join(user, "skills", "group", "allowed", "SKILL.md")
			case "grant directory":
				source, target = filepath.Dir(private), filepath.Join(user, "skills", "group", "allowed")
			case "alias of granted skill":
				source = filepath.Join(home, ".claude", "skills", "group", "allowed", "SKILL.md")
			}
			if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
				t.Fatal(err)
			}
			if err := link(source, target); err != nil {
				t.Skip(err)
			}
			registry := NewServiceRegistry(work, project, home, []string{"group:allowed"})
			if got := registry.All(); len(got) != 3 {
				t.Errorf("expected one granted skill and two project resources, got %d", len(got))
			}
			for name, want := range map[string]string{"group:allowed": "allowed", "shared": "shared", "run": "project command"} {
				if cmd, ok := registry.Lookup(name); !ok || cmd.Content != want {
					t.Errorf("expected %q to resolve to %q, got %+v", name, want, cmd)
				}
			}
			if alias == "skill link" {
				_, commands, err := DiscoverCommands(project, home)
				if err != nil || len(commands) != 3 {
					t.Fatalf("ordinary discovery changed, got %d commands and %v", len(commands), err)
				}
			}
		})
	}
}
