package slash

import (
	"os"
	"syscall"
)

const serviceReadFlags = os.O_RDONLY

func singleServiceLink(file *os.File, _ os.FileInfo) bool {
	var info syscall.ByHandleFileInformation
	return syscall.GetFileInformationByHandle(syscall.Handle(file.Fd()), &info) == nil && info.NumberOfLinks == 1
}
