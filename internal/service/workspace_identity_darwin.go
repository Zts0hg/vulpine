package service

import (
	"errors"
	"fmt"

	"golang.org/x/sys/unix"
)

/* directoryIdentity survives changes to the checkout's contents and rejects a reused pathname. */
func directoryIdentity(path string) (string, error) {
	var st unix.Stat_t
	if err := unix.Stat(path, &st); err != nil {
		return "", err
	}
	if st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Ino == 0 {
		return "", errors.New("directory identity unavailable")
	}
	return fmt.Sprintf("darwin:%x:%x:%x:%x", st.Dev, st.Ino, st.Btim.Sec, st.Btim.Nsec), nil
}
