// Package judge is the `judge` command: it scans a tree, runs every enabled detector over it, and reports the sins grouped by the skill that fixes each, into the console and a checklist.
package judge

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"sync"

	"github.com/jessegall/code-commandments/cli/custom"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/sidebyside"
	"github.com/jessegall/code-commandments/engine"
	"github.com/jessegall/code-commandments/rule"
)

// Judgement is what a run found, and the rules that broke and could not run.
type Judgement struct {
	Findings []engine.Finding
	Skipped  []string

	// Broke is whether a rule failed in a way another run may not, so this judgement may not stand for a later one. A
	// rule stopped for going over a file too often is stopped every time.
	Broke bool
}

// Task is one detector and the codebase it judges.
type Task struct {
	Detector rule.Detector
	Codebase *engine.Codebase
}

// drawing has one task at a time count itself, whichever of the runs side by side it belongs to.
var drawing sync.Mutex

func Run(tasks []Task, parallel int, progress *cli.Progress, warn io.Writer) Judgement {
	results := make([]attempt, len(tasks))

	progress.Start()

	sidebyside.Each(len(tasks), min(parallel, runtime.GOMAXPROCS(0)), func(index int) {
		results[index] = try(tasks[index], warn)

		drawing.Lock()
		progress.Advance("")
		drawing.Unlock()
	})

	var judgement Judgement

	for _, result := range results {
		judgement.Findings = append(judgement.Findings, result.findings...)

		if result.skipped != "" {
			judgement.Skipped = append(judgement.Skipped, result.skipped)
		}
		judgement.Broke = judgement.Broke || result.broke
	}
	judgement.Findings = Twinned(judgement.Findings)

	return judgement
}

// attempt is one detector's run: its findings, or its name when it broke.
type attempt struct {
	findings []engine.Finding
	skipped  string
	broke    bool
}

var warning sync.Mutex

func try(task Task, warn io.Writer) (result attempt) {
	name := catalog.Name(task.Detector)

	defer func() {
		failure := recover()
		if failure == nil {
			return
		}

		warning.Lock()
		stopped, wasStopped := failure.(rule.WentOverAFileAgain)
		if wasStopped {
			fmt.Fprintf(warn, "⚠ %s was stopped and skipped — everything else still ran: %s\n", name, stopped.Error())
		} else {
			fmt.Fprintf(warn, "⚠ %s failed and was skipped — everything else still ran: %v\n%s\n", name, failure, debug.Stack())
		}
		warning.Unlock()

		result = attempt{skipped: name, broke: !wasStopped}
	}()

	matches := rule.FindRemembering(task.Detector, task.Codebase)

	return attempt{findings: findings(task.Detector, matches)}
}

func findings(detector rule.Detector, matches []engine.Match) []engine.Finding {
	sin := detector.Sin().Definition()
	language, _ := rule.EngineOf(detector)
	keys := groupKeysOf(detector, matches)
	found := make([]engine.Finding, 0, len(matches))

	for i, match := range matches {
		if !onDisk(match.File()) {
			continue
		}

		location := match.Location()
		advice := ""
		if advises, ok := detector.(rule.AdvisingDetector); ok {
			advice = advises.AdviceFor(match)
		}

		found = append(found, engine.Finding{
			Groups:   keys[i],
			Detector: catalog.Name(detector),
			Engine:   string(language),
			Skill:    sin.Slug(),
			Sin:      sin.Name,
			File:     match.File(),
			Line:     match.Line(),
			Location: location,
			Scope:    match.Scope(),
			Custom:   custom.Owns(detector),
			Advice:   advice,
		})
	}

	return found
}

func Twinned(findings []engine.Finding) []engine.Finding {
	type group struct{ detector, key string }
	members := map[group][]string{}
	for _, finding := range findings {
		for _, key := range finding.Groups {
			members[group{finding.Detector, key}] = append(members[group{finding.Detector, key}], finding.Location)
		}
	}
	for at, finding := range findings {
		var together []string
		for _, key := range finding.Groups {
			together = append(together, members[group{finding.Detector, key}]...)
		}
		findings[at].Twins = othersThan(finding.Location, together)
	}

	return findings
}

func othersThan(location string, members []string) []string {
	var others []string
	for _, member := range members {
		if member != location && !slices.Contains(others, member) {
			others = append(others, member)
		}
	}

	return others
}

func groupKeysOf(detector rule.Detector, matches []engine.Match) [][]string {
	keys := make([][]string, len(matches))
	grouped, isGrouped := rule.GroupedBy(detector)
	if !isGrouped {
		return keys
	}
	for at, match := range matches {
		keys[at] = grouped.GroupKeys(match)
	}

	return keys
}

func onDisk(path string) bool {
	if path == "" {
		return true
	}

	info, err := os.Stat(path)

	return err == nil && info.Mode().IsRegular()
}
