package cache

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestASweepLetsGoOfTreesNotUsedForTheTimeACacheIsKept(t *testing.T) {
	folder := t.TempDir()
	now := time.Now()
	stale, fresh := filepath.Join(folder, "stale.tree"), filepath.Join(folder, "fresh.tree")
	for _, tree := range []string{stale, fresh} {
		if err := os.WriteFile(tree, []byte("{}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old := now.Add(-KeptFor() - time.Hour)
	if err := os.Chtimes(stale, old, old); err != nil {
		t.Fatal(err)
	}

	Sweep(folder, now)
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Error("a tree unused past the time a cache is kept was kept")
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Errorf("a fresh tree was swept: %v", err)
	}

	if err := os.WriteFile(stale, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(stale, old, old); err != nil {
		t.Fatal(err)
	}
	Sweep(folder, now.Add(SweptEvery()/2))
	if _, err := os.Stat(stale); err != nil {
		t.Error("a folder swept within a sweep was walked again")
	}
	Sweep(folder, now.Add(SweptEvery()+time.Minute))
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Error("the next sweep kept a stale tree")
	}
}

func TestAFolderNotTouchedForTheTimeACacheIsKeptIsForgottenAndATouchedOneKept(t *testing.T) {
	parent := t.TempDir()
	now := time.Now()
	idle, used := filepath.Join(parent, "idle"), filepath.Join(parent, "used")

	for _, folder := range []string{idle, used} {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	old := now.Add(-KeptFor() - time.Hour)
	if err := os.Chtimes(idle, old, old); err != nil {
		t.Fatal(err)
	}

	if err := os.Chtimes(used, old, old); err != nil {
		t.Fatal(err)
	}

	if err := os.Chtimes(used, now, now); err != nil {
		t.Fatal(err)
	}

	ForgetUnused(parent, now)

	if _, err := os.Stat(idle); !os.IsNotExist(err) {
		t.Error("a folder untouched past the time a cache is kept was kept")
	}

	if _, err := os.Stat(used); err != nil {
		t.Errorf("a folder touched just now was forgotten: %v", err)
	}
}

func TestASweepAndAForgettingKeepAsLongAsTheProjectChose(t *testing.T) {
	t.Setenv(Variable, "2")

	folder, parent := t.TempDir(), t.TempDir()
	now := time.Now()
	stale, fresh := filepath.Join(folder, "stale.tree"), filepath.Join(folder, "fresh.tree")
	idle, used := filepath.Join(parent, "idle"), filepath.Join(parent, "used")

	for _, tree := range []string{stale, fresh} {
		if err := os.WriteFile(tree, []byte("{}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	for _, each := range []string{idle, used} {
		if err := os.MkdirAll(each, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	threeHours, oneHour := now.Add(-3*time.Hour), now.Add(-time.Hour)
	for path, at := range map[string]time.Time{stale: threeHours, fresh: oneHour, idle: threeHours, used: oneHour} {
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}

	Sweep(folder, now)
	ForgetUnused(parent, now)

	for path, kept := range map[string]bool{stale: false, fresh: true, idle: false, used: true} {
		if _, err := os.Stat(path); (err == nil) != kept {
			t.Errorf("with two hours chosen, %s kept is %v, want %v", filepath.Base(path), err == nil, kept)
		}
	}
}

// A folder in use is marked used, and the folders beside it that no run used for the time the cache keeps are let go
// of, at most once a sweep: the bridge unpacked for an older release, an older release's binary.
func TestUsingAFolderLetsGoOfTheUnusedFoldersBesideIt(t *testing.T) {
	parent := t.TempDir()
	used, old, recent := filepath.Join(parent, "v2"), filepath.Join(parent, "v1"), filepath.Join(parent, "v1b")
	for _, folder := range []string{used, old, recent} {
		if err := os.Mkdir(folder, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	long := time.Now().Add(-KeptFor() - time.Hour)
	for _, folder := range []string{used, old} {
		if err := os.Chtimes(folder, long, long); err != nil {
			t.Fatal(err)
		}
	}

	Used(used)

	if _, err := os.Stat(old); err == nil {
		t.Error("a folder no run used for the time the cache keeps is still there")
	}
	for _, kept := range []string{used, recent} {
		if _, err := os.Stat(kept); err != nil {
			t.Errorf("%s was let go of, though in use or used lately", filepath.Base(kept))
		}
	}
}

func TestAnUnusedProjectLosesItsTreesFirstAndItsAnswersAMonthLater(t *testing.T) {
	parent := t.TempDir()
	used, idle, gone := filepath.Join(parent, "used"), filepath.Join(parent, "idle"), filepath.Join(parent, "gone")
	for folder, unused := range map[string]time.Duration{used: 0, idle: KeptFor() + time.Hour, gone: AnswersKeptFor() + time.Hour} {
		if err := os.MkdirAll(filepath.Join(folder, Lines), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(folder, "answers.json"), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-unused)
		if err := os.Chtimes(folder, at, at); err != nil {
			t.Fatal(err)
		}
	}

	UsedProject(used)

	for path, kept := range map[string]bool{
		filepath.Join(used, Lines): true, filepath.Join(idle, Lines): false, filepath.Join(idle, "answers.json"): true, gone: false,
	} {
		if _, err := os.Stat(path); (err == nil) != kept {
			t.Errorf("%s is kept: %v, want %v", path, err == nil, kept)
		}
	}
}
