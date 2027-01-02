package custom

import (
	"bytes"
	"os"
	"slices"

	"github.com/jessegall/code-commandments/cli/atomic"
	"github.com/jessegall/code-commandments/cli/workspace"
	"github.com/jessegall/code-commandments/rule"
)

func SchemaPath(root string) string {
	return workspace.At(root, "").Shared(rule.SchemaFile)
}

func WriteSchema(root string) error {
	if !slices.ContainsFunc(workspace.Homes(root), workspace.Home.Exists) {
		return nil
	}

	schema := rule.Schema()
	if held, err := os.ReadFile(SchemaPath(root)); err == nil && bytes.Equal(held, schema) {
		return nil
	}

	return atomic.Write(SchemaPath(root), string(schema))
}
