package judge

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/jessegall/code-commandments/cli"
)

const cleanPHP = "<?php\n\ndeclare(strict_types=1);\n\nnamespace App;\n\nfinal class Clean\n{\n}\n"

// sinfulPHP sins on line 11, in an else after a branch that already returned.
const sinfulPHP = `<?php

declare(strict_types=1);

namespace App;

final class Sinful extends \Vendor\Missing
{
    public function label(bool $isOpen): string
    {
        if ($isOpen) {
            return 'open';
        } else {
            return 'closed';
        }
    }
}
`

// sourceProject is a project whose autoloader leaves a file behind when anything runs it.
func sourceProject(t *testing.T, files map[string]string) (root, loaded string) {
	t.Helper()
	root = t.TempDir()
	loaded = filepath.Join(root, "autoloader-ran")
	written := map[string]string{
		"composer.json":       `{"require": {"vendor/missing": "^1.0"}, "autoload": {"psr-4": {"App\\": "app/"}}}`,
		"vendor/autoload.php": "<?php file_put_contents(" + `'` + loaded + `'` + ", 'ran');\n",
	}
	for path, contents := range files {
		written[path] = contents
	}
	for path, contents := range written {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return root, loaded
}

func checkedSource(t *testing.T, root, changes string) (sourceReport, int) {
	t.Helper()
	named := filepath.Join(t.TempDir(), "changes.json")
	if err := os.WriteFile(named, []byte(changes), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	code, err := SourceOnly{Version: "test"}.Run(cli.InputOf("check-source", root, "--changes="+named), cli.Console{Out: &out, Err: &errs})
	if err != nil {
		t.Fatalf("%v\n%s", err, errs.String())
	}
	var report sourceReport
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("the report is no JSON: %v\n%s", err, out.String())
	}

	return report, code
}

func TestSourceOnlyNeverRunsTheProjectsAutoloader(t *testing.T) {
	root, loaded := sourceProject(t, map[string]string{"app/Sinful.php": sinfulPHP})

	report, code := checkedSource(t, root, `[{"path": "app/Sinful.php"}]`)

	if _, err := os.Stat(loaded); !os.IsNotExist(err) {
		t.Fatal("the project's autoloader ran")
	}
	if code != 0 || report.Outcome != sourceFindings || !report.Complete {
		t.Fatalf("answered %d with %+v", code, report)
	}
	if len(report.Findings) == 0 || report.Findings[0].Path != "app/Sinful.php" {
		t.Errorf("no finding in the file: %+v", report.Findings)
	}
	if len(report.Rules.Checked) == 0 || len(report.Rules.Skipped) == 0 {
		t.Errorf("the findings stand without the rules checked and skipped: %+v", report.Rules)
	}
}

func TestSourceOnlyReportsACleanRunInFull(t *testing.T) {
	root, _ := sourceProject(t, map[string]string{"app/Clean.php": cleanPHP})

	report, code := checkedSource(t, root, `[{"path": "app/Clean.php"}]`)

	if code != 0 || report.Outcome != sourcePassed || !report.Complete || report.Version != sourceReportVersion {
		t.Fatalf("answered %d with %+v", code, report)
	}
	if !slices.Equal(report.Files.Checked, []string{"app/Clean.php"}) || len(report.Rules.Checked) == 0 {
		t.Errorf("a clean run does not say what it checked: %+v", report)
	}
}

func TestSourceOnlyKeepsToTheChangedLines(t *testing.T) {
	root, _ := sourceProject(t, map[string]string{"app/Sinful.php": sinfulPHP})

	report, _ := checkedSource(t, root, `[{"path": "app/Sinful.php", "lines": [[1, 3]]}]`)

	if len(report.Findings) != 0 || report.Outcome != sourcePassed {
		t.Errorf("a finding outside the changed lines is reported: %+v", report.Findings)
	}
}

func TestSourceOnlyIsIncompleteWhenAFileCannotBeChecked(t *testing.T) {
	root, _ := sourceProject(t, map[string]string{"app/Clean.php": cleanPHP, "app/Broken.php": "<?php\n\nclass {{\n"})
	outside := filepath.Join(t.TempDir(), "Outside.php")
	if err := os.WriteFile(outside, []byte(cleanPHP), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "app/Link.php")); err != nil {
		t.Fatal(err)
	}

	report, code := checkedSource(t, root, `[{"path": "app/Clean.php"}, {"path": "app/Broken.php"}, {"path": "app/Gone.php"},
		{"path": "../Outside.php"}, {"path": "app/Link.php"}, {"path": "web/app.ts"}]`)

	if code != aRuleCouldNotRun || report.Outcome != sourceIncomplete || report.Complete {
		t.Fatalf("answered %d with %+v", code, report)
	}
	reasons := map[string]string{}
	for _, file := range report.Files.Unchecked {
		reasons[file.Path] = file.Reason
	}
	for path, reason := range map[string]string{
		"app/Broken.php": fileUnreadable, "app/Gone.php": fileMissing, "../Outside.php": fileOutside,
		"app/Link.php": fileOutside, "web/app.ts": fileNotPHP,
	} {
		if reasons[path] != reason {
			t.Errorf("%s is unchecked for %q, not %q", path, reasons[path], reason)
		}
	}
}

func TestSourceOnlyIsIncompleteWhenARuleFailed(t *testing.T) {
	report := sourceReport{Rules: sourceRules{Skipped: []skippedRule{{"a", packageNotRequired}}}}.settled()
	if report.Outcome != sourcePassed {
		t.Errorf("a rule the mode leaves out makes the run %s", report.Outcome)
	}

	report.Rules.Skipped = append(report.Rules.Skipped, skippedRule{"b", ruleFailed})
	if report = report.settled(); report.Outcome != sourceIncomplete {
		t.Errorf("a failed rule leaves the run %s", report.Outcome)
	}
}
