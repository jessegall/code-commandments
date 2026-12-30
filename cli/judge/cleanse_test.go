package judge

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/skill/render"
)

// workplace is a project with a list of its findings, for the agents that work it off.
type workplace struct {
	*testing.T
	root, folder, report string
}

func workplaceOf(t *testing.T, files map[string]string, findings ...sourceFinding) workplace {
	root, _ := sourceProject(t, files)
	place := workplace{t, root, t.TempDir(), filepath.Join(t.TempDir(), "report.json")}
	place.scanned(findings...)

	return place
}

func (w workplace) scanned(findings ...sourceFinding) {
	w.Helper()
	written, err := json.Marshal(sourceReport{Findings: findings})
	if err != nil {
		w.Fatal(err)
	}
	if err := os.WriteFile(w.report, written, 0o644); err != nil {
		w.Fatal(err)
	}
}

func (w workplace) answers(want string, command cli.Command, arguments ...string) {
	w.Helper()
	var out bytes.Buffer
	in := cli.InputOf(command.Names()[0], append(arguments, "--list="+w.folder, "--report="+w.report)...)
	if _, err := command.Run(in, cli.Console{Out: &out, Err: io.Discard}); err != nil {
		w.Fatal(err)
	}
	if got := strings.TrimSpace(out.String()); got != want {
		w.Errorf("%s %v answers %q, want %q", command.Names()[0], arguments, got, want)
	}
}

func TestAgentsWorkTheListOffWithoutMeeting(t *testing.T) {
	ladder := func(id, path string, line int) sourceFinding {
		return sourceFinding{ID: id, Rule: "ladder", Path: path, Line: line}
	}
	other := sourceFinding{ID: "e", Rule: "echo", Path: "app/A.php", Line: 2}
	away := sourceFinding{ID: "f", Rule: "echo", Path: "app/D.php", Line: 3}
	place := workplaceOf(t, nil, ladder("a", "app/A.php", 4), ladder("b", "app/A.php", 9), ladder("c", "app/B.php", 1), other, away)

	place.answers("app/A.php:4,9 ladder", Next{}, "--agent=ada")
	place.answers("app/D.php:3 echo", Next{}, "--agent=bob")
	place.answers("Nothing is free: other agents have the rest", Next{}, "--agent=cleo")
	place.answers("app/B.php:1 ladder", Next{}, "--agent=ada")
	place.answers("app/A.php:2 echo", Next{}, "--agent=bob")
	place.answers("ladder is empty: verify it", Next{}, "--agent=ada", "--wrong=it is a table")
	place.answers("ladder is clean", Verify{}, place.root, "--agent=ada")
	place.answers("Nothing is free: other agents have the rest", Next{}, "--agent=ada")

	place.scanned(ladder("a", "app/A.php", 5), ladder("c", "app/B.php", 7))
	place.answers("app/A.php:5 ladder", Next{}, "--agent=ada")
	place.answers("ladder is empty: verify it", Next{}, "--agent=ada")
}

func TestWhatAnAgentHoldsIsFreeOnceItIsNoLongerAtWork(t *testing.T) {
	place := workplaceOf(t, nil, sourceFinding{ID: "a", Rule: "ladder", Path: "app/A.php", Line: 4})
	place.answers("app/A.php:4 ladder", Next{}, "--agent=ada", "--at-work=ada,bob")
	place.answers("Nothing is free: other agents have the rest", Next{}, "--agent=bob", "--at-work=ada,bob")
	place.answers("app/A.php:4 ladder", Next{}, "--agent=bob", "--at-work=bob")
}

func TestARuleThatNeedsTheWholeProjectIsLeftToTheNextScan(t *testing.T) {
	place := workplaceOf(t, nil, sourceFinding{ID: "a", Rule: "unused-parameter", Path: "app/A.php", Line: 4})
	place.answers("app/A.php:4 unused-parameter", Next{}, "--agent=ada")
	place.answers("unused-parameter is empty: verify it", Next{}, "--agent=ada")
	place.answers("unused-parameter is repaired; the next scan verifies it, as that takes the whole project", Verify{}, place.root, "--agent=ada")
	place.answers("Nothing is left", Next{}, "--agent=ada")
}

func TestWithoutAScanTheAgentIsToldToScan(t *testing.T) {
	place := workplaceOf(t, nil)
	if err := os.Remove(place.report); err != nil {
		t.Fatal(err)
	}
	place.answers("There is no list yet: the project needs a scan first", Next{}, "--agent=ada")
}

func TestVerifyingLooksAgainAndSaysWhatIsLeft(t *testing.T) {
	place := workplaceOf(t, map[string]string{"app/Sinful.php": sinfulPHP}, sourceFinding{ID: "a", Rule: "redundant-else", Path: "app/Sinful.php", Line: 11})
	place.answers("app/Sinful.php:11 redundant-else", Next{}, "--agent=ada")
	place.answers("redundant-else is empty: verify it", Next{}, "--agent=ada")
	place.answers("app/Sinful.php:11 redundant-else", Verify{}, place.root, "--agent=ada")

	place.answers("redundant-else: "+render.RuleBookOf(catalog.PHP).Rules["redundant-else"].Meaning, Sins{})
	place.answers("app/Sinful.php:11 redundant-else", Next{}, "--agent=ada")
	repaired := strings.Replace(sinfulPHP, "        } else {\n            return 'closed';\n        }", "        }\n\n        return 'closed';", 1)
	if repaired == sinfulPHP {
		t.Fatal("the sample was not repaired")
	}
	if err := os.WriteFile(filepath.Join(place.root, "app", "Sinful.php"), []byte(repaired), 0o644); err != nil {
		t.Fatal(err)
	}
	place.answers("redundant-else is clean", Verify{}, place.root, "--agent=ada")
	place.answers("Nothing is left", Next{}, "--agent=ada")
}
