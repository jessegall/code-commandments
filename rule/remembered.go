package rule

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/engine"
)

// Fingerprinted is a detector whose definition can change while the program runs: what it answers keys what it remembers, so a changed detector starts over.
type Fingerprinted interface {
	Fingerprint() string
}

// Memories is what every detector remembers, each under its identity and any fingerprint of its definition: one memory of the files judged alone and one of the files judged across the tree, where a detector's number is its bit in every file's entry.
type Memories struct {
	mu     sync.Mutex
	now    func() time.Time
	rules  []string
	held   map[string]*engine.Remembered
	own    *engine.Memory
	across *engine.Memory
}

// Kept is every detector's memory as it is saved: the detectors by number, and the files each of the two memories holds. Laid over an older Kept, a detector the older did not know takes the next number, a file both judged keeps every detector either judged it with, the newer findings winning, and an entry left unused too long or past the most held is dropped.
type Kept struct {
	Rules  []string
	Own    []engine.Verdict
	Across []engine.Verdict
}

var memories = NewMemories(time.Now)

func NewMemories(now func() time.Time) *Memories {
	own, across := engine.NewMemory(now), engine.NewMemory(now)
	own.AtMost(mostRemembered)
	across.AtMost(mostRemembered)

	return &Memories{now: now, held: map[string]*engine.Remembered{}, own: own, across: across}
}

func EveryMemory() *Memories {
	return memories
}

const acrossTheTree = "\x00across"

const byItsLookups = "\x00lookups"

const forwardOverTheTree = "\x00forward"

const standingOnTheTree = "\x00tree"

// mostRemembered holds several versions of each file of a large project, as every reach of a rule keys a file anew: a
// limit below what one run judges would forget part of that run itself.
const mostRemembered = 100_000

func FindRemembering(detector Detector, codebase *engine.Codebase) []engine.Match {
	return engine.ProjectMatches(findRemembering(detector, codebase))
}

func findRemembering(detector Detector, codebase *engine.Codebase) []engine.Match {
	if !remembers(detector) {
		return detector.Find(codebase)
	}

	if looking, names := namingLookups(detector); names {
		return remembering(detector, byItsLookups+acrossTheTree).FindLookingUp(codebase, looking.FindNamingLookups, whatLookupsGive(looking, codebase))
	}

	if standsOnTheTree(detector) {
		return remembering(detector, standingOnTheTree).FindOverTheTree(codebase, detector.Find)
	}

	if readsAcross(detector) && catalog.IsForward(detector) {
		return remembering(detector, forwardOverTheTree+acrossTheTree).FindForward(codebase, detector.Find)
	}

	if readsAcross(detector) {
		return remembering(detector, acrossTheTree).FindAcross(codebase, detector.Find)
	}

	return remembering(detector, "").Find(codebase, detector.Find)
}

func remembering(detector Detector, reach string) *engine.Remembered {
	held := memories.Of(identified(detector) + reach)
	if marking, marks := detector.(Marking); marks {
		if name, marked := marking.MarksFindingsAs(); marked {
			return held.Marking(name)
		}
	}

	return held
}

func KnownClean(detector Detector, codebase *engine.Codebase) bool {
	looking, names := namingLookups(detector)
	switch {
	case !remembers(detector):
		return false
	case names:
		return memories.Of(identified(detector)+byItsLookups+acrossTheTree).KnownCleanLookingUp(codebase, whatLookupsGive(looking, codebase))
	case standsOnTheTree(detector):
		return memories.Of(identified(detector) + standingOnTheTree).KnownCleanOverTheTree(codebase)
	case readsAcross(detector) && catalog.IsForward(detector):
		return memories.Of(identified(detector) + forwardOverTheTree + acrossTheTree).KnownCleanForward(codebase)
	case readsAcross(detector):
		return memories.Of(identified(detector) + acrossTheTree).KnownCleanAcross(codebase)
	}

	return memories.Of(identified(detector)).KnownClean(codebase)
}

// namingLookups is a rule that stands on the tree only through lookups it names.
func namingLookups(detector Detector) (LookingUp, bool) {
	looking, able := detector.(LookingUp)

	return looking, able && looking.NamesItsLookups()
}

func readsAcross(detector Detector) bool {
	return ReadsBeyondOneFile(detector)
}

// standsOnTheTree is a rule whose answer for a file can turn on any file of the tree, not only the files that file read,
// so a change anywhere asks it again.
func standsOnTheTree(detector Detector) bool {
	return StandsOnTheTree(detector)
}

func remembers(detector Detector) bool {
	if profiling.Load() != nil {
		return false
	}
	if _, fingerprinted := detector.(Fingerprinted); fingerprinted {
		return true
	}

	kind := reflect.TypeOf(detector)

	return kind.Kind() == reflect.Struct && kind.Size() == 0
}

func identified(detector Detector) string {
	identity := IdentityOf(detector) + "\x00" + judgingBuild()
	if fingerprinted, is := detector.(Fingerprinted); is {
		identity += "\x00" + fingerprinted.Fingerprint()
	}

	return identity
}

var judgingBuild = sync.OnceValue(func() string {
	executable, err := os.Executable()
	if err != nil {
		return ""
	}
	file, err := os.Open(executable)
	if err != nil {
		return ""
	}
	defer file.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return ""
	}

	return hex.EncodeToString(digest.Sum(nil))
})

func (m *Memories) Of(identity string) *engine.Remembered {
	m.mu.Lock()
	defer m.mu.Unlock()

	if memory, known := m.held[identity]; known {
		return memory
	}

	m.rules = append(m.rules, identity)

	return m.numbered(len(m.rules)-1, identity)
}

func (m *Memories) numbered(number int, identity string) *engine.Remembered {
	memory := m.own.Rule(number)
	if strings.HasSuffix(identity, acrossTheTree) || strings.HasSuffix(identity, standingOnTheTree) {
		memory = m.across.Rule(number)
	}

	m.held[identity] = memory

	return memory
}

func (m *Memories) Restore(kept Kept) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.rules) > 0 {
		return
	}

	m.rules = kept.Rules
	for number, identity := range kept.Rules {
		m.numbered(number, identity)
	}

	m.own.Restore(kept.Own)
	m.across.Restore(kept.Across)
}

func (m *Memories) Changed() bool {
	return m.own.Changed() || m.across.Changed()
}

func (m *Memories) Kept() Kept {
	m.mu.Lock()
	defer m.mu.Unlock()

	return Kept{slices.Clone(m.rules), m.own.Verdicts(), m.across.Verdicts()}
}

func (m *Memories) Over(saved Kept) Kept {
	return saved.with(m.Kept(), m.now())
}

func (k Kept) with(newer Kept, now time.Time) Kept {
	rules := slices.Clone(k.Rules)
	renumbered := make([]int, len(newer.Rules))

	for at, identity := range newer.Rules {
		number := slices.Index(rules, identity)
		if number < 0 {
			rules = append(rules, identity)
			number = len(rules) - 1
		}

		renumbered[at] = number
	}

	merged := func(older, newer []engine.Verdict) []engine.Verdict {
		return engine.Newest(engine.MergedVerdicts(older, newer, renumbered, now), mostRemembered)
	}

	return Kept{rules, merged(k.Own, newer.Own), merged(k.Across, newer.Across)}
}

// AnswersStandOn names what the answers of a set of rules stand on beside the code: this build, and every rule with its
// settings, in the order they are asked. It is empty when one of them says nothing a later run could be answered by.
func AnswersStandOn(detectors []Detector) string {
	if judgingBuild() == "" {
		return ""
	}
	digest := sha256.New()
	for _, detector := range detectors {
		if !remembers(detector) {
			return ""
		}
		digest.Write([]byte(identified(detector) + "\x00\x00"))
	}

	return hex.EncodeToString(digest.Sum(nil))
}
