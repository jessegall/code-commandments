package cache

import (
	"os"
	"path/filepath"
	"time"

	"github.com/jessegall/code-commandments/cli/atomic"
	"github.com/jessegall/code-commandments/walk"
)

const SweptMark = ".swept"

// Sweep removes what no run used for the hours the cache keeps, at most once a sweep.
func Sweep(folder string, now time.Time) {
	if !dueForSweep(folder, now) {
		return
	}
	mark := filepath.Join(folder, SweptMark)
	for _, path := range walk.AllFiles(folder) {
		if info, err := os.Lstat(path); err == nil && path != mark && now.Sub(info.ModTime()) > KeptFor() {
			os.Remove(path)
		}
	}
}

// Used marks a folder the run uses as used now, and now and then forgets every folder beside it that no run used for
// the hours the cache keeps: a bridge unpacked for an older release, an older release's binary, the shared folder of
// a project no longer judged.
func Used(folder string) {
	now := time.Now()
	os.Chtimes(folder, now, now)
	if parent := filepath.Dir(folder); dueForSweep(parent, now) {
		ForgetUnused(parent, now)
	}
}

func dueForSweep(folder string, now time.Time) bool {
	return dueEvery(SweptEvery(), folder, now)
}

// dueEvery says whether the folder was last gone over that long ago or more, and marks it gone over now when it was.
func dueEvery(interval time.Duration, folder string, now time.Time) bool {
	mark := filepath.Join(folder, SweptMark)
	if info, err := os.Stat(mark); err == nil && now.Sub(info.ModTime()) < interval {
		return false
	}
	if atomic.Write(mark, "") == nil {
		os.Chtimes(mark, now, now)
	}

	return true
}

func ForgetUnused(parent string, now time.Time) {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return
	}

	for _, entry := range entries {
		info, err := entry.Info()
		if err == nil && entry.IsDir() && now.Sub(info.ModTime()) > KeptFor() {
			os.RemoveAll(filepath.Join(parent, entry.Name()))
		}
	}
}

// Scratch is a new folder for one run's passing work, in the tool's own cache rather than the system's temporary
// folder, so one a crashed run left behind is let go of like any folder no run used.
func Scratch(prefix string) (string, error) {
	ours, err := Ours()
	if err != nil {
		return "", err
	}
	parent := filepath.Join(ours, "scratch")
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", err
	}
	folder, err := os.MkdirTemp(parent, prefix)
	if err != nil {
		return "", err
	}
	Used(folder)

	return folder, nil
}
