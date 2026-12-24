package main

// runsAsProcess is a tool the journal runs as a process that streams what it does.
const runsAsProcess = "process"

// journalTool is a tool the plugin gives to agents: what it is for, what it takes, and the command the journal runs.
type journalTool struct {
	ID          string       `json:"id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Input       journalInput `json:"input"`
	Runs        string       `json:"runs"`
	Command     []string     `json:"command"`
}

// journalInput is one field of what a tool takes, in the part of JSON Schema the journal reads.
type journalInput struct {
	Type        string                  `json:"type"`
	Description string                  `json:"description,omitempty"`
	Enum        []string                `json:"enum,omitempty"`
	Default     string                  `json:"default,omitempty"`
	Properties  map[string]journalInput `json:"properties,omitempty"`
}

func journalTools() []journalTool {
	return []journalTool{checkTool()}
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
