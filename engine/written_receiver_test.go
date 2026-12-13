package engine_test

import (
	"fmt"
	"testing"

	"github.com/jessegall/code-commandments/engine"
)

// A fluent chain of calls nothing resolves is typed link by link: each link's receiver is its subject's, worked out
// once. Walked again for every link, sixty links would take 2^60 steps and the test would never end.
func TestALongChainOfUnresolvedCallsIsTypedOnceALink(t *testing.T) {
	root := t.TempDir()
	next := 2
	chain := linked(60, &next)
	stream := fmt.Sprintf(`{"header": {"contract": "tree", "version": 5, "language": "php", "bridge": {"name": "probe", "version": "8.0.0"}, "roots": [%q]}}
{"file": {"path": %q, "language": "php", "errors": 0, "module": "App", "resolver": {"tool": "php-parser", "ran": true}, "root": {"id": 0, "kind": "file", "span": [0, 40, 1], "parts": {"modules": [{"id": 1, "kind": "module", "span": [0, 40, 1], "name": "App", "parts": {"statements": [%s]}}]}}, "comments": []}}
{"program": {"symbols": []}}
{"trailer": {"files": 1}}
`, root, root+"/Chain.php", chain)
	codebase, err := engine.FromString(stream, nil)
	if err != nil {
		t.Fatal(err)
	}
	calls := codebase.WhereKind("call").Get()
	for _, call := range calls {
		call.Typed()
	}
	if len(calls) != 60 {
		t.Errorf("the chain holds %d calls, not 60", len(calls))
	}
}

// linked is a chain of links calls, its nodes numbered in pre-order from next.
func linked(links int, next *int) string {
	id := *next
	*next++
	if links == 0 {
		return fmt.Sprintf(`{"id": %d, "kind": "reference", "form": "name", "span": [0, 5, 1], "name": "builder"}`, id)
	}
	access := *next
	*next++
	subject := linked(links-1, next)
	member := *next
	*next++

	return fmt.Sprintf(`{"id": %d, "kind": "call", "span": [0, 30, 1], "parts": {"callee": {"id": %d, "kind": "access", "form": "instance", "span": [0, 25, 1], "parts": {"subject": %s, "member": {"id": %d, "kind": "reference", "form": "name", "span": [22, 25, 1], "name": "with"}}}}}`, id, access, subject, member)
}
