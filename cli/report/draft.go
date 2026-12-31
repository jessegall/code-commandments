package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/config"
	"github.com/jessegall/code-commandments/cli/jsonfile"
	"github.com/jessegall/code-commandments/cli/scan"
	"github.com/jessegall/code-commandments/cli/source"
	"github.com/jessegall/code-commandments/cli/workspace"
	"github.com/jessegall/code-commandments/contract"
	"github.com/jessegall/code-commandments/engine"
	"github.com/jessegall/code-commandments/rule"
	"github.com/jessegall/code-commandments/walk"
)

const (
	draftVerb = "draft"

	mostPlaces = 5
	mostBytes  = 200 << 10
	// mostWritten is the longest answer a journal hands to an agent whole; a longer one is cut, and is no JSON any more.
	mostWritten = 20000
	mostListed  = 60
)

// account is what an agent says about a finding that is wrong. The code itself is never in it: the tool reads that.
type account struct {
	Rule     string  `json:"rule"`
	Message  string  `json:"message"`
	Wrong    string  `json:"wrong"`
	Expected string  `json:"expected"`
	Why      string  `json:"why"`
	Places   []place `json:"places"`
}

// place is a piece of a file: its path from the root of the project, and its first and last line.
type place struct {
	File string `json:"file"`
	From int    `json:"from"`
	To   int    `json:"to"`
}

// Draft is a report ready to be read and sent: its title and its text, and what only the one who sends it is told, which
// stands first so nobody sends the text without having read it.
type Draft struct {
	Notes []string `json:"notes"`
	Title string   `json:"title"`
	Body  string   `json:"body"`
	// StillFound says whether the rule gives its finding on exactly the code in the text.
	StillFound bool     `json:"stillFound"`
	Masked     []Masked `json:"masked"`
}

// refusal is why no draft is made. Nothing of the project is in it but what the agent itself wrote.
type refusal string

func (r refusal) Error() string {
	return string(r)
}

func (c Command) draft(in *cli.Input, console cli.Console) (int, error) {
	from, given := in.Option("from")
	if !given {
		return 0, &cli.InvalidConfiguration{Reason: "report draft needs --from=FILE, the JSON that says what is wrong"}
	}
	folder, handed := in.Option("files")
	if !handed {
		folder = workspace.ProjectRoot(workingFolder())
	}
	raw, err := os.ReadFile(from)
	if err != nil {
		return 0, err
	}
	var said account
	if err := json.Unmarshal(raw, &said); err != nil {
		return 0, &cli.InvalidConfiguration{Reason: "--from holds no report: " + err.Error()}
	}

	drafted, err := draftOf(said, folder, c.Version)
	var refused refusal
	if errors.As(err, &refused) {
		console.Warn("✋ No report is made: " + refused.Error())

		return 2, nil
	}
	if err != nil {
		return 0, err
	}
	written, err := drafted.written()
	if err != nil {
		return 0, err
	}
	if length := utf8.RuneCountInString(written); length > mostWritten {
		console.Warn(fmt.Sprintf("✋ No report is made: it would be %d characters long, and %d is the most. Name fewer places, or shorter ones.", length, mostWritten))

		return 2, nil
	}
	fmt.Fprintln(console.Out, written)

	return 0, nil
}

// written is the draft as one line of JSON, with the signs of the code as they are.
func (d Draft) written() (string, error) {
	var out strings.Builder
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(d)

	return strings.TrimSuffix(out.String(), "\n"), err
}

func draftOf(said account, folder, version string) (Draft, error) {
	root, err := walk.Resolved(folder)
	if err != nil {
		return Draft{}, err
	}
	judged, err := ruleOf(said.Rule, root)
	if err != nil {
		return Draft{}, err
	}
	for name, text := range map[string]string{"wrong": said.Wrong, "expected": said.Expected, "why": said.Why} {
		if strings.TrimSpace(text) == "" {
			return Draft{}, refusal("`" + name + "` is empty. Whoever repairs the rule sees only this report")
		}
	}
	files, err := filesNamed(root, said.Places)
	if err != nil {
		return Draft{}, err
	}
	tuned, err := tunedIn(root, judged)
	if err != nil {
		return Draft{}, err
	}

	names := NamesOf(root)
	writing := draftWriter{said: said, version: version, root: root, names: names, masker: NewMasker(names), detector: tuned}

	return writing.write(files)
}

// tunedIn is a rule with the settings the project gave it, also when the project has turned it off since.
func tunedIn(root string, judged rule.Detector) (rule.Detector, error) {
	project, err := config.Load(root)
	if err != nil {
		return nil, err
	}
	every, err := project.Applied(rule.All())
	if err != nil {
		return nil, err
	}
	for _, tuned := range every {
		if catalog.Name(tuned) == catalog.Name(judged) && slices.Equal(rule.EnginesOf(tuned), rule.EnginesOf(judged)) {
			return tuned, nil
		}
	}

	return judged, nil
}

func ruleOf(name, project string) (rule.Detector, error) {
	if _, own := ownRule(name, project); own {
		return nil, refusal("`" + name + "` is a rule of this project itself, in .commandments/custom. Change it there")
	}
	if shared := sharedByEngines(name); len(shared) > 1 {
		return nil, refusal("more than one language has a rule `" + name + "`. Name it with its language, such as php/" + name)
	}
	named, known := rule.Named(name)
	if !known {
		return nil, refusal("there is no rule `" + name + "`")
	}

	return named, nil
}

// namedFile is one file of a report with every place in it.
type namedFile struct {
	path   string
	named  string
	text   string
	places []lineSpan
}

// private are files that hold keys by their nature: no report reads them, whatever it is about.
var private = regexp.MustCompile(`(?i)(?:^|/)(?:\.env[^/]*|[^/]*\.(?:pem|key|p12|pfx|crt|cer|der|jks|keystore|kdbx|ppk|ovpn)|id_(?:rsa|dsa|ecdsa|ed25519)[^/]*|auth\.json|\.npmrc|\.netrc|\.pypirc|\.htpasswd|credentials[^/]*|secrets?(?:\.[^/]*|/.*)|\.git/.*|\.ssh/.*|\.aws/.*)$`)

func filesNamed(root string, places []place) ([]*namedFile, error) {
	if len(places) == 0 {
		return nil, refusal("no place is named. Give the file and the lines the rule is wrong about")
	}
	var files []*namedFile
	for _, asked := range places {
		held := slices.IndexFunc(files, func(file *namedFile) bool { return file.named == asked.File })
		if held < 0 {
			file, err := readNamed(root, asked.File)
			if err != nil {
				return nil, err
			}
			files = append(files, file)
			held = len(files) - 1
		}
		last := strings.Count(strings.TrimSuffix(files[held].text, "\n"), "\n") + 1
		if asked.From < 1 || asked.To < asked.From || asked.To > last {
			return nil, refusal(fmt.Sprintf("%s has %d lines, and lines %d to %d were asked for", asked.File, last, asked.From, asked.To))
		}
		files[held].places = append(files[held].places, lineSpan{asked.From, asked.To})
	}
	if len(files) > mostPlaces {
		return nil, refusal(fmt.Sprintf("%d files are named, and a report holds %d at most", len(files), mostPlaces))
	}

	return files, nil
}

func holdsKeys(named string) refusal {
	return refusal(named + " may hold keys or passwords, so it is never read")
}

func readNamed(root, named string) (*namedFile, error) {
	if !filepath.IsLocal(named) {
		return nil, refusal(named + " is outside the project")
	}
	if private.MatchString(filepath.ToSlash(named)) {
		return nil, holdsKeys(named)
	}
	real, err := walk.Resolved(filepath.Join(root, named))
	if err != nil {
		return nil, refusal(named + " could not be read")
	}
	within, err := filepath.Rel(root, real)
	if err != nil || !filepath.IsLocal(within) {
		return nil, refusal(named + " leads out of the project")
	}
	if private.MatchString(filepath.ToSlash(within)) {
		return nil, holdsKeys(named)
	}
	if _, known := contract.LanguageOfPath(real); !known {
		return nil, refusal(named + " is written in no language the rules read")
	}
	info, err := os.Stat(real)
	if err != nil || !info.Mode().IsRegular() {
		return nil, refusal(named + " could not be read")
	}
	if info.Size() > mostBytes {
		return nil, refusal(named + " is larger than 200 KB")
	}
	text, err := os.ReadFile(real)
	if err != nil {
		return nil, refusal(named + " could not be read")
	}

	return &namedFile{path: real, named: named, text: string(text)}, nil
}

// draftWriter puts one report together.
type draftWriter struct {
	said     account
	version  string
	root     string
	names    Names
	masker   *Masker
	detector rule.Detector
}

// shown is a file as the report shows it: cut down, masked, and under a name that says nothing of the project.
type shown struct {
	*namedFile
	name string
	excerpt
	test bool
}

func (w draftWriter) write(files []*namedFile) (Draft, error) {
	paths := make([]string, len(files))
	for at, file := range files {
		paths[at] = file.path
	}
	read, before, err := w.judge(paths)
	if err != nil {
		return Draft{}, refusal("the files could not be read as code, so nothing says what is in them: " + err.Error())
	}

	var show []shown
	for _, file := range files {
		at := slices.IndexFunc(read, func(held *engine.File) bool { return held.Path == file.path })
		if at < 0 || read[at].Unread != "" || read[at].Errors > 0 {
			return Draft{}, refusal(file.named + " could not be read as code, so nothing says what is in it")
		}
		short := excerptOf(read[at].File, file.text, file.places)
		name := w.masker.Prose(file.named, filepath.Base(file.named))
		for slices.ContainsFunc(show, func(other shown) bool { return other.name == name }) {
			name = "Other" + name
		}
		hidden := len(w.masker.Hidden)
		short.code = w.masker.Code(file.named, short.code)
		short.inTheFile(w.masker.Hidden[hidden:])
		if again := NewMasker(w.names).Code("", short.code); again != short.code {
			return Draft{}, refusal("the check for sensitive information does not settle on " + file.named + ", at line " + strconv.Itoa(firstDifference(again, short.code)))
		}
		show = append(show, shown{file, name, short, read[at].Test})
	}

	after, failed := w.again(show)
	checked := failed == nil
	draft := Draft{Title: "[" + ruleName(w.said.Rule) + "] " + summarise(w.prose("wrong", w.said.Wrong)), StillFound: len(after) > 0, Notes: []string{}}
	draft.Body = w.body(show, before, after, checked)
	draft.Masked = slices.Compact(append([]Masked{}, w.masker.Hidden...))
	draft.Notes = append(draft.Notes, w.notes(before, after, checked)...)
	if more := len(draft.Masked) - mostListed; more > 0 {
		draft.Masked = draft.Masked[:mostListed]
		draft.Notes = append(draft.Notes, fmt.Sprintf("%d more pieces were hidden than the list names.", more))
	}
	return draft, nil
}

// judge reads the files and runs the one rule over them, with the settings the project gave it.
func (w draftWriter) judge(paths []string) ([]*engine.File, []engine.Finding, error) {
	codebase, err := scan.Walk(paths, source.Under(w.root, nil)).Load()
	if err != nil {
		return nil, nil, err
	}
	var findings []engine.Finding
	for _, match := range engine.ProjectMatches(w.detector.Find(codebase)) {
		findings = append(findings, engine.Finding{File: match.Judged(), Line: match.Line()})
	}

	return codebase.Files(), findings, nil
}

// again runs the rule over exactly the code the report shows, in a folder of its own.
func (w draftWriter) again(show []shown) ([]engine.Finding, error) {
	folder, err := os.MkdirTemp("", "commandments-report-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(folder)
	paths := make([]string, len(show))
	for at, file := range show {
		within := "src"
		if file.test {
			within = "tests"
		}
		paths[at] = filepath.Join(folder, within, file.name)
		if err := os.MkdirAll(filepath.Dir(paths[at]), 0o700); err != nil {
			return nil, err
		}
		if err := os.WriteFile(paths[at], []byte(file.code), 0o600); err != nil {
			return nil, err
		}
	}
	_, findings, err := w.judge(paths)
	for at := range findings {
		findings[at].File = filepath.Base(findings[at].File)
	}

	return findings, err
}

func firstDifference(one, other string) int {
	at := 0
	for at < min(len(one), len(other)) && one[at] == other[at] {
		at++
	}

	return 1 + strings.Count(one[:at], "\n")
}

func (w draftWriter) prose(in, text string) string {
	return strings.TrimSpace(w.masker.Prose(in, text))
}

func (w draftWriter) body(show []shown, before, after []engine.Finding, checked bool) string {
	var out strings.Builder
	definition := w.detector.Sin().Definition()

	fmt.Fprintf(&out, "**Rule:** `%s`\n**Code Commandments:** %s\n", catalog.Name(w.detector), w.version)
	for _, language := range languageVersions(w.root, show) {
		out.WriteString("**" + language[0] + ":** " + w.masker.Code("the settings", language[1]) + "\n")
	}
	out.WriteString("**Settings of the rule:** " + w.settings() + "\n")

	out.WriteString("\n### What the rule says\n\n> " + definition.Description + "\n")
	if w.said.Message != "" {
		out.WriteString("\nIts finding here: " + w.prose("message", w.said.Message) + "\n")
	}
	switch {
	case !checked:
		out.WriteString("\nNot checked: the rule could not be run on the code below.\n")
	case len(after) > 0:
		out.WriteString("\nThe rule gives this finding on exactly the code below, at " + placesOf(after) + ".\n")
	case len(before) > 0:
		out.WriteString("\nChecked: the rule gives this finding on the files themselves, and no longer on the shortened and masked code below.\n")
	default:
		out.WriteString("\nChecked: the rule gives no finding on the code below by itself. It needs more of the project than is shown.\n")
	}

	out.WriteString("\n### What is wrong\n\n" + w.prose("wrong", w.said.Wrong) + "\n")
	out.WriteString("\n### What the rule should have done\n\n" + w.prose("expected", w.said.Expected) + "\n")
	out.WriteString("\n### Why\n\n" + w.prose("why", w.said.Why) + "\n")

	out.WriteString("\n### The code\n")
	for _, file := range show {
		role := ""
		if file.test {
			role = ", a test"
		}
		var asked []string
		for _, place := range file.places {
			asked = append(asked, file.at(place))
		}
		marks := "```"
		for strings.Contains(file.code, marks) {
			marks += "`"
		}
		fmt.Fprintf(&out, "\n`%s`%s, about %s:\n\n%s%s\n%s%s\n", file.name, role, strings.Join(asked, " and "), marks, fence(file.path), file.code, marks)
	}

	if len(w.masker.Hidden) > 0 {
		counts, kinds := map[Secrecy]int{}, []string{}
		for _, one := range w.masker.Hidden {
			counts[one.Kind]++
		}
		for kind, count := range counts {
			kinds = append(kinds, fmt.Sprintf("%s: %d", kind, count))
		}
		slices.Sort(kinds)
		out.WriteString("\nReplaced by neutral words: " + strings.Join(kinds, ", ") + ".\n")
	}

	return out.String()
}

// at is where a place of the file went in what is shown of it.
func (s shown) at(place lineSpan) string {
	first, last := 0, 0
	for number := place.first; number <= place.last; number++ {
		if went := s.lines[number]; went > 0 {
			if first == 0 {
				first = went
			}
			last = went
		}
	}
	if first == last {
		return fmt.Sprintf("line %d", first)
	}

	return fmt.Sprintf("lines %d to %d", first, last)
}

func placesOf(findings []engine.Finding) string {
	var places []string
	for _, finding := range findings {
		places = append(places, fmt.Sprintf("`%s` line %d", finding.File, finding.Line))
	}

	return strings.Join(slices.Compact(places), ", ")
}

// settings are the steps the project's config takes to tune this rule, as they are written there.
func (w draftWriter) settings() string {
	held, read := jsonfile.Read(filepath.Join(w.root, ".commandments", "config.json"))
	if !read {
		return "none found, so those the rule ships with"
	}
	configure, _ := held.Get("configure")
	if steps, isObject := configure.(*jsonfile.Object); isObject {
		for _, target := range steps.Keys() {
			named, known := rule.Named(target)
			if !known || catalog.Name(named) != catalog.Name(w.detector) {
				continue
			}
			taken, _ := steps.Get(target)
			if written, err := jsonfile.Compact(taken, true); err == nil {
				return "`" + w.masker.Code("the settings", written) + "`"
			}
		}
	}

	return "those the rule ships with"
}

func (w draftWriter) notes(before, after []engine.Finding, checked bool) []string {
	var notes []string
	for _, unknown := range w.names.Unknown {
		notes = append(notes, "Look for "+unknown+" in the text yourself before you send it. It is not known here, so it may still be there.")
	}
	switch {
	case !checked:
		notes = append(notes, "The rule could not be run on the code of the report, so nothing says whether it still shows the fault.")
	case len(after) == 0 && len(before) > 0:
		notes = append(notes, "On the shortened and masked code the rule gives no finding any more, so it no longer shows the fault. Name the other lines the finding needs, such as the function that is called.")
	case len(after) == 0:
		notes = append(notes, "The rule gives no finding on these files by themselves. Name the other file it looks at too, such as the parent class, the interface or the caller.")
	}

	return notes
}

// languageVersions are the languages of the shown files with the version the project asks for.
func languageVersions(root string, show []shown) [][2]string {
	var versions [][2]string
	seen := map[contract.Language]bool{}
	for _, file := range show {
		language, _ := contract.LanguageOfPath(file.path)
		if seen[language] {
			continue
		}
		seen[language] = true
		asked := versionAsked(root, language)
		if asked == "" {
			asked = "version not known"
		}
		versions = append(versions, [2]string{contract.Label(language), asked})
	}

	return versions
}

var (
	goVersion     = regexp.MustCompile(`(?m)^go\s+(\S+)`)
	pythonVersion = regexp.MustCompile(`(?m)^(?:requires-python|python)\s*=\s*["']([^"']+)["']`)
)

func versionAsked(root string, language contract.Language) string {
	required := func(manifest string, lists []string, packages ...string) string {
		held, read := jsonfile.Read(filepath.Join(root, manifest))
		if !read {
			return ""
		}
		for _, list := range lists {
			listed, _ := held.Get(list)
			requires, isObject := listed.(*jsonfile.Object)
			if !isObject {
				continue
			}
			for _, name := range packages {
				if version, _ := requires.Get(name); version != nil {
					return fmt.Sprint(version)
				}
			}
		}

		return ""
	}
	written := func(file string, shape *regexp.Regexp) string {
		text, _ := os.ReadFile(filepath.Join(root, file))
		if named := shape.FindStringSubmatch(string(text)); named != nil {
			return named[1]
		}

		return ""
	}

	switch language {
	case contract.PHP:
		return required("composer.json", []string{"require"}, "php")
	case contract.Vue:
		return required("package.json", []string{"dependencies", "devDependencies"}, "vue")
	case contract.TypeScript:
		return required("package.json", []string{"devDependencies", "dependencies"}, "typescript")
	case contract.Python:
		return written("pyproject.toml", pythonVersion)
	case contract.Go:
		return written("go.mod", goVersion)
	default:
		return ""
	}
}
