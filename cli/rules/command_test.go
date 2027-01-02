package rules

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/custom"
	_ "github.com/jessegall/code-commandments/registry"
)

const sample = `<?php

class Shows
{
    public function show()
    {
        // @sin NoDumpDetector
        dump($this);
        // @righteous NoDumpDetector
        $this->render();
    }
}
`

func project(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	for path, contents := range map[string]string{
		".commandments/custom/NoDumpDetector.json":   ruleFlagging("no-dump", "dump"),
		".commandments/custom/NoRenderDetector.json": ruleFlagging("no-render", "render"),
		".commandments/custom/samples/Shows.php":     sample,
	} {
		file := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return root
}

func ruleFlagging(sin, call string) string {
	return `{"$schema": "commandments:generic-rule/v2", "engine": ["php"], "sin": {"name": "` + sin + `", "description": "x", "skill": "php/absence"}, "find": {"select": "call", "as": "c", "where": ["or", ["=", "$c.callee.name", "` + call + `"], ["=", "$c.callee.member.name", "` + call + `"]], "emit": "$c"}}`
}

func run(t *testing.T, root string, args ...string) (string, int) {
	t.Helper()

	previous, _ := os.Getwd()
	t.Cleanup(func() { os.Chdir(previous) })

	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}

	var out, errs bytes.Buffer

	code, err := Command{}.Run(cli.InputOf("rule", args...), cli.Console{Out: &out, Err: &errs})
	if err != nil {
		t.Fatal(err)
	}

	return out.String() + errs.String(), code
}

func TestExplainShowsTheTreeARuleReads(t *testing.T) {
	root := project(t)

	said, code := run(t, root, "explain", ".commandments/custom/samples/Shows.php", "--line=8")
	if code != 0 || !strings.Contains(said, "expression: call") || !strings.Contains(said, `callee: reference  form=name  name="dump"`) || strings.Contains(said, "declarations: type") {
		t.Errorf("line 8 of the sample: %d\n%s", code, said)
	}

	whole, _ := run(t, root, "explain", ".commandments/custom/samples/Shows.php")
	if !strings.Contains(whole, `declarations: type  form=class  name="Shows"`) || !strings.Contains(whole, "callee: access  form=instance") {
		t.Errorf("the whole sample:\n%s", whole)
	}

	if said, code := run(t, root, "explain", ".commandments/custom/samples/Shows.php", "--line=99"); code != cli.Refused || !strings.Contains(said, "No node starts on line 99") {
		t.Errorf("a line holding nothing: %d\n%s", code, said)
	}
}

func TestTryRunsOneRuleWithoutTurningItOn(t *testing.T) {
	root := project(t)

	for _, named := range []string{"NoDump", "NoDumpDetector", ".commandments/custom/NoDumpDetector.json"} {
		said, code := run(t, root, "try", named, ".commandments/custom/samples")
		if code != 0 || !strings.Contains(said, "Shows.php:8  dump($this);") || !strings.Contains(said, "1 match(es) of NoDumpDetector") {
			t.Errorf("%s: %d\n%s", named, code, said)
		}
	}

	if said, code := run(t, root, "try", "NoSuch", "."); code != cli.Refused || !strings.Contains(said, "NoDumpDetector, NoRenderDetector") {
		t.Errorf("an unknown rule names the project's: %d\n%s", code, said)
	}
}

func TestProveHoldsEachRuleToTheSamplesMarks(t *testing.T) {
	root := project(t)

	said, code := run(t, root, "prove")
	if code != cli.Refused || !strings.Contains(said, "✓\033[0m NoDumpDetector") || !strings.Contains(said, "✗\033[0m NoRenderDetector") ||
		!strings.Contains(said, "flagged unmarked code at .commandments/custom/samples/Shows.php:10") {
		t.Errorf("one rule proven, one not: %d\n%s", code, said)
	}

	if err := os.Remove(filepath.Join(root, ".commandments/custom/NoRenderDetector.json")); err != nil {
		t.Fatal(err)
	}

	if said, code := run(t, root, "prove"); code != 0 || strings.Contains(said, "no `@righteous`") {
		t.Errorf("every rule proven: %d\n%s", code, said)
	}
}

func TestProveFailsWhatProvesNothing(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"a rule no sample marks": {".commandments/custom/NoEchoDetector.json": ruleFlagging("no-echo", "echo_it")},
		"a mark naming no rule":  {".commandments/custom/samples/Typo.php": "<?php\n// @sin NoDumDetector\necho_it(1);\n"},
		"a rule it cannot read":  {".commandments/custom/BrokenDetector.json": "{"},
	} {
		root := project(t)
		if err := os.Remove(filepath.Join(root, ".commandments/custom/NoRenderDetector.json")); err != nil {
			t.Fatal(err)
		}

		for path, contents := range files {
			if err := os.WriteFile(filepath.Join(root, path), []byte(contents), 0o644); err != nil {
				t.Fatal(err)
			}
		}

		if said, code := run(t, root, "prove"); code != cli.Refused {
			t.Errorf("%s passed: %d\n%s", name, code, said)
		}
	}
}

func TestExplainRefusesWhatIsNoSourceFile(t *testing.T) {
	root := project(t)

	for _, path := range []string{".commandments/custom/samples", "README.md", "missing.php"} {
		if said, code := run(t, root, "explain", path); code != cli.Refused || !strings.Contains(said, "no file the tool reads") {
			t.Errorf("%s: %d\n%s", path, code, said)
		}
	}
}

func TestSchemaIsTheRuleFileSchema(t *testing.T) {
	said, code := run(t, t.TempDir(), "schema")

	var schema map[string]any
	if code != 0 || json.Unmarshal([]byte(said), &schema) != nil || schema["title"] != "A code-commandments rule" {
		t.Errorf("schema: %d\n%.200s", code, said)
	}
}

func TestAFormNotGivenSaysWhich(t *testing.T) {
	for _, args := range [][]string{{}, {"explain"}, {"try", "NoDump"}} {
		if said, code := run(t, project(t), args...); code != 2 || !strings.Contains(said, "rule") {
			t.Errorf("%v: %d\n%s", args, code, said)
		}
	}
}

func TestASampleIsNoLeftoverClass(t *testing.T) {
	if classes := custom.Load(project(t)).Classes; len(classes) != 0 {
		t.Errorf("samples read as the PHP tool's leftover classes: %v", classes)
	}
}

func TestTryPrintsTheWorkItDidOnlyWhenTimingIsOn(t *testing.T) {
	root := project(t)

	t.Setenv(cli.Timing, "1")
	if said, _ := run(t, root, "try", "NoDump", ".commandments/custom/samples"); !strings.Contains(said, "· work: ") || !strings.Contains(said, " nodes, ") || !strings.Contains(said, " checks, ") || !strings.Contains(said, " analyses") {
		t.Errorf("a timed try printed no work line:\n%s", said)
	}

	t.Setenv(cli.Timing, "")
	if said, _ := run(t, root, "try", "NoDump", ".commandments/custom/samples"); strings.Contains(said, "work:") {
		t.Errorf("a try nobody timed printed a work line:\n%s", said)
	}
}

func TestTheRulesAndSamplesAreProvenAndMovedToTheVisibleFolder(t *testing.T) {
	root := project(t)

	before, code := run(t, root, "prove")
	if said, moved := run(t, root, "move"); moved != 0 || !strings.Contains(said, ".commandments/custom/samples/Shows.php → commandments/samples/Shows.php") {
		t.Fatalf("exit %d\n%s", moved, said)
	}
	if after, again := run(t, root, "prove"); again != code || strings.ReplaceAll(after, "commandments/samples", ".commandments/custom/samples") != before {
		t.Errorf("before the move, exit %d\n%s\nafter it, exit %d\n%s", code, before, again, after)
	}
	if said, _ := run(t, root, "try", "NoDump", "commandments/samples"); !strings.Contains(said, "1 match(es) of NoDumpDetector") {
		t.Errorf("the samples are not read when they are named\n%s", said)
	}
	if said, moved := run(t, root, "move"); moved != 0 || !strings.Contains(said, "Nothing to move") {
		t.Errorf("a second run: exit %d\n%s", moved, said)
	}
}
