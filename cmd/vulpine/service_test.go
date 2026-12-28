package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zts0hg/vulpine/internal/service"
)

/* TestServiceStartupSettings verifies bad launch settings cannot choose a fallback workspace. */
func TestServiceStartupSettings(t *testing.T) {
	d := t.TempDir()
	write := func(raw string) {
		t.Helper()
		if e := os.WriteFile(filepath.Join(d, "host.json"), []byte(raw), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write(fmt.Sprintf(`{"projects":{"client":{"root":%q}},"concurrency":2}`, d))
	if _, err := readServiceConfig(d); err == nil {
		t.Error("accepted a directory without Git HEAD")
	}
	packageDeliveryGit(t, d, "init", "-q")
	packageDeliveryGit(t, d, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-q", "--allow-empty", "-m", "base")
	if c, e := readServiceConfig(d); e != nil || c.Concurrency != 2 {
		t.Fatal(c, e)
	}
	root, err := filepath.EvalSymlinks(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{d + "/", d + "/."} {
		write(fmt.Sprintf(`{"projects":{"client":{"root":%q,"personalSkills":["allowed"]}}}`, path))
		cfg, err := readServiceConfig(d)
		p := cfg.Projects["client"]
		if err != nil || p.Root != root || len(p.PersonalSkills) != 1 || p.PersonalSkills[0] != "allowed" {
			t.Errorf("project from %q = %+v, err = %v", path, p, err)
		}
	}
	for _, doc := range []string{`{"projects":{}}`, `{"projects":{"p":{"root":"."}}}`, fmt.Sprintf(`{"projects":{"p":{"root":%q}},"runSeconds":-1}`, d), `{"projects":{"p":{"root":"/nonexistent"}}}`} {
		write(doc)
		if _, e := readServiceConfig(d); e == nil {
			t.Fatal(doc)
		}
	}
	for _, s := range []string{"../x", "..", ".", "/", "", "core", "vulpine", strings.Repeat("a", 25)} {
		if validServiceName(s) {
			t.Fatal(s)
		}
	}
}

/* TestServiceHostConfigDuplicates keeps one unambiguous checkout and grant set per project ID. */
func TestServiceHostConfigDuplicates(t *testing.T) {
	dir := t.TempDir()
	project := func() string {
		t.Helper()
		path := t.TempDir()
		packageDeliveryGit(t, path, "init", "-q")
		packageDeliveryGit(t, path, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-q", "--allow-empty", "-m", "base")
		return path
	}
	a, b := project(), project()
	read := func(template string) (service.Config, error) {
		t.Helper()
		raw := fmt.Sprintf(template, a, b)
		if err := os.WriteFile(filepath.Join(dir, "host.json"), []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		return readServiceConfig(dir)
	}
	for _, template := range []string{
		`{"projects":{"client":{"root":%[1]q},"client":{"root":%[2]q}}}`,
		`{"projects":{"client":{"root":%[2]q},"cli\u0065nt":{"root":%[1]q}}}`,
		`{"projects":{"client":{"root":%[1]q}},"Projects":{"client":{"root":%[2]q}}}`,
		`{"projects":{"client":{"root":%[1]q,"Root":%[2]q}}}`,
		`{"projects":{"client":{"root":%[1]q,"personalMCP":[],"PersonalMCP":["server"]},"other":{"root":%[2]q}}}`,
		`{"projects":{"client":{"root":%[1]q},"other":{"root":%[2]q}},"waitSeconds":2,"waitSeconds":3}`,
	} {
		if _, err := read(template); err == nil {
			t.Errorf("accepted ambiguous host settings %s", template)
		}
	}
	cfg, err := read(`{"Projects":{"Client":{"Root":%[1]q,"personalMCP":["one","two"]},"client":{"root":%[2]q}}}`)
	if err != nil || len(cfg.Projects) != 2 || !cfg.Projects["Client"].MatchesRoot(a) || !cfg.Projects["client"].MatchesRoot(b) || len(cfg.Projects["Client"].PersonalMCP) != 2 {
		t.Fatalf("distinct project IDs or grants changed: %v, %v", cfg.Projects, err)
	}
}

/* TestServiceProjectNames protects the exact ID shared by commands and project cards. */
func TestServiceProjectNames(t *testing.T) {
	dir := t.TempDir()
	packageDeliveryGit(t, dir, "init", "-q")
	packageDeliveryGit(t, dir, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-q", "--allow-empty", "-m", "base")
	read := func(name string) (service.Config, error) {
		t.Helper()
		raw := fmt.Sprintf(`{"projects":{"客户端":{"root":%q},%q:{"root":%q}}}`, dir, name, dir)
		if err := os.WriteFile(filepath.Join(dir, "host.json"), []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		return readServiceConfig(dir)
	}
	for _, name := range []string{"客户端\u3000", "\u00a0客户端", "客\u2003户端", "客户端\r", "client beta", "client/beta", "client\\beta"} {
		if _, err := read(name); err == nil {
			t.Errorf("accepted project %q", name)
		}
	}
	cfg, err := read("服务端-2")
	if err != nil || len(cfg.Projects) != 2 || cfg.Projects["服务端-2"].Root == "" || cfg.Projects["客户端"].Root == "" {
		t.Fatalf("project names changed: %v, %v", cfg.Projects, err)
	}
}

/* TestServiceTransportChecksVersion distinguishes omission from an unsupported wire value. */
func TestServiceTransportChecksVersion(t *testing.T) {
	for _, body := range []string{
		`"kind":"input","id":"i","chat":"c","op":"task","user":"u"`,
		`"kind":"receipt","id":"r"`,
		`"kind":"error","error":"failed"`,
	} {
		for _, version := range []string{"", "1", "0", "null", "-1", "2", `"1"`, `0,"version":1`} {
			frame := "{" + body
			if version != "" {
				frame += `,"version":` + version
			}
			var m service.Message
			err := decodeServiceFrame([]byte(frame+"}"), &m)
			if (err == nil) != (version == "" || version == "1") {
				t.Errorf("version %q body %s, err=%v", version, body, err)
			}
		}
	}
}

/* TestServiceTransportRejectsMalformedChannelInput rejects a host command on the adapter pipe. */
func TestServiceTransportRejectsMalformedChannelInput(t *testing.T) {
	for _, line := range []string{`{"kind":"ready","app":"app","version":1}`, `{"kind":"input","op":"takeover","id":"i","user":"u","chat":"c"}`, `{"kind":"ready","app":"app","version":1,"unknown":1}`, strings.Repeat("x", 20)} {
		var m service.Message
		err := decodeServiceFrame([]byte(line), &m)
		if (err == nil) != (line == `{"kind":"ready","app":"app","version":1}`) {
			t.Fatal(line, err)
		}
	}
}
