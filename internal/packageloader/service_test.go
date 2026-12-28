package packageloader

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/packageconfig"
)

/* channelServiceFixture records every launch outside the immutable package. */
func channelServiceFixture(t *testing.T) (string, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell fixture")
	}
	dir := t.TempDir()
	marker := filepath.Join(t.TempDir(), "started")
	raw := `#!/bin/sh
trap '' TERM
printf '%s' started >"$1"
echo "$CHANNEL_TEST_KEY:$MODEL_TEST_KEY:$2"
while read -r line; do echo "$line"; done
while :; do sleep 1; done
`
	if err := os.WriteFile(filepath.Join(dir, "bot"), []byte(raw), 0700); err != nil {
		t.Fatal(err)
	}
	writeFixtureManifest(t, dir, packageconfig.Manifest{
		ManifestVersion: 1, Name: "channel", Version: "1.0.0",
		HostAPI: packageconfig.VersionRange{MinInclusive: "1.0.0", MaxExclusive: "2.0.0"},
		Service: &packageconfig.Service{Version: 1, Command: []string{"./bot", marker, "literal $HOME"}, Env: []string{"CHANNEL_TEST_KEY"}},
	})
	return dir, marker
}

/* TestServiceLeaseAndProcess exercises installation, list validation, ordinary load and explicit launch. */
func TestServiceLeaseAndProcess(t *testing.T) {
	ctx := t.Context()
	manager, home, _ := loaderFixture(t)
	source, marker := channelServiceFixture(t)
	change := installFixture(t, manager, agent.ScopeUser, source)
	snapshot, err := manager.Stores.SnapshotAllLeased(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, err := range ValidateSelections(ctx, snapshot.Selections, Config{}) {
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := snapshot.Close(); err != nil {
		t.Fatal(err)
	}
	owner, err := Load(ctx, manager.Stores, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := owner.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("unexpected start during install/list/load: %v", err)
	}
	t.Setenv("CHANNEL_TEST_KEY", "channel-only")
	t.Setenv("MODEL_TEST_KEY", "model-only")
	child, err := StartService(ctx, manager.Stores, "channel")
	if err != nil {
		t.Fatal(err)
	}
	defer child.Close()
	if _, found := os.LookupEnv("CHANNEL_TEST_KEY"); found || os.Getenv("MODEL_TEST_KEY") != "model-only" || !slices.Equal(child.EnvNames, []string{"CHANNEL_TEST_KEY"}) {
		t.Fatal("unexpected host environment after start")
	}
	done := make(chan error, 1)
	go func() {
		reader := bufio.NewReader(child.Stdout)
		if _, err := fmt.Fprintln(child.Stdin, "response"); err != nil {
			done <- err
			return
		}
		for _, want := range []string{"channel-only::literal $HOME\n", "response\n"} {
			got, err := reader.ReadString('\n')
			if err != nil || got != want {
				done <- fmt.Errorf("invalid service stream or environment: %v", err)
				return
			}
		}
		done <- nil
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no service output")
	}
	removed, err := manager.Remove(ctx, agent.ScopeUser, "channel")
	if err != nil || !removed.CleanupPending {
		t.Fatalf("generation not leased: %+v %v", removed, err)
	}
	root := filepath.Join(home, ".vulpine", "package-cache", "channel", change.Record.Generation)
	if _, err := os.Stat(root); err != nil {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if !errors.Is(child.Wait(cancelled), context.Canceled) {
		t.Fatal("wait did not honor context")
	}
	if err := child.Close(); err != nil {
		t.Fatal(err)
	}
	if err := child.Wait(ctx); err == nil {
		t.Fatal("expected signalled child")
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("lease not released: %v", err)
	}
}

/* TestServiceInvalidSelectionNeverFallsBack rejects a changed generation and a project shadow without a service. */
func TestServiceInvalidSelectionNeverFallsBack(t *testing.T) {
	manager, _, project := loaderFixture(t)
	source, marker := channelServiceFixture(t)
	installFixture(t, manager, agent.ScopeUser, source)
	change := installFixture(t, manager, agent.ScopeProject, source)
	binary := filepath.Join(project, ".vulpine", "package-cache", "channel", change.Record.Generation, "bot")
	if err := os.WriteFile(binary, []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if child, err := StartService(t.Context(), manager.Stores, "channel"); err == nil {
		child.Close()
		t.Fatal("changed project generation allowed")
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("started shadowed service")
	}
	if _, err := manager.Remove(t.Context(), agent.ScopeProject, "channel"); err != nil {
		t.Fatal(err)
	}
	installFixture(t, manager, agent.ScopeProject, packageFixture(t, "channel", "skill"))
	if child, err := StartService(t.Context(), manager.Stores, "channel"); err == nil {
		child.Close()
		t.Fatal("ignored non-service project selection")
	}
}
