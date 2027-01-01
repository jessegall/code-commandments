package fixture_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/cli/scan"
	"github.com/jessegall/code-commandments/cli/source"
	"github.com/jessegall/code-commandments/contract"
	"github.com/jessegall/code-commandments/engine"
	"github.com/jessegall/code-commandments/rule"
	"github.com/jessegall/code-commandments/rules"
	"github.com/jessegall/code-commandments/walk"
)

const changesPerProject = 15

// A rule that names what it looks up in the whole tree answers from memory exactly what it would find anew, whichever
// file came or went in between, and is not asked about every file again. So does a rule that stands on the whole tree,
// which remembers the nodes it can start from. Each project is parsed once, some of its files
// twice under another name, and every turn judges it without one file that shares a name with a file holding a finding.
func TestRulesNamingTheirLookupsRememberWhatAFreshJudgingFinds(t *testing.T) {
	for _, each := range projects {
		if slices.Contains(each.engines, catalog.CSharp) {
			continue
		}
		t.Run(each.folder, func(t *testing.T) {
			var looking, standing []rule.Detector
			for _, judged := range each.engines {
				for _, shipped := range rules.Of(judged) {
					if rule.NamesWhatItAsks(shipped) {
						looking = append(looking, shipped)
					} else if rule.StandsOnTheTree(shipped) {
						standing = append(standing, shipped)
					}
				}
			}
			tree := readOnce(t, each.folder)
			random := rand.New(rand.NewPCG(1, 2))
			most, asked, turned := 0, 0, 0
			earlier := map[string][]string{}
			without := ""
			for range changesPerProject {
				codebase := tree.without(without)
				var found []string
				for _, detector := range slices.Concat(looking, standing) {
					name := detector.Sin().Definition().Name
					before := engine.Counted().Judged
					remembered := placesOf(rule.FindRemembering(detector, codebase))
					counted := int(engine.Counted().Judged - before)
					t.Setenv("COMMANDMENTS_RULE_PASSES_OFF", "starts")
					fresh := placesOf(engine.ProjectMatches(detector.Find(codebase)))
					t.Setenv("COMMANDMENTS_RULE_PASSES_OFF", "")
					if !slices.Equal(remembered, fresh) {
						t.Errorf("without %s, %s remembers %v and finds %v", without, name, onlyIn(remembered, fresh), onlyIn(fresh, remembered))
					}
					if last, judged := earlier[name]; judged && rule.NamesWhatItAsks(detector) {
						asked, most = asked+counted, most+len(codebase.Files())
						if elsewhere := append(onlyIn(fresh, last), onlyIn(last, fresh)...); slices.ContainsFunc(elsewhere, func(place string) bool { return !strings.HasPrefix(place, without+":") }) {
							turned++
						}
					}
					earlier[name] = fresh
					found = append(found, fresh...)
				}
				without = tree.sharingAName(random, found)
			}
			t.Logf("%d rules by their lookups and %d by where they start, asked %d of %d, %d times a finding turned in a file that did not change", len(looking), len(standing), asked, most, turned)
			if turned == 0 {
				t.Error("no file that went turned a finding in another, so nothing here proves a lookup")
			}
			if asked*2 > most {
				t.Errorf("asked %d of %d answers again for one file at a time", asked, most)
			}
		})
	}
}

// parsed is a fixture project read by its bridges once, with the names each file holds and the files that hold a name.
type parsed struct {
	root    string
	streams []*contract.Stream
	names   map[string][]string
	heldBy  map[string][]string
}

var identifier = regexp.MustCompile(`\b[A-Za-z_]{5,}\b`)

const everyCopied = 12

func readOnce(t *testing.T, folder string) parsed {
	t.Helper()
	root := walk.Real(t.TempDir())
	if err := os.CopyFS(root, os.DirFS(filepath.Join("..", "tests", "Fixtures", folder))); err != nil {
		t.Fatal(err)
	}
	sources := scan.Walk([]string{root}, source.Excluded{})
	tree := parsed{root: root, names: map[string][]string{}, heldBy: map[string][]string{}}
	for _, reading := range scan.Bridges {
		for at, path := range sources.Files(reading.Languages...) {
			if at%everyCopied == 0 {
				content, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				extension := filepath.Ext(path)
				if err := os.WriteFile(strings.TrimSuffix(path, extension)+"Again"+extension, content, 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	sources = scan.Walk([]string{root}, source.Excluded{})
	for _, reading := range scan.Bridges {
		files := sources.Files(reading.Languages...)
		if len(files) == 0 {
			continue
		}
		stream, err := reading.Read([]string{root}, files, func() {})
		if err != nil {
			t.Fatal(err)
		}
		tree.streams = append(tree.streams, stream)
		for _, file := range stream.Files {
			content, err := os.ReadFile(file.Path)
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range slices.Compact(slices.Sorted(slices.Values(identifier.FindAllString(string(content), -1)))) {
				tree.names[file.Path] = append(tree.names[file.Path], name)
				tree.heldBy[name] = append(tree.heldBy[name], file.Path)
			}
		}
	}

	return tree
}

func (p parsed) without(path string) *engine.Codebase {
	streams := make([]*contract.Stream, 0, len(p.streams))
	for _, stream := range p.streams {
		left := *stream
		left.Files = slices.DeleteFunc(slices.Clone(stream.Files), func(file *contract.File) bool { return file.Path == path })
		streams = append(streams, &left)
	}

	codebase := engine.Load(streams...)
	codebase.Rooted(p.root)

	return codebase
}

const fewFiles = 6

// sharingAName is a file that holds a name a file with a finding holds too, and few others: the likeliest to turn it.
func (p parsed) sharingAName(random *rand.Rand, found []string) string {
	for range 100 {
		path, _, _ := strings.Cut(found[random.IntN(len(found))], ":")
		names := p.names[path]
		if len(names) == 0 {
			continue
		}
		others := slices.DeleteFunc(slices.Clone(p.heldBy[names[random.IntN(len(names))]]), func(other string) bool { return other == path })
		if len(others) > 0 && len(others) <= fewFiles {
			return others[random.IntN(len(others))]
		}
	}

	return ""
}

func placesOf(matches []engine.Match) []string {
	places := make([]string, 0, len(matches))
	for _, match := range matches {
		places = append(places, fmt.Sprintf("%s:%d %s", match.File(), match.Line(), match.Node().Kind))
	}
	slices.Sort(places)

	return places
}

func onlyIn(one, other []string) []string {
	return slices.DeleteFunc(slices.Clone(one), func(place string) bool { return slices.Contains(other, place) })
}
