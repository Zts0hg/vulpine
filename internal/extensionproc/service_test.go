package extensionproc

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

/* TestServiceLaunchPathAndExit requires a relative command and preserves output even after exit. */
func TestServiceLaunchPathAndExit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell fixture")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "channel"), []byte("#!/bin/sh\nprintf 'last message'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if child, err := StartService(t.Context(), root, []string{"/channel"}, []string{}); err == nil {
		child.Close()
		t.Fatal("absolute command interpreted as package-relative")
	}
	child, err := StartService(t.Context(), root, []string{"channel"}, []string{})
	if err != nil {
		t.Fatal(err)
	}
	defer child.Close()
	if err := child.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	if data, err := io.ReadAll(child.Stdout); err != nil || string(data) != "last message" {
		t.Fatalf("final message %q: %v", data, err)
	}
	if err := child.Close(); err != nil {
		t.Fatal(err)
	}
}
