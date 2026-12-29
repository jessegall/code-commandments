package rule

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/jessegall/code-commandments/contract"
)

// pass is one optimisation a rule is compiled through, in the order passes lists them. Each answers every site as the
// rule written does; COMMANDMENTS_RULE_PASSES_OFF names those switched off, comma separated, or "all", so a test can
// prove a pass changes no finding.
type pass struct {
	name string
	run  func(file) file
}

var passes = []pass{{"order", orderedFile}, {"file", fileAsked}}

func passesOn() []string {
	off := strings.Split(os.Getenv("COMMANDMENTS_RULE_PASSES_OFF"), ",")
	var on []string
	for _, each := range passes {
		if !slices.Contains(off, "all") && !slices.Contains(off, each.name) {
			on = append(on, each.name)
		}
	}

	return on
}

// costs are what the operators that walk a subtree, the nodes around one, a type hierarchy or the whole program ask
// beyond the one every expression costs.
var costs = map[string]int{
	"ownDescendants": 20, "descendants": 20, "fingerprint": 20, "referrers": 15, "subtypes": 15, "overriders": 15,
	"ancestors": 12, "ownAncestors": 12, "syntaxWeight": 10, "assignable": 10, "enclosing": 8, "commentsOf": 8,
	"filter": 5, "map": 5, "some": 5, "every": 5, "none": 5, "matchesText": 3,
}

// costing is what expressions cost over one rule's definitions, each definition worked out once.
type costing struct {
	definitions map[string]definition
	held        map[string]int
}

// of is how much an expression asks of the tree, a definition it calls counted whole, and those that one calls too.
func (c costing) of(expression Expr) int {
	total := 0
	expression.Each(func(each Expr) {
		total += 1 + costs[each.Operator]
		defined, isDefinition := c.definitions[each.Operator]
		if !isDefinition {
			return
		}
		whole, isHeld := c.held[each.Operator]
		if !isHeld {
			whole = c.of(defined.Expr)
			c.held[each.Operator] = whole
		}
		total += whole
	})

	return total
}

// ordered is the expression with the operands of every conjunction and disjunction asked cheapest first. Those operands
// are independent pure predicates in one scope: a name an iterator binds holds only inside its own operand, so none
// reads what another binds, and Kleene's three-valued and and or answer the same in any order. A case, an iterator
// and every other operator keep the order written.
func ordered(expression Expr, cost costing) Expr {
	if !expression.IsCall() {
		return expression
	}
	reordered := expression
	reordered.Operands = make([]Expr, len(expression.Operands))
	for at, operand := range expression.Operands {
		reordered.Operands[at] = ordered(operand, cost)
	}
	if expression.Operator == "and" || expression.Operator == "or" {
		slices.SortStableFunc(reordered.Operands, func(a, b Expr) int { return cost.of(a) - cost.of(b) })
	}

	return reordered
}

func compiled(read file) file {
	on, made := passesOn(), read
	for _, each := range passes {
		if slices.Contains(on, each.name) {
			made = each.run(made)
		}
	}

	return made
}

func orderedFile(read file) file {
	made, cost := read, costing{read.Definitions, map[string]int{}}
	made.Definitions = map[string]definition{}
	for name, defined := range read.Definitions {
		made.Definitions[name] = definition{defined.Args, ordered(defined.Expr, cost), defined.Kept}
	}
	for _, written := range []**Expr{&made.Find.Where, &made.Find.Having} {
		if *written != nil {
			orderedExpr := ordered(**written, cost)
			*written = &orderedExpr
		}
	}

	return made
}

// fileAsked finds the checks of where that read nothing of a node but its file, such as whether that is a test file or
// where it lies, so a judging asks them once a file.
func fileAsked(read file) file {
	made, where := read, read.Find.Where
	if where == nil || read.Find.From != nil {
		return made
	}
	checks := []Expr{*where}
	if where.Operator == "and" {
		checks = where.Operands
	}
	for _, each := range checks {
		if readsOnlyTheFile(each, map[string]bool{read.Find.As: false}, read.Definitions) {
			made.ofTheFile = append(made.ofTheFile, each)
		}
	}

	return made
}

// readsOnlyTheFile says whether an expression reads nothing of the selected node but its file, through every definition
// it calls. The names in scope each say whether they hold such an answer already, or the node itself; a name bound
// further in, by an iterator, is in no scope here and so reads as neither.
func readsOnlyTheFile(expression Expr, scope map[string]bool, definitions map[string]definition) bool {
	if expression.IsReference() {
		ofTheFile, isBound := scope[expression.Name()]
		if !isBound {
			return expression.Name() == parameterName
		}

		return ofTheFile || len(expression.Reference) > 1 && expression.Reference[1] == "file"
	}
	if defined, isDefinition := definitions[expression.Operator]; isDefinition {
		own := map[string]bool{}
		for at, name := range defined.Args {
			handed := expression.Operands[at]
			own[name] = readsOnlyTheFile(handed, scope, definitions)
			if !own[name] && !isTheNode(handed, scope) {
				return false
			}
		}

		return readsOnlyTheFile(defined.Expr, own, definitions)
	}
	for _, each := range slices.Concat(expression.Operands, slices.Collect(maps.Values(expression.Arms))) {
		if !readsOnlyTheFile(each, scope, definitions) {
			return false
		}
	}

	return true
}

func isTheNode(expression Expr, scope map[string]bool) bool {
	if !expression.IsReference() || len(expression.Reference) != 1 {
		return false
	}
	ofTheFile, isBound := scope[expression.Name()]

	return isBound && !ofTheFile
}

// CacheKey is the digest a compiled rule is kept under: the effective rule with every definition it calls, the
// contract versions it reads, and the passes it is compiled through. Changing a definition the rule composes changes the key.
func (r Rule) CacheKey() string {
	effective, _ := json.Marshal(struct {
		Engines     engines
		Parameters  map[string]parameter
		Definitions map[string]definition
		Find        find
		Contract    []int
		Passes      []string
	}{r.read.Engine, r.read.Parameters, r.read.Definitions, r.read.Find, contract.SupportedVersions, passesOn()})
	sum := sha256.Sum256(effective)

	return hex.EncodeToString(sum[:])
}

// compiledRules holds each compiled rule by its cache key, once per process.
var compiledRules sync.Map

func (r Rule) compiled() file {
	key := r.CacheKey()
	if held, found := compiledRules.Load(key); found {
		return held.(file)
	}
	made := compiled(r.read)
	compiledRules.Store(key, made)

	return made
}

func (e Expr) MarshalJSON() ([]byte, error) {
	switch {
	case e.IsReference():
		return json.Marshal("$" + strings.Join(e.Reference, "."))
	case e.IsCall():
		items := []any{e.Operator}
		for _, operand := range e.Operands {
			items = append(items, operand)
		}

		return json.Marshal(items)
	case e.IsArms():
		return json.Marshal(e.Arms)
	}

	return json.Marshal(e.Value)
}

func (b binding) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{b.Name, b.Expr})
}
