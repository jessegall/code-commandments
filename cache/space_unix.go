//go:build darwin || linux

package cache

import "syscall"

// freeSpace is how many bytes the user may still write on the disk the folder is on.
func freeSpace(folder string) (int64, bool) {
	var disk syscall.Statfs_t
	if syscall.Statfs(folder, &disk) != nil {
		return 0, false
	}

	return int64(disk.Bavail) * int64(disk.Bsize), true
}
