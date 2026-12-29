package rule

import (
	"testing"

	"github.com/jessegall/code-commandments/contract"
	"github.com/jessegall/code-commandments/engine"
)

// A C# class may be split over several files, and only one part need say that it is abstract or hold its private
// constructor. What a rule learns of the class must not turn on which part the codebase lists first.
func TestARuleReadsASplitTypeTheSameWhicheverPartComesFirst(t *testing.T) {
	reading := parsed(t, written(`"find": {"select": "type", "as": "t", "where": ["=", "$t.name", "Builder"], "let": [["pipeline", ["typeDeclaration", "global::Core.Pipeline"]]], "having": ["some", "$pipeline.modifiers", "m", ["=", "$m", "abstract"]], "emit": "$t"}`))
	typed := func(path, name string, modifiers ...string) *contract.File {
		return &contract.File{Path: path, Language: contract.CSharp, Root: &contract.Node{Kind: "file",
			Parts: contract.Parts{{Role: "statements", List: true, Nodes: []*contract.Node{{ID: 1, Kind: "type",
				Facts: &contract.Facts{Name: name, Symbol: "global::Core." + name, Modifiers: modifiers}}}}}}}
	}
	builder := typed("/core/Builder.cs", "Builder")
	telling := typed("/core/Pipeline.cs", "Pipeline", "abstract", "partial")
	silent := typed("/core/Pipeline.Hooks.cs", "Pipeline", "partial")

	for order, files := range map[string][]*contract.File{
		"the telling part first": {builder, telling, silent},
		"the telling part last":  {builder, silent, telling},
	} {
		if found := reading.Find(engine.Load(&contract.Stream{Header: contract.Header{Language: contract.CSharp}, Files: files})); len(found) != 1 {
			t.Errorf("%s: want the builder found, got %d findings", order, len(found))
		}
	}
}
