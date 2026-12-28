//go:build darwin || dragonfly || freebsd || illumos || linux || netbsd || openbsd || solaris

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/Zts0hg/vulpine/internal/processtree"
)

/*
	TestServiceCrashStopsWriters kills the lock owner without running its

cleanup. The old command tries to write only after the next owner arrives.
*/
func TestServiceCrashStopsWriters(t *testing.T) {
	if os.Getenv("VULPINE_TEST_CRASH_OWNER") == "1" {
		unlock, err := acquireServiceLock("control")
		if err != nil {
			t.Fatal(err)
		}
		defer unlock()
		cmd := exec.Command("/bin/sh", "-c", `
			: > ready
			i=0
			while [ "$i" -lt 200 ]; do
				if [ -f resumed ]; then echo late > stale; exit; fi
				i=$((i+1))
				sleep .05
			done`)
		if _, err := processtree.Start(cmd); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(5 * time.Second)
		for {
			if _, err := os.Stat("ready"); err == nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("writer did not start")
			}
			time.Sleep(10 * time.Millisecond)
		}
		os.Exit(23)
	}
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestServiceCrashStopsWriters$")
	cmd.Dir = dir
	cmd.Env = []string{"VULPINE_TEST_CRASH_OWNER=1", "PATH=/usr/bin:/bin", "HOME=" + dir}
	out, err := cmd.CombinedOutput()
	var crash *exec.ExitError
	if !errors.As(err, &crash) || crash.ExitCode() != 23 {
		t.Fatalf("crash helper: %v %s", err, out)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		unlock, err := acquireServiceLock(filepath.Join(dir, "control"))
		if err == nil {
			defer unlock()
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := os.WriteFile(filepath.Join(dir, "resumed"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	if _, err := os.Stat(filepath.Join(dir, "stale")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a command outlived its service lock, stat error %v", err)
	}
}
