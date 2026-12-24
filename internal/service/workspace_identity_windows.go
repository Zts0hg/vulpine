package service

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

/* directoryIdentity includes creation time because Windows may reuse a deleted directory's file index. */
func directoryIdentity(path string) (string, error) {
	dir, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(syscall.Handle(dir.Fd()), &info); err != nil {
		return "", &os.PathError{Op: "GetFileInformationByHandle", Path: path, Err: err}
	}
	if info.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY == 0 {
		return "", errors.New("expected a directory")
	}
	index := uint64(info.FileIndexHigh)<<32 | uint64(info.FileIndexLow)
	created := uint64(info.CreationTime.HighDateTime)<<32 | uint64(info.CreationTime.LowDateTime)
	if info.VolumeSerialNumber == 0 || index == 0 || created == 0 {
		return "", errors.New("directory identity unavailable")
	}
	return fmt.Sprintf("windows:%x:%x:%x", info.VolumeSerialNumber, index, created), nil
}
