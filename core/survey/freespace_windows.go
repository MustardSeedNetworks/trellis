// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"os"

	"golang.org/x/sys/windows"
)

// freeSpace is what this process may still write in dir.
func freeSpace(dir string) (free uint64, err error) {
	name, err := windows.UTF16PtrFromString(dir)
	if err == nil {
		err = windows.GetDiskFreeSpaceEx(name, &free, nil, nil)
	}
	if err != nil {
		return 0, &os.PathError{Op: "GetDiskFreeSpaceEx", Path: dir, Err: err}
	}
	return free, nil
}

// lastWrite is the size of a file and the time it was last written. It asks
// the file itself: by name, Windows gives the size from when it was last closed.
func lastWrite(name string) (size, at int64, err error) {
	path, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, 0, err
	}
	const share = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE | windows.FILE_SHARE_DELETE
	file, err := windows.CreateFile(path, windows.FILE_READ_ATTRIBUTES, share, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = windows.CloseHandle(file) }()
	var info windows.ByHandleFileInformation
	if err = windows.GetFileInformationByHandle(file, &info); err != nil {
		return 0, 0, err
	}
	return int64(info.FileSizeHigh)<<32 | int64(info.FileSizeLow), info.LastWriteTime.Nanoseconds(), nil
}
