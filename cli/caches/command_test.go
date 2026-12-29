package caches

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/cache"
	"github.com/jessegall/code-commandments/cli"
)

func TestTheCacheOfEveryProjectIsShownAndClearedWithoutTouchingWhatStandsBesideIt(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	shared := t.TempDir()
	cache.Register(shared, "/work/shop")
	line := filepath.Join(shared, cache.Lines, "php", "a.line")
	session := filepath.Join(shared, "sessions", "one.md")
	for path, size := range map[string]int{line: 3 << 20, session: 10} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var out bytes.Buffer
	console := cli.Console{Out: &out, Err: &out}
	show(console)
	if said := out.String(); !strings.Contains(said, "3.0 MB  /work/shop") {
		t.Errorf("the project's cache is not shown with its size: %s", said)
	}

	if _, err := clear(t.TempDir(), false, console); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(line); err != nil {
		t.Error("clearing one project cleared another's cache")
	}
	if _, err := clear(shared, false, console); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(line); err == nil {
		t.Error("the project's cache still stands after it was cleared")
	}
	if _, err := os.Stat(session); err != nil {
		t.Error("clearing the cache removed what is no cache")
	}
}
