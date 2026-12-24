package csharp

import (
	"testing"

	"github.com/jessegall/code-commandments/engine/csharp/csharptest"
)

func TestAPrivateMemberAQueryExpressionReadsIsUsedCS(t *testing.T) {
	codebase := csharptest.FromSource(t, map[string]string{"Shop.cs": `using System.Collections.Generic;
using System.Linq;

namespace Shop;

public sealed class Labels
{
    private static readonly string[] Words = ["new", "sale"];
    private static readonly int[] Sizes = [1, 2];

    private static string Joined(string word, int size) => word + size;

    private static string Spare(string word) => word;

    private static bool IsLong(string word) => word.Length > 3;

    public static List<string> All() =>
        (from word in Words
         from size in Sizes
         where !IsLong(word)
         orderby size
         select Joined(word, size)).ToList();
}`})
	var names []string
	for _, match := range shipped(t, "unused-private-member").Find(codebase) {
		names = append(names, match.Name())
	}
	if len(names) != 1 || names[0] != "Spare" {
		t.Errorf("found %q, want only the member no query and no method reads", names)
	}
}
