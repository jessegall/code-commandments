package rules_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/jessegall/code-commandments/rule"
	"github.com/jessegall/code-commandments/rules"
	"github.com/jessegall/code-commandments/skill"
)

func TestInstalledRulesAllLoad(t *testing.T) {
	if problems := rules.Problems(); len(problems) != 0 {
		t.Errorf("installed rules the loader refused: %v", problems)
	}
	if len(rules.Sources()) < 3 {
		t.Errorf("the catalogue holds %d rules", len(rules.Sources()))
	}
}

func TestInstalledRuleIsRegisteredUnderItsNameAliasesAndSkill(t *testing.T) {
	for _, detector := range rule.All() {
		sin := detector.Sin().Definition()
		if sin.Name != "namespace-cycle" {
			continue
		}
		if !slices.Contains(sin.Formerly, "python-namespace-cycle") || sin.Skill == nil || sin.Skill.Definition().Slug != "shared/dependencies" {
			t.Errorf("namespace-cycle is registered with aliases %v and skill %v", sin.Formerly, sin.Skill)
		}

		return
	}
	t.Errorf("no detector is registered for namespace-cycle")
}

func TestOverrideFileReplacesTheEmbeddedRuleAndRemovingItRestoresIt(t *testing.T) {
	folder := t.TempDir()
	written, err := rules.Export(folder)
	if err != nil || written < 3 {
		t.Fatalf("export wrote %d files: %v", written, err)
	}
	key := func(library rule.Library) string {
		for _, each := range library.Rules {
			if each.Sin().Definition().Name == "data-clump" {
				return each.CacheKey()
			}
		}

		return ""
	}
	embedded := key(rules.LoadFrom(""))
	if exported := key(rules.LoadFrom(folder)); exported != embedded {
		t.Errorf("the exported catalogue reads otherwise than the embedded one")
	}
	path := filepath.Join(folder, "shared-value-objects", "data-clump.json")
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var edited map[string]any
	if err := json.Unmarshal(text, &edited); err != nil {
		t.Fatal(err)
	}
	pipeline := edited["find"].(map[string]any)["pipeline"].([]any)
	pipeline[2].(map[string]any)["where"].([]any)[2] = 4
	rewritten, _ := json.Marshal(edited)
	if err := os.WriteFile(path, rewritten, 0o644); err != nil {
		t.Fatal(err)
	}
	if changed := key(rules.LoadFrom(folder)); changed == embedded || changed == "" {
		t.Errorf("the edited override does not change the rule")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if restored := key(rules.LoadFrom(folder)); restored != embedded {
		t.Errorf("removing the override does not restore the embedded rule")
	}
}

func TestAnInstalledRulesFolderIsTheWholeCatalogueSoARemovedRuleIsGone(t *testing.T) {
	folder := t.TempDir()
	if _, err := rules.Export(folder); err != nil {
		t.Fatal(err)
	}
	named := func(library rule.Library) bool {
		return slices.ContainsFunc(library.Rules, func(each rule.Rule) bool { return each.Sin().Definition().Name == "data-clump" })
	}
	if !named(rules.LoadInstalled(folder)) {
		t.Fatalf("the installed folder does not hold data-clump before it is removed")
	}
	if err := os.Remove(filepath.Join(folder, "shared-value-objects", "data-clump.json")); err != nil {
		t.Fatal(err)
	}
	if named(rules.LoadInstalled(folder)) {
		t.Errorf("a rule removed from the installed folder is still read from the embedded catalogue")
	}
	if !named(rules.LoadInstalled(t.TempDir())) {
		t.Errorf("a folder that holds no catalogue does not fall back to the embedded rules")
	}
}

func TestTheDocumentsNameNoUnpublishedRule(t *testing.T) {
	published := map[string]bool{}
	for _, sin := range rules.Sins() {
		published[sin.Definition().Name] = true
	}
	described := rule.Describe(rules.Sources(), skill.Slugged)
	for _, each := range described {
		if each.Unpublished && published[each.Sin.Definition().Name] {
			t.Errorf("%s is unpublished, yet the documents name it", each.Sin.Definition().Name)
		}
	}
	if len(rules.Named()) != len(described) {
		t.Errorf("a marker is checked against %d names of %d rule files", len(rules.Named()), len(described))
	}
}

func TestAProjectsOwnRulesAreReadAgainstTheInstalledOnesWithoutReadingThoseAgain(t *testing.T) {
	const own = `{"$schema":"commandments:generic-rule/v2","engine":"php","sin":{"name":"%s","skill":"shared/flow","description":"d"},"find":{"select":"if","as":"s","where":%s}}`
	source := func(name, sin, where string) rule.Source {
		return rule.Source{Origin: rule.Project, Path: ".commandments/custom/" + name + ".json", Text: fmt.Appendf(nil, own, sin, where)}
	}
	sources := []rule.Source{
		source("Calls", "calls-a-shared-definition", `["tree.nullish","$s"]`),
		source("Taken", "redundant-else", `["exists","$s"]`),
	}

	whole := rule.Load(append(rules.Sources(), sources...), skill.Slugged)
	var read rule.Library
	taken := testing.AllocsPerRun(1, func() { read = rules.With(sources, skill.Slugged) })
	again := testing.AllocsPerRun(1, func() { rule.Load(rules.Sources(), skill.Slugged) })

	if len(read.Rules) != len(whole.Rules) || read.Rules[len(read.Rules)-1].Name() != whole.Rules[len(whole.Rules)-1].Name() {
		t.Errorf("read against the installed rules a project has %d rules, and %d read whole", len(read.Rules), len(whole.Rules))
	}
	if len(read.Problems) != len(whole.Problems) || read.Problems[len(read.Problems)-1].Error() != whole.Problems[len(whole.Problems)-1].Error() {
		t.Errorf("the refused rule is reported as %v, and read whole as %v", read.Problems, whole.Problems)
	}
	if taken*10 > again {
		t.Errorf("reading two rules of a project took %.0f allocations, where reading every installed rule takes %.0f", taken, again)
	}
	if len(rules.With(nil, skill.Slugged).Rules) != len(whole.Rules)-1 {
		t.Error("a project's rules stayed among the installed ones")
	}
}

func TestAProjectThatDropsRulesFromItsLibraryLeavesTheInstalledOnes(t *testing.T) {
	before := len(rules.Unpublished())
	library := rules.With(nil, skill.Slugged)
	clear(library.Rules)

	if after := len(rules.Unpublished()); before == 0 || after != before {
		t.Errorf("a project that cleared its own library left %d unpublished rules installed, of %d", after, before)
	}
}
