package main

import (
	"errors"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

/* privateControlPath relies on per-account DPAPI instead of Unix file metadata. */
func privateControlPath(os.FileInfo) bool { return true }

/* lockControlFile retains one nonblocking process-owned byte range. */
func lockControlFile(file *os.File) error {
	return windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
}

/* protectControl seals the endpoint capability to the current Windows user. */
func protectControl(data []byte, seal bool) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("empty endpoint record")
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	var err error
	if seal {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte(nil), unsafe.Slice(out.Data, int(out.Size))...), nil
}
