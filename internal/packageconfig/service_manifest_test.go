package packageconfig

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

/* TestInstalledServiceContract verifies the service declaration is independent of ordinary workers. */
func TestInstalledServiceContract(t *testing.T) {
	doc := manifestDocument()
	delete(doc, "skills")
	delete(doc, "entries")
	declaration := map[string]any{"version": 1, "command": []string{"./bot"}, "env": []string{"BOT_SECRET"}}
	doc["service"] = declaration
	m, err := ParseManifest(manifestBytes(t, doc))
	if err != nil || m.Worker != nil || m.Validate("1.0.0") != nil {
		t.Fatalf("service manifest failed: %v", err)
	}
	declaration["version"] = 2
	if m, err = ParseManifest(manifestBytes(t, doc)); err == nil && m.Validate("1.0.0") == nil {
		t.Fatal("unsupported version accepted")
	}
}

/* TestServiceDeclarationRejectsInvalidFields checks commands and credential names at parse time. */
func TestServiceDeclarationRejectsInvalidFields(t *testing.T) {
	for _, bad := range []map[string]any{
		{"command": []string{"./bot"}},
		{"version": 1, "command": []string{}},
		{"version": 1, "command": []string{""}},
		{"version": 1, "command": []string{"../bot"}},
		{"version": 1, "command": []string{"/bin/sh"}},
		{"version": 1, "command": []string{"./bot", "bad\x00arg"}},
		{"version": 1, "command": []any{"./bot", nil}},
		{"version": 1, "command": []string{"./bot"}, "env": []string{"BAD=VALUE"}},
		{"version": 1, "command": []string{"./bot"}, "env": []string{"KEY", "KEY"}},
		{"version": 1, "command": []string{"./bot"}, "env": []string{"PATH"}},
		{"version": 1, "command": []string{"./bot"}, "extra": true},
	} {
		doc := manifestDocument()
		doc["service"] = bad
		if _, err := ParseManifest(manifestBytes(t, doc)); err == nil {
			t.Errorf("accepted invalid service %+v", bad)
		}
	}
}

/* TestServiceResourcesRequireExecutable checks the installed file through the opened generation. */
func TestServiceResourcesRequireExecutable(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	doc := manifestDocument()
	delete(doc, "skills")
	delete(doc, "entries")
	doc["service"] = map[string]any{"version": 1, "command": []string{"./bot"}}
	m, err := ParseManifest(manifestBytes(t, doc))
	if err != nil {
		t.Fatal(err)
	}
	if err = ValidateResources(root, m); err == nil {
		t.Fatal("accepted missing binary")
	}
	if runtime.GOOS == "windows" {
		return
	}
	binary := filepath.Join(dir, "bot")
	if err = os.WriteFile(binary, []byte("not executable"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = ValidateResources(root, m); err == nil {
		t.Fatal("accepted non-executable binary")
	}
	if err = os.Chmod(binary, 0700); err != nil {
		t.Fatal(err)
	}
	if err = ValidateResources(root, m); err != nil {
		t.Fatal(err)
	}
}
