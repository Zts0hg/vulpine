package packageloader

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Zts0hg/vulpine/agent"
)

/* TestScopedLoadSkipsPersonalWorkersBeforeLaunch verifies startup and release of omitted packages. */
func TestScopedLoadSkipsPersonalWorkersBeforeLaunch(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fixture uses a shell wrapper")
	}
	manager, _, _ := loaderFixture(t)
	ctx := t.Context()
	marker := filepath.Join(t.TempDir(), "started")
	source := packageFixture(t, "personal", "tool")
	launcher := filepath.Join(source, "worker")
	if err := os.Rename(launcher, launcher+".bin"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(launcher, []byte("#!/bin/sh\nprintf start > '"+marker+"'\nexec \"$0.bin\" \"$@\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	installFixture(t, manager, agent.ScopeUser, source)
	if err := os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	installFixture(t, manager, agent.ScopeProject, packageFixture(t, "shared", "skill"))
	for _, grant := range []bool{false, true} {
		o, err := Load(ctx, manager.Stores, Config{AllowUserPackage: func(name string) bool { return grant && name == "personal" }})
		if err != nil {
			t.Fatal(err)
		}
		catalog := o.Catalog()
		if _, err := os.Stat(marker); (err == nil) != grant || (len(catalog.Tools) != 0) != grant || len(catalog.Entries) != 1 || catalog.Entries[0].ID != "shared:guide" {
			t.Errorf("grant=%v launched=%v catalog=%+v", grant, err, catalog)
		}
		if err := o.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
