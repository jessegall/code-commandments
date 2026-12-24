package main

// How the journal runs a tool: as a process that streams what it does, or at once.
const (
	runsAsProcess = "process"
	runsNow       = "now"
)

// journalTool is a tool the plugin gives to agents: what it is for, what it takes, and the command the journal runs.
type journalTool struct {
	ID          string       `json:"id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Input       journalInput `json:"input"`
	Runs        string       `json:"runs"`
	// Files names the input field that holds the files the tool reads: it is handed those and no other.
	Files   string   `json:"files,omitempty"`
	Command []string `json:"command"`
}

// journalInput is one field of what a tool takes, in the part of JSON Schema the journal reads.
type journalInput struct {
	Type        string                  `json:"type"`
	Description string                  `json:"description,omitempty"`
	Enum        []string                `json:"enum,omitempty"`
	Default     string                  `json:"default,omitempty"`
	Properties  map[string]journalInput `json:"properties,omitempty"`
	Required    []string                `json:"required,omitempty"`
	Items       *journalInput           `json:"items,omitempty"`
	Minimum     int                     `json:"minimum,omitempty"`
	MinLength   int                     `json:"minLength,omitempty"`
	MaxLength   int                     `json:"maxLength,omitempty"`
	MinItems    int                     `json:"minItems,omitempty"`
	MaxItems    int                     `json:"maxItems,omitempty"`
}

func journalTools() []journalTool {
	return []journalTool{checkTool(), reportTool()}
}

func checkTool() journalTool {
	return journalTool{
		ID:          "check",
		Title:       "Check the code",
		Description: "Checks the code of the project with every rule it has turned on, in PHP, Vue, TypeScript, Python, C# and Go, and gives back each finding with its rule, file and line. Use it before you call work on code done.",
		Input: journalInput{Type: "object", Properties: map[string]journalInput{
			"reach": {Type: "string", Description: "changes: only findings on the changed lines. project: every finding in the project, which takes longer.", Enum: []string{"changes", "project"}, Default: "changes"},
		}},
		Runs:    runsAsProcess,
		Command: []string{"commandments", "check", "{project}", "--changes={changes}", "--progress"},
	}
}

func reportTool() journalTool {
	text := func(description string, most int) journalInput {
		return journalInput{Type: "string", Description: description, MinLength: 1, MaxLength: most}
	}
	line := func(description string) journalInput {
		return journalInput{Type: "integer", Description: description, Minimum: 1}
	}
	place := journalInput{Type: "object", Required: []string{"file", "from", "to"}, Properties: map[string]journalInput{
		"file": text("The file, as a path from the root of the project.", 500),
		"from": line("The first line."),
		"to":   line("The last line."),
	}}

	return journalTool{
		ID:    "report-draft",
		Title: "Write a report of a wrong finding",
		Description: "Writes a report for the makers of Code Commandments about a finding that is wrong, and sends nothing. Use it only when the code is right and the rule is wrong, never to put a finding off. " +
			"Do not copy code: name the lines, and the tool reads them, replaces everything sensitive by neutral words and runs the rule again on what is left. " +
			"Read the notes it gives back, repair what they name, and only then create the issue with its title and body in jessegall/code-commandments.",
		Input: journalInput{Type: "object", Required: []string{"rule", "wrong", "expected", "why", "places"}, Properties: map[string]journalInput{
			"rule":     text("The rule that gave the finding, as the check names it.", 200),
			"message":  {Type: "string", Description: "The text of the finding, as the check gave it.", MaxLength: 2000},
			"wrong":    text("What is wrong about the finding.", 4000),
			"expected": text("What the rule should have done with this code.", 4000),
			"why":      text("Why that is right. The reader does not know the project.", 4000),
			"places": {Type: "array", Description: "The code it is about: first the place the rule points at, then what the rule looks up elsewhere, such as the parent class, the interface or the caller.",
				Items: &place, MinItems: 1, MaxItems: 5},
		}},
		Runs:    runsNow,
		Files:   "places",
		Command: []string{"commandments", "report", "draft", "--from={input}", "--files={files}"},
	}
}
