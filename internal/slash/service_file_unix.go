//go:build unix

package slash

import (
	"os"
	"syscall"
)

/* serviceReadFlags prevents a FIFO replacement from blocking discovery before Stat. */
const serviceReadFlags = os.O_RDONLY | syscall.O_NONBLOCK

func singleServiceLink(_ *os.File, info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Nlink == 1
}
