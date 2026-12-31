package rule

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"

	"github.com/jessegall/code-commandments/contract"
	"github.com/jessegall/code-commandments/engine"
)

const itsStarts = "\x00starts"

// opening is what a rule asks of each node it starts from before it reads anything of the rest of the tree: a node that
// does not pass it adds nothing, so a rule standing on the whole tree need not be asked about it again.
type opening struct {
	// Selected says whether each node is asked as the one a rule selected, which decides how its types are read.
	Selected    bool
	Kinds       []string
	As          string
	Stages      []stage
	Definitions map[string]definition
	Parameters  string
}

// openingOf is the opening of a pipeline over the nodes of some kinds, and whether it leaves any of them out.
func openingOf(e evaluation, kinds []string, as string, pipeline []stage) (opening, bool) {
	opens := opening{Kinds: kinds, As: as, Definitions: map[string]definition{}}
	leavesOut := 0
	for _, step := range pipeline {
		if step.Where == nil && step.Reject == nil && step.Project == nil && step.Expand == nil {
			break
		}
		asked, whole := e.withinItsReads(step)
		if whole || asked.Where != nil {
			opens.Stages = append(opens.Stages, asked)
		}
		if whole && step.Project == nil || asked.Where != nil {
			leavesOut = len(opens.Stages)
		}
		if !whole {
			break
		}
	}
	opens.Stages = opens.Stages[:leavesOut]
	for _, expression := range (file{Find: find{Pipeline: opens.Stages}}).expressions() {
		e.reached(expression, func(each Expr) {
			if defined, isDefinition := e.definitions[each.Operator]; isDefinition {
				opens.Definitions[each.Operator] = defined
			}
			if each.IsReference() && each.Name() == parameterName {
				opens.Parameters = e.parameters.String()
			}
		})
	}

	return opens, leavesOut > 0
}

// withinItsReads is the part of a stage that reads no more than a file and the files it names, and whether that is all
// of it: of a where, the checks that do.
func (e evaluation) withinItsReads(step stage) (stage, bool) {
	written := file{Find: find{Pipeline: []stage{step}}}.expressions()
	if !slices.ContainsFunc(written, e.readsTheRest) {
		return step, true
	}
	if step.Where == nil || step.Where.Operator != "and" {
		return stage{}, false
	}
	checks := slices.DeleteFunc(slices.Clone(step.Where.Operands), e.readsTheRest)
	if len(checks) == 0 {
		return stage{}, false
	}

	return stage{Where: &Expr{Operator: "and", Operands: checks}}, false
}

// readsTheRest says whether an expression reads the whole tree or the rows of a relation, itself or in a definition.
func (e evaluation) readsTheRest(expression Expr) bool {
	found := false
	e.reached(expression, func(each Expr) {
		found = found || slices.Contains(readsTheWholeTree, each.Operator) || slices.Contains(rowReaders, each.Operator)
	})

	return found
}

// reached visits an expression and every definition it calls, each definition once.
func (e evaluation) reached(expression Expr, visit func(Expr)) {
	met := map[string]bool{}
	var through func(Expr)
	through = func(from Expr) {
		from.Each(func(each Expr) {
			visit(each)
			if defined, isDefinition := e.definitions[each.Operator]; isDefinition && !met[each.Operator] {
				met[each.Operator] = true
				through(defined.Expr)
			}
		})
	}
	through(expression)
}

func (o opening) identity() string {
	written, _ := json.Marshal(o)
	print := sha256.Sum256(written)

	return hex.EncodeToString(print[:]) + "\x00" + judgingBuild() + itsStarts + acrossTheTree
}

// startsIn is the nodes of some kinds in some files that pass the opening of a pipeline, in the order they are written;
// every one of them when it has no opening.
func (r rows) startsIn(files []*engine.File, kinds []string, as string, pipeline []stage) []engine.Match {
	opens, leavesOut := openingOf(r.evaluation, kinds, as, pipeline)
	if !leavesOut {
		return ofKinds(files, kinds)
	}

	return opens.startsIn(r.codebase, files, func(site engine.Match) bool {
		return len(r.stages([]row{row{}.with(as, known(site))}, opens.Stages)) > 0
	})
}

// selects is the nodes a rule standing on the whole tree selects, without those its where rules out whatever the rest
// of the tree holds.
func (r Rule) selects(codebase *engine.Codebase, asking func(site engine.Match) evaluation, kinds []string) []engine.Match {
	written, files := r.compiled().Find, codebase.Reported()
	if written.Where == nil || !r.StandsOnTheTree() || r.NamesItsLookups() {
		return ofKinds(files, kinds)
	}
	opens, leavesOut := openingOf(asking(engine.Match{}), kinds, written.As, []stage{{Where: written.Where}})
	if !leavesOut {
		return ofKinds(files, kinds)
	}
	opens.Selected = true

	return opens.startsIn(codebase, files, func(site engine.Match) bool {
		return truthOf(asking(site).evaluate(*opens.Stages[0].Where, bindings{}.with(written.As, known(site)))) != engine.False
	})
}

func (o opening) startsIn(codebase *engine.Codebase, files []*engine.File, passes func(site engine.Match) bool) []engine.Match {
	if profiling.Load() != nil || !slices.Contains(passesOn(), startsPass) {
		return ofKinds(files, o.Kinds)
	}
	starts := memories.Of(o.identity()).Starting(codebase, files, func(files []*engine.File) []engine.Match {
		return slices.DeleteFunc(ofKinds(files, o.Kinds), func(site engine.Match) bool { return !passes(site) })
	})
	passing, holding := map[*contract.Node]bool{}, map[*engine.File]bool{}
	for _, start := range starts {
		passing[start.Node()], holding[start.Source()] = true, true
	}
	held := slices.DeleteFunc(slices.Clone(files), func(file *engine.File) bool { return !holding[file] })

	return slices.DeleteFunc(ofKinds(held, o.Kinds), func(site engine.Match) bool { return !passing[site.Node()] })
}

func ofKinds(files []*engine.File, kinds []string) []engine.Match {
	return engine.KindsIn(func() []*engine.File { return files }, kinds...).Get()
}
