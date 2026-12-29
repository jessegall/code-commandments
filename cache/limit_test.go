package cache

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// holding is a registered project whose cache holds files of a thousandth of a gigabyte, each used its own age ago.
func holding(t *testing.T, project string, ages ...time.Duration) Place {
	t.Helper()
	place := Place{Folder: t.TempDir(), Project: project}
	for at, age := range ages {
		path := filepath.Join(place.Folder, Lines, fmt.Sprintf("%d.line", at))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		err = file.Truncate(Gigabyte / 1000)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		used := time.Now().Add(-age)
		if err := os.Chtimes(path, used, used); err != nil {
			t.Fatal(err)
		}
	}
	Register(place.Folder, project)

	return place
}

func (p Place) keeps(at int) bool {
	_, err := os.Stat(filepath.Join(p.Folder, Lines, fmt.Sprintf("%d.line", at)))

	return err == nil
}

func TestWhatWasUsedLongestAgoGoesFirstWhicheverProjectHoldsIt(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	one := holding(t, "one", 2*time.Hour, 9*time.Hour)
	two := holding(t, "two", 8*time.Hour, 3*time.Hour)

	t.Setenv(LimitVariable, "0.0025")
	KeepWithinLimit(time.Now())

	if !one.keeps(0) || !two.keeps(1) || one.keeps(1) || two.keeps(0) {
		t.Errorf("want the two used longest ago gone, kept %v %v and %v %v", one.keeps(0), one.keeps(1), two.keeps(0), two.keeps(1))
	}

	holding(t, "three", 5*time.Hour)
	KeepWithinLimit(time.Now())
	if !two.keeps(1) {
		t.Error("the limit was checked again within ten minutes")
	}
}

func TestWhatARunGoingOnMayNeedIsKeptPastTheLimit(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv(LimitVariable, "0.0001")
	place := holding(t, "one", time.Minute, 30*time.Minute, 2*time.Hour)

	KeepWithinLimit(time.Now())

	if !place.keeps(0) || !place.keeps(1) || place.keeps(2) {
		t.Errorf("want only the file unused for two hours gone, kept %v %v %v", place.keeps(0), place.keeps(1), place.keeps(2))
	}
}

func TestTheCacheMypyKeepsForACheckoutGoesWhole(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv(LimitVariable, "0.0001")
	place := holding(t, "one")
	checkout := filepath.Join(place.Folder, Mypy, "checkout")
	if err := os.MkdirAll(checkout, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(checkout, "a.data.json"), make([]byte, 1<<20), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(checkout, old, old); err != nil {
		t.Fatal(err)
	}

	KeepWithinLimit(time.Now())

	if _, err := os.Stat(checkout); err == nil {
		t.Error("a checkout's mypy cache unused for two hours stands past the limit")
	}
}

func TestTheLimitFollowsTheFreeSpaceUnlessAProjectNamesOne(t *testing.T) {
	for space, want := range map[int64]int64{30 * Gigabyte: 3 * Gigabyte, 900 * Gigabyte: MostGigabytes * Gigabyte} {
		if got := shareOf(space); got != want {
			t.Errorf("%d bytes of space allow %d, want %d", space, got, want)
		}
	}

	t.Setenv("XDG_CACHE_HOME", filepath.Join(t.TempDir(), "not", "made", "yet"))
	t.Setenv(LimitVariable, "")
	if limit := Limit(0); limit <= 0 || limit > MostGigabytes*Gigabyte {
		t.Errorf("this disk allows %d bytes", limit)
	}
	LimitTo(1.5)
	if limit := Limit(0); limit != 3*Gigabyte/2 {
		t.Errorf("a project that names 1.5 GB is given %d bytes", limit)
	}
}

func TestAProjectWhoseFolderIsGoneIsForgotten(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	gone := holding(t, "gone")
	if len(Places()) != 1 || os.RemoveAll(gone.Folder) != nil || len(Places()) != 0 {
		t.Errorf("places stand as %v", Places())
	}
}
