package php_test

import (
	"testing"

	"github.com/jessegall/code-commandments/engine"
)

func resolvedAt(t *testing.T, codebase *engine.Codebase, written string) engine.Match {
	t.Helper()
	for _, node := range codebase.Where(func(node engine.Match) bool { return node.Written() == written }).Get() {
		if node.Role() == "expression" {
			return node
		}
	}

	t.Fatalf("no expression written %q in the source", written)

	return engine.Match{}
}

func TestAValueTheTypeEngineCannotReadCarriesNoType(t *testing.T) {
	codebase := phpSource(t, `<?php

namespace Shop;

final class Counter
{
    public function count($rows)
    {
        $total = $rows;

        return $total;
    }
}
`)

	for _, written := range []string{"$rows", "$total"} {
		if resolved := resolvedAt(t, codebase, written).Node().Resolved; resolved != nil {
			t.Errorf("%s carries the type %q, and nothing says what it holds", written, resolved.Text)
		}
	}
}

func TestAParameterDocumentedAsACollectionResolvesItsElement(t *testing.T) {
	codebase := phpSource(t, `<?php

namespace Shop;

final class Node {}

final class Tree
{
    /**
     * @param  array<int, Node>  $nodes  by id
     */
    public function __construct(public readonly array $nodes, public readonly array $labels) {}
}
`)

	parameters := codebase.Where(func(node engine.Match) bool { return node.Kind() == "parameter" }).Get()
	if len(parameters) != 2 {
		t.Fatalf("the constructor reads as %d parameters, want 2", len(parameters))
	}
	for _, parameter := range parameters {
		resolved := parameter.Child("declaredType").Node().Resolved
		switch parameter.Child("binding").Name() {
		case "nodes":
			if resolved == nil || resolved.Element == nil || resolved.Element.Name != `Shop\Node` || resolved.Origin != "docblock" {
				t.Errorf("$nodes, documented as array<int, Node>, resolves to %+v", resolved)
			}
		case "labels":
			if resolved != nil && resolved.Element != nil {
				t.Errorf("$labels, documented nowhere, resolves an element: %+v", resolved.Element)
			}
		}
	}
}

func TestAClosureParameterDocumentedWithASignatureResolvesWhatItReceives(t *testing.T) {
	codebase := phpSource(t, `<?php

namespace Shop;

use Closure;

final class Host {}

final class Journal
{
    /**
     * @param  Closure(Host, int): mixed  $scope
     */
    public function onHost(Closure $scope): self
    {
        return $this;
    }
}
`)

	parameter := codebase.Where(func(node engine.Match) bool { return node.Kind() == "parameter" }).Get()[0]
	resolved := parameter.Child("declaredType").Node().Resolved
	if resolved == nil || resolved.Kind != "function" || len(resolved.Parameters) != 2 || resolved.Parameters[0].Name != `Shop\Host` || resolved.Returns == nil || resolved.Returns.Name != "mixed" {
		t.Errorf("$scope, documented as Closure(Host, int): mixed, resolves to %+v", resolved)
	}
}

func TestACloneIsACallOfTheFormCopy(t *testing.T) {
	codebase := phpSource(t, `<?php

final class Cart
{
    public function copied(Cart $cart): Cart
    {
        return clone $cart;
    }
}
`)

	calls := codebase.Where(func(node engine.Match) bool { return node.Kind() == "call" }).Get()
	if len(calls) != 1 || calls[0].Node().Form != "copy" {
		t.Fatalf("clone reads as %d calls, the first of form %q; want one call of form copy", len(calls), calls[0].Node().Form)
	}
}

func TestAPipeIsACallOfTheFormPipeAndTheNamespaceConstantNamesItsNamespace(t *testing.T) {
	codebase := phpSource(t, `<?php

namespace Shop\Labels;

final class Slug
{
    public function of(string $title): string
    {
        return $title |> trim(...) |> strtolower(...);
    }

    public function home(): string
    {
        return __NAMESPACE__;
    }
}
`)

	pipes := codebase.Where(func(node engine.Match) bool { return node.Kind() == "call" && node.Node().Form == "pipe" }).Get()
	if len(pipes) != 2 {
		t.Errorf("two pipes read as %d calls of form pipe, want 2", len(pipes))
	}
	namespaces := codebase.Where(func(node engine.Match) bool { return node.Kind() == "reference" && node.Name() == "__NAMESPACE__" }).Get()
	if len(namespaces) != 1 || namespaces[0].Node().Refers != `Shop\Labels` {
		t.Errorf("__NAMESPACE__ reads as %d references; want one that refers to Shop\\Labels", len(namespaces))
	}
}

func TestACaughtFailureHasTheTypeItsCatchNames(t *testing.T) {
	codebase := phpSource(t, `<?php

namespace Shop;

final class TillClosed extends \RuntimeException {}

final class Till
{
    public function close(): string
    {
        try {
            throw new TillClosed('closed');
        } catch (TillClosed $closed) {
            return $closed->getMessage();
        }
    }
}
`)

	if resolved := resolvedAt(t, codebase, "$closed").Node().Resolved; resolved == nil || resolved.Name != `Shop\TillClosed` {
		t.Errorf("the variable a catch binds reads as %+v, not the TillClosed it catches", resolved)
	}
}
