package rule

import (
	"fmt"
	"io"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jessegall/code-commandments/engine"
)

// CheckProfile is what each check of each rule cost while it was on: per rule and per operator or definition, how
// often it was asked, its time with and without the checks it asked, and how it answered. Rules are asked one at a
// time while it is on, so one stack of open checks serves every rule.
type CheckProfile struct {
	lock   sync.Mutex
	rule   string
	checks map[checkOf]*checkCost
	open   []openCheck
}

type checkOf struct {
	rule  string
	check string
}

type checkCost struct {
	calls                   int64
	total, own              time.Duration
	trues, falses, unknowns int64
}

type openCheck struct {
	started  time.Time
	children time.Duration
}

var profiling atomic.Pointer[CheckProfile]

func ProfileChecks() *CheckProfile {
	started := &CheckProfile{checks: map[checkOf]*checkCost{}}
	profiling.Store(started)

	return started
}

func (p *CheckProfile) Stop() {
	profiling.CompareAndSwap(p, nil)
}

func (p *CheckProfile) asking(rule string) {
	p.lock.Lock()
	p.rule = rule
	p.lock.Unlock()
}

func (p *CheckProfile) enter() {
	p.lock.Lock()
	p.open = append(p.open, openCheck{started: time.Now()})
	p.lock.Unlock()
}

func (p *CheckProfile) leave(check string, answer value) {
	p.lock.Lock()
	defer p.lock.Unlock()
	top := p.open[len(p.open)-1]
	p.open = p.open[:len(p.open)-1]
	spent := time.Since(top.started)
	if len(p.open) > 0 {
		p.open[len(p.open)-1].children += spent
	}
	cost := p.checks[checkOf{p.rule, check}]
	if cost == nil {
		cost = &checkCost{}
		p.checks[checkOf{p.rule, check}] = cost
	}
	cost.calls++
	cost.total += spent
	cost.own += spent - top.children
	switch truthOf(answer) {
	case engine.True:
		cost.trues++
	case engine.False:
		cost.falses++
	default:
		cost.unknowns++
	}
}

func (p *CheckProfile) WriteTo(out io.Writer) (int64, error) {
	p.lock.Lock()
	defer p.lock.Unlock()
	keys := make([]checkOf, 0, len(p.checks))
	for key := range p.checks {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, func(a, b checkOf) int { return int(p.checks[b].own - p.checks[a].own) })
	written, err := fmt.Fprintf(out, "rule\tcheck\tcalls\town_ms\ttotal_ms\ttrue\tfalse\tunknown\n")
	for _, key := range keys {
		if err != nil {
			break
		}
		cost := p.checks[key]
		var line int
		line, err = fmt.Fprintf(out, "%s\t%s\t%d\t%.1f\t%.1f\t%d\t%d\t%d\n", key.rule, key.check, cost.calls,
			milliseconds(cost.own), milliseconds(cost.total), cost.trues, cost.falses, cost.unknowns)
		written += line
	}

	return int64(written), err
}

func milliseconds(spent time.Duration) float64 {
	return float64(spent.Microseconds()) / 1000
}
