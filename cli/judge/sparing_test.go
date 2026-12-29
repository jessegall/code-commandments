package judge

import (
	"io"
	"path/filepath"
	"reflect"
	"runtime/debug"
	"slices"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/scan"
	"github.com/jessegall/code-commandments/cli/source"
	"github.com/jessegall/code-commandments/engine"
	"github.com/jessegall/code-commandments/rule"
)

// TestLettingGoOfTheAnalysesChangesNoFinding judges a project with no room at all, so every rule works out everything it
// needs from the start, and holds that to what the rules find when everything stays.
func TestLettingGoOfTheAnalysesChangesNoFinding(t *testing.T) {
	root, _ := sourceProject(t, map[string]string{
		"app/Sinful.php": sinfulPHP,
		"app/Other.php":  strings.ReplaceAll(sinfulPHP, "Sinful", "Other"),
		"app/Clean.php":  cleanPHP,
	})
	codebase, err := scan.Walk([]string{filepath.Join(root, "app")}, source.Under(root, nil)).Load()
	if err != nil {
		t.Fatal(err)
	}
	var tasks []Task
	for _, detector := range rule.All() {
		tasks = append(tasks, Task{detector, codebase})
	}
	judgement := sparing(tasks, 0, cli.NewProgress(io.Discard), io.Discard)
	if len(judgement.Skipped) > 0 {
		t.Errorf("rules broke: %v", judgement.Skipped)
	}

	var kept []engine.Finding
	for _, task := range tasks {
		kept = append(kept, findings(task.Detector, engine.ProjectMatches(task.Detector.Find(codebase)))...)
	}
	kept = Twinned(kept)
	slices.SortFunc(kept, compare)
	slices.SortFunc(judgement.Findings, compare)
	if len(kept) == 0 || !reflect.DeepEqual(kept, judgement.Findings) {
		t.Errorf("keeping everything gives %d findings, letting go %d:\n%v\n%v", len(kept), len(judgement.Findings), kept, judgement.Findings)
	}
}

func TestGoCleansUpLessOnlyWhereNothingLimitsTheMemoryAndNooneSaidOtherwise(t *testing.T) {
	before := debug.SetGCPercent(100)
	t.Cleanup(func() { debug.SetGCPercent(before) })
	for _, each := range []struct {
		limited bool
		said    string
		want    int
	}{{false, "", roomyPercent}, {true, "", 100}, {false, "50", 100}} {
		t.Setenv("GOGC", each.said)
		tidyLess(each.limited)
		if got := debug.SetGCPercent(100); got != each.want {
			t.Errorf("limited %v, GOGC %q: %d percent, not %d", each.limited, each.said, got, each.want)
		}
	}
}
