package rule

import (
	"strings"
	"testing"
)

func TestOrderAsksTheCheaperOperandFirstAndKeepsACaseAsWritten(t *testing.T) {
	read, err := Parse("probe", written(`"find":{"select":"handler","as":"site","where":["and",["some",["ownDescendants","$site"],"d",["=","$d.kind","throw"]],["exists","$site.body"],["case","$site.kind",{"handler":true},["exists","$site.filter"]]]}`), anySkill)
	if err != nil {
		t.Fatal(err)
	}
	where := *compiled(read.read).Find.Where
	if where.Operands[0].Operator != "exists" || where.Operands[2].Operator != "some" {
		t.Errorf("the conjunction is asked as %s, %s, %s", where.Operands[0].Operator, where.Operands[1].Operator, where.Operands[2].Operator)
	}
	if arms := where.Operands[1]; arms.Operator != "case" || !arms.Operands[1].IsArms() || arms.Operands[2].Operator != "exists" {
		t.Errorf("the case is reordered: %v", arms.Written())
	}
}

func TestOrderTurnedOffAsksTheRuleAsWritten(t *testing.T) {
	t.Setenv("COMMANDMENTS_RULE_PASSES_OFF", "order")
	read, err := Parse("probe", written(`"find":{"select":"handler","as":"site","where":["and",["some",["ownDescendants","$site"],"d",true],["exists","$site.body"]]}`), anySkill)
	if err != nil {
		t.Fatal(err)
	}
	if first := compiled(read.read).Find.Where.Operands[0].Operator; first != "some" {
		t.Errorf("with ordering off the conjunction starts with %s", first)
	}
}

func TestCacheKeyChangesWithAComposedDefinition(t *testing.T) {
	rule := func(threshold string) Rule {
		read, err := Parse("probe", written(`"definitions":{"wide":{"args":["f"],"expr":[">=",["count","$f.caughtTypes"],`+threshold+`]}},"find":{"select":"handler","as":"site","where":["wide","$site"]}`), anySkill)
		if err != nil {
			t.Fatal(err)
		}

		return read
	}
	if rule("2").CacheKey() == rule("3").CacheKey() {
		t.Errorf("editing the definition the rule calls keeps its cache key")
	}
	if rule("2").CacheKey() != rule("2").CacheKey() {
		t.Errorf("the same rule gets two cache keys")
	}
	if !strings.HasPrefix(rule("2").CacheKey(), rule("2").CacheKey()[:8]) {
		t.Errorf("the cache key is not stable")
	}
}

func TestOrderCountsWhatADefinitionCallsThroughAnother(t *testing.T) {
	read, err := Parse("probe", written(`"definitions":{"walks":{"args":["n"],"expr":["some",["ownDescendants","$n"],"d",["=","$d.kind","throw"]]},"through":{"args":["n"],"expr":["walks","$n"]}},"find":{"select":"handler","as":"site","where":["and",["through","$site"],["and",["exists","$site.body"],["exists","$site.filter"],["exists","$site.parent"]]]}`), anySkill)
	if err != nil {
		t.Fatal(err)
	}
	if first := compiled(read.read).Find.Where.Operands[0].Operator; first != "and" {
		t.Errorf("the conjunction starts with %s, which walks the whole handler through two definitions", first)
	}
}

func TestOnlyAQuestionThatReadsNothingButTheFileIsAskedOnceAFile(t *testing.T) {
	for question, ofTheFile := range map[string]bool{
		`["not","$site.file.test"]`:                                            true,
		`["matchesText","$site.file.path","src/.*"]`:                           true,
		`["inTests","$site"]`:                                                  true,
		`["under","$site.file.path"]`:                                          true,
		`["case","$site.file.language",{"php":true},false]`:                    true,
		`["exists","$site.body"]`:                                              false,
		`["named","$site"]`:                                                    false,
		`["=","$site.file.path","$site.name"]`:                                 false,
		`["exists","$site"]`:                                                   false,
		`["case","$site.file.language",{"php":["exists","$site.body"]},false]`: false,
	} {
		read, err := Parse("probe", written(`"definitions":{"inTests":{"args":["n"],"expr":["under","$n.file.path"]},"under":{"args":["p"],"expr":["startsWith","$p","tests/"]},"named":{"args":["n"],"expr":["and","$n.file.test",["exists","$n.name"]]}},"find":{"select":"handler","as":"site","where":["and",["exists","$site.filter"],`+question+`]}`), anySkill)
		if err != nil {
			t.Fatalf("%s: %v", question, err)
		}
		if found := len(compiled(read.read).ofTheFile) == 1; found != ofTheFile {
			t.Errorf("%s is asked once a file: %v, want %v", question, found, ofTheFile)
		}
	}
}

func TestReadingABoundNameTakesNoMemory(t *testing.T) {
	bound := bindings{}.with("site", known("outer")).with("each", known("inner"))
	if taken := testing.AllocsPerRun(100, func() { bound.lookup("site") }); taken != 0 {
		t.Errorf("reading one name put %v things on the heap, and a rule reads names millions of times", taken)
	}
}

func TestAChoiceOfWholeWordsIsComparedAndMatchesWhatItsPatternMatches(t *testing.T) {
	for pattern, isWords := range map[string]bool{"^(map|filter)$": true, "^use$": true, "^(map|)$": true, "^use": false, "^(a|b.)$": false, "^a|b$": false} {
		held, err := compiledPattern(pattern)
		if err != nil {
			t.Fatal(err)
		}
		if (held.words != nil) != isWords {
			t.Errorf("%s is compared as words: %v, want %v", pattern, held.words != nil, isWords)
		}
		for _, text := range []string{"", "map", "filter", "maps", "use", "user", "a", "b", "bc", "map\n", "map|filter"} {
			if held.matches(text) != held.pattern.MatchString(text) {
				t.Errorf("%s answers %v for %q, unlike the pattern", pattern, held.matches(text), text)
			}
		}
	}
}
