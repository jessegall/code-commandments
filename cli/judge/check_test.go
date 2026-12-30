package judge

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/cli"
)

func checked(t *testing.T, root string, changes string) (sourceReport, int) {
	t.Helper()
	arguments := []string{root}
	if changes != "" {
		named := filepath.Join(t.TempDir(), "changes.json")
		if err := os.WriteFile(named, []byte(changes), 0o644); err != nil {
			t.Fatal(err)
		}
		arguments = append(arguments, "--changes="+named)
	}
	var out, said bytes.Buffer
	code, err := Check{Version: "v9.9.9"}.Run(cli.InputOf("check", arguments...), cli.Console{Out: &out, Err: &said})
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	var report sourceReport
	if len(lines) != 1 || json.Unmarshal([]byte(lines[0]), &report) != nil {
		t.Fatalf("standard output is no single line of JSON:\n%s", out.String())
	}

	return report, code
}

func TestACheckReportsOnTheWholeProjectAndWritesNothingInIt(t *testing.T) {
	root, _ := sourceProject(t, map[string]string{"app/Clean.php": cleanPHP, "app/Sinful.php": sinfulPHP})
	if err := os.RemoveAll(filepath.Join(root, "vendor")); err != nil {
		t.Fatal(err)
	}
	before := filesIn(t, root)

	report, code := checked(t, root, "")

	if report.Version != 1 || report.Mode != "project" || report.Checker != "v9.9.9" || !report.Complete || code != 0 {
		t.Errorf("got %+v and exit %d", report, code)
	}
	if !slices.ContainsFunc(report.Findings, func(found sourceFinding) bool { return found.Path == "app/Sinful.php" && found.Line == 11 }) {
		t.Errorf("the else is not found: %+v", report.Findings)
	}
	if len(report.Languages) != 1 || report.Languages[0] != (languageRead{Language: "php", Files: 2}) {
		t.Errorf("the languages read %+v", report.Languages)
	}
	if after := filesIn(t, root); !slices.Equal(before, after) {
		t.Errorf("the project holds %v and held %v", after, before)
	}
}

func TestACheckOfTheChangesReportsOnlyOnTheirLines(t *testing.T) {
	root, _ := sourceProject(t, map[string]string{"app/Clean.php": cleanPHP, "app/Sinful.php": sinfulPHP, "app/Other.php": strings.ReplaceAll(sinfulPHP, "Sinful", "Other")})

	whole, _ := checked(t, root, `[{"path": "app/Sinful.php"}]`)
	if len(whole.Findings) == 0 || slices.ContainsFunc(whole.Findings, func(found sourceFinding) bool { return found.Path != "app/Sinful.php" }) {
		t.Errorf("got %+v", whole.Findings)
	}
	if !slices.Equal(whole.Files.Checked, []string{"app/Sinful.php"}) {
		t.Errorf("the files checked read %v", whole.Files.Checked)
	}
	if elsewhere, code := checked(t, root, `[{"path": "app/Sinful.php", "lines": [[1, 3]]}]`); len(elsewhere.Findings) != 0 || code != 0 {
		t.Errorf("got %+v and exit %d", elsewhere.Findings, code)
	}
	if gone, code := checked(t, root, `[{"path": "app/Gone.php"}]`); gone.Complete || code != aRuleCouldNotRun || gone.Files.Unchecked[0].Reason != fileMissing {
		t.Errorf("got %+v and exit %d", gone, code)
	}
	if none, code := checked(t, root, `[]`); len(none.Findings) != 0 || !none.Complete || none.Languages == nil || code != 0 {
		t.Errorf("no changes give %+v and exit %d", none, code)
	}
}

func TestACheckFindsSinsInVueInTheFoldersTheProjectNames(t *testing.T) {
	list := "<script setup lang=\"ts\">\ndefineProps<{ orders: { id: number; note: string }[] }>()\n</script>\n\n<template>\n  <ul>\n    <li v-for=\"(order, index) in orders\" :key=\"index\"><input :value=\"order.note\"></li>\n  </ul>\n</template>\n"
	root, _ := sourceProject(t, map[string]string{
		".commandments/config.json":              `{"paths": ["resources/js", "modules/*/js"], "exclude": ["**/tests"]}`,
		"app/Sinful.php":                         sinfulPHP,
		"resources/js/Orders.vue":                list,
		"resources/js/tests/Orders.vue":          list,
		"modules/orders/js/OrderNotes.vue":       list,
		"modules/orders/js/tests/OrderNotes.vue": list,
		"modules/orders/views/Orders.vue":        list,
	})

	report, code := checked(t, root, "")

	var found []string
	for _, finding := range report.Findings {
		if finding.Rule == "index-as-key" {
			found = append(found, finding.Path)
		}
		if strings.Contains(finding.Path, "tests/") || strings.Contains(finding.Path, "views/") || strings.Contains(finding.Path, "app/") {
			t.Errorf("%s is judged, outside the folders the project names", finding.Path)
		}
	}
	slices.Sort(found)
	if want := []string{"modules/orders/js/OrderNotes.vue", "resources/js/Orders.vue"}; !slices.Equal(found, want) || !report.Complete || code != 0 {
		t.Errorf("the index as key is found in %q, want %q; the check was complete=%v with exit %d", found, want, report.Complete, code)
	}
}

func TestEveryRuleComesToAnEndOnAClassOfManyMembers(t *testing.T) {
	var members, reads strings.Builder
	for at := range 160 {
		fmt.Fprintf(&members, "    public function part%[1]d(): int\n    {\n        return $this->held + %[1]d;\n    }\n\n", at)
		fmt.Fprintf(&reads, "    public function read%[1]d(Wide $wide): int\n    {\n        return $wide->part%[1]d();\n    }\n\n", at)
	}
	var openMembers, openReads strings.Builder
	for at := range 60 {
		fmt.Fprintf(&openMembers, "    public function part%[1]d(): int\n    {\n        return %[1]d;\n    }\n\n", at)
	}
	for at := range 600 {
		fmt.Fprintf(&openReads, "    public function read%[1]d(Open $open): int\n    {\n        return $open->inherited%[1]d();\n    }\n\n", at)
	}
	heading := "<?php\n\ndeclare(strict_types=1);\n\nnamespace App;\n\n"
	root, _ := sourceProject(t, map[string]string{
		"app/Wide.php":       heading + "final class Wide\n{\n    public function __construct(private int $held) {}\n\n" + members.String() + "}\n",
		"app/Reader.php":     heading + "final class Reader\n{\n    public function gone(Wide $wide): int\n    {\n        return $wide->gone();\n    }\n\n" + reads.String() + "}\n",
		"app/Open.php":       heading + "abstract class Open extends \\Outside\\Base\n{\n" + openMembers.String() + "}\n",
		"app/OpenReader.php": heading + "final class OpenReader\n{\n" + openReads.String() + "}\n",
	})

	report, code := checked(t, root, "")

	for _, skipped := range report.Rules.Skipped {
		if skipped.Reason == ruleFailed {
			t.Errorf("%s broke off", skipped.Rule)
		}
	}
	isFound := slices.ContainsFunc(report.Findings, func(found sourceFinding) bool {
		return found.Rule == "undeclared-member" && found.Path == "app/Reader.php" && found.Line == 11
	})
	if !isFound || !report.Complete || code != 0 {
		t.Errorf("the member Wide does not have is not found on line 11 of Reader.php, or the check is incomplete: %+v and exit %d", report.Findings, code)
	}
}

func filesIn(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	if err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			files = append(files, path)
		}

		return err
	}); err != nil {
		t.Fatal(err)
	}

	return files
}

func TestACheckSignalsItsProgressOnStandardErrorAlone(t *testing.T) {
	root, _ := sourceProject(t, map[string]string{"app/Sinful.php": sinfulPHP})
	var out, said bytes.Buffer
	if _, err := (Check{}).Run(cli.InputOf("check", root, "--progress"), cli.Console{Out: &out, Err: &said}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "\x1b") || !json.Valid(out.Bytes()) {
		t.Errorf("standard output holds more than the report: %q", out.String())
	}
	if !strings.HasPrefix(said.String(), "\x1b]9;4;3;0\x07\n") || !strings.HasSuffix(said.String(), "\x1b]9;4;0;0\x07\n") {
		t.Errorf("the signal does not open and close the run: %q", said.String())
	}
	if !strings.Contains(said.String(), "Reading 1 file\n") || !strings.Contains(said.String(), "Judging by ") {
		t.Errorf("the phases are not named: %q", said.String())
	}
}

func TestACheckByOneRuleNamesThatRuleAloneAndRefusesAnUnknownOne(t *testing.T) {
	root, _ := sourceProject(t, map[string]string{"app/Sinful.php": sinfulPHP, "app/Other.php": strings.ReplaceAll(sinfulPHP, "Sinful", "Other")})
	changes := filepath.Join(t.TempDir(), "changes.json")
	if err := os.WriteFile(changes, []byte(`[{"path": "app/Sinful.php"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	by := func(name string) (sourceReport, error) {
		var out bytes.Buffer
		_, err := Check{}.Run(cli.InputOf("check", root, "--changes="+changes, "--sin="+name), cli.Console{Out: &out, Err: io.Discard})
		var report sourceReport
		_ = json.Unmarshal(out.Bytes(), &report)

		return report, err
	}

	report, err := by("redundant-else")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(report.Rules.Checked, []string{"redundant-else"}) || len(report.Rules.Skipped) != 0 || !slices.Equal(report.Files.Checked, []string{"app/Sinful.php"}) {
		t.Errorf("the report names %+v and %+v", report.Rules, report.Files)
	}
	if len(report.Findings) == 0 || slices.ContainsFunc(report.Findings, func(found sourceFinding) bool {
		return found.Rule != "redundant-else" || found.Path != "app/Sinful.php"
	}) {
		t.Errorf("the findings read %+v", report.Findings)
	}
	for _, name := range []string{"no-such-rule", "redundant", "redundant-else,no-such-rule"} {
		if report, err := by(name); err == nil {
			t.Errorf("%s gives %+v and no error", name, report)
		}
	}
}

func TestAFindingKeepsItsIdWhenOtherLinesMove(t *testing.T) {
	root, _ := sourceProject(t, map[string]string{"app/Sinful.php": sinfulPHP})
	before, _ := checked(t, root, "")
	if err := os.WriteFile(filepath.Join(root, "app", "Sinful.php"), []byte(strings.Replace(sinfulPHP, "<?php\n", "<?php\n\n\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	after, _ := checked(t, root, "")

	if len(before.Findings) == 0 || len(before.Findings) != len(after.Findings) {
		t.Fatalf("%+v became %+v", before.Findings, after.Findings)
	}
	ids := map[string]bool{}
	for at, found := range before.Findings {
		if found.ID == "" || ids[found.ID] || found.ID != after.Findings[at].ID || found.Line == after.Findings[at].Line {
			t.Errorf("%+v became %+v", found, after.Findings[at])
		}
		ids[found.ID] = true
	}
}

func TestOnlyAWholeCheckLeavesItsReportForTheTools(t *testing.T) {
	root, _ := sourceProject(t, map[string]string{"app/Sinful.php": sinfulPHP})
	kept := filepath.Join(t.TempDir(), "report.json")
	t.Setenv("REPORT", kept)

	checked(t, root, `[{"path": "app/Sinful.php"}]`)
	if _, err := os.Stat(kept); err == nil {
		t.Error("a check of changed files left its report")
	}
	whole, _ := checked(t, root, "")
	var left sourceReport
	raw, err := os.ReadFile(kept)
	if err != nil || json.Unmarshal(raw, &left) != nil || len(left.Findings) == 0 || !slices.Equal(left.Findings, whole.Findings) {
		t.Errorf("the whole check left %s, %v", raw, err)
	}
}
