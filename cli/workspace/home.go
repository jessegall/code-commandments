package workspace

import (
	"path/filepath"
	"slices"
	"sort"

	"github.com/jessegall/code-commandments/cli/source"
	"github.com/jessegall/code-commandments/walk"
)

const ListsFile = "lists.json"

// Home is a folder a project keeps its own commandments in: where its rules, their samples, its skills and its named
// lists stand.
type Home struct {
	Rules   string
	Samples string
	Skills  string
	Lists   string
}

func HomeIn(root string) Home {
	dir := filepath.Join(root, walk.Commandments)

	return homeAt(dir, filepath.Join(dir, walk.Detectors))
}

// FormerHomeIn is the hidden folder a project kept its own commandments in before, read beside the visible one.
func FormerHomeIn(root string) Home {
	dir := At(root, "").Shared(Custom)

	return homeAt(dir, dir)
}

func homeAt(dir, rules string) Home {
	return Home{rules, filepath.Join(dir, walk.Samples), filepath.Join(dir, "skills"), filepath.Join(dir, ListsFile)}
}

func Homes(root string) []Home {
	return []Home{HomeIn(root), FormerHomeIn(root)}
}

func (h Home) Exists() bool {
	return walk.Exists(h.Rules)
}

func (h Home) Classes() []string {
	files := source.FilesIn(h.Rules, source.PHP, source.Under(h.Rules, []string{walk.Samples}))
	sort.Strings(files)

	return files
}

func IsSample(root, path string) bool {
	return slices.ContainsFunc(Homes(root), func(home Home) bool { return walk.Within(home.Samples, path) })
}
