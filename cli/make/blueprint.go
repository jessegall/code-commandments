// Package make is `make`: scaffold a commandment of the project's own in `commandments/` (a rule naming its sin, and the skill that teaches the fix when it is a new one), turned on in the config, with the rest of the process printed.
package make

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/jessegall/code-commandments/contract"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/cli/workspace"
	"github.com/jessegall/code-commandments/skill"
)

// Engine is the engine a new rule judges: the catalog's own, so a name is read in one place and an engine renamed is renamed once.
type Engine = catalog.Engine

var Engines = catalog.Engines

func ParseEngine(name string) (Engine, bool) {
	return catalog.EngineNamed(name)
}

// ProbeExtension is the extension a probe file of the engine is written with: the first of its own language's, each
// engine being named after the language it judges first.
func ProbeExtension(e Engine) string {
	return contract.ExtensionsOf(contract.Language(e))[0]
}

// Blueprint is a commandment named and placed: its sin, the engines its rule judges, and the skill that teaches the fix, written anew when no existing one was named.
type Blueprint struct {
	Sin      string
	ID       string
	Engines  []Engine
	Slug     string
	NewSkill bool
	Home     workspace.Home
	From     *Template
}

func Of(name string, engines []Engine, slug string, newSkill bool, home workspace.Home) Blueprint {
	sin := Studly(strings.TrimSuffix(Studly(name), "Detector"))

	return Blueprint{Sin: sin, ID: Kebab(sin), Engines: engines, Slug: slug, NewSkill: newSkill, Home: home}
}

func (b Blueprint) Probe() Engine {
	return b.Engines[0]
}

func (b Blueprint) Detector() string {
	return b.Sin + "Detector"
}

// File is one file the blueprint writes.
type File struct {
	Path string
	Is   string
}

func (b Blueprint) Files() []File {
	var files []File

	if b.NewSkill {
		files = append(files, File{b.SkillFile(), "the skill `" + b.Slug + "`"})
	}

	return append(files, File{b.RuleFile(), "the rule, and its sin `" + b.ID + "`"})
}

func (b Blueprint) SkillFile() string {
	return filepath.Join(b.Home.Skills, b.Slug, "SKILL.md")
}

func (b Blueprint) RuleFile() string {
	return filepath.Join(b.Home.Rules, b.Detector()+".json")
}

func (b Blueprint) SkillID() string {
	return skill.IDFor(b.Slug)
}

var (
	nonWord       = regexp.MustCompile(`[^A-Za-z0-9]+`)
	lowerToUpper  = regexp.MustCompile(`([a-z0-9])([A-Z])`)
	acronymToWord = regexp.MustCompile(`([A-Z]+)([A-Z][a-z])`)
)

func Studly(name string) string {
	var studly strings.Builder

	for _, word := range nonWord.Split(name, -1) {
		if word != "" {
			studly.WriteString(strings.ToUpper(word[:1]) + word[1:])
		}
	}

	return studly.String()
}

func Kebab(name string) string {
	spaced := acronymToWord.ReplaceAllString(lowerToUpper.ReplaceAllString(name, "$1-$2"), "$1-$2")

	return strings.ToLower(nonWord.ReplaceAllString(strings.Trim(spaced, "-"), "-"))
}
