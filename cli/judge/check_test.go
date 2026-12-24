package judge

import (
	"bytes"
	"encoding/json"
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
	if !strings.HasPrefix(said.String(), "\x1b]9;4;3;0\x07") || !strings.HasSuffix(said.String(), "\x1b]9;4;0;0\x07") {
		t.Errorf("the signal does not open and close the run: %q", said.String())
	}
	if !strings.Contains(said.String(), "Reading 1 file\n") || !strings.Contains(said.String(), "Judging by ") {
		t.Errorf("the phases are not named: %q", said.String())
	}
}
