// Package source says which files the tool judges and finds them: a file's language from its extension, the walk over a tree that skips what is never source, and the paths a project excluded.
package source

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/contract"
	"github.com/jessegall/code-commandments/walk"
)

// Language is a language the tool reads, named by its file extension.
type Language string

const (
	PHP        Language = "php"
	Vue        Language = "vue"
	TypeScript Language = "ts"
	Python     Language = "py"
	CSharp     Language = "cs"
	Go         Language = "go"
)

var Languages = []Language{PHP, Vue, TypeScript, Python, CSharp, Go}

// facts is what the CLI knows of a language beyond the contract's own facts of it: the name its stream writes, the
// engines that judge it, the files that declare a project of it where only such a project is read, the languages read
// alongside it because they publish facts its rules use (a server type a frontend mirrors, and back), the case the PHP
// tool's Language enum named it by where that is not its label, and the folders of a project that are read beside its
// judged code for what they say of it, such as its tests. For a project's folders it knows the file whose folder is one
// unit, so source beside it makes that whole folder the source; the files that set up a tool and are no source; how a
// line begins that says a file declares code, where one can also be settings or a template; and how the language's own
// project files name the folders a build writes and the ones that hold tests.
type facts struct {
	written      contract.Language
	engines      []catalog.Engine
	manifests    []string
	alongside    []Language
	legacyCase   string
	beside       func(root string) []string
	unit         string
	setup        []setupFile
	opens        string
	outputs      func(root string) []string
	testProjects func(root string) []string
}

// setupFile is a file name that sets up a tool: anywhere, or only in a folder that holds the file it lies beside.
type setupFile struct {
	name   string
	beside string
}

var described = map[Language]facts{
	PHP:        {written: contract.PHP, engines: []catalog.Engine{catalog.PHP}, alongside: []Language{Vue, TypeScript}, beside: composerFoldersBeside, opens: "namespace "},
	Vue:        {written: contract.Vue, engines: []catalog.Engine{catalog.Vue, catalog.TypeScript}, alongside: []Language{PHP}},
	TypeScript: {written: contract.TypeScript, engines: []catalog.Engine{catalog.Vue, catalog.TypeScript}, alongside: []Language{PHP}, legacyCase: "TypeScript", setup: []setupFile{{name: "*.config.*"}, {name: "gulpfile.*"}, {name: "Gruntfile.*"}, {name: "*.min.js"}, {name: "*.*.*", beside: "package.json"}}},
	Python:     {written: contract.Python, engines: []catalog.Engine{catalog.Python}, setup: []setupFile{{name: "setup.py"}, {name: "noxfile.py"}}},
	CSharp:     {written: contract.CSharp, engines: []catalog.Engine{catalog.CSharp}, legacyCase: "CSharp", unit: "*.csproj", outputs: dotnetOutputs, testProjects: dotnetTestProjects},
	Go:         {written: contract.Go, engines: []catalog.Engine{catalog.Go}, manifests: []string{"go.mod"}, unit: "go.mod"},
}

func Of(stream contract.Language) (Language, bool) {
	for named, held := range described {
		if held.written == stream {
			return named, true
		}
	}

	return "", false
}

func (l Language) FoldersBeside(root string) []string {
	if described[l].beside == nil {
		return nil
	}

	return described[l].beside(root)
}

func (l Language) IsReadByFolder() bool {
	return described[l].unit != ""
}

func (l Language) IsUnit(folder string) bool {
	return slices.ContainsFunc(walk.Entries(folder), func(file string) bool {
		isUnit, _ := filepath.Match(described[l].unit, filepath.Base(file))

		return isUnit
	})
}

func (l Language) TestNames() []string {
	return contract.TestNamesOf(l.Written())
}

func (l Language) IsSetup(path string) bool {
	return slices.ContainsFunc(described[l].setup, func(file setupFile) bool {
		matched, _ := filepath.Match(file.name, filepath.Base(path))

		return matched && (file.beside == "" || walk.IsFile(filepath.Join(filepath.Dir(path), file.beside)))
	})
}

func (l Language) DeclaresIn(path string) bool {
	opens := described[l].opens
	if opens == "" {
		return true
	}
	text, err := os.ReadFile(path)

	return err == nil && slices.ContainsFunc(strings.Split(string(text), "\n"), func(line string) bool { return strings.HasPrefix(line, opens) })
}

func BuildFolders(root string) []string {
	return fromProjects(root, func(held facts) func(string) []string { return held.outputs })
}

func TestProjects(root string) []string {
	return fromProjects(root, func(held facts) func(string) []string { return held.testProjects })
}

func fromProjects(root string, reads func(facts) func(string) []string) []string {
	var folders []string
	for _, language := range Languages {
		if read := reads(described[language]); read != nil {
			folders = append(folders, read(root)...)
		}
	}

	return folders
}

func (l Language) Written() contract.Language {
	return described[l].written
}

func (l Language) Extensions() []string {
	return contract.ExtensionsOf(l.Written())
}

// OfFile is the language of the file by its extension; none for a file of no language the tool reads.
func OfFile(path string) Language {
	stream, _ := contract.LanguageOfPath(path)
	named, _ := Of(stream)

	return named
}

func (l Language) DeclaredIn(root string, excluded Excluded) bool {
	named := described[l].manifests
	if len(named) == 0 {
		return true
	}

	return declaredAt(root, named) || declaredAbove(root, named) || declaredUnder(root, excluded, named)
}

func declaredAt(folder string, named []string) bool {
	for _, name := range named {
		if walk.Exists(filepath.Join(folder, name)) {
			return true
		}
	}

	return false
}

func declaredAbove(root string, named []string) bool {
	at := root
	for {
		parent := filepath.Dir(at)
		if parent == at {
			return false
		}
		if declaredAt(parent, named) {
			return true
		}
		at = parent
	}
}

var manifestSearches atomic.Int64

func ManifestSearches() int64 {
	return manifestSearches.Load()
}

func declaredUnder(root string, excluded Excluded, named []string) bool {
	manifestSearches.Add(1)
	found := false
	walk.Folders(root, excluded, func(dir string) {
		found = found || slices.ContainsFunc(named, func(name string) bool { return walk.IsFile(filepath.Join(dir, name)) })
	})

	return found
}

func Judges(path string) bool {
	_, named := contract.LanguageOfPath(path)

	return named
}

func (l Language) Engines() []catalog.Engine {
	return described[l].engines
}

func (l Language) Comment(text string) string {
	return contract.CommentOf(l.Written(), text)
}

// Reaching is the languages a judging of the changed files reads: each language a changed file is written in, and each
// that publishes facts one of those reads alongside. A language none of whose files changed is neither read nor judged.
// With nothing changed named, every language is read.
func Reaching(changed []string, languages []Language) []Language {
	if len(changed) == 0 {
		return languages
	}
	var written []Language
	for _, path := range changed {
		if language := OfFile(path); !slices.Contains(written, language) {
			written = append(written, language)
		}
	}

	return slices.DeleteFunc(slices.Clone(languages), func(language Language) bool {
		return !slices.Contains(written, language) && !slices.ContainsFunc(written, func(reads Language) bool {
			return slices.Contains(reads.ReadAlongside(), language)
		})
	})
}

// ReadAlongside are the languages read with this one because they publish facts its rules use.
func (l Language) ReadAlongside() []Language {
	return described[l].alongside
}

// LegacyCase is the case of the PHP tool's Language enum that named this language in an old configuration.
func (l Language) LegacyCase() string {
	if named := described[l].legacyCase; named != "" {
		return named
	}

	return l.Label()
}

func (l Language) Label() string {
	return contract.Label(l.Written())
}

func NamedIn(text string) (Language, bool) {
	for _, language := range Languages {
		if strings.HasSuffix(strings.TrimRight(text, " \t\n\r\x00\x0B"), "— in "+language.Label()) {
			return language, true
		}
	}

	return "", false
}

func OfEngine(engine catalog.Engine) []Language {
	var read []Language
	for _, language := range catalog.LanguagesOf(engine) {
		named, _ := Of(language)
		read = append(read, named)
	}

	return read
}
