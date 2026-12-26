package render_test

import (
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/catalog"
	_ "github.com/jessegall/code-commandments/registry"
	"github.com/jessegall/code-commandments/rule"
	"github.com/jessegall/code-commandments/skill/render"
)

func TestTheRuleBookDescribesEveryRuleOfTheLanguagesAsked(t *testing.T) {
	book := render.RuleBookOf(catalog.Engines...)
	for _, detector := range rule.All() {
		name := detector.Sin().Definition().Name
		described, held := book.Rules[name]
		if !held {
			t.Errorf("%s is not described", name)
			continue
		}
		if described.Name == "" || !strings.HasSuffix(described.Meaning, ".") || !strings.HasSuffix(described.Repair, ".") || strings.HasSuffix(described.Meaning, "..") {
			t.Errorf("%s does not say what it means and how it is repaired: %+v", name, described)
		}
		if book.Skills[described.Skill] == "" {
			t.Errorf("%s names the skill %q, which has no title", name, described.Skill)
		}
		if (described.Wrong == "") != (described.Right == "") {
			t.Errorf("%s shows half an example: %+v", name, described)
		}
		if strings.Contains(described.Wrong+described.Right, "```") {
			t.Errorf("%s shows more than its code: %+v", name, described)
		}
	}
	for id, title := range map[string]string{
		"commandments-shared-tell-dont-ask":        "Tell, don't ask",
		"commandments-shared-behaviour-per-method": "Behaviour per method",
		"commandments-php-spatie-data-hydration":   "Spatie data hydration",
	} {
		if book.Skills[id] != title {
			t.Errorf("%s is titled %q, not %q", id, book.Skills[id], title)
		}
	}
	if _, held := render.RuleBookOf(catalog.PHP).Rules["prop-mutation"]; held {
		t.Error("a rule for Vue alone is described for PHP")
	}
}

func TestTheRuleBookShowsTheExampleOfASharedSectionAndOfOneLanguage(t *testing.T) {
	rules := render.RuleBookOf(catalog.PHP).Rules
	if ladder := rules["if-else-ladder"]; ladder.Name != "If else ladder" || !strings.HasPrefix(ladder.Wrong, "if (status == \"draft\") {") || ladder.Right == "" {
		t.Errorf("the ladder is described as %+v", ladder)
	}
	if compared := rules["compare-self"]; !strings.HasPrefix(compared.Wrong, "if ($order->status === OrderStatus::Paid)") || !strings.HasPrefix(compared.Right, "if ($order->status->is(") {
		t.Errorf("the comparison is described as %+v", compared)
	}
}
