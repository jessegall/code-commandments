package rule

import "testing"

// A saved answer may only be served for the same rules with the same settings.
func TestWhatAnswersStandOnChangesWithARuleAndWithASetting(t *testing.T) {
	first := parsed(t, written(`"find": {"select": "type", "as": "t", "where": ["=", "$t.name", "Builder"], "emit": "$t"}`))
	other := parsed(t, written(`"find": {"select": "type", "as": "t", "where": ["=", "$t.name", "Cart"], "emit": "$t"}`))
	set := first
	set.set = map[string]any{"limit": 3}

	stands := map[string]string{}
	for name, asked := range map[string][]Detector{"first": {first}, "other": {other}, "both": {first, other}, "set": {set}} {
		held := AnswersStandOn(asked)
		if held == "" {
			t.Fatalf("%s: answers stand on nothing", name)
		}
		if same, met := stands[held]; met {
			t.Errorf("%s and %s share their answers", name, same)
		}
		stands[held] = name
	}
	if AnswersStandOn([]Detector{first}) != AnswersStandOn([]Detector{first}) {
		t.Error("the same rule stands on something else a second time")
	}
}
