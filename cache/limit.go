package cache

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"
)

const (
	LimitVariable = "COMMANDMENTS_CACHE_GIGABYTES"

	Gigabyte = 1 << 30

	// ShareOfSpace is the part of the space the cache could fill that it may hold when no project names a size: one in
	// this many bytes, so the cache shrinks as the disk fills.
	ShareOfSpace = 10

	// MostGigabytes is the most the cache holds when no project names a size, however large the disk is.
	MostGigabytes = 20

	// whenUnknown is the limit where the system does not say how much space is free.
	whenUnknown = 5 * Gigabyte

	limitCheckedEvery = 10 * time.Minute

	// stillNeeded is how recently used a file must be for the limit to spare it: a run going on renews what it reads
	// once renewedAtMostEvery has gone by, so what it reads is never older than that when it starts.
	stillNeeded = time.Hour
)

// LimitTo sets the most gigabytes the caches of all projects hold together, for this run and every bridge it starts.
func LimitTo(gigabytes float64) {
	if gigabytes > 0 {
		os.Setenv(LimitVariable, strconv.FormatFloat(gigabytes, 'f', -1, 64))
	}
}

// ChosenLimit is the size a project named, and whether one was named.
func ChosenLimit() (int64, bool) {
	gigabytes, err := strconv.ParseFloat(os.Getenv(LimitVariable), 64)
	if err != nil || gigabytes <= 0 {
		return 0, false
	}

	return int64(gigabytes * Gigabyte), true
}

// Limit is the most bytes the caches of all projects may hold together: what a project named, else a share of the
// space they could fill, which is what is free and what they hold already.
func Limit(held int64) int64 {
	if chosen, named := ChosenLimit(); named {
		return chosen
	}
	ours, err := Ours()
	if err != nil {
		return whenUnknown
	}
	free, known := freeSpace(existing(ours))
	if !known {
		return whenUnknown
	}

	return shareOf(free + held)
}

func shareOf(space int64) int64 {
	return min(space/ShareOfSpace, MostGigabytes*Gigabyte)
}

// existing is the nearest folder at or above the path that is there, since a system answers for no other.
func existing(path string) string {
	for path != filepath.Dir(path) {
		if _, err := os.Stat(path); err == nil {
			return path
		}
		path = filepath.Dir(path)
	}

	return path
}

// KeepWithinLimit brings the caches of all projects under the limit together, looking at most once every ten minutes.
func KeepWithinLimit(now time.Time) {
	places, err := placesFolder()
	if err != nil || !dueEvery(limitCheckedEvery, places, now) {
		return
	}
	var held []entry
	for _, place := range Places() {
		held = append(held, place.entries()...)
	}
	trim(held, Limit(sizeOf(held)), now)
}

// entry is what the limit removes as one: a file, or the whole cache mypy keeps for one checkout.
type entry struct {
	path string
	used time.Time
	size int64
}

func sizeOf(held []entry) int64 {
	var size int64
	for _, each := range held {
		size += each.size
	}

	return size
}

// trim removes the entries used longest ago until the rest holds at most the bytes asked for, and gives what is left.
func trim(held []entry, most int64, now time.Time) int64 {
	left := sizeOf(held)
	slices.SortFunc(held, func(a, b entry) int { return a.used.Compare(b.used) })
	for _, each := range held {
		if left <= most || now.Sub(each.used) < stillNeeded {
			break
		}
		if os.RemoveAll(each.path) == nil {
			left -= each.size
		}
	}

	return left
}

// filesIn are the files under a folder, each an entry of its own, but for the marks and locks the runs keep there.
func filesIn(folder string) []entry {
	var held []entry
	filepath.WalkDir(folder, func(path string, found fs.DirEntry, err error) error {
		if err != nil || !found.Type().IsRegular() || found.Name() == SweptMark || filepath.Ext(path) == ".lock" {
			return nil
		}
		if info, err := found.Info(); err == nil {
			held = append(held, entry{path, info.ModTime(), info.Size()})
		}

		return nil
	})

	return held
}
