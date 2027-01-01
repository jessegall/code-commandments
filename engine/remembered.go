package engine

import (
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jessegall/code-commandments/cache"
	"github.com/jessegall/code-commandments/contract"
)

// Verdict is one file's remembered answers, in memory and as they are kept outside it: the fingerprint of its contents, when it was last used, the rules that judged it as one bit per rule number, the nodes each of those rules found in it, and the marks of those findings where a rule marks them.
type Verdict struct {
	Fingerprint uint64
	Used        int64
	Judged      []uint64
	Found       map[int][]int    `json:",omitempty"`
	Marks       map[int][]Mark   `json:",omitempty"`
	Looked      map[int][]Looked `json:",omitempty"`
	// inUse says whether the answers were asked for since the memory was last saved, which is by the run going on: those
	// are never forgotten to make room for others.
	inUse bool
}

// Looked is what a rule found in a file and what it looked up in the whole tree to find it: the lookups by their print,
// and the print of all they gave. The answer stands in every tree where the same lookups give the same.
type Looked struct {
	Up   []uint64
	Gave uint64
	// Keys are the groups the file has a part in, for a rule that groups what it reads over the whole tree.
	Keys  []uint64 `json:",omitempty"`
	Found []int    `json:",omitempty"`
	Marks []Mark   `json:",omitempty"`
}

// mostLooked is how many trees one version of a file keeps an answer of a rule for, the newest first: the checkouts of a
// project take turns, and each finds its own.
const mostLooked = 4

// Memory is what a set of rules knows of the files it has judged, by a fingerprint of their contents and whether the file is a test, the one fact of its path a rule reads: one entry per file however many rules judged it, kept until the fingerprint expires.
type Memory struct {
	now     func() time.Time
	mu      sync.Mutex
	files   map[uint64]*Verdict
	swept   time.Time
	changed bool
	most    int
}

// Remembered is one rule's place in a memory: a file the rule has judged is answered with the findings the rule had in it.
type Remembered struct {
	*Memory
	rule    int
	marking string
	// gives is the print of what a lookup gives in the tree being judged, for a rule whose answers name their lookups.
	gives func(lookup uint64) uint64
}

func (r *Remembered) Marking(rule string) *Remembered {
	return &Remembered{Memory: r.Memory, rule: r.rule, marking: rule}
}

// unjudged is a file the detector has to be asked about, and the fingerprint its answer is remembered under.
type unjudged struct {
	file        *File
	fingerprint uint64
	printed     bool
}

func NewMemory(now func() time.Time) *Memory {
	return &Memory{now: now, files: map[uint64]*Verdict{}, swept: now()}
}

func (m *Memory) Rule(number int) *Remembered {
	return &Remembered{Memory: m, rule: number}
}

func (m *Memory) Restore(verdicts []Verdict) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := m.now()
	m.files = make(map[uint64]*Verdict, len(verdicts))

	for _, verdict := range verdicts {
		if expired(verdict.Used, now) {
			m.changed = true

			continue
		}

		m.files[verdict.Fingerprint] = &verdict
	}
}

func (m *Memory) AtMost(files int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.most = files
}

func (v *Verdict) judgedBy(rule int) bool {
	return rule/64 < len(v.Judged) && v.Judged[rule/64]&(1<<(rule%64)) != 0
}

func (v *Verdict) judged(rule int, found []int, marks []Mark) {
	for len(v.Judged) <= rule/64 {
		v.Judged = append(v.Judged, 0)
	}

	v.Judged[rule/64] |= 1 << (rule % 64)

	delete(v.Marks, rule)

	if len(found) == 0 {
		delete(v.Found, rule)

		return
	}

	if len(marks) > 0 {
		if v.Marks == nil {
			v.Marks = map[int][]Mark{}
		}

		v.Marks[rule] = marks
	}

	if v.Found == nil {
		v.Found = map[int][]int{}
	}

	v.Found[rule] = found
}

func (r *Remembered) Find(codebase *Codebase, find func(*Codebase) []Match) []Match {
	return r.finding(codebase, find, (*File).fingerprint)
}

func (r *Remembered) FindAcross(codebase *Codebase, find func(*Codebase) []Match) []Match {
	across := Analysis(codebase, printsAcrossKey{}, printsAcrossOf)
	if !across.whole {
		return find(codebase)
	}

	return r.finding(codebase, find, across.of)
}

// FindOverTheTree is what a rule standing on the whole tree finds. Once it was asked about every file of a tree, one
// entry says so for the tree and only the files it found something in are kept, as every edit makes a tree of its own.
func (r *Remembered) FindOverTheTree(codebase *Codebase, find func(*Codebase) []Match) []Match {
	over := Analysis(codebase, printsOverTheTreeKey{}, printsOverTheTreeOf)
	if !over.whole {
		return find(codebase)
	}
	opened := codebase.opened()
	if found, known := r.foundInTree(over, codebase.owned(), codebase.reporting); known {
		CountedRemembered(len(opened))

		return found
	}
	if len(opened) < len(codebase.owned()) {
		return r.finding(codebase, find, over.of)
	}
	CountedJudged(len(opened))
	found := slices.DeleteFunc(find(codebase), func(match Match) bool { return match.file.dependency })
	asked := map[string]unjudged{}
	for _, match := range found {
		print, printed := over.of(match.file)
		asked[match.File()] = unjudged{match.file, print, printed}
	}
	if r.remember(asked, found, nil) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.fresh(over.asked(), r.now()).judged(r.rule, foundIn(len(asked)), nil)
		r.changed = true
	}

	return found
}

// asked is the print of the entry that says a rule was asked about every file of the tree.
func (p printsAcross) asked() uint64 {
	return combined(p.tree, uint64(len(p.own)))
}

// foundIn is how an entry for a whole tree holds the number of files a rule found something in, so a tree of which a
// file was forgotten is asked again.
func foundIn(files int) []int {
	if files == 0 {
		return nil
	}

	return []int{files}
}

// foundInTree is what a rule found in the files reported of a tree it was asked about whole.
func (r *Remembered) foundInTree(over printsAcross, files []*File, reporting map[string]bool) ([]Match, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := r.now()
	asked, held := r.files[over.asked()]
	if !held || expired(asked.Used, now) || !asked.judgedBy(r.rule) {
		return nil, false
	}
	var found []Match
	holding := 0
	if len(asked.Found[r.rule]) > 0 {
		for _, file := range files {
			print, printed := over.of(file)
			ids, marks, known := r.known(unjudged{file, print, printed}, now)
			if !known || len(ids) == 0 {
				continue
			}
			holding++
			if len(reporting) == 0 || reporting[file.Path] {
				found = append(found, r.answered(file, ids, marks)...)
			}
		}
	}
	if !slices.Equal(asked.Found[r.rule], foundIn(holding)) {
		return nil, false
	}
	asked.inUse = true
	r.renew(asked, now)

	return found, true
}

// LookingFind is what a rule found in a codebase, and what it looked up in the whole tree for each file it was asked about.
type LookingFind func(codebase *Codebase) (found []Match, looked map[string][]uint64)

// FindLookingUp is FindAcross for a rule that says what it looked up in the whole tree: a file is asked again only when
// it, a file it read or what one of those lookups gives has changed.
func (r *Remembered) FindLookingUp(codebase *Codebase, find LookingFind, gives func(lookup uint64) uint64) []Match {
	across := Analysis(codebase, printsAcrossKey{}, printsAcrossOf)
	if !across.whole {
		found, _ := find(codebase)

		return found
	}

	return r.lookingUp(gives).asking(codebase, find, across.of)
}

// Parts is what a rule read in each file a codebase reports to put it into groups, asked only for the files it does not
// remember or whose lookups give something else now.
func (r *Remembered) Parts(codebase *Codebase, read func(paths []string) map[string]Looked, gives func(lookup uint64) uint64) map[string]Looked {
	across := Analysis(codebase.Whole(), printsAcrossKey{}, printsAcrossOf)
	asking := r.lookingUp(gives)
	parts := map[string]Looked{}
	prints := map[string]uint64{}
	var unknown []string

	r.mu.Lock()
	now := r.now()
	for _, file := range codebase.opened() {
		print, printed := across.of(file)
		verdict, held := r.files[print]
		if printed && held && !expired(verdict.Used, now) {
			if part, known := asking.answerIn(verdict); known {
				verdict.inUse = true
				r.renew(verdict, now)
				parts[file.Path] = part

				continue
			}
		}
		unknown = append(unknown, file.Path)
		if printed {
			prints[file.Path] = print
		}
	}
	r.mu.Unlock()

	fresh := read(unknown)
	r.mu.Lock()
	defer r.mu.Unlock()
	for path, part := range fresh {
		part.Gave = asking.gaveAll(part.Up)
		parts[path] = part
		if print, printed := prints[path]; printed {
			r.fresh(print, now).lookedUp(r.rule, part)
			r.changed = true
		}
	}

	return parts
}

// Starting is the nodes of some files that pass what a rule asks of them alone, asked only of the files it does not
// remember. A file is remembered here under what it and the files it read hold, so an edit elsewhere asks it nothing.
func (r *Remembered) Starting(codebase *Codebase, files []*File, read func(files []*File) []Match) []Match {
	across := Analysis(codebase, printsAcrossKey{}, printsAcrossOf)
	if !across.whole {
		return read(files)
	}
	passing, asked, twins := r.recalled(printsOf(files, across.of))
	if len(asked) == 0 {
		return passing
	}
	unread := slices.DeleteFunc(slices.Clone(files), func(file *File) bool {
		_, isAsked := asked[file.Path]

		return !isAsked && !slices.Contains(twins, file.Path)
	})
	started := read(unread)
	r.remember(asked, slices.DeleteFunc(slices.Clone(started), func(start Match) bool { return slices.Contains(twins, start.File()) }), nil)

	return append(passing, started...)
}

func (r *Remembered) lookingUp(gives func(lookup uint64) uint64) *Remembered {
	return &Remembered{Memory: r.Memory, rule: r.rule, marking: r.marking, gives: gives}
}

// PrintAcross is what a rule that reads across files remembers a file of this codebase under, and whether every file
// has such a print.
func (c *Codebase) PrintAcross() (func(*File) (uint64, bool), bool) {
	across := Analysis(c, printsAcrossKey{}, printsAcrossOf)

	return across.of, across.whole
}

func (r *Remembered) FindForward(codebase *Codebase, find func(*Codebase) []Match) []Match {
	forward := Analysis(codebase, printsForwardKey{}, printsForwardOf)
	if !forward.whole {
		return find(codebase)
	}

	return r.finding(codebase, find, forward.of)
}

func (r *Remembered) KnownClean(codebase *Codebase) bool {
	return r.knownCleanUnder(codebase, (*File).fingerprint)
}

func (r *Remembered) KnownCleanAcross(codebase *Codebase) bool {
	across := Analysis(codebase, printsAcrossKey{}, printsAcrossOf)

	return across.whole && r.knownCleanUnder(codebase, across.of)
}

func (r *Remembered) KnownCleanLookingUp(codebase *Codebase, gives func(lookup uint64) uint64) bool {
	across := Analysis(codebase, printsAcrossKey{}, printsAcrossOf)

	return across.whole && r.lookingUp(gives).knownCleanUnder(codebase, across.of)
}

func (r *Remembered) KnownCleanOverTheTree(codebase *Codebase) bool {
	over := Analysis(codebase, printsOverTheTreeKey{}, printsOverTheTreeOf)

	if !over.whole {
		return false
	}
	if found, known := r.foundInTree(over, codebase.owned(), codebase.reporting); known {
		return len(found) == 0
	}

	return r.knownCleanUnder(codebase, over.of)
}

func (r *Remembered) KnownCleanForward(codebase *Codebase) bool {
	forward := Analysis(codebase, printsForwardKey{}, printsForwardOf)

	return forward.whole && r.knownCleanUnder(codebase, forward.of)
}

func (r *Remembered) knownCleanUnder(codebase *Codebase, printOf func(*File) (uint64, bool)) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := r.now()
	for _, file := range codebase.opened() {
		print, printed := printOf(file)
		if found, _, known := r.known(unjudged{file, print, printed}, now); !known || len(found) > 0 {
			return false
		}
	}

	return true
}

func (r *Remembered) finding(codebase *Codebase, find func(*Codebase) []Match, printOf func(*File) (uint64, bool)) []Match {
	return r.asking(codebase, func(codebase *Codebase) ([]Match, map[string][]uint64) { return find(codebase), nil }, printOf)
}

func (r *Remembered) asking(codebase *Codebase, find LookingFind, printOf func(*File) (uint64, bool)) []Match {
	opened := codebase.opened()
	answered, asked, twins := r.recalled(printsOf(opened, printOf))
	CountedJudged(len(asked))
	CountedRemembered(len(opened) - len(asked) - len(twins))

	if len(asked) == 0 {
		return answered
	}

	found, looked := find(codebase.Reporting(slices.Collect(maps.Keys(asked))...))
	matches := slices.DeleteFunc(found, func(match Match) bool {
		_, inAsked := asked[match.File()]
		return !inAsked
	})
	r.remember(asked, matches, looked)
	answered = append(answered, matches...)

	if len(twins) == 0 {
		return answered
	}

	return append(answered, r.asking(codebase.Reporting(twins...), find, printOf)...)
}

func printsOf(files []*File, printOf func(*File) (uint64, bool)) []unjudged {
	prints := make([]unjudged, len(files))

	for at, file := range files {
		fingerprint, printed := printOf(file)
		prints[at] = unjudged{file, fingerprint, printed}
	}

	return prints
}

func (r *Remembered) recalled(files []unjudged) ([]Match, map[string]unjudged, []string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := r.now()
	r.sweep(now)

	var answered []Match
	var twins []string
	asked := map[string]unjudged{}
	beingAsked := map[uint64]bool{}

	for _, one := range files {
		if found, marks, known := r.known(one, now); known {
			answered = append(answered, r.answered(one.file, found, marks)...)

			continue
		}

		if one.printed && beingAsked[one.fingerprint] {
			twins = append(twins, one.file.Path)

			continue
		}

		beingAsked[one.fingerprint] = one.printed
		asked[one.file.Path] = one
	}

	return answered, asked, twins
}

func (r *Remembered) answered(file *File, found []int, marks []Mark) []Match {
	matches := make([]Match, len(found))

	for at, id := range found {
		matches[at] = file.Match(id)

		if at < len(marks) {
			matches[at].Marked(r.marking, marks[at])
		}
	}

	return matches
}

func (r *Remembered) known(one unjudged, now time.Time) ([]int, []Mark, bool) {
	verdict, held := r.files[one.fingerprint]
	if !one.printed || !held || expired(verdict.Used, now) {
		return nil, nil, false
	}

	answer, known := r.answerIn(verdict)
	if !known || !one.file.holdsNodes(answer.Found) {
		return nil, nil, false
	}

	verdict.inUse = true
	r.renew(verdict, now)

	return answer.Found, answer.Marks, true
}

// answerIn is the rule's answer an entry holds: the one that needed no lookup, else the one whose lookups give in this
// tree what they gave then.
func (r *Remembered) answerIn(verdict *Verdict) (Looked, bool) {
	if verdict.judgedBy(r.rule) {
		return Looked{Found: verdict.Found[r.rule], Marks: verdict.Marks[r.rule]}, true
	}
	if r.gives == nil {
		return Looked{}, false
	}
	for _, each := range verdict.Looked[r.rule] {
		if each.Gave == r.gaveAll(each.Up) {
			return each, true
		}
	}

	return Looked{}, false
}

func (r *Remembered) gaveAll(lookups []uint64) uint64 {
	gave := make([]uint64, len(lookups))
	for at, lookup := range lookups {
		gave[at] = r.gives(lookup)
	}

	return combined(gave...)
}

// lookedUp keeps an answer that stands on lookups, in place of one the same lookups with the same outcome gave before.
func (v *Verdict) lookedUp(rule int, answer Looked) {
	others := slices.DeleteFunc(slices.Clone(v.Looked[rule]), func(each Looked) bool {
		return each.Gave == answer.Gave && slices.Equal(each.Up, answer.Up)
	})
	if v.Looked == nil {
		v.Looked = map[int][]Looked{}
	}
	kept := append([]Looked{answer}, others...)
	v.Looked[rule] = kept[:min(len(kept), mostLooked)]
}

// renew restarts the clock of an answer just used, so an answer in use is never pruned.
func (m *Memory) renew(verdict *Verdict, now time.Time) {
	if stale(verdict.Used, now) {
		verdict.Used = now.UnixNano()
		m.changed = true
	}
}

func expired(at int64, now time.Time) bool {
	return now.Sub(time.Unix(0, at)) >= cache.AnswersKeptFor()
}

func stale(at int64, now time.Time) bool {
	return now.Sub(time.Unix(0, at)) >= cache.AnswersRenewedAfter
}

func (m *Memory) sweep(now time.Time) {
	if now.Sub(m.swept) < cache.SweptEvery() {
		return
	}

	m.swept = now
	m.forgetExpired(now)
}

func (m *Memory) forgetExpired(now time.Time) {
	for fingerprint, verdict := range m.files {
		if !expired(verdict.Used, now) {
			continue
		}

		delete(m.files, fingerprint)
		m.changed = true
	}
}

func (m *Memory) Changed() bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.sweep(m.now())

	return m.changed
}

func (m *Memory) Verdicts() []Verdict {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.forgetExpired(m.now())
	m.changed = false

	now := m.now().UnixNano()
	verdicts := make([]Verdict, 0, len(m.files))
	for _, verdict := range m.files {
		kept := verdict.copied()
		if verdict.inUse {
			kept.Used, verdict.Used, verdict.inUse = now, now, false
		}
		verdicts = append(verdicts, kept)
	}

	return verdicts
}

func (v *Verdict) copied() Verdict {
	return Verdict{Fingerprint: v.Fingerprint, Used: v.Used, Judged: slices.Clone(v.Judged), Found: maps.Clone(v.Found), Marks: maps.Clone(v.Marks), Looked: maps.Clone(v.Looked)}
}

func MergedVerdicts(older, newer []Verdict, renumbered []int, now time.Time) []Verdict {
	merged := make([]Verdict, 0, len(older)+len(newer))
	at := make(map[uint64]int, len(older)+len(newer))

	for _, verdict := range older {
		if expired(verdict.Used, now) {
			continue
		}

		at[verdict.Fingerprint] = len(merged)
		merged = append(merged, verdict.copied())
	}

	for _, verdict := range newer {
		place, held := at[verdict.Fingerprint]
		if !held {
			place = len(merged)
			at[verdict.Fingerprint] = place
			merged = append(merged, Verdict{Fingerprint: verdict.Fingerprint})
		}

		into := &merged[place]
		into.Used = max(into.Used, verdict.Used)

		for rule, number := range renumbered {
			if verdict.judgedBy(rule) {
				into.judged(number, verdict.Found[rule], verdict.Marks[rule])
			}
			for _, answer := range slices.Backward(verdict.Looked[rule]) {
				into.lookedUp(number, answer)
			}
		}
	}

	return merged
}

// Newest are the verdicts used last, at most as many as given.
func Newest(verdicts []Verdict, most int) []Verdict {
	if len(verdicts) <= most {
		return verdicts
	}
	slices.SortStableFunc(verdicts, func(one, other Verdict) int { return cmp.Compare(other.Used, one.Used) })

	return slices.Clip(verdicts[:most])
}

// remember keeps what a rule found in the files it was asked about, and says whether it could keep all of it.
func (r *Remembered) remember(asked map[string]unjudged, matches []Match, looked map[string][]uint64) bool {
	found := map[string][]int{}
	marks := map[string][]Mark{}
	unanswerable := map[string]bool{}

	for _, match := range matches {
		one, known := asked[match.File()]
		if !known || one.file.Match(match.node.ID).node != match.node {
			unanswerable[match.File()] = true

			continue
		}

		found[match.File()] = append(found[match.File()], match.node.ID)
		if r.marking != "" {
			marks[match.File()] = append(marks[match.File()], match.MarkOf(r.marking))
		}
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	now := r.now()
	all := true

	for path, one := range asked {
		if !one.printed || unanswerable[path] {
			all = false

			continue
		}

		verdict := r.fresh(one.fingerprint, now)
		if up := looked[path]; len(up) > 0 {
			verdict.lookedUp(r.rule, Looked{Up: up, Gave: r.gaveAll(up), Found: found[path], Marks: marks[path]})
		} else {
			verdict.judged(r.rule, found[path], marks[path])
		}
		r.changed = true
	}

	r.forgetTheOldest()

	return all
}

func (m *Memory) fresh(fingerprint uint64, now time.Time) *Verdict {
	verdict, held := m.files[fingerprint]
	if !held || expired(verdict.Used, now) {
		verdict = &Verdict{Fingerprint: fingerprint}
		m.files[fingerprint] = verdict
	}

	verdict.Used, verdict.inUse = now.UnixNano(), true

	return verdict
}

// forgetTheOldest makes room once more files are remembered than the memory may hold, but never lets go of one this run
// has asked for: the next rule would ask about that file anew, and fill the memory again.
func (m *Memory) forgetTheOldest() {
	if m.most <= 0 || len(m.files) <= m.most {
		return
	}

	var unused []uint64
	for fingerprint, verdict := range m.files {
		if !verdict.inUse {
			unused = append(unused, fingerprint)
		}
	}
	slices.SortFunc(unused, func(one, other uint64) int { return cmp.Compare(m.files[one].Used, m.files[other].Used) })

	for _, fingerprint := range unused[:min(len(unused), len(m.files)-m.most*3/4)] {
		delete(m.files, fingerprint)
	}
}

func (f *File) holdsNodes(ids []int) bool {
	return !slices.ContainsFunc(ids, func(id int) bool {
		_, held := f.Node(id)

		return !held
	})
}

func (f *File) fingerprint() (uint64, bool) {
	f.printing.Do(func() {
		CountedFile()

		print, err := f.codebase.print(f.Path)
		if err != nil {
			return
		}
		if f.Purpose() != Ordinary {
			print = sha256.Sum256(append(print[:], "\x00test"...))
		}
		if f.stream != nil && f.stream.WrittenBy != "" {
			print = sha256.Sum256(append(print[:], "\x00by "+f.stream.WrittenBy...))
		}
		f.contents = binary.LittleEndian.Uint64(print[:8])
		f.printed = true
	})

	return f.contents, f.printed
}

type printsAcrossKey struct{}

// printsAcross is what a rule that reads across files remembers a file under: the file's own print combined with the
// prints of the files its bridge read (the print of every file in the tree when the bridge names none), and with its
// place among files of the same bytes, whose answers can differ.
type printsAcross struct {
	whole bool
	// tree is the print of every file of the tree together.
	tree  uint64
	own   map[*contract.File]uint64
	mixed map[*contract.File]uint64
}

func (p printsAcross) of(file *File) (uint64, bool) {
	print, known := p.mixed[file.File]

	return print, known
}

func printsAcrossOf(c *Codebase) printsAcross {
	own, whole := c.ownPrints()
	if !whole {
		return printsAcross{}
	}

	return c.mixedUnder(combined(slices.Sorted(maps.Values(own))...), own, func(read *File) uint64 { return own[read.File] })
}

type printsOverTheTreeKey struct{}

// printsOverTheTreeOf is what a rule whose answer for a file can turn on any file of the tree remembers it under: the
// file's own print combined with the print of the whole tree, whatever its bridge read.
func printsOverTheTreeOf(c *Codebase) printsAcross {
	own, whole := c.ownPrints()
	if !whole {
		return printsAcross{}
	}

	return c.mixedUnder(combined(slices.Sorted(maps.Values(own))...), own, nil)
}

type printsForwardKey struct{}

func printsForwardOf(c *Codebase) printsAcross {
	own, whole := c.ownPrints()
	if !whole {
		return printsAcross{}
	}

	outlines := make([]uint64, 0, len(c.files))
	for _, file := range c.files {
		outlines = append(outlines, file.outlined())
	}
	slices.Sort(outlines)

	return c.mixedUnder(combined(outlines...), own, (*File).outlined)
}

func (c *Codebase) mixedUnder(tree uint64, own map[*contract.File]uint64, printOfRead func(*File) uint64) printsAcross {
	standing := standingOn{tree: tree, printOfRead: printOfRead, byPath: make(map[string]*File, len(c.files)), outside: map[string]uint64{}, sets: map[*contract.ReadSet]uint64{}}
	for _, file := range c.files {
		standing.byPath[file.Path] = file
	}
	mixed := make(map[*contract.File]uint64, len(c.files))
	met, held := map[uint64]uint64{}, map[uint64]int{}
	for _, file := range c.files {
		held[own[file.File]]++
	}

	for _, file := range c.files {
		print := own[file.File]
		mixed[file.File] = combined(standing.of(file), print, met[print])
		// Two files of the same contents in one Go package are read differently: only the first declares its names. So
		// one of several is told apart by what it declares too, or it takes the answer of the other once they swap places.
		if held[print] > 1 {
			mixed[file.File] = combined(mixed[file.File], file.outlined())
		}
		met[print]++
	}

	return printsAcross{true, tree, own, mixed}
}

// standingOn is what a file's answer of a cross-file rule stands on besides its own contents: the contents of the
// files its bridge read, wherever the checkout lies, so a change re-judges only the changed file and the files that
// read it. A file whose bridge names no reads stands on the whole tree, and so does every file when no print of a read
// is given.
type standingOn struct {
	tree        uint64
	printOfRead func(*File) uint64
	byPath      map[string]*File
	outside     map[string]uint64
	// sets are the prints of read sets, each taken once however many files name it.
	sets map[*contract.ReadSet]uint64
}

func (s standingOn) of(file *File) uint64 {
	if s.printOfRead == nil || !file.NamesItsReads() {
		return s.tree
	}

	prints := make([]uint64, 0, len(file.Reads)+len(file.Sets))
	for _, read := range file.Reads {
		prints = append(prints, s.printOf(file, read))
	}
	for _, set := range file.Sets {
		prints = append(prints, s.setPrint(file, set))
	}
	slices.Sort(prints)

	return combined(prints...)
}

func (s standingOn) printOf(file *File, read string) uint64 {
	if held, inTree := s.byPath[read]; inTree {
		return s.printOfRead(held)
	}

	return s.outsidePrint(file, read)
}

// setPrint is the print of every file a read set names, taken once for all the files that name the set.
func (s standingOn) setPrint(file *File, set *contract.ReadSet) uint64 {
	if print, held := s.sets[set]; held {
		return print
	}
	prints := make([]uint64, 0, len(set.Files))
	for _, read := range set.Files {
		prints = append(prints, s.printOf(file, read))
	}
	slices.Sort(prints)
	s.sets[set] = combined(prints...)

	return s.sets[set]
}

// outsidePrint is the print of a file read from outside the tree, such as a lockfile; one that cannot be read prints
// as nothing, so it never stands for one that is there.
func (s standingOn) outsidePrint(file *File, path string) uint64 {
	if print, held := s.outside[path]; held {
		return print
	}
	print := uint64(0)
	if sum, err := file.codebase.print(path); err == nil {
		print = binary.LittleEndian.Uint64(sum[:8])
	}
	s.outside[path] = print

	return print
}

func (f *File) outlined() uint64 {
	f.outlining.Do(func() {
		f.outline = f.File.Outline(f.codebase.Unrooted)
	})

	return f.outline
}

type unrootedKey struct{}

// Unrooted takes the checkout out of a name: a TypeScript symbol is named by the absolute path of its module, so the
// same outline or lookup in another checkout prints the same.
func (c *Codebase) Unrooted(name string) string {
	return Analysis(c, unrootedKey{}, (*Codebase).withoutItsRoots).Replace(name)
}

func (c *Codebase) withoutItsRoots() *strings.Replacer {
	roots := slices.Clone(c.Whole().scanned)
	if len(roots) == 0 {
		for _, stream := range c.streams {
			roots = append(roots, stream.Header.Roots...)
		}
	}
	var spelt []string
	for _, root := range roots {
		for _, spelling := range spellings(root) {
			spelt = append(spelt, strings.TrimSuffix(filepath.ToSlash(spelling), "/"))
		}
	}
	slices.SortFunc(spelt, func(a, b string) int { return len(b) - len(a) })
	pairs := make([]string, 0, 2*len(spelt))
	for _, spelling := range spelt {
		pairs = append(pairs, spelling, "@root@")
	}

	return strings.NewReplacer(pairs...)
}

func (c *Codebase) ownPrints() (map[*contract.File]uint64, bool) {
	known := c.printsOfTheTreeBelow()
	own := make(map[*contract.File]uint64, len(c.files))

	for _, file := range c.files {
		if print, carried := known[file.File]; carried {
			own[file.File] = print

			continue
		}

		print, printed := file.fingerprint()
		if !printed {
			return nil, false
		}

		own[file.File] = print
	}

	return own, true
}

func (c *Codebase) printsOfTheTreeBelow() map[*contract.File]uint64 {
	if c.over == nil {
		return nil
	}

	held, built := c.over.kept(printsAcrossKey{})
	if !built {
		return nil
	}

	return held.(printsAcross).own
}

func (c *Codebase) Print() (uint64, bool) {
	own, whole := c.ownPrints()
	if !whole {
		return 0, false
	}

	return PrintOfAll(slices.Collect(maps.Values(own))), true
}

func PrintOfAll(prints []uint64) uint64 {
	return combined(slices.Sorted(slices.Values(prints))...)
}

func combined(prints ...uint64) uint64 {
	written := make([]byte, 0, 8*len(prints))
	for _, print := range prints {
		written = binary.LittleEndian.AppendUint64(written, print)
	}

	sum := sha256.Sum256(written)

	return binary.LittleEndian.Uint64(sum[:8])
}

func Remembering(now func() time.Time) *Remembered {
	return NewMemory(now).Rule(0)
}

func RememberingFrom(now func() time.Time, verdicts []Verdict) *Remembered {
	memory := NewMemory(now)
	memory.Restore(verdicts)

	return memory.Rule(0)
}
