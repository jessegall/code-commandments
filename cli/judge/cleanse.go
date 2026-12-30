package judge

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jessegall/code-commandments/cache"
	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/help"
	"github.com/jessegall/code-commandments/rule"
	"github.com/jessegall/code-commandments/walk"
)

// cleansingCall is what every command on the list of findings is told: where the list is kept, the report of the newest
// scan, and which agent calls.
type cleansingCall struct {
	folder, report, agent string
}

func cleansingCallOf(in *cli.Input) (cleansingCall, error) {
	folder, _ := in.Option("list")
	report, _ := in.Option("report")
	agent, _ := in.Option("agent")
	if folder == "" || agent == "" {
		return cleansingCall{}, &cli.InvalidConfiguration{Reason: "name the folder of the list with --list and the agent that calls with --agent"}
	}

	return cleansingCall{folder, report, agent}, nil
}

func aboutTheList(about help.Help) help.Help {
	return about.
		Option("--list=FOLDER", "the folder the project's list of findings is kept in").
		Option("--report=FILE", "the report of the newest `check` of the whole project; a new one replaces the list").
		Option("--agent=NAME", "the agent that calls: a rule and a file belong to one agent at a time")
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
	err = changeList(call.folder, call.report, time.Now(), func(list *cleansing) error {
		answer, err = list.next(call.agent, strings.TrimSpace(wrong), time.Now())

		return err
	})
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
	err = changeList(call.folder, call.report, time.Now(), func(list *cleansing) error {
		looked, err = list.toVerify(call.agent, asked, time.Now())

		return err
	})
	if err != nil {
		return 0, err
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
	err = changeList(call.folder, call.report, time.Now(), func(list *cleansing) error {
		answer = list.verified(call.agent, looked, report, time.Now())

		return nil
	})
	if err != nil {
		return 0, err
	}
	console.Say(answer)

	return 0, nil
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

// Sins is `sins`: the sins that are in the list, each with what it means in a line.
type Sins struct {
	Explain func(in *cli.Input, console cli.Console) (int, error)
}

func (Sins) Names() []string {
	return []string{"sins"}
}

func (Sins) Help() help.Help {
	return aboutTheList(help.Of("Name the sins that are still in the list, each with what it means, or explain one of them whole.").
		Form("sins --list=FOLDER --agent=NAME", "every sin in the list, with what it means").
		Form("sins <sin>", "one sin whole: what it means, the repair, when it is none, and an example"))
}

func (s Sins) Run(in *cli.Input, console cli.Console) (int, error) {
	if _, given := in.FirstArgument(); given {
		return s.Explain(in, console)
	}
	call, err := cleansingCallOf(in)
	if err != nil {
		return 0, err
	}
	var lines []string
	err = changeList(call.folder, call.report, time.Now(), func(list *cleansing) error {
		for _, detector := range rule.All() {
			sin := detector.Sin().Definition()
			isListed := slices.ContainsFunc(list.Findings, func(listed listedFinding) bool {
				return listed.Rule == sin.Name && listed.State != findingWrong
			})
			if line := sin.Name + ": " + sin.Description; isListed && !slices.Contains(lines, line) {
				lines = append(lines, line)
			}
		}

		return nil
	})
	if err != nil {
		return 0, err
	}
	slices.Sort(lines)
	if len(lines) == 0 {
		lines = []string{"Nothing is left"}
	}
	console.Say(strings.Join(lines, "\n"))

	return 0, nil
}
