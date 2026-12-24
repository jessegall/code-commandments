package report

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Secrecy is why a piece of text may not leave the project.
type Secrecy string

const (
	aSecret     Secrecy = "key or password"
	aConnection Secrecy = "connection detail"
	anEmail     Secrecy = "email address"
	aHost       Secrecy = "web address or host"
	anAddress   Secrecy = "IP address"
	aPath       Secrecy = "folder path"
	aPerson     Secrecy = "name of a person or account"
	aNumber     Secrecy = "long number"
	aName       Secrecy = "name of the project or company"
)

// Masked is one thing that was hidden: why, in which text, and on which line of it.
type Masked struct {
	Kind Secrecy `json:"kind"`
	In   string  `json:"in"`
	Line int     `json:"line"`
}

// Masker hides what may not leave a project: every secret, address, person and name of the project becomes a neutral
// word that keeps the code valid, the same word wherever the same value stands.
type Masker struct {
	names  []properName
	stands map[string]string
	counts map[Secrecy]int
	Hidden []Masked
}

func NewMasker(names Names) *Masker {
	return &Masker{names: names.proper(), stands: map[string]string{}, counts: map[Secrecy]int{}}
}

// hidden is a piece of a text that is replaced: its bytes, why, and the word that stands in for it.
type hidden struct {
	start, end int
	kind       Secrecy
	stands     string
}

// Code is a piece of code with everything sensitive replaced. In names it for the list of what was hidden.
func (m *Masker) Code(in, text string) string {
	return m.masked(in, text, false)
}

// Prose is what a person or an agent wrote, with everything sensitive replaced.
func (m *Masker) Prose(in, text string) string {
	return m.masked(in, text, true)
}

func (m *Masker) masked(in, text string, prose bool) string {
	var found []hidden
	for _, read := range readings(text, prose) {
		for _, one := range m.sensitive(read.text, prose) {
			found = append(found, read.pieces(one)...)
		}
	}
	slices.SortStableFunc(found, func(a, b hidden) int { return cmp.Compare(a.start, b.start) })

	var out strings.Builder
	at := 0
	for _, one := range found {
		if one.end <= at {
			continue
		}
		if one.start < at {
			one.start = at
			one.stands = ""
		}
		out.WriteString(text[at:one.start] + one.stands + strings.Repeat("\n", strings.Count(text[one.start:one.end], "\n")))
		at = one.end
		m.Hidden = append(m.Hidden, Masked{one.kind, in, 1 + strings.Count(text[:one.start], "\n")})
	}

	return out.String() + text[at:]
}

// standIn is the neutral word for a value, the same one each time the value returns.
func (m *Masker) standIn(kind Secrecy, value string, shape func(number string) string) string {
	key := string(kind) + "\x00" + value
	if held, known := m.stands[key]; known {
		return held
	}
	m.counts[kind]++
	m.stands[key] = shape(strconv.Itoa(m.counts[kind]))

	return m.stands[key]
}

func (m *Masker) secret(value string) string {
	return m.standIn(aSecret, value, func(number string) string { return "secret" + number })
}

func (m *Masker) host(value string) string {
	return m.standIn(aHost, strings.ToLower(value), func(number string) string { return "host" + number + ".example" })
}

func (m *Masker) person(value string) string {
	return m.standIn(aPerson, value, func(number string) string { return "user" + number })
}

// reading is one way to read a text: with the joints between its split parts taken out, and where each byte came from.
type reading struct {
	text string
	from []int
}

var (
	// splitString is where a string stops and goes on: a closing quote, what joins the two, and the next opening quote.
	splitString = regexp.MustCompile("[\"'`][ \\t]*(?:[.+&][ \\t]*)?(?:\\\\?\\r?\\n[ \\t]*(?:[.+&][ \\t]*)?)?[fFrRbBuU$@]?[\"'`]")
	// splitLine is where a comment or a text goes on at the next line, with the sign the line opens with.
	splitLine = regexp.MustCompile(`[ \t]*\r?\n[ \t]*(?:(?://+|\*|#+|--)[ \t]*)?`)
)

// readings are the ways a text is searched: as it stands, with split strings joined, and with its lines joined too, so
// a secret cut in two is found whole.
func readings(text string, prose bool) []reading {
	plain := reading{text: text, from: make([]int, len(text))}
	for at := range plain.from {
		plain.from[at] = at
	}
	joined := plain.without(splitString, prose)

	return []reading{plain, joined, joined.without(splitLine, prose)}
}

func (r reading) without(joint *regexp.Regexp, prose bool) reading {
	joined := reading{}
	var text strings.Builder
	at := 0
	for _, cut := range joint.FindAllStringIndex(r.text, -1) {
		if !isCut(r.text, cut[0], cut[1], prose) {
			continue
		}
		text.WriteString(r.text[at:cut[0]])
		joined.from = append(joined.from, r.from[at:cut[0]]...)
		at = cut[1]
	}
	text.WriteString(r.text[at:])
	joined.from = append(joined.from, r.from[at:]...)
	joined.text = text.String()

	return joined
}

// isCut says whether a joint may split one value in two: not an empty string, and two lines only in a sentence, a
// comment or a string, where a long word or a sign that asks for more ends the first and a word opens the next.
func isCut(text string, start, end int, prose bool) bool {
	if strings.ContainsRune("\"'`", rune(text[start])) {
		return end-start > 2
	}
	goesOnInText := prose || strings.TrimSpace(text[start:end]) != "" || isInString(text, start)
	if !goesOnInText || end == len(text) || !isLetter(text[end]) && !isDigit(text[end]) {
		return false
	}
	from := start
	for from > 0 && !strings.ContainsRune(" \t\n\"'`,;()", rune(text[from-1])) {
		from--
	}

	return start-from >= 8 || start > from && strings.ContainsRune("@/:=_+-", rune(text[start-1]))
}

// pieces are the parts of the original text that one find covers: more than one when it was cut in two. Each part gets
// a word of its own place, so the code keeps its lines and its quotes.
func (r reading) pieces(one hidden) []hidden {
	var pieces []hidden
	for at := one.start; at < one.end; at++ {
		if last := len(pieces) - 1; last >= 0 && pieces[last].end == r.from[at] {
			pieces[last].end++
			continue
		}
		pieces = append(pieces, hidden{r.from[at], r.from[at] + 1, one.kind, one.stands})
	}

	return pieces
}
