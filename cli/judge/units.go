package judge

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/scan"
	"github.com/jessegall/code-commandments/engine"
	"github.com/jessegall/code-commandments/rule"
)

// savedJudgement is what judging a project, or the whole solution, gave: kept for the next run that finds the same rules
// and files, with what the run said of the rules it stopped, which that run says again.
type savedJudgement struct {
	Findings []engine.Finding `json:"findings"`
	Skipped  []string         `json:"skipped,omitempty"`
	Said     string           `json:"said,omitempty"`
}

func (c Command) judgeUnits(sources scan.Sources, rules []rule.Detector, options options, progress *cli.Progress, console cli.Console) (Judgement, int, error) {
	clean := map[string]bool{}
	units, err := sources.Units(scan.Asked{StandsOn: rule.AnswersStandOn(rules), Complete: func(owner string, codebase *engine.Codebase) error {
		clean[owner] = !slices.ContainsFunc(rules, func(asked rule.Detector) bool { return !rule.KnownClean(asked, codebase) })

		return nil
	}})
	if err != nil {
		return Judgement{}, 0, err
	}
	if units == nil {
		return Judgement{Skipped: unreadUnits(sources)}, 0, nil
	}
	defer units.Close()

	var judgement Judgement
	files := 0
	add := func(part savedJudgement) {
		judgement.Findings = append(judgement.Findings, part.Findings...)
		judgement.Skipped = joined(judgement.Skipped, part.Skipped...)
	}
	recall := func(at int) {
		files += units.Files(at)
		engine.CountedRemembered(units.Files(at) * len(rules))
	}
	judge := func(codebase *engine.Codebase, keep func(answer any)) {
		files += len(codebase.Files())
		tasks := make([]Task, len(rules))
		for i, asked := range rules {
			tasks[i] = Task{asked, codebase}
		}
		progress.Plan(len(tasks))
		var said strings.Builder
		part := Run(tasks, options.parallel, progress, io.MultiWriter(console.Err, &said))
		saved := savedJudgement{Findings: part.Findings, Skipped: part.Skipped, Said: said.String()}
		if !part.Broke {
			keep(saved)
		}
		add(saved)
	}
	allClean := func() bool {
		for at := range units.Count() {
			if !clean[units.Owner(at)] {
				return false
			}
		}

		return true
	}

	var before savedJudgement
	switch {
	case units.AnsweredWhole(&before):
		for at := range units.Count() {
			recall(at)
		}
		fmt.Fprint(console.Err, before.Said)
		add(before)
	case units.FitWhole() && allClean():
		for at := range units.Count() {
			recall(at)
		}
		units.KeepWhole(savedJudgement{})
	case units.FitWhole():
		whole, err := units.LoadWhole()
		if err != nil {
			return Judgement{}, 0, err
		}
		judge(whole, units.KeepWhole)
	default:
		for at := range units.Count() {
			var before savedJudgement
			if units.Answered(at, &before) {
				recall(at)
				fmt.Fprint(console.Err, before.Said)
				add(before)

				continue
			}
			keep := func(answer any) { units.Keep(at, answer) }
			if clean[units.Owner(at)] {
				recall(at)
				keep(savedJudgement{})

				continue
			}
			codebase, err := units.Load(at)
			if err != nil {
				return Judgement{}, 0, err
			}
			judge(codebase, keep)
		}
	}
	progress.Finish()
	engine.CountedParsed(files)

	judgement.Findings = Twinned(judgement.Findings)
	if files == 0 {
		judgement.Skipped = joined(judgement.Skipped, unreadUnits(sources)...)
	}

	return judgement, files, nil
}

// unreadUnits names each bridge that reads in units and had files to read but read none.
func unreadUnits(sources scan.Sources) []string {
	var unread []string
	for _, held := range scan.Bridges {
		if held.InUnits && sources.Count(held.Languages...) > 0 {
			unread = append(unread, "the "+held.Label+" bridge")
		}
	}

	return unread
}

func joined(names []string, others ...string) []string {
	for _, name := range others {
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}

	return names
}
