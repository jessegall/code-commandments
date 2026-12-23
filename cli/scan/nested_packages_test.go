package scan

import (
	"os"
	"testing"

	"github.com/jessegall/code-commandments/cache"
	"github.com/jessegall/code-commandments/engine"
	"github.com/jessegall/code-commandments/engine/php"
)

// A read the bridge writes names every file it read as a root, and one served whole from the cache names the folder the
// run judges; a project in a folder below that one holds the packages of its own composer.lock either way, so a rule
// asked again over kept trees finds the effects of their calls as it did over the trees the bridge wrote.
func TestAProjectBelowTheJudgedFolderHoldsItsPackagesWhenItsTreesComeFromTheCache(t *testing.T) {
	if _, err := php.Here().Command(); err != nil {
		t.Skipf("no PHP bridge here: %v", err)
	}
	project := repository(t)
	journalDriven(t, project)
	written(t, project, "src/backend/composer.lock", `{"packages": [{"name": "laravel/framework", "version": "v10.48.2"}]}`)
	written(t, project, "src/backend/app/Report.php", "<?php\n\nnamespace App;\n\nfinal class Report {}\n")

	held := cache.KeptIn()
	cache.KeepIn(t.TempDir())
	t.Cleanup(func() { cache.KeepIn(held) })

	asked, wrote := askedOf(t, PHPBridge, project, "src/backend/app/Report.php")
	if len(asked) != 1 {
		t.Fatalf("the first read asked the bridge for %v, not the one file", asked)
	}
	fromBridge, _ := engine.New(os.ReadFile, wrote).PackageVersion(engine.Composer, "laravel/framework")

	asked, kept := askedOf(t, PHPBridge, project, "src/backend/app/Report.php")
	if len(asked) != 0 {
		t.Fatalf("the second read asked the bridge for %v, where the cache serves the file", asked)
	}
	served, read := engine.New(os.ReadFile, kept).PackageVersion(engine.Composer, "laravel/framework")
	if fromBridge != "10.48.2" || served != fromBridge || !read {
		t.Errorf("the bridge's read holds laravel/framework %q, and the read from the cache %q (a lock file read: %v)", fromBridge, served, read)
	}
}
