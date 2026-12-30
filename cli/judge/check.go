package judge

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/jessegall/code-commandments/cache"
	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/atomic"
	"github.com/jessegall/code-commandments/cli/config"
	"github.com/jessegall/code-commandments/cli/help"
	"github.com/jessegall/code-commandments/cli/scan"
	"github.com/jessegall/code-commandments/cli/scope"
	"github.com/jessegall/code-commandments/cli/source"
	"github.com/jessegall/code-commandments/engine"
	"github.com/jessegall/code-commandments/rule"
	"github.com/jessegall/code-commandments/walk"
)

// languageUnavailable is why files of a language were not read: what reads them does not run here. turnedOff is why a
// rule judged nothing: the project's config leaves it out.
const (
	languageUnavailable = "language-unavailable"
	turnedOff           = "turned-off"
)

// Check judges a whole project, or the parts of it that changed, for a program that reads the answer: it writes nothing
// in the project and ends with one JSON report on standard output.
type Check struct {
	Version string
}

// Told is what one run judged by, read and found. A command that tells it hands it over rather than write it down, and
// leaves no file in the project.
type Told struct {
	Rules     []rule.Detector
	Skipped   []string
	Findings  []engine.Finding
	Files     map[string]bool
	Languages []languageRead
}

// languageRead is how much of one language a run read, and why it did not read the rest.
type languageRead struct {
	Language string `json:"language"`
	Files    int    `json:"files"`
	Unread   int    `json:"unread"`
	Reason   string `json:"reason,omitempty"`
}

func (Check) Names() []string {
	return []string{"check"}
}

func (Check) Help() help.Help {
	return help.Of("Check a whole project, or the parts of it that changed, and end with one JSON report of what was read and found. It writes nothing in the project, and its progress comes as plain lines on standard error. Exit code 0 when the report is complete, whatever it found, and 3 when it is incomplete.").
		Form("check <project>", "judge every file of the project with the rules its config turns on").
		Form("check <project> --changes=FILE", "report only on the files FILE names, as [{\"path\": \"app/Order.php\", \"lines\": [[3, 9]]}]; without lines the whole file counts; an empty FILE is the whole project").
		Option("--changes=FILE", "the JSON file with the changed files, their paths relative to the project").
		Option("--sin=NAME", "judge by the named rules alone, repeated or comma-separated, and name no other rule in the report; a name no turned-on rule carries is an error").
		Option("--project=NAME", "the name the project is remembered by, so a copy of it in another folder uses what an earlier run read and answered; without it the folder is its name").
		Note("With REPORT in the environment the report of a whole project is also written to the file it names, where `next` reads it.").
		Option("--progress", "say how far the run is on standard error, as the percentage terminals know (OSC 9;4)")
}

func (c Check) Run(in *cli.Input, console cli.Console) (int, error) {
	project, given := in.FirstArgument()
	if !given {
		return 0, &cli.InvalidConfiguration{Reason: "check needs the folder of the project"}
	}
	root, err := walk.Resolved(project)
	if err != nil {
		return 0, err
	}
	var changed []changedFile
	if changes, _ := in.Option("changes"); changes != "" {
		if changed, err = changedFilesIn(changes); err != nil {
			return 0, err
		}
	}

	stayWithinTheContainer()
	name, _ := in.Option("project")
	cache.Judging(root, name)

	progress := inPlainLines(console.Err)
	if in.HasFlag(cli.ProgressFlag) {
		signal := cli.SignalProgress(console.Err)
		defer signal.Done()
		progress = signal.Stream()
	}
	report, err := c.check(root, changed, sinQueriesOf(in), progress)
	if err != nil {
		return 0, err
	}
	written, err := json.Marshal(report)
	if err != nil {
		return 0, err
	}
	fmt.Fprintln(console.Out, string(written))
	if kept := os.Getenv("REPORT"); kept != "" && changed == nil {
		if err := atomic.Write(kept, string(written)); err != nil {
			return 0, err
		}
	}
	if !report.Complete {
		return aRuleCouldNotRun, nil
	}

	return 0, nil
}

func (c Check) check(root string, changed []changedFile, asked []string, progress io.Writer) (sourceReport, error) {
	report := emptyReport("project", c.Version)
	report.Languages = []languageRead{}
	byPath := map[string]changedFile{}
	for _, file := range changed {
		path, reason := projectFileIn(root, file.Path)
		if reason != "" {
			report.Files.Unchecked = append(report.Files.Unchecked, uncheckedFile{file.Path, reason})
			continue
		}
		if held, twice := byPath[path]; twice {
			file = held.with(file)
		}
		byPath[path] = file
	}
	if changed != nil && len(byPath) == 0 {
		return report.settled(), nil
	}

	told := Told{}
	judging := Command{In: root, Only: asked, Telling: func(answer Told) { told = answer }}
	arguments := []string{"--no-checklist"}
	if changed != nil {
		arguments = append(arguments, "--changes")
		judging.Edited = scope.Edits{Files: slices.Sorted(maps.Keys(byPath)), Held: true}
	}
	if _, err := judging.Run(cli.InputOf("judge", arguments...), cli.Console{Out: io.Discard, Err: progress}); err != nil {
		return sourceReport{}, err
	}

	for _, detector := range told.Rules {
		name := catalog.Name(detector)
		if slices.Contains(told.Skipped, name) {
			report.Rules.Skipped = append(report.Rules.Skipped, skippedRule{name, ruleFailed})
			continue
		}
		report.Rules.Checked = append(report.Rules.Checked, name)
	}
	installed := config.InstalledIn(root)
	for _, detector := range rule.All() {
		if len(asked) > 0 {
			break
		}
		name := catalog.Name(detector)
		if slices.ContainsFunc(told.Rules, func(ran rule.Detector) bool { return catalog.Name(ran) == name }) {
			continue
		}
		reason := turnedOff
		if len(config.Packaged([]rule.Detector{detector}, installed)) == 0 {
			reason = packageNotRequired
		}
		report.Rules.Skipped = append(report.Rules.Skipped, skippedRule{name, reason})
	}
	report.Languages = append(report.Languages, told.Languages...)
	for path, file := range byPath {
		language := source.OfFile(path).Written()
		unread := slices.ContainsFunc(told.Languages, func(read languageRead) bool {
			return read.Language == string(language) && read.Files == 0 && read.Reason != ""
		})
		if unread {
			report.Files.Unchecked = append(report.Files.Unchecked, uncheckedFile{file.Path, languageUnavailable})
			continue
		}
		if told.Files[path] {
			report.Files.Checked = append(report.Files.Checked, file.Path)
		}
	}
	for _, finding := range told.Findings {
		_, line := splitLocation(finding.Location)
		real, err := walk.Resolved(finding.File)
		if err != nil {
			real = finding.File
		}
		if file, isChanged := byPath[real]; changed != nil && (!isChanged || !file.holds(line)) {
			continue
		}
		path, err := filepath.Rel(root, real)
		if err != nil {
			path = finding.File
		}
		text := finding.Rule()
		if finding.Advice != "" {
			text += ": " + finding.Advice
		}
		report.Findings = append(report.Findings, sourceFinding{Rule: finding.Detector, Path: filepath.ToSlash(path), Line: line, Text: text})
	}

	return report.settled().identified(root), nil
}

// inPlainLines writes the progress of a run as lines of their own, whatever it is shown on.
func inPlainLines(stream io.Writer) io.Writer {
	return cli.ProgressRelay{Writer: stream, Send: func(line string) { fmt.Fprintln(stream, line) }}
}

// readIn counts the files of a codebase that were read and the ones that could not be.
func readIn(codebase *engine.Codebase) (read, unread int) {
	for _, file := range codebase.Files() {
		switch {
		case file.Context:
		case file.Unread != "":
			unread++
		default:
			read++
		}
	}

	return read, unread
}

// readOf is how much a run read of each language its files are in.
func readOf(sources scan.Sources, codebase *engine.Codebase, csharpFiles int) []languageRead {
	var languages []languageRead
	for _, language := range source.Languages {
		found := sources.Count(language)
		if found == 0 {
			continue
		}
		one := languageRead{Language: string(language.Written()), Files: min(csharpFiles, found)}
		if !scan.ReadInUnits(language) {
			one.Files, one.Unread = readIn(codebase.Of(language.Written()))
		}
		switch {
		case one.Files == 0:
			one.Unread, one.Reason = found, languageUnavailable
		case one.Unread > 0:
			one.Reason = fileUnreadable
		}
		languages = append(languages, one)
	}

	return languages
}
