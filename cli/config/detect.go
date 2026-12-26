package config

import (
	"path"
	"slices"
	"strings"

	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/help"
	"github.com/jessegall/code-commandments/cli/jsonfile"
	"github.com/jessegall/code-commandments/cli/source"
	"github.com/jessegall/code-commandments/engine"
	"github.com/jessegall/code-commandments/walk"
)

// Folders is what a project's own tree says to check and to leave out, in the words of its config.
type Folders struct {
	Paths   []string `json:"paths"`
	Exclude []string `json:"exclude"`
}

// layout is the project as the detection reads it: its folder, every file of a language the tool reads, relative to
// that folder, and what its manifests say of them.
type layout struct {
	root     string
	files    []string
	named    []string
	dev      []string
	aside    []string
	composed bool
}

var (
	support = []string{"docs", "doc", "examples", "example", "samples", "sample", "scripts", "tools", "benchmarks", "benchmark", "stubs", "public"}

	frameworkFolders = []string{"database", "storage", "bootstrap", "config", "routes", "lang", "resources/views"}

	leftOutByName = append([]string{"__mocks__", "e2e", "cypress", "generated", "__generated__", "migrations"}, engine.TestFolders()...)
)

const (
	mostRootFilesNamed = 3
	leastFilesOfAKind  = 2
)

func DetectFolders(root string) Folders {
	root = strings.TrimRight(walk.Real(root), "/")
	read := layoutOf(root)
	left := read.leftOut()
	held := read.without(left)
	paths := held.roots(read.aside)

	if len(paths) == 0 {
		paths = held.roots(nil)
	}
	if slices.Contains(paths, ".") {
		left = append(left, held.supporting()...)
	}

	slices.Sort(paths)
	slices.Sort(left)

	return Folders{Paths: append([]string{}, paths...), Exclude: append([]string{}, slices.Compact(left)...)}
}

func layoutOf(root string) layout {
	read := layout{root: root, named: namedFolders(root), dev: source.ComposerFolders(root, "autoload-dev"), composed: len(source.ComposerFolders(root, "autoload")) > 0}
	if read.aside = support; walk.Exists(root + "/artisan") {
		read.aside = append(slices.Clone(support), frameworkFolders...)
	}
	for _, file := range source.Sources(root, source.Excluded{}) {
		read.files = append(read.files, strings.TrimPrefix(file, root+"/"))
	}

	return read
}

func (l layout) without(left []string) layout {
	excluded := source.Under(l.root, left)
	l.files = slices.DeleteFunc(slices.Clone(l.files), func(file string) bool { return excluded.Covers(l.root + "/" + file) })

	return l
}

func (l layout) roots(aside []string) []string {
	var paths, inRoot []string
	tops := map[string][]string{}

	for _, file := range l.files {
		switch top, _, isInFolder := strings.Cut(file, "/"); {
		case !l.isSource(file):
		case !isInFolder && !source.OfFile(file).IsReadByFolder():
			inRoot = append(inRoot, file)
		case !isInFolder && source.OfFile(file).IsUnit(l.root):
			return []string{"."}
		case isInFolder && (l.isNamed(file) || asideOf(file, aside) == ""):
			tops[top] = append(tops[top], file)
		}
	}

	if len(inRoot) > mostRootFilesNamed {
		return []string{"."}
	}

	for top, held := range tops {
		paths = append(paths, l.rootOf(top, held))
	}

	return append(paths, inRoot...)
}

func (l layout) rootOf(top string, held []string) string {
	var folders []string
	for _, folder := range l.named {
		if slices.ContainsFunc(held, func(file string) bool { return walk.Within(folder, file) }) {
			folders = append(folders, folder)
		}
	}

	unnamed := slices.DeleteFunc(slices.Clone(held), l.isNamed)
	holdsOther := slices.ContainsFunc(l.files, func(file string) bool { return walk.Within(top, file) && !l.isSource(file) })

	if len(folders) == 0 && !holdsOther {
		return top
	}
	for _, file := range unnamed {
		folders = append(folders, path.Dir(file))
	}

	return shared(folders)
}

func (l layout) supporting() []string {
	var folders []string
	for _, file := range l.files {
		if folder := asideOf(file, l.aside); folder != "" && !l.isNamed(file) {
			folders = append(folders, folder)
		}
	}

	return folders
}

func (l layout) isNamed(file string) bool {
	return slices.ContainsFunc(l.named, func(folder string) bool { return walk.Within(folder, file) })
}

func (l layout) isSource(file string) bool {
	switch language := source.OfFile(file); {
	case language.IsSetup(l.root + "/" + file), slices.ContainsFunc(l.dev, func(folder string) bool { return walk.Within(folder, file) }):
		return false
	case !l.composed || l.isNamed(file):
		return true
	default:
		return language.DeclaresIn(l.root + "/" + file)
	}
}

func (l layout) leftOut() []string {
	left := append(l.built(), engine.FoldersWritten(l.root)...)
	for _, file := range l.files {
		folders := strings.Split(path.Dir(file), "/")
		at := slices.IndexFunc(folders, func(name string) bool { return slices.Contains(leftOutByName, strings.ToLower(name)) })

		if at >= 0 && asideOf(file, l.aside) == "" && !slices.Contains(left, "**/"+folders[at]) {
			left = append(left, "**/"+folders[at])
		}
	}

	left = append(left, l.testProjects(source.Under(l.root, left))...)
	left = append(left, l.without(left).testNames()...)

	return append(left, l.without(left).generated()...)
}

func (l layout) testNames() []string {
	var patterns []string
	for _, language := range source.Languages {
		for _, pattern := range language.TestNames() {
			if slices.ContainsFunc(l.files, func(file string) bool {
				matched, _ := path.Match(pattern, path.Base(file))

				return matched && source.OfFile(file) == language
			}) {
				patterns = append(patterns, "**/"+pattern)
			}
		}
	}

	return patterns
}

func (l layout) built() []string {
	outputs := BuiltFolders(l.root)
	for _, folder := range source.BuildFolders(l.root) {
		outputs = append(outputs, "**/"+folder)
	}

	return slices.DeleteFunc(outputs, func(pattern string) bool {
		kind := strings.TrimPrefix(pattern, "**/")

		return slices.ContainsFunc(l.files, func(file string) bool {
			before, _, isInside := strings.Cut("/"+file, "/"+kind+"/")

			return isInside && !walk.Exists(l.root+before+"/artisan") && l.isSource(file)
		})
	})
}

func (l layout) testProjects(excluded source.Excluded) []string {
	var left []string
	for _, folder := range source.TestProjects(l.root) {
		if excluded.Covers(l.root + "/" + folder) {
			continue
		}
		if kind := path.Ext(folder); strings.HasSuffix(kind, "Tests") || strings.HasSuffix(kind, "Test") {
			folder = "**/*" + kind
		}
		left = append(left, folder)
	}

	return left
}

func (l layout) generated() []string {
	var written, byHand []string
	held, made, patterns := map[string]map[string]bool{}, map[string]int{}, map[string]int{}

	for _, file := range l.files {
		isWritten := engine.IsGeneratedFile(l.root + "/" + file)
		if isWritten {
			written = append(written, file)
			patterns[patternOf(file)]++
		} else {
			byHand = append(byHand, file)
		}
		for inner, folder := file, path.Dir(file); folder != "."; inner, folder = folder, path.Dir(folder) {
			if held[folder] == nil {
				held[folder] = map[string]bool{}
			}
			held[folder][inner] = true
			if isWritten {
				made[folder]++
			} else {
				made[folder] = -len(l.files)
			}
		}
	}

	folderOf := func(file string) string {
		folder := path.Dir(file)
		for parent := path.Dir(folder); made[parent] > 0 && len(held[parent]) > 1; parent = path.Dir(folder) {
			folder = parent
		}

		return folder
	}

	var folders, left []string
	for _, file := range written {
		if folder := folderOf(file); made[folder] > 0 && !slices.Contains(folders, folder) {
			folders = append(folders, folder)
		}
	}

	allByHand := "/" + strings.Join(byHand, "\n/")
	for _, file := range written {
		folder, pattern := folderOf(file), patternOf(file)
		name := sharedName(folder, folders)

		switch {
		case strings.Contains(name, "/") && !strings.Contains(allByHand, "/"+name+"/"):
			left = append(left, "**/"+name)
		case made[folder] >= leastFilesOfAKind:
			left = append(left, folder)
		case patterns[pattern] >= leastFilesOfAKind && pattern != "" && !slices.ContainsFunc(byHand, func(other string) bool { return patternOf(other) == pattern }):
			left = append(left, pattern)
		default:
			left = append(left, file)
		}
	}
	slices.Sort(left)

	return slices.Compact(left)
}

func sharedName(folder string, folders []string) string {
	common := strings.Split(folder, "/")
	isShared := false
	for _, other := range folders {
		if other == folder || path.Base(other) != path.Base(folder) {
			continue
		}
		parts := strings.Split(other, "/")
		at := 0
		for at < len(common) && at < len(parts) && common[len(common)-1-at] == parts[len(parts)-1-at] {
			at++
		}
		common, isShared = common[len(common)-at:], true
	}
	if !isShared {
		return ""
	}

	return strings.Join(common, "/")
}

func patternOf(file string) string {
	name := path.Base(file)
	extension := path.Ext(name)
	stem := strings.TrimSuffix(name, extension)

	if at := strings.Index(stem, "."); at > 0 {
		return "**/*" + stem[at:] + extension
	}
	if at := strings.LastIndex(stem, "_"); at > 0 {
		return "**/*" + stem[at:] + extension
	}

	return ""
}

func asideOf(file string, aside []string) string {
	for _, folder := range aside {
		if hidden := len(file) - len(strings.TrimLeft(file, "_")); strings.HasPrefix(strings.ToLower(file[hidden:]), folder+"/") {
			return file[:hidden+len(folder)]
		}
	}

	return ""
}

func shared(folders []string) string {
	common := strings.Split(folders[0], "/")
	for _, folder := range folders[1:] {
		parts := strings.Split(folder, "/")
		at := 0
		for at < len(common) && at < len(parts) && common[at] == parts[at] {
			at++
		}
		common = common[:at]
	}

	return strings.Join(common, "/")
}

// DetectCommand is `detect-folders`: what a project's own tree says to check and to leave out, for whoever sets it up.
type DetectCommand struct{}

func (DetectCommand) Names() []string {
	return []string{"detect-folders"}
}

func (DetectCommand) Help() help.Help {
	return help.Of("Look at a project and say which folders to check and which to leave out, without writing anything.").
		Form("detect-folders [folder]", "the paths and exclude its config names, and what the project's own files say where it names none").
		Option("--json", "print one JSON object with the lists `paths` and `exclude`; both are empty for a project without code").
		Option("--fresh", "look at the project's own files, also where its config names the folders")
}

func (c DetectCommand) Run(in *cli.Input, console cli.Console) (int, error) {
	folder, isGiven := in.FirstArgument()
	if !isGiven {
		folder = "."
	}
	if !walk.IsFolder(folder) {
		return help.Usage(console.Err, c, "No folder at '"+folder+"'."), nil
	}

	var own Config
	if !in.HasFlag("fresh") {
		var err error
		if own, err = Load(folder); err != nil {
			return 0, err
		}
	}

	detected := DetectFolders(folder)
	if len(own.Paths) > 0 {
		detected.Paths = own.Paths
	}
	if len(own.Excluded) > 0 {
		detected.Exclude = own.Excluded
	}

	if !in.HasFlag("json") {
		row(console, "Check", strings.Join(detected.Paths, ", "))
		row(console, "Leave out", strings.Join(detected.Exclude, ", "))

		return 0, nil
	}

	text, err := jsonfile.Compact(detected, false)
	if err != nil {
		return 0, err
	}

	return console.Say(text), nil
}
