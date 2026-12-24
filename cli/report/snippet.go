package report

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jessegall/code-commandments/contract"
)

// Reference is the code a report is about: a file, and a line or a range of lines in it.
type Reference struct {
	Path  string
	Start int
	End   int
}

func (r Reference) Label() string {
	switch {
	case r.Start == 0:
		return r.Path
	case r.End == 0:
		return r.Path + ":" + strconv.Itoa(r.Start)
	default:
		return r.Path + ":" + strconv.Itoa(r.Start) + "-" + strconv.Itoa(r.End)
	}
}

func (r Reference) Shown() string {
	return Reference{filepath.Base(r.Path), r.Start, r.End}.Label()
}

func ParseReference(value string) (Reference, bool) {
	value = strings.Trim(value, " \t\n\r\x00\x0B")
	if value == "" {
		return Reference{}, false
	}

	colon := strings.LastIndex(value, ":")
	if colon < 0 {
		return Reference{Path: value}, true
	}

	start, end, isSpan := span(value[colon+1:])
	if !isSpan {
		return Reference{Path: value}, true
	}

	return Reference{value[:colon], start, end}, true
}

func span(spec string) (int, int, bool) {
	from, to, ranged := strings.Cut(spec, "-")

	if !ranged {
		start, isLine := digits(spec)

		return start, 0, isLine
	}

	start, isStart := digits(from)
	end, isEnd := digits(to)

	return start, end, isStart && isEnd
}

func digits(text string) (int, bool) {
	if text == "" || strings.Trim(text, "0123456789") != "" {
		return 0, false
	}

	number, err := strconv.Atoi(text)

	return number, err == nil
}

func Snippet(ref Reference, masker *Masker) (string, bool) {
	raw, err := os.ReadFile(ref.Path)
	if err != nil || len(raw) == 0 || ref.Start == 0 {
		return "", false
	}

	lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	from := ref.Start
	to := min(len(lines), max(from, ref.End))
	if from > len(lines) {
		return "", false
	}

	width := len(strconv.Itoa(to))
	var rows []string

	shared := strings.ReplaceAll(strings.Join(lines[from-1:to], "\n"), "\r", "")
	for at, line := range strings.Split(masker.Code(ref.Shown(), shared), "\n") {
		rows = append(rows, fmt.Sprintf("%*d  %s", width, from+at, line))
	}

	return "**Code** (`" + ref.Shown() + "`):\n\n```" + fence(ref.Path) + "\n" + strings.Join(rows, "\n") + "\n```\n", true
}

// fence is the Markdown name of the code block a file is shown in: its language's first extension, none for a file
// of no language the tool reads.
func fence(path string) string {
	language, known := contract.LanguageOfPath(path)
	if !known {
		return ""
	}

	return contract.ExtensionsOf(language)[0]
}
