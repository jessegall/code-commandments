package csharp

import (
	"slices"
	"testing"

	"github.com/jessegall/code-commandments/engine/csharp/csharptest"
)

func TestAPrivateMemberCalledWithAValueOfAnUnknownTypeIsUsed(t *testing.T) {
	codebase := csharptest.FromSource(t, map[string]string{"Reader.cs": `using Missing.Library;

namespace Shop;

public sealed class Reader(ISymbol symbol)
{
    private static string Described(ISymbol symbol, int depth) => symbol.Name + depth;

    private static string Spare(ISymbol symbol) => symbol.Name;

    public string Text() => Described(symbol, 2);
}`})
	var names []string
	for _, match := range shipped(t, "unused-private-member").Find(codebase) {
		names = append(names, match.Name())
	}
	if !slices.Equal(names, []string{"Spare"}) {
		t.Errorf("found %q, want only the member nothing calls", names)
	}
}
