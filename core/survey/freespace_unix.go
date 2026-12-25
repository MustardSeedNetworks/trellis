// SPDX-License-Identifier: BUSL-1.1

//go:build unix

package survey

import (
	"os"

	"golang.org/x/sys/unix"
)

// freeSpace is what this process may still write in dir.
func freeSpace(dir string) (uint64, error) {
	var stat unix.Statfs_t
	if err := unix.Statfs(dir, &stat); err != nil {
		return 0, &os.PathError{Op: "statfs", Path: dir, Err: err}
	}
	return stat.Bavail * uint64(max(stat.Bsize, 0)), nil
}

// lastWrite is the size of a file and the time it was last written. It asks by
// name: closing the file would drop the locks SQLite holds on it here.
func lastWrite(name string) (size, at int64, err error) {
	info, err := os.Stat(name)
	if err != nil {
		return 0, 0, err
	}
	return info.Size(), info.ModTime().UnixNano(), nil
}
