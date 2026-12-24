package render

import (
	"slices"
	"strings"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/rule"
	"github.com/jessegall/code-commandments/skill"
	"github.com/jessegall/code-commandments/sins"
)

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
		skillFrontmatter(key, "Read when starting PHP work or responding to a Code Commandments finding in Agent Journal."),
		"# Code Commandments for PHP",
		"Agent Journal runs the check after edits or when the owner starts it. It reads changed PHP source and applies shipped rules that can answer from a single file. Rules for Composer packages apply when the project declares the required dependency.",
		"Load the skill for the PHP code you are about to write or the rule reported by the check. When a finding points to a symptom, trace the value or contract to its source and fix it there.",
		"## PHP skills\n\n"+strings.Join(index, "\n"),
	)

	return documents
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
