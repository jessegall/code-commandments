package judge

import (
	"os"
	"slices"
	"testing"

	"github.com/jessegall/code-commandments/cli/dashboard"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && slices.Contains(dashboard.RefreshCommand{}.Names(), os.Args[1]) {
		os.Exit(0)
	}

	os.Exit(m.Run())
}
