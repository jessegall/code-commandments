package fixture_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/bridge/gotree"
	"github.com/jessegall/code-commandments/contract"
	"github.com/jessegall/code-commandments/engine"
	"github.com/jessegall/code-commandments/fixture"
	"github.com/jessegall/code-commandments/prose"
)

const goFixture = "../tests/Fixtures/go"

func TestTheGoFixtureIsAModuleOfItsOwn(t *testing.T) {
	if _, err := os.Stat(filepath.Join(goFixture, "go.mod")); err != nil {
		t.Fatalf("the fixture declares no module of its own: %v", err)
	}

	listed, err := exec.Command("go", "list", "./...").Output()
	if err != nil {
		t.Skipf("no go list here: %v", err)
	}
	for _, line := range strings.Split(string(listed), "\n") {
		if strings.Contains(line, "tests/Fixtures/go") {
			t.Errorf("the tool's own packages include %s, so a fixture that does not compile would break the build", line)
		}
	}
}

func TestTheGoFixtureCompilesOnItsOwnTerms(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skipf("no go here: %v", err)
	}

	vet := exec.Command("go", "vet", "-unreachable=false", "./...")
	vet.Dir = goFixture
	if out, err := vet.CombinedOutput(); err != nil {
		t.Errorf("the fixture does not pass its own vet: %v\n%s", err, out)
	}
}

func TestTheGoFixtureIsFormattedAsGoWritesIt(t *testing.T) {
	if _, err := exec.LookPath("gofmt"); err != nil {
		t.Skipf("no gofmt here: %v", err)
	}

	out, err := exec.Command("gofmt", "-l", goFixture).Output()
	if err != nil {
		t.Fatalf("gofmt: %v", err)
	}
	if named := strings.TrimSpace(string(out)); named != "" {
		t.Errorf("gofmt would rewrite %s, which moves the markers in it", named)
	}
}

func TestAMarkerIsReadAndDocumentsNothing(t *testing.T) {
	codebase := goCodebase(t)

	markers := fixture.Markers(codebase)
	if len(markers) == 0 {
		t.Fatal("the harness read no marker in the Go fixture")
	}

	var marked int
	for _, marker := range markers {
		if marker.Name == "DeepNesting" {
			marked++
		}
	}
	if marked < 3 {
		t.Errorf("the harness read %d DeepNesting markers, where the fixture writes a sin, a fix and a righteous twin", marked)
	}

	for _, declaration := range codebase.WhereFunction().Get() {
		if declaration.IsDocumented() && documentedByAMarker(declaration) {
			t.Errorf("%s reads as documented by a marker", declaration.Name())
		}
	}
}

func TestTheScenarioOfAGoMethodIsItsTypeWithEveryMethod(t *testing.T) {
	codebase := goCodebase(t)

	scenarios, err := fixture.ScopeScenarios(codebase, foundAt{at: functionNamed(t, codebase, "Weigh")})
	if err != nil || len(scenarios) != 1 {
		t.Fatalf("one finding gives %d scenarios, %v", len(scenarios), err)
	}

	for _, written := range []string{"crates []Crate", ") Dispatch(", ") packed(", ") Weigh("} {
		if strings.Count(scenarios[0].Source, written) != 1 {
			t.Errorf("the scenario does not hold %q once:\n%s", written, scenarios[0].Source)
		}
	}
}

// foundAt is a rule whose one finding is the node it was given.
type foundAt struct {
	LoopedNewDetector
	at engine.Match
}

func (f foundAt) Find(*engine.Codebase) []engine.Match {
	return []engine.Match{f.at}
}

func documentedByAMarker(node engine.Match) bool {
	for _, comment := range node.Comments() {
		if comment.Form != "doc" {
			continue
		}
		for _, line := range strings.Split(comment.Text, "\n") {
			words := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "//"))
			if words != "" && !prose.IsFixtureMarker(words) {
				return false
			}
		}
	}

	return true
}

func goCodebase(t *testing.T) *engine.Codebase {
	t.Helper()
	root, err := filepath.Abs(goFixture)
	if err != nil {
		t.Fatal(err)
	}

	var written bytes.Buffer
	if err := gotree.Write(&written, []string{root}, nil); err != nil {
		t.Fatalf("the bridge did not read the fixture: %v", err)
	}
	stream, err := contract.ReadAll(bytes.NewReader(written.Bytes()))
	if err != nil {
		t.Fatalf("the fixture's stream breaks the contract: %v", err)
	}

	return engine.Load(stream)
}

func functionNamed(t *testing.T, codebase *engine.Codebase, name string) engine.Match {
	t.Helper()
	for _, held := range codebase.WhereFunction().Get() {
		if held.Name() == name {
			return held
		}
	}
	t.Fatalf("the fixture holds no function %s", name)

	return engine.Match{}
}
