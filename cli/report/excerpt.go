package report

import (
	"path"
	"regexp"
	"strings"

	"github.com/jessegall/code-commandments/contract"
)

// span is the first and the last line of a piece of a file.
type lineSpan struct {
	first, last int
}

func (s lineSpan) meets(other lineSpan) bool {
	return s.first <= other.last && other.first <= s.last
}

// excerpt is a file without the functions, types and imports the places asked for do not touch. What stays is still a
// whole program: the heads around each place, and every function a place stands in from its first line to its last.
type excerpt struct {
	code string
	// lines are where each line of the file went, none for one that was left out.
	lines map[int]int
}

func excerptOf(file *contract.File, source string, places []lineSpan) excerpt {
	lines := strings.Split(strings.TrimSuffix(source, "\n"), "\n")
	starts := make([]int, len(lines))
	for at := 1; at < len(lines); at++ {
		starts[at] = starts[at-1] + len(lines[at-1]) + 1
	}
	cut := cutter{file: file, source: source, starts: starts, places: places, left: map[int]bool{}, marked: map[int]bool{}}
	if file.Root != nil {
		cut.walk(file.Root)
	}
	cut.leaveUnusedImports(lines)

	short := excerpt{lines: map[int]int{}}
	var kept []string
	for at, line := range lines {
		number := at + 1
		if cut.marked[number] && !strings.HasSuffix(strings.TrimRight(strings.Join(kept[max(0, len(kept)-2):], "\n"), "\n \t"), leftOut) {
			kept = append(kept, line[:len(line)-len(strings.TrimLeft(line, " \t"))]+commentSignOf(file.Language)+leftOut)
		}
		if cut.left[number] {
			continue
		}
		if strings.TrimSpace(line) == "" && len(kept) > 0 && strings.TrimSpace(kept[len(kept)-1]) == "" {
			continue
		}
		kept = append(kept, strings.TrimSuffix(line, "\r"))
		short.lines[number] = len(kept)
	}
	short.code = strings.Join(kept, "\n") + "\n"

	return short
}

// inTheFile names each hidden piece by its line in the file itself, where whoever sends the report looks for it.
func (e excerpt) inTheFile(hidden []Masked) {
	for number, went := range e.lines {
		for at := range hidden {
			if hidden[at].Line == went {
				hidden[at].Line = -number
			}
		}
	}
	for at := range hidden {
		hidden[at].Line = max(hidden[at].Line, -hidden[at].Line)
	}
}

const leftOut = " left out"

func commentSignOf(language contract.Language) string {
	if language == contract.Python {
		return "#"
	}

	return "//"
}

// cutter marks the lines of a file that a report leaves out.
type cutter struct {
	file   *contract.File
	source string
	starts []int
	places []lineSpan
	left   map[int]bool
	marked map[int]bool
}

func (c cutter) walk(node *contract.Node) {
	if (node.Kind == "function" && node.Name != "" || node.Kind == "type") && !c.isAskedFor(c.around(node)) {
		if c.isAlone(node) {
			c.leave(c.around(node), true)
		}

		return
	}
	for _, part := range node.Parts {
		for _, child := range part.Nodes {
			c.walk(child)
		}
	}
}

func (c cutter) isAskedFor(lines lineSpan) bool {
	for _, place := range c.places {
		if place.meets(lines) {
			return true
		}
	}

	return false
}

func (c cutter) leave(lines lineSpan, marked bool) {
	if marked {
		c.marked[lines.first] = true
	}
	for number := lines.first; number <= lines.last; number++ {
		c.left[number] = true
	}
}

// around is a declaration with the attributes and the comments that stand right above it.
func (c cutter) around(node *contract.Node) lineSpan {
	lines := lineSpan{c.lineOf(node.Span.Start), c.lineOf(max(node.Span.Start, node.Span.End-1))}
	for _, attribute := range nodesOf(node, "attributes") {
		lines.first = min(lines.first, c.lineOf(attribute.Span.Start))
	}
	for at := len(c.file.Comments) - 1; at >= 0; at-- {
		comment := c.file.Comments[at]
		if !comment.Trailing && c.lineOf(max(comment.Span.Start, comment.Span.End-1)) == lines.first-1 {
			lines.first = c.lineOf(comment.Span.Start)
		}
	}

	return lines
}

var opensAlone = regexp.MustCompile(`^[\s@]*(?:export\s+)?(?:default\s+)?(?:type\s+)?$`)

// isAlone says whether a declaration has its lines for itself, so they can go without breaking what stands beside it.
func (c cutter) isAlone(node *contract.Node) bool {
	start := c.starts[c.lineOf(node.Span.Start)-1]
	end := strings.IndexByte(c.source[node.Span.End:], '\n')
	if end < 0 {
		end = len(c.source) - node.Span.End
	}
	behind := strings.TrimSpace(c.source[node.Span.End : node.Span.End+end])

	return opensAlone.MatchString(c.source[start:node.Span.Start]) && (behind == "" || behind == ";")
}

// leaveUnusedImports leaves out every import whose names no line that stays writes.
func (c cutter) leaveUnusedImports(lines []string) {
	var stays strings.Builder
	imports := map[*contract.Node]lineSpan{}
	for node := range c.file.Nodes() {
		if node.Kind == "import" {
			imports[node] = lineSpan{c.lineOf(node.Span.Start), c.lineOf(max(node.Span.Start, node.Span.End-1))}
		}
	}
	for at, line := range lines {
		isImport := false
		for _, held := range imports {
			isImport = isImport || held.first <= at+1 && at+1 <= held.last
		}
		if !c.left[at+1] && !isImport {
			stays.WriteString(line + "\n")
		}
	}
	written := map[string]bool{}
	for _, word := range identifier.FindAllString(stays.String(), -1) {
		written[word] = true
	}
	for node, held := range imports {
		names := bound(node, c.file.Language)
		if len(names) == 0 || !c.isAlone(node) || c.isAskedFor(held) {
			continue
		}
		used := false
		for _, name := range names {
			used = used || written[name]
		}
		if !used {
			c.leave(held, false)
		}
	}
}

var identifier = regexp.MustCompile(`[\pL_$][\pL\pN_$]*`)

// bound are the names an import brings into its file.
func bound(node *contract.Node, language contract.Language) []string {
	if language == contract.Go {
		return packageNamed(node)
	}

	var names []string
	for _, binding := range nodesOf(node, "bindings") {
		name := binding.Name
		if alias := nodesOf(binding, "alias"); len(alias) > 0 {
			name = alias[0].Name
		}
		words := identifier.FindAllString(name, -1)
		if len(words) == 0 {
			return nil
		}
		names = append(names, words[len(words)-1])
	}

	return names
}

// packageNamed is the name a Go import goes by in its file: its alias, or the last part of its path without a version.
func packageNamed(node *contract.Node) []string {
	if alias := nodesOf(node, "alias"); len(alias) > 0 {
		return identifier.FindAllString(alias[0].Name, 1)
	}

	return identifier.FindAllString(path.Base(majorVersion.ReplaceAllString(strings.Trim(node.Source, `"`), "")), 1)
}

var majorVersion = regexp.MustCompile(`/v\d+$`)

func nodesOf(node *contract.Node, role string) []*contract.Node {
	for _, part := range node.Parts {
		if part.Role == role {
			return part.Nodes
		}
	}

	return nil
}

func (c cutter) lineOf(offset int) int {
	low, high := 0, len(c.starts)
	for low < high {
		if middle := (low + high) / 2; c.starts[middle] <= offset {
			low = middle + 1
		} else {
			high = middle
		}
	}

	return low
}
