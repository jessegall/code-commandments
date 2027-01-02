package info

import (
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/jessegall/code-commandments/cli/binary"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/help"
	"github.com/jessegall/code-commandments/cli/layout"
	"github.com/jessegall/code-commandments/cli/natural"
	"github.com/jessegall/code-commandments/cli/reported"
	"github.com/jessegall/code-commandments/cli/workspace"
	"github.com/jessegall/code-commandments/rule"
	"github.com/jessegall/code-commandments/skill"
	"github.com/jessegall/code-commandments/skills"
)

const width = 88

const suggested = 8

// Command is `info`: explain one rule.
type Command struct {
	Scaffoldable map[string]string
}

func (Command) Names() []string {
	return []string{"info", "explain"}
}

func (Command) Help() help.Help {
	return help.Of("Explain one sin — what it flags, why it is a sin, how to fix it, and a worked example.").
		Form("info <sin|detector>", "explain a rule by sin id or detector name (lenient match)").
		Form("info --sin=NAME", "the same, named explicitly").
		Form("info --detector=NAME", "the same, by detector class name").
		Option("--sin=NAME", "the sin to explain").
		Option("--detector=NAME", "the detector to explain").
		Option("--full", "print the skill's whole principle, not just the opening").
		Note("The name is matched leniently, so `array-bag`, `ArrayBag` and `ArrayBagDetector` all " +
			"resolve to the same rule. The worked example is read from the published skill, so it is " +
			"the same code the skill teaches. Run `" + binary.Here() + " judge --list` for every rule there is.").
		Note("A rule this project wrote into commandments/detectors/ is explained beside the shipped ones " +
			"and named as the project's own — those are the rules a reader is least likely to recognise.")
}

func (c Command) Run(in *cli.Input, console cli.Console) (int, error) {
	query, named := in.Option("sin")

	if !named {
		query, named = in.Option("detector")
	}

	if !named {
		query, named = in.FirstArgument()
	}

	if !named {
		return help.Usage(console.Err, c, "name a sin or detector to explain"), nil
	}

	found := Detectors(query)

	if len(found) == 0 {
		console.Warn("No rule matches \""+query+"\".", "", "Some of the rules there are:")

		for _, name := range Suggestions(suggested) {
			console.Warn("  " + name)
		}

		console.Warn("", "Run `"+binary.Here()+" judge --list` for all of them.")

		return 2, nil
	}

	for _, detector := range found {
		c.describe(detector, in.HasFlag("full"), console)
	}

	return 0, nil
}

func (c Command) describe(detector rule.Detector, full bool, console cli.Console) {
	sin := detector.Sin().Definition()
	teaching := sin.Skill.Definition()

	console.Write("\n\033[1m" + sin.Name + "\033[0m  \033[2m" + sin.Slug() + "\033[0m\n")
	if len(sin.Formerly) > 0 {
		console.Write("  \033[2malso answers to " + strings.Join(sin.Formerly, ", ") + "\033[0m\n")
	}
	paragraph(console, sin.Description)

	lesson := shippedLesson(teaching)
	why := skill.OpeningOf(lesson)
	if full {
		why += "\n\n" + skill.PrincipleOf(lesson)
	}

	heading(console, "Why it is a sin")
	paragraph(console, why)
	heading(console, "How to fix it")
	paragraph(console, sin.Rule)

	if sin.Suggestion != "" {
		paragraph(console, sin.Suggestion)
	}
	if sin.Unless != "" {
		heading(console, "When it is none")
		paragraph(console, sin.Unless)
	}

	if example := Example(published(teaching), sin.Name); example != "" {
		heading(console, "Example")

		for _, line := range strings.Split(example, "\n") {
			console.Write("  " + line + "\n")
		}
	}

	heading(console, "Commands")
	row(console, "Learn", "load the skill \033[1m"+teaching.ID()+"\033[0m")

	if _, scaffolds := c.Scaffoldable[sin.Name]; scaffolds {
		row(console, "Scaffold", binary.Here()+" scaffold --sin="+sin.Name)
	}

	if asks, honours := detector.(interface{ ExemptionTags() []string }); honours && len(asks.ExemptionTags()) > 0 {
		row(console, "Exempts", binary.Here()+" exemptions "+sin.Name)
	}

	if reports := reportedHere(catalog.Names(detector)); len(reports) > 0 {
		heading(console, "Reported by this project")
		paragraph(console, "This project has reported "+natural.Counted(len(reports), "finding")+
			" of this rule as wrong, so a judge reads those lines as reported rather than as sins to fix. "+
			"A maintainer is answering the claim; `"+binary.Here()+" report follow` says when they have.")

		for _, row := range reports {
			console.Write("  " + row.File + ":" + strconv.Itoa(row.Line) + "  " + row.Where() + "\n")
		}
	}

	row(console, "Find it", binary.Here()+" judge --sin="+sin.Name)
	row(console, "Turn off", binary.Here()+" disable "+sin.Name)
	row(console, "Wrong?", binary.Here()+" report --detector="+catalog.Name(detector)+" --reason=\"…\" --ref=PATH:LINE")
	console.Write("\n")
}

func reportedHere(names []string) []reported.Row {
	cwd, _ := os.Getwd()
	record, _ := reported.Of(workspace.ProjectRoot(cwd))

	var mine []reported.Row
	for _, row := range record.Rows() {
		if slices.Contains(names, row.Detector) {
			mine = append(mine, row)
		}
	}

	return mine
}

func shippedLesson(teaching skill.Definition) string {
	if raw, err := fs.ReadFile(skills.Files, "commandments/"+teaching.Slug+"/SKILL.md"); err == nil {
		return string(raw)
	}

	return teaching.Body
}

func published(teaching skill.Definition) string {
	cwd, _ := os.Getwd()
	library := os.DirFS(workspace.At(workspace.ConsumerRoot(cwd), "").LibraryDir() + "/" + teaching.ID())
	carried, _ := fs.Sub(skills.Files, "commandments/"+teaching.Slug)

	for _, relative := range []string{"reference/examples.md", "SKILL.md"} {
		for _, dir := range []fs.FS{library, carried} {
			if raw, err := fs.ReadFile(dir, relative); err == nil {
				return string(raw)
			}
		}
	}

	return ""
}

func heading(console cli.Console, title string) {
	console.Write("\n\033[33m" + title + "\033[0m\n\n")
}

func paragraph(console cli.Console, text string) {
	wrapped := layout.Wrap(layout.Trim(text), width, "\n")
	console.Write("  " + strings.Join(strings.Split(wrapped, "\n"), "\n  ") + "\n")
}

func row(console cli.Console, label, value string) {
	console.Write("  \033[36m" + layout.PadBytes(label, 10) + "\033[0m " + value + "\n")
}
