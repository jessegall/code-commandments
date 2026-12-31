package judge

import (
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/jessegall/code-commandments/bridge"
	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/scan"
	"github.com/jessegall/code-commandments/cli/sidebyside"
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

// judgementsStandOn is what a whole saved judgement stands on: its rules' answers, and this build, whose code outside the
// judging put the findings together.
func judgementsStandOn(rules []rule.Detector) string {
	answers := rule.AnswersStandOn(rules)
	if answers == "" {
		return ""
	}

	return answers + "+" + bridge.Build()
}

func (c Command) judgeUnits(sources scan.Sources, rules []rule.Detector, options options, progress *cli.Progress, console cli.Console) (Judgement, int, error) {
	clean := map[string]bool{}
	units, err := sources.Units(scan.Asked{StandsOn: judgementsStandOn(rules), Complete: func(owner string, codebase *engine.Codebase) error {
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
		fmt.Fprint(console.Err, part.Said)
		judgement.Findings = append(judgement.Findings, part.Findings...)
		judgement.Skipped = joined(judgement.Skipped, part.Skipped...)
	}
	recall := func(at int) {
		files += units.Files(at)
		engine.CountedRemembered(units.Files(at) * len(rules))
	}
	judge := func(codebase *engine.Codebase, parallel int, keep func(answer any)) savedJudgement {
		tasks := make([]Task, len(rules))
		for i, asked := range rules {
			tasks[i] = Task{asked, codebase}
		}
		var said strings.Builder
		part := Run(tasks, parallel, progress, &said)
		saved := savedJudgement{Findings: part.Findings, Skipped: part.Skipped, Said: said.String()}
		if !part.Broke {
			keep(saved)
		}

		return saved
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
		files += len(whole.Files())
		progress.Plan(len(rules))
		add(judge(whole, options.parallel, units.KeepWhole))
	default:
		parts := make([]savedJudgement, units.Count())
		var left, weights []int
		for at := range units.Count() {
			switch {
			case units.Answered(at, &parts[at]):
				recall(at)
			case clean[units.Owner(at)]:
				recall(at)
				units.Keep(at, savedJudgement{})
			default:
				files += units.Files(at)
				left, weights = append(left, at), append(weights, units.Weight(at))
			}
		}
		progress.Plan(len(left) * len(rules))
		workers := min(options.parallel, runtime.GOMAXPROCS(0))
		err := withinRoom(weights, scan.WholeBudget, workers, func(index int) error {
			at := left[index]
			codebase, err := units.Load(at)
			if err != nil {
				return err
			}
			// Fewer projects than cores leave cores over, which each project's rules take.
			parts[at] = judge(codebase, max(1, workers/len(left)), func(answer any) { units.Keep(at, answer) })

			return nil
		})
		if err != nil {
			return Judgement{}, 0, err
		}
		for _, part := range parts {
			add(part)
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

// withinRoom runs work for every weight, at most workers of them at once and only as many as together weigh no more than
// there is room for; one heavier than that runs on its own.
func withinRoom(weights []int, room, workers int, work func(at int) error) error {
	failures := make([]error, len(weights))
	changed, held := sync.NewCond(&sync.Mutex{}), 0
	sidebyside.Each(len(weights), workers, func(at int) {
		weight := min(weights[at], room)
		changed.L.Lock()
		for held > 0 && held+weight > room {
			changed.Wait()
		}
		held += weight
		changed.L.Unlock()
		defer func() {
			changed.L.Lock()
			held -= weight
			changed.L.Unlock()
			changed.Broadcast()
		}()
		failures[at] = work(at)
	})

	return errors.Join(failures...)
}
