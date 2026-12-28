package service

import (
	"errors"
	"fmt"

	"golang.org/x/sys/unix"
)

/* directoryIdentity uses the birth time when statx exposes it, since an inode can be reused. */
func directoryIdentity(path string) (string, error) {
	var st unix.Statx_t
	err := unix.Statx(unix.AT_FDCWD, path, 0, unix.STATX_BASIC_STATS|unix.STATX_BTIME, &st)
	if err == nil && st.Mask&unix.STATX_BTIME != 0 {
		if st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Ino == 0 {
			return "", errors.New("directory identity unavailable")
		}
		return fmt.Sprintf("linux:%x:%x:%x:%x:%x", st.Dev_major, st.Dev_minor, st.Ino, st.Btime.Sec, st.Btime.Nsec), nil
	}
	if err != nil && !errors.Is(err, unix.ENOSYS) && !errors.Is(err, unix.EINVAL) && !errors.Is(err, unix.EPERM) && !errors.Is(err, unix.EOPNOTSUPP) {
		return "", err
	}
	return unixDirectoryIdentity(path)
}
