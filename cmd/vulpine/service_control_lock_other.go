//go:build !darwin && !dragonfly && !freebsd && !illumos && !linux && !netbsd && !openbsd && !solaris && !windows

package main

import (
	"errors"
	"os"
)

/* privateControlPath rejects platforms without service control isolation. */
func privateControlPath(os.FileInfo) bool { return false }

/* lockControlFile fails closed if package locking is unsupported. */
func lockControlFile(*os.File) error { return errors.New("service locking unavailable") }

/* protectControl never publishes a credential on unsupported platforms. */
func protectControl([]byte, bool) ([]byte, error) {
	return nil, errors.New("service control unavailable")
}
