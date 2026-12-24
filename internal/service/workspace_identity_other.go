//go:build unix && !linux && !darwin

package service

/* directoryIdentity uses native file identity on other Unix systems. */
func directoryIdentity(path string) (string, error) {
	return unixDirectoryIdentity(path)
}
