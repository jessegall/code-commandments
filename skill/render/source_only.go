package render

import (
	_ "embed"
	"slices"
	"strings"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/contract"
	"github.com/jessegall/code-commandments/rule"
	"github.com/jessegall/code-commandments/sins"
	"github.com/jessegall/code-commandments/skill"
)

//go:embed sin_cleanser.md
var sinCleanser string

// SinCleanser is the id of the skill an agent reads that repairs the sins of a scan one by one.
const SinCleanser = "sin-cleanser"

func SourceOnlySkills(key string) map[string]string {
	bySkill := map[string][]rule.Detector{}
	for _, detector := range rule.Of(catalog.PHP) {
		if !rule.ReadsBeyondOneFile(detector) {
			slug := detector.Sin().Definition().Slug()
			bySkill[slug] = append(bySkill[slug], detector)
		}
	}

	documents := map[string]string{}
	var index []string
	for _, teaching := range skill.Ordered() {
		definition := teaching.Definition()
		detectors := bySkill[definition.Slug]
		if len(detectors) == 0 {
			continue
		}
		id := key + "-" + strings.ReplaceAll(definition.Slug, "/", "-")
		index = append(index, "- `"+id+"` — "+definition.Title)
		documents[id] = sourceOnlyLesson(id, definition, detectors)
	}

	documents[key] = written(
		skillFrontmatter(key, "Read when starting work on code or responding to a Code Commandments finding in Agent Journal."),
		"# Code Commandments",
		"Agent Journal runs the check after edits or when the owner starts it. It reads "+languagesRead()+", in the folders the project's `.commandments/config.json` names under `paths` and without those it names under `exclude`. A rule for a package applies when the project declares the dependency.",
		"A finding says what is wrong and how it is repaired. Load the skill for the PHP code you are about to write or the rule reported by the check. When a finding points to a symptom, trace the value or contract to its source and fix it there.",
		"## PHP skills\n\n"+strings.Join(index, "\n"),
	)

	cleanser := key + "-" + SinCleanser
	documents[cleanser] = written(skillFrontmatter(cleanser, "Read when you repair the sins of a scan one by one, with the tools next, verify and sins."), strings.TrimSpace(sinCleanser))

	return documents
}

func languagesRead() string {
	var labels []string
	for _, language := range contract.Languages {
		labels = append(labels, contract.Label(language))
	}
	last := len(labels) - 1

	return strings.Join(labels[:last], ", ") + " and " + labels[last]
}

func sourceOnlyLesson(id string, definition skill.Definition, detectors []rule.Detector) string {
	slices.SortFunc(detectors, func(a, b rule.Detector) int {
		return strings.Compare(catalog.Name(a), catalog.Name(b))
	})
	trigger := "Read for PHP work or a Code Commandments finding involving " + definition.Title + "."
	sections := []string{skillFrontmatter(id, trigger), "# " + definition.Title}
	for _, detector := range detectors {
		sin := detector.Sin().Definition()
		heading := "## `" + catalog.Name(detector) + "`"
		if sin.Requires.Ecosystem == sins.Composer && sin.Requires.Name != "" {
			packageName := sin.Requires.Name
			if sin.Requires.Version != "" {
				packageName += " " + sin.Requires.Version + " or later"
			}
			heading += "\n\nApplies when the project uses `" + packageName + "`."
		}
		sections = append(sections, heading, sin.Description, sin.Rule)
	}

	return written(sections...)
}
