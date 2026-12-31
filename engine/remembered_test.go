package engine_test

import (
	"crypto/sha256"
	"encoding/binary"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jessegall/code-commandments/cache"
	"github.com/jessegall/code-commandments/contract"
	"github.com/jessegall/code-commandments/contract/samples"
	"github.com/jessegall/code-commandments/engine"
)

func treeHolding(t *testing.T, contents ...string) (*engine.Codebase, []string) {
	t.Helper()

	return treeReading(t, nil, contents...)
}

// treeReading is a tree of the given contents whose bridge names what each file read: reads maps a file's place to the
// places of the files it read. With no reads the bridge names none.
func treeReading(t *testing.T, reads map[int][]int, contents ...string) (*engine.Codebase, []string) {
	t.Helper()

	stream, err := samples.Pinned("testdata/remembered_php.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	stream.Header.Bridge.Reads = reads != nil

	holds := map[string]string{}
	codebase := engine.New(func(path string) ([]byte, error) {
		return []byte(holds[path] + strings.Repeat(" ", 1<<20)), nil
	}, stream)

	var paths []string
	for _, match := range codebase.WhereFunction().Get() {
		if len(paths) >= len(contents) || slices.Contains(paths, match.File()) {
			continue
		}

		holds[match.File()] = contents[len(paths)]
		paths = append(paths, match.File())
	}
	for _, file := range stream.Files {
		file.Reads = []string{}
	}
	for reader, read := range reads {
		for _, place := range read {
			fileAt(stream, paths[reader]).Reads = append(fileAt(stream, paths[reader]).Reads, paths[place])
		}
	}

	return codebase.Reporting(paths...), paths
}

func fileAt(stream *contract.Stream, path string) *contract.File {
	for _, file := range stream.Files {
		if file.Path == path {
			return file
		}
	}

	return nil
}

// asking is a detector's whole verdict, counting the files it was really asked about.
type asking struct {
	asked int
	finds bool
}

func (a *asking) find(codebase *engine.Codebase) []engine.Match {
	var roots []engine.Match
	for _, match := range codebase.WhereFunction().Get() {
		if !slices.ContainsFunc(roots, func(root engine.Match) bool { return root.File() == match.File() }) {
			roots = append(roots, match.Root())
		}
	}

	a.asked += len(roots)
	if !a.finds {
		return nil
	}

	return roots
}

func TestAFileWithFindingsIsAnsweredFromMemory(t *testing.T) {
	memory := engine.Remembering(time.Now)
	detector := &asking{finds: true}

	tree, paths := treeHolding(t, "same")
	first := memory.Find(tree, detector.find)

	tree, _ = treeHolding(t, "same")
	again := memory.Find(tree, detector.find)

	if detector.asked != 1 {
		t.Errorf("the detector was asked %d times, and it knew the file the second time", detector.asked)
	}

	if len(first) != 1 || len(again) != 1 || again[0].File() != paths[0] {
		t.Errorf("the remembered finding is %v, from %v", again, first)
	}
}

func TestACleanFileIsAnsweredFromMemory(t *testing.T) {
	memory := engine.Remembering(time.Now)
	detector := &asking{}

	tree, _ := treeHolding(t, "clean")
	memory.Find(tree, detector.find)

	tree, _ = treeHolding(t, "clean")
	if again := memory.Find(tree, detector.find); len(again) != 0 || detector.asked != 1 {
		t.Errorf("a clean file answered %v after %d askings", again, detector.asked)
	}
}

func TestChangedContentsAreJudgedAgain(t *testing.T) {
	memory := engine.Remembering(time.Now)
	detector := &asking{}

	for _, text := range []string{"before", "after"} {
		tree, _ := treeHolding(t, text)
		memory.Find(tree, detector.find)
	}

	if detector.asked != 2 {
		t.Errorf("the detector was asked %d times about two different contents", detector.asked)
	}
}

func TestContentsReturningToAnEarlierStateAreKnown(t *testing.T) {
	memory := engine.Remembering(time.Now)
	detector := &asking{}

	for _, text := range []string{"one", "two", "one"} {
		tree, _ := treeHolding(t, text)
		memory.Find(tree, detector.find)
	}

	if detector.asked != 2 {
		t.Errorf("the detector was asked %d times over two different contents", detector.asked)
	}
}

func TestTheSameContentsAtAnotherPathAreTheSameFile(t *testing.T) {
	memory := engine.Remembering(time.Now)
	detector := &asking{finds: true}

	tree, paths := treeHolding(t, "shared", "shared")
	found := memory.Find(tree.Reporting(paths[0]), detector.find)
	again := memory.Find(tree.Reporting(paths[1]), detector.find)

	if detector.asked != 1 {
		t.Errorf("the detector was asked %d times about the same contents", detector.asked)
	}

	if len(found) != 1 || len(again) != 1 || again[0].File() != paths[1] {
		t.Errorf("the finding should stand in the file that was asked about, and is %v", again)
	}
}

func TestTwoFilesOfTheSameContentsInOneJudgingAreAskedOnce(t *testing.T) {
	memory := engine.Remembering(time.Now)
	detector := &asking{finds: true}

	tree, paths := treeHolding(t, "twin", "twin")
	found := memory.Find(tree, detector.find)

	if detector.asked != 1 {
		t.Errorf("the detector was asked %d times about one file's contents", detector.asked)
	}

	files := []string{found[0].File(), found[1].File()}
	slices.Sort(files)
	slices.Sort(paths)

	if len(found) != 2 || !slices.Equal(files, paths) {
		t.Errorf("each twin should be answered under its own path, and the answers are %v", found)
	}
}

func TestAFingerprintIsForgottenOnceUnusedForTheTimeACacheIsKept(t *testing.T) {
	now := time.Now()
	memory := engine.Remembering(func() time.Time { return now })
	detector := &asking{}

	judge := func() {
		tree, _ := treeHolding(t, "kept")
		memory.Find(tree, detector.find)
	}

	judge()
	now = now.Add(cache.AnswersKeptFor() - time.Minute)
	judge()

	if detector.asked != 1 {
		t.Fatalf("the detector was asked %d times inside the hours a cache is kept", detector.asked)
	}

	now = now.Add(cache.AnswersKeptFor() + time.Minute)
	judge()

	if detector.asked != 2 {
		t.Errorf("the detector was asked %d times, and the fingerprint had expired", detector.asked)
	}
}

func TestAFileIsCountedOnceJudgedAndThenOnceRemembered(t *testing.T) {
	memory := engine.Remembering(time.Now)
	detector := &asking{}
	before := engine.Counted()

	tree, _ := treeHolding(t, "kept")
	memory.Find(tree, detector.find)
	tree, _ = treeHolding(t, "kept")
	memory.Find(tree, detector.find)

	if did := engine.Since(before); did.Judged != 1 || did.Remembered != 1 {
		t.Errorf("one file judged and then known counted %d judged and %d remembered", did.Judged, did.Remembered)
	}

	tree, _ = treeHolding(t, "changed")
	memory.Find(tree, detector.find)

	if did := engine.Since(before); did.Judged != 2 || did.Remembered != 1 {
		t.Errorf("a changed file left %d judged and %d remembered", did.Judged, did.Remembered)
	}
}

func TestARestoredFindingWhoseNodeIsGoneIsJudgedAgain(t *testing.T) {
	memory := engine.Remembering(time.Now)
	detector := &asking{finds: true}

	tree, _ := treeHolding(t, "kept")
	memory.Find(tree, detector.find)

	verdicts := memory.Verdicts()
	verdicts[0].Found = map[int][]int{0: {1 << 30}}
	restored := engine.RememberingFrom(time.Now, verdicts)

	tree, paths := treeHolding(t, "kept")
	again := restored.Find(tree, detector.find)

	if detector.asked != 2 {
		t.Errorf("the detector was asked %d times, and the remembered node is not in the tree", detector.asked)
	}

	if len(again) != 1 || again[0].File() != paths[0] {
		t.Errorf("the finding after judging again is %v", again)
	}
}

func TestARestoredMemoryAnswersAKnownFileWithoutTheDetector(t *testing.T) {
	memory := engine.Remembering(time.Now)
	detector := &asking{finds: true}

	tree, paths := treeHolding(t, "kept")
	memory.Find(tree, detector.find)

	restored := engine.RememberingFrom(time.Now, memory.Verdicts())

	tree, _ = treeHolding(t, "kept")
	again := restored.Find(tree, detector.find)

	if detector.asked != 1 {
		t.Errorf("the detector was asked %d times, and the restored memory knew the file", detector.asked)
	}

	if len(again) != 1 || again[0].File() != paths[0] {
		t.Errorf("the restored finding is %v", again)
	}
}

func TestAFingerprintIsTheSameInEveryProcess(t *testing.T) {
	memory := engine.Remembering(time.Now)

	tree, _ := treeHolding(t, "stable")
	memory.Find(tree, (&asking{}).find)

	sum := sha256.Sum256([]byte("stable" + strings.Repeat(" ", 1<<20)))
	want := binary.LittleEndian.Uint64(sum[:8])

	if verdicts := memory.Verdicts(); len(verdicts) != 1 || verdicts[0].Fingerprint != want {
		t.Errorf("the fingerprint is %v and contents alone make %d", verdicts, want)
	}
}

func TestAHitRenewsAnEntry(t *testing.T) {
	now := time.Now()
	memory := engine.Remembering(func() time.Time { return now })
	detector := &asking{}

	judge := func() {
		tree, _ := treeHolding(t, "used")
		memory.Find(tree, detector.find)
	}

	judge()
	now = now.Add(cache.AnswersKeptFor() * 2 / 3)
	judge()
	now = now.Add(cache.AnswersKeptFor() * 2 / 3)
	judge()

	if detector.asked != 1 {
		t.Errorf("the detector was asked %d times, and each hit renewed the entry", detector.asked)
	}

	if verdicts := memory.Verdicts(); len(verdicts) != 1 || verdicts[0].Used != now.UnixNano() {
		t.Errorf("the verdict after the hit is %v, used at %d", verdicts, now.UnixNano())
	}
}

func TestAJudgingAndAHitLongAfterMarkTheMemoryChangedAndAHitSoonAfterDoesNot(t *testing.T) {
	now := time.Now()
	memory := engine.Remembering(func() time.Time { return now })
	detector := &asking{}

	if memory.Changed() {
		t.Error("a memory that was never used has nothing to save")
	}

	tree, _ := treeHolding(t, "changing")
	memory.Find(tree, detector.find)

	if !memory.Changed() {
		t.Error("a judging is something to save")
	}

	memory.Verdicts()

	if memory.Changed() {
		t.Error("what was just taken for saving has not changed since")
	}

	tree, _ = treeHolding(t, "changing")
	memory.Find(tree, detector.find)

	if memory.Changed() {
		t.Error("a hit moments after the judging renewed its entry, so a run that only remembers writes its memory again")
	}

	now = now.Add(cache.AnswersRenewedAfter + time.Minute)
	tree, _ = treeHolding(t, "changing")
	memory.Find(tree, detector.find)

	if !memory.Changed() {
		t.Error("a hit past a tenth of the time a cache is kept renews its entry, and that is something to save")
	}
}

func TestARestoredEntryPastTheTimeACacheIsKeptIsGone(t *testing.T) {
	now := time.Now()
	clock := func() time.Time { return now }
	memory := engine.Remembering(clock)
	detector := &asking{}

	tree, _ := treeHolding(t, "aged")
	memory.Find(tree, detector.find)

	saved := memory.Verdicts()
	now = now.Add(cache.AnswersKeptFor() + time.Minute)
	restored := engine.RememberingFrom(clock, saved)

	if !restored.Changed() {
		t.Error("an expired entry dropped on load has to leave the file too")
	}

	if verdicts := restored.Verdicts(); len(verdicts) != 0 {
		t.Errorf("the expired entry was restored: %v", verdicts)
	}

	tree, _ = treeHolding(t, "aged")
	restored.Find(tree, detector.find)

	if detector.asked != 2 {
		t.Errorf("the detector was asked %d times, and the entry had expired", detector.asked)
	}
}

func TestAnExpiredEntryLeavesTheVerdictsWithoutAHit(t *testing.T) {
	now := time.Now()
	memory := engine.Remembering(func() time.Time { return now })

	tree, _ := treeHolding(t, "unused")
	memory.Find(tree, (&asking{}).find)
	memory.Verdicts()

	now = now.Add(cache.AnswersKeptFor() + time.Minute)

	if !memory.Changed() {
		t.Error("an expired entry has to be deleted from the file, with no hit to prompt it")
	}

	if verdicts := memory.Verdicts(); len(verdicts) != 0 {
		t.Errorf("the expired entry is still kept: %v", verdicts)
	}
}

func TestOnlyTheFilesItDoesNotKnowAreAsked(t *testing.T) {
	memory := engine.Remembering(time.Now)
	detector := &asking{finds: true}

	tree, paths := treeHolding(t, "known", "new")
	memory.Find(tree.Reporting(paths[0]), detector.find)
	both := memory.Find(tree, detector.find)

	if detector.asked != 2 || len(both) != 2 {
		t.Errorf("asked %d times and found %d, over one known file and one new", detector.asked, len(both))
	}
}

func TestARuleReadingAcrossFilesIsAnsweredFromTheCombinedPrint(t *testing.T) {
	memory := engine.Remembering(time.Now)
	detector := &asking{finds: true}
	codebase, _ := treeHolding(t, "<?php one", "<?php two")

	first := memory.FindAcross(codebase, detector.find)
	asked := detector.asked

	if again := memory.FindAcross(codebase, detector.find); len(again) != len(first) {
		t.Errorf("the second answer has %d findings and the first %d", len(again), len(first))
	}

	if detector.asked != asked {
		t.Errorf("an unchanged tree asked the rule again: %d files after %d", detector.asked, asked)
	}
}

func TestARuleReadingAcrossFilesIsAskedAgainWhenAnyFileMoves(t *testing.T) {
	memory := engine.Remembering(time.Now)
	detector := &asking{}
	before, _ := treeHolding(t, "<?php one", "<?php two")
	after, _ := treeHolding(t, "<?php one", "<?php a different two")

	memory.FindAcross(before, detector.find)
	asked := detector.asked

	memory.FindAcross(after, detector.find)

	if detector.asked != asked*2 {
		t.Errorf("a tree with one file moved asked %d files after %d, and every file's answer may have moved", detector.asked, asked)
	}
}

// A rule reading across files keeps each file's answer under the contents of the file and of the files its bridge
// read, so a change re-asks the rule only for the changed file and the files that read it, in any checkout.
func TestARuleReadingAcrossFilesIsAskedAgainOnlyForTheChangedFileAndItsReaders(t *testing.T) {
	memory := engine.Remembering(time.Now)
	detector := &asking{}
	cartReadsPrices := map[int][]int{1: {0}}
	main, _ := treeReading(t, cartReadsPrices, "<?php prices", "<?php cart", "<?php orders")
	worktree, _ := treeReading(t, cartReadsPrices, "<?php prices", "<?php cart", "<?php orders")
	pricesChanged, _ := treeReading(t, cartReadsPrices, "<?php prices in cents", "<?php cart", "<?php orders")
	ordersChanged, _ := treeReading(t, cartReadsPrices, "<?php prices in cents", "<?php cart", "<?php orders by date")

	memory.FindAcross(main, detector.find)
	if detector.asked != 3 {
		t.Fatalf("the first run asked the rule about %d files, not all 3", detector.asked)
	}

	memory.FindAcross(worktree, detector.find)
	if detector.asked != 3 {
		t.Errorf("a worktree holding the same contents asked the rule about %d more files", detector.asked-3)
	}

	memory.FindAcross(pricesChanged, detector.find)
	if detector.asked != 5 {
		t.Errorf("a change to prices asked the rule about %d files, not prices and cart, which reads it", detector.asked-3)
	}

	memory.FindAcross(ordersChanged, detector.find)
	if detector.asked != 6 {
		t.Errorf("a change to orders, which nothing reads, asked the rule about %d files, not orders alone", detector.asked-5)
	}
}

// A rule that names what it looked up in the whole tree is asked again only for the files whose lookups give something
// else now, and each checkout finds the answer of its own tree again.
func TestARuleNamingItsLookupsIsAskedAgainOnlyWhenWhatTheyGiveChanges(t *testing.T) {
	memory := engine.Remembering(time.Now)
	detector := &asking{}
	tree, paths := treeReading(t, map[int][]int{}, "<?php prices", "<?php cart", "<?php orders")
	const pricesReferrers, cartReferrers = 1, 2
	find := func(codebase *engine.Codebase) ([]engine.Match, map[string][]uint64) {
		return detector.find(codebase), map[string][]uint64{paths[0]: {pricesReferrers}, paths[1]: {cartReferrers}}
	}
	judge := func(gives map[uint64]uint64) int {
		before := detector.asked
		memory.FindLookingUp(tree, find, func(lookup uint64) uint64 { return gives[lookup] })

		return detector.asked - before
	}
	main, worktree := map[uint64]uint64{pricesReferrers: 10, cartReferrers: 20}, map[uint64]uint64{pricesReferrers: 11, cartReferrers: 20}

	if asked := judge(main); asked != 3 {
		t.Fatalf("the first run asked the rule about %d files, not all 3", asked)
	}
	if asked := judge(worktree); asked != 1 {
		t.Errorf("another file referring to prices asked the rule about %d files, not prices alone", asked)
	}
	if asked := judge(main) + judge(worktree); asked != 0 {
		t.Errorf("two checkouts taking turns asked the rule about %d files again", asked)
	}
}

// A rule whose answer for a file can turn on any file, as a config key named by a string does, keeps each answer under
// the whole tree: a change to a file nothing read still asks it again about every file, and the same tree does not.
func TestARuleStandingOnTheWholeTreeIsAskedAgainForEveryFileWhenAnyFileChanges(t *testing.T) {
	memory := engine.Remembering(time.Now)
	detector := &asking{}
	cartReadsPrices := map[int][]int{1: {0}}
	main, _ := treeReading(t, cartReadsPrices, "<?php prices", "<?php cart", "<?php config")
	worktree, _ := treeReading(t, cartReadsPrices, "<?php prices", "<?php cart", "<?php config")
	configChanged, _ := treeReading(t, cartReadsPrices, "<?php prices", "<?php cart", "<?php config with a default")

	memory.FindOverTheTree(main, detector.find)
	memory.FindOverTheTree(worktree, detector.find)
	if detector.asked != 3 {
		t.Fatalf("the same tree twice asked the rule about %d files, not 3 once", detector.asked)
	}

	memory.FindOverTheTree(configChanged, detector.find)
	if detector.asked != 6 {
		t.Errorf("a change to a file nothing read asked the rule about %d files, not all 3", detector.asked-3)
	}
	if !memory.KnownCleanOverTheTree(configChanged) {
		t.Error("a tree whose every answer is clean and held is not known clean")
	}
}

// An edit makes a tree of its own, so what is kept for one is an entry for the tree and one for each file with a finding.
func TestAWholeTreeAnswerKeepsOneEntryForATreeWithoutFindings(t *testing.T) {
	memory := engine.Remembering(time.Now)
	detector := &asking{}
	part, _ := treeReading(t, map[int][]int{1: {0}}, "<?php prices", "<?php cart", "<?php config")
	tree := part.Reporting()

	memory.FindOverTheTree(tree, detector.find)
	if kept := len(memory.Verdicts()); kept != 1 {
		t.Errorf("a tree without findings keeps %d entries, not 1", kept)
	}

	all := func(codebase *engine.Codebase) []engine.Match { return codebase.WhereFunction().Get() }
	finding := engine.Remembering(time.Now)
	first := finding.FindOverTheTree(tree, all)
	again := finding.FindOverTheTree(tree, func(*engine.Codebase) []engine.Match {
		t.Error("the same tree was asked again")

		return nil
	})
	if len(first) == 0 || len(first) != len(again) {
		t.Errorf("the tree gave %d findings and from memory %d", len(first), len(again))
	}
	one := first[0].File()
	for _, match := range finding.FindOverTheTree(tree.Reporting(one), all) {
		if match.File() != one {
			t.Errorf("a judging of %s alone gave a finding in %s", one, match.File())
		}
	}
}

func TestTheSameTreeInAnotherCheckoutSharesTheCombinedPrint(t *testing.T) {
	memory := engine.Remembering(time.Now)
	detector := &asking{}
	here, _ := treeHolding(t, "<?php one", "<?php two")
	there, _ := treeHolding(t, "<?php one", "<?php two")

	memory.FindAcross(here, detector.find)
	asked := detector.asked

	memory.FindAcross(there, detector.find)

	if detector.asked != asked {
		t.Errorf("a tree of the same contents asked the rule again: %d files after %d", detector.asked, asked)
	}
}

func TestAMemoryAtItsBoundForgetsTheOldest(t *testing.T) {
	at := time.Unix(1000, 0)
	memory := engine.Remembering(func() time.Time { return at })
	memory.AtMost(1)
	detector := &asking{}
	codebase, paths := treeHolding(t, "<?php one", "<?php two")

	memory.Find(codebase.Reporting(paths[0]), detector.find)
	memory.Verdicts()
	at = at.Add(time.Minute)
	memory.Find(codebase.Reporting(paths[1]), detector.find)
	asked := detector.asked
	at = at.Add(time.Minute)

	memory.Find(codebase.Reporting(paths[0]), detector.find)

	if detector.asked != asked+1 {
		t.Errorf("the oldest file was not forgotten: asked %d after %d", detector.asked, asked)
	}
}

func TestAMemoryNeverForgetsWhatTheRunGoingOnAskedFor(t *testing.T) {
	at := time.Unix(1000, 0)
	memory := engine.Remembering(func() time.Time { return at })
	memory.AtMost(1)
	detector := &asking{}
	codebase, _ := treeHolding(t, "<?php one", "<?php two", "<?php three")

	memory.Find(codebase, detector.find)
	at = at.Add(time.Minute)
	memory.Find(codebase, detector.find)

	if detector.asked != 3 {
		t.Errorf("a run over more files than the memory holds asked %d answers for 3 files", detector.asked)
	}
}

func TestTwoRulesOfOneMemoryShareOneEntryPerFile(t *testing.T) {
	memory := engine.NewMemory(time.Now)
	finds, clean := &asking{finds: true}, &asking{}

	for range 2 {
		tree, _ := treeHolding(t, "shared by two rules")

		if found := memory.Rule(0).Find(tree, finds.find); len(found) != 1 {
			t.Errorf("the rule that finds answered %v", found)
		}

		if found := memory.Rule(70).Find(tree, clean.find); len(found) != 0 {
			t.Errorf("the clean rule answered with the other rule's finding: %v", found)
		}
	}

	if finds.asked != 1 || clean.asked != 1 {
		t.Errorf("each rule is asked once about the file, and they were asked %d and %d times", finds.asked, clean.asked)
	}

	if verdicts := memory.Verdicts(); len(verdicts) != 1 {
		t.Errorf("one file judged by two rules is one entry, and the memory holds %d", len(verdicts))
	}
}

func TestARuleIsAskedAboutAFileOnlyAnotherRuleJudged(t *testing.T) {
	memory := engine.NewMemory(time.Now)
	first, second := &asking{}, &asking{finds: true}

	tree, paths := treeHolding(t, "judged by one rule")
	memory.Rule(0).Find(tree, first.find)

	restored := engine.NewMemory(time.Now)
	restored.Restore(memory.Verdicts())

	tree, _ = treeHolding(t, "judged by one rule")
	found := restored.Rule(1).Find(tree, second.find)

	if second.asked != 1 || len(found) != 1 || found[0].File() != paths[0] {
		t.Errorf("a rule that never judged the file was asked %d times and answered %v", second.asked, found)
	}
}

func TestAFileReadByAnotherBridgeIsJudgedAgain(t *testing.T) {
	stream, err := samples.Pinned("testdata/remembered_php.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	asked := 0
	remembered := engine.Remembering(time.Now)
	judgedAsWrittenBy := func(bridge string) int {
		stream.WrittenBy = bridge
		codebase := engine.New(func(string) ([]byte, error) { return []byte(strings.Repeat(" ", 1<<20)), nil }, stream)
		remembered.Find(codebase, func(codebase *engine.Codebase) []engine.Match {
			asked++

			return nil
		})

		return asked
	}

	if again := judgedAsWrittenBy("one") - judgedAsWrittenBy("one"); again != 0 {
		t.Error("the same bridge gives the same tree, so its answers stand")
	}
	if judgedAsWrittenBy("two") != 2 {
		t.Errorf("the rule was asked %d times: another bridge can give another tree for the same contents", asked)
	}
}
