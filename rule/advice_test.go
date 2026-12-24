package rule

import "testing"

func TestAPipelineSaysWhatItKnowsOfAFindingAndTheGroupsItIsIn(t *testing.T) {
	probe := parsed(t, written(`"find": {"from": "handler", "as": "h", "pipeline": [{"expand": ["list", "one", "two", "one"]}, {"emit": "$h", "group": "$row", "advice": ["concat", "say ", "$row"]}]}`))
	found := probe.Find(expected(t, "bare-except-pass", "python"))
	if len(found) != 1 {
		t.Fatalf("a node emitted three times is found %d times, want once", len(found))
	}
	if keys := probe.GroupKeys(found[0]); len(keys) != 2 || keys[0] == keys[1] {
		t.Errorf("the finding is in the groups %v, want two", keys)
	}
	if advice := probe.AdviceFor(found[0]); advice != "say one · say two" {
		t.Errorf("the finding is advised %q", advice)
	}
	if again := FindRemembering(probe, expected(t, "bare-except-pass", "python")); len(again) != 1 || probe.AdviceFor(again[0]) != "say one · say two" {
		t.Errorf("another reading of the same file finds %d places and does not say the same", len(again))
	}
}
