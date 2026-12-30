package judge

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/engine"
	"github.com/jessegall/code-commandments/engine/php"
	"github.com/jessegall/code-commandments/rule"
	"github.com/jessegall/code-commandments/rules"
)

func TestAFindingNamesTheOtherPlacesOfItsGroupsAlsoFromMemory(t *testing.T) {
	root := t.TempDir()
	steps := func(names ...string) string {
		body := ""
		for _, name := range names {
			body += "        $ledger->" + name + "();\n"
		}

		return body
	}
	for name, source := range map[string]string{
		"Ledger.php": "<?php\n\nnamespace Shop;\n\nfinal class Ledger\n{\n    public function open(): void {}\n    public function sum(): void {}\n    public function mark(): void {}\n    public function seal(): void {}\n    public function post(): void {}\n    public function file(): void {}\n}\n",
		"Close.php":  "<?php\n\nnamespace Shop;\n\nfinal class Close\n{\n    public function run(Ledger $ledger): void\n    {\n" + steps("open", "sum", "mark", "seal") + "    }\n}\n",
		"Full.php":   "<?php\n\nnamespace Shop;\n\nfinal class Full\n{\n    public function handle(Ledger $ledger): void\n    {\n" + steps("open", "sum", "mark", "seal", "post") + "    }\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	shipped := slices.Concat(rules.Of(catalog.PHP), rules.Unpublished())
	twins := shipped[slices.IndexFunc(shipped, func(detector rule.Detector) bool { return detector.Sin().Definition().Name == "divergent-twin" })]
	named := func() string {
		codebase, err := php.Here().Scan(root)
		if err != nil {
			t.Fatal(err)
		}
		var said []string
		for _, finding := range Run([]Task{{twins, codebase}}, 1, cli.NewProgress(io.Discard), io.Discard).Findings {
			for _, twin := range finding.Twins {
				said = append(said, filepath.Base(finding.File)+" with "+filepath.Base(twin)+": "+finding.Advice)
			}
		}
		slices.Sort(said)

		return strings.Join(said, "\n")
	}
	const missing = "only Full.handle() takes Ledger.post(); Close.run() does not"
	want := "Close.php with Full.php:7: " + missing + "\nFull.php with Close.php:7: " + missing
	if read := named(); read != want {
		t.Errorf("read from the source, the findings name %q, want %q", read, want)
	}
	before := engine.Counted().Judged
	if recalled := named(); recalled != want {
		t.Errorf("read from memory, the findings name %q, want %q", recalled, want)
	}
	if engine.Counted().Judged != before {
		t.Error("the second read asked the rule again, so it says nothing of the memory")
	}
}
