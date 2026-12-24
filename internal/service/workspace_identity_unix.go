//go:build unix && !darwin

package service

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

/* unixDirectoryIdentity retains the same device and inode evidence used by os.SameFile. */
func unixDirectoryIdentity(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() || st.Ino == 0 {
		return "", errors.New("directory identity unavailable")
	}
	return fmt.Sprintf("unix:%x:%x", st.Dev, st.Ino), nil
}
