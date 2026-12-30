package judge

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jessegall/code-commandments/cache"
	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/help"
	"github.com/jessegall/code-commandments/rule"
	"github.com/jessegall/code-commandments/skill/render"
	"github.com/jessegall/code-commandments/walk"
)

// cleansingCall is what every command on the list of findings is told: where the list is kept, the report of the newest
// scan, which agent calls and which are at work.
type cleansingCall struct {
	folder, report, agent string
	atWork                []string
}

func cleansingCallOf(in *cli.Input) (cleansingCall, error) {
	folder, _ := in.Option("list")
	report, _ := in.Option("report")
	agent, _ := in.Option("agent")
	atWork, _ := in.Option("at-work")
	if folder == "" || agent == "" {
		return cleansingCall{}, &cli.InvalidConfiguration{Reason: "name the folder of the list with --list and the agent that calls with --agent"}
	}

	return cleansingCall{folder, report, agent, cli.Commas(atWork)}, nil
}

func aboutTheList(about help.Help) help.Help {
	return about.
		Option("--list=FOLDER", "the folder the project's list of findings is kept in").
		Option("--report=FILE", "the report of the newest `check` of the whole project; a new one replaces the list").
		Option("--agent=NAME", "the agent that calls: a rule and a file belong to one agent at a time").
		Option("--at-work=NAMES", "the agents at work, comma-separated: what any other holds is free again; without it an agent is gone after 30 minutes without a call")
}

// Next is `next`: hand an agent the next findings to repair, one rule in one file.
type Next struct{}

func (Next) Names() []string {
	return []string{"next"}
}

func (Next) Help() help.Help {
	return aboutTheList(help.Of("Hand an agent the next sin to repair, as `path:line,line rule`. Asking again says the one before is repaired. Nothing is scanned.").
		Form("next --list=FOLDER --agent=NAME", "the next sin; the one in hand counts as repaired").
		Option("--wrong=REASON", "the sin in hand is no sin: set it aside with the reason"))
}

func (Next) Run(in *cli.Input, console cli.Console) (int, error) {
	call, err := cleansingCallOf(in)
	if err != nil {
		return 0, err
	}
	wrong, _ := in.Option("wrong")
	var answer string
	err = call.changeList(time.Now(), func(list *cleansing) error {
		answer, err = list.next(call.agent, strings.TrimSpace(wrong), time.Now())

		return err
	})
	if errors.Is(err, errNoScan) {
		console.Say(err.Error())

		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	console.Say(answer)

	return 0, nil
}

// Verify is `verify`: look again, by one rule, at the files that were repaired for it.
type Verify struct{}

func (Verify) Names() []string {
	return []string{"verify"}
}

func (Verify) Help() help.Help {
	return aboutTheList(help.Of("Look again at the files repaired for one sin, by that sin alone, and say it is clean or what is left. Exit code 3 when a file or the rule could not be checked.").
		Form("verify <project> --list=FOLDER --agent=NAME", "verify the sin the agent has emptied").
		Option("--sin=NAME", "the sin to verify; without it the one that is empty").
		Option("--project=NAME", "the name the project is remembered by, as for `check`"))
}

func (Verify) Run(in *cli.Input, console cli.Console) (int, error) {
	call, err := cleansingCallOf(in)
	if err != nil {
		return 0, err
	}
	project, given := in.FirstArgument()
	if !given {
		return 0, &cli.InvalidConfiguration{Reason: "verify needs the folder of the project"}
	}
	root, err := walk.Resolved(project)
	if err != nil {
		return 0, err
	}
	asked, _ := in.Option("sin")
	var looked toVerify
	err = call.changeList(time.Now(), func(list *cleansing) error {
		looked, err = list.toVerify(call.agent, asked, time.Now())

		return err
	})
	if errors.Is(err, errNoScan) {
		console.Say(err.Error())

		return 0, nil
	}
	if err != nil {
		return 0, err
	}

	if readsTheWholeProject(looked.rule) {
		console.Say(looked.rule + " is repaired; the next scan verifies it, as that takes the whole project")

		return 0, nil
	}

	stayWithinTheContainer()
	name, _ := in.Option("project")
	cache.Judging(root, name)
	report, unchecked, err := lookAgain(root, looked, console)
	if err != nil {
		return 0, err
	}
	if len(unchecked) > 0 {
		console.Say(looked.rule + " is not verified, this could not be checked: " + strings.Join(unchecked, ", "))

		return aRuleCouldNotRun, nil
	}

	var answer string
	err = call.changeList(time.Now(), func(list *cleansing) error {
		answer = list.verified(call.agent, looked, report, time.Now())

		return nil
	})
	if err != nil {
		return 0, err
	}
	console.Say(answer)

	return 0, nil
}

func readsTheWholeProject(name string) bool {
	return slices.Contains(standOnTheTree(rule.All()), name)
}

func lookAgain(root string, looked toVerify, console cli.Console) (sourceReport, []string, error) {
	var changed []changedFile
	for _, path := range looked.paths {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(path))); err == nil {
			changed = append(changed, changedFile{Path: path})
		}
	}
	if len(changed) == 0 {
		return sourceReport{}, nil, nil
	}
	report, err := Check{}.check(root, changed, []string{looked.rule}, inPlainLines(console.Err))
	if err != nil {
		return sourceReport{}, nil, err
	}
	var unchecked []string
	if !slices.Contains(report.Rules.Checked, looked.rule) {
		unchecked = append(unchecked, "the rule itself")
	}
	for _, file := range changed {
		if !slices.Contains(report.Files.Checked, file.Path) {
			unchecked = append(unchecked, file.Path)
		}
	}

	return report, unchecked, nil
}

// Sins is `sins`: the sins that are left in the list, each with what it means in a line, or some of them whole.
type Sins struct{}

func (Sins) Names() []string {
	return []string{"sins"}
}

func (Sins) Help() help.Help {
	return help.Of("Name the sins that are still in the list, each with what it means, or explain some of them whole.").
		Form("sins --list=FOLDER", "every sin in the list, with what it means").
		Form("sins <sin>…", "each named sin whole: what it means, the repair, when it is none, and an example").
		Option("--list=FOLDER", "the folder the project's list of findings is kept in")
}

func (Sins) Run(in *cli.Input, console cli.Console) (int, error) {
	book := render.RuleBookOf(catalog.Engines...).Rules
	if asked := in.Arguments(); len(asked) > 0 {
		for _, name := range asked {
			told, known := book[name]
			if !known {
				return 0, &cli.InvalidConfiguration{Reason: "there is no sin " + name}
			}
			console.Say(whole(name, told))
		}

		return 0, nil
	}

	folder, _ := in.Option("list")
	if folder == "" {
		return 0, &cli.InvalidConfiguration{Reason: "name the folder of the list with --list, or a sin"}
	}
	left := map[string]bool{}
	err := cleansingCall{folder: folder}.changeList(time.Now(), func(list *cleansing) error {
		for _, listed := range list.Findings {
			if listed.State == findingOpen || listed.State == findingHanded {
				left[listed.Rule] = true
			}
		}

		return nil
	})
	if errors.Is(err, errNoScan) {
		console.Say(err.Error())

		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	for _, name := range slices.Sorted(maps.Keys(left)) {
		console.Say(name + ": " + book[name].Meaning)
	}
	if len(left) == 0 {
		console.Say("Nothing is left")
	}

	return 0, nil
}

func whole(name string, told render.DescribedRule) string {
	parts := []string{name, "What it means: " + told.Meaning, "The repair: " + told.Repair}
	if told.Unless != "" {
		parts = append(parts, "When it is none: "+told.Unless)
	}
	if told.Wrong != "" {
		parts = append(parts, "Before:\n"+told.Wrong, "After:\n"+told.Right)
	}

	return strings.Join(parts, "\n\n")
}
