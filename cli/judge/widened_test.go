package judge

import (
	"bytes"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/engine"
	"github.com/jessegall/code-commandments/rule"
	"github.com/jessegall/code-commandments/sins"
	"github.com/jessegall/code-commandments/skill"
)

// oneFile reads only the file it reports in, so a scoped run may read its files alone.
type oneFile struct{}

func (oneFile) Sin() sins.Sin                        { return nil }
func (oneFile) Find(*engine.Codebase) []engine.Match { return nil }

// acrossFiles reads a recurrence, a caller or a twin, so the whole path has to be parsed whatever the scope.
type acrossFiles struct{}

func (acrossFiles) Sin() sins.Sin                        { return nil }
func (acrossFiles) Find(*engine.Codebase) []engine.Match { return nil }
func (acrossFiles) CrossFile()                           {}

// alsoAcrossFiles is a second such rule, so the sentence has to count them.
type alsoAcrossFiles struct{}

func (alsoAcrossFiles) Sin() sins.Sin                        { return nil }
func (alsoAcrossFiles) Find(*engine.Codebase) []engine.Match { return nil }
func (alsoAcrossFiles) CrossFile()                           {}

// ruleWhere is a project rule whose find keeps a call where the expression holds.
func ruleWhere(t *testing.T, name, where string) rule.Detector {
	t.Helper()

	text := `{"$schema": "commandments:generic-rule/v2", "engine": ["python"], "sin": {"name": "` + name + `", "description": "a test rule", "skill": "python/flow"}, "find": {"select": "call", "as": "c", "where": ` + where + `, "emit": "$c"}}`
	found, err := rule.Parse(name, []byte(text), skill.Slugged)
	if err != nil {
		t.Fatal(err)
	}

	return &found
}

func TestOnlyTheRulesThatStandOnTheWholeTreeWidenTheRead(t *testing.T) {
	declaration := ruleWhere(t, "reads-a-declaration", `["exists", ["declarationOf", "$c"]]`)
	if !catalog.IsCrossFile(declaration) {
		t.Fatalf("a rule that resolves a call to its declaration does not read across files")
	}
	if standing := standOnTheTree([]rule.Detector{oneFile{}, declaration}); len(standing) != 0 {
		t.Errorf("a rule that reads only the files its file read widened the read to the whole tree: %v", standing)
	}

	referrers := ruleWhere(t, "reads-its-referrers", `["exists", ["referrers", "$c"]]`)
	standing := standOnTheTree([]rule.Detector{oneFile{}, declaration, referrers, acrossFiles{}, alsoAcrossFiles{}})
	if len(standing) != 3 || standing[0] != catalog.Name(referrers) || standing[1] != catalog.Name(acrossFiles{}) {
		t.Errorf("the rules that stand on the whole tree are %v: a rule reading who refers to a call, and the cross-file detectors that do not say what they read", standing)
	}
}

func TestAWidenedReadSaysWhatWidenedIt(t *testing.T) {
	var one bytes.Buffer
	sayWhyTheWholeTreeIsRead([]string{"DuplicateFunctionDetector"}, 4, 13, cli.Console{Out: &one, Err: &one})

	said := one.String()
	for _, wanted := range []string{"13 files judged", "DuplicateFunctionDetector stands on the whole tree", "what is reported, not what is read"} {
		if !strings.Contains(said, wanted) {
			t.Errorf("what it said does not carry %q: %q", wanted, said)
		}
	}

	if strings.Contains(said, "1 of the") {
		t.Errorf("the only rule that widened the read is not named: %q", said)
	}

	var many bytes.Buffer
	sayWhyTheWholeTreeIsRead([]string{"DuplicateFunctionDetector", "DivergentTwinsDetector", "RecurringCallDetector"}, 312, 1, cli.Console{Out: &many, Err: &many})

	said = many.String()
	for _, wanted := range []string{"1 file judged", "3 of the 312 rules stand on the whole tree"} {
		if !strings.Contains(said, wanted) {
			t.Errorf("what it said does not carry %q: %q", wanted, said)
		}
	}

	if strings.Contains(said, "DuplicateFunctionDetector") {
		t.Errorf("one of several rules is named as the cause: %q", said)
	}
}
