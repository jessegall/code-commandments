package rule_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jessegall/code-commandments/cache"
	"github.com/jessegall/code-commandments/contract/samples"
	"github.com/jessegall/code-commandments/engine"
	"github.com/jessegall/code-commandments/rule"
)

const savedDetector = "php\x00SomeRule\x00definition"

func aTreeHolding(t *testing.T, content string) (*engine.Codebase, string) {
	t.Helper()

	stream, err := samples.Pinned("../engine/testdata/remembered_php.jsonl")
	if err != nil {
		t.Fatal(err)
	}

	var path string
	codebase := engine.New(func(asked string) ([]byte, error) {
		if asked == path {
			return []byte(content + strings.Repeat(" ", 1<<20)), nil
		}

		return []byte(strings.Repeat(" ", 1<<20)), nil
	}, stream)

	path = codebase.WhereFunction().Get()[0].File()

	return codebase.Reporting(path), path
}

// countedDetector answers with one finding per file and counts the files it was asked about.
type countedDetector struct {
	asked int
}

func (d *countedDetector) find(codebase *engine.Codebase) []engine.Match {
	var roots []engine.Match
	for _, match := range codebase.WhereFunction().Get() {
		if !slices.ContainsFunc(roots, func(root engine.Match) bool { return root.File() == match.File() }) {
			roots = append(roots, match.Root())
		}
	}

	d.asked += len(roots)

	return roots
}

// fileUnderTest is a memory file in a temporary folder, its clock and the warnings it gave.
type fileUnderTest struct {
	now      time.Time
	path     string
	warnings []string
}

func aFileUnderTest(t *testing.T) *fileUnderTest {
	return &fileUnderTest{now: time.Now(), path: filepath.Join(t.TempDir(), "memories")}
}

func (f *fileUnderTest) clock() time.Time {
	return f.now
}

func (f *fileUnderTest) warn(lines ...string) {
	f.warnings = append(f.warnings, lines...)
}

func (f *fileUnderTest) of(build string) rule.MemoryFile {
	return rule.MemoryFile{Memories: rule.NewMemories(f.clock), Path: f.path, Build: build, Warn: f.warn}
}

func (f *fileUnderTest) judgedAndSaved(t *testing.T, detector *countedDetector, content string) rule.MemoryFile {
	t.Helper()

	file := f.of("one")
	tree, _ := aTreeHolding(t, content)
	file.Memories.Of(savedDetector).Find(tree, detector.find)
	file.Save()

	return file
}

func TestALoadedFileAnswersAKnownFileWithoutTheDetector(t *testing.T) {
	under := aFileUnderTest(t)
	detector := &countedDetector{}

	under.judgedAndSaved(t, detector, "known")

	loaded := under.of("one")
	loaded.Load()

	tree, path := aTreeHolding(t, "known")
	again := loaded.Memories.Of(savedDetector).Find(tree, detector.find)

	if detector.asked != 1 {
		t.Errorf("the detector was asked %d times, and the file knew it", detector.asked)
	}

	if len(again) != 1 || again[0].File() != path {
		t.Errorf("the loaded finding is %v", again)
	}

	if len(under.warnings) != 0 {
		t.Errorf("a good file warned: %v", under.warnings)
	}
}

func TestAHitRenewsTheEntryInTheFile(t *testing.T) {
	under := aFileUnderTest(t)
	detector := &countedDetector{}

	under.judgedAndSaved(t, detector, "renewed")
	under.now = under.now.Add(cache.AnswersKeptFor() - time.Hour)

	hit := under.of("one")
	hit.Load()

	tree, _ := aTreeHolding(t, "renewed")
	hit.Memories.Of(savedDetector).Find(tree, detector.find)
	hit.Save()

	under.now = under.now.Add(cache.AnswersKeptFor() - time.Hour)

	loaded := under.of("one")
	loaded.Load()

	tree, _ = aTreeHolding(t, "renewed")
	loaded.Memories.Of(savedDetector).Find(tree, detector.find)

	if detector.asked != 1 {
		t.Errorf("the detector was asked %d times, and the hit renewed the entry", detector.asked)
	}
}

func TestAnEntryUnusedTooLongIsGoneFromTheFile(t *testing.T) {
	under := aFileUnderTest(t)
	detector := &countedDetector{}

	under.judgedAndSaved(t, detector, "expired")
	under.now = under.now.Add(cache.AnswersKeptFor() + time.Minute)

	loaded := under.of("one")
	loaded.Load()
	loaded.Save()

	raw, err := os.ReadFile(under.path)
	if err != nil {
		t.Fatal(err)
	}

	again := under.of("one")
	again.Load()

	if verdicts := again.Memories.Kept().Own; len(verdicts) != 0 {
		t.Errorf("the expired entry is still in the file of %d bytes: %v", len(raw), verdicts)
	}

	tree, _ := aTreeHolding(t, "expired")
	again.Memories.Of(savedDetector).Find(tree, detector.find)

	if detector.asked != 2 {
		t.Errorf("the detector was asked %d times, and the entry had expired", detector.asked)
	}
}

func TestAFileFromAnotherBuildIsIgnored(t *testing.T) {
	under := aFileUnderTest(t)
	detector := &countedDetector{}

	under.judgedAndSaved(t, detector, "built")

	loaded := under.of("two")
	loaded.Load()

	tree, _ := aTreeHolding(t, "built")
	loaded.Memories.Of(savedDetector).Find(tree, detector.find)

	if detector.asked != 2 {
		t.Errorf("the detector was asked %d times, and another build wrote the file", detector.asked)
	}

	if len(under.warnings) != 0 {
		t.Errorf("another build's file is no fault: %v", under.warnings)
	}
}

func TestACorruptFileStartsEmptyWithAWarning(t *testing.T) {
	under := aFileUnderTest(t)

	if err := os.WriteFile(under.path, []byte("not a memory file"), 0o644); err != nil {
		t.Fatal(err)
	}

	loaded := under.of("one")
	loaded.Load()

	if len(under.warnings) != 1 {
		t.Errorf("a corrupt file gave the warnings %v", under.warnings)
	}

	detector := &countedDetector{}
	tree, _ := aTreeHolding(t, "fresh")
	loaded.Memories.Of(savedDetector).Find(tree, detector.find)

	if detector.asked != 1 {
		t.Errorf("the detector was asked %d times, and it should have started empty", detector.asked)
	}
}

func TestAMissingFileStartsEmptyWithoutAWarning(t *testing.T) {
	under := aFileUnderTest(t)

	under.of("one").Load()

	if len(under.warnings) != 0 {
		t.Errorf("a first start warned: %v", under.warnings)
	}
}

func TestNothingChangedWritesNothing(t *testing.T) {
	under := aFileUnderTest(t)

	file := under.judgedAndSaved(t, &countedDetector{}, "still")

	if err := os.Remove(under.path); err != nil {
		t.Fatal(err)
	}

	file.Save()

	if _, err := os.Stat(under.path); !os.IsNotExist(err) {
		t.Errorf("a save with nothing changed wrote the file: %v", err)
	}
}

func TestTwoRunsSavingOneAfterTheOtherBothKeepWhatTheyLearned(t *testing.T) {
	under := aFileUnderTest(t)
	other := "go\x00OtherRule"

	first, second := under.of("one"), under.of("one")
	first.Load()
	second.Load()

	firstTree, _ := aTreeHolding(t, "first")
	first.Memories.Of(savedDetector).Find(firstTree, (&countedDetector{}).find)

	secondTree, _ := aTreeHolding(t, "second")
	second.Memories.Of(other).Find(secondTree, (&countedDetector{}).find)
	second.Memories.Of(savedDetector).Find(secondTree, (&countedDetector{}).find)

	first.Save()
	second.Save()

	loaded := under.of("one")
	loaded.Load()

	for _, each := range []struct {
		identity, content string
	}{{savedDetector, "first"}, {savedDetector, "second"}, {other, "second"}} {
		detector := &countedDetector{}
		tree, _ := aTreeHolding(t, each.content)
		loaded.Memories.Of(each.identity).Find(tree, detector.find)

		if detector.asked != 0 {
			t.Errorf("%q on %q was asked again: one run's save lost what the other learned", each.identity, each.content)
		}
	}
}

func TestTwoRunsSavingAtOnceNeverLeaveAHalfFile(t *testing.T) {
	under := aFileUnderTest(t)

	saved := make(chan struct{})
	for _, content := range []string{"one", "two", "three", "four"} {
		file := under.of("one")
		tree, _ := aTreeHolding(t, content)
		file.Memories.Of(savedDetector).Find(tree, (&countedDetector{}).find)

		go func() {
			file.Save()
			saved <- struct{}{}
		}()
	}

	for range 4 {
		<-saved
	}

	loaded := under.of("one")
	loaded.Load()

	if len(under.warnings) != 0 {
		t.Fatalf("saves at once left a file that cannot be read: %v", under.warnings)
	}

	if own := loaded.Memories.Kept().Own; len(own) != 4 {
		t.Errorf("four runs saved at once and the file holds %d of their files", len(own))
	}
}

func TestTheFileHoldsNoPath(t *testing.T) {
	under := aFileUnderTest(t)

	under.judgedAndSaved(t, &countedDetector{}, "pathless")

	_, path := aTreeHolding(t, "pathless")

	raw, err := os.ReadFile(under.path)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(raw), path) {
		t.Errorf("the file names the path %s", path)
	}
}

func TestAnAnswerOutlivesTheHoursAProjectKeepsItsTrees(t *testing.T) {
	t.Setenv(cache.Variable, "1")

	under := aFileUnderTest(t)
	detector := &countedDetector{}

	under.judgedAndSaved(t, detector, "chosen")
	askedAfter := func(unused time.Duration) int {
		under.now = under.now.Add(unused)
		loaded := under.of("one")
		loaded.Load()
		tree, _ := aTreeHolding(t, "chosen")
		loaded.Memories.Of(savedDetector).Find(tree, detector.find)

		return detector.asked
	}

	if asked := askedAfter(15 * time.Hour); asked != 1 {
		t.Errorf("the detector was asked %d times: a night dropped the answer of a project that keeps its trees an hour", asked)
	}
	if asked := askedAfter(31 * 24 * time.Hour); asked != 2 {
		t.Errorf("the detector was asked %d times: an answer unused for a month still stands", asked)
	}
}
