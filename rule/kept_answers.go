package rule

import (
	"hash/maphash"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/jessegall/code-commandments/contract"
	"github.com/jessegall/code-commandments/engine"
)

// keptAnswers holds, for one judging, the answer of each definition by the values it was handed and the language of
// the site asking: a definition sees only its own arguments, so the same arguments give the same answer, and a
// callee's calls, a type's supertypes or what a value converts to are worked out once, not once per site. A definition
// that reads the whole program or is written kept is held from its first answer; any other from the second time it
// is asked with the same values, so an answer asked once costs no room, and no more than mostAnswersHeld of those
// are held at once.
type keptAnswers struct {
	kept    map[string]bool
	seed    maphash.Seed
	asked   *askedBefore
	held    atomic.Int64
	answers sync.Map
}

const (
	askedBeforeSlots = 1 << 16
	mostAnswersHeld  = 1 << 20
)

type askedBefore [askedBeforeSlots]atomic.Uint64

// askedTables are the tables judgings are done with, half a megabyte each and one for every rule judged.
var askedTables = sync.Pool{New: func() any { return new(askedBefore) }}

// done hands the table back, emptied, for the next judging.
func (k *keptAnswers) done() {
	clear(k.asked[:])
	askedTables.Put(k.asked)
	k.asked = nil
}

var answersAsked atomic.Int64

type answerKey struct {
	definition string
	language   contract.Language
	arguments  [3]value
}

func keepingAnswers(definitions map[string]definition) *keptAnswers {
	reads := map[string]bool{}
	for name, defined := range definitions {
		defined.Expr.Each(func(each Expr) {
			reads[name] = reads[name] || each.IsCall() && slices.Contains(readsTheWholeTree, each.Operator)
		})
	}
	for grew := true; grew; {
		grew = false
		for name, defined := range definitions {
			if reads[name] {
				continue
			}
			defined.Expr.Each(func(each Expr) {
				if each.IsCall() && reads[each.Operator] && !reads[name] {
					reads[name], grew = true, true
				}
			})
		}
	}

	for name, defined := range definitions {
		reads[name] = reads[name] || defined.Kept
	}

	return &keptAnswers{kept: reads, seed: maphash.MakeSeed(), asked: askedTables.Get().(*askedBefore)}
}

// keptAnswer is an answer with what was looked up in the whole tree to give it.
type keptAnswer struct {
	value
	looked []uint64
}

func (k *keptAnswers) answer(name string, site engine.Match, arguments []value, looked *lookups, ask func() value) value {
	key, keyed := k.keyOf(name, site, arguments)
	if !keyed {
		engine.CountedCheck()

		return ask()
	}
	if kept, found := k.answers.Load(key); found {
		answer := kept.(keptAnswer)
		looked.join(answer.looked)

		return answer.value
	}
	answersAsked.Add(1)
	engine.CountedCheck()
	looked.begin()
	answered := ask()
	made := looked.end()
	if k.kept[name] || k.askedBefore(key) && k.held.Add(1) <= mostAnswersHeld {
		k.answers.Store(key, keptAnswer{answered, made})
	}

	return answered
}

func (k *keptAnswers) askedBefore(key answerKey) bool {
	print := maphash.Comparable(k.seed, key)

	return k.asked[print%askedBeforeSlots].Swap(print) == print
}

func (k *keptAnswers) keyOf(name string, site engine.Match, arguments []value) (answerKey, bool) {
	if k == nil || len(arguments) > len(answerKey{}.arguments) {
		return answerKey{}, false
	}
	key := answerKey{definition: name}
	if source := site.Source(); source != nil {
		key.language = source.Language()
	}
	for at, argument := range arguments {
		switch argument.held.(type) {
		case nil, string, bool, int, int64, float64, engine.Match:
			key.arguments[at] = argument
		default:
			return answerKey{}, false
		}
	}

	return key, true
}
