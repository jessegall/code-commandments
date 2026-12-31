package dashboard

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/cli"
)

func drawnFrom(t *testing.T, scan string) map[string]any {
	t.Helper()
	file := filepath.Join(t.TempDir(), "input.json")
	if err := os.WriteFile(file, []byte(scan), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if _, err := (ProjectCommand{}).Run(cli.InputOf("dashboard", file), cli.Console{Out: &out, Err: &out}); err != nil {
		t.Fatal(err)
	}
	printed := out.String()
	if len(printed) > 1_000_000 {
		t.Fatalf("the dashboard is %d bytes, more than the journal takes", len(printed))
	}
	var drawn map[string]any
	if err := json.Unmarshal([]byte(printed), &drawn); err != nil {
		t.Fatal(err)
	}

	return drawn
}

func TestTheDashboardOfAProjectShowsItsNewestScan(t *testing.T) {
	drawn := drawnFrom(t, `{"project": "Shop", "check": {"files": 12, "findings": [
		{"rule": "ternary-work", "path": "app/Till.php", "line": 9, "text": "a", "isNew": true},
		{"rule": "ternary-work", "path": "app/Till.php", "line": 3, "text": "b", "isNew": false},
		{"rule": "our-own-rule", "path": "app/Desk.php", "line": 1, "text": "c", "isNew": false}
	]}, "kept": {}}`)
	if kept := drawn["keep"].(map[string]any)["sins"]; kept != 3.0 {
		t.Errorf("it keeps %v sins, want 3", kept)
	}
	pages := drawn["pages"].(map[string]any)
	for name, places := range map[string]int{"sin/ternary-work": 2, "sin/our-own-rule": 1} {
		sin := pages[name].(map[string]any)
		blocks := sin["blocks"].([]any)
		if rows := blocks[len(blocks)-1].(map[string]any)["rows"].([]any); len(rows) != places || sin["parent"] != "overview" {
			t.Errorf("%s shows %d places below %v", name, len(rows), sin["parent"])
		}
	}
}

func TestTheDashboardWritesCountsAndNamesAsTheJournalDoes(t *testing.T) {
	written, _ := json.Marshal(drawnFrom(t, `{"check": {"files": 1234567, "findings": [
		{"rule": "LineWidthDetector", "path": "app/Till.php", "line": 9, "text": "a", "isNew": true}
	]}}`))
	for _, want := range []string{`"of 1,234,567 files"`, `"label":"line-width"`, `"title":"line-width"`} {
		if !strings.Contains(string(written), want) {
			t.Errorf("%s is missing in %s", want, written)
		}
	}
}

func TestAProjectWithoutAScanSaysSo(t *testing.T) {
	written, _ := json.Marshal(drawnFrom(t, `{"project": "Shop", "check": null, "kept": {}}`))
	if !strings.Contains(string(written), "No scan yet") {
		t.Errorf("it shows %s", written)
	}
}

func TestTheLargestScanFitsInTheDashboard(t *testing.T) {
	var found []string
	for i := range 20_000 {
		found = append(found, fmt.Sprintf(`{"rule": "rule-%d", "path": "app/%s/File%d.php", "line": %d, "text": "%s", "isNew": true}`, i%300, strings.Repeat("folder/", 12), i, i, strings.Repeat("word ", 90)))
	}
	drawnFrom(t, `{"check": {"files": 20000, "findings": [`+strings.Join(found, ",")+`]}}`)
}
