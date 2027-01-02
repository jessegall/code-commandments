package config

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/jessegall/code-commandments/rules"

	"github.com/jessegall/code-commandments/cache"
	"github.com/jessegall/code-commandments/cli/binary"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/cli/source"
	"github.com/jessegall/code-commandments/skill"
)

// object is a JSON Schema node, written in the order its keys are set.
type object = map[string]any

const ownRule = `^[A-Za-z_][A-Za-z0-9_]*$`

func Schema(root string) []byte {
	tool := binary.Invocation(root)
	schema := object{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"title":                "code-commandments project config",
		"description":          "How `" + tool + " judge` reads this project. Every key is optional; `" + tool + " config` shows what runs.",
		"type":                 "object",
		"additionalProperties": false,
		"properties": object{
			"$schema":         object{"type": "string", "description": "The schema this file is checked against, written by `" + tool + " sync`."},
			"paths":           list("The source roots judge scans when it is given no path, relative to the project. A pattern holding `*` or `?` names every folder and file it matches, read as in `exclude`: `modules/*/src` is the source of every module.", object{"type": "string"}),
			"exclude":         list("Paths judge does not read at all, so nothing in them is reported on or rewritten. A path is read against the project; a pattern holding `*` or `?` matches as fnmatch does, and one opening with `**/` names that folder wherever it lies, at the top of the project included, so `**/dist` covers every module's own. One rule may be let in anyway with a `judges` call under it in `configure`.", object{"type": "string"}),
			"base":            object{"type": "string", "minLength": 1, "description": "The branch `--branch` compares against when it names none: this project's trunk. Left out, it is main. A branch named on the command line always wins."},
			"parallel":        object{"type": "integer", "minimum": 1, "description": "How many cores judge uses at once when no --parallel says; more use more memory. Left out, 4 when the computer has them to spare, and 2 when it is busy or a container limits its memory."},
			"read_at_once":    object{"type": "integer", "minimum": 1, "description": "How many readers read one language's files side by side. Left out, C#, Vue and TypeScript are read on 4 cores when the computer has them to spare and on 2 when it is busy, and the other languages, which one reader reads soonest, by 1."},
			"cache_hours":     object{"type": "number", "exclusiveMinimum": 0, "description": "How many hours anything kept between runs stays once nothing uses it: parsed trees and mypy's cache. Every use resets the clock. What each rule answered per file is small, and stays 30 days at least. Left out, " + strconv.Itoa(cache.DefaultHours) + "."},
			"cache_gigabytes": object{"type": "number", "exclusiveMinimum": 0, "description": "The most gigabytes the caches of all projects on this computer hold together. Past it, a run removes what was used longest ago, never what was used in the last hour. Left out, one part in " + strconv.Itoa(cache.ShareOfSpace) + " of the free disk space, and at most " + strconv.Itoa(cache.MostGigabytes) + "."},
			"disable": object{
				"description":          "Rules and languages turned off. A detector is off when it, its sin or its skill is named here.",
				"type":                 "object",
				"additionalProperties": false,
				"properties": object{
					"languages": list("Languages the project does not write; judge never reads them.", languages()),
					"skills":    list("Whole skills turned off, every sin under them with it.", ruleChoices(skillRules())),
					"sins":      list("Sins turned off, whichever detector finds them.", ruleChoices(sinRules())),
					"detectors": list("Detectors turned off, shipped (engine/Name) or the project's own (Name).", ruleChoices(detectorRules())),
					"hooks":     list("Hooks turned off, by name.", object{"type": "string", "pattern": ownRule}),
					"agents":    list("Agents turned off, by name: ClaudeAgent or CodexAgent.", object{"type": "string", "pattern": ownRule}),
				},
			},
			"detectors": list("The project's own detectors in commandments/detectors/, by name, turned on.", object{"type": "string", "pattern": ownRule}),
			"packages":  list("The project's own exemption packages in commandments/detectors/, by name.", object{"type": "string", "pattern": ownRule}),
			"public_contracts": object{
				"type":                 "object",
				"description":          "Public interface identities by engine. The lone-implementer-interface rule treats these as boundaries before they have consumers.",
				"propertyNames":        object{"enum": catalog.Engines},
				"additionalProperties": list("Fully qualified interface identities.", object{"type": "string", "minLength": 1}),
			},
			"public_contract_registrars": object{
				"type":                 "object",
				"propertyNames":        object{"enum": catalog.Engines},
				"additionalProperties": list("Methods that publish interface arguments, as fully qualified Type::method.", object{"type": "string", "minLength": 1}),
			},
			"public_contract_reasons": object{
				"type":          "object",
				"propertyNames": object{"enum": catalog.Engines},
				"additionalProperties": object{
					"type":                 "object",
					"description":          "Public interface identities and the reasons they are boundaries.",
					"additionalProperties": object{"type": "string", "minLength": 1},
				},
			},
			"hooks":  list("Hooks turned on beyond the ones every project runs, by name.", object{"type": "string"}),
			"agents": list("Agents a config from the PHP tool turned on by name. Every project runs both agents the tool ships and it ships no other, so each name here is skipped, and said so.", object{"type": "string"}),
			"configure": object{
				"description":   "Detectors tuned, keyed by engine/Name for a shipped rule or by name for one of the project's own. Each step calls one of the detector's methods with its arguments in order, as {\"layer\": [\"App\\\\Http\", [\"App\\\\Domain\"]]}. One step is the config's own rather than the detector's: {\"judges\": [\"tests\"]} lets this one rule judge a folder the project excludes, which stays excluded for every other rule.",
				"type":          "object",
				"propertyNames": ruleChoices(detectorRules()),
				"additionalProperties": list("The calls, in order.", object{
					"type":          "object",
					"minProperties": 1,
					"maxProperties": 1,
					"additionalProperties": object{
						"type":  "array",
						"items": object{"$ref": "#/$defs/literal"},
					},
				}),
			},
		},
		"$defs": object{
			"literal": object{
				"description": "A string, a whole number, true, false, null, or a list of those.",
				"anyOf": []any{
					object{"type": []string{"string", "integer", "boolean", "null"}},
					object{"type": "array", "items": object{"$ref": "#/$defs/literal"}},
				},
			},
		},
	}

	var out bytes.Buffer

	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "    ")
	_ = encoder.Encode(schema)

	return out.Bytes()
}

func list(description string, items object) object {
	return object{"description": description, "type": "array", "uniqueItems": true, "items": items}
}

// named is one rule offered by name, with what it is for.
type named struct {
	id          string
	description string
}

func formerIDs(id string) []string {
	engine, name, shipped := strings.Cut(id, "/")
	if !shipped {
		return nil
	}

	var former []string
	for _, was := range catalog.FormerNames() {
		if named, _ := catalog.EngineNamed(was); string(named) == engine {
			former = append(former, was+"/"+name)
		}
	}

	return former
}

func ruleChoices(shipped []named) object {
	choices := []any{}

	for _, rule := range shipped {
		choices = append(choices, object{"const": rule.id, "description": rule.description})

		for _, former := range formerIDs(rule.id) {
			choices = append(choices, object{"const": former, "description": rule.description})
		}
	}

	return object{"type": "string", "anyOf": append(choices, object{"pattern": ownRule, "description": "A rule of the project's own, by name."})}
}

func languages() object {
	var names []any

	for _, language := range source.Languages {
		names = append(names, LanguageName(language))
	}

	return object{"type": "string", "enum": names}
}

func skillRules() []named {
	var listed []named

	for _, engine := range catalog.Curriculum {
		for _, each := range skill.Of(engine) {
			listed = append(listed, named{Rule{Skill, engine, catalog.Name(each)}.ID(), each.Definition().Summary})
		}
	}

	return listed
}

func sinRules() []named {
	var listed []named

	for _, engine := range catalog.Curriculum {
		for _, each := range rules.SinsOf(engine) {
			for _, name := range catalog.Names(each) {
				listed = append(listed, named{Rule{Sin, engine, name}.ID(), each.Definition().Description})
			}
		}
	}

	return listed
}

func detectorRules() []named {
	var listed []named

	for _, each := range rules.Sins() {
		for _, name := range each.Definition().Names() {
			listed = append(listed, named{name, "Finds " + each.Definition().Name + "."})
		}
	}

	for _, engine := range catalog.Curriculum {
		for _, each := range rules.SinsOf(engine) {
			for _, name := range each.Definition().Names() {
				listed = append(listed, named{Rule{Detector, engine, name}.ID(), "Finds " + each.Definition().Name + "."})
			}
		}
	}

	return listed
}
