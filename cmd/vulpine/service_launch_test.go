package main

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Zts0hg/vulpine/internal/extensionproc"
	"github.com/Zts0hg/vulpine/internal/packageconfig"
	"github.com/Zts0hg/vulpine/internal/packageloader"
	"github.com/Zts0hg/vulpine/internal/service"
)

/* TestServiceTransportDiagnostic keeps stdout open while a replay write fails during startup. */
func TestServiceTransportDiagnostic(t *testing.T) {
	for _, mode := range []string{"scanned", "delayed", "silent"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				stdout, adapter := io.Pipe()
				defer adapter.Close()
				reader, stdin := io.Pipe()
				reader.Close()
				p := serviceTransport(ctx, &packageloader.Service{Service: &extensionproc.Service{Stdout: stdout, Stdin: stdin}})
				write := func(frames string) {
					t.Helper()
					if _, err := io.WriteString(adapter, frames+"\n"); err != nil {
						t.Fatal(err)
					}
				}
				write(`{"kind":"ready","version":1,"app":"offline"}`)
				if m := <-p.in; m.Kind != "ready" {
					t.Fatal(m)
				}
				const diagnostic = `{"kind":"error","error":"final adapter diagnostic"}`
				if mode == "scanned" {
					write(diagnostic)
					synctest.Wait()
				}
				p.out <- service.Message{Kind: "notice", ID: "replay", Chat: "chat"}
				synctest.Wait()
				if mode == "delayed" {
					write(`{"kind":"input","id":"late","op":"task","user":"u","chat":"c"}` + "\n" + diagnostic)
				}
				time.Sleep(time.Second)
				select {
				case err := <-p.failed:
					if mode == "silent" {
						if err != io.ErrClosedPipe {
							t.Errorf("lost write failure: %v", err)
						}
					} else if err.Error() != "final adapter diagnostic" {
						t.Errorf("lost final diagnostic: %v", err)
					}
				default:
					t.Fatal("waiting for inherited stdout to close")
				}
				select {
				case m := <-p.in:
					t.Fatalf("unexpected input after write failure: %v", m)
				default:
				}
			})
		})
	}
}

/* installLaunchFixture installs an independent, network-free service and a local model profile. */
func installLaunchFixture(t *testing.T, mode string) (home, dir, record string) {
	t.Helper()
	home, work, source := t.TempDir(), t.TempDir(), t.TempDir()
	t.Chdir(work)
	t.Setenv("HOME", home)
	for _, v := range os.Environ() {
		key, _, _ := strings.Cut(v, "=")
		if strings.HasPrefix(key, "VULPINE_LLM_") {
			t.Setenv(key, "")
			if err := os.Unsetenv(key); err != nil {
				t.Fatal(err)
			}
		}
	}
	packageDeliveryGit(t, work, "init", "-q")
	packageDeliveryGit(t, work, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-q", "--allow-empty", "-m", "fixture")
	writeSettings(t, home, map[string]any{"llm": map[string]any{
		"default_provider": "local", "providers": map[string]any{
			"local": map[string]string{"protocol": "openai", "model": "private-local-model", "auth": "none", "base_url": "http://127.0.0.1:1/v1"},
		},
	}})
	dir = filepath.Join(home, ".vulpine", "services", "neutral")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	record = filepath.Join(dir, "observed-init")
	writeJSON := func(path string, v any) {
		t.Helper()
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	writeJSON(filepath.Join(dir, "host.json"), service.Config{Projects: map[string]service.Project{"example": {Root: work}}})
	writeJSON(filepath.Join(source, packageconfig.ManifestFile), packageconfig.Manifest{
		ManifestVersion: 1, Name: "neutral", Version: "1.0.0",
		HostAPI: packageconfig.VersionRange{MinInclusive: "1.0.0", MaxExclusive: "2.0.0"},
		Service: &packageconfig.Service{Version: 1, Command: []string{"./channel", record, mode}, Env: []string{"NEUTRAL_TEST_CREDENTIAL"}},
	})
	script := `#!/bin/sh
set -eu
: > "$1"
IFS= read -r hello
printf '%s' "$hello" > "$1"
[ "$NEUTRAL_TEST_CREDENTIAL" = "only-for-the-adapter" ]
if [ "$2" = inherited-before-ready ]; then
  sleep 30 &
  exit 1
fi
if [ "$2" = incompatible ]; then
  echo '{"kind":"ready","version":2,"app":"offline"}'
  exit 0
fi
echo '{"kind":"ready","version":1,"app":"offline"}'
if [ "$2" = disconnect ]; then exit 0; fi
if [ "$2" = inherited-after-ready ]; then
  sleep 30 &
  exit 1
fi
if [ "$2" = diagnostic ]; then
  echo '{"kind":"error","error":"final adapter diagnostic"}'
  exit 1
fi
while IFS= read -r line; do :; done
`
	if err := os.WriteFile(filepath.Join(source, "channel"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	if err := runPackage(t.Context(), home, work, []string{"install", "--scope", "user", "--path", source}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(record); !os.IsNotExist(err) {
		t.Fatal("installation started service")
	}
	t.Setenv("NEUTRAL_TEST_CREDENTIAL", "only-for-the-adapter")
	return home, dir, record
}

/* TestInstalledServiceLaunch exercises the production foreground entry, handshake and shutdown. */
func TestInstalledServiceLaunch(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell channel fixture")
	}
	for _, tc := range []struct{ mode, wantError string }{
		{"foreground", ""},
		{"incompatible", "invalid service frame or unsupported version"},
		{"disconnect", "service connection closed"},
		{"inherited-before-ready", "service connection closed"},
		{"inherited-after-ready", "service connection closed"},
		{"diagnostic", "final adapter diagnostic"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			home, dir, record := installLaunchFixture(t, tc.mode)
			t.Setenv("GIT_WORK_TREE", filepath.Join(home, "foreign"))
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if strings.HasPrefix(tc.mode, "inherited-") {
				var stop context.CancelFunc
				ctx, stop = context.WithTimeout(ctx, 4*time.Second)
				defer stop()
			}
			result := make(chan error, 1)
			go func() { result <- launchService(ctx, home, "neutral") }()
			timeout := time.After(15 * time.Second)
			if tc.mode == "foreground" {
				ticker := time.NewTicker(10 * time.Millisecond)
				defer ticker.Stop()
			waitReady:
				for {
					select {
					case err := <-result:
						t.Fatalf("exited before readiness: %v", err)
					case <-timeout:
						t.Fatal("no ready control endpoint")
					case <-ticker.C:
						endpoint, err := readControlEndpoint(dir)
						if os.IsNotExist(err) {
							continue
						}
						if err != nil {
							t.Fatal(err)
						}
						if v := os.Getenv("GIT_WORK_TREE"); v != "" {
							t.Fatal("retained foreign Git worktree")
						}
						if views, err := listControlled(ctx, endpoint); err != nil || len(views) != 0 {
							t.Fatalf("first listing: %v, %v", views, err)
						}
						if err := launchService(ctx, home, "neutral"); err == nil || !strings.Contains(err.Error(), "already running") {
							t.Fatalf("second start: %v", err)
						}
						cancel()
						break waitReady
					}
				}
			}
			select {
			case err := <-result:
				if tc.wantError == "" && err != nil || tc.wantError != "" && (err == nil || !strings.Contains(err.Error(), tc.wantError)) {
					t.Fatalf("exit=%v, want %q", err, tc.wantError)
				}
			case <-timeout:
				t.Fatal("service did not stop")
			}
			if _, err := readControlEndpoint(dir); !os.IsNotExist(err) {
				t.Fatalf("stale endpoint: %v", err)
			}
			unlock, err := acquireServiceLock(dir)
			if err != nil {
				t.Fatal(err)
			}
			unlock()
			raw, err := os.ReadFile(record)
			if err != nil {
				t.Fatal(err)
			}
			var init service.Message
			if err := decodeServiceFrame(raw, &init); err != nil || init.Kind != "init" || init.Package != "neutral" || init.Config != filepath.Join(dir, "channel.json") || !slices.Equal(init.Projects, []string{"example"}) {
				t.Fatalf("invalid initialization: %v", err)
			}
			if strings.Contains(string(raw), "private-local-model") || strings.Contains(string(raw), "only-for-the-adapter") {
				t.Fatal("host configuration or credential leaked into protocol")
			}
		})
	}
}
