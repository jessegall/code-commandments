package python_test

import (
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/engine/python/pythontest"
)

func found(t *testing.T, sources map[string]string) string {
	t.Helper()
	codebase := pythontest.FromSource(t, sources)

	var lines []string
	for _, match := range shipped(t, "manufactured-fake-fill").Find(codebase) {
		lines = append(lines, match.Location())
	}

	return strings.Join(lines, " ")
}

func TestADefaultAtAParseIsTheParsesOwnReading(t *testing.T) {
	said := found(t, map[string]string{
		"shop/__init__.py": "",
		"shop/parse.py": `import re

WRITTEN = re.compile(r"(\d+)(?::(\d+))?(am|pm)")


def minute_of(written: str) -> int:
    match = WRITTEN.match(written)
    if match is None:
        raise ValueError(written)

    return int(match.group(2) or 0)


`,
	})

	if said != "" {
		t.Errorf("a default at a parse was flagged as invented: %s", said)
	}
}
