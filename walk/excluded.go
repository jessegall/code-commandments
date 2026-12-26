package walk

import (
	"path"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// Excluded is the paths a project told the tool to leave alone: plain folders, matched as prefixes, and globs, matched against the path relative to the project and every folder above it.
type Excluded struct {
	root     string
	prefixes []string
	patterns []string
	judged   []string
}

func Under(root string, relative []string) Excluded {
	root = strings.TrimRight(Real(root), "/")
	excluded := Excluded{root: root}

	for _, given := range relative {
		given = strings.Trim(given, "/")

		switch {
		case given == "":
		case IsPattern(given):
			excluded.patterns = append(excluded.patterns, given)
		default:
			excluded.prefixes = append(excluded.prefixes, Real(root+"/"+given))
		}
	}

	return excluded
}

func (e Excluded) Judging(folders []string) Excluded {
	judged := e.judged
	for _, given := range folders {
		if given = strings.Trim(given, "/"); given != "" {
			judged = append(judged, Real(e.root+"/"+given))
		}
	}
	e.judged = judged

	return e
}

func (e Excluded) IsEmpty() bool {
	return len(e.prefixes) == 0 && len(e.patterns) == 0
}

func (e Excluded) Covers(given string) bool {
	if e.IsEmpty() {
		return false
	}

	resolved, err := Resolved(given)
	if err != nil {
		resolved = strings.TrimRight(given, "/")
	}

	for _, judged := range e.judged {
		if resolved == judged {
			return false
		}

		if strings.HasPrefix(resolved, judged+"/") {
			return e.matchedByGlob(resolved, judged)
		}
	}

	for _, prefix := range e.prefixes {
		if resolved == prefix || strings.HasPrefix(resolved, prefix+"/") {
			return true
		}
	}

	return e.matchedByGlob(resolved, "")
}

func (e Excluded) matchedByGlob(resolved, stoppingAt string) bool {
	candidate, under := strings.CutPrefix(resolved, e.root+"/")

	if len(e.patterns) == 0 || !under {
		return false
	}

	for candidate != "" && candidate != "." && candidate != "/" && e.root+"/"+candidate != stoppingAt {
		if slices.ContainsFunc(e.patterns, func(pattern string) bool { return fits(pattern, candidate) }) {
			return true
		}

		parent := path.Dir(candidate)
		if parent == candidate {
			break
		}

		candidate = parent
	}

	return false
}

func fits(pattern, candidate string) bool {
	if fnmatch(pattern, candidate, !strings.Contains(pattern, "**")) {
		return true
	}
	anywhere, named := strings.CutPrefix(pattern, "**/")

	return named && fnmatch(anywhere, candidate, false)
}

func fnmatch(pattern, name string, pathname bool) bool {
	matcher := glob{pattern, pathname}.compiled()

	return matcher != nil && matcher.MatchString(name)
}

// glob is an exclusion pattern as it is matched: over whole paths, or with a wildcard that stops at a folder.
type glob struct {
	pattern  string
	pathname bool
}

func (g glob) compiled() *regexp.Regexp {
	if held, ok := patterns.Load(g); ok {
		return held.(*regexp.Regexp)
	}
	matcher, _ := regexp.Compile(g.expression())
	patterns.Store(g, matcher)

	return matcher
}

func (g glob) expression() string {
	pattern, any, one := g.pattern, ".*", "."
	if g.pathname {
		any, one = "[^/]*", "[^/]"
	}

	var expression strings.Builder
	expression.WriteString("^")

	for i := 0; i < len(pattern); i++ {
		switch c := pattern[i]; {
		case c == '*':
			expression.WriteString(any)
		case c == '?':
			expression.WriteString(one)
		case c == '\\' && i+1 < len(pattern):
			i++
			expression.WriteString(regexp.QuoteMeta(pattern[i : i+1]))
		case c == '[':
			end := strings.IndexByte(pattern[i+1:], ']')

			if end < 0 {
				expression.WriteString(`\[`)

				continue
			}

			class := pattern[i+1 : i+1+end]
			if strings.HasPrefix(class, "!") {
				class = "^" + class[1:]
			}

			expression.WriteString("[" + class + "]")
			i += end + 1
		default:
			expression.WriteString(regexp.QuoteMeta(string(c)))
		}
	}

	return expression.String() + "$"
}

// patterns holds each glob compiled once a process: the walker matches every pattern against every folder above every
// file it meets.
var patterns sync.Map
