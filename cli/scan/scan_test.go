package scan

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/cli/source"
	_ "github.com/jessegall/code-commandments/registry"
	"github.com/jessegall/code-commandments/rule"
)

func TestTheScanFindsWhatTheFrontendParityToolFinds(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("the frontend bridge needs node")
	}

	root := "../../tests/Fixtures/frontend"
	sources := Walk([]string{root}, source.Excluded{})

	if sources.Count(source.Vue, source.TypeScript) == 0 {
		t.Fatal("no frontend sources walked")
	}

	codebase, err := sources.Load()
	if err != nil {
		t.Fatal(err)
	}
	// The fixture is judged as the project it is, never as test files of this checkout.
	project, _ := filepath.Abs(root)
	codebase.Rooted(project)

	var found []string

	for _, detector := range rule.OnePerSin(append(rule.Of(catalog.Vue), rule.Of(catalog.TypeScript)...)) {
		for _, match := range detector.Find(codebase) {
			found = append(found, match.Location()+" ["+catalog.Name(detector)+"]")
		}
	}

	slices.Sort(found)
	found = slices.Compact(found)

	out, err := exec.Command("go", "run", "../../engine/frontend/parity", root).Output()
	if err != nil {
		t.Fatal(err)
	}

	want := strings.Split(strings.TrimSpace(string(out)), "\n")
	for _, finding := range found {
		if !slices.Contains(want, finding) {
			t.Errorf("only the scan finds %s", finding)
		}
	}
	for _, finding := range want {
		if !slices.Contains(found, finding) {
			t.Errorf("only the parity tool finds %s", finding)
		}
	}
}
