package rule

import (
	"encoding/binary"
	"hash/fnv"
	"slices"
	"sync"

	"github.com/jessegall/code-commandments/engine"
)

// LookingUp is a rule whose answer for a file can turn on any file of the tree, but only through lookups it can name:
// who refers to a symbol, who overrides it, what lies below a type. It says so itself, and judges naming them.
type LookingUp interface {
	NamesItsLookups() bool
	FindNamingLookups(codebase *engine.Codebase) ([]engine.Match, map[string][]uint64)
	JudgedIn(codebase *engine.Codebase) *engine.Codebase
}

// NamesWhatItAsks says whether a rule that stands on the whole tree is asked again only for the files whose lookups or
// groups changed.
func NamesWhatItAsks(detector Detector) bool {
	looking, looks := detector.(LookingUp)
	gathering, gathers := detector.(Gathering)

	return looks && looking.NamesItsLookups() || gathers && gathering.GathersGroups()
}

// askingByLookups is how such a rule finds in a codebase, and what each of its lookups gives there.
func askingByLookups(detector Detector, codebase *engine.Codebase) (engine.LookingFind, func(lookup uint64) uint64) {
	if gathering, gathers := detector.(Gathering); gathers && gathering.GathersGroups() {
		return gathering.Gather(codebase, memories.Of(identified(detector)+itsGroups+acrossTheTree))
	}
	looking := detector.(LookingUp)

	return looking.FindNamingLookups, whatLookupsGive(looking, codebase)
}

// The kinds of lookup a rule names. Each gives nodes of other files, or for the last two one list for the whole program.
const (
	lookedForReferrers    = "referrers"
	lookedForOverriders   = "overriders"
	lookedForSubtypes     = "subtypes"
	lookedForDeclarations = "declarations"
	lookedForEnums        = "programEnums"
	lookedForTypeNames    = "programTypeNames"
)

// lookup is the print a lookup is named by, the same in every run and every checkout.
func lookup(codebase *engine.Codebase, kind, symbol string) uint64 {
	print := fnv.New64a()
	print.Write([]byte(kind + "\x00" + codebase.Unrooted(symbol)))

	return print.Sum64()
}

// lookups gathers what a judging looks up in the whole tree, file by file, and within a file per definition, so an
// answer a definition kept for one file names its lookups again for the next.
type lookups struct {
	codebase *engine.Codebase
	open     [][]uint64
}

func (l *lookups) note(kind, symbol string) {
	if l == nil || symbol == "" && kind != lookedForEnums && kind != lookedForTypeNames {
		return
	}
	l.join([]uint64{lookup(l.codebase, kind, symbol)})
}

func (l *lookups) join(made []uint64) {
	if l == nil || len(made) == 0 || len(l.open) == 0 {
		return
	}
	top := len(l.open) - 1
	l.open[top] = append(l.open[top], made...)
}

func (l *lookups) begin() {
	if l != nil {
		l.open = append(l.open, nil)
	}
}

// end gives what was looked up since the last begin, each lookup once, and counts it for what stands around it.
func (l *lookups) end() []uint64 {
	if l == nil {
		return nil
	}
	top := len(l.open) - 1
	made := l.open[top]
	l.open = l.open[:top]
	slices.Sort(made)
	made = slices.Clip(slices.Compact(made))
	l.join(made)

	return made
}

// declarations is every node of the tree that declares a symbol, named as a lookup.
func (e evaluation) declarations(symbol string) []engine.Match {
	return e.declarationsIn(e.codebase, symbol)
}

func (e evaluation) declarationsIn(codebase *engine.Codebase, symbol string) []engine.Match {
	e.looked.note(lookedForDeclarations, symbol)

	return codebase.Declarations(symbol)
}

// NamesItsLookups says whether everything that makes the rule stand on the whole tree is a lookup it can name: no row
// of the whole program, and no list of every text in it. A rule that reports another node than the one it
// asks about may report it in another file, whose answer would then hang on lookups made for this one.
func (r Rule) NamesItsLookups() bool {
	return r.StandsOnTheTree() && r.reportsWhatItSelects() && r.read.Find.From == nil && len(r.read.Find.Relations) == 0 && !r.readsMoreThanItNames()
}

func (r Rule) readsMoreThanItNames() bool {
	return r.applies(func(operator string) bool { return operator == "programTexts" || slices.Contains(rowReaders, operator) })
}

func (r Rule) reportsWhatItSelects() bool {
	emit := r.read.Find.Emit

	return emit == nil || emit.IsReference() && len(emit.Reference) == 1 && emit.Name() == r.read.Find.As
}

func (r Rule) JudgedIn(codebase *engine.Codebase) *engine.Codebase {
	return codebase.Of(judgedLanguages(r.engines)...)
}

// FindNamingLookups is what the rule finds, and what it looked up in the whole tree for each file it found it in.
func (r Rule) FindNamingLookups(codebase *engine.Codebase) ([]engine.Match, map[string][]uint64) {
	looked := map[string][]uint64{}
	judged := r.judge(r.JudgedIn(codebase), looked)

	return judged.Found, looked
}

type lookupsGive struct{}

// whatLookupsGive is the print of what each lookup gives in a codebase: the files its nodes lie in, each by its own
// contents and those of the files it read, as a rule may read on from there.
func whatLookupsGive(rule LookingUp, codebase *engine.Codebase) func(lookup uint64) uint64 {
	part := rule.JudgedIn(codebase)

	return engine.Analysis(part, lookupsGive{}, func(part *engine.Codebase) func(uint64) uint64 {
		standing, _ := codebase.PrintAcross()
		found := map[uint64][]engine.Match{}
		for kind, bySymbol := range map[string]map[string][]engine.Match{
			lookedForReferrers:    codebase.Whole().ReferrersBySymbol(),
			lookedForOverriders:   codebase.Whole().OverridersBySymbol(),
			lookedForDeclarations: codebase.Whole().DeclarationsBySymbol(),
			lookedForSubtypes:     evaluation{codebase: part}.subtypesBySupertype(),
		} {
			for symbol, matches := range bySymbol {
				print := lookup(part, kind, symbol)
				found[print] = append(found[print], matches...)
			}
		}
		listed := map[uint64]func() uint64{
			lookup(part, lookedForEnums, ""):     sync.OnceValue(func() uint64 { return printOfList(programEnums(part)) }),
			lookup(part, lookedForTypeNames, ""): sync.OnceValue(func() uint64 { return printOfList(programTypeNames(part)) }),
		}
		var given sync.Map

		return func(lookup uint64) uint64 {
			if list, isList := listed[lookup]; isList {
				return list()
			}
			if print, known := given.Load(lookup); known {
				return print.(uint64)
			}
			var files []*engine.File
			for _, match := range found[lookup] {
				if len(files) == 0 || files[len(files)-1] != match.Source() {
					files = append(files, match.Source())
				}
			}
			prints := make([]uint64, 0, len(files))
			for _, file := range files {
				print, _ := standing(file)
				prints = append(prints, print)
			}
			slices.Sort(prints)
			print := engine.PrintOfAll(prints)
			given.Store(lookup, print)

			return print
		}
	})
}

func printOfList(items []value) uint64 {
	print := fnv.New64a()
	for _, item := range items {
		print.Write(binary.LittleEndian.AppendUint64(nil, uint64(len(item.String()))))
		print.Write([]byte(item.String()))
	}

	return print.Sum64()
}
