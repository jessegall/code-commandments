//go:build !darwin && !linux && !windows

package cache

func freeSpace(string) (int64, bool) {
	return 0, false
}
