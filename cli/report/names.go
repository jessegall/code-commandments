package report

import (
	"encoding/json"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/jessegall/code-commandments/cli/git"
	"github.com/jessegall/code-commandments/cli/jsonfile"
)

// knownNames is the variable a journal gives the project's names in, as a JSON list: only the journal knows them when
// the tool is handed no more than a few files.
const knownNames = "JOURNAL_PROJECT_NAMES"

// Names are the words that say whose code it is.
type Names struct {
	Projects  []string
	Companies []string
	People    []string
	// Unknown says which of the places that hold them could not be read, for whoever has to look for a name by hand.
	Unknown []string
}

// NamesOf are the names a project goes by: what the journal says, the project's own manifests, its folder and its Git
// remote, and the account that works in it.
const unknownProject = "the project's name"

func NamesOf(folder string) Names {
	var names Names
	var known []string
	if given := os.Getenv(knownNames); given != "" && json.Unmarshal([]byte(given), &known) == nil {
		names.scoped(known...)
	} else if checkout := git.ProjectRoot(folder); checkout != "" {
		names.Projects = append(names.Projects, filepath.Base(folder), filepath.Base(checkout))
		remote := remoteOf(checkout)
		names.scoped(remote)
		if remote == "" {
			names.Unknown = append(names.Unknown, unknownProject)
		}
	} else {
		names.Unknown = append(names.Unknown, unknownProject)
	}

	if composer, read := jsonfile.Read(filepath.Join(folder, "composer.json")); read {
		names.ofManifest(composer)
	}
	if manifest, read := jsonfile.Read(filepath.Join(folder, "package.json")); read {
		names.ofManifest(manifest)
	}
	for file, naming := range map[string]*regexp.Regexp{"go.mod": goModule, "pyproject.toml": pythonProject} {
		if text, err := os.ReadFile(filepath.Join(folder, file)); err == nil {
			for _, named := range naming.FindAllStringSubmatch(string(text), -1) {
				names.scoped(named[1])
			}
		}
	}
	if account, err := user.Current(); err == nil {
		names.People = append(names.People, account.Username)
	}

	return names
}

var (
	goModule      = regexp.MustCompile(`(?m)^module\s+(\S+)`)
	pythonProject = regexp.MustCompile(`(?m)^name\s*=\s*["']([^"']+)["']`)
	remoteURL     = regexp.MustCompile(`(?m)^\s*url\s*=\s*\S*?[:/]([\w.\-]+/[\w.\-]+?)(?:\.git)?\s*$`)
)

func remoteOf(folder string) string {
	config, _ := os.ReadFile(filepath.Join(folder, ".git", "config"))
	if named := remoteURL.FindStringSubmatch(string(config)); named != nil {
		return named[1]
	}

	return ""
}

// scoped adds names written as owner/name: the owner is the company, the rest the project.
func (n *Names) scoped(names ...string) {
	for _, name := range names {
		parts := slices.DeleteFunc(strings.Split(strings.TrimPrefix(name, "@"), "/"), isHost)
		if len(parts) == 0 {
			continue
		}
		n.Projects = append(n.Projects, parts[len(parts)-1])
		n.Companies = append(n.Companies, parts[:len(parts)-1]...)
	}
}

// isHost says whether a part of a name is where it is kept, such as github.com in the name of a Go module.
func isHost(part string) bool {
	return strings.Contains(part, ".")
}

func (n *Names) ofManifest(manifest *jsonfile.Object) {
	if name, _ := manifest.Get("name"); name != nil {
		if written, isText := name.(string); isText {
			n.scoped(written)
		}
	}
	people := []any{}
	if authors, _ := manifest.Get("authors"); authors != nil {
		if several, isList := authors.([]any); isList {
			people = append(people, several...)
		}
	}
	if author, _ := manifest.Get("author"); author != nil {
		people = append(people, author)
	}
	for _, person := range people {
		if held, isObject := person.(*jsonfile.Object); isObject {
			person, _ = held.Get("name")
		}
		if written, isText := person.(string); isText {
			name, _, _ := strings.Cut(written, "<")
			n.People = append(n.People, strings.TrimSpace(name))
		}
	}
	for _, key := range []string{"autoload", "autoload-dev"} {
		loads, _ := manifest.Get(key)
		held, isObject := loads.(*jsonfile.Object)
		if !isObject {
			continue
		}
		mapped, _ := held.Get("psr-4")
		if spaces, isObject := mapped.(*jsonfile.Object); isObject {
			for _, space := range spaces.Keys() {
				first, _, _ := strings.Cut(space, `\`)
				n.Projects = append(n.Projects, first)
			}
		}
	}
}

// properName is one name as it is looked for: however its words are joined, and the neutral word that replaces it.
type properName struct {
	shape  *regexp.Regexp
	kind   Secrecy
	stands string
	long   bool
}

// ordinary words name no project: a project called one of them would lose every such word of its code.
var ordinary = strings.Fields("app apps api web www site website backend frontend server client service services src core common shared lib libs main master project company person laravel symfony vue nuxt react php python go golang dotnet csharp typescript javascript node illuminate spatie test tests demo example packages package code database domain modules module application framework platform com org net io nl github gitlab bitbucket git root admin user runner nobody home the and")

func (n Names) proper() []properName {
	var proper []properName
	seen := map[string]bool{}
	for _, group := range []struct {
		names  []string
		kind   Secrecy
		stands string
	}{{n.Projects, aName, "project"}, {n.Companies, aName, "company"}, {n.People, aPerson, "person"}} {
		for _, name := range group.names {
			words := wordsOf(name)
			for _, asked := range [][]string{words, withoutNumber(words)} {
				joined := strings.Join(asked, "")
				if len(joined) < 3 || seen[joined] || len(asked) == 1 && slices.Contains(ordinary, joined) {
					continue
				}
				seen[joined] = true
				proper = append(proper, properName{regexp.MustCompile(`(?i)` + strings.Join(asked, `[\-_ .]?`)), group.kind, group.stands, len(joined) >= 6})
			}
		}
	}
	slices.SortStableFunc(proper, func(a, b properName) int { return len(b.shape.String()) - len(a.shape.String()) })

	return proper
}

var wordOfName = regexp.MustCompile(`[A-Z]+(?:[a-z]+|\b|_)|[A-Z]?[a-z]+|[0-9]+|[A-Z]+`)

func wordsOf(name string) []string {
	var words []string
	for _, word := range wordOfName.FindAllString(name, -1) {
		words = append(words, strings.ToLower(strings.Trim(word, "_")))
	}

	return words
}

func withoutNumber(words []string) []string {
	if last := len(words) - 1; last > 0 && digit.MatchString(words[last]) {
		return words[:last]
	}

	return words
}

func (m *Masker) properNames(text string) []hidden {
	var found []hidden
	for _, name := range m.names {
		for _, at := range name.shape.FindAllStringIndex(text, -1) {
			if !name.long && !(spot{text, at[0], at[1]}).standsAlone() {
				continue
			}
			found = append(found, hidden{at[0], at[1], name.kind, inTheCaseOf(text[at[0]:at[1]], name.stands)})
		}
	}

	return found
}

// standsAlone says whether a short name is a word by itself, also inside a longer name such as acmeOrder or ACME_KEY.
func (s spot) standsAlone() bool {
	isUpper := func(at int) bool { return s.text[at] >= 'A' && s.text[at] <= 'Z' }
	opens := s.start == 0 || !isLetter(s.text[s.start-1]) || isUpper(s.start) && !isUpper(s.start-1)
	goesOnLower := s.end+1 < len(s.text) && isLetter(s.text[s.end+1]) && !isUpper(s.end+1)
	closes := s.end == len(s.text) || !isLetter(s.text[s.end]) || isUpper(s.end) && (!isUpper(s.end-1) || goesOnLower)

	return opens && closes
}

func inTheCaseOf(found, stands string) string {
	letters := letter.FindAllString(found, -1)
	if len(letters) == 0 || letters[0] != strings.ToUpper(letters[0]) {
		return stands
	}
	if strings.ToUpper(found) == found && len(letters) > 1 {
		return strings.ToUpper(stands)
	}

	return strings.ToUpper(stands[:1]) + stands[1:]
}
