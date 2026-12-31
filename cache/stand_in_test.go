package cache_test

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/jessegall/code-commandments/cache"
)

func blockedCache(t *testing.T) (ours, instead string) {
	t.Helper()
	blocked := filepath.Join(t.TempDir(), "a-file")
	if err := os.WriteFile(blocked, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	temporary := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", blocked)
	t.Setenv("TMPDIR", temporary)

	return filepath.Join(blocked, "code-commandments"), filepath.Join(temporary, "code-commandments-"+strconv.Itoa(os.Getuid()))
}

func TestACacheThatCannotBeWrittenIsKeptInAFolderOfOurOwn(t *testing.T) {
	_, instead := blockedCache(t)

	if folder, err := cache.Ours(); err != nil || folder != instead {
		t.Fatalf("the cache lies in %s, %v, not in %s", folder, err, instead)
	}
	if held, err := os.Stat(instead); err != nil || held.Mode().Perm() != 0o700 {
		t.Errorf("others may enter the folder that stands in: %v, %v", held, err)
	}
}

func TestAStandInSomeoneElseCouldFillIsRefused(t *testing.T) {
	ours, instead := blockedCache(t)
	if err := os.Symlink(t.TempDir(), instead); err != nil {
		t.Fatal(err)
	}

	if folder, _ := cache.Ours(); folder != ours {
		t.Errorf("the cache follows a link to %s", folder)
	}
}

func TestACacheThatCanBeWrittenStaysWhereItIs(t *testing.T) {
	user := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", user)

	if folder, err := cache.Ours(); err != nil || folder != filepath.Join(user, "code-commandments") {
		t.Errorf("the cache lies in %s, %v", folder, err)
	}
}
