package shared

import (
	_ "embed"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/contract"
	"github.com/jessegall/code-commandments/skill"
)

var (
	//go:embed settled_tests.md
	settledTestsBody string
)

// SettledTests teaches that a test judges the outcome only once the work under test has settled, in every language.
type SettledTests struct{}

func init() {
	skill.Register(catalog.Shared, SettledTests{})
}

func (SettledTests) Definition() skill.Definition {
	return skill.Definition{
		Slug:      "shared/settled-tests",
		Tier:      skill.KeepInMind,
		Order:     19,
		Title:     "Settled tests — judge the outcome once the work has finished",
		Trigger:   "Writing a test that sleeps, waits or polls, or one that asserts something did NOT happen: an empty list, a spy not called, a count of zero. Read this BEFORE a fixed sleep in a test, and when a settled-tests finding points here.",
		Summary:   "wait for the outcome rather than for a number of milliseconds, and prove that the work finished before asserting that it left nothing behind.",
		Body:      settledTestsBody,
		Languages: []string{string(contract.PHP), string(contract.TypeScript)},
	}
}
