package judge

import (
	"bytes"
	"path/filepath"
	"slices"
	"testing"

	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/scan"
	"github.com/jessegall/code-commandments/cli/source"
	"github.com/jessegall/code-commandments/contract"
	"github.com/jessegall/code-commandments/engine"
)

// readFor judges the arguments in the project and returns the files of the last read, relative to the project: what
// the run read to answer them.
func readFor(t *testing.T, project string, args ...string) []string {
	t.Helper()
	chdir(t, project)

	var last []string
	command := Command{Reading: func(sources scan.Sources) (*engine.Codebase, error) {
		last = nil
		for _, file := range sources.Files(source.Languages...) {
			relative, err := filepath.Rel(project, file)
			if err != nil {
				t.Fatal(err)
			}
			last = append(last, filepath.ToSlash(relative))
		}

		return sources.Load()
	}}

	var out, errs bytes.Buffer
	if _, err := command.Run(cli.InputOf("judge", append(args, "--no-checklist", "--parallel=1")...), cli.Console{Out: &out, Err: &errs}); err != nil {
		t.Fatalf("%v\n%s%s", err, out.String(), errs.String())
	}
	slices.Sort(last)
	if len(last) == 0 {
		t.Logf("the run read nothing:\n%s%s", out.String(), errs.String())
	}

	return last
}

// aShop is a TypeScript project in which cart reads prices and orders reads neither, with one project rule of the given
// find.
func aShop(t *testing.T, name, detector, where string) string {
	t.Helper()
	project := t.TempDir()
	writeInto(t, project, "tsconfig.json", `{"compilerOptions": {"strict": true, "module": "esnext", "moduleResolution": "bundler"}, "include": ["src"]}`)
	writeInto(t, project, "src/prices.ts", "export function price(): number {\n  return 3\n}\n")
	writeInto(t, project, "src/cart.ts", "import { price } from './prices'\n\nexport function total(): number {\n  return price() * 2\n}\n")
	writeInto(t, project, "src/orders.ts", "export function count(): number {\n  return String('orders').length\n}\n")
	writeInto(t, project, ".commandments/config.json", `{"paths": ["src"], "detectors": ["`+detector+`"]}`)
	writeInto(t, project, ".commandments/custom/"+detector+".json", `{"$schema": "commandments:generic-rule/v2", "engine": ["typescript"], "sin": {"name": "`+name+
		`", "description": "a test rule", "skill": "shared/flow"}, "find": {"select": "call", "as": "c", "where": `+where+`, "emit": "$c"}}`)
	inGit(t, project, "init", "-q", "-b", "main")

	return project
}

// A changed file judged by a rule that resolves a call to its declaration reads that file and the files its tree read,
// never the rest of the tree: cart.ts reads prices.ts, and orders.ts is left alone.
func TestAChangedFileWithADeclarationRuleReadsOnlyItAndWhatItRead(t *testing.T) {
	project := aShop(t, "reads-a-declaration", "ReadsADeclarationDetector", `["exists", ["declarationOf", "$c"]]`)

	read := readFor(t, project, "src/cart.ts", "--sin=reads-a-declaration")
	if slices.Contains(read, "src/orders.ts") {
		t.Errorf("a rule that reads only what cart.ts read had the whole tree read: %v", read)
	}
	if !slices.Contains(read, "src/cart.ts") || !slices.Contains(read, "src/prices.ts") {
		t.Errorf("the run read %v, not cart.ts and prices.ts, which it reads", read)
	}
}

// A rule whose answer can turn on any file of the tree, such as one asking who refers to a call, still reads the whole
// path when only one file is judged.
func TestATreeStandingRuleStillReadsTheWholePath(t *testing.T) {
	project := aShop(t, "reads-its-referrers", "ReadsItsReferrersDetector", `["exists", ["referrers", "$c"]]`)

	read := readFor(t, project, "src/cart.ts", "--sin=reads-its-referrers")
	if !slices.Equal(read, []string{"src/cart.ts", "src/orders.ts", "src/prices.ts"}) {
		t.Errorf("a rule standing on the whole tree read %v, not every file of it", read)
	}
}

// A rule that reads only its own file reads the judged file alone.
func TestAOneFileRuleReadsTheJudgedFileAlone(t *testing.T) {
	project := aShop(t, "reads-its-own-file", "ReadsItsOwnFileDetector", `true`)

	if read := readFor(t, project, "src/cart.ts", "--sin=reads-its-own-file"); !slices.Equal(read, []string{"src/cart.ts"}) {
		t.Errorf("a rule that reads only its own file read %v", read)
	}
}

// A judged file whose bridge does not name the files its tree read may have read any of them, so a rule that reads
// across files has every file read for it; a file whose bridge names its reads has those alone.
func TestAFileWhoseBridgeNamesNoReadsHasEveryFileRead(t *testing.T) {
	streamOf := func(namesReads bool) *contract.Stream {
		return &contract.Stream{Header: contract.Header{Bridge: contract.Bridge{Reads: namesReads}}, Files: []*contract.File{
			{Path: "src/cart.ts", Reads: []string{"src/prices.ts"}}, {Path: "src/prices.ts"}, {Path: "src/orders.ts"},
		}}
	}
	cart := func(path string) bool { return path == "src/cart.ts" }

	named := readByTargetsOr(engine.New(nil, streamOf(true)), cart)
	if !named("src/prices.ts") || named("src/orders.ts") {
		t.Errorf("a file whose bridge names its reads did not have exactly those read")
	}

	unnamed := readByTargetsOr(engine.New(nil, streamOf(false)), cart)
	if !unnamed("src/orders.ts") {
		t.Errorf("a file whose bridge names no reads left orders.ts unread, which it may have read")
	}
}
