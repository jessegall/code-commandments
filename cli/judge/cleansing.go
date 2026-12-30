package judge

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/atomic"
)

// heldWithoutACall is how long an agent keeps its rules and its file when nothing is heard of it and nobody says who is at work.
const heldWithoutACall = 30 * time.Minute

type findingState string

const (
	findingOpen     findingState = "open"
	findingHanded   findingState = "handed"
	findingRepaired findingState = "repaired"
	findingWrong    findingState = "wrong"
)

// listedFinding is a finding of the newest scan and how far it is: a repaired one stays until its rule is verified, and
// a wrong one for as long as a scan still finds it.
type listedFinding struct {
	sourceFinding
	State  findingState `json:"state"`
	Reason string       `json:"reason,omitempty"`
}

// cleanser is an agent at work on the list: the rules it took, the findings of one rule in one file it has in
// hand, and the rule it asked to verify without an answer so far.
type cleanser struct {
	Rules []string  `json:"rules"`
	Rule  string    `json:"rule,omitempty"`
	Path  string    `json:"path,omitempty"`
	Tried string    `json:"tried,omitempty"`
	Heard time.Time `json:"heard"`
}

// cleansing is the one list of a project's findings that its agents work off. The next scan replaces it.
type cleansing struct {
	Scan     string               `json:"scan"`
	Findings []listedFinding      `json:"findings"`
	Agents   map[string]*cleanser `json:"agents"`
	Repaired map[string][]string  `json:"repaired"`
}

var errNoScan = errors.New("There is no list yet: the project needs a scan first")

func (c cleansingCall) changeList(now time.Time, change func(*cleansing) error) error {
	kept := filepath.Join(c.folder, "list.json")
	defer atomic.Hold(filepath.Join(c.folder, "list.lock"))()

	list := cleansing{Agents: map[string]*cleanser{}, Repaired: map[string][]string{}}
	raw, err := os.ReadFile(kept)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err == nil {
		if err := json.Unmarshal(raw, &list); err != nil {
			return err
		}
	}
	if c.report != "" {
		if err := list.broughtUpTo(c.report); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if list.Scan == "" {
		return errNoScan
	}
	list.freeTheGone(c.atWork, now)
	if err := change(&list); err != nil {
		return err
	}
	written, err := json.Marshal(list)
	if err != nil {
		return err
	}

	return atomic.Write(kept, string(written))
}

func (l *cleansing) broughtUpTo(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(raw)
	scan := hex.EncodeToString(sum[:])
	if scan == l.Scan {
		return nil
	}
	var report sourceReport
	if err := json.Unmarshal(raw, &report); err != nil {
		return fmt.Errorf("the report of the newest scan can't be read: %w", err)
	}
	l.Scan = scan
	l.Repaired = map[string][]string{}
	l.replace(func(listedFinding) bool { return true }, report.Findings)
	for _, agent := range l.Agents {
		agent.Rule, agent.Path = "", ""
	}

	return nil
}

func (l *cleansing) replace(isReplaced func(listedFinding) bool, found []sourceFinding) {
	aside := map[string]string{}
	l.Findings = slices.DeleteFunc(l.Findings, func(listed listedFinding) bool {
		if !isReplaced(listed) {
			return false
		}
		if listed.State == findingWrong {
			aside[listed.ID] = listed.Reason
		}

		return true
	})
	for _, finding := range found {
		listed := listedFinding{sourceFinding: finding, State: findingOpen}
		if reason, isWrong := aside[finding.ID]; isWrong {
			listed.State, listed.Reason = findingWrong, reason
		}
		l.Findings = append(l.Findings, listed)
	}
}

func (l *cleansing) freeTheGone(atWork []string, now time.Time) {
	for name, agent := range l.Agents {
		isGone := now.Sub(agent.Heard) >= heldWithoutACall
		if len(atWork) > 0 {
			isGone = !slices.Contains(atWork, name)
		}
		if !isGone {
			continue
		}
		l.settle(agent, findingOpen, "")
		delete(l.Agents, name)
	}
}

func (l *cleansing) settle(agent *cleanser, state findingState, reason string) {
	if agent.Path == "" {
		return
	}
	for at, listed := range l.Findings {
		if listed.Rule == agent.Rule && listed.Path == agent.Path && listed.State == findingHanded {
			l.Findings[at].State, l.Findings[at].Reason = state, reason
		}
	}
	if state == findingRepaired && !slices.Contains(l.Repaired[agent.Rule], agent.Path) {
		l.Repaired[agent.Rule] = append(l.Repaired[agent.Rule], agent.Path)
	}
	agent.Rule, agent.Path = "", ""
}

func (l *cleansing) heardOf(name string, now time.Time) *cleanser {
	if l.Agents[name] == nil {
		l.Agents[name] = &cleanser{}
	}
	l.Agents[name].Heard = now

	return l.Agents[name]
}

func (l *cleansing) next(name, wrong string, now time.Time) (string, error) {
	agent := l.heardOf(name, now)
	switch {
	case wrong != "" && agent.Path == "":
		return "", &cli.InvalidConfiguration{Reason: "you have no finding in hand to call wrong"}
	case wrong != "":
		l.settle(agent, findingWrong, wrong)
	default:
		l.settle(agent, findingRepaired, "")
	}

	open := l.openByRule()
	if agent.Tried != "" && len(open[agent.Tried]) == 0 {
		delete(l.Repaired, agent.Tried)
	}
	agent.Tried = ""
	agent.Rules = slices.DeleteFunc(agent.Rules, func(rule string) bool { return len(open[rule]) == 0 && len(l.Repaired[rule]) == 0 })
	for _, rule := range agent.Rules {
		if len(open[rule]) == 0 {
			return rule + " is empty: verify it", nil
		}
	}
	for _, rule := range agent.Rules {
		if path, isFree := l.freeFile(open[rule]); isFree {
			return l.hand(agent, rule, path), nil
		}
	}
	for _, rule := range l.freeRules(open) {
		if len(open[rule]) == 0 {
			agent.Rules = append(agent.Rules, rule)

			return rule + " is empty: verify it", nil
		}
		if path, isFree := l.freeFile(open[rule]); isFree {
			agent.Rules = append(agent.Rules, rule)

			return l.hand(agent, rule, path), nil
		}
	}
	hasOthers := len(open) > 0 || len(l.Repaired) > 0
	for _, other := range l.Agents {
		hasOthers = hasOthers || other.Path != ""
	}
	if hasOthers {
		return "Nothing is free: other agents have the rest", nil
	}

	return "Nothing is left", nil
}

func (l *cleansing) openByRule() map[string][]string {
	open := map[string][]string{}
	for _, listed := range l.Findings {
		if listed.State == findingOpen {
			open[listed.Rule] = append(open[listed.Rule], listed.Path)
		}
	}

	return open
}

func (l *cleansing) freeFile(paths []string) (string, bool) {
	for _, path := range paths {
		isHeld := false
		for _, agent := range l.Agents {
			isHeld = isHeld || agent.Path == path
		}
		if !isHeld {
			return path, true
		}
	}

	return "", false
}

func (l *cleansing) freeRules(open map[string][]string) []string {
	var rules []string
	for rule := range open {
		rules = append(rules, rule)
	}
	for rule := range l.Repaired {
		if len(open[rule]) == 0 {
			rules = append(rules, rule)
		}
	}
	rules = slices.DeleteFunc(rules, func(rule string) bool {
		for _, agent := range l.Agents {
			if slices.Contains(agent.Rules, rule) {
				return true
			}
		}

		return false
	})
	slices.SortFunc(rules, func(a, b string) int {
		return cmp.Or(cmp.Compare(len(open[b]), len(open[a])), strings.Compare(a, b))
	})

	return rules
}

func (l *cleansing) hand(agent *cleanser, rule, path string) string {
	agent.Rule, agent.Path = rule, path
	var handed []listedFinding
	for at, listed := range l.Findings {
		if listed.Rule == rule && listed.Path == path && listed.State == findingOpen {
			l.Findings[at].State = findingHanded
			handed = append(handed, listed)
		}
	}

	return strings.Join(inOneLinePerFile(handed), "\n")
}

func inOneLinePerFile(found []listedFinding) []string {
	var lines []string
	for at := 0; at < len(found); {
		first := found[at]
		var numbers []string
		for ; at < len(found) && found[at].Path == first.Path && found[at].Rule == first.Rule; at++ {
			if number := strconv.Itoa(found[at].Line); !slices.Contains(numbers, number) {
				numbers = append(numbers, number)
			}
		}
		lines = append(lines, first.Path+":"+strings.Join(numbers, ",")+" "+first.Rule)
	}

	return lines
}

// toVerify is the rule an agent asks to verify and the files to look at for it.
type toVerify struct {
	rule  string
	paths []string
}

func (l *cleansing) toVerify(name, asked string, now time.Time) (toVerify, error) {
	agent := l.heardOf(name, now)
	if agent.Rule != "" && (asked == "" || asked == agent.Rule) {
		asked = agent.Rule
		l.settle(agent, findingRepaired, "")
	}
	if asked == "" {
		open := l.openByRule()
		for _, rule := range agent.Rules {
			if len(open[rule]) == 0 {
				asked = rule
			}
		}
	}
	if asked == "" {
		return toVerify{}, &cli.InvalidConfiguration{Reason: "none of your rules is empty yet: ask for the next finding"}
	}
	if !slices.Contains(agent.Rules, asked) {
		return toVerify{}, &cli.InvalidConfiguration{Reason: asked + " is not one of your rules"}
	}

	agent.Tried = asked

	return toVerify{asked, slices.Clone(l.Repaired[asked])}, nil
}

func (l *cleansing) verified(name string, looked toVerify, report sourceReport, now time.Time) string {
	agent := l.heardOf(name, now)
	agent.Tried = ""
	l.replace(func(listed listedFinding) bool {
		return listed.Rule == looked.rule && slices.Contains(looked.paths, listed.Path)
	}, report.Findings)
	l.Repaired[looked.rule] = slices.DeleteFunc(l.Repaired[looked.rule], func(path string) bool { return slices.Contains(looked.paths, path) })
	if len(l.Repaired[looked.rule]) == 0 {
		delete(l.Repaired, looked.rule)
	}

	var left []listedFinding
	for _, listed := range l.Findings {
		if listed.Rule == looked.rule && listed.State == findingOpen {
			left = append(left, listed)
		}
	}
	if len(left) > 0 {
		return strings.Join(inOneLinePerFile(left), "\n")
	}
	agent.Rules = slices.DeleteFunc(agent.Rules, func(rule string) bool { return rule == looked.rule })

	return looked.rule + " is clean"
}
