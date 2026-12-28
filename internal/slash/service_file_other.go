//go:build !unix && !windows

package slash

import "os"

const serviceReadFlags = os.O_RDONLY

/* singleServiceLink declines files whose link count cannot be verified. */
func singleServiceLink(*os.File, os.FileInfo) bool { return false }
