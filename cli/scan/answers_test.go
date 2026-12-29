package scan

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/jessegall/code-commandments/bridge/bridgetest"
	"github.com/jessegall/code-commandments/cache"
	"github.com/jessegall/code-commandments/cli/source"
	"github.com/jessegall/code-commandments/cli/workspace"
	"github.com/jessegall/code-commandments/engine"
)

// solutionIn is a checkout of the two-project test solution, App reading Core, with a cache of its own.
func solutionIn(t *testing.T) string {
	project := repository(t)
	journalDriven(t, project)
	if err := os.CopyFS(filepath.Join(project, "src"), os.DirFS("testdata/solution")); err != nil {
		t.Fatal(err)
	}
	inRepository(t, project, "add", "-A")
	inRepository(t, project, "commit", "-m", "the solution")
	bridgetest.Roslyn(t, project)

	held := cache.KeptIn()
	cache.KeepIn(t.TempDir())
	t.Cleanup(func() { cache.KeepIn(held) })

	return project
}

func unitsOf(t *testing.T, checkout, standsOn string) *Units {
	t.Helper()
	units, err := Walk([]string{filepath.Join(checkout, "src")}, source.Excluded{}).Only(source.CSharp).Units(Asked{StandsOn: standsOn,
		Complete: func(string, *engine.Codebase) error { return nil }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { units.Close() })

	return units
}

func answeredIn(t *testing.T, checkout, standsOn string) (projects []string) {
	t.Helper()
	units := unitsOf(t, checkout, standsOn)
	for at := range units.Count() {
		name := filepath.Base(units.Owner(at))
		var answer string
		if units.Answered(at, &answer) {
			projects = append(projects, name)
			if want := filepath.Join(checkout, name); answer != want {
				t.Errorf("%s was answered with %q, not with this checkout's own path %q", name, answer, want)
			}

			continue
		}
		units.Keep(at, filepath.Join(checkout, name))
	}
	slices.Sort(projects)

	return projects
}

// What judging a project gave is served again only while the rules, the project's files and what those files read all
// stand as they did, and every checkout shares it.
func TestAProjectIsAnsweredOnlyWhileItsRulesAndFilesStand(t *testing.T) {
	project := solutionIn(t)
	budget := wholeBudget
	wholeBudget = 0
	t.Cleanup(func() { wholeBudget = budget })
	worktree := filepath.Join(project, ".journal", "worktrees", "worker-1")
	inRepository(t, project, "worktree", "add", "-b", "a-worker", worktree)

	asks := func(when, checkout, standsOn string, want ...string) {
		t.Helper()
		if got := answeredIn(t, checkout, standsOn); !slices.Equal(got, want) {
			t.Errorf("%s: answered %v from before, not %v", when, got, want)
		}
	}
	asks("the first run", project, "rules")
	asks("a second run", project, "rules", "App", "Core")
	asks("a worktree with the same files", worktree, "rules", "App", "Core")
	asks("other rules or settings", project, "other rules")

	written(t, project, "src/App/Checkout.cs", "using Core;\n\nnamespace App;\n\npublic sealed class Checkout(Prices prices)\n{\n    public decimal Total(string sku) => prices.Of(sku) + 1;\n}\n")
	asks("an edit in App", project, "rules", "Core")
	asks("the run after that edit", project, "rules", "App", "Core")
	asks("the worktree, which has no edit", worktree, "rules", "App", "Core")

	written(t, project, "src/Core/Prices.cs", "namespace Core;\n\npublic sealed class Prices\n{\n    public decimal Of(string sku) => sku.Length + 1;\n}\n")
	asks("an edit inside a method of Core", project, "rules", "App")
	written(t, project, "src/Core/Prices.cs", "namespace Core;\n\npublic sealed class Prices\n{\n    public int Of(string sku) => sku.Length;\n}\n")
	asks("another return type in Core, which App reads", project, "rules")
	asks("no question of what rules are asked", project, "")
}

// The lines an answer stands on are not read while it is served, yet they are in use: without them, the first edit after
// the cache's lifetime would read the whole solution again.
func TestTheLinesAnAnswerStandsOnAreKeptWithIt(t *testing.T) {
	project := solutionIn(t)
	budget := wholeBudget
	wholeBudget = 0
	t.Cleanup(func() { wholeBudget = budget })
	answeredIn(t, project, "rules")

	lines, _ := filepath.Glob(filepath.Join(workspace.SharedFolder(project), cache.Lines, "*", "*", "*.line"))
	if len(lines) == 0 {
		t.Fatal("no line is kept")
	}
	old := time.Now().Add(-cache.KeptFor() / 2)
	for _, line := range lines {
		if err := os.Chtimes(line, old, old); err != nil {
			t.Fatal(err)
		}
	}
	answeredIn(t, project, "rules")
	for _, line := range lines {
		if info, err := os.Stat(line); err != nil || !info.ModTime().After(old.Add(time.Minute)) {
			t.Errorf("%s was not marked as used", filepath.Base(line))
		}
	}
}

// A solution judged as one codebase is answered as one, and an edit anywhere in it judges it again.
func TestASolutionJudgedWholeIsAnsweredWhole(t *testing.T) {
	project := solutionIn(t)
	var answer string

	units := unitsOf(t, project, "rules")
	if units.AnsweredWhole(&answer) {
		t.Fatal("the first run was answered from before")
	}
	units.KeepWhole("judged")
	if units = unitsOf(t, project, "rules"); !units.AnsweredWhole(&answer) || answer != "judged" || units.Count() != 2 {
		t.Errorf("a second run was answered %q over %d projects, not from before over 2", answer, units.Count())
	}
	written(t, project, "src/App/Receipt.cs", "namespace App;\n\npublic sealed class Receipt;\n")
	if unitsOf(t, project, "rules").AnsweredWhole(&answer) {
		t.Error("an edit in App was answered from before")
	}
}

// Projects answered on their own are cut after all once the solution fits whole, so a rule reading across projects
// reads every one of them.
func TestASolutionThatCameToFitIsReadWhole(t *testing.T) {
	project := solutionIn(t)
	budget := wholeBudget
	wholeBudget = 0
	t.Cleanup(func() { wholeBudget = budget })
	answeredIn(t, project, "rules")

	wholeBudget = budget
	whole, err := unitsOf(t, project, "rules").LoadWhole()
	if err != nil {
		t.Fatal(err)
	}
	if got := len(whole.Files()); got != 3 {
		t.Errorf("the solution read whole holds %d files, not 3", got)
	}
}
