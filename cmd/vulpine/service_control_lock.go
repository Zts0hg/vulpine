package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/Zts0hg/vulpine/internal/processtree"
)

/* checkControlPath rejects public, linked or nonregular local control paths. */
func checkControlPath(name string, directory bool) error {
	info, err := os.Lstat(name)
	if err != nil {
		return err
	}
	if info.IsDir() != directory || (!directory && !info.Mode().IsRegular()) || !privateControlPath(info) {
		return fmt.Errorf("service control requires a private owner-only path: %s", name)
	}
	return nil
}

/* acquireServiceLock retains an OS lock across startup, recovery and teardown. */
func acquireServiceLock(dir string) (func(), error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	if err := checkControlPath(dir, true); err != nil {
		return nil, err
	}
	name := filepath.Join(dir, "control.lock")
	if err := checkControlPath(name, false); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	file, err := os.OpenFile(name, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := lockControlFile(file); err != nil {
		file.Close()
		return nil, fmt.Errorf("service already running or control lock unavailable: %w", err)
	}
	unbind, err := processtree.BindOwner(file)
	if err != nil {
		file.Close()
		return nil, err
	}
	return sync.OnceFunc(func() {
		unbind()
		file.Close()
	}), nil
}
