package main

// runsAsProcess is a tool the journal runs as a process that streams what it does.
const runsAsProcess = "process"

// runsNow is a tool the agent waits for, at most 25 seconds.
const runsNow = "now"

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
	Items       *journalInput           `json:"items,omitempty"`
}

func journalTools() []journalTool {
	return []journalTool{checkTool(), nextTool(), verifyTool(), sinsTool()}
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

func nextTool() journalTool {
	return journalTool{
		ID:          "next",
		Title:       "Next sin",
		Description: "Hands you the next sin of the last scan to repair, as `path:line,line sin`. Calling it again says the one before is repaired. It scans nothing.",
		Input: journalInput{Type: "object", Properties: map[string]journalInput{
			"wrong": {Type: "string", Description: "Only when the one you have is no sin: why, in one sentence. It is set aside."},
		}},
		Runs:    runsNow,
		Command: []string{"commandments", "next", "--list={data}", "--report={report}", "--agent={agent}", "--at-work={agents}", "--wrong={input.wrong}"},
	}
}

func verifyTool() journalTool {
	return journalTool{
		ID:          "verify",
		Title:       "Verify a sin",
		Description: "Looks again at the files you repaired for one sin, by that sin alone, and says it is clean or what is left. Use it when next says the sin is empty.",
		Input: journalInput{Type: "object", Properties: map[string]journalInput{
			"sin": {Type: "string", Description: "The sin to verify. Leave it out for the one that is empty."},
		}},
		Runs:    runsNow,
		Command: []string{"commandments", "verify", "{copy}", "--list={data}", "--report={report}", "--agent={agent}", "--sin={input.sin}", "--project={projectId}"},
	}
}

func sinsTool() journalTool {
	return journalTool{
		ID:          "sins",
		Title:       "Explain sins",
		Description: "Names the sins that are left, each in a line. With names it explains those: what they mean, the repair, when it is none, and an example.",
		Input: journalInput{Type: "object", Properties: map[string]journalInput{
			"keys": {Type: "array", Description: "The sins to explain, such as ternary-work.", Items: &journalInput{Type: "string"}},
		}},
		Runs:    runsNow,
		Command: []string{"commandments", "sins", "{input.keys}", "--list={data}"},
	}
}
