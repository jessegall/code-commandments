package make

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/config"
	"github.com/jessegall/code-commandments/cli/custom"
	_ "github.com/jessegall/code-commandments/registry"
	"github.com/jessegall/code-commandments/rule"
)

func run(t *testing.T, root string, args ...string) (string, int) {
	t.Helper()

	previous, _ := os.Getwd()
	t.Cleanup(func() { os.Chdir(previous) })

	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}

	var out, errs bytes.Buffer

	code, err := Command{}.Run(cli.InputOf("make", args...), cli.Console{Out: &out, Err: &errs})
	if err != nil {
		t.Fatal(err)
	}

	return out.String() + errs.String(), code
}

func TestANewCommandmentIsARuleAndItsSkillTurnedOn(t *testing.T) {
	root := t.TempDir()

	said, code := run(t, root, "NoRawSqlDetector", "--engine=python")
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, said)
	}

	for _, file := range []string{"commandments/detectors/NoRawSqlDetector.json", "commandments/skills/no-raw-sql/SKILL.md"} {
		if _, err := os.Stat(filepath.Join(root, file)); err != nil || !strings.Contains(said, file) {
			t.Errorf("%s not written and named\n%s", file, said)
		}
	}

	loaded := custom.Load(root)
	if len(loaded.Rules) != 1 || len(loaded.Unreadable) != 0 || loaded.Rules[0].Sin().Definition().Slug() != "no-raw-sql" || string(loaded.Rules[0].Engine()) != "python" {
		t.Fatalf("the scaffold is not a rule the binary runs: %+v", loaded)
	}

	written, _ := os.ReadFile(filepath.Join(root, "commandments/detectors/NoRawSqlDetector.json"))
	if schema, err := os.ReadFile(custom.SchemaPath(root)); err != nil || !bytes.Equal(schema, rule.Schema()) ||
		!strings.Contains(string(written), `"$schema": "`+rule.Format+`"`) {
		t.Errorf("the rule names no format the loader reads, or the schema is not written: %v\n%s", err, written)
	}

	project, _ := config.Load(root)
	if !slices.Equal(project.Detectors, []string{"NoRawSqlDetector"}) || len(loaded.Enabled(project)) != 1 {
		t.Errorf("not turned on: %+v", project.Detectors)
	}

	if again, code := run(t, root, "NoRawSql", "--engine=python"); code != 2 || !strings.Contains(again, "Already there") {
		t.Errorf("overwrote without --force: %d\n%s", code, again)
	}

	if forced, code := run(t, root, "NoRawSql", "--engine=python", "--force"); code != 0 || !strings.Contains(forced, "already turned on") {
		t.Errorf("forced: %d\n%s", code, forced)
	}
}

func TestACommandmentTaughtByAnExistingSkillWritesNone(t *testing.T) {
	root := t.TempDir()

	said, code := run(t, root, "LooseNull", "--skill=absence")
	if code != 0 || strings.Contains(said, "SKILL.md") {
		t.Fatalf("exit %d\n%s", code, said)
	}

	if loaded := custom.Load(root); len(loaded.Rules) != 1 || loaded.Rules[0].Sin().Definition().Slug() != "shared/absence" {
		t.Errorf("%+v", loaded)
	}
}

func TestAWrongInvocationSaysWhy(t *testing.T) {
	for args, reason := range map[string]string{
		"":                            "name the commandment",
		"--- ---":                     "name the commandment",
		"Thing --engine=cobol":        "unknown engine `cobol`",
		"Thing --engine=python,cobol": "unknown engine `cobol`",
	} {
		said, code := run(t, t.TempDir(), strings.Fields(args)...)
		if code != 2 || !strings.Contains(said, reason) {
			t.Errorf("%q: %d\n%s", args, code, said)
		}
	}
}

func TestOneRuleJudgesEveryEngineNamed(t *testing.T) {
	root := t.TempDir()

	if said, code := run(t, root, "NoEval", "--engine=python,go"); code != 0 {
		t.Fatalf("exit %d\n%s", code, said)
	}

	loaded := custom.Load(root)
	oneRuleForBothEngines := len(loaded.Rules) == 1 && len(loaded.Unreadable) == 0 && fmt.Sprint(loaded.Rules[0].Engines()) == "[python go]"
	if !oneRuleForBothEngines {
		t.Errorf("%+v", loaded)
	}
}

func TestTheEdgeCasesOfANameAndASlug(t *testing.T) {
	for name, want := range map[string]struct {
		args  []string
		files []string
		sin   string
	}{
		"the Detector suffix is dropped once": {[]string{"HTTPClientDetector"}, []string{"detectors/HTTPClientDetector.json", "skills/http-client/SKILL.md"}, "http-client"},
		"a name that is its skill's":          {[]string{"Naming"}, []string{"detectors/NamingDetector.json", "skills/naming/SKILL.md"}, "naming"},
		"a slug with a slash is one folder":   {[]string{"Thing", "--skill=team/house-rules"}, []string{"detectors/ThingDetector.json", "skills/team-house-rules/SKILL.md"}, "thing"},
	} {
		root := t.TempDir()

		if said, code := run(t, root, want.args...); code != 0 {
			t.Fatalf("%s: exit %d\n%s", name, code, said)
		}

		for _, file := range want.files {
			if _, err := os.Stat(filepath.Join(root, "commandments", file)); err != nil {
				t.Errorf("%s: %s not written", name, file)
			}
		}

		if loaded := custom.Load(root); len(loaded.Rules) != 1 || loaded.Rules[0].Sin().Definition().Name != want.sin {
			t.Errorf("%s: %+v", name, loaded)
		}
	}
}
