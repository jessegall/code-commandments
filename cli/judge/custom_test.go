package judge

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/cli"
	_ "github.com/jessegall/code-commandments/registry"
)

func ownRuleProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	for path, contents := range map[string]string{
		".commandments/config.json":                       `{"paths": ["src"], "detectors": ["RawSqlDetector"]}`,
		".commandments/custom/RawSqlDetector.json":        `{"$schema": "commandments:generic-rule/v2", "engine": ["php"], "sin": {"name": "raw-sql", "description": "SQL inline", "skill": "no-raw-sql"}, "find": {"select": "call", "as": "c", "where": ["=", "$c.callee.member.name", "select"], "emit": "$c"}}`,
		".commandments/custom/skills/no-raw-sql/SKILL.md": "---\nname: No raw SQL\ndescription: before a query.\n---\n",
		"src/Orders.php":                                  "<?php\nnamespace App;\nfinal class Orders { public function all(): array { return DB::select('x'); } }\n",
	} {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(full, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return root
}

func TestAFindingOfTheProjectsOwnRuleIsMarkedAsItsOwn(t *testing.T) {
	root := ownRuleProject(t)

	previous, _ := os.Getwd()
	t.Cleanup(func() { os.Chdir(previous) })
	os.Chdir(root)

	var out, errs bytes.Buffer

	code, err := Command{}.Run(cli.InputOf("judge", "src", "--no-checklist", "--sin=raw-sql", "--parallel=1"), cli.Console{Out: &out, Err: &errs})
	if err != nil {
		t.Fatal(err)
	}

	said := out.String()

	if code == 0 || !strings.Contains(said, "[RawSqlDetector (custom)]") || !strings.Contains(said, "Rules marked `(custom)` are THIS project's own") {
		t.Errorf("exit %d\n%s\n%s", code, said, errs.String())
	}

	out.Reset()
	if _, err := (Command{}).Run(cli.InputOf("judge", "--list"), cli.Console{Out: &out, Err: &errs}); err != nil || !strings.Contains(out.String(), "RawSqlDetector (custom)") {
		t.Errorf("not listed as the project's own: %v\n%s", err, out.String())
	}
}

func layeredProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()

	for path, contents := range map[string]string{
		".commandments/config.json": `{"paths": ["src", "tests"], "detectors": ["DomainQueriesDetector", "LongParametersDetector"],
			"configure": {"php/NamespaceDependencyDetector": [{"layer": ["App\\Domain"]}, {"layer": ["App\\Http", ["App\\Domain"]]}]}}`,
		".commandments/custom/DomainQueriesDetector.json": `{"$schema": "commandments:generic-rule/v2", "engine": ["php"], "sin": {"name": "domain-queries", "description": "The domain queries the database.", "skill": "php/absence"},
			"find": {"select": "function", "as": "f", "where": ["and", ["withinModule", ["moduleOf", "$f"], "App\\Domain"], ["not", "$f.file.test"],
				["some", ["descendants", "$f", "call"], "c", ["matchesText", "$c.callee.subject.name", "(^|\\\\)DB$"]]], "emit": "$f"}}`,
		".commandments/custom/LongParametersDetector.json": `{"$schema": "commandments:generic-rule/v2", "engine": ["php"], "sin": {"name": "long-parameters", "description": "Too many parameters.", "skill": "php/absence"},
			"find": {"select": "function", "as": "f", "where": [">=", ["count", "$f.parameters"], 3], "emit": "$f"}}`,
		"src/Domain/Orders.php":       "<?php\nnamespace App\\Domain;\nfinal class Orders {\n    public function all(): array { return DB::select('x'); }\n    public function one(int $a, int $b, int $c): int { return $a; }\n}\n",
		"src/Http/Page.php":           "<?php\nnamespace App\\Http;\nfinal class Page { public function show(): array { return DB::select('y'); } }\n",
		"tests/Domain/OrdersTest.php": "<?php\nnamespace App\\Domain;\nfinal class OrdersTest { public function testAll(): array { return DB::select('z'); } }\n",
	} {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(full, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return root
}

func TestJudgeRunsTheProjectsOwnRulesOverItsLayersAndTests(t *testing.T) {
	root := layeredProject(t)

	previous, _ := os.Getwd()
	t.Cleanup(func() { os.Chdir(previous) })
	os.Chdir(root)

	for sin, want := range map[string]string{"domain-queries": "Orders.php:4", "long-parameters": "Orders.php:5"} {
		var out, errs bytes.Buffer

		code, err := Command{}.Run(cli.InputOf("judge", ".", "--no-checklist", "--sin="+sin, "--parallel=1"), cli.Console{Out: &out, Err: &errs})
		if err != nil {
			t.Fatal(err)
		}

		said := out.String()
		if code == 0 || !strings.Contains(said, want) || strings.Contains(said, "Page.php") || strings.Contains(said, "OrdersTest.php") ||
			strings.Count(said, ".php:") != 1 {
			t.Errorf("%s: exit %d\n%s\n%s", sin, code, said, errs.String())
		}
	}
}

func TestTheProjectsRuleInTheVisibleFolderJudgesAllButItsOwnSamples(t *testing.T) {
	root := ownRuleProject(t)
	for from, to := range map[string]string{".commandments/custom/RawSqlDetector.json": "commandments/detectors/RawSqlDetector.json", ".commandments/custom/skills": "commandments/skills"} {
		os.MkdirAll(filepath.Dir(filepath.Join(root, to)), 0o755)
		if err := os.Rename(filepath.Join(root, from), filepath.Join(root, to)); err != nil {
			t.Fatal(err)
		}
	}
	os.MkdirAll(filepath.Join(root, "commandments", "samples"), 0o755)
	os.WriteFile(filepath.Join(root, "commandments", "samples", "Wrong.php"), []byte("<?php\nDB::select('x');\n"), 0o644)
	os.WriteFile(filepath.Join(root, ".commandments", "config.json"), []byte(`{"paths": ["."], "detectors": ["RawSqlDetector"]}`), 0o644)
	t.Chdir(root)

	var out, errs bytes.Buffer
	code, err := Command{}.Run(cli.InputOf("judge", ".", "--no-checklist", "--sin=raw-sql", "--parallel=1"), cli.Console{Out: &out, Err: &errs})
	if said := out.String(); err != nil || code == 0 || !strings.Contains(said, "src/Orders.php") || strings.Contains(said, "Wrong.php") || strings.Contains(errs.String(), "rule move") {
		t.Errorf("exit %d, %v\n%s\n%s", code, err, said, errs.String())
	}
}
