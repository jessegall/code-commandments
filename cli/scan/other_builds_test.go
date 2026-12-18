package scan

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jessegall/code-commandments/cache"
	"github.com/jessegall/code-commandments/cli/workspace"
	"github.com/jessegall/code-commandments/walk"
)

// The lines of a bridge's build are kept in a folder of their own. Every worktree of a project shares that folder, and
// two worktrees may run different builds at once, so a new build keeps the lines of the build before while a run still
// uses them; a build no run used for the hours the cache keeps is forgotten.
func TestEveryBuildOfABridgeKeepsItsLinesUntilNoRunUsesThem(t *testing.T) {
	project := repository(t)
	journalDriven(t, project)
	kind := filepath.Join(workspace.SharedFolder(project), "lines", "mypy")

	first := Bridge{Kind: "mypy", Identity: func() string { return "the first build" }}
	kept := linesKeptFor(first, []string{project})
	if !walk.IsFolder(kept.folder) {
		t.Fatalf("the first build keeps no folder of its own: %q", kept.folder)
	}
	written(t, kept.folder, "a-line-of-the-first-build.line", "{}")

	second := linesKeptFor(Bridge{Kind: "mypy", Identity: func() string { return "the second build" }}, []string{project})
	if second.folder == kept.folder || !walk.IsFolder(second.folder) {
		t.Fatalf("the second build has no folder of its own beside the first build's at %s: %s", kept.folder, second.folder)
	}
	if !walk.IsFile(filepath.Join(kept.folder, "a-line-of-the-first-build.line")) {
		t.Errorf("the second build deleted the lines of the first, which a run in another worktree may still use")
	}

	if again := linesKeptFor(first, []string{project}); again.folder != kept.folder || !walk.IsFile(filepath.Join(kept.folder, "a-line-of-the-first-build.line")) {
		t.Errorf("the first build's next run lost its own lines")
	}

	long := time.Now().Add(-cache.KeptFor() - time.Hour)
	if err := os.Chtimes(kept.folder, long, long); err != nil {
		t.Fatal(err)
	}
	cache.ForgetUnused(kind, time.Now())
	if walk.IsFolder(kept.folder) {
		t.Errorf("the first build's lines, which no run used for the hours the cache keeps, are still kept")
	}
	if !walk.IsFolder(second.folder) {
		t.Errorf("forgetting an unused build also forgot the build a run just used")
	}
}

// A folder an older release moved aside, when a new build still replaced every other, is deleted.
func TestTheFoldersAnOlderReleaseMovedAsideAreDeleted(t *testing.T) {
	kind := filepath.Join(t.TempDir(), "lines", "mypy")
	written(t, kind+otherBuilds+"1", "a-line.line", "{}")

	removeOtherBuilds(kind)
	if aside, _ := filepath.Glob(kind + otherBuilds + "*"); len(aside) != 0 {
		t.Errorf("the folders moved aside were not deleted: %v", aside)
	}
}
