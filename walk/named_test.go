package walk

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAPathOrAPatternNamesWhatLiesInItsFolder(t *testing.T) {
	for _, each := range []struct {
		given, path string
		names       bool
	}{
		{"resources/js", "resources/js/pages/Home.vue", true},
		{"/resources/js/", "resources/js/pages/Home.vue", true},
		{"resources/js", "resources/jsx/Home.vue", false},
		{".", "Home.vue", true},
		{"modules/*/src", "modules/orders/src/deep/down/order.py", true},
		{"modules/*/src", "modules/orders/lib/order.py", false},
		{"modules/*/src", "modules/orders/deep/src/order.py", false},
		{"**/js", "modules/orders/js/order.ts", true},
		{"**/js", "js/order.ts", true},
		{"**/*.vue", "modules/orders/Order.vue", true},
		{"**/*.vue", "modules/orders/order.ts", false},
		{"v?", "v2/order.go", true},
		{"v?", "v10/order.go", false},
	} {
		if got := Names(each.given, each.path); got != each.names {
			t.Errorf("%q names %s=%v, want %v", each.given, each.path, got, each.names)
		}
	}
}

func TestAPatternStandsForEveryFolderAndFileItMatches(t *testing.T) {
	root := Real(t.TempDir())
	for _, file := range []string{
		"app/Order.php",
		"modules/orders/src/order.py",
		"modules/orders/src/src/deep.py",
		"modules/orders/tests/order.py",
		"modules/legacy/src/order.py",
		"modules/orders/Order.vue",
		"node_modules/orders/src/order.py",
	} {
		path := filepath.Join(root, file)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	excluded := Under(root, []string{"modules/legacy"})
	every := func(string) bool { return true }

	for given, want := range map[string]string{
		"app gone":            "app gone",
		"app/ .":              "app .",
		"modules/*/src":       "modules/orders/src",
		"modules **/src":      "modules",
		"**/src":              "modules/orders/src",
		"**/*.vue":            "modules/orders/Order.vue",
		"app **/*.vue **/src": "app modules/orders/src modules/orders/Order.vue",
		"nothing/*":           "",
	} {
		var named []string
		for _, path := range Named(root, strings.Fields(given), excluded, every) {
			relative, err := filepath.Rel(root, path)
			if err != nil {
				t.Fatal(err)
			}
			named = append(named, relative)
		}
		if !slices.Equal(named, strings.Fields(want)) {
			t.Errorf("%q names %q, want %q", given, named, want)
		}
	}
}
