package main

import (
	"encoding/json"
	"regexp"
	"slices"
	"testing"
)

// journalWords are the words of JSON Schema the journal reads in the input of a tool; it refuses a plugin that uses another.
var journalWords = []string{"type", "description", "enum", "default", "properties", "required", "items", "additionalProperties", "minimum", "maximum", "minLength", "maxLength", "minItems", "maxItems"}

var journalField = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]{0,63}$`)

func TestTheInputOfEveryJournalToolIsWrittenInWordsTheJournalReads(t *testing.T) {
	tools := readJournalManifest(t).Tools
	if len(tools) != 2 {
		t.Fatalf("the manifest names %d tools, want 2", len(tools))
	}
	for _, tool := range tools {
		if tool.ID == "" || tool.Title == "" || tool.Description == "" || len(tool.Command) == 0 || tool.Runs != runsAsProcess && tool.Runs != runsNow {
			t.Errorf("%q does not say what it is and how it runs: %+v", tool.ID, tool)
		}
		raw, err := json.Marshal(tool.Input)
		if err != nil {
			t.Fatal(err)
		}
		var input map[string]any
		if err := json.Unmarshal(raw, &input); err != nil {
			t.Fatal(err)
		}
		readsAsJournalInput(t, tool.ID, input)
		if _, named := tool.Input.Properties[tool.Files]; tool.Files != "" && !named {
			t.Errorf("%s reads its files from %q, which its input does not have", tool.ID, tool.Files)
		}
	}
}

func readsAsJournalInput(t *testing.T, at string, input map[string]any) {
	t.Helper()
	for word := range input {
		if !slices.Contains(journalWords, word) {
			t.Errorf("%s uses %q, which the journal refuses", at, word)
		}
	}
	kind, isOne := input["type"].(string)
	if !isOne {
		t.Errorf("%s has no single type", at)
	}
	properties, _ := input["properties"].(map[string]any)
	if kind == "object" && len(properties) == 0 {
		t.Errorf("%s is an object without a field", at)
	}
	for name, field := range properties {
		if !journalField.MatchString(name) {
			t.Errorf("%s names a field %q", at, name)
		}
		readsAsJournalInput(t, at+"."+name, field.(map[string]any))
	}
	required, _ := input["required"].([]any)
	for _, name := range required {
		if _, held := properties[name.(string)]; !held {
			t.Errorf("%s requires %q, which it does not have", at, name)
		}
	}
	if kind != "array" {
		return
	}
	items, hasItems := input["items"].(map[string]any)
	if !hasItems {
		t.Errorf("%s is a list and does not say of what", at)

		return
	}
	readsAsJournalInput(t, at+"[]", items)
}
