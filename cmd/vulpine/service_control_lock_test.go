package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

/* TestServiceLockExclusiveAndReusable checks active instance exclusion and stale lock reuse. */
func TestServiceLockExclusiveAndReusable(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "channel")
	unlock, err := acquireServiceLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	if second, err := acquireServiceLock(dir); err == nil {
		second()
		t.Fatal("two instances own the same channel")
	}
	unlock()
	again, err := acquireServiceLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	again()
	if runtime.GOOS == "windows" {
		return
	}
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if unsafe, err := acquireServiceLock(dir); err == nil {
		unsafe()
		t.Fatal("accepted public control directory")
	}
	link := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(t.TempDir(), link); err != nil {
		t.Fatal(err)
	}
	if unsafe, err := acquireServiceLock(link); err == nil {
		unsafe()
		t.Fatal("accepted linked control directory")
	}
}
