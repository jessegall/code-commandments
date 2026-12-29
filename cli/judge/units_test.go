package judge

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/jessegall/code-commandments/bridge/bridgetest"
	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/scan"
	"github.com/jessegall/code-commandments/cli/source"
	"github.com/jessegall/code-commandments/rule"
)

func TestProjectsJudgedSideBySideGiveWhatOneAfterAnotherGives(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	for _, project := range []string{"Cart", "Orders", "Stock"} {
		for path, content := range map[string]string{
			project + ".csproj": "<Project Sdk=\"Microsoft.NET.Sdk\"><PropertyGroup><TargetFramework>net10.0</TargetFramework></PropertyGroup></Project>\n",
			"Limit.cs":          "namespace " + project + ";\n\npublic sealed class Limit\n{\n    public int Of(int count)\n    {\n        if (count > 3)\n        {\n            return 3;\n        }\n        else\n        {\n            return count;\n        }\n    }\n}\n",
		} {
			if err := os.MkdirAll(filepath.Join(root, project), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, project, path), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	bridgetest.Roslyn(t, root)
	budget := scan.WholeBudget
	scan.WholeBudget = 1
	t.Cleanup(func() { scan.WholeBudget = budget })

	var rules []rule.Detector
	for _, each := range rule.All() {
		if language, _ := rule.EngineOf(each); language == catalog.CSharp {
			rules = append(rules, each)
		}
	}
	judged := func(room, parallel int) Judgement {
		t.Helper()
		scan.WholeBudget = room
		t.Setenv("XDG_CACHE_HOME", t.TempDir())
		judgement, files, err := Command{}.judgeUnits(scan.Walk([]string{root}, source.Excluded{}).Only(source.CSharp), rules,
			options{parallel: parallel}, cli.NewProgress(io.Discard), cli.Console{Out: io.Discard, Err: io.Discard})
		if err != nil || files != 3 {
			t.Fatalf("judged %d files, not 3: %v", files, err)
		}

		return judgement
	}

	alone := judged(1, 1)
	found := map[string]bool{}
	for _, finding := range alone.Findings {
		found[filepath.Base(filepath.Dir(finding.File))] = true
	}
	if len(found) != 3 {
		t.Fatalf("want a finding in each of the three projects, got %v", found)
	}
	if together := judged(1, 4); !reflect.DeepEqual(alone, together) {
		t.Errorf("four at once found %v, one after another %v", together, alone)
	}
}

func TestWorkRunsSideBySideOnlyWhileThereIsRoom(t *testing.T) {
	var counting sync.Mutex
	held, most := 0, 0
	weights := []int{4, 6, 3, 50, 2, 5}
	failed := errors.New("failed")
	ran := 0
	err := withinRoom(weights, 10, 4, func(at int) error {
		counting.Lock()
		ran++
		held += weights[at]
		if at != 3 {
			most = max(most, held)
		} else if held != weights[at] {
			t.Errorf("the work heavier than the room ran beside %d", held-weights[at])
		}
		counting.Unlock()
		time.Sleep(5 * time.Millisecond)
		counting.Lock()
		held -= weights[at]
		counting.Unlock()
		if at == 1 {
			return failed
		}

		return nil
	})
	if ran != len(weights) || most > 10 {
		t.Errorf("ran %d of %d, holding up to %d in a room of 10", ran, len(weights), most)
	}
	if !errors.Is(err, failed) {
		t.Errorf("the failure of one was lost: %v", err)
	}
}
