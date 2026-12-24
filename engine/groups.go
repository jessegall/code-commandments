package engine

import (
	"slices"
	"sync"

	"github.com/jessegall/code-commandments/contract"
)

// Mark is what a rule keeps beside one finding: the groups it is in, as it may recur with more than one other, and what the rule says about it.
type Mark struct {
	Groups []string `json:",omitempty"`
	Advice []string `json:",omitempty"`
}

// markedFinding is a finding of one rule, by the rule's name and the node it stands on.
type markedFinding struct {
	rule string
	node *contract.Node
}

// findingMarks holds the marks of the findings of a codebase's rules.
type findingMarks struct {
	mu   sync.Mutex
	held map[markedFinding]Mark
}

func (c *Codebase) findingMarks() *findingMarks {
	return Analysis(c.Whole(), "finding-marks", func(*Codebase) *findingMarks {
		return &findingMarks{held: map[markedFinding]Mark{}}
	})
}

func (m Match) Marked(rule string, mark Mark) {
	marks := m.Codebase().findingMarks()
	marks.mu.Lock()
	defer marks.mu.Unlock()

	finding := markedFinding{rule, m.node}
	held := marks.held[finding]
	marks.held[finding] = Mark{joinedWith(held.Groups, mark.Groups), joinedWith(held.Advice, mark.Advice)}
}

func (m Match) MarkOf(rule string) Mark {
	marks := m.Codebase().findingMarks()
	marks.mu.Lock()
	defer marks.mu.Unlock()

	return marks.held[markedFinding{rule, m.node}]
}

func joinedWith(held, added []string) []string {
	joined := slices.Clone(held)
	for _, one := range added {
		if !slices.Contains(joined, one) {
			joined = append(joined, one)
		}
	}

	return joined
}
