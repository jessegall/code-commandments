package csharp

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/engine/csharp/csharptest"
)

func TestAPropertyAnsweringATupleIsFoundWhicheverAccessorAnswersItCS(t *testing.T) {
	for name, test := range map[string]struct {
		source string
		want   int
	}{
		"an expression":              {"public (int, string, int) Size => (1, \"a\", 2);", 1},
		"a getter ahead of a setter": {"public (int, string, int) Size { get { return (1, \"a\", 2); } set { } }", 2},
		"a getter after a setter":    {"public (int, string, int) Size { set { } get { return (1, \"a\", 2); } }", 2},
		"beside another property":    {"public (int, string, int) Size;\n    public int Count => 1;", 0},
	} {
		t.Run(name, func(t *testing.T) {
			source := "namespace Shop;\n\npublic sealed class Desk\n{\n    " + test.source + "\n}\n"
			found := shipped(t, "positional-tuple-return").Find(csharptest.FromSource(t, map[string]string{"Shop/Desk.cs": source}))
			if len(found) != test.want {
				t.Errorf("found %d, want %d: %v", len(found), test.want, found)
			}
		})
	}
}

func TestAClassOfHundredsOfPropertiesIsJudgedToItsEndCS(t *testing.T) {
	var members strings.Builder
	for at := range 300 {
		fmt.Fprintf(&members, "    public static Language Tongue%d => new();\n", at)
	}
	source := "namespace Shop;\n\npublic sealed class Language\n{\n" + members.String() + "    public (int, string, int) Size => (1, \"a\", 2);\n}\n"
	codebase := csharptest.FromSource(t, map[string]string{"Shop/Language.cs": source})
	if found := shipped(t, "positional-tuple-return").Find(codebase); len(found) != 1 {
		t.Errorf("found %d tuples, want the one", len(found))
	}
}
