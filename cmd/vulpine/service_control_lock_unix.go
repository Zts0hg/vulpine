//go:build darwin || dragonfly || freebsd || illumos || linux || netbsd || openbsd || solaris

package main

import (
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

/* privateControlPath enforces current-user access to the endpoint record and directory. */
func privateControlPath(info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(stat.Uid) == os.Geteuid() && info.Mode().Perm()&0077 == 0 && (info.IsDir() || stat.Nlink == 1)
}

/* lockControlFile takes an exclusive lock released automatically on process exit. */
func lockControlFile(file *os.File) error {
	return unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB)
}

/* protectControl uses the owner-only directory and file permissions on Unix. */
func protectControl(data []byte, seal bool) ([]byte, error) { return data, nil }
